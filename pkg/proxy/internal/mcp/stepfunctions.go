package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	sfntypes "github.com/aws/aws-sdk-go-v2/service/sfn/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const stepFunctionsServicePrefix = "stepfunctions"

// StepFunctionsService exposes Step Functions operations as MCP tools. It
// depends only on ports.ProxyService.
type StepFunctionsService struct {
	proxy ports.ProxyService
}

// NewStepFunctionsService creates the Step Functions MCP service.
func NewStepFunctionsService(proxy ports.ProxyService) *StepFunctionsService {
	return &StepFunctionsService{proxy: proxy}
}

// RegisterStepFunctions registers all Step Functions operation tools into reg.
func RegisterStepFunctions(reg *Registry, proxy ports.ProxyService) error {
	return NewStepFunctionsService(proxy).Register(reg)
}

// Register adds the 10 Step Functions tools to reg.
func (s *StepFunctionsService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listStateMachines", ReadOnly: true, Description: "List Step Functions state machines with optional pagination.", Handler: s.listStateMachines},
		{OperationID: "createStateMachine", Description: "Create a Step Functions state machine from an Amazon States Language definition.", Handler: s.createStateMachine},
		{OperationID: "describeStateMachine", ReadOnly: true, Description: "Describe a Step Functions state machine by ARN.", Handler: s.describeStateMachine},
		{OperationID: "updateStateMachine", Description: "Update a Step Functions state machine definition or configuration.", Handler: s.updateStateMachine},
		{OperationID: "deleteStateMachine", Destructive: true, Description: "Delete a Step Functions state machine by ARN.", Handler: s.deleteStateMachine},
		{OperationID: "startExecution", Description: "Start a Step Functions state machine execution.", Handler: s.startExecution},
		{OperationID: "listExecutions", ReadOnly: true, Description: "List executions for a Step Functions state machine.", Handler: s.listExecutions},
		{OperationID: "describeExecution", ReadOnly: true, Description: "Describe a Step Functions execution by ARN.", Handler: s.describeExecution},
		{OperationID: "getExecutionHistory", ReadOnly: true, Description: "Get the event history of a Step Functions execution.", Handler: s.getExecutionHistory},
		{OperationID: "stopExecution", Destructive: true, Description: "Stop a running Step Functions execution.", Handler: s.stopExecution},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(stepFunctionsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type sfnListStateMachinesArgs struct {
	MaxResults int32  `json:"maxResults,omitempty"`
	NextToken  string `json:"nextToken,omitempty"`
}

type sfnCreateStateMachineArgs struct {
	Name               string `json:"name"`
	Definition         string `json:"definition"`
	RoleArn            string `json:"roleArn"`
	Type               string `json:"type,omitempty"`
	Publish            *bool  `json:"publish,omitempty"`
	VersionDescription string `json:"versionDescription,omitempty"`
}

type sfnArnArgs struct {
	StateMachineArn string `json:"stateMachineArn"`
}

type sfnUpdateStateMachineArgs struct {
	StateMachineArn    string `json:"stateMachineArn"`
	Definition         string `json:"definition,omitempty"`
	RoleArn            string `json:"roleArn,omitempty"`
	Publish            *bool  `json:"publish,omitempty"`
	VersionDescription string `json:"versionDescription,omitempty"`
}

type sfnStartExecutionArgs struct {
	StateMachineArn string `json:"stateMachineArn"`
	Name            string `json:"name,omitempty"`
	Input           string `json:"input,omitempty"`
	TraceHeader     string `json:"traceHeader,omitempty"`
}

type sfnListExecutionsArgs struct {
	StateMachineArn string `json:"stateMachineArn"`
	StatusFilter    string `json:"statusFilter,omitempty"`
	MaxResults      int32  `json:"maxResults,omitempty"`
	NextToken       string `json:"nextToken,omitempty"`
}

type sfnExecutionArnArgs struct {
	ExecutionArn string `json:"executionArn"`
}

type sfnGetExecutionHistoryArgs struct {
	ExecutionArn         string `json:"executionArn"`
	MaxResults           int32  `json:"maxResults,omitempty"`
	NextToken            string `json:"nextToken,omitempty"`
	ReverseOrder         *bool  `json:"reverseOrder,omitempty"`
	IncludeExecutionData *bool  `json:"includeExecutionData,omitempty"`
}

type sfnStopExecutionArgs struct {
	ExecutionArn string `json:"executionArn"`
	Cause        string `json:"cause,omitempty"`
	Error        string `json:"error,omitempty"`
}

func (s *StepFunctionsService) listStateMachines(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnListStateMachinesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if in.MaxResults < 0 || in.MaxResults > 1000 {
		return nil, fmt.Errorf("%w: maxResults must be between 0 and 1000", ErrInvalidArguments)
	}
	input := &sfn.ListStateMachinesInput{MaxResults: in.MaxResults}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.StepFunctions().ListStateMachines(ctx, input)
}

func (s *StepFunctionsService) createStateMachine(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnCreateStateMachineArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.Definition) == "" {
		return nil, fmt.Errorf("%w: definition is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.RoleArn) == "" {
		return nil, fmt.Errorf("%w: roleArn is required", ErrInvalidArguments)
	}
	input := &sfn.CreateStateMachineInput{
		Name:       aws.String(in.Name),
		Definition: aws.String(in.Definition),
		RoleArn:    aws.String(in.RoleArn),
	}
	if in.Type != "" {
		input.Type = sfntypes.StateMachineType(in.Type)
	}
	if in.Publish != nil {
		input.Publish = *in.Publish
	}
	if in.VersionDescription != "" {
		input.VersionDescription = aws.String(in.VersionDescription)
	}
	return s.proxy.StepFunctions().CreateStateMachine(ctx, input)
}

func (s *StepFunctionsService) describeStateMachine(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnArnArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StateMachineArn) == "" {
		return nil, fmt.Errorf("%w: stateMachineArn is required", ErrInvalidArguments)
	}
	return s.proxy.StepFunctions().DescribeStateMachine(ctx, &sfn.DescribeStateMachineInput{StateMachineArn: aws.String(in.StateMachineArn)})
}

func (s *StepFunctionsService) updateStateMachine(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnUpdateStateMachineArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StateMachineArn) == "" {
		return nil, fmt.Errorf("%w: stateMachineArn is required", ErrInvalidArguments)
	}
	input := &sfn.UpdateStateMachineInput{StateMachineArn: aws.String(in.StateMachineArn)}
	if in.Definition != "" {
		input.Definition = aws.String(in.Definition)
	}
	if in.RoleArn != "" {
		input.RoleArn = aws.String(in.RoleArn)
	}
	if in.Publish != nil {
		input.Publish = *in.Publish
	}
	if in.VersionDescription != "" {
		input.VersionDescription = aws.String(in.VersionDescription)
	}
	return s.proxy.StepFunctions().UpdateStateMachine(ctx, input)
}

