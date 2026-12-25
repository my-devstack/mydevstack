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

type OpenSearchAdapterProxy struct {
	ports.ProxyService
	port ports.OpenSearchPort
}

func (p *OpenSearchAdapterProxy) OpenSearch() ports.OpenSearchPort { return p.port }
func (p *OpenSearchAdapterProxy) Region() string                   { return "us-east-1" }

func newOpenSearchAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.OpenSearchPort) {
	t.Helper()
	port := mockports.NewOpenSearchPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterOpenSearch(reg, &OpenSearchAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterOpenSearchTools(srv))
	return srv, port
}

func opensearchInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterOpenSearchTools_Coverage(t *testing.T) {
	srv, _ := newOpenSearchAdapterServer(t, false)
	want := []string{
		"opensearch_list_domain_names",
		"opensearch_create_domain",
		"opensearch_describe_domain",
		"opensearch_delete_domain",
		"opensearch_update_domain_config",
		"opensearch_describe_domain_config",
		"opensearch_list_tags",
		"opensearch_add_tags",
		"opensearch_remove_tags",
		"opensearch_get_compatible_versions",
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
	wantReadOnly := map[string]bool{"opensearch_list_domain_names": true, "opensearch_create_domain": false, "opensearch_describe_domain": true, "opensearch_delete_domain": false, "opensearch_update_domain_config": false, "opensearch_describe_domain_config": true, "opensearch_list_tags": true, "opensearch_add_tags": false, "opensearch_remove_tags": false, "opensearch_get_compatible_versions": true}
	wantDestructive := map[string]bool{"opensearch_list_domain_names": false, "opensearch_create_domain": false, "opensearch_describe_domain": false, "opensearch_delete_domain": true, "opensearch_update_domain_config": false, "opensearch_describe_domain_config": false, "opensearch_list_tags": false, "opensearch_add_tags": false, "opensearch_remove_tags": true, "opensearch_get_compatible_versions": false}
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
	assertRequired(t, byName["opensearch_add_tags"], "arn", "tagList")
	assertRequired(t, byName["opensearch_remove_tags"], "arn", "tagKeys")
}

func TestServer_InvokeOpenSearch(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newOpenSearchAdapterServer(t, false)
		port.Mock.On("ListDomainNames", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := opensearchInvoke(t, srv, "opensearch_list_domain_names", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newOpenSearchAdapterServer(t, false)
		port.Mock.On("CreateDomain", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := opensearchInvoke(t, srv, "opensearch_create_domain", map[string]any{"domainName": "dom"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newOpenSearchAdapterServer(t, false)
		port.Mock.On("DeleteDomain", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := opensearchInvoke(t, srv, "opensearch_delete_domain", map[string]any{"domainName": "dom"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newOpenSearchAdapterServer(t, false)
		res := opensearchInvoke(t, srv, "opensearch_add_tags", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "arn is required")
		res = opensearchInvoke(t, srv, "opensearch_list_domain_names", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")

	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newOpenSearchAdapterServer(t, false)
		port.Mock.On("ListDomainNames", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := opensearchInvoke(t, srv, "opensearch_list_domain_names", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeOpenSearchReadOnly(t *testing.T) {
	srv, port := newOpenSearchAdapterServer(t, true)
	for _, name := range []string{"opensearch_create_domain", "opensearch_delete_domain"} {
		res := opensearchInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListDomainNames", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := opensearchInvoke(t, srv, "opensearch_list_domain_names", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
