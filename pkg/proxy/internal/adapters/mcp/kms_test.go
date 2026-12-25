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

type KMSAdapterProxy struct {
	ports.ProxyService
	port ports.KMSPort
}

func (p *KMSAdapterProxy) KMS() ports.KMSPort { return p.port }
func (p *KMSAdapterProxy) Region() string     { return "us-east-1" }

func newKMSAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.KMSPort) {
	t.Helper()
	port := mockports.NewKMSPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterKMS(reg, &KMSAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterKMSTools(srv))
	return srv, port
}

func kmsInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterKMSTools_Coverage(t *testing.T) {
	srv, _ := newKMSAdapterServer(t, false)
	want := []string{
		"kms_list_keys",
		"kms_create_key",
		"kms_describe_key",
		"kms_get_key_policy",
		"kms_enable_key",
		"kms_disable_key",
		"kms_schedule_key_deletion",
		"kms_delete_alias",
		"kms_encrypt",
		"kms_decrypt",
		"kms_generate_data_key",
		"kms_generate_random",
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
	wantReadOnly := map[string]bool{"kms_list_keys": true, "kms_create_key": false, "kms_describe_key": true, "kms_get_key_policy": true, "kms_enable_key": false, "kms_disable_key": false, "kms_schedule_key_deletion": false, "kms_delete_alias": false, "kms_encrypt": false, "kms_decrypt": false, "kms_generate_data_key": false, "kms_generate_random": false}
	wantDestructive := map[string]bool{"kms_list_keys": false, "kms_create_key": false, "kms_describe_key": false, "kms_get_key_policy": false, "kms_enable_key": false, "kms_disable_key": false, "kms_schedule_key_deletion": true, "kms_delete_alias": true, "kms_encrypt": false, "kms_decrypt": false, "kms_generate_data_key": false, "kms_generate_random": false}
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
	assertRequired(t, byName["kms_encrypt"], "keyId", "plaintext")
	assertRequired(t, byName["kms_decrypt"], "ciphertextBlob")
}

func TestServer_InvokeKMS(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newKMSAdapterServer(t, false)
		port.Mock.On("ListKeys", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := kmsInvoke(t, srv, "kms_list_keys", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newKMSAdapterServer(t, false)
		port.Mock.On("Encrypt", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := kmsInvoke(t, srv, "kms_encrypt", map[string]any{"keyId": "k", "plaintext": "aGVsbG8="})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newKMSAdapterServer(t, false)
		port.Mock.On("ScheduleKeyDeletion", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := kmsInvoke(t, srv, "kms_schedule_key_deletion", map[string]any{"keyId": "k", "pendingWindowInDays": 7})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newKMSAdapterServer(t, false)
		res := kmsInvoke(t, srv, "kms_encrypt", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "keyId is required")
		res = kmsInvoke(t, srv, "kms_list_keys", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = kmsInvoke(t, srv, "kms_list_keys", map[string]any{"limit": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "limit must be positive")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newKMSAdapterServer(t, false)
		port.Mock.On("ListKeys", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := kmsInvoke(t, srv, "kms_list_keys", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeKMSReadOnly(t *testing.T) {
	srv, port := newKMSAdapterServer(t, true)
	for _, name := range []string{"kms_encrypt", "kms_schedule_key_deletion"} {
		res := kmsInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListKeys", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := kmsInvoke(t, srv, "kms_list_keys", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
