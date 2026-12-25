package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestCloudWatchAdapter(t *testing.T) {
	port := mockports.NewCloudWatchPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{cw: port}, mcpservice.RegisterCloudWatch, RegisterCloudWatchTools)
	if len(srv.ToolNames()) != 10 {
		t.Fatalf("registered tools = %d, want 10", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	if _, ok := byName["cloudwatch_get_metric_data_legacy"]; !ok {
		t.Fatal("missing cloudwatch_get_metric_data_legacy")
	}
	assertRequired(t, byName["cloudwatch_put_metric_alarm"], "alarmName", "evaluationPeriods")
	assertRequired(t, byName["cloudwatch_set_alarm_state"], "alarmName", "stateValue", "stateReason")
	if !*byName["cloudwatch_delete_alarms"].Annotations.DestructiveHint {
		t.Error("delete alarms should be destructive")
	}

	port.EXPECT().DescribeAlarms(mock.Anything, mock.MatchedBy(func(in *cloudwatch.DescribeAlarmsInput) bool {
		return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxRecords) == 20
	})).Return(&cloudwatch.DescribeAlarmsOutput{
		MetricAlarms: []cwtypes.MetricAlarm{{AlarmName: aws.String("test-alarm")}},
		NextToken:    aws.String("next"),
	}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "cloudwatch_describe_alarms", map[string]any{"nextToken": "tok", "maxRecords": 20}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	port.EXPECT().PutMetricAlarm(mock.Anything, mock.MatchedBy(func(in *cloudwatch.PutMetricAlarmInput) bool {
		return aws.ToString(in.AlarmName) == "test-alarm" && aws.ToInt32(in.EvaluationPeriods) == 2
	})).Return(&cloudwatch.PutMetricAlarmOutput{}, nil)
	adapterJSONMap(t, srv.Invoke(t.Context(), "cloudwatch_put_metric_alarm", map[string]any{"alarmName": "test-alarm", "evaluationPeriods": 2}))

	port.EXPECT().GetMetricData(mock.Anything, mock.MatchedBy(func(in *cloudwatch.GetMetricDataInput) bool {
		return len(in.MetricDataQueries) == 1 && aws.ToString(in.MetricDataQueries[0].Id) == "m1"
	})).Return(&cloudwatch.GetMetricDataOutput{}, nil)
	adapterJSONMap(t, srv.Invoke(t.Context(), "cloudwatch_get_metric_data_legacy", map[string]any{
		"metricDataQueries": []any{map[string]any{"id": "m1", "expression": "m1"}},
	}))

	res := srv.Invoke(t.Context(), "cloudwatch_put_metric_alarm", map[string]any{})
	if !res.IsError || resultText(res) != `tool "cloudwatch_put_metric_alarm": invalid arguments: alarmName is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	port.EXPECT().DescribeAlarms(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "cloudwatch_describe_alarms", map[string]any{})
	if !res.IsError || resultText(res) != `tool "cloudwatch_describe_alarms": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{cw: port}, mcpservice.RegisterCloudWatch, RegisterCloudWatchTools)
	res = roSrv.Invoke(t.Context(), "cloudwatch_delete_alarms", map[string]any{"alarmNames": []any{"a"}})
	if !res.IsError || resultText(res) != `tool "cloudwatch_delete_alarms": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
