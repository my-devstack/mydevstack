package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

var cloudWatchLogsToolOptions = map[string]func() []mcplib.ToolOption{
	"cloudwatchlogs_describe_log_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupNamePrefix", "Filter log groups by name prefix.", false),
			numberOpt("limit", "Maximum number of log groups to return (1-50).", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"cloudwatchlogs_create_log_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("kmsKeyId", "KMS key ID for encryption.", false),
			mcpStringMapOpt("tags", "Log group tags key/value pairs.", false),
			stringOpt("logGroupClass", "Log group class (STANDARD or INFREQUENT_ACCESS).", false),
		}
	},
	"cloudwatchlogs_delete_log_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("logGroupName", "Log group name.", true)}
	},
	"cloudwatchlogs_put_retention_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			numberOpt("retentionInDays", "Retention period in days.", true),
		}
	},
	"cloudwatchlogs_describe_log_streams": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("logStreamNamePrefix", "Filter log streams by name prefix.", false),
			stringOpt("orderBy", "Order streams by LogStreamName or LastEventTime.", false),
			mcpBoolOpt("descending", "Return streams in descending order.", false),
			numberOpt("limit", "Maximum number of streams to return (1-50).", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"cloudwatchlogs_create_log_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("logStreamName", "Log stream name.", true),
		}
	},
	"cloudwatchlogs_put_log_events": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("logStreamName", "Log stream name.", true),
			arrayOpt("logEvents", "Log events to write.", true, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"timestamp": map[string]any{"type": "number", "description": "Event time in Unix milliseconds."},
					"message":   map[string]any{"type": "string"},
				},
				"required": []string{"timestamp", "message"},
			}),
			stringOpt("sequenceToken", "Sequence token.", false),
		}
	},
	"cloudwatchlogs_get_log_events": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("logStreamName", "Log stream name.", true),
			numberOpt("startTime", "Start time in Unix milliseconds.", false),
			numberOpt("endTime", "End time in Unix milliseconds.", false),
			numberOpt("limit", "Maximum number of events to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
			mcpBoolOpt("startFromHead", "Start reading from the head of the stream.", false),
		}
	},
	"cloudwatchlogs_put_metric_filter": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("filterName", "Metric filter name.", true),
			stringOpt("filterPattern", "Filter pattern.", true),
			arrayOpt("metricTransformations", "Metric transformations.", true, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"metricName":      map[string]any{"type": "string"},
					"metricNamespace": map[string]any{"type": "string"},
					"metricValue":     map[string]any{"type": "string"},
					"defaultValue":    map[string]any{"type": "number"},
					"unit":            map[string]any{"type": "string"},
				},
				"required": []string{"metricName", "metricNamespace", "metricValue"},
			}),
		}
	},
	"cloudwatchlogs_describe_metric_filters": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("logGroupName", "Log group name.", true),
			stringOpt("filterNamePrefix", "Filter metric filters by name prefix.", false),
			numberOpt("limit", "Maximum number of metric filters to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
			stringOpt("metricName", "Filter by metric name.", false),
			stringOpt("metricNamespace", "Filter by metric namespace.", false),
		}
	},
}

// RegisterCloudWatchLogsTools registers all CloudWatch Logs tool definitions.
func RegisterCloudWatchLogsTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(cloudWatchLogsToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "cloudwatchlogs_") {
			continue
		}
		optsFn, ok := cloudWatchLogsToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range cloudWatchLogsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("CloudWatch Logs MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
