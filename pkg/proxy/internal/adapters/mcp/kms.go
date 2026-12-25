package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// kmsToolOptions holds the typed input schema for every kms tool. Tool names
// match mcpservice.NamespacedToolName("kms", operationId).
var kmsToolOptions = map[string]func() []mcplib.ToolOption{
	"kms_list_keys": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			numberOpt("limit", "Parameter limit.", false),
			stringOpt("marker", "Parameter marker.", false),
		}
	},
	"kms_create_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("policy", "Key policy JSON string", false),
			stringOpt("description", "Parameter description.", false),
			stringOpt("keyUsage", "Parameter keyUsage.", false),
			stringOpt("keySpec", "Parameter keySpec.", false),
			stringOpt("origin", "Parameter origin.", false),
			stringOpt("customKeyStoreId", "Parameter customKeyStoreId.", false),
			mcpBoolOpt("bypassPolicyLockoutSafetyCheck", "Parameter bypassPolicyLockoutSafetyCheck.", false),
			arrayOpt("tags", "Parameter tags.", false, map[string]any{"type": "object"}),
			mcpBoolOpt("multiRegion", "Parameter multiRegion.", false),
			stringOpt("xksKeyId", "Parameter xksKeyId.", false),
		}
	},
	"kms_describe_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "KMS key ID (UUID or alias)", true),
		}
	},
	"kms_get_key_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "KMS key ID (UUID or alias)", true),
			stringOpt("policyName", "KMS key policy name", false),
		}
	},
	"kms_enable_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "KMS key ID (UUID or alias)", true),
		}
	},
	"kms_disable_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "KMS key ID (UUID or alias)", true),
		}
	},
	"kms_schedule_key_deletion": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "KMS key ID (UUID or alias)", true),
			numberOpt("pendingWindowInDays", "Parameter pendingWindowInDays.", false),
		}
	},
	"kms_delete_alias": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("aliasName", "KMS alias name (with or without \"alias/\" prefix)", true),
		}
	},
	"kms_encrypt": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "Parameter keyId.", true),
			stringOpt("plaintext", "Base64-encoded plaintext to encrypt", true),
			mcpStringMapOpt("encryptionContext", "Parameter encryptionContext.", false),
			mcpStringArrayOpt("grantTokens", "Parameter grantTokens.", false),
			stringOpt("encryptionAlgorithm", "Parameter encryptionAlgorithm.", false),
		}
	},
	"kms_decrypt": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("ciphertextBlob", "Base64-encoded ciphertext to decrypt", true),
			mcpStringMapOpt("encryptionContext", "Parameter encryptionContext.", false),
			stringOpt("keyId", "Parameter keyId.", false),
			mcpStringArrayOpt("grantTokens", "Parameter grantTokens.", false),
			stringOpt("encryptionAlgorithm", "Parameter encryptionAlgorithm.", false),
		}
	},
	"kms_generate_data_key": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyId", "Parameter keyId.", true),
			stringOpt("keySpec", "Parameter keySpec.", false),
			numberOpt("numberOfBytes", "Parameter numberOfBytes.", false),
			mcpStringMapOpt("encryptionContext", "Parameter encryptionContext.", false),
			mcpStringArrayOpt("grantTokens", "Parameter grantTokens.", false),
		}
	},
	"kms_generate_random": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			numberOpt("numberOfBytes", "Parameter numberOfBytes.", false),
		}
	},
}

// RegisterKMSTools registers all KMS tool definitions with the MCP server.
// Registration fails if any KMS registry tool has no schema or any schema
// has no matching registry tool.
func RegisterKMSTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(kmsToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "kms_") {
			continue
		}
		optsFn, ok := kmsToolOptions[spec.Name]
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
	for name := range kmsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("KMS MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
