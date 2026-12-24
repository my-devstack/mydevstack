package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// dynamoDBStreamsToolOptions holds the typed input schema for every DynamoDB Streams tool. Tool names
// match mcpservice.NamespacedToolName("dynamodbstreams", operationId).
var dynamoDBStreamsToolOptions = map[string]func() []mcplib.ToolOption{
	"dynamodbstreams_dynamodb_streams_list_streams": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", false),
			numberOpt("limit", "Maximum number of items to return.", false),
			stringOpt("exclusiveStartStreamArn", "Exclusive start stream ARN.", false),
		}
	},
	"dynamodbstreams_dynamodb_streams_describe_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamArn", "DynamoDB stream ARN.", true),
		}
	},
	"dynamodbstreams_dynamodb_streams_get_shard_iterator": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("streamArn", "DynamoDB stream ARN.", true),
			stringOpt("shardId", "Shard ID.", true),
			stringOpt("shardIteratorType", "Shard iterator type.", true),
			stringOpt("startingSequenceNumber", "Starting sequence number.", false),
			stringOpt("startingTimestamp", "Starting timestamp.", false),
		}
	},
	"dynamodbstreams_dynamodb_streams_get_records": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("shardIterator", "Shard iterator.", true),
			numberOpt("limit", "Maximum number of items to return.", false),
		}
	},
}

// RegisterDynamoDBStreamsTools registers all DynamoDB Streams tool definitions with the MCP server.
// Registration fails if any DynamoDB Streams registry tool has no schema or any schema
// has no matching registry tool.
func RegisterDynamoDBStreamsTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(dynamoDBStreamsToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "dynamodbstreams_") {
			continue
		}
		optsFn, ok := dynamoDBStreamsToolOptions[spec.Name]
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
	for name := range dynamoDBStreamsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("DynamoDB Streams MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
