package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// elasticacheToolOptions holds the typed input schema for every elasticache tool. Tool names
// match mcpservice.NamespacedToolName("elasticache", operationId).
var elasticacheToolOptions = map[string]func() []mcplib.ToolOption{
	"elasticache_describe_cache_clusters": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheClusterId", "Cache cluster ID filter.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
			mcpBoolOpt("showCacheNodeInfo", "Include cache node information.", false),
			mcpBoolOpt("showCacheClustersNotInReplicationGroups", "Include clusters not in replication groups.", false),
		}
	},
	"elasticache_create_cache_cluster": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheClusterId", "Cache cluster ID.", true),
			stringOpt("replicationGroupId", "Replication group ID.", false),
			numberOpt("numCacheNodes", "Number of cache nodes.", false),
			stringOpt("cacheNodeType", "Cache node type.", false),
			stringOpt("engine", "Cache engine (for example redis).", false),
			stringOpt("engineVersion", "Cache engine version.", false),
			stringOpt("cacheSubnetGroupName", "Cache subnet group name.", false),
			stringOpt("cacheParameterGroupName", "Cache parameter group name.", false),
			mcpStringArrayOpt("cacheSecurityGroupNames", "Cache security group names.", false),
			mcpStringArrayOpt("securityGroupIds", "VPC security group IDs.", false),
			numberOpt("port", "Port the cache cluster listens on.", false),
			mcpStringArrayOpt("snapshotArns", "Snapshot ARNs.", false),
			stringOpt("snapshotName", "Snapshot name.", false),
			stringOpt("preferredAvailabilityZone", "Preferred availability zone.", false),
			mcpStringArrayOpt("preferredAvailabilityZones", "Preferred availability zones.", false),
			stringOpt("preferredMaintenanceWindow", "Preferred maintenance window.", false),
			mcpBoolOpt("autoMinorVersionUpgrade", "Auto minor version upgrade.", false),
			numberOpt("snapshotRetentionLimit", "Snapshot retention limit in days.", false),
			stringOpt("snapshotWindow", "Daily snapshot window.", false),
			mcpBoolOpt("transitEncryptionEnabled", "Enable encryption in transit.", false),
			arrayOpt("tags", "Cache cluster tags.", false, map[string]any{"type": "object"}),
		}
	},
	"elasticache_delete_cache_cluster": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("id", "Cache cluster ID (routing alias).", false),
			stringOpt("cacheClusterId", "Cache cluster ID.", false),
			stringOpt("finalSnapshotIdentifier", "Final snapshot identifier.", false),
		}
	},
	"elasticache_describe_replication_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("replicationGroupId", "Replication group ID filter.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
	"elasticache_create_replication_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("replicationGroupId", "Replication group ID.", true),
			stringOpt("replicationGroupDescription", "Replication group description.", true),
			stringOpt("engine", "Cache engine (for example redis).", false),
			stringOpt("engineVersion", "Cache engine version.", false),
			stringOpt("cacheNodeType", "Cache node type.", false),
			stringOpt("cacheSubnetGroupName", "Cache subnet group name.", false),
			mcpStringArrayOpt("securityGroupIds", "Security group IDs.", false),
			numberOpt("numCacheClusters", "Number of cache clusters.", false),
			numberOpt("numNodeGroups", "Number of node groups (sharded clusters).", false),
			numberOpt("replicasPerNodeGroup", "Replicas per node group.", false),
			mcpBoolOpt("automaticFailoverEnabled", "Enable automatic failover.", false),
			mcpBoolOpt("atRestEncryptionEnabled", "Enable encryption at rest.", false),
			mcpBoolOpt("transitEncryptionEnabled", "Enable encryption in transit.", false),
			numberOpt("snapshotRetentionLimit", "Snapshot retention limit in days.", false),
			stringOpt("snapshotWindow", "Daily snapshot window.", false),
			mcpStringMapOpt("tags", "Tag key/value pairs.", false),
		}
	},
	"elasticache_delete_replication_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("id", "Replication group ID (routing alias).", false),
			stringOpt("replicationGroupId", "Replication group ID.", false),
			stringOpt("finalSnapshotIdentifier", "Final snapshot identifier.", false),
			mcpBoolOpt("retainPrimaryCluster", "Retain the primary cluster.", false),
		}
	},
	"elasticache_describe_cache_parameter_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheParameterGroupName", "Cache parameter group name filter.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
	"elasticache_describe_cache_parameters": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheParameterGroupName", "Cache parameter group name.", true),
			stringOpt("source", "Parameter source filter.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
	"elasticache_describe_cache_subnet_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheSubnetGroupName", "Cache subnet group name filter.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
	"elasticache_describe_cache_security_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheSecurityGroupName", "Cache security group name filter.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
	"elasticache_describe_snapshots": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cacheClusterId", "Cache cluster ID filter.", false),
			stringOpt("replicationGroupId", "Replication group ID filter.", false),
			stringOpt("snapshotName", "Snapshot name filter.", false),
			stringOpt("snapshotSource", "Snapshot source filter.", false),
			mcpBoolOpt("showNodeGroupConfig", "Include node group configuration.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
	"elasticache_describe_update_actions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpStringArrayOpt("cacheClusterIds", "Cache cluster IDs filter.", false),
			mcpStringArrayOpt("replicationGroupIds", "Replication group IDs filter.", false),
			stringOpt("engine", "Engine filter.", false),
			stringOpt("serviceUpdateName", "Service update name filter.", false),
			mcpStringArrayOpt("serviceUpdateStatus", "Service update status filter.", false),
			mcpStringArrayOpt("updateActionStatus", "Update action status filter.", false),
			mskObjectOpt("serviceUpdateTimeRange", "Service update time range filter.", false),
			mcpBoolOpt("showNodeLevelUpdateStatus", "Include node-level update status.", false),
			stringOpt("marker", "Pagination marker.", false),
			numberOpt("maxRecords", "Maximum number of items to return.", false),
		}
	},
}

// RegisterElastiCacheTools registers all ElastiCache tool definitions with the MCP server.
// Registration fails if any ElastiCache registry tool has no schema or any schema
// has no matching registry tool.
func RegisterElastiCacheTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(elasticacheToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "elasticache_") {
			continue
		}
		optsFn, ok := elasticacheToolOptions[spec.Name]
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
	for name := range elasticacheToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("ElastiCache MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
