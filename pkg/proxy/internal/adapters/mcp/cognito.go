package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// cognitoToolOptions holds the typed input schema for every cognito tool. Tool names
// match mcpservice.NamespacedToolName("cognito", operationId).
var cognitoToolOptions = map[string]func() []mcplib.ToolOption{
	"cognito_list_user_pools": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Parameter nextToken.", false),
			numberOpt("maxResults", "Parameter maxResults.", false),
		}
	},
	"cognito_create_user_pool": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("poolName", "Parameter poolName.", true),
			mskObjectOpt("policies", "Parameter policies.", false),
			stringOpt("deletionProtection", "Parameter deletionProtection.", false),
			mskObjectOpt("lambdaConfig", "Parameter lambdaConfig.", false),
			mcpStringArrayOpt("autoVerifiedAttributes", "Parameter autoVerifiedAttributes.", false),
			mcpStringArrayOpt("aliasAttributes", "Parameter aliasAttributes.", false),
			mcpStringArrayOpt("usernameAttributes", "Parameter usernameAttributes.", false),
			arrayOpt("schema", "Parameter schema.", false, map[string]any{"type": "object"}),
			stringOpt("mfaConfiguration", "Parameter mfaConfiguration.", false),
			mskObjectOpt("emailConfiguration", "Parameter emailConfiguration.", false),
			mskObjectOpt("smsConfiguration", "Parameter smsConfiguration.", false),
		}
	},
	"cognito_describe_user_pool": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
		}
	},
	"cognito_delete_user_pool": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
		}
	},
	"cognito_update_user_pool": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			mskObjectOpt("policies", "Parameter policies.", false),
			stringOpt("deletionProtection", "Parameter deletionProtection.", false),
			mskObjectOpt("lambdaConfig", "Parameter lambdaConfig.", false),
			mcpStringArrayOpt("autoVerifiedAttributes", "Parameter autoVerifiedAttributes.", false),
			stringOpt("mfaConfiguration", "Parameter mfaConfiguration.", false),
			mskObjectOpt("emailConfiguration", "Parameter emailConfiguration.", false),
			mskObjectOpt("smsConfiguration", "Parameter smsConfiguration.", false),
			mskObjectOpt("adminCreateUserConfig", "Parameter adminCreateUserConfig.", false),
		}
	},
	"cognito_cognito_list_users": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("filter", "Parameter filter.", false),
			numberOpt("limit", "Parameter limit.", false),
			stringOpt("paginationToken", "Parameter paginationToken.", false),
		}
	},
	"cognito_admin_create_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "Parameter username.", true),
			arrayOpt("userAttributes", "Parameter userAttributes.", false, map[string]any{"type": "object"}),
			arrayOpt("validationData", "Parameter validationData.", false, map[string]any{"type": "object"}),
			stringOpt("temporaryPassword", "Parameter temporaryPassword.", false),
			mcpBoolOpt("forceAliasCreation", "Parameter forceAliasCreation.", false),
			stringOpt("messageAction", "Parameter messageAction.", false),
			mcpStringArrayOpt("desiredDeliveryMediums", "Parameter desiredDeliveryMediums.", false),
			mcpStringMapOpt("clientMetadata", "Parameter clientMetadata.", false),
		}
	},
	"cognito_admin_get_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
		}
	},
	"cognito_admin_update_user_attributes": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
			arrayOpt("userAttributes", "Parameter userAttributes.", true, map[string]any{"type": "object"}),
		}
	},
	"cognito_admin_delete_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
		}
	},
	"cognito_cognito_list_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			numberOpt("limit", "Parameter limit.", false),
			stringOpt("nextToken", "Parameter nextToken.", false),
		}
	},
	"cognito_cognito_create_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("groupName", "Parameter groupName.", true),
			stringOpt("description", "Parameter description.", false),
			stringOpt("roleArn", "Parameter roleArn.", false),
			numberOpt("precedence", "Parameter precedence.", false),
		}
	},
	"cognito_cognito_get_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("groupName", "The name of the group", true),
		}
	},
	"cognito_update_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("groupName", "The name of the group", true),
			stringOpt("description", "Parameter description.", false),
			stringOpt("roleArn", "Parameter roleArn.", false),
			numberOpt("precedence", "Parameter precedence.", false),
		}
	},
	"cognito_cognito_delete_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("groupName", "The name of the group", true),
		}
	},
	"cognito_list_user_pool_clients": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			numberOpt("maxResults", "Parameter maxResults.", false),
			stringOpt("nextToken", "Parameter nextToken.", false),
		}
	},
	"cognito_create_user_pool_client": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("clientName", "Parameter clientName.", true),
			mcpBoolOpt("generateSecret", "Parameter generateSecret.", false),
			numberOpt("refreshTokenValidity", "Parameter refreshTokenValidity.", false),
			numberOpt("accessTokenValidity", "Parameter accessTokenValidity.", false),
			numberOpt("idTokenValidity", "Parameter idTokenValidity.", false),
			mcpStringArrayOpt("explicitAuthFlows", "Parameter explicitAuthFlows.", false),
			mcpStringArrayOpt("allowedOAuthFlows", "Parameter allowedOAuthFlows.", false),
			mcpStringArrayOpt("allowedOAuthScopes", "Parameter allowedOAuthScopes.", false),
			mcpStringArrayOpt("callbackURLs", "Parameter callbackURLs.", false),
			mcpStringArrayOpt("logoutURLs", "Parameter logoutURLs.", false),
		}
	},
	"cognito_describe_user_pool_client": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("clientId", "The app client ID", true),
		}
	},
	"cognito_update_user_pool_client": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("clientId", "The app client ID", true),
			stringOpt("clientName", "Parameter clientName.", false),
			numberOpt("refreshTokenValidity", "Parameter refreshTokenValidity.", false),
			numberOpt("accessTokenValidity", "Parameter accessTokenValidity.", false),
			numberOpt("idTokenValidity", "Parameter idTokenValidity.", false),
			mcpStringArrayOpt("explicitAuthFlows", "Parameter explicitAuthFlows.", false),
		}
	},
	"cognito_delete_user_pool_client": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("clientId", "The app client ID", true),
		}
	},
	"cognito_admin_add_user_to_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
			stringOpt("groupName", "Parameter groupName.", true),
		}
	},
	"cognito_admin_list_groups_for_user": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
		}
	},
	"cognito_admin_remove_user_from_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
			stringOpt("groupName", "The name of the group", true),
		}
	},
	"cognito_cognito_list_users_in_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("groupName", "The name of the group", true),
		}
	},
	"cognito_admin_set_user_password": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("username", "The username of the user", true),
			stringOpt("password", "Parameter password.", true),
			mcpBoolOpt("permanent", "Parameter permanent.", false),
		}
	},
	"cognito_list_resource_servers": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
		}
	},
	"cognito_create_resource_server": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("identifier", "Parameter identifier.", true),
			stringOpt("name", "Parameter name.", true),
			arrayOpt("scopes", "Parameter scopes.", false, map[string]any{"type": "object"}),
		}
	},
	"cognito_describe_resource_server": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("identifier", "The resource server identifier", true),
		}
	},
	"cognito_delete_resource_server": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "The user pool ID", true),
			stringOpt("identifier", "The resource server identifier", true),
		}
	},
	"cognito_cognito_list_tags_for_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "Cognito user pool ID.", true),
		}
	},
	"cognito_cognito_update_tags": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "Cognito user pool ID.", true),
			mcpStringMapOpt("tags", "Tags to add or update.", false),
			mcpStringArrayOpt("removedKeys", "Tag keys to remove.", false),
		}
	},
	"cognito_initiate_auth": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clientId", "Parameter clientId.", true),
			stringOpt("authFlow", "Parameter authFlow.", true),
			mcpStringMapOpt("authParameters", "Parameter authParameters.", false),
		}
	},
	"cognito_admin_initiate_auth": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("userPoolId", "Parameter userPoolId.", true),
			stringOpt("clientId", "Parameter clientId.", true),
			stringOpt("authFlow", "Parameter authFlow.", true),
			mcpStringMapOpt("authParameters", "Parameter authParameters.", false),
		}
	},
	"cognito_respond_to_auth_challenge": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clientId", "Parameter clientId.", true),
			stringOpt("challengeName", "Parameter challengeName.", true),
			mcpStringMapOpt("challengeResponses", "Parameter challengeResponses.", false),
			stringOpt("session", "Parameter session.", false),
		}
	},
}

// RegisterCognitoTools registers all Cognito tool definitions with the MCP server.
// Registration fails if any Cognito registry tool has no schema or any schema
// has no matching registry tool.
func RegisterCognitoTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(cognitoToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "cognito_") {
			continue
		}
		optsFn, ok := cognitoToolOptions[spec.Name]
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
	for name := range cognitoToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("Cognito MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
