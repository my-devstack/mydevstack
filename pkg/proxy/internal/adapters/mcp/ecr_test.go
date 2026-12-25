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

type ECRAdapterProxy struct {
	ports.ProxyService
	port ports.ECRPort
}

func (p *ECRAdapterProxy) ECR() ports.ECRPort { return p.port }
func (p *ECRAdapterProxy) Region() string     { return "us-east-1" }

func newECRAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.ECRPort) {
	t.Helper()
	port := mockports.NewECRPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterECR(reg, &ECRAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterECRTools(srv))
	return srv, port
}

func ecrInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterECRTools_Coverage(t *testing.T) {
	srv, _ := newECRAdapterServer(t, false)
	want := []string{
		"ecr_describe_repositories",
		"ecr_create_repository",
		"ecr_describe_repository",
		"ecr_delete_repository",
		"ecr_get_authorization_token",
		"ecr_list_images",
		"ecr_describe_images",
		"ecr_batch_get_image",
		"ecr_batch_delete_image",
		"ecr_list_tags_for_resource",
		"ecr_update_tags",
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
	wantReadOnly := map[string]bool{"ecr_describe_repositories": true, "ecr_create_repository": false, "ecr_describe_repository": true, "ecr_delete_repository": false, "ecr_get_authorization_token": true, "ecr_list_images": true, "ecr_describe_images": true, "ecr_batch_get_image": true, "ecr_batch_delete_image": false, "ecr_list_tags_for_resource": true, "ecr_update_tags": false}
	wantDestructive := map[string]bool{"ecr_describe_repositories": false, "ecr_create_repository": false, "ecr_describe_repository": false, "ecr_delete_repository": true, "ecr_get_authorization_token": false, "ecr_list_images": false, "ecr_describe_images": false, "ecr_batch_get_image": false, "ecr_batch_delete_image": true, "ecr_list_tags_for_resource": false, "ecr_update_tags": false}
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
	assertRequired(t, byName["ecr_create_repository"], "repositoryName")
	assertRequired(t, byName["ecr_batch_delete_image"], "repositoryName", "imageIds")
}

func TestServer_InvokeECR(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newECRAdapterServer(t, false)
		port.Mock.On("DescribeRepositories", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := ecrInvoke(t, srv, "ecr_describe_repositories", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newECRAdapterServer(t, false)
		port.Mock.On("CreateRepository", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := ecrInvoke(t, srv, "ecr_create_repository", map[string]any{"repositoryName": "repo"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newECRAdapterServer(t, false)
		port.Mock.On("DeleteRepository", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := ecrInvoke(t, srv, "ecr_delete_repository", map[string]any{"repositoryName": "repo"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newECRAdapterServer(t, false)
		res := ecrInvoke(t, srv, "ecr_create_repository", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "repositoryName is required")
		res = ecrInvoke(t, srv, "ecr_describe_repositories", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = ecrInvoke(t, srv, "ecr_describe_repositories", map[string]any{"maxResults": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "maxResults must be positive")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newECRAdapterServer(t, false)
		port.Mock.On("DescribeRepositories", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := ecrInvoke(t, srv, "ecr_describe_repositories", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeECRReadOnly(t *testing.T) {
	srv, port := newECRAdapterServer(t, true)
	for _, name := range []string{"ecr_create_repository", "ecr_delete_repository"} {
		res := ecrInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("DescribeRepositories", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := ecrInvoke(t, srv, "ecr_describe_repositories", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
