package mcp

import (
	"context"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type ElastiCacheAdapterProxy struct {
	ports.ProxyService
	port ports.ElastiCachePort
}

func (p *ElastiCacheAdapterProxy) ElastiCache() ports.ElastiCachePort { return p.port }
func (p *ElastiCacheAdapterProxy) Region() string                     { return "us-east-1" }

func newElastiCacheAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.ElastiCachePort) {
	t.Helper()
	port := mockports.NewElastiCachePort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterElastiCache(reg, &ElastiCacheAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterElastiCacheTools(srv))
	return srv, port
}

func elasticacheInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterElastiCacheTools_Coverage(t *testing.T) {
	srv, _ := newElastiCacheAdapterServer(t, false)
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
	got := srv.ToolNames()
	require.Len(t, got, len(want))
	seen := make(map[string]bool, len(got))
	for _, name := range got {
		require.False(t, seen[name], "duplicate tool name %q", name)
		seen[name] = true
	}
	byName := make(map[string]mcplib.Tool, len(got))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"elasticache_describe_cache_clusters": true, "elasticache_create_cache_cluster": false, "elasticache_delete_cache_cluster": false, "elasticache_describe_replication_groups": true, "elasticache_create_replication_group": false, "elasticache_delete_replication_group": false, "elasticache_describe_cache_parameter_groups": true, "elasticache_describe_cache_parameters": true, "elasticache_describe_cache_subnet_groups": true, "elasticache_describe_cache_security_groups": true, "elasticache_describe_snapshots": true, "elasticache_describe_update_actions": true}
	wantDestructive := map[string]bool{"elasticache_describe_cache_clusters": false, "elasticache_create_cache_cluster": false, "elasticache_delete_cache_cluster": true, "elasticache_describe_replication_groups": false, "elasticache_create_replication_group": false, "elasticache_delete_replication_group": true, "elasticache_describe_cache_parameter_groups": false, "elasticache_describe_cache_parameters": false, "elasticache_describe_cache_subnet_groups": false, "elasticache_describe_cache_security_groups": false, "elasticache_describe_snapshots": false, "elasticache_describe_update_actions": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.Equal(t, "object", tool.InputSchema.Type, "tool %s schema type", name)
		require.NotNil(t, tool.Annotations.ReadOnlyHint, "tool %s missing ReadOnlyHint", name)
		require.Equal(t, wantReadOnly[name], *tool.Annotations.ReadOnlyHint, "tool %s ReadOnlyHint", name)
		require.NotNil(t, tool.Annotations.DestructiveHint, "tool %s missing DestructiveHint", name)
		require.Equal(t, wantDestructive[name], *tool.Annotations.DestructiveHint, "tool %s DestructiveHint", name)
	}
	assertRequired(t, byName["elasticache_create_cache_cluster"], "cacheClusterId")
	assertRequired(t, byName["elasticache_describe_cache_parameters"], "cacheParameterGroupName")
}

func TestServer_InvokeElastiCache(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newElastiCacheAdapterServer(t, false)
		port.Mock.On("DescribeCacheClusters", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := elasticacheInvoke(t, srv, "elasticache_describe_cache_clusters", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newElastiCacheAdapterServer(t, false)
		port.Mock.On("CreateCacheCluster", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := elasticacheInvoke(t, srv, "elasticache_create_cache_cluster", map[string]any{"cacheClusterId": "cc1", "numCacheNodes": 1, "cacheNodeType": "cache.t3.micro", "engine": "redis"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newElastiCacheAdapterServer(t, false)
		port.Mock.On("DeleteCacheCluster", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := elasticacheInvoke(t, srv, "elasticache_delete_cache_cluster", map[string]any{"id": "cc1"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newElastiCacheAdapterServer(t, false)
		res := elasticacheInvoke(t, srv, "elasticache_describe_cache_parameters", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "cacheParameterGroupName is required")
		res = elasticacheInvoke(t, srv, "elasticache_describe_cache_clusters", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = elasticacheInvoke(t, srv, "elasticache_describe_cache_clusters", map[string]any{"maxRecords": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "maxRecords must be positive")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newElastiCacheAdapterServer(t, false)
		port.Mock.On("DescribeCacheClusters", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := elasticacheInvoke(t, srv, "elasticache_describe_cache_clusters", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeElastiCacheReadOnly(t *testing.T) {
	srv, port := newElastiCacheAdapterServer(t, true)
	for _, name := range []string{"elasticache_create_cache_cluster", "elasticache_delete_cache_cluster"} {
		res := elasticacheInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("DescribeCacheClusters", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := elasticacheInvoke(t, srv, "elasticache_describe_cache_clusters", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
