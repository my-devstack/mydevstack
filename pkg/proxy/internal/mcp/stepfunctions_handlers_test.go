package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestStepFunctions_Handlers(t *testing.T) {
	reg, port := newSFNTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"stepfunctions_list_state_machines", `{"maxResults":-1}`, "maxResults must be between 0 and 1000"},
		{"stepfunctions_list_state_machines", `{"maxResults":1001}`, "maxResults must be between 0 and 1000"},
		{"stepfunctions_create_state_machine", `{}`, "name is required"},
		{"stepfunctions_create_state_machine", `{"name":"sm"}`, "definition is required"},
		{"stepfunctions_create_state_machine", `{"name":"sm","definition":"{}"}`, "roleArn is required"},
		{"stepfunctions_describe_state_machine", `{}`, "stateMachineArn is required"},
		{"stepfunctions_update_state_machine", `{}`, "stateMachineArn is required"},
		{"stepfunctions_delete_state_machine", `{}`, "stateMachineArn is required"},
		{"stepfunctions_start_execution", `{}`, "stateMachineArn is required"},
		{"stepfunctions_list_executions", `{}`, "stateMachineArn is required"},
		{"stepfunctions_list_executions", `{"stateMachineArn":"arn:sm","maxResults":1001}`, "maxResults must be between 0 and 1000"},
		{"stepfunctions_describe_execution", `{}`, "executionArn is required"},
		{"stepfunctions_get_execution_history", `{}`, "executionArn is required"},
		{"stepfunctions_get_execution_history", `{"executionArn":"arn:exec","maxResults":-1}`, "maxResults must be between 0 and 1000"},
		{"stepfunctions_stop_execution", `{}`, "executionArn is required"},
	}
	for _, tc := range validation {
		t.Run("invalid_"+tc.name+"_"+tc.want, func(t *testing.T) {
			_, err := callTool(t, reg, tc.name, tc.args)
			require.Error(t, err)
			require.Contains(t, ErrorText(err), tc.want)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindInvalidArguments, toolErr.Kind)
		})
	}

	t.Run("success handlers", func(t *testing.T) {
		port.EXPECT().ListStateMachines(mock.Anything, mock.MatchedBy(func(in *sfn.ListStateMachinesInput) bool {
			return in.MaxResults == 50 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "stepfunctions_list_state_machines", `{"maxResults":50,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().CreateStateMachine(mock.Anything, mock.MatchedBy(func(in *sfn.CreateStateMachineInput) bool {
			return aws.ToString(in.Name) == "sm" && aws.ToString(in.Definition) == "{}" &&
				aws.ToString(in.RoleArn) == "arn:role" && string(in.Type) == "EXPRESS" &&
				in.Publish && aws.ToString(in.VersionDescription) == "v1"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_create_state_machine", `{"name":"sm","definition":"{}","roleArn":"arn:role","type":"EXPRESS","publish":true,"versionDescription":"v1"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeStateMachine(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_describe_state_machine", `{"stateMachineArn":"arn:sm"}`)
		require.NoError(t, err)

		port.EXPECT().UpdateStateMachine(mock.Anything, mock.MatchedBy(func(in *sfn.UpdateStateMachineInput) bool {
			return aws.ToString(in.StateMachineArn) == "arn:sm" && aws.ToString(in.Definition) == "{}" &&
				aws.ToString(in.RoleArn) == "arn:role" && in.Publish &&
				aws.ToString(in.VersionDescription) == "v2"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_update_state_machine", `{"stateMachineArn":"arn:sm","definition":"{}","roleArn":"arn:role","publish":true,"versionDescription":"v2"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteStateMachine(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_delete_state_machine", `{"stateMachineArn":"arn:sm"}`)
		require.NoError(t, err)

		port.EXPECT().StartExecution(mock.Anything, mock.MatchedBy(func(in *sfn.StartExecutionInput) bool {
			return aws.ToString(in.StateMachineArn) == "arn:sm" && aws.ToString(in.Name) == "exec" &&
				aws.ToString(in.Input) == "{}" && aws.ToString(in.TraceHeader) == "trace"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_start_execution", `{"stateMachineArn":"arn:sm","name":"exec","input":"{}","traceHeader":"trace"}`)
		require.NoError(t, err)

		port.EXPECT().ListExecutions(mock.Anything, mock.MatchedBy(func(in *sfn.ListExecutionsInput) bool {
			return aws.ToString(in.StateMachineArn) == "arn:sm" && string(in.StatusFilter) == "RUNNING" &&
				in.MaxResults == 25 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_list_executions", `{"stateMachineArn":"arn:sm","statusFilter":"RUNNING","maxResults":25,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeExecution(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_describe_execution", `{"executionArn":"arn:exec"}`)
		require.NoError(t, err)

		port.EXPECT().GetExecutionHistory(mock.Anything, mock.MatchedBy(func(in *sfn.GetExecutionHistoryInput) bool {
			return aws.ToString(in.ExecutionArn) == "arn:exec" && in.MaxResults == 10 &&
				aws.ToString(in.NextToken) == "tok" && in.ReverseOrder &&
				in.IncludeExecutionData != nil && *in.IncludeExecutionData
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_get_execution_history", `{"executionArn":"arn:exec","maxResults":10,"nextToken":"tok","reverseOrder":true,"includeExecutionData":true}`)
		require.NoError(t, err)

		port.EXPECT().StopExecution(mock.Anything, mock.MatchedBy(func(in *sfn.StopExecutionInput) bool {
			return aws.ToString(in.ExecutionArn) == "arn:exec" && aws.ToString(in.Cause) == "cause" && aws.ToString(in.Error) == "err"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "stepfunctions_stop_execution", `{"executionArn":"arn:exec","cause":"cause","error":"err"}`)
		require.NoError(t, err)
	})
}
