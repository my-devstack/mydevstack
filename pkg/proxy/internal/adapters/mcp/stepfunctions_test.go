package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	sfntypes "github.com/aws/aws-sdk-go-v2/service/sfn/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestStepFunctionsAdapter(t *testing.T) {
	port := mockports.NewStepFunctionsPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{sfn: port}, mcpservice.RegisterStepFunctions, RegisterStepFunctionsTools)
	if len(srv.ToolNames()) != 10 {
		t.Fatalf("registered tools = %d, want 10", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	assertRequired(t, byName["stepfunctions_create_state_machine"], "name", "definition", "roleArn")
	if !*byName["stepfunctions_stop_execution"].Annotations.DestructiveHint {
		t.Error("stop execution should be destructive")
	}

	port.EXPECT().ListStateMachines(mock.Anything, mock.MatchedBy(func(in *sfn.ListStateMachinesInput) bool {
		return in.MaxResults == 25 && aws.ToString(in.NextToken) == "tok"
	})).Return(&sfn.ListStateMachinesOutput{
		StateMachines: []sfntypes.StateMachineListItem{{Name: aws.String("machine")}},
		NextToken:     aws.String("next"),
	}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "stepfunctions_list_state_machines", map[string]any{"maxResults": 25, "nextToken": "tok"}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	port.EXPECT().CreateStateMachine(mock.Anything, mock.MatchedBy(func(in *sfn.CreateStateMachineInput) bool {
		return aws.ToString(in.Name) == "test-sm" && aws.ToString(in.Definition) == "{}"
	})).Return(&sfn.CreateStateMachineOutput{StateMachineArn: aws.String("arn:sm")}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "stepfunctions_create_state_machine", map[string]any{"name": "test-sm", "definition": "{}", "roleArn": "arn:role"}))
	if payload["StateMachineArn"] != "arn:sm" {
		t.Errorf("StateMachineArn = %v", payload["StateMachineArn"])
	}

	res := srv.Invoke(t.Context(), "stepfunctions_create_state_machine", map[string]any{})
	if !res.IsError || resultText(res) != `tool "stepfunctions_create_state_machine": invalid arguments: name is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{sfn: port}, mcpservice.RegisterStepFunctions, RegisterStepFunctionsTools)
	res = roSrv.Invoke(t.Context(), "stepfunctions_delete_state_machine", map[string]any{"stateMachineArn": "arn:sm"})
	if !res.IsError || resultText(res) != `tool "stepfunctions_delete_state_machine": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
