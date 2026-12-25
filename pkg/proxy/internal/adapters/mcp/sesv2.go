package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// sesv2ToolOptions holds the typed input schema for every sesv2 tool. Tool names
// match mcpservice.NamespacedToolName("sesv2", operationId).
var sesv2ToolOptions = map[string]func() []mcplib.ToolOption{
	"sesv2_list_email_identities": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Pagination token", false),
			numberOpt("pageSize", "Number of results per page", false),
		}
	},
	"sesv2_create_email_identity": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("emailIdentity", "Email address or domain to verify", true),
			arrayOpt("tags", "Tags to associate with the identity", false, map[string]any{"type": "object"}),
			mskObjectOpt("dkimSigningAttributes", "Parameter dkimSigningAttributes.", false),
			stringOpt("configurationSetName", "Configuration set to associate", false),
		}
	},
	"sesv2_get_email_identity": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("emailIdentity", "SES email identity (email address or domain)", true),
		}
	},
	"sesv2_delete_email_identity": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("emailIdentity", "SES email identity (email address or domain)", true),
		}
	},
	"sesv2_send_email": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("fromEmailAddress", "Sender email address", false),
			mskObjectOpt("destination", "Recipient destination", true),
			mskObjectOpt("content", "Email content", true),
			mcpStringArrayOpt("replyToAddresses", "Reply-to email addresses", false),
			stringOpt("feedbackForwardingEmailAddress", "Feedback forwarding email address", false),
			stringOpt("feedbackForwardingEmailAddressIdentityArn", "ARN of the feedback forwarding identity", false),
			arrayOpt("emailTags", "Tags for the email", false, map[string]any{"type": "object"}),
			stringOpt("configurationSetName", "Configuration set name", false),
			mskObjectOpt("listManagementOptions", "Parameter listManagementOptions.", false),
		}
	},
	"sesv2_send_bulk_email": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("fromEmailAddress", "Parameter fromEmailAddress.", false),
			mskObjectOpt("defaultContent", "Parameter defaultContent.", true),
			arrayOpt("bulkEmailEntries", "Parameter bulkEmailEntries.", true, map[string]any{"type": "object"}),
			stringOpt("configurationSetName", "Parameter configurationSetName.", false),
			arrayOpt("defaultEmailTags", "Parameter defaultEmailTags.", false, map[string]any{"type": "object"}),
			stringOpt("feedbackForwardingEmailAddress", "Parameter feedbackForwardingEmailAddress.", false),
			stringOpt("feedbackForwardingEmailAddressIdentityArn", "Parameter feedbackForwardingEmailAddressIdentityArn.", false),
			mcpStringArrayOpt("replyToAddresses", "Parameter replyToAddresses.", false),
		}
	},
	"sesv2_list_email_templates": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Parameter nextToken.", false),
			numberOpt("pageSize", "Parameter pageSize.", false),
		}
	},
	"sesv2_create_email_template": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("templateName", "Name of the template", true),
			mskObjectOpt("templateContent", "Parameter templateContent.", true),
		}
	},
	"sesv2_get_email_template": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("templateName", "SES email template name", true),
		}
	},
	"sesv2_update_email_template": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("templateName", "SES email template name", true),
			mskObjectOpt("templateContent", "Parameter templateContent.", true),
		}
	},
	"sesv2_delete_email_template": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("templateName", "SES email template name", true),
		}
	},
	"sesv2_list_custom_verification_email_templates": func() []mcplib.ToolOption {
		return nil
	},
	"sesv2_get_custom_verification_email_template": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("templateName", "Custom verification email template name.", true),
		}
	},
	"sesv2_list_dedicated_ip_pools": func() []mcplib.ToolOption {
		return nil
	},
	"sesv2_get_dedicated_ip_pool": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("poolName", "Dedicated IP pool name.", true),
		}
	},
	"sesv2_get_dedicated_ip_pool_warmup_attributes": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("poolName", "Dedicated IP pool name.", true),
		}
	},
	"sesv2_list_suppressed_destinations": func() []mcplib.ToolOption {
		return nil
	},
}

// RegisterSESv2Tools registers all SESv2 tool definitions with the MCP server.
// Registration fails if any SESv2 registry tool has no schema or any schema
// has no matching registry tool.
func RegisterSESv2Tools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(sesv2ToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "sesv2_") {
			continue
		}
		optsFn, ok := sesv2ToolOptions[spec.Name]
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
	for name := range sesv2ToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("SESv2 MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
