package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// lambdaToolOptions holds the typed input schema for every lambda tool. Tool names
// match mcpservice.NamespacedToolName("lambda", operationId).
var lambdaToolOptions = map[string]func() []mcplib.ToolOption{
	"lambda_list_functions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("marker", "Pagination marker from previous response", false),
			numberOpt("maxItems", "Maximum number of functions to return", false),
			stringOpt("masterRegion", "For Lambda@Edge, the AWS Region of the master function", false),
			stringOpt("functionVersion", "Set to ALL to list all versions including published", false),
		}
	},
	"lambda_create_function": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Parameter functionName.", true),
			stringOpt("runtime", "Parameter runtime.", true),
			stringOpt("role", "Parameter role.", true),
			stringOpt("handler", "Parameter handler.", true),
			mskObjectOpt("code", "Parameter code.", true),
			stringOpt("description", "Parameter description.", false),
			numberOpt("timeout", "Parameter timeout.", false),
			numberOpt("memorySize", "Parameter memorySize.", false),
			mcpBoolOpt("publish", "Parameter publish.", false),
			mskObjectOpt("vpcConfig", "Parameter vpcConfig.", false),
			mskObjectOpt("environment", "Parameter environment.", false),
			stringOpt("kmsKeyArn", "Parameter kmsKeyArn.", false),
			mskObjectOpt("tracingConfig", "Parameter tracingConfig.", false),
			mcpStringMapOpt("tags", "Parameter tags.", false),
			mcpStringArrayOpt("layers", "Parameter layers.", false),
			arrayOpt("fileSystemConfigs", "Parameter fileSystemConfigs.", false, map[string]any{"type": "object"}),
			mskObjectOpt("imageConfig", "Parameter imageConfig.", false),
			stringOpt("codeSigningConfigArn", "Parameter codeSigningConfigArn.", false),
			mskObjectOpt("deadLetterConfig", "Parameter deadLetterConfig.", false),
			mcpStringArrayOpt("architectures", "Parameter architectures.", false),
			mskObjectOpt("ephemeralStorage", "Parameter ephemeralStorage.", false),
			mskObjectOpt("snapStart", "Parameter snapStart.", false),
			mskObjectOpt("loggingConfig", "Parameter loggingConfig.", false),
		}
	},
	"lambda_get_function": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Lambda function name", true),
			stringOpt("qualifier", "Version or alias qualifier", false),
		}
	},
	"lambda_delete_function": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Lambda function name", true),
			stringOpt("qualifier", "Version or alias qualifier to delete", false),
		}
	},
	"lambda_invoke_function": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Lambda function name", true),
			stringOpt("invocationType", "Parameter invocationType.", false),
			stringOpt("logType", "Parameter logType.", false),
			stringOpt("clientContext", "Parameter clientContext.", false),
			stringOpt("payload", "Base64-encoded function payload", false),
			stringOpt("qualifier", "Parameter qualifier.", false),
		}
	},
	"lambda_update_function_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Lambda function name", true),
			stringOpt("role", "Parameter role.", false),
			stringOpt("handler", "Parameter handler.", false),
			stringOpt("description", "Parameter description.", false),
			numberOpt("timeout", "Parameter timeout.", false),
			numberOpt("memorySize", "Parameter memorySize.", false),
			mskObjectOpt("vpcConfig", "Parameter vpcConfig.", false),
			mskObjectOpt("environment", "Parameter environment.", false),
			stringOpt("kmsKeyArn", "Parameter kmsKeyArn.", false),
			mskObjectOpt("tracingConfig", "Parameter tracingConfig.", false),
			mskObjectOpt("imageConfig", "Parameter imageConfig.", false),
			mskObjectOpt("deadLetterConfig", "Parameter deadLetterConfig.", false),
			mcpStringArrayOpt("layers", "Parameter layers.", false),
			mskObjectOpt("ephemeralStorage", "Parameter ephemeralStorage.", false),
			mskObjectOpt("snapStart", "Parameter snapStart.", false),
			mskObjectOpt("loggingConfig", "Parameter loggingConfig.", false),
		}
	},
	"lambda_update_function_code": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Lambda function name", true),
			stringOpt("zipFile", "Base64-encoded zip file containing the function code", false),
			stringOpt("s3Bucket", "Parameter s3Bucket.", false),
			stringOpt("s3Key", "Parameter s3Key.", false),
			stringOpt("s3ObjectVersion", "Parameter s3ObjectVersion.", false),
			stringOpt("imageUri", "Parameter imageUri.", false),
			mcpBoolOpt("publish", "Parameter publish.", false),
			stringOpt("revisionId", "Parameter revisionId.", false),
			mcpStringArrayOpt("architectures", "Parameter architectures.", false),
		}
	},
	"lambda_get_function_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("functionName", "Lambda function name", true),
			stringOpt("qualifier", "Version or alias qualifier", false),
		}
	},
	"lambda_list_event_source_mappings": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("eventSourceArn", "Filter by event source ARN", false),
			stringOpt("functionName", "Filter by function name", false),
			stringOpt("marker", "Pagination marker", false),
			numberOpt("maxItems", "Maximum number of items to return", false),
		}
	},
	"lambda_create_event_source_mapping": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("eventSourceArn", "Parameter eventSourceArn.", true),
			stringOpt("functionName", "Parameter functionName.", true),
			mcpBoolOpt("enabled", "Parameter enabled.", false),
			numberOpt("batchSize", "Parameter batchSize.", false),
			mskObjectOpt("filterCriteria", "Parameter filterCriteria.", false),
			numberOpt("maximumBatchingWindowInSeconds", "Parameter maximumBatchingWindowInSeconds.", false),
			numberOpt("parallelizationFactor", "Parameter parallelizationFactor.", false),
			stringOpt("startingPosition", "Parameter startingPosition.", false),
			stringOpt("startingPositionTimestamp", "Parameter startingPositionTimestamp.", false),
			mskObjectOpt("destinationConfig", "Parameter destinationConfig.", false),
			numberOpt("maximumRecordAgeInSeconds", "Parameter maximumRecordAgeInSeconds.", false),
			mcpBoolOpt("bisectBatchOnFunctionError", "Parameter bisectBatchOnFunctionError.", false),
			numberOpt("maximumRetryAttempts", "Parameter maximumRetryAttempts.", false),
			numberOpt("tumblingWindowInSeconds", "Parameter tumblingWindowInSeconds.", false),
			mcpStringArrayOpt("topics", "Parameter topics.", false),
			mcpStringArrayOpt("queues", "Parameter queues.", false),
			arrayOpt("sourceAccessConfigurations", "Parameter sourceAccessConfigurations.", false, map[string]any{"type": "object"}),
			mskObjectOpt("selfManagedEventSource", "Parameter selfManagedEventSource.", false),
			mcpStringArrayOpt("functionResponseTypes", "Parameter functionResponseTypes.", false),
			mskObjectOpt("amazonManagedKafkaEventSourceConfig", "Parameter amazonManagedKafkaEventSourceConfig.", false),
			mskObjectOpt("selfManagedKafkaEventSourceConfig", "Parameter selfManagedKafkaEventSourceConfig.", false),
			mskObjectOpt("scalingConfig", "Parameter scalingConfig.", false),
			mskObjectOpt("documentDBEventSourceConfig", "Parameter documentDBEventSourceConfig.", false),
		}
	},
	"lambda_get_event_source_mapping": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("uuid", "Event source mapping UUID", true),
		}
	},
	"lambda_delete_event_source_mapping": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("uuid", "Event source mapping UUID", true),
		}
	},
}

// RegisterLambdaTools registers all Lambda tool definitions with the MCP server.
// Registration fails if any Lambda registry tool has no schema or any schema
// has no matching registry tool.
func RegisterLambdaTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(lambdaToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "lambda_") {
			continue
		}
		optsFn, ok := lambdaToolOptions[spec.Name]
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
	for name := range lambdaToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("Lambda MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
