package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const ec2ServicePrefix = "ec2"

// EC2Service exposes EC2 operations as MCP tools. It depends only on
// ports.ProxyService.
type EC2Service struct {
	proxy ports.ProxyService
}

// NewEC2Service creates the EC2 MCP service.
func NewEC2Service(proxy ports.ProxyService) *EC2Service {
	return &EC2Service{proxy: proxy}
}

// RegisterEC2 registers all EC2 operation tools into reg.
func RegisterEC2(reg *Registry, proxy ports.ProxyService) error {
	return NewEC2Service(proxy).Register(reg)
}

// Register adds the 14 EC2 tools to reg.
func (s *EC2Service) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "describeInstances", ReadOnly: true, Description: "Describe EC2 instances with optional filters and pagination.", Handler: s.describeInstances},
		{OperationID: "runInstance", Description: "Launch EC2 instances.", Handler: s.runInstance},
		{OperationID: "describeInstance", ReadOnly: true, Description: "Describe a single EC2 instance by ID.", Handler: s.describeInstance},
		{OperationID: "terminateInstance", Destructive: true, Description: "Terminate an EC2 instance by ID.", Handler: s.terminateInstance},
		{OperationID: "startInstance", Description: "Start a stopped EC2 instance by ID.", Handler: s.startInstance},
		{OperationID: "stopInstance", Destructive: true, Description: "Stop a running EC2 instance by ID.", Handler: s.stopInstance},
		{OperationID: "describeKeyPairs", ReadOnly: true, Description: "Describe EC2 key pairs.", Handler: s.describeKeyPairs},
		{OperationID: "createKeyPair", Description: "Create an EC2 key pair.", Handler: s.createKeyPair},
		{OperationID: "importKeyPair", Description: "Import a public key as an EC2 key pair.", Handler: s.importKeyPair},
		{OperationID: "deleteKeyPair", Destructive: true, Description: "Delete an EC2 key pair by name.", Handler: s.deleteKeyPair},
		{OperationID: "describeSecurityGroups", ReadOnly: true, Description: "Describe EC2 security groups.", Handler: s.describeSecurityGroups},
		{OperationID: "createSecurityGroup", Description: "Create an EC2 security group.", Handler: s.createSecurityGroup},
		{OperationID: "deleteSecurityGroup", Destructive: true, Description: "Delete an EC2 security group by ID.", Handler: s.deleteSecurityGroup},
		{OperationID: "authorizeSecurityGroupIngress", Description: "Authorize inbound rules on an EC2 security group.", Handler: s.authorizeSecurityGroupIngress},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(ec2ServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type ec2FilterArg struct {
	Name   string   `json:"name"`
	Values []string `json:"values,omitempty"`
}

func ec2Filters(filters []ec2FilterArg) []ec2types.Filter {
	if len(filters) == 0 {
		return nil
	}
	out := make([]ec2types.Filter, 0, len(filters))
	for _, f := range filters {
		if strings.TrimSpace(f.Name) == "" {
			continue
		}
		out = append(out, ec2types.Filter{Name: aws.String(f.Name), Values: f.Values})
	}
	return out
}

type ec2DescribeInstancesArgs struct {
	Filters     []ec2FilterArg `json:"filters,omitempty"`
	InstanceIds []string       `json:"instanceIds,omitempty"`
	MaxResults  *int32         `json:"maxResults,omitempty"`
	NextToken   string         `json:"nextToken,omitempty"`
}

type ec2RunInstanceArgs struct {
	ImageId          string   `json:"imageId"`
	InstanceType     string   `json:"instanceType"`
	KeyName          string   `json:"keyName,omitempty"`
	SecurityGroupIds []string `json:"securityGroupIds,omitempty"`
	SubnetId         string   `json:"subnetId,omitempty"`
	UserData         string   `json:"userData,omitempty"`
	MinCount         *int32   `json:"minCount,omitempty"`
	MaxCount         *int32   `json:"maxCount,omitempty"`
}

type ec2InstanceIdArgs struct {
	InstanceId  string   `json:"instanceId,omitempty"`
	InstanceIds []string `json:"instanceIds,omitempty"`
}

type ec2StopInstanceArgs struct {
	InstanceId string `json:"instanceId"`
	Force      *bool  `json:"force,omitempty"`
}

type ec2DescribeKeyPairsArgs struct {
	Filters  []ec2FilterArg `json:"filters,omitempty"`
	KeyNames []string       `json:"keyNames,omitempty"`
}

type ec2CreateKeyPairArgs struct {
	KeyName string `json:"keyName"`
}

type ec2ImportKeyPairArgs struct {
	KeyName           string `json:"keyName"`
	PublicKeyMaterial string `json:"publicKeyMaterial"`
}

type ec2KeyNameArgs struct {
	KeyName string `json:"keyName"`
}

type ec2DescribeSecurityGroupsArgs struct {
	Filters    []ec2FilterArg `json:"filters,omitempty"`
	GroupIds   []string       `json:"groupIds,omitempty"`
	GroupNames []string       `json:"groupNames,omitempty"`
	MaxResults *int32         `json:"maxResults,omitempty"`
	NextToken  string         `json:"nextToken,omitempty"`
}

type ec2CreateSecurityGroupArgs struct {
	GroupName   string `json:"groupName"`
	Description string `json:"description"`
	VpcId       string `json:"vpcId,omitempty"`
}

type ec2GroupIdArgs struct {
	GroupId string `json:"groupId"`
}

type ec2AuthorizeIngressArgs struct {
	GroupId    string `json:"groupId"`
	IpProtocol string `json:"ipProtocol"`
	FromPort   *int32 `json:"fromPort,omitempty"`
	ToPort     *int32 `json:"toPort,omitempty"`
	CidrIp     string `json:"cidrIp,omitempty"`
}

func instanceIDList(single string, many []string) ([]string, error) {
	if len(many) > 0 {
		for i, id := range many {
			if strings.TrimSpace(id) == "" {
				return nil, fmt.Errorf("%w: instanceIds[%d] is required", ErrInvalidArguments, i)
			}
		}
		return many, nil
	}
	if strings.TrimSpace(single) == "" {
		return nil, fmt.Errorf("%w: instanceId is required", ErrInvalidArguments)
	}
	return []string{single}, nil
}

func (s *EC2Service) describeInstances(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2DescribeInstancesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ec2.DescribeInstancesInput{Filters: ec2Filters(in.Filters)}
	if len(in.InstanceIds) > 0 {
		input.InstanceIds = in.InstanceIds
	}
	if in.MaxResults != nil {
		if *in.MaxResults < 5 || *in.MaxResults > 1000 {
			return nil, fmt.Errorf("%w: maxResults must be between 5 and 1000", ErrInvalidArguments)
		}
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.EC2().DescribeInstances(ctx, input)
}

func (s *EC2Service) runInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2RunInstanceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ImageId) == "" {
		return nil, fmt.Errorf("%w: imageId is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.InstanceType) == "" {
		return nil, fmt.Errorf("%w: instanceType is required", ErrInvalidArguments)
	}
	minCount := int32(1)
	if in.MinCount != nil {
		minCount = *in.MinCount
	}
	maxCount := int32(1)
	if in.MaxCount != nil {
		maxCount = *in.MaxCount
	}
	if minCount < 1 || maxCount < 1 {
		return nil, fmt.Errorf("%w: minCount and maxCount must be positive", ErrInvalidArguments)
	}
	input := &ec2.RunInstancesInput{
		ImageId:      aws.String(in.ImageId),
		InstanceType: ec2types.InstanceType(in.InstanceType),
		MinCount:     aws.Int32(minCount),
		MaxCount:     aws.Int32(maxCount),
	}
	if in.KeyName != "" {
		input.KeyName = aws.String(in.KeyName)
	}
	if len(in.SecurityGroupIds) > 0 {
		input.SecurityGroupIds = in.SecurityGroupIds
	}
	if in.SubnetId != "" {
		input.SubnetId = aws.String(in.SubnetId)
	}
	if in.UserData != "" {
		input.UserData = aws.String(in.UserData)
	}
	return s.proxy.EC2().RunInstances(ctx, input)
}

func (s *EC2Service) describeInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2InstanceIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	ids, err := instanceIDList(in.InstanceId, in.InstanceIds)
	if err != nil {
		return nil, err
	}
	return s.proxy.EC2().DescribeInstances(ctx, &ec2.DescribeInstancesInput{InstanceIds: []string{ids[0]}})
}

