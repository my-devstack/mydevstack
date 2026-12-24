package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// mskToolOptions holds the typed input schema for every MSK tool. Tool names
// match mcpservice.NamespacedToolName("msk", operationId).
var mskToolOptions = map[string]func() []mcplib.ToolOption{
	"msk_list_clusters_v2": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterNameFilter", "Filter clusters by name.", false),
			stringOpt("clusterTypeFilter", "Filter clusters by type (PROVISIONED or SERVERLESS).", false),
			numberOpt("maxResults", "Maximum number of clusters to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"msk_create_cluster_v2": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterName", "MSK cluster name.", true),
			mskMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
			mskObjectOpt("provisioned", "Provisioned cluster configuration.", false),
			mskObjectOpt("serverless", "Serverless cluster configuration.", false),
		}
	},
	"msk_describe_cluster_v2": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterArn", "MSK cluster ARN.", true),
		}
	},
	"msk_delete_msk_cluster": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterArn", "MSK cluster ARN.", true),
		}
	},
	"msk_get_bootstrap_brokers": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterArn", "MSK cluster ARN.", true),
		}
	},
}

// RegisterMSKTools registers all MSK tool definitions with the MCP server.
// Registration fails if any MSK registry tool has no schema or any schema
// has no matching registry tool.
func RegisterMSKTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(mskToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "msk_") {
			continue
		}
		optsFn, ok := mskToolOptions[spec.Name]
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
	for name := range mskToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("MSK MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func mskObjectOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithObject(name, opts...)
}

func mskMapOpt(name, description string, required bool, valueSchema map[string]any) mcplib.ToolOption {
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
