package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// kinesisToolOptions holds the typed input schema for every kinesis tool. Tool names
// match mcpservice.NamespacedToolName("kinesis", operationId).
var kinesisToolOptions = map[string]func() []mcplib.ToolOption{
	"kinesis_list_streams": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("exclusiveStartStreamName", "Parameter exclusiveStartStreamName.", false),
			numberOpt("limit", "Parameter limit.", false),
		}
	},
	"kinesis_create_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Parameter streamName.", true),
			numberOpt("shardCount", "Number of shards for the stream (PROVISIONED mode)", false),
			mskObjectOpt("streamModeDetails", "Parameter streamModeDetails.", false),
		}
	},
	"kinesis_delete_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
		}
	},
	"kinesis_describe_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
		}
	},
	"kinesis_describe_stream_summary": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
		}
	},
	"kinesis_list_shards": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			stringOpt("exclusiveStartShardId", "Parameter exclusiveStartShardId.", false),
			numberOpt("maxResults", "Parameter maxResults.", false),
			stringOpt("nextToken", "Parameter nextToken.", false),
			stringOpt("streamCreationTimestamp", "Parameter streamCreationTimestamp.", false),
		}
	},
	"kinesis_get_shard_iterator": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name.", true),
			stringOpt("shardId", "Shard ID.", true),
			stringOpt("shardIteratorType", "Iterator type (TRIM_HORIZON, LATEST, AT_SEQUENCE_NUMBER, AFTER_SEQUENCE_NUMBER, AT_TIMESTAMP).", true),
			stringOpt("startingSequenceNumber", "Starting sequence number.", false),
			stringOpt("startingTimestamp", "RFC3339 starting timestamp.", false),
		}
	},
	"kinesis_get_records": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("shardIterator", "Shard iterator from getShardIterator.", true),
			numberOpt("limit", "Maximum records to return.", false),
		}
	},
	"kinesis_put_record": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			stringOpt("data", "Base64-encoded data blob", true),
			stringOpt("partitionKey", "Parameter partitionKey.", true),
			stringOpt("explicitHashKey", "Parameter explicitHashKey.", false),
			stringOpt("sequenceNumberForOrdering", "Parameter sequenceNumberForOrdering.", false),
		}
	},
	"kinesis_put_records": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			arrayOpt("records", "Parameter records.", true, map[string]any{"type": "object"}),
		}
	},
	"kinesis_merge_shards": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			stringOpt("shardToMerge", "Parameter shardToMerge.", true),
			stringOpt("adjacentShardToMerge", "Parameter adjacentShardToMerge.", true),
		}
	},
	"kinesis_split_shard": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			stringOpt("shardToSplit", "Parameter shardToSplit.", true),
			stringOpt("newStartingHashKey", "Parameter newStartingHashKey.", true),
		}
	},
	"kinesis_update_shard_count": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			numberOpt("targetShardCount", "New shard count", true),
			stringOpt("scalingType", "Scaling type (for example UNIFORM_SCALING).", true),
		}
	},
	"kinesis_enable_enhanced_monitoring": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			mcpStringArrayOpt("shardLevelMetrics", "Parameter shardLevelMetrics.", true),
		}
	},
	"kinesis_disable_enhanced_monitoring": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamName", "Kinesis stream name", true),
			mcpStringArrayOpt("shardLevelMetrics", "Parameter shardLevelMetrics.", true),
		}
	},
}

// RegisterKinesisTools registers all Kinesis tool definitions with the MCP server.
// Registration fails if any Kinesis registry tool has no schema or any schema
// has no matching registry tool.
func RegisterKinesisTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(kinesisToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "kinesis_") {
			continue
		}
		optsFn, ok := kinesisToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		tool := buildTool(spec, optsFn())
		if err := s.RegisterTool(tool); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range kinesisToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("Kinesis MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
