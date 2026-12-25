package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

var secretsManagerToolOptions = map[string]func() []mcplib.ToolOption{
	"secretsmanager_list_secrets": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpBoolOpt("includePlannedDeletion", "Include secrets scheduled for deletion.", false),
			numberOpt("maxResults", "Maximum number of secrets to return (1-100).", false),
			stringOpt("nextToken", "Pagination token.", false),
			arrayOpt("filters", "Secret filters.", false, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key":    map[string]any{"type": "string"},
					"values": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
				"required": []string{"key"},
			}),
			stringOpt("sortOrder", "Sort order (asc or desc).", false),
		}
	},
	"secretsmanager_create_secret": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("name", "Secret name.", true),
			stringOpt("clientRequestToken", "Idempotency token.", false),
			stringOpt("description", "Secret description.", false),
			stringOpt("kmsKeyId", "KMS key ID for encryption.", false),
			stringOpt("secretBinary", "Base64-encoded secret binary value.", false),
			stringOpt("secretString", "Secret string value.", false),
			arrayOpt("tags", "Secret tags.", false, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key":   map[string]any{"type": "string"},
					"value": map[string]any{"type": "string"},
				},
				"required": []string{"key"},
			}),
		}
	},
	"secretsmanager_describe_secret": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("secretId", "Secret name or ARN.", true)}
	},
	"secretsmanager_update_secret": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("secretId", "Secret name or ARN.", true),
			stringOpt("clientRequestToken", "Idempotency token.", false),
			stringOpt("description", "Secret description.", false),
			stringOpt("kmsKeyId", "KMS key ID for encryption.", false),
			stringOpt("secretBinary", "Base64-encoded secret binary value.", false),
			stringOpt("secretString", "Secret string value.", false),
		}
	},
	"secretsmanager_delete_secret": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("secretId", "Secret name or ARN.", true),
			numberOpt("recoveryWindowInDays", "Recovery window in days.", false),
			mcpBoolOpt("forceDeleteWithoutRecovery", "Delete immediately without a recovery window.", false),
		}
	},
	"secretsmanager_restore_secret": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("secretId", "Secret name or ARN.", true)}
	},
	"secretsmanager_rotate_secret": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("secretId", "Secret name or ARN.", true),
			stringOpt("clientRequestToken", "Idempotency token.", false),
			stringOpt("rotationLambdaArn", "Rotation Lambda ARN.", false),
			mcpObjectOpt("rotationRules", "Rotation schedule rules.", false, map[string]any{
				"automaticallyAfterDays": map[string]any{"type": "number"},
				"duration":               map[string]any{"type": "string"},
				"scheduleExpression":     map[string]any{"type": "string"},
			}),
			mcpBoolOpt("rotateImmediately", "Trigger immediate rotation.", false),
		}
	},
	"secretsmanager_put_secret_value": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("secretId", "Secret name or ARN.", true),
			stringOpt("clientRequestToken", "Idempotency token.", false),
			stringOpt("secretBinary", "Base64-encoded secret binary value.", false),
			stringOpt("secretString", "Secret string value.", false),
			mcpStringArrayOpt("versionStages", "Version stage labels.", false),
		}
	},
	"secretsmanager_get_secret_value": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("secretId", "Secret name or ARN.", true),
			stringOpt("versionId", "Version ID of the secret value.", false),
			stringOpt("versionStage", "Version stage (default AWSCURRENT).", false),
		}
	},
	"secretsmanager_get_random_password_get": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			numberOpt("passwordLength", "Password length (1-4096).", false),
			stringOpt("excludeCharacters", "Characters to exclude.", false),
			mcpBoolOpt("excludeNumbers", "Exclude numbers.", false),
			mcpBoolOpt("excludePunctuation", "Exclude punctuation.", false),
			mcpBoolOpt("excludeUppercase", "Exclude uppercase letters.", false),
			mcpBoolOpt("excludeLowercase", "Exclude lowercase letters.", false),
			mcpBoolOpt("includeSpace", "Include space characters.", false),
			mcpBoolOpt("requireEachIncludedType", "Require at least one character from each included type.", false),
		}
	},
}

// RegisterSecretsManagerTools registers all Secrets Manager tool definitions.
func RegisterSecretsManagerTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(secretsManagerToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "secretsmanager_") {
			continue
		}
		optsFn, ok := secretsManagerToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range secretsManagerToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("secrets manager MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
