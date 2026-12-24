package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// ssmTagItemSchema is the shared JSON schema for one SSM tag argument.
var ssmTagItemSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"key":   map[string]any{"type": "string"},
		"value": map[string]any{"type": "string"},
	},
	"required": []string{"key"},
}

// ssmParameterFilterItemSchema is the shared JSON schema for one SSM parameter
// filter argument.
var ssmParameterFilterItemSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"key":    map[string]any{"type": "string"},
		"option": map[string]any{"type": "string"},
		"values": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
	},
	"required": []string{"key"},
}

// ssmToolOptions holds the typed input schema for every SSM tool. Tool names
// match mcpservice.NamespacedToolName("ssm", operationId).
var ssmToolOptions = map[string]func() []mcplib.ToolOption{
	"ssm_describe_parameters_or_batch_get": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			arrayOpt("names", "Parameter names; when supplied, batch-get is used.", false, map[string]any{"type": "string"}),
			ssmBoolOpt("withDecryption", "Decrypt SecureString values.", false),
			arrayOpt("parameterFilters", "Filters applied to parameter descriptions.", false, ssmParameterFilterItemSchema),
			numberOpt("maxResults", "Maximum number of parameters to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"ssm_put_parameter": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("name", "Parameter name.", true),
			stringOpt("value", "Parameter value.", true),
			stringOpt("type", "Parameter type (String, StringList, SecureString).", true),
			stringOpt("description", "Parameter description.", false),
			stringOpt("keyId", "KMS key ID for SecureString parameters.", false),
			ssmBoolOpt("overwrite", "Overwrite an existing parameter.", false),
			stringOpt("allowedPattern", "Regex pattern the value must match.", false),
			arrayOpt("tags", "Parameter tags.", false, ssmTagItemSchema),
			stringOpt("tier", "Parameter tier.", false),
			stringOpt("policy", "Parameter policy document as a JSON string.", false),
			stringOpt("dataType", "Parameter data type.", false),
		}
	},
	"ssm_get_parameter": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("parameterName", "Parameter name.", true),
		}
	},
	"ssm_delete_parameter": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("parameterName", "Parameter name.", true),
		}
	},
	"ssm_get_parameter_history": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("parameterName", "Parameter name.", true),
			ssmBoolOpt("withDecryption", "Decrypt SecureString values.", false),
			numberOpt("maxResults", "Maximum number of history entries to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"ssm_get_parameters_by_path": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("path", "Parameter hierarchy path.", true),
			ssmBoolOpt("recursive", "Retrieve parameters recursively under the path.", false),
			arrayOpt("parameterFilters", "Filters applied to parameters.", false, ssmParameterFilterItemSchema),
			numberOpt("maxResults", "Maximum number of parameters to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
			ssmBoolOpt("withDecryption", "Decrypt SecureString values.", false),
		}
	},
	"ssm_list_tags_for_resource_get": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("resourceType", "Resource type (for example Parameter).", true),
		}
	},
	"ssm_add_tags_to_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("resourceType", "Resource type (for example Parameter).", true),
			arrayOpt("tags", "Tags to add.", true, ssmTagItemSchema),
		}
	},
	"ssm_remove_tags_from_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("resourceType", "Resource type (for example Parameter).", true),
			arrayOpt("tagKeys", "Tag keys to remove.", true, map[string]any{"type": "string"}),
		}
	},
}

// RegisterSSMTools registers all SSM tool definitions with the MCP server.
// Registration fails if any SSM registry tool has no schema or any schema
// has no matching registry tool.
func RegisterSSMTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(ssmToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "ssm_") {
			continue
		}
		optsFn, ok := ssmToolOptions[spec.Name]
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
	for name := range ssmToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("SSM MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func ssmBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}
