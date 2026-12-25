package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCloudWatch_Handlers(t *testing.T) {
	reg, port := newCWTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"cloudwatch_describe_alarms", `{"maxRecords":0}`, "maxRecords must be positive"},
		{"cloudwatch_put_metric_alarm", `{}`, "alarmName is required"},
		{"cloudwatch_put_metric_alarm", `{"alarmName":"a"}`, "evaluationPeriods is required and must be positive"},
		{"cloudwatch_put_metric_alarm", `{"alarmName":"a","evaluationPeriods":0}`, "evaluationPeriods is required and must be positive"},
		{"cloudwatch_put_metric_alarm", `{"alarmName":"a","evaluationPeriods":2,"dimensions":[{"name":"","value":"v"}]}`, "dimensions require name and value"},
		{"cloudwatch_delete_alarms", `{}`, "alarmNames is required"},
		{"cloudwatch_delete_alarms", `{"alarmNames":["a",""]}`, "alarmNames[1] is required"},
		{"cloudwatch_set_alarm_state", `{}`, "alarmName is required"},
		{"cloudwatch_set_alarm_state", `{"alarmName":"a"}`, "stateValue is required"},
		{"cloudwatch_set_alarm_state", `{"alarmName":"a","stateValue":"OK"}`, "stateReason is required"},
		{"cloudwatch_describe_alarm_history", `{}`, "alarmName is required"},
		{"cloudwatch_describe_alarm_history", `{"alarmName":"a","startDate":"bad"}`, "startDate:"},
		{"cloudwatch_describe_alarm_history", `{"alarmName":"a","endDate":"bad"}`, "endDate:"},
		{"cloudwatch_list_metrics", `{"dimensions":[{"name":"","value":"v"}]}`, "dimensions require name"},
		{"cloudwatch_put_metric_data", `{}`, "namespace is required"},
		{"cloudwatch_put_metric_data", `{"namespace":"ns"}`, "metricData is required"},
		{"cloudwatch_put_metric_data", `{"namespace":"ns","metricData":[{}]}`, "metricData[0].metricName is required"},
		{"cloudwatch_put_metric_data", `{"namespace":"ns","metricData":[{"metricName":"m"}]}`, "metricData[0].value is required"},
		{"cloudwatch_put_metric_data", `{"namespace":"ns","metricData":[{"metricName":"m","value":1,"dimensions":[{"name":"","value":"v"}]}]}`, "metricData[0].dimensions require name and value"},
		{"cloudwatch_put_metric_data", `{"namespace":"ns","metricData":[{"metricName":"m","value":1,"timestamp":"bad"}]}`, "metricData[0].timestamp:"},
		{"cloudwatch_get_metric_statistics", `{}`, "namespace and metricName are required"},
		{"cloudwatch_get_metric_statistics", `{"namespace":"ns","metricName":"m"}`, "startTime, endTime and period are required"},
		{"cloudwatch_get_metric_statistics", `{"namespace":"ns","metricName":"m","startTime":"bad","endTime":"2024-01-01T00:00:00Z","period":60}`, "startTime:"},
		{"cloudwatch_get_metric_statistics", `{"namespace":"ns","metricName":"m","startTime":"2024-01-01T00:00:00Z","endTime":"bad","period":60}`, "endTime:"},
		{"cloudwatch_get_metric_statistics", `{"namespace":"ns","metricName":"m","startTime":"2024-01-01T00:00:00Z","endTime":"2024-01-01T01:00:00Z","period":0}`, "period must be positive"},
		{"cloudwatch_get_metric_statistics", `{"namespace":"ns","metricName":"m","startTime":"2024-01-01T00:00:00Z","endTime":"2024-01-01T01:00:00Z","period":60,"dimensions":[{"name":"","value":"v"}]}`, "dimensions require name and value"},
		{"cloudwatch_get_metric_data", `{}`, "metricDataQueries is required"},
		{"cloudwatch_get_metric_data", `{"metricDataQueries":[{}]}`, "metricDataQueries[0].id is required"},
		{"cloudwatch_get_metric_data", `{"metricDataQueries":[{"id":"q","metricStat":{}}]}`, "metricDataQueries[0].metricStat requires metricName, namespace, period and stat"},
		{"cloudwatch_get_metric_data", `{"metricDataQueries":[{"id":"q","metricStat":{"metricName":"m","namespace":"ns","period":60,"stat":"Average","dimensions":[{"name":"","value":"v"}]}}]}`, "metricDataQueries[0].metricStat.dimensions requires name and value"},
		{"cloudwatch_get_metric_data", `{"metricDataQueries":[{"id":"q"}]}`, "metricDataQueries[0] requires metricStat or expression"},
		{"cloudwatch_get_metric_data", `{"metricDataQueries":[{"id":"q","expression":"m"}],"startTime":"bad"}`, "startTime:"},
		{"cloudwatch_get_metric_data", `{"metricDataQueries":[{"id":"q","expression":"m"}],"endTime":"bad"}`, "endTime:"},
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
		port.EXPECT().DescribeAlarms(mock.Anything, mock.MatchedBy(func(in *cloudwatch.DescribeAlarmsInput) bool {
			return len(in.AlarmNames) == 1 && aws.ToString(in.AlarmNamePrefix) == "pre" &&
				string(in.StateValue) == "ALARM" && aws.ToString(in.ActionPrefix) == "arn" &&
				aws.ToInt32(in.MaxRecords) == 10 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudwatch_describe_alarms", `{"alarmNames":["a"],"alarmNamePrefix":"pre","stateValue":"ALARM","actionPrefix":"arn","maxRecords":10,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().PutMetricAlarm(mock.Anything, mock.MatchedBy(func(in *cloudwatch.PutMetricAlarmInput) bool {
			return aws.ToString(in.AlarmName) == "a" && aws.ToInt32(in.EvaluationPeriods) == 2 &&
				aws.ToString(in.AlarmDescription) == "d" && in.ActionsEnabled != nil &&
				len(in.OKActions) == 1 && len(in.AlarmActions) == 1 && len(in.InsufficientDataActions) == 1 &&
				aws.ToString(in.MetricName) == "m" && aws.ToString(in.Namespace) == "ns" &&
				string(in.Statistic) == "Average" && aws.ToString(in.ExtendedStatistic) == "p99" &&
				len(in.Dimensions) == 1 && aws.ToInt32(in.Period) == 60 && string(in.Unit) == "Count" &&
				in.Threshold != nil && string(in.ComparisonOperator) == "GreaterThanThreshold" &&
				aws.ToString(in.TreatMissingData) == "missing" && aws.ToInt32(in.DatapointsToAlarm) == 1
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_put_metric_alarm", `{"alarmName":"a","evaluationPeriods":2,"alarmDescription":"d","actionsEnabled":true,"okActions":["arn:ok"],"alarmActions":["arn:alarm"],"insufficientDataActions":["arn:ins"],"metricName":"m","namespace":"ns","statistic":"Average","extendedStatistic":"p99","dimensions":[{"name":"InstanceId","value":"i-1"}],"period":60,"unit":"Count","threshold":10,"comparisonOperator":"GreaterThanThreshold","treatMissingData":"missing","datapointsToAlarm":1}`)
		require.NoError(t, err)

		port.EXPECT().DeleteAlarms(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_delete_alarms", `{"alarmNames":["a","b"]}`)
		require.NoError(t, err)

		port.EXPECT().SetAlarmState(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_set_alarm_state", `{"alarmName":"a","stateValue":"OK","stateReason":"r","stateReasonData":"{}"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeAlarmHistory(mock.Anything, mock.MatchedBy(func(in *cloudwatch.DescribeAlarmHistoryInput) bool {
			return aws.ToString(in.AlarmName) == "a" && string(in.HistoryItemType) == "StateUpdate" &&
				in.StartDate != nil && in.EndDate != nil && aws.ToInt32(in.MaxRecords) == 5 &&
				aws.ToString(in.NextToken) == "tok" && string(in.ScanBy) == "TimestampDescending"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_describe_alarm_history", `{"alarmName":"a","historyItemType":"StateUpdate","startDate":"2024-01-01T00:00:00Z","endDate":"2024-01-01T01:00:00Z","maxRecords":5,"nextToken":"tok","scanBy":"TimestampDescending"}`)
		require.NoError(t, err)

		port.EXPECT().ListMetrics(mock.Anything, mock.MatchedBy(func(in *cloudwatch.ListMetricsInput) bool {
			return aws.ToString(in.Namespace) == "ns" && aws.ToString(in.MetricName) == "m" &&
				len(in.Dimensions) == 2 && in.Dimensions[1].Value == nil && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_list_metrics", `{"namespace":"ns","metricName":"m","dimensions":[{"name":"InstanceId","value":"i-1"},{"name":"Env"}],"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().PutMetricData(mock.Anything, mock.MatchedBy(func(in *cloudwatch.PutMetricDataInput) bool {
			return aws.ToString(in.Namespace) == "ns" && len(in.MetricData) == 1 &&
				in.MetricData[0].Timestamp != nil && string(in.MetricData[0].Unit) == "Count" &&
				aws.ToInt32(in.MetricData[0].StorageResolution) == 1 && len(in.MetricData[0].Dimensions) == 1
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_put_metric_data", `{"namespace":"ns","metricData":[{"metricName":"m","value":1,"dimensions":[{"name":"InstanceId","value":"i-1"}],"timestamp":"2024-01-01T00:00:00Z","unit":"Count","storageResolution":1}]}`)
		require.NoError(t, err)

		port.EXPECT().GetMetricStatistics(mock.Anything, mock.MatchedBy(func(in *cloudwatch.GetMetricStatisticsInput) bool {
			return aws.ToString(in.Namespace) == "ns" && aws.ToString(in.MetricName) == "m" &&
				aws.ToInt32(in.Period) == 60 && len(in.Statistics) == 1 &&
				len(in.Dimensions) == 1 && string(in.Unit) == "Count"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_get_metric_statistics", `{"namespace":"ns","metricName":"m","startTime":"2024-01-01T00:00:00Z","endTime":"2024-01-01T01:00:00Z","period":60,"statistics":["Average"],"dimensions":[{"name":"InstanceId","value":"i-1"}],"unit":"Count"}`)
		require.NoError(t, err)

		port.EXPECT().GetMetricData(mock.Anything, mock.MatchedBy(func(in *cloudwatch.GetMetricDataInput) bool {
			return len(in.MetricDataQueries) == 2 &&
				in.StartTime != nil && in.EndTime != nil &&
				aws.ToString(in.NextToken) == "tok" && string(in.ScanBy) == "TimestampAscending" &&
				aws.ToInt32(in.MaxDatapoints) == 100 && in.LabelOptions != nil &&
				aws.ToString(in.LabelOptions.Timezone) == "UTC"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatch_get_metric_data", `{"metricDataQueries":[{"id":"q1","metricStat":{"metricName":"m","namespace":"ns","period":60,"stat":"Average","unit":"Count","dimensions":[{"name":"InstanceId","value":"i-1"}]},"label":"L","returnData":true},{"id":"q2","expression":"m1+m2"}],"startTime":"2024-01-01T00:00:00Z","endTime":"2024-01-01T01:00:00Z","nextToken":"tok","scanBy":"TimestampAscending","maxDatapoints":100,"labelOptions":{"timezone":"UTC"}}`)
		require.NoError(t, err)
	})
}
