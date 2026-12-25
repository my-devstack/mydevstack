package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	sfntypes "github.com/aws/aws-sdk-go-v2/service/sfn/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newSFNTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.StepFunctionsPort) {
	t.Helper()
	port := mockports.NewStepFunctionsPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterStepFunctions(reg, &mcpAllTestProxy{sfn: port}))
	return reg, port
}

func TestStepFunctions_RegistrationAndTools(t *testing.T) {
	reg, port := newSFNTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 10)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	require.True(t, byName["stepfunctions_list_state_machines"].ReadOnly)
	require.True(t, byName["stepfunctions_get_execution_history"].ReadOnly)
	require.True(t, byName["stepfunctions_delete_state_machine"].Destructive)
	require.True(t, byName["stepfunctions_stop_execution"].Destructive)

	t.Run("list pagination and upstream error", func(t *testing.T) {
		port.EXPECT().ListStateMachines(mock.Anything, mock.MatchedBy(func(in *sfn.ListStateMachinesInput) bool {
			return in.MaxResults == 25 && aws.ToString(in.NextToken) == "tok"
		})).Return(&sfn.ListStateMachinesOutput{
			StateMachines: []sfntypes.StateMachineListItem{{Name: aws.String("machine")}},
			NextToken:     aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "stepfunctions_list_state_machines", `{"maxResults":25,"nextToken":"tok"}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])

		port.EXPECT().ListStateMachines(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "stepfunctions_list_state_machines", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("create validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "stepfunctions_create_state_machine", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
		port.EXPECT().CreateStateMachine(mock.Anything, mock.MatchedBy(func(in *sfn.CreateStateMachineInput) bool {
			return aws.ToString(in.Name) == "test-sm" && aws.ToString(in.Definition) == "{}" && aws.ToString(in.RoleArn) == "arn:role"
		})).Return(&sfn.CreateStateMachineOutput{StateMachineArn: aws.String("arn:sm")}, nil)
		result, err := callTool(t, reg, "stepfunctions_create_state_machine", `{"name":"test-sm","definition":"{}","roleArn":"arn:role"}`)
		require.NoError(t, err)
		require.Equal(t, "arn:sm", asJSONMap(t, result)["StateMachineArn"])
	})

	t.Run("read-only blocks stopExecution", func(t *testing.T) {
		ro, _ := newSFNTestRegistry(t, true)
		_, err := callTool(t, ro, "stepfunctions_stop_execution", `{"executionArn":"arn:exec"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
	_ = ports.ProxyService(nil)
}
