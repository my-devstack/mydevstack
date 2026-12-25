package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func iamPaginationOptions() []mcplib.ToolOption {
	return []mcplib.ToolOption{
		stringOpt("marker", "Pagination marker.", false),
		numberOpt("maxItems", "Maximum number of items to return.", false),
	}
}

func iamPathPaginationOptions() []mcplib.ToolOption {
	return append([]mcplib.ToolOption{stringOpt("pathPrefix", "Path prefix filter.", false)}, iamPaginationOptions()...)
}

var iamToolOptions = map[string]func() []mcplib.ToolOption{
	"iam_list_users": func() []mcplib.ToolOption {
		return iamPathPaginationOptions()
	},
	"iam_create_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userName", "IAM user name.", true),
			stringOpt("path", "IAM path.", false),
		}
	},
	"iam_get_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("userName", "IAM user name.", true)}
	},
	"iam_delete_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("userName", "IAM user name.", true)}
	},
	"iam_create_access_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("userName", "IAM user name (defaults to caller).", false)}
	},
	"iam_list_access_keys": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{stringOpt("userName", "IAM user name.", false)}, iamPaginationOptions()...)
	},
	"iam_delete_access_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userName", "IAM user name.", false),
			stringOpt("accessKeyId", "Access key ID.", true),
		}
	},
	"iam_update_access_key_status": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userName", "IAM user name.", false),
			stringOpt("accessKeyId", "Access key ID.", true),
			stringOpt("status", "Access key status (Active or Inactive).", true),
		}
	},
	"iam_list_roles": func() []mcplib.ToolOption {
		return iamPathPaginationOptions()
	},
	"iam_create_role": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("roleName", "IAM role name.", true),
			stringOpt("assumeRolePolicyDocument", "Trust policy document JSON string.", true),
			stringOpt("path", "IAM path.", false),
			stringOpt("description", "Role description.", false),
			numberOpt("maxSessionDuration", "Maximum session duration in seconds.", false),
		}
	},
	"iam_get_role": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("roleName", "IAM role name.", true)}
	},
	"iam_delete_role": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("roleName", "IAM role name.", true)}
	},
	"iam_attach_role_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("roleName", "IAM role name.", true),
			stringOpt("policyArn", "Policy ARN.", true),
		}
	},
	"iam_list_attached_role_policies": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{
			stringOpt("roleName", "IAM role name.", true),
			stringOpt("pathPrefix", "Path prefix filter.", false),
		}, iamPaginationOptions()...)
	},
	"iam_detach_role_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("roleName", "IAM role name.", true),
			stringOpt("policyArn", "Policy ARN.", true),
		}
	},
	"iam_get_role_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("roleName", "IAM role name.", true),
			stringOpt("policyName", "Inline policy name.", true),
		}
	},
	"iam_list_role_policies": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{stringOpt("roleName", "IAM role name.", true)}, iamPaginationOptions()...)
	},
	"iam_list_policies_or_get_by_arn": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("policyArn", "Policy ARN; when supplied, returns that single policy.", false),
			stringOpt("pathPrefix", "Path prefix filter.", false),
			stringOpt("scope", "Policy scope (All, AWS, Local).", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxItems", "Maximum number of policies to return.", false),
		}
	},
	"iam_create_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("policyName", "Policy name.", true),
			stringOpt("policyDocument", "Policy document JSON string.", true),
			stringOpt("path", "IAM path.", false),
			stringOpt("description", "Policy description.", false),
		}
	},
	"iam_delete_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("policyArn", "Policy ARN.", true)}
	},
	"iam_create_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("groupName", "IAM group name.", true),
			stringOpt("path", "IAM path.", false),
		}
	},
	"iam_list_groups": func() []mcplib.ToolOption {
		return iamPathPaginationOptions()
	},
	"iam_get_group": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{stringOpt("groupName", "IAM group name.", true)}, iamPaginationOptions()...)
	},
	"iam_delete_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("groupName", "IAM group name.", true)}
	},
	"iam_add_user_to_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("groupName", "IAM group name.", true),
			stringOpt("userName", "IAM user name.", true),
		}
	},
	"iam_list_users_for_group": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{stringOpt("groupName", "IAM group name.", true)}, iamPaginationOptions()...)
	},
	"iam_remove_user_from_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("groupName", "IAM group name.", true),
			stringOpt("userName", "IAM user name.", true),
		}
	},
	"iam_list_groups_for_user": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{stringOpt("userName", "IAM user name.", true)}, iamPaginationOptions()...)
	},
	"iam_list_user_policies": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{stringOpt("userName", "IAM user name.", true)}, iamPaginationOptions()...)
	},
}

// RegisterIAMTools registers all IAM tool definitions.
func RegisterIAMTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(iamToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "iam_") {
			continue
		}
		optsFn, ok := iamToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range iamToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("IAM MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
