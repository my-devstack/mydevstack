package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// cloudFormationToolOptions holds the typed input schema for every
// CloudFormation tool. Tool names match
// mcpservice.NamespacedToolName("cloudformation", operationId).
var cloudFormationToolOptions = map[string]func() []mcplib.ToolOption{
	"cloudformation_list_stacks": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Pagination token.", false),
			arrayOpt("stackStatusFilter", "Only list stacks with these statuses.", false, map[string]any{"type": "string"}),
		}
	},
	"cloudformation_create_stack": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stackName", "CloudFormation stack name.", true),
			stringOpt("templateBody", "Template body as a JSON/YAML string.", false),
			stringOpt("templateUrl", "URL of a template file.", false),
			arrayOpt("parameters", "Stack parameters.", false, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"parameterKey":     map[string]any{"type": "string"},
					"parameterValue":   map[string]any{"type": "string"},
					"usePreviousValue": map[string]any{"type": "boolean"},
					"resolvedValue":    map[string]any{"type": "string"},
				},
				"required": []string{"parameterKey"},
			}),
			arrayOpt("capabilities", "Stack capabilities (for example CAPABILITY_IAM).", false, map[string]any{"type": "string"}),
			arrayOpt("resourceTypes", "Resource types to import.", false, map[string]any{"type": "string"}),
			stringOpt("roleArn", "Service role ARN for stack operations.", false),
			stringOpt("onFailure", "Action on stack creation failure (ROLLBACK, DELETE, DO_NOTHING).", false),
			stringOpt("stackPolicyBody", "Stack policy body.", false),
			stringOpt("stackPolicyUrl", "URL of a stack policy file.", false),
			arrayOpt("tags", "Stack tag key/value pairs.", false, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key":   map[string]any{"type": "string"},
					"value": map[string]any{"type": "string"},
				},
				"required": []string{"key", "value"},
			}),
			stringOpt("clientRequestToken", "Idempotency token.", false),
			cfBoolOpt("enableTerminationProtection", "Enable stack termination protection.", false),
			arrayOpt("notificationArns", "SNS topic ARNs for stack event notifications.", false, map[string]any{"type": "string"}),
			numberOpt("timeoutInMinutes", "Stack creation timeout in minutes.", false),
		}
	},
	"cloudformation_describe_stacks": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stackName", "CloudFormation stack name.", true),
		}
	},
	"cloudformation_delete_stack": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stackName", "CloudFormation stack name.", true),
		}
	},
	"cloudformation_get_template": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stackName", "CloudFormation stack name.", true),
		}
	},
	"cloudformation_list_stack_resources": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stackName", "CloudFormation stack name.", true),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
}

// RegisterCloudFormationTools registers all CloudFormation tool definitions
// with the MCP server. Registration fails if any CloudFormation registry tool
// has no schema or any schema has no matching registry tool.
func RegisterCloudFormationTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(cloudFormationToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "cloudformation_") {
			continue
		}
		optsFn, ok := cloudFormationToolOptions[spec.Name]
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
	for name := range cloudFormationToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("CloudFormation MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func cfBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}
