package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// snsTagItemSchema is the shared JSON schema for one SNS tag argument.
var snsTagItemSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"key":   map[string]any{"type": "string"},
		"value": map[string]any{"type": "string"},
	},
	"required": []string{"key", "value"},
}

// snsToolOptions holds the typed input schema for every SNS tool. Tool names
// match mcpservice.NamespacedToolName("sns", operationId).
var snsToolOptions = map[string]func() []mcplib.ToolOption{
	"sns_list_topics": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"sns_create_topic": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("name", "SNS topic name.", true),
			snsStringMapOpt("attributes", "Topic attributes key/value pairs.", false),
			arrayOpt("tags", "Topic tags.", false, snsTagItemSchema),
			stringOpt("dataProtectionPolicy", "Data protection policy document as a JSON string.", false),
		}
	},
	"sns_delete_topic": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("topicArn", "SNS topic ARN.", true),
		}
	},
	"sns_subscribe": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("topicArn", "SNS topic ARN.", true),
			stringOpt("protocol", "Subscription protocol (for example sqs, http, email).", true),
			stringOpt("endpoint", "Subscription endpoint.", true),
			snsStringMapOpt("attributes", "Subscription attributes key/value pairs.", false),
			snsBoolOpt("returnSubscriptionArn", "Return the subscription ARN immediately.", false),
		}
	},
	"sns_list_subscriptions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"sns_unsubscribe": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("subscriptionArn", "SNS subscription ARN.", true),
		}
	},
	"sns_list_subscriptions_by_topic": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("topicArn", "SNS topic ARN.", true),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"sns_publish": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("topicArn", "SNS topic ARN target.", false),
			stringOpt("targetArn", "SNS target ARN.", false),
			stringOpt("phoneNumber", "Phone number target.", false),
			stringOpt("message", "Message to publish.", true),
			stringOpt("subject", "Message subject.", false),
			stringOpt("messageStructure", "Message structure (for example json).", false),
			snsMapOpt("messageAttributes", "Message attributes keyed by attribute name.", false, map[string]any{}),
			stringOpt("messageDeduplicationId", "FIFO message deduplication ID.", false),
			stringOpt("messageGroupId", "FIFO message group ID.", false),
		}
	},
}

// RegisterSNSTools registers all SNS tool definitions with the MCP server.
// Registration fails if any SNS registry tool has no schema or any schema
// has no matching registry tool.
func RegisterSNSTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(snsToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "sns_") {
			continue
		}
		optsFn, ok := snsToolOptions[spec.Name]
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
	for name := range snsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("SNS MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func snsBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}

func snsStringMapOpt(name, description string, required bool) mcplib.ToolOption {
	return snsMapOpt(name, description, required, map[string]any{"type": "string"})
}

func snsMapOpt(name, description string, required bool, valueSchema map[string]any) mcplib.ToolOption {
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
