package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// ecrToolOptions holds the typed input schema for every ecr tool. Tool names
// match mcpservice.NamespacedToolName("ecr", operationId).
var ecrToolOptions = map[string]func() []mcplib.ToolOption{
	"ecr_describe_repositories": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpStringArrayOpt("repositoryNames", "Filter by repository names", false),
			stringOpt("nextToken", "Parameter nextToken.", false),
			numberOpt("maxResults", "Parameter maxResults.", false),
		}
	},
	"ecr_create_repository": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "The repository name (may include namespaces with /)", true),
			stringOpt("imageTagMutability", "Parameter imageTagMutability.", false),
			mskObjectOpt("imageScanningConfiguration", "Parameter imageScanningConfiguration.", false),
			mskObjectOpt("encryptionConfiguration", "Parameter encryptionConfiguration.", false),
			arrayOpt("tags", "Parameter tags.", false, map[string]any{"type": "object"}),
		}
	},
	"ecr_describe_repository": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "ECR repository name (wildcards pass through to the emulator).", true),
		}
	},
	"ecr_delete_repository": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "The repository name", true),
			mcpBoolOpt("force", "Force delete the repository contents", false),
		}
	},
	"ecr_get_authorization_token": func() []mcplib.ToolOption {
		return nil
	},
	"ecr_list_images": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "The repository name", true),
			stringOpt("nextToken", "Parameter nextToken.", false),
			numberOpt("maxResults", "Parameter maxResults.", false),
		}
	},
	"ecr_describe_images": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "The repository name", true),
			arrayOpt("imageIds", "Parameter imageIds.", false, map[string]any{"type": "object"}),
			stringOpt("nextToken", "Parameter nextToken.", false),
			numberOpt("maxResults", "Parameter maxResults.", false),
		}
	},
	"ecr_batch_get_image": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "The repository name", true),
			mcpStringArrayOpt("acceptedMediaTypes", "Comma-separated list of accepted media types", false),
		}
	},
	"ecr_batch_delete_image": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "The repository name", true),
			arrayOpt("imageIds", "Parameter imageIds.", true, map[string]any{"type": "object"}),
		}
	},
	"ecr_list_tags_for_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "ECR repository name.", true),
		}
	},
	"ecr_update_tags": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("repositoryName", "ECR repository name.", true),
			mcpStringMapOpt("tags", "Tags to add or update.", false),
			mcpStringArrayOpt("removedKeys", "Tag keys to remove.", false),
		}
	},
}

// RegisterECRTools registers all ECR tool definitions with the MCP server.
// Registration fails if any ECR registry tool has no schema or any schema
// has no matching registry tool.
func RegisterECRTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(ecrToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "ecr_") {
			continue
		}
		optsFn, ok := ecrToolOptions[spec.Name]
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
	for name := range ecrToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("ECR MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
