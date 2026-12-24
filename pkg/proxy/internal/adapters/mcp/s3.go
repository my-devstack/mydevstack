package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
)

// s3ToolOptions holds the typed input schema for every S3 tool. Tool names
// match mcpservice.NamespacedToolName("s3", operationId).
var s3ToolOptions = map[string]func() []mcplib.ToolOption{
	"s3_list_buckets": func() []mcplib.ToolOption {
		return nil
	},
	"s3_create_bucket": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("acl", "Canned ACL (for example private).", false),
			stringOpt("region", "Bucket region (LocationConstraint).", false),
		}
	},
	"s3_delete_bucket": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("expectedBucketOwner", "Expected account ID of the bucket owner.", false),
		}
	},
	"s3_head_bucket": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_list_objects_v2": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("prefix", "Only list keys beginning with this prefix.", false),
			stringOpt("delimiter", "Delimiter used to group keys (for example /).", false),
			numberOpt("maxKeys", "Maximum number of keys to return.", false),
			stringOpt("continuationToken", "Continuation token for pagination.", false),
			stringOpt("startAfter", "Start listing after this key.", false),
			stringOpt("encodingType", "Encoding type for key names (for example url).", false),
		}
	},
	"s3_put_object": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("key", "Object key.", true),
			stringOpt("body", "Object body as a string.", true),
			stringOpt("contentType", "Content-Type header for the object.", false),
			mcplib.WithObject("metadata", mcplib.Description("User metadata key/value pairs.")),
		}
	},
	"s3_get_object": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("key", "Object key.", true),
			stringOpt("versionId", "Object version ID.", false),
		}
	},
	"s3_delete_object": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("key", "Object key.", true),
			stringOpt("versionId", "Object version ID.", false),
		}
	},
	"s3_head_object": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("key", "Object key.", true),
			stringOpt("versionId", "Object version ID.", false),
		}
	},
	"s3_list_object_versions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("prefix", "Only list versions for keys beginning with this prefix.", false),
			stringOpt("delimiter", "Delimiter used to group keys.", false),
			stringOpt("keyMarker", "Key marker for pagination.", false),
			stringOpt("versionIdMarker", "Version ID marker for pagination.", false),
			numberOpt("maxKeys", "Maximum number of versions to return.", false),
		}
	},
	"s3_presign_get_object": func() []mcplib.ToolOption {
		return presignOptions()
	},
	"s3_presign_put_object": func() []mcplib.ToolOption {
		return presignOptions()
	},
	"s3_get_bucket_versioning": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_bucket_versioning": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			mcplib.WithString("status", mcplib.Required(), mcplib.Description("Versioning status."), mcplib.Enum("Enabled", "Suspended")),
			mcplib.WithString("mfaDelete", mcplib.Description("MFA delete status."), mcplib.Enum("Enabled", "Disabled")),
		}
	},
	"s3_get_bucket_encryption": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_bucket_encryption": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("sseAlgorithm", "Server-side encryption algorithm (AES256 or aws:kms).", true),
			stringOpt("kmsKeyId", "KMS key ID for aws:kms.", false),
			mcplib.WithBoolean("bucketKeyEnabled", mcplib.Description("Enable S3 Bucket Key.")),
		}
	},
	"s3_get_bucket_tagging": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_bucket_tagging": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			arrayOpt("tags", "Bucket tag set; replaces existing tags.", true, map[string]any{
				"type": "object",
				"properties": map[string]any{
					"key":   map[string]any{"type": "string"},
					"value": map[string]any{"type": "string"},
				},
				"required": []string{"key", "value"},
			}),
		}
	},
	"s3_get_bucket_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_bucket_policy": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			stringOpt("policy", "Bucket policy document as a JSON string.", true),
		}
	},
	"s3_get_public_access_block": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_public_access_block": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			mcplib.WithBoolean("blockPublicAcls", mcplib.Description("Block public ACLs.")),
			mcplib.WithBoolean("ignorePublicAcls", mcplib.Description("Ignore public ACLs.")),
			mcplib.WithBoolean("blockPublicPolicy", mcplib.Description("Block public bucket policies.")),
			mcplib.WithBoolean("restrictPublicBuckets", mcplib.Description("Restrict public bucket access.")),
		}
	},
	"s3_get_bucket_notification_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_bucket_notification_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			configurationOpt("AWS NotificationConfiguration object (TopicConfigurations, QueueConfigurations, LambdaFunctionConfigurations)."),
		}
	},
	"s3_get_bucket_lifecycle_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
	"s3_put_bucket_lifecycle_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("bucket", "S3 bucket name.", true),
			configurationOpt("AWS BucketLifecycleConfiguration object with Rules."),
		}
	},
	"s3_delete_bucket_lifecycle_configuration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("bucket", "S3 bucket name.", true)}
	},
}

// RegisterS3Tools registers all S3 tool definitions with the MCP server.
// Registration fails if any S3 registry tool has no schema or any schema has
// no matching registry tool.
func RegisterS3Tools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(s3ToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "s3_") {
			continue
		}
		optsFn, ok := s3ToolOptions[spec.Name]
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
	for name := range s3ToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("S3 MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func buildTool(spec mcpservice.ToolSpec, options []mcplib.ToolOption) mcplib.Tool {
	base := []mcplib.ToolOption{
		mcplib.WithDescription(spec.Description),
		mcplib.WithToolTitle(spec.Name),
		mcplib.WithReadOnlyHintAnnotation(spec.ReadOnly),
		mcplib.WithDestructiveHintAnnotation(spec.Destructive),
		mcplib.WithIdempotentHintAnnotation(false),
	}
	base = append(base, options...)
	return mcplib.NewTool(spec.Name, base...)
}

func presignOptions() []mcplib.ToolOption {
	return []mcplib.ToolOption{
		stringOpt("bucket", "S3 bucket name.", true),
		stringOpt("key", "Object key.", true),
		numberOpt("expiresSeconds", "URL expiry in seconds (default 3600).", false),
	}
}

func stringOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithString(name, opts...)
}

func numberOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithNumber(name, opts...)
}

func arrayOpt(name, description string, required bool, itemSchema map[string]any) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description), mcplib.Items(itemSchema)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithArray(name, opts...)
}

func configurationOpt(description string) mcplib.ToolOption {
	return mcplib.WithObject("configuration", mcplib.Required(), mcplib.Description(description))
}
