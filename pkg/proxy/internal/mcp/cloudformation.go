package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	cftypes "github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const cloudFormationServicePrefix = "cloudformation"

// CloudFormationService exposes CloudFormation proxy operations as MCP tools.
// It depends only on ports.ProxyService.
type CloudFormationService struct {
	proxy ports.ProxyService
}

// NewCloudFormationService creates the CloudFormation MCP service.
func NewCloudFormationService(proxy ports.ProxyService) *CloudFormationService {
	return &CloudFormationService{proxy: proxy}
}

// RegisterCloudFormation registers all CloudFormation operation tools into reg.
func RegisterCloudFormation(reg *Registry, proxy ports.ProxyService) error {
	return NewCloudFormationService(proxy).Register(reg)
}

// Register adds the 6 CloudFormation tools to reg.
func (s *CloudFormationService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listStacks", ReadOnly: true, Description: "List CloudFormation stacks with optional status filters and pagination.", Handler: s.listStacks},
		{OperationID: "createStack", Description: "Create a CloudFormation stack from a template body or URL.", Handler: s.createStack},
		{OperationID: "describeStacks", ReadOnly: true, Description: "Describe a CloudFormation stack and its outputs.", Handler: s.describeStacks},
		{OperationID: "deleteStack", Destructive: true, Description: "Delete a CloudFormation stack.", Handler: s.deleteStack},
		{OperationID: "getTemplate", ReadOnly: true, Description: "Get the template body of a CloudFormation stack.", Handler: s.getTemplate},
		{OperationID: "listStackResources", ReadOnly: true, Description: "List the resources in a CloudFormation stack.", Handler: s.listStackResources},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(cloudFormationServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type cfListStacksInput struct {
	NextToken         string   `json:"nextToken,omitempty"`
	StackStatusFilter []string `json:"stackStatusFilter,omitempty"`
}

type cfParameter struct {
	ParameterKey     string `json:"parameterKey"`
	ParameterValue   string `json:"parameterValue,omitempty"`
	UsePreviousValue bool   `json:"usePreviousValue,omitempty"`
	ResolvedValue    string `json:"resolvedValue,omitempty"`
}

type cfTag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type cfCreateStackInput struct {
	StackName                 string        `json:"stackName"`
	TemplateBody              string        `json:"templateBody,omitempty"`
	TemplateURL               string        `json:"templateUrl,omitempty"`
	Parameters                []cfParameter `json:"parameters,omitempty"`
	Capabilities              []string      `json:"capabilities,omitempty"`
	ResourceTypes             []string      `json:"resourceTypes,omitempty"`
	RoleARN                   string        `json:"roleArn,omitempty"`
	OnFailure                 string        `json:"onFailure,omitempty"`
	StackPolicyBody           string        `json:"stackPolicyBody,omitempty"`
	StackPolicyURL            string        `json:"stackPolicyUrl,omitempty"`
	Tags                      []cfTag       `json:"tags,omitempty"`
	ClientRequestToken        string        `json:"clientRequestToken,omitempty"`
	EnableTerminationProtection *bool       `json:"enableTerminationProtection,omitempty"`
	NotificationARNs          []string      `json:"notificationArns,omitempty"`
	TimeoutInMinutes          *int32        `json:"timeoutInMinutes,omitempty"`
}

type cfStackNameInput struct {
	StackName string `json:"stackName"`
}

type cfListStackResourcesInput struct {
	StackName string `json:"stackName"`
	NextToken string `json:"nextToken,omitempty"`
}

func (s *CloudFormationService) listStacks(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfListStacksInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &cloudformation.ListStacksInput{}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	for _, status := range in.StackStatusFilter {
		input.StackStatusFilter = append(input.StackStatusFilter, cftypes.StackStatus(status))
	}
	return s.proxy.CloudFormation().ListStacks(ctx, input)
}

func (s *CloudFormationService) createStack(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfCreateStackInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StackName) == "" {
		return nil, fmt.Errorf("%w: stackName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.TemplateBody) == "" && strings.TrimSpace(in.TemplateURL) == "" {
		return nil, fmt.Errorf("%w: templateBody or templateUrl is required", ErrInvalidArguments)
	}
	input := &cloudformation.CreateStackInput{
		StackName: aws.String(in.StackName),
	}
	if in.TemplateBody != "" {
		input.TemplateBody = aws.String(in.TemplateBody)
	}
	if in.TemplateURL != "" {
		input.TemplateURL = aws.String(in.TemplateURL)
	}
	for _, p := range in.Parameters {
		param := cftypes.Parameter{ParameterKey: aws.String(p.ParameterKey)}
		if p.ParameterValue != "" {
			param.ParameterValue = aws.String(p.ParameterValue)
		}
		if p.UsePreviousValue {
			param.UsePreviousValue = aws.Bool(true)
		}
		if p.ResolvedValue != "" {
			param.ResolvedValue = aws.String(p.ResolvedValue)
		}
		input.Parameters = append(input.Parameters, param)
	}
	for _, c := range in.Capabilities {
		input.Capabilities = append(input.Capabilities, cftypes.Capability(c))
	}
	if len(in.ResourceTypes) > 0 {
		input.ResourceTypes = in.ResourceTypes
	}
	if in.RoleARN != "" {
		input.RoleARN = aws.String(in.RoleARN)
	}
	if in.OnFailure != "" {
		input.OnFailure = cftypes.OnFailure(in.OnFailure)
	}
	if in.StackPolicyBody != "" {
		input.StackPolicyBody = aws.String(in.StackPolicyBody)
	}
	if in.StackPolicyURL != "" {
		input.StackPolicyURL = aws.String(in.StackPolicyURL)
	}
	for _, t := range in.Tags {
		input.Tags = append(input.Tags, cftypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	if in.ClientRequestToken != "" {
		input.ClientRequestToken = aws.String(in.ClientRequestToken)
	}
	if in.EnableTerminationProtection != nil {
		input.EnableTerminationProtection = in.EnableTerminationProtection
	}
	if len(in.NotificationARNs) > 0 {
		input.NotificationARNs = in.NotificationARNs
	}
	if in.TimeoutInMinutes != nil {
		input.TimeoutInMinutes = in.TimeoutInMinutes
	}
	return s.proxy.CloudFormation().CreateStack(ctx, input)
}

func (s *CloudFormationService) describeStacks(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeCFStackName(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.CloudFormation().DescribeStacks(ctx, &cloudformation.DescribeStacksInput{
		StackName: aws.String(in.StackName),
	})
}

func (s *CloudFormationService) deleteStack(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeCFStackName(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.CloudFormation().DeleteStack(ctx, &cloudformation.DeleteStackInput{
		StackName: aws.String(in.StackName),
	})
}

func (s *CloudFormationService) getTemplate(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeCFStackName(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.CloudFormation().GetTemplate(ctx, &cloudformation.GetTemplateInput{
		StackName: aws.String(in.StackName),
	})
}

func (s *CloudFormationService) listStackResources(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfListStackResourcesInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StackName) == "" {
		return nil, fmt.Errorf("%w: stackName is required", ErrInvalidArguments)
	}
	input := &cloudformation.ListStackResourcesInput{StackName: aws.String(in.StackName)}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.CloudFormation().ListStackResources(ctx, input)
}

func decodeCFStackName(args json.RawMessage) (cfStackNameInput, error) {
	var in cfStackNameInput
	if err := DecodeArguments(args, &in); err != nil {
		return in, err
	}
	if strings.TrimSpace(in.StackName) == "" {
		return in, fmt.Errorf("%w: stackName is required", ErrInvalidArguments)
	}
	return in, nil
}
