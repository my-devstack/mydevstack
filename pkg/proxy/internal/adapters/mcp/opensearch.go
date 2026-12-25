package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// opensearchToolOptions holds the typed input schema for every opensearch tool. Tool names
// match mcpservice.NamespacedToolName("opensearch", operationId).
var opensearchToolOptions = map[string]func() []mcplib.ToolOption{
	"opensearch_list_domain_names": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("engineType", "Filter by engine type", false),
		}
	},
	"opensearch_create_domain": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domainName", "Name of the domain", true),
			stringOpt("engineVersion", "Engine version (e.g., OpenSearch_2.11)", false),
			mskObjectOpt("clusterConfig", "Parameter clusterConfig.", false),
			mskObjectOpt("ebsOptions", "Parameter ebsOptions.", false),
			stringOpt("accessPolicies", "Resource-based access policy (JSON string)", false),
			mskObjectOpt("snapshotOptions", "Parameter snapshotOptions.", false),
			mskObjectOpt("vpcOptions", "Parameter vpcOptions.", false),
			mskObjectOpt("cognitoOptions", "Parameter cognitoOptions.", false),
			mskObjectOpt("encryptionAtRestOptions", "Parameter encryptionAtRestOptions.", false),
			mskObjectOpt("nodeToNodeEncryptionOptions", "Parameter nodeToNodeEncryptionOptions.", false),
			mcpStringMapOpt("advancedOptions", "Parameter advancedOptions.", false),
			mskMapOpt("logPublishingOptions", "Parameter logPublishingOptions.", false, nil),
			mskObjectOpt("domainEndpointOptions", "Parameter domainEndpointOptions.", false),
			mskObjectOpt("advancedSecurityOptions", "Parameter advancedSecurityOptions.", false),
			mskObjectOpt("autoTuneOptions", "Parameter autoTuneOptions.", false),
			arrayOpt("tagList", "Parameter tagList.", false, map[string]any{"type": "object"}),
		}
	},
	"opensearch_describe_domain": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domainName", "OpenSearch domain name", true),
		}
	},
	"opensearch_delete_domain": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domainName", "OpenSearch domain name", true),
		}
	},
	"opensearch_update_domain_config": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domainName", "OpenSearch domain name", true),
			mskObjectOpt("clusterConfig", "Parameter clusterConfig.", false),
			mskObjectOpt("ebsOptions", "Parameter ebsOptions.", false),
			stringOpt("accessPolicies", "Parameter accessPolicies.", false),
			mskObjectOpt("snapshotOptions", "Parameter snapshotOptions.", false),
			mskObjectOpt("vpcOptions", "Parameter vpcOptions.", false),
			mskObjectOpt("cognitoOptions", "Parameter cognitoOptions.", false),
			mskObjectOpt("encryptionAtRestOptions", "Parameter encryptionAtRestOptions.", false),
			mskObjectOpt("nodeToNodeEncryptionOptions", "Parameter nodeToNodeEncryptionOptions.", false),
			mcpStringMapOpt("advancedOptions", "Parameter advancedOptions.", false),
			mskMapOpt("logPublishingOptions", "Parameter logPublishingOptions.", false, nil),
			mskObjectOpt("domainEndpointOptions", "Parameter domainEndpointOptions.", false),
			mskObjectOpt("advancedSecurityOptions", "Parameter advancedSecurityOptions.", false),
			mskObjectOpt("autoTuneOptions", "Parameter autoTuneOptions.", false),
			mcpBoolOpt("dryRun", "If true, validates the update without applying it", false),
		}
	},
	"opensearch_describe_domain_config": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domainName", "OpenSearch domain name", true),
		}
	},
	"opensearch_list_tags": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("arn", "ARN of the resource", true),
		}
	},
	"opensearch_add_tags": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("arn", "ARN of the resource to tag", true),
			arrayOpt("tagList", "Tags to add", true, map[string]any{"type": "object"}),
		}
	},
	"opensearch_remove_tags": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("arn", "ARN of the resource to untag", true),
			mcpStringArrayOpt("tagKeys", "Tag keys to remove", true),
		}
	},
	"opensearch_get_compatible_versions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domainName", "Filter by domain name", false),
		}
	},
}

// RegisterOpenSearchTools registers all OpenSearch tool definitions with the MCP server.
// Registration fails if any OpenSearch registry tool has no schema or any schema
// has no matching registry tool.
func RegisterOpenSearchTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(opensearchToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "opensearch_") {
			continue
		}
		optsFn, ok := opensearchToolOptions[spec.Name]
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
	for name := range opensearchToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("OpenSearch MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
