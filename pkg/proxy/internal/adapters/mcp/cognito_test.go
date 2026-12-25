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

type CognitoAdapterProxy struct {
	ports.ProxyService
	port ports.CognitoPort
}

func (p *CognitoAdapterProxy) Cognito() ports.CognitoPort { return p.port }
func (p *CognitoAdapterProxy) Region() string             { return "us-east-1" }

func newCognitoAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.CognitoPort) {
	t.Helper()
	port := mockports.NewCognitoPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterCognito(reg, &CognitoAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterCognitoTools(srv))
	return srv, port
}

func cognitoInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterCognitoTools_Coverage(t *testing.T) {
	srv, _ := newCognitoAdapterServer(t, false)
	want := []string{
		"cognito_list_user_pools",
		"cognito_create_user_pool",
		"cognito_describe_user_pool",
		"cognito_delete_user_pool",
		"cognito_update_user_pool",
		"cognito_cognito_list_users",
		"cognito_admin_create_user",
		"cognito_admin_get_user",
		"cognito_admin_update_user_attributes",
		"cognito_admin_delete_user",
		"cognito_cognito_list_groups",
		"cognito_cognito_create_group",
		"cognito_cognito_get_group",
		"cognito_update_group",
		"cognito_cognito_delete_group",
		"cognito_list_user_pool_clients",
		"cognito_create_user_pool_client",
		"cognito_describe_user_pool_client",
		"cognito_update_user_pool_client",
		"cognito_delete_user_pool_client",
		"cognito_admin_add_user_to_group",
		"cognito_admin_list_groups_for_user",
		"cognito_admin_remove_user_from_group",
		"cognito_cognito_list_users_in_group",
		"cognito_admin_set_user_password",
		"cognito_list_resource_servers",
		"cognito_create_resource_server",
		"cognito_describe_resource_server",
		"cognito_delete_resource_server",
		"cognito_cognito_list_tags_for_resource",
		"cognito_cognito_update_tags",
		"cognito_initiate_auth",
		"cognito_admin_initiate_auth",
		"cognito_respond_to_auth_challenge",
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
	wantReadOnly := map[string]bool{"cognito_list_user_pools": true, "cognito_create_user_pool": false, "cognito_describe_user_pool": true, "cognito_delete_user_pool": false, "cognito_update_user_pool": false, "cognito_cognito_list_users": true, "cognito_admin_create_user": false, "cognito_admin_get_user": true, "cognito_admin_update_user_attributes": false, "cognito_admin_delete_user": false, "cognito_cognito_list_groups": true, "cognito_cognito_create_group": false, "cognito_cognito_get_group": true, "cognito_update_group": false, "cognito_cognito_delete_group": false, "cognito_list_user_pool_clients": true, "cognito_create_user_pool_client": false, "cognito_describe_user_pool_client": true, "cognito_update_user_pool_client": false, "cognito_delete_user_pool_client": false, "cognito_admin_add_user_to_group": false, "cognito_admin_list_groups_for_user": true, "cognito_admin_remove_user_from_group": false, "cognito_cognito_list_users_in_group": true, "cognito_admin_set_user_password": false, "cognito_list_resource_servers": true, "cognito_create_resource_server": false, "cognito_describe_resource_server": true, "cognito_delete_resource_server": false, "cognito_cognito_list_tags_for_resource": true, "cognito_cognito_update_tags": false, "cognito_initiate_auth": false, "cognito_admin_initiate_auth": false, "cognito_respond_to_auth_challenge": false}
	wantDestructive := map[string]bool{"cognito_list_user_pools": false, "cognito_create_user_pool": false, "cognito_describe_user_pool": false, "cognito_delete_user_pool": true, "cognito_update_user_pool": false, "cognito_cognito_list_users": false, "cognito_admin_create_user": false, "cognito_admin_get_user": false, "cognito_admin_update_user_attributes": false, "cognito_admin_delete_user": true, "cognito_cognito_list_groups": false, "cognito_cognito_create_group": false, "cognito_cognito_get_group": false, "cognito_update_group": false, "cognito_cognito_delete_group": true, "cognito_list_user_pool_clients": false, "cognito_create_user_pool_client": false, "cognito_describe_user_pool_client": false, "cognito_update_user_pool_client": false, "cognito_delete_user_pool_client": true, "cognito_admin_add_user_to_group": false, "cognito_admin_list_groups_for_user": false, "cognito_admin_remove_user_from_group": true, "cognito_cognito_list_users_in_group": false, "cognito_admin_set_user_password": false, "cognito_list_resource_servers": false, "cognito_create_resource_server": false, "cognito_describe_resource_server": false, "cognito_delete_resource_server": true, "cognito_cognito_list_tags_for_resource": false, "cognito_cognito_update_tags": false, "cognito_initiate_auth": false, "cognito_admin_initiate_auth": false, "cognito_respond_to_auth_challenge": false}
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
	assertRequired(t, byName["cognito_create_user_pool"], "poolName")
	assertRequired(t, byName["cognito_cognito_list_tags_for_resource"], "userPoolId")
}

func TestServer_InvokeCognito(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newCognitoAdapterServer(t, false)
		port.Mock.On("ListUserPools", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := cognitoInvoke(t, srv, "cognito_list_user_pools", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newCognitoAdapterServer(t, false)
		port.Mock.On("CreateUserPool", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := cognitoInvoke(t, srv, "cognito_create_user_pool", map[string]any{"poolName": "alpha"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newCognitoAdapterServer(t, false)
		port.Mock.On("DeleteUserPool", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := cognitoInvoke(t, srv, "cognito_delete_user_pool", map[string]any{"userPoolId": "pool-1"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newCognitoAdapterServer(t, false)
		res := cognitoInvoke(t, srv, "cognito_describe_user_pool", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "userPoolId is required")
		res = cognitoInvoke(t, srv, "cognito_list_user_pools", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = cognitoInvoke(t, srv, "cognito_list_user_pools", map[string]any{"maxResults": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "maxResults must be positive")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newCognitoAdapterServer(t, false)
		port.Mock.On("ListUserPools", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := cognitoInvoke(t, srv, "cognito_list_user_pools", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeCognitoReadOnly(t *testing.T) {
	srv, port := newCognitoAdapterServer(t, true)
	for _, name := range []string{"cognito_create_user_pool", "cognito_delete_user_pool"} {
		res := cognitoInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListUserPools", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := cognitoInvoke(t, srv, "cognito_list_user_pools", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