func (s *StepFunctionsService) deleteStateMachine(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnArnArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StateMachineArn) == "" {
		return nil, fmt.Errorf("%w: stateMachineArn is required", ErrInvalidArguments)
	}
	return s.proxy.StepFunctions().DeleteStateMachine(ctx, &sfn.DeleteStateMachineInput{StateMachineArn: aws.String(in.StateMachineArn)})
}

func (s *StepFunctionsService) startExecution(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnStartExecutionArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StateMachineArn) == "" {
		return nil, fmt.Errorf("%w: stateMachineArn is required", ErrInvalidArguments)
	}
	input := &sfn.StartExecutionInput{StateMachineArn: aws.String(in.StateMachineArn)}
	if in.Name != "" {
		input.Name = aws.String(in.Name)
	}
	if in.Input != "" {
		input.Input = aws.String(in.Input)
	}
	if in.TraceHeader != "" {
		input.TraceHeader = aws.String(in.TraceHeader)
	}
	return s.proxy.StepFunctions().StartExecution(ctx, input)
}

func (s *StepFunctionsService) listExecutions(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnListExecutionsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StateMachineArn) == "" {
		return nil, fmt.Errorf("%w: stateMachineArn is required", ErrInvalidArguments)
	}
	input := &sfn.ListExecutionsInput{StateMachineArn: aws.String(in.StateMachineArn)}
	if in.StatusFilter != "" {
		input.StatusFilter = sfntypes.ExecutionStatus(in.StatusFilter)
	}
	if in.MaxResults < 0 || in.MaxResults > 1000 {
		return nil, fmt.Errorf("%w: maxResults must be between 0 and 1000", ErrInvalidArguments)
	}
	input.MaxResults = in.MaxResults
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.StepFunctions().ListExecutions(ctx, input)
}

func (s *StepFunctionsService) describeExecution(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnExecutionArnArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ExecutionArn) == "" {
		return nil, fmt.Errorf("%w: executionArn is required", ErrInvalidArguments)
	}
	return s.proxy.StepFunctions().DescribeExecution(ctx, &sfn.DescribeExecutionInput{ExecutionArn: aws.String(in.ExecutionArn)})
}

func (s *StepFunctionsService) getExecutionHistory(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnGetExecutionHistoryArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ExecutionArn) == "" {
		return nil, fmt.Errorf("%w: executionArn is required", ErrInvalidArguments)
	}
	input := &sfn.GetExecutionHistoryInput{ExecutionArn: aws.String(in.ExecutionArn)}
	if in.MaxResults < 0 || in.MaxResults > 1000 {
		return nil, fmt.Errorf("%w: maxResults must be between 0 and 1000", ErrInvalidArguments)
	}
	input.MaxResults = in.MaxResults
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.ReverseOrder != nil {
		input.ReverseOrder = *in.ReverseOrder
	}
	if in.IncludeExecutionData != nil {
		input.IncludeExecutionData = in.IncludeExecutionData
	}
	return s.proxy.StepFunctions().GetExecutionHistory(ctx, input)
}

func (s *StepFunctionsService) stopExecution(ctx context.Context, args json.RawMessage) (any, error) {
	var in sfnStopExecutionArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ExecutionArn) == "" {
		return nil, fmt.Errorf("%w: executionArn is required", ErrInvalidArguments)
	}
	input := &sfn.StopExecutionInput{ExecutionArn: aws.String(in.ExecutionArn)}
	if in.Cause != "" {
		input.Cause = aws.String(in.Cause)
	}
	if in.Error != "" {
		input.Error = aws.String(in.Error)
	}
	return s.proxy.StepFunctions().StopExecution(ctx, input)
}
