package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func mcpBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}

func mcpStringMapOpt(name, description string, required bool) mcplib.ToolOption {
	return mcpMapOpt(name, description, required, map[string]any{"type": "string"})
}

func mcpMapOpt(name, description string, required bool, valueSchema map[string]any) mcplib.ToolOption {
	if valueSchema == nil {
		valueSchema = map[string]any{}
	}
	opts := []mcplib.PropertyOption{
		mcplib.Description(description),
		mcplib.AdditionalProperties(valueSchema),
	}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithObject(name, opts...)
}

func mcpObjectOpt(name, description string, required bool, properties map[string]any) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{
		mcplib.Description(description),
		mcplib.Properties(properties),
	}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithObject(name, opts...)
}

func mcpStringArrayOpt(name, description string, required bool) mcplib.ToolOption {
	return arrayOpt(name, description, required, map[string]any{"type": "string"})
}

// sqsToolOptions holds the typed input schema for every SQS tool. Tool names
// match mcpservice.NamespacedToolName("sqs", operationId).
var sqsToolOptions = map[string]func() []mcplib.ToolOption{
	"sqs_list_queues": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueNamePrefix", "Filter queues by name prefix.", false),
			numberOpt("maxResults", "Maximum number of queues to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"sqs_create_queue": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "Queue name (use .fifo suffix for FIFO queues).", true),
			mcpStringMapOpt("attributes", "Queue attributes key/value pairs.", false),
			mcpStringMapOpt("tags", "Queue tags key/value pairs.", false),
		}
	},
	"sqs_get_queue_url": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", true),
		}
	},
	"sqs_delete_queue": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
		}
	},
	"sqs_get_queue_attributes": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
			mcpStringArrayOpt("attributeNames", "Attribute names to return.", false),
		}
	},
	"sqs_set_queue_attributes": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
			mcpStringMapOpt("attributes", "Queue attributes key/value pairs.", true),
		}
	},
	"sqs_send_message": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
			stringOpt("messageBody", "Message body.", true),
			numberOpt("delaySeconds", "Delivery delay in seconds.", false),
			mcpMapOpt("messageAttributes", "Message attributes keyed by attribute name.", false, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"stringValue": map[string]any{"type": "string"},
					"binaryValue": map[string]any{"type": "string"},
					"dataType":    map[string]any{"type": "string"},
				},
			}),
			stringOpt("messageDeduplicationId", "FIFO message deduplication ID.", false),
			stringOpt("messageGroupId", "FIFO message group ID.", false),
		}
	},
	"sqs_receive_message": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
			numberOpt("maxNumberOfMessages", "Maximum number of messages to return (1-10).", false),
			numberOpt("waitTimeSeconds", "Long-poll wait time in seconds (0-20).", false),
			numberOpt("visibilityTimeout", "Visibility timeout in seconds.", false),
			mcpStringArrayOpt("messageAttributeNames", "Message attribute names to return.", false),
		}
	},
	"sqs_delete_message": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
			stringOpt("receiptHandle", "Receipt handle of the message.", true),
		}
	},
	"sqs_purge_queue": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("queueName", "SQS queue name.", false),
			stringOpt("queueUrl", "SQS queue URL (overrides queueName).", false),
		}
	},
}

// RegisterSQSTools registers all SQS tool definitions with the MCP server.
func RegisterSQSTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(sqsToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "sqs_") {
			continue
		}
		optsFn, ok := sqsToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range sqsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("SQS MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