func (s *EC2Service) terminateInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2InstanceIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	ids, err := instanceIDList(in.InstanceId, in.InstanceIds)
	if err != nil {
		return nil, err
	}
	return s.proxy.EC2().TerminateInstances(ctx, &ec2.TerminateInstancesInput{InstanceIds: ids})
}

func (s *EC2Service) startInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2InstanceIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	ids, err := instanceIDList(in.InstanceId, in.InstanceIds)
	if err != nil {
		return nil, err
	}
	return s.proxy.EC2().StartInstances(ctx, &ec2.StartInstancesInput{InstanceIds: ids})
}

func (s *EC2Service) stopInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2StopInstanceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.InstanceId) == "" {
		return nil, fmt.Errorf("%w: instanceId is required", ErrInvalidArguments)
	}
	input := &ec2.StopInstancesInput{InstanceIds: []string{in.InstanceId}}
	if in.Force != nil {
		input.Force = in.Force
	}
	return s.proxy.EC2().StopInstances(ctx, input)
}

func (s *EC2Service) describeKeyPairs(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2DescribeKeyPairsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ec2.DescribeKeyPairsInput{Filters: ec2Filters(in.Filters)}
	if len(in.KeyNames) > 0 {
		input.KeyNames = in.KeyNames
	}
	return s.proxy.EC2().DescribeKeyPairs(ctx, input)
}

