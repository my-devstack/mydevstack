package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCloudWatchLogs_Handlers(t *testing.T) {
	reg, port := newCWLTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"cloudwatchlogs_describe_log_groups", `{"limit":0}`, "limit must be between 1 and 50"},
		{"cloudwatchlogs_describe_log_groups", `{"limit":51}`, "limit must be between 1 and 50"},
		{"cloudwatchlogs_create_log_group", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_delete_log_group", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_put_retention_policy", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_put_retention_policy", `{"logGroupName":"g"}`, "retentionInDays is required and must be positive"},
		{"cloudwatchlogs_put_retention_policy", `{"logGroupName":"g","retentionInDays":0}`, "retentionInDays is required and must be positive"},
		{"cloudwatchlogs_describe_log_streams", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_describe_log_streams", `{"logGroupName":"g","limit":0}`, "limit must be between 1 and 50"},
		{"cloudwatchlogs_create_log_stream", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_create_log_stream", `{"logGroupName":"g"}`, "logStreamName is required"},
		{"cloudwatchlogs_put_log_events", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_put_log_events", `{"logGroupName":"g"}`, "logStreamName is required"},
		{"cloudwatchlogs_put_log_events", `{"logGroupName":"g","logStreamName":"s"}`, "logEvents is required"},
		{"cloudwatchlogs_put_log_events", `{"logGroupName":"g","logStreamName":"s","logEvents":[{"timestamp":1}]}`, "logEvents[0].message is required"},
		{"cloudwatchlogs_put_log_events", `{"logGroupName":"g","logStreamName":"s","logEvents":[{"message":"m"}]}`, "logEvents[0].timestamp is required"},
		{"cloudwatchlogs_get_log_events", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_get_log_events", `{"logGroupName":"g"}`, "logStreamName is required"},
		{"cloudwatchlogs_get_log_events", `{"logGroupName":"g","logStreamName":"s","limit":0}`, "limit must be between 1 and 10000"},
		{"cloudwatchlogs_get_log_events", `{"logGroupName":"g","logStreamName":"s","limit":10001}`, "limit must be between 1 and 10000"},
		{"cloudwatchlogs_put_metric_filter", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_put_metric_filter", `{"logGroupName":"g"}`, "filterName is required"},
		{"cloudwatchlogs_put_metric_filter", `{"logGroupName":"g","filterName":"f"}`, "filterPattern is required"},
		{"cloudwatchlogs_put_metric_filter", `{"logGroupName":"g","filterName":"f","filterPattern":"p"}`, "metricTransformations is required"},
		{"cloudwatchlogs_put_metric_filter", `{"logGroupName":"g","filterName":"f","filterPattern":"p","metricTransformations":[{}]}`, "metricTransformations[0] requires metricName, metricNamespace and metricValue"},
		{"cloudwatchlogs_describe_metric_filters", `{}`, "logGroupName is required"},
		{"cloudwatchlogs_describe_metric_filters", `{"logGroupName":"g","limit":51}`, "limit must be between 1 and 50"},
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
		port.EXPECT().DescribeLogGroups(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.DescribeLogGroupsInput) bool {
			return aws.ToString(in.LogGroupNamePrefix) == "/aws/" && aws.ToInt32(in.Limit) == 10 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudwatchlogs_describe_log_groups", `{"logGroupNamePrefix":"/aws/","limit":10,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().CreateLogGroup(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.CreateLogGroupInput) bool {
			return aws.ToString(in.LogGroupName) == "/aws/g" && aws.ToString(in.KmsKeyId) == "key" &&
				in.Tags["env"] == "dev" && string(in.LogGroupClass) == "STANDARD"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_create_log_group", `{"logGroupName":"/aws/g","kmsKeyId":"key","tags":{"env":"dev"},"logGroupClass":"STANDARD"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteLogGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_delete_log_group", `{"logGroupName":"/aws/g"}`)
		require.NoError(t, err)

		port.EXPECT().PutRetentionPolicy(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_put_retention_policy", `{"logGroupName":"/aws/g","retentionInDays":30}`)
		require.NoError(t, err)

		port.EXPECT().DescribeLogStreams(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.DescribeLogStreamsInput) bool {
			return aws.ToString(in.LogGroupName) == "/aws/g" && aws.ToString(in.LogStreamNamePrefix) == "pre" &&
				string(in.OrderBy) == "LastEventTime" && in.Descending != nil && aws.ToInt32(in.Limit) == 20 &&
				aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_describe_log_streams", `{"logGroupName":"/aws/g","logStreamNamePrefix":"pre","orderBy":"LastEventTime","descending":true,"limit":20,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_create_log_stream", `{"logGroupName":"/aws/g","logStreamName":"s1"}`)
		require.NoError(t, err)

		port.EXPECT().PutLogEvents(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.PutLogEventsInput) bool {
			return aws.ToString(in.LogGroupName) == "/aws/g" && aws.ToString(in.LogStreamName) == "s1" &&
				aws.ToString(in.SequenceToken) == "seq" && len(in.LogEvents) == 1 &&
				aws.ToString(in.LogEvents[0].Message) == "hello" && aws.ToInt64(in.LogEvents[0].Timestamp) == 1700000000000
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_put_log_events", `{"logGroupName":"/aws/g","logStreamName":"s1","sequenceToken":"seq","logEvents":[{"timestamp":1700000000000,"message":"hello"}]}`)
		require.NoError(t, err)

		port.EXPECT().GetLogEvents(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.GetLogEventsInput) bool {
			return aws.ToString(in.LogGroupName) == "/aws/g" && aws.ToString(in.LogStreamName) == "s1" &&
				in.StartTime != nil && in.EndTime != nil && aws.ToInt32(in.Limit) == 100 &&
				aws.ToString(in.NextToken) == "tok" && in.StartFromHead != nil
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_get_log_events", `{"logGroupName":"/aws/g","logStreamName":"s1","startTime":1700000000000,"endTime":1700000100000,"limit":100,"nextToken":"tok","startFromHead":true}`)
		require.NoError(t, err)

		port.EXPECT().PutMetricFilter(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.PutMetricFilterInput) bool {
			return aws.ToString(in.LogGroupName) == "/aws/g" && aws.ToString(in.FilterName) == "errors" &&
				aws.ToString(in.FilterPattern) == "ERROR" && len(in.MetricTransformations) == 1 &&
				aws.ToString(in.MetricTransformations[0].MetricName) == "ErrorCount" &&
				aws.ToString(in.MetricTransformations[0].MetricNamespace) == "app" &&
				aws.ToString(in.MetricTransformations[0].MetricValue) == "1" &&
				in.MetricTransformations[0].DefaultValue != nil && string(in.MetricTransformations[0].Unit) == "Count"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_put_metric_filter", `{"logGroupName":"/aws/g","filterName":"errors","filterPattern":"ERROR","metricTransformations":[{"metricName":"ErrorCount","metricNamespace":"app","metricValue":"1","defaultValue":0,"unit":"Count"}]}`)
		require.NoError(t, err)

		port.EXPECT().DescribeMetricFilters(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.DescribeMetricFiltersInput) bool {
			return aws.ToString(in.LogGroupName) == "/aws/g" && aws.ToString(in.FilterNamePrefix) == "err" &&
				aws.ToInt32(in.Limit) == 10 && aws.ToString(in.NextToken) == "tok" &&
				aws.ToString(in.MetricName) == "ErrorCount" && aws.ToString(in.MetricNamespace) == "app"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudwatchlogs_describe_metric_filters", `{"logGroupName":"/aws/g","filterNamePrefix":"err","limit":10,"nextToken":"tok","metricName":"ErrorCount","metricNamespace":"app"}`)
		require.NoError(t, err)
	})
}
