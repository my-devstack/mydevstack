package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func cwDimensionSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":  map[string]any{"type": "string"},
			"value": map[string]any{"type": "string"},
		},
		"required": []string{"name", "value"},
	}
}

var cloudWatchToolOptions = map[string]func() []mcplib.ToolOption{
	"cloudwatch_describe_alarms": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpStringArrayOpt("alarmNames", "Alarm names to describe.", false),
			stringOpt("alarmNamePrefix", "Filter alarms by name prefix.", false),
			stringOpt("stateValue", "Filter alarms by state (OK, ALARM, INSUFFICIENT_DATA).", false),
			stringOpt("actionPrefix", "Filter alarms by action prefix.", false),
			numberOpt("maxRecords", "Maximum number of alarms to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"cloudwatch_put_metric_alarm": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("alarmName", "Alarm name.", true),
			stringOpt("alarmDescription", "Alarm description.", false),
			mcpBoolOpt("actionsEnabled", "Enable alarm actions.", false),
			mcpStringArrayOpt("okActions", "Actions to execute when the alarm enters OK.", false),
			mcpStringArrayOpt("alarmActions", "Actions to execute when the alarm enters ALARM.", false),
			mcpStringArrayOpt("insufficientDataActions", "Actions to execute on insufficient data.", false),
			stringOpt("metricName", "Metric name.", false),
			stringOpt("namespace", "Metric namespace.", false),
			stringOpt("statistic", "Statistic (SampleCount, Average, Sum, Minimum, Maximum).", false),
			stringOpt("extendedStatistic", "Extended statistic (for example p95).", false),
			arrayOpt("dimensions", "Metric dimensions.", false, cwDimensionSchema()),
			numberOpt("period", "Period in seconds.", false),
			stringOpt("unit", "Metric unit.", false),
			numberOpt("evaluationPeriods", "Number of periods to evaluate.", true),
			numberOpt("threshold", "Threshold value.", false),
			stringOpt("comparisonOperator", "Comparison operator.", false),
			stringOpt("treatMissingData", "How to treat missing data.", false),
			numberOpt("datapointsToAlarm", "Number of datapoints required to alarm.", false),
		}
	},
	"cloudwatch_delete_alarms": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{mcpStringArrayOpt("alarmNames", "Alarm names to delete.", true)}
	},
	"cloudwatch_set_alarm_state": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("alarmName", "Alarm name.", true),
			stringOpt("stateValue", "Alarm state (OK, ALARM, INSUFFICIENT_DATA).", true),
			stringOpt("stateReason", "Reason for the state change.", true),
			stringOpt("stateReasonData", "State change details JSON string.", false),
		}
	},
	"cloudwatch_describe_alarm_history": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("alarmName", "Alarm name.", true),
			stringOpt("historyItemType", "History item type (ConfigurationUpdate, StateUpdate, Action).", false),
			stringOpt("startDate", "Start date (RFC3339 or Unix seconds/milliseconds).", false),
			stringOpt("endDate", "End date (RFC3339 or Unix seconds/milliseconds).", false),
			numberOpt("maxRecords", "Maximum number of history items to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
			stringOpt("scanBy", "Sort order (TimestampDescending or TimestampAscending).", false),
		}
	},
	"cloudwatch_list_metrics": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("namespace", "Metric namespace.", false),
			stringOpt("metricName", "Metric name.", false),
			arrayOpt("dimensions", "Dimension filters.", false, cwDimensionSchema()),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"cloudwatch_put_metric_data": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("namespace", "Metric namespace.", true),
			arrayOpt("metricData", "Metric data points to publish.", true, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"metricName":        map[string]any{"type": "string"},
					"dimensions":        map[string]any{"type": "array", "items": cwDimensionSchema()},
					"timestamp":         map[string]any{"type": "string", "description": "RFC3339 or Unix seconds/milliseconds."},
					"value":             map[string]any{"type": "number"},
					"unit":              map[string]any{"type": "string"},
					"storageResolution": map[string]any{"type": "number"},
				},
				"required": []string{"metricName"},
			}),
		}
	},
	"cloudwatch_get_metric_statistics": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("namespace", "Metric namespace.", true),
			stringOpt("metricName", "Metric name.", true),
			stringOpt("startTime", "Start time (RFC3339 or Unix seconds/milliseconds).", true),
			stringOpt("endTime", "End time (RFC3339 or Unix seconds/milliseconds).", true),
			numberOpt("period", "Granularity in seconds.", true),
			mcpStringArrayOpt("statistics", "Statistics to return.", false),
			arrayOpt("dimensions", "Metric dimensions.", false, cwDimensionSchema()),
			stringOpt("unit", "Metric unit.", false),
		}
	},
	"cloudwatch_get_metric_data": func() []mcplib.ToolOption {
		return cwGetMetricDataOptions()
	},
	"cloudwatch_get_metric_data_legacy": func() []mcplib.ToolOption {
		return cwGetMetricDataOptions()
	},
}

func cwGetMetricDataOptions() []mcplib.ToolOption {
	return []mcplib.ToolOption{
		arrayOpt("metricDataQueries", "Metric data queries.", true, map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id": map[string]any{"type": "string"},
				"metricStat": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"metricName": map[string]any{"type": "string"},
						"namespace":  map[string]any{"type": "string"},
						"dimensions": map[string]any{"type": "array", "items": cwDimensionSchema()},
						"period":     map[string]any{"type": "number"},
						"stat":       map[string]any{"type": "string"},
						"unit":       map[string]any{"type": "string"},
					},
					"required": []string{"metricName", "namespace", "period", "stat"},
				},
				"expression": map[string]any{"type": "string"},
				"label":      map[string]any{"type": "string"},
				"returnData": map[string]any{"type": "boolean"},
			},
			"required": []string{"id"},
		}),
		stringOpt("startTime", "Start time (RFC3339 or Unix seconds/milliseconds).", false),
		stringOpt("endTime", "End time (RFC3339 or Unix seconds/milliseconds).", false),
		stringOpt("nextToken", "Pagination token.", false),
		stringOpt("scanBy", "Sort order (TimestampDescending or TimestampAscending).", false),
		numberOpt("maxDatapoints", "Maximum number of datapoints to return.", false),
		mcpObjectOpt("labelOptions", "Label options.", false, map[string]any{
			"timezone": map[string]any{"type": "string"},
		}),
	}
}

// RegisterCloudWatchTools registers all CloudWatch tool definitions.
func RegisterCloudWatchTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(cloudWatchToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "cloudwatch_") {
			continue
		}
		optsFn, ok := cloudWatchToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range cloudWatchToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("CloudWatch MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
