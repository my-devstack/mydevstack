package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// rdsFilterItemSchema is the shared JSON schema for one RDS filter argument.
var rdsFilterItemSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"name": map[string]any{"type": "string"},
		"values": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
	},
	"required": []string{"name"},
}

// rdsTagItemSchema is the shared JSON schema for one RDS tag argument.
var rdsTagItemSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"key":   map[string]any{"type": "string"},
		"value": map[string]any{"type": "string"},
	},
	"required": []string{"key", "value"},
}

// rdsToolOptions holds the typed input schema for every RDS tool. Tool names
// match mcpservice.NamespacedToolName("rds", operationId).
var rdsToolOptions = map[string]func() []mcplib.ToolOption{
	"rds_describe_db_instances": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("dbInstanceIdentifier", "DB instance identifier.", false),
			arrayOpt("filters", "Filters applied to the DB instances.", false, rdsFilterItemSchema),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of DB instances to return.", false),
		}
	},
	"rds_create_db_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("dbInstanceIdentifier", "DB instance identifier.", true),
			stringOpt("dbInstanceClass", "DB instance class (for example db.t3.micro).", true),
			stringOpt("engine", "Database engine (for example postgres).", true),
			stringOpt("engineVersion", "Database engine version.", false),
			stringOpt("masterUsername", "Master username.", false),
			stringOpt("masterUserPassword", "Master user password.", false),
			numberOpt("allocatedStorage", "Allocated storage in gigabytes.", false),
			stringOpt("dbName", "Database name.", false),
			numberOpt("port", "Port the database listens on.", false),
			arrayOpt("vpcSecurityGroupIds", "VPC security group IDs.", false, map[string]any{"type": "string"}),
			rdsBoolOpt("publiclyAccessible", "Make the DB instance publicly accessible.", false),
			rdsBoolOpt("multiAZ", "Enable Multi-AZ deployment.", false),
			stringOpt("storageType", "Storage type.", false),
			numberOpt("backupRetentionPeriod", "Backup retention period in days.", false),
			stringOpt("preferredBackupWindow", "Preferred backup window.", false),
			stringOpt("preferredMaintenanceWindow", "Preferred maintenance window.", false),
			rdsBoolOpt("deletionProtection", "Enable deletion protection.", false),
			rdsBoolOpt("enableIamDatabaseAuthentication", "Enable IAM database authentication.", false),
			stringOpt("kmsKeyId", "KMS key ID for storage encryption.", false),
			stringOpt("availabilityZone", "Availability zone.", false),
			stringOpt("dbSubnetGroupName", "DB subnet group name.", false),
			stringOpt("optionGroupName", "Option group name.", false),
			stringOpt("licenseModel", "License model.", false),
			rdsBoolOpt("storageEncrypted", "Encrypt storage.", false),
			arrayOpt("tags", "DB instance tags.", false, rdsTagItemSchema),
		}
	},
	"rds_delete_db_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("id", "DB instance identifier alias.", false),
			stringOpt("dbInstanceIdentifier", "DB instance identifier.", false),
			rdsBoolOpt("skipFinalSnapshot", "Skip the final DB snapshot.", false),
			stringOpt("finalDbSnapshotIdentifier", "Final DB snapshot identifier.", false),
			rdsBoolOpt("deleteAutomatedBackups", "Delete automated backups.", false),
		}
	},
	"rds_modify_db_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("id", "DB instance identifier alias.", false),
			stringOpt("dbInstanceIdentifier", "DB instance identifier.", false),
			stringOpt("dbInstanceClass", "New DB instance class.", false),
			numberOpt("allocatedStorage", "New allocated storage in gigabytes.", false),
			stringOpt("masterUserPassword", "New master user password.", false),
			stringOpt("newDbInstanceIdentifier", "New DB instance identifier.", false),
			numberOpt("backupRetentionPeriod", "Backup retention period in days.", false),
			stringOpt("preferredBackupWindow", "Preferred backup window.", false),
			rdsBoolOpt("multiAZ", "Enable Multi-AZ deployment.", false),
			stringOpt("storageType", "Storage type.", false),
			rdsBoolOpt("publiclyAccessible", "Make the DB instance publicly accessible.", false),
			rdsBoolOpt("deletionProtection", "Enable deletion protection.", false),
			arrayOpt("vpcSecurityGroupIds", "VPC security group IDs.", false, map[string]any{"type": "string"}),
			stringOpt("engineVersion", "New engine version.", false),
			rdsBoolOpt("applyImmediately", "Apply changes immediately.", false),
			numberOpt("dbPortNumber", "New database port.", false),
		}
	},
	"rds_reboot_db_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("id", "DB instance identifier alias.", false),
			stringOpt("dbInstanceIdentifier", "DB instance identifier.", false),
			rdsBoolOpt("forceFailover", "Force failover.", false),
		}
	},
	"rds_describe_db_subnet_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("dbSubnetGroupName", "DB subnet group name.", false),
			arrayOpt("filters", "Filters applied to the DB subnet groups.", false, rdsFilterItemSchema),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of DB subnet groups to return.", false),
		}
	},
	"rds_describe_db_engine_versions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("engine", "Database engine (for example postgres).", false),
			stringOpt("engineVersion", "Database engine version.", false),
			stringOpt("dbParameterGroupFamily", "DB parameter group family.", false),
			rdsBoolOpt("defaultOnly", "List only default engine versions.", false),
			arrayOpt("filters", "Filters applied to the engine versions.", false, rdsFilterItemSchema),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of engine versions to return.", false),
			rdsBoolOpt("listSupportedCharacterSets", "List supported character sets.", false),
			rdsBoolOpt("listSupportedTimezones", "List supported timezones.", false),
			rdsBoolOpt("includeAll", "Include all engine versions.", false),
		}
	},
}

// RegisterRDSTools registers all RDS tool definitions with the MCP server.
// Registration fails if any RDS registry tool has no schema or any schema
// has no matching registry tool.
func RegisterRDSTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(rdsToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "rds_") {
			continue
		}
		optsFn, ok := rdsToolOptions[spec.Name]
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
	for name := range rdsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("RDS MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func rdsBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}
