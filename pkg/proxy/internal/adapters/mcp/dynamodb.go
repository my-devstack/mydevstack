package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// dynamoDBToolOptions holds the typed input schema for every DynamoDB tool. Tool names
// match mcpservice.NamespacedToolName("dynamodb", operationId).
var dynamoDBToolOptions = map[string]func() []mcplib.ToolOption{
	"dynamodb_create_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			arrayOpt("attributeDefinitions", "Attribute definitions.", true, map[string]any{"type": "object"}),
			arrayOpt("keySchema", "Key schema.", true, map[string]any{"type": "object"}),
			arrayOpt("localSecondaryIndexes", "Local secondary indexes.", false, map[string]any{"type": "object"}),
			arrayOpt("globalSecondaryIndexes", "Global secondary indexes.", false, map[string]any{"type": "object"}),
			stringOpt("billingMode", "Billing mode.", false),
			ddbMapOpt("provisionedThroughput", "Provisioned throughput.", false, map[string]any{}),
			ddbMapOpt("streamSpecification", "Stream specification.", false, map[string]any{}),
			ddbMapOpt("sseSpecification", "Sse specification.", false, map[string]any{}),
			arrayOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "object", "properties": map[string]any{"key": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}}, "required": []string{"key", "value"}}),
			stringOpt("tableClass", "Table class.", false),
			ddbBoolOpt("deletionProtectionEnabled", "Deletion protection enabled.", false),
			ddbMapOpt("resourcePolicy", "Resource policy.", false, map[string]any{}),
		}
	},
	"dynamodb_list_tables": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("exclusiveStartTableName", "Exclusive start table name.", false),
			numberOpt("limit", "Maximum number of items to return.", false),
		}
	},
	"dynamodb_describe_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
		}
	},
	"dynamodb_update_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			arrayOpt("attributeDefinitions", "Attribute definitions.", false, map[string]any{"type": "object"}),
			stringOpt("billingMode", "Billing mode.", false),
			arrayOpt("globalSecondaryIndexes", "Global secondary indexes.", false, map[string]any{"type": "object"}),
			ddbMapOpt("provisionedThroughput", "Provisioned throughput.", false, map[string]any{}),
			ddbMapOpt("streamSpecification", "Stream specification.", false, map[string]any{}),
			ddbMapOpt("sseSpecification", "Sse specification.", false, map[string]any{}),
			stringOpt("tableClass", "Table class.", false),
			ddbBoolOpt("deletionProtectionEnabled", "Deletion protection enabled.", false),
		}
	},
	"dynamodb_delete_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
		}
	},
	"dynamodb_put_item": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			ddbMapOpt("item", "Item attribute map.", true, map[string]any{}),
			stringOpt("conditionExpression", "Condition expression.", false),
			stringOpt("returnValues", "Return values setting.", false),
			ddbMapOpt("expressionAttributeNames", "Expression attribute name placeholders.", false, map[string]any{"type": "string"}),
			ddbMapOpt("expressionAttributeValues", "Expression attribute value placeholders.", false, map[string]any{}),
		}
	},
	"dynamodb_delete_item_by_body": func() []mcplib.ToolOption {
		return ddbDeleteItemOptions()
	},
	"dynamodb_get_item": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			ddbMapOpt("key", "Key attribute map.", true, map[string]any{}),
			ddbBoolOpt("consistentRead", "Use a consistent read.", false),
			stringOpt("projectionExpression", "Projection expression.", false),
			ddbMapOpt("expressionAttributeNames", "Expression attribute name placeholders.", false, map[string]any{"type": "string"}),
		}
	},
	"dynamodb_delete_item": func() []mcplib.ToolOption {
		return ddbDeleteItemOptions()
	},
	"dynamodb_update_item": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			ddbMapOpt("key", "Key attribute map.", true, map[string]any{}),
			stringOpt("updateExpression", "Update expression.", false),
			stringOpt("conditionExpression", "Condition expression.", false),
			stringOpt("returnValues", "Return values setting.", false),
			ddbMapOpt("expressionAttributeNames", "Expression attribute name placeholders.", false, map[string]any{"type": "string"}),
			ddbMapOpt("expressionAttributeValues", "Expression attribute value placeholders.", false, map[string]any{}),
		}
	},
	"dynamodb_query_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			stringOpt("keyConditionExpression", "Key condition expression.", false),
			stringOpt("filterExpression", "Filter expression.", false),
			stringOpt("projectionExpression", "Projection expression.", false),
			numberOpt("limit", "Maximum number of items to return.", false),
			ddbBoolOpt("scanIndexForward", "Scan index forward.", false),
			ddbMapOpt("exclusiveStartKey", "Exclusive start key attribute map.", false, map[string]any{}),
			ddbMapOpt("expressionAttributeNames", "Expression attribute name placeholders.", false, map[string]any{"type": "string"}),
			ddbMapOpt("expressionAttributeValues", "Expression attribute value placeholders.", false, map[string]any{}),
			stringOpt("indexName", "Index name.", false),
			ddbBoolOpt("consistentRead", "Use a consistent read.", false),
		}
	},
	"dynamodb_scan_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			stringOpt("filterExpression", "Filter expression.", false),
			stringOpt("projectionExpression", "Projection expression.", false),
			numberOpt("limit", "Maximum number of items to return.", false),
			ddbMapOpt("exclusiveStartKey", "Exclusive start key attribute map.", false, map[string]any{}),
			ddbMapOpt("expressionAttributeNames", "Expression attribute name placeholders.", false, map[string]any{"type": "string"}),
			ddbMapOpt("expressionAttributeValues", "Expression attribute value placeholders.", false, map[string]any{}),
			stringOpt("indexName", "Index name.", false),
			ddbBoolOpt("consistentRead", "Use a consistent read.", false),
			numberOpt("segment", "Segment.", false),
			numberOpt("totalSegments", "Total segments.", false),
		}
	},
	"dynamodb_batch_write_item": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			ddbMapOpt("requestItems", "Batch write requests keyed by table name.", true, map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"putRequest": map[string]any{"type": "object", "properties": map[string]any{"item": map[string]any{"type": "object"}}, "required": []string{"item"}}, "deleteRequest": map[string]any{"type": "object", "properties": map[string]any{"key": map[string]any{"type": "object"}}, "required": []string{"key"}}}}}),
			stringOpt("returnConsumedCapacity", "Return consumed capacity.", false),
			stringOpt("returnItemCollectionMetrics", "Return item collection metrics.", false),
		}
	},
	"dynamodb_batch_get_item": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			ddbMapOpt("requestItems", "Batch get requests keyed by table name.", true, map[string]any{"type": "object", "properties": map[string]any{"keys": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "attributesToGet": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "consistentRead": map[string]any{"type": "boolean"}, "projectionExpression": map[string]any{"type": "string"}, "expressionAttributeNames": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}}, "required": []string{"keys"}}),
			stringOpt("returnConsumedCapacity", "Return consumed capacity.", false),
		}
	},
	"dynamodb_describe_time_to_live": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
		}
	},
	"dynamodb_update_time_to_live": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("tableName", "DynamoDB table name.", true),
			ddbObjectOpt("timeToLiveSpecification", "TTL specification.", true, map[string]any{"attributeName": map[string]any{"type": "string"}, "enabled": map[string]any{"type": "boolean"}}, []string{"attributeName", "enabled"}),
		}
	},
}

