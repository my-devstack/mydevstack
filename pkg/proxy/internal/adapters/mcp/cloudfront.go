package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func cfOriginSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id":                    map[string]any{"type": "string"},
			"domainName":            map[string]any{"type": "string"},
			"originPath":            map[string]any{"type": "string"},
			"originAccessControlId": map[string]any{"type": "string"},
			"s3OriginConfig": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"originAccessIdentity": map[string]any{"type": "string"},
				},
			},
			"customOriginConfig": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"httpPort":             map[string]any{"type": "number"},
					"httpsPort":            map[string]any{"type": "number"},
					"originProtocolPolicy": map[string]any{"type": "string"},
				},
			},
		},
		"required": []string{"domainName"},
	}
}

func cfDistributionBodyOptions(requireID bool) []mcplib.ToolOption {
	return []mcplib.ToolOption{
		stringOpt("distributionId", "CloudFront distribution ID.", requireID),
		stringOpt("comment", "Distribution comment.", false),
		mcpBoolOpt("enabled", "Whether the distribution is enabled.", false),
		stringOpt("defaultRootObject", "Default root object.", false),
		arrayOpt("origins", "Distribution origins.", false, cfOriginSchema()),
		mcpObjectOpt("defaultCacheBehavior", "Default cache behavior.", false, map[string]any{
			"targetOriginId":       map[string]any{"type": "string"},
			"viewerProtocolPolicy": map[string]any{"type": "string"},
			"cachePolicyId":        map[string]any{"type": "string"},
			"allowedMethods":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"compress":             map[string]any{"type": "boolean"},
		}),
		stringOpt("priceClass", "Price class.", false),
		mcpStringArrayOpt("aliases", "Alternate domain names.", false),
	}
}

var cloudFrontToolOptions = map[string]func() []mcplib.ToolOption{
	"cloudfront_list_distributions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxItems", "Maximum number of distributions to return.", false),
		}
	},
	"cloudfront_create_distribution": func() []mcplib.ToolOption {
		opts := cfDistributionBodyOptions(false)
		// Origins are required on create.
		for i := range opts {
			if i == 4 {
				opts[i] = arrayOpt("origins", "Distribution origins.", true, cfOriginSchema())
			}
		}
		return opts
	},
	"cloudfront_get_distribution": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("distributionId", "CloudFront distribution ID.", true)}
	},
	"cloudfront_update_distribution": func() []mcplib.ToolOption {
		return cfDistributionBodyOptions(true)
	},
	"cloudfront_delete_distribution": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("distributionId", "CloudFront distribution ID.", true)}
	},
	"cloudfront_list_invalidations": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("distributionId", "CloudFront distribution ID.", true),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxItems", "Maximum number of invalidations to return.", false),
		}
	},
	"cloudfront_create_invalidation": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("distributionId", "CloudFront distribution ID.", true),
			mcpStringArrayOpt("paths", "Paths to invalidate.", true),
			stringOpt("callerReference", "Idempotency caller reference (generated when omitted).", false),
		}
	},
	"cloudfront_list_origin_access_controls": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxItems", "Maximum number of origin access controls to return.", false),
		}
	},
	"cloudfront_create_origin_access_control": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpObjectOpt("originAccessControlConfig", "Origin access control configuration.", true, map[string]any{
				"name":                          map[string]any{"type": "string"},
				"description":                   map[string]any{"type": "string"},
				"signingBehavior":               map[string]any{"type": "string"},
				"signingProtocol":               map[string]any{"type": "string"},
				"originAccessControlOriginType": map[string]any{"type": "string"},
			}),
		}
	},
	"cloudfront_delete_origin_access_control": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("originAccessControlId", "Origin access control ID.", true)}
	},
}

// RegisterCloudFrontTools registers all CloudFront tool definitions.
func RegisterCloudFrontTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(cloudFrontToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "cloudfront_") {
			continue
		}
		optsFn, ok := cloudFrontToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range cloudFrontToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("CloudFront MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
