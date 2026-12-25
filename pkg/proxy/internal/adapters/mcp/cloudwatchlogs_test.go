package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	cwltypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestCloudWatchLogsAdapter(t *testing.T) {
	port := mockports.NewCloudWatchLogsPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{cwl: port}, mcpservice.RegisterCloudWatchLogs, RegisterCloudWatchLogsTools)
	if len(srv.ToolNames()) != 10 {
		t.Fatalf("registered tools = %d, want 10", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	assertRequired(t, byName["cloudwatchlogs_create_log_group"], "logGroupName")
	assertRequired(t, byName["cloudwatchlogs_put_retention_policy"], "logGroupName", "retentionInDays")
	if !*byName["cloudwatchlogs_delete_log_group"].Annotations.DestructiveHint {
		t.Error("delete log group should be destructive")
	}

	port.EXPECT().DescribeLogGroups(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.DescribeLogGroupsInput) bool {
		return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.Limit) == 10
	})).Return(&cloudwatchlogs.DescribeLogGroupsOutput{
		LogGroups: []cwltypes.LogGroup{{LogGroupName: aws.String("/test/group")}},
		NextToken: aws.String("next"),
	}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "cloudwatchlogs_describe_log_groups", map[string]any{"nextToken": "tok", "limit": 10}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	port.EXPECT().CreateLogGroup(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.CreateLogGroupInput) bool {
		return aws.ToString(in.LogGroupName) == "/test/group"
	})).Return(&cloudwatchlogs.CreateLogGroupOutput{}, nil)
	adapterJSONMap(t, srv.Invoke(t.Context(), "cloudwatchlogs_create_log_group", map[string]any{"logGroupName": "/test/group"}))

	res := srv.Invoke(t.Context(), "cloudwatchlogs_create_log_group", map[string]any{})
	if !res.IsError || resultText(res) != `tool "cloudwatchlogs_create_log_group": invalid arguments: logGroupName is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	port.EXPECT().DescribeLogGroups(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "cloudwatchlogs_describe_log_groups", map[string]any{})
	if !res.IsError || resultText(res) != `tool "cloudwatchlogs_describe_log_groups": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{cwl: port}, mcpservice.RegisterCloudWatchLogs, RegisterCloudWatchLogsTools)
	res = roSrv.Invoke(t.Context(), "cloudwatchlogs_delete_log_group", map[string]any{"logGroupName": "/test/group"})
	if !res.IsError || resultText(res) != `tool "cloudwatchlogs_delete_log_group": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