// RegisterDynamoDBTools registers all DynamoDB tool definitions with the MCP server.
// Registration fails if any DynamoDB registry tool has no schema or any schema
// has no matching registry tool.
func RegisterDynamoDBTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(dynamoDBToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "dynamodb_") {
			continue
		}
		optsFn, ok := dynamoDBToolOptions[spec.Name]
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
	for name := range dynamoDBToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("DynamoDB MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func ddbDeleteItemOptions() []mcplib.ToolOption {
	return []mcplib.ToolOption{
		stringOpt("tableName", "DynamoDB table name.", true),
		ddbMapOpt("key", "Key attribute map.", true, map[string]any{}),
		stringOpt("conditionExpression", "Condition expression.", false),
		stringOpt("returnValues", "Return values setting.", false),
		ddbMapOpt("expressionAttributeNames", "Expression attribute name placeholders.", false, map[string]any{"type": "string"}),
		ddbMapOpt("expressionAttributeValues", "Expression attribute value placeholders.", false, map[string]any{}),
	}
}

func ddbBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}

func ddbObjectOpt(name, description string, required bool, properties map[string]any, requiredProps []string) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if properties != nil {
		opts = append(opts, mcplib.Properties(properties))
	}
	if len(requiredProps) > 0 {
		opts = append(opts, func(schema map[string]any) { schema["required"] = requiredProps })
	}
	base := mcplib.WithObject(name, opts...)
	if !required {
		return base
	}
	return func(t *mcplib.Tool) {
		base(t)
		for _, r := range t.InputSchema.Required {
			if r == name {
				return
			}
		}
		t.InputSchema.Required = append(t.InputSchema.Required, name)
	}
}

func ddbMapOpt(name, description string, required bool, valueSchema map[string]any) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if valueSchema == nil {
		valueSchema = map[string]any{}
	}
	opts = append(opts, mcplib.AdditionalProperties(valueSchema))
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithObject(name, opts...)
}
