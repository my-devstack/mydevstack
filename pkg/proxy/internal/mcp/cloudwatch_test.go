package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newCWTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.CloudWatchPort) {
	t.Helper()
	port := mockports.NewCloudWatchPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterCloudWatch(reg, &mcpAllTestProxy{cw: port}))
	return reg, port
}

func TestCloudWatch_RegistrationAndTools(t *testing.T) {
	reg, port := newCWTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 10)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	require.True(t, byName["cloudwatch_get_metric_data"].ReadOnly)
	require.True(t, byName["cloudwatch_get_metric_data_legacy"].ReadOnly)
	require.True(t, byName["cloudwatch_delete_alarms"].Destructive)
	require.Equal(t, "getMetricDataLegacy", byName["cloudwatch_get_metric_data_legacy"].OperationID)

	t.Run("describe pagination and upstream error", func(t *testing.T) {
		port.EXPECT().DescribeAlarms(mock.Anything, mock.MatchedBy(func(in *cloudwatch.DescribeAlarmsInput) bool {
			return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxRecords) == 20
		})).Return(&cloudwatch.DescribeAlarmsOutput{
			MetricAlarms: []cwtypes.MetricAlarm{{AlarmName: aws.String("test-alarm")}},
			NextToken:    aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "cloudwatch_describe_alarms", `{"nextToken":"tok","maxRecords":20}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])

		port.EXPECT().DescribeAlarms(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "cloudwatch_describe_alarms", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("put alarm validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "cloudwatch_put_metric_alarm", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "alarmName is required")
		port.EXPECT().PutMetricAlarm(mock.Anything, mock.MatchedBy(func(in *cloudwatch.PutMetricAlarmInput) bool {
			return aws.ToString(in.AlarmName) == "test-alarm" && aws.ToInt32(in.EvaluationPeriods) == 2
		})).Return(&cloudwatch.PutMetricAlarmOutput{}, nil)
		_, err = callTool(t, reg, "cloudwatch_put_metric_alarm", `{"alarmName":"test-alarm","evaluationPeriods":2}`)
		require.NoError(t, err)
	})

	t.Run("legacy metric data calls GetMetricData", func(t *testing.T) {
		port.EXPECT().GetMetricData(mock.Anything, mock.MatchedBy(func(in *cloudwatch.GetMetricDataInput) bool {
			return len(in.MetricDataQueries) == 1 && aws.ToString(in.MetricDataQueries[0].Id) == "m1"
		})).Return(&cloudwatch.GetMetricDataOutput{}, nil)
		_, err := callTool(t, reg, "cloudwatch_get_metric_data_legacy", `{"metricDataQueries":[{"id":"m1","expression":"m1"}]}`)
		require.NoError(t, err)
	})

	t.Run("read-only blocks deleteAlarms", func(t *testing.T) {
		ro, _ := newCWTestRegistry(t, true)
		_, err := callTool(t, ro, "cloudwatch_delete_alarms", `{"alarmNames":["a"]}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}
