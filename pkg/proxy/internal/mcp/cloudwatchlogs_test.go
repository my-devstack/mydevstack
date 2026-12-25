package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	cwltypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newCWLTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.CloudWatchLogsPort) {
	t.Helper()
	port := mockports.NewCloudWatchLogsPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterCloudWatchLogs(reg, &mcpAllTestProxy{cwl: port}))
	return reg, port
}

func TestCloudWatchLogs_RegistrationAndTools(t *testing.T) {
	reg, port := newCWLTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 10)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	require.True(t, byName["cloudwatchlogs_describe_log_groups"].ReadOnly)
	require.True(t, byName["cloudwatchlogs_describe_log_streams"].ReadOnly)
	require.True(t, byName["cloudwatchlogs_delete_log_group"].Destructive)
	require.False(t, byName["cloudwatchlogs_put_log_events"].ReadOnly)

	t.Run("describe pagination and upstream error", func(t *testing.T) {
		port.EXPECT().DescribeLogGroups(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.DescribeLogGroupsInput) bool {
			return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.Limit) == 10
		})).Return(&cloudwatchlogs.DescribeLogGroupsOutput{
			LogGroups: []cwltypes.LogGroup{{LogGroupName: aws.String("/test/group")}},
			NextToken: aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "cloudwatchlogs_describe_log_groups", `{"nextToken":"tok","limit":10}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])

		port.EXPECT().DescribeLogGroups(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "cloudwatchlogs_describe_log_groups", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("create validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "cloudwatchlogs_create_log_group", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "logGroupName is required")
		port.EXPECT().CreateLogGroup(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.CreateLogGroupInput) bool {
			return aws.ToString(in.LogGroupName) == "/test/group"
		})).Return(&cloudwatchlogs.CreateLogGroupOutput{}, nil)
		_, err = callTool(t, reg, "cloudwatchlogs_create_log_group", `{"logGroupName":"/test/group"}`)
		require.NoError(t, err)
	})

	t.Run("read-only blocks delete", func(t *testing.T) {
		ro, _ := newCWLTestRegistry(t, true)
		_, err := callTool(t, ro, "cloudwatchlogs_delete_log_group", `{"logGroupName":"/test/group"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}
