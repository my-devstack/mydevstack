package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	kafkatypes "github.com/aws/aws-sdk-go-v2/service/kafka/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const mskServicePrefix = "msk"

// MSKService exposes Amazon MSK proxy operations as MCP tools. It depends only
// on ports.ProxyService.
type MSKService struct {
	proxy ports.ProxyService
}

// NewMSKService creates the MSK MCP service.
func NewMSKService(proxy ports.ProxyService) *MSKService {
	return &MSKService{proxy: proxy}
}

// RegisterMSK registers all MSK operation tools into reg.
func RegisterMSK(reg *Registry, proxy ports.ProxyService) error {
	return NewMSKService(proxy).Register(reg)
}

// Register adds the 5 MSK tools to reg.
func (s *MSKService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listClustersV2", ReadOnly: true, Description: "List MSK clusters (v2) with optional name/type filters and pagination.", Handler: s.listClustersV2},
		{OperationID: "createClusterV2", Description: "Create an MSK cluster (v2) from a provisioned or serverless configuration.", Handler: s.createClusterV2},
		{OperationID: "describeClusterV2", ReadOnly: true, Description: "Describe a single MSK cluster (v2) by ARN.", Handler: s.describeClusterV2},
		{OperationID: "deleteMSKCluster", Destructive: true, Description: "Delete an MSK cluster by ARN.", Handler: s.deleteMSKCluster},
		{OperationID: "getBootstrapBrokers", ReadOnly: true, Description: "Get the bootstrap broker endpoints for an MSK cluster.", Handler: s.getBootstrapBrokers},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(mskServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type mskListClustersV2Input struct {
	ClusterNameFilter string `json:"clusterNameFilter,omitempty"`
	ClusterTypeFilter string `json:"clusterTypeFilter,omitempty"`
	MaxResults        int32  `json:"maxResults,omitempty"`
	NextToken         string `json:"nextToken,omitempty"`
}

type mskCreateClusterV2Input struct {
	ClusterName string                     `json:"clusterName"`
	Tags        map[string]string          `json:"tags,omitempty"`
	Provisioned json.RawMessage            `json:"provisioned,omitempty"`
	Serverless  json.RawMessage            `json:"serverless,omitempty"`
}

type mskClusterArnInput struct {
	ClusterArn string `json:"clusterArn"`
}

func (s *MSKService) listClustersV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in mskListClustersV2Input
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if in.MaxResults < 0 {
		return nil, fmt.Errorf("%w: maxResults must be positive", ErrInvalidArguments)
	}
	input := &kafka.ListClustersV2Input{}
	if in.ClusterNameFilter != "" {
		input.ClusterNameFilter = aws.String(in.ClusterNameFilter)
	}
	if in.ClusterTypeFilter != "" {
		input.ClusterTypeFilter = aws.String(in.ClusterTypeFilter)
	}
	if in.MaxResults > 0 {
		input.MaxResults = aws.Int32(in.MaxResults)
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.MSK().ListClustersV2(ctx, input)
}

func (s *MSKService) createClusterV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in mskCreateClusterV2Input
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ClusterName) == "" {
		return nil, fmt.Errorf("%w: clusterName is required", ErrInvalidArguments)
	}
	if len(in.Provisioned) == 0 && len(in.Serverless) == 0 {
		return nil, fmt.Errorf("%w: provisioned or serverless configuration is required", ErrInvalidArguments)
	}
	input := &kafka.CreateClusterV2Input{ClusterName: aws.String(in.ClusterName)}
	if len(in.Tags) > 0 {
		input.Tags = in.Tags
	}
	if len(in.Provisioned) > 0 && string(in.Provisioned) != "null" {
		var cfg kafkatypes.ProvisionedRequest
		if err := decodeAWSConfig(in.Provisioned, &cfg); err != nil {
			return nil, fmt.Errorf("%w: provisioned: %v", ErrInvalidArguments, err)
		}
		input.Provisioned = &cfg
	}
	if len(in.Serverless) > 0 && string(in.Serverless) != "null" {
		var cfg kafkatypes.ServerlessRequest
		if err := decodeAWSConfig(in.Serverless, &cfg); err != nil {
			return nil, fmt.Errorf("%w: serverless: %v", ErrInvalidArguments, err)
		}
		input.Serverless = &cfg
	}
	return s.proxy.MSK().CreateClusterV2(ctx, input)
}

func (s *MSKService) describeClusterV2(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeMSKClusterArn(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.MSK().DescribeClusterV2(ctx, &kafka.DescribeClusterV2Input{
		ClusterArn: aws.String(in.ClusterArn),
	})
}

func (s *MSKService) deleteMSKCluster(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeMSKClusterArn(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.MSK().DeleteCluster(ctx, &kafka.DeleteClusterInput{
		ClusterArn: aws.String(in.ClusterArn),
	})
}

func (s *MSKService) getBootstrapBrokers(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeMSKClusterArn(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.MSK().GetBootstrapBrokers(ctx, &kafka.GetBootstrapBrokersInput{
		ClusterArn: aws.String(in.ClusterArn),
	})
}

func decodeMSKClusterArn(args json.RawMessage) (mskClusterArnInput, error) {
	var in mskClusterArnInput
	if err := DecodeArguments(args, &in); err != nil {
		return in, err
	}
	if strings.TrimSpace(in.ClusterArn) == "" {
		return in, fmt.Errorf("%w: clusterArn is required", ErrInvalidArguments)
	}
	return in, nil
}
