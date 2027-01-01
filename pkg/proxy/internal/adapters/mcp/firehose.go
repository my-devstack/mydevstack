package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// firehoseToolOptions holds the typed input schema for every firehose tool. Tool names
// match mcpservice.NamespacedToolName("firehose", operationId).
var firehoseToolOptions = map[string]func() []mcplib.ToolOption{
	"firehose_list_delivery_streams": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamType", "Filter by delivery stream type (DirectPut, KinesisStreamAsSource).", false),
			stringOpt("exclusiveStartDeliveryStreamName", "Return streams lexicographically after this name.", false),
			numberOpt("limit", "Maximum number of stream names to return (default 10).", false),
		}
	},
	"firehose_create_delivery_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			stringOpt("deliveryStreamType", "Delivery stream type (DirectPut, KinesisStreamAsSource).", false),
			mskObjectOpt("extendedS3DestinationConfiguration", "S3 destination configuration (RoleARN, BucketARN, Prefix, BufferingHints, CompressionFormat).", false),
			mskObjectOpt("deliveryStreamEncryptionConfigurationInput", "Delivery stream encryption configuration (KeyType, KeyARN).", false),
			arrayOpt("tags", "Tags to assign to the delivery stream.", false, map[string]any{"type": "object"}),
		}
	},
	"firehose_describe_delivery_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			stringOpt("exclusiveStartDestinationId", "Destination ID to start returning destinations from.", false),
			numberOpt("limit", "Maximum number of destinations to return.", false),
		}
	},
	"firehose_delete_delivery_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream to delete.", true),
			mcpBoolOpt("allowForceDelete", "Delete even if the CMK grant cannot be retired.", false),
		}
	},
	"firehose_update_destination": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			stringOpt("currentDeliveryStreamVersionId", "Current stream version (VersionId from describe).", true),
			stringOpt("destinationId", "Destination ID from describe.", true),
			mskObjectOpt("extendedS3DestinationUpdate", "S3 destination update members.", false),
		}
	},
	"firehose_start_delivery_stream_encryption": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			mskObjectOpt("deliveryStreamEncryptionConfigurationInput", "Delivery stream encryption configuration (KeyType, KeyARN).", false),
		}
	},
	"firehose_stop_delivery_stream_encryption": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
		}
	},
	"firehose_list_tags_for_delivery_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			stringOpt("exclusiveStartTagKey", "Return tags lexicographically after this tag key.", false),
			numberOpt("limit", "Maximum number of tags to return (default 50).", false),
		}
	},
	"firehose_tag_delivery_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			arrayOpt("tags", "Key/Value tags to add or overwrite (1 to 50).", true, map[string]any{"type": "object"}),
		}
	},
	"firehose_untag_delivery_stream": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			mcpStringArrayOpt("tagKeys", "Tag keys to remove (1 to 50).", true),
		}
	},
	"firehose_put_delivery_stream_record": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("deliveryStreamName", "Name of the delivery stream.", true),
			mskObjectOpt("record", "Record to deliver; data is a base64-encoded string.", true),
		}
	},
}

// RegisterFirehoseTools registers all Firehose tool definitions with the MCP server.
// Registration fails if any Firehose registry tool has no schema or any schema
// has no matching registry tool.
func RegisterFirehoseTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(firehoseToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "firehose_") {
			continue
		}
		optsFn, ok := firehoseToolOptions[spec.Name]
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
	for name := range firehoseToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("Firehose MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
