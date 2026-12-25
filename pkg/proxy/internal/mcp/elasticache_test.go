package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type ElastiCacheTestProxy struct {
	ports.ProxyService
	port ports.ElastiCachePort
}

func (p *ElastiCacheTestProxy) ElastiCache() ports.ElastiCachePort { return p.port }
func (p *ElastiCacheTestProxy) Region() string                     { return "us-east-1" }

func newElastiCacheTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.ElastiCachePort) {
	t.Helper()
	port := mockports.NewElastiCachePort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterElastiCache(reg, &ElastiCacheTestProxy{port: port}))
	return reg, port
}

func TestElastiCache_Registration(t *testing.T) {
	reg, _ := newElastiCacheTestRegistry(t, false)
	want := []string{
		"elasticache_describe_cache_clusters",
		"elasticache_create_cache_cluster",
		"elasticache_delete_cache_cluster",
		"elasticache_describe_replication_groups",
		"elasticache_create_replication_group",
		"elasticache_delete_replication_group",
		"elasticache_describe_cache_parameter_groups",
		"elasticache_describe_cache_parameters",
		"elasticache_describe_cache_subnet_groups",
		"elasticache_describe_cache_security_groups",
		"elasticache_describe_snapshots",
		"elasticache_describe_update_actions",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"elasticache_describe_cache_clusters": true, "elasticache_create_cache_cluster": false, "elasticache_delete_cache_cluster": false, "elasticache_describe_replication_groups": true, "elasticache_create_replication_group": false, "elasticache_delete_replication_group": false, "elasticache_describe_cache_parameter_groups": true, "elasticache_describe_cache_parameters": true, "elasticache_describe_cache_subnet_groups": true, "elasticache_describe_cache_security_groups": true, "elasticache_describe_snapshots": true, "elasticache_describe_update_actions": true}
	wantDestructive := map[string]bool{"elasticache_describe_cache_clusters": false, "elasticache_create_cache_cluster": false, "elasticache_delete_cache_cluster": true, "elasticache_describe_replication_groups": false, "elasticache_create_replication_group": false, "elasticache_delete_replication_group": true, "elasticache_describe_cache_parameter_groups": false, "elasticache_describe_cache_parameters": false, "elasticache_describe_cache_subnet_groups": false, "elasticache_describe_cache_security_groups": false, "elasticache_describe_snapshots": false, "elasticache_describe_update_actions": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestElastiCache_Validation(t *testing.T) {
	reg, _ := newElastiCacheTestRegistry(t, false)
	_, err := callTool(t, reg, "elasticache_describe_cache_clusters", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "elasticache_describe_cache_parameters", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "cacheParameterGroupName is required")
	_, err = callTool(t, reg, "elasticache_describe_cache_clusters", `{"maxRecords":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "maxRecords must be positive")
}

func TestElastiCache_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newElastiCacheTestRegistry(t, false)
	port.Mock.On("DescribeCacheClusters", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "elasticache_describe_cache_clusters", `{"cacheClusterId":"cc1","maxRecords":5,"marker":"m"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("DescribeCacheClusters", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "elasticache_describe_cache_clusters", `{"cacheClusterId":"cc1","maxRecords":5,"marker":"m"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestElastiCache_ReadOnlyMode(t *testing.T) {
	reg, port := newElastiCacheTestRegistry(t, true)
	for _, def := range elasticacheOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("elasticache", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("DescribeCacheClusters", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "elasticache_describe_cache_clusters", `{"cacheClusterId":"cc1","maxRecords":5,"marker":"m"}`)
	require.NoError(t, err)
}

func TestElastiCache_AllPortMethods(t *testing.T) {
	reg, port := newElastiCacheTestRegistry(t, false)
	cases := []struct {
		tool   string
		method string
		args   string
		out    any
	}{
		{"elasticache_describe_cache_clusters", "DescribeCacheClusters", `{"cacheClusterId":"cc1"}`, &elasticache.DescribeCacheClustersOutput{Marker: aws.String("next")}},
		{"elasticache_create_cache_cluster", "CreateCacheCluster", `{"cacheClusterId":"cc1","numCacheNodes":1,"cacheNodeType":"cache.t3.micro","engine":"redis"}`, &elasticache.CreateCacheClusterOutput{}},
		{"elasticache_delete_cache_cluster", "DeleteCacheCluster", `{"id":"cc1","finalSnapshotIdentifier":"snap"}`, &elasticache.DeleteCacheClusterOutput{}},
		{"elasticache_describe_replication_groups", "DescribeReplicationGroups", `{"replicationGroupId":"rg1","maxRecords":5}`, &elasticache.DescribeReplicationGroupsOutput{Marker: aws.String("next")}},
		{"elasticache_create_replication_group", "CreateReplicationGroup", `{"replicationGroupId":"rg1","replicationGroupDescription":"desc"}`, &elasticache.CreateReplicationGroupOutput{}},
		{"elasticache_delete_replication_group", "DeleteReplicationGroup", `{"replicationGroupId":"rg1","retainPrimaryCluster":true}`, &elasticache.DeleteReplicationGroupOutput{}},
		{"elasticache_describe_cache_parameter_groups", "DescribeCacheParameterGroups", `{"cacheParameterGroupName":"pg1"}`, &elasticache.DescribeCacheParameterGroupsOutput{}},
		{"elasticache_describe_cache_parameters", "DescribeCacheParameters", `{"cacheParameterGroupName":"pg1","source":"user"}`, &elasticache.DescribeCacheParametersOutput{}},
		{"elasticache_describe_cache_subnet_groups", "DescribeCacheSubnetGroups", `{"cacheSubnetGroupName":"sg1"}`, &elasticache.DescribeCacheSubnetGroupsOutput{}},
		{"elasticache_describe_cache_security_groups", "DescribeCacheSecurityGroups", `{"cacheSecurityGroupName":"csg1"}`, &elasticache.DescribeCacheSecurityGroupsOutput{}},
		{"elasticache_describe_snapshots", "DescribeSnapshots", `{"cacheClusterId":"cc1","snapshotName":"snap"}`, &elasticache.DescribeSnapshotsOutput{}},
		{"elasticache_describe_update_actions", "DescribeUpdateActions", `{"cacheClusterIds":["cc1"],"serviceUpdateStatus":["available"],"showNodeLevelUpdateStatus":true}`, &elasticache.DescribeUpdateActionsOutput{}},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			port.Mock.On(tc.method, mock.Anything, mock.Anything).Return(tc.out, nil).Once()
			res, err := callTool(t, reg, tc.tool, tc.args)
			require.NoError(t, err)
			require.NotNil(t, res)
		})
	}
}

func TestElastiCache_DeleteInputMapping(t *testing.T) {
	reg, port := newElastiCacheTestRegistry(t, false)
	port.EXPECT().DeleteCacheCluster(mock.Anything, mock.MatchedBy(func(in *elasticache.DeleteCacheClusterInput) bool {
		return aws.ToString(in.CacheClusterId) == "cc1" && aws.ToString(in.FinalSnapshotIdentifier) == "snap"
	})).Return(&elasticache.DeleteCacheClusterOutput{}, nil).Once()
	_, err := callTool(t, reg, "elasticache_delete_cache_cluster", `{"id":"cc1","finalSnapshotIdentifier":"snap"}`)
	require.NoError(t, err)

	port.EXPECT().DeleteReplicationGroup(mock.Anything, mock.MatchedBy(func(in *elasticache.DeleteReplicationGroupInput) bool {
		return aws.ToString(in.ReplicationGroupId) == "rg1" && aws.ToBool(in.RetainPrimaryCluster)
	})).Return(&elasticache.DeleteReplicationGroupOutput{}, nil).Once()
	_, err = callTool(t, reg, "elasticache_delete_replication_group", `{"id":"rg1","retainPrimaryCluster":true}`)
	require.NoError(t, err)
	_, err = callTool(t, reg, "elasticache_delete_replication_group", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "replicationGroupId is required")
}