func (s *EC2Service) createKeyPair(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2CreateKeyPairArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.KeyName) == "" {
		return nil, fmt.Errorf("%w: keyName is required", ErrInvalidArguments)
	}
	return s.proxy.EC2().CreateKeyPair(ctx, &ec2.CreateKeyPairInput{KeyName: aws.String(in.KeyName)})
}

func (s *EC2Service) importKeyPair(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2ImportKeyPairArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.KeyName) == "" {
		return nil, fmt.Errorf("%w: keyName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.PublicKeyMaterial) == "" {
		return nil, fmt.Errorf("%w: publicKeyMaterial is required", ErrInvalidArguments)
	}
	decoded, err := base64.StdEncoding.DecodeString(in.PublicKeyMaterial)
	if err != nil {
		return nil, fmt.Errorf("%w: publicKeyMaterial must be base64: %v", ErrInvalidArguments, err)
	}
	return s.proxy.EC2().ImportKeyPair(ctx, &ec2.ImportKeyPairInput{
		KeyName:           aws.String(in.KeyName),
		PublicKeyMaterial: decoded,
	})
}

func (s *EC2Service) deleteKeyPair(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2KeyNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.KeyName) == "" {
		return nil, fmt.Errorf("%w: keyName is required", ErrInvalidArguments)
	}
	return s.proxy.EC2().DeleteKeyPair(ctx, &ec2.DeleteKeyPairInput{KeyName: aws.String(in.KeyName)})
}

func (s *EC2Service) describeSecurityGroups(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2DescribeSecurityGroupsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ec2.DescribeSecurityGroupsInput{Filters: ec2Filters(in.Filters)}
	if len(in.GroupIds) > 0 {
		input.GroupIds = in.GroupIds
	}
	if len(in.GroupNames) > 0 {
		input.GroupNames = in.GroupNames
	}
	if in.MaxResults != nil {
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.EC2().DescribeSecurityGroups(ctx, input)
}

func (s *EC2Service) createSecurityGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2CreateSecurityGroupArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" {
		return nil, fmt.Errorf("%w: groupName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.Description) == "" {
		return nil, fmt.Errorf("%w: description is required", ErrInvalidArguments)
	}
	input := &ec2.CreateSecurityGroupInput{
		GroupName:   aws.String(in.GroupName),
		Description: aws.String(in.Description),
	}
	if in.VpcId != "" {
		input.VpcId = aws.String(in.VpcId)
	}
	return s.proxy.EC2().CreateSecurityGroup(ctx, input)
}

func (s *EC2Service) deleteSecurityGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2GroupIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupId) == "" {
		return nil, fmt.Errorf("%w: groupId is required", ErrInvalidArguments)
	}
	return s.proxy.EC2().DeleteSecurityGroup(ctx, &ec2.DeleteSecurityGroupInput{GroupId: aws.String(in.GroupId)})
}

func (s *EC2Service) authorizeSecurityGroupIngress(ctx context.Context, args json.RawMessage) (any, error) {
	var in ec2AuthorizeIngressArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupId) == "" {
		return nil, fmt.Errorf("%w: groupId is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.IpProtocol) == "" {
		return nil, fmt.Errorf("%w: ipProtocol is required", ErrInvalidArguments)
	}
	perm := ec2types.IpPermission{
		IpProtocol: aws.String(in.IpProtocol),
		FromPort:   in.FromPort,
		ToPort:     in.ToPort,
	}
	if in.CidrIp != "" {
		perm.IpRanges = []ec2types.IpRange{{CidrIp: aws.String(in.CidrIp)}}
	}
	return s.proxy.EC2().AuthorizeSecurityGroupIngress(ctx, &ec2.AuthorizeSecurityGroupIngressInput{
		GroupId:       aws.String(in.GroupId),
		IpPermissions: []ec2types.IpPermission{perm},
	})
}
