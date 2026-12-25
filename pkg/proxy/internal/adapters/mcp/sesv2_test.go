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

type SESv2AdapterProxy struct {
	ports.ProxyService
	port ports.SESv2Port
}

func (p *SESv2AdapterProxy) SESv2() ports.SESv2Port { return p.port }
func (p *SESv2AdapterProxy) Region() string         { return "us-east-1" }

func newSESv2AdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.SESv2Port) {
	t.Helper()
	port := mockports.NewSESv2Port(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterSESv2(reg, &SESv2AdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterSESv2Tools(srv))
	return srv, port
}

func sesv2Invoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterSESv2Tools_Coverage(t *testing.T) {
	srv, _ := newSESv2AdapterServer(t, false)
	want := []string{
		"sesv2_list_email_identities",
		"sesv2_create_email_identity",
		"sesv2_get_email_identity",
		"sesv2_delete_email_identity",
		"sesv2_send_email",
		"sesv2_send_bulk_email",
		"sesv2_list_email_templates",
		"sesv2_create_email_template",
		"sesv2_get_email_template",
		"sesv2_update_email_template",
		"sesv2_delete_email_template",
		"sesv2_list_custom_verification_email_templates",
		"sesv2_get_custom_verification_email_template",
		"sesv2_list_dedicated_ip_pools",
		"sesv2_get_dedicated_ip_pool",
		"sesv2_get_dedicated_ip_pool_warmup_attributes",
		"sesv2_list_suppressed_destinations",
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
	wantReadOnly := map[string]bool{"sesv2_list_email_identities": true, "sesv2_create_email_identity": false, "sesv2_get_email_identity": true, "sesv2_delete_email_identity": false, "sesv2_send_email": false, "sesv2_send_bulk_email": false, "sesv2_list_email_templates": true, "sesv2_create_email_template": false, "sesv2_get_email_template": true, "sesv2_update_email_template": false, "sesv2_delete_email_template": false, "sesv2_list_custom_verification_email_templates": true, "sesv2_get_custom_verification_email_template": true, "sesv2_list_dedicated_ip_pools": true, "sesv2_get_dedicated_ip_pool": true, "sesv2_get_dedicated_ip_pool_warmup_attributes": true, "sesv2_list_suppressed_destinations": true}
	wantDestructive := map[string]bool{"sesv2_list_email_identities": false, "sesv2_create_email_identity": false, "sesv2_get_email_identity": false, "sesv2_delete_email_identity": true, "sesv2_send_email": false, "sesv2_send_bulk_email": false, "sesv2_list_email_templates": false, "sesv2_create_email_template": false, "sesv2_get_email_template": false, "sesv2_update_email_template": false, "sesv2_delete_email_template": true, "sesv2_list_custom_verification_email_templates": false, "sesv2_get_custom_verification_email_template": false, "sesv2_list_dedicated_ip_pools": false, "sesv2_get_dedicated_ip_pool": false, "sesv2_get_dedicated_ip_pool_warmup_attributes": false, "sesv2_list_suppressed_destinations": false}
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
	assertRequired(t, byName["sesv2_send_email"], "destination", "content")
	assertRequired(t, byName["sesv2_create_email_template"], "templateName", "templateContent")
}

func TestServer_InvokeSESv2(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newSESv2AdapterServer(t, false)
		port.Mock.On("ListEmailIdentities", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := sesv2Invoke(t, srv, "sesv2_list_email_identities", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newSESv2AdapterServer(t, false)
		port.Mock.On("CreateEmailTemplate", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := sesv2Invoke(t, srv, "sesv2_create_email_template", map[string]any{"templateName": "tpl", "templateContent": map[string]any{"subject": "Hi", "html": "<p>x</p>"}})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newSESv2AdapterServer(t, false)
		port.Mock.On("DeleteEmailTemplate", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := sesv2Invoke(t, srv, "sesv2_delete_email_template", map[string]any{"templateName": "tpl"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newSESv2AdapterServer(t, false)
		res := sesv2Invoke(t, srv, "sesv2_get_email_template", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "templateName is required")
		res = sesv2Invoke(t, srv, "sesv2_list_email_identities", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = sesv2Invoke(t, srv, "sesv2_list_email_identities", map[string]any{"pageSize": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "pageSize must be positive")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newSESv2AdapterServer(t, false)
		port.Mock.On("ListEmailIdentities", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := sesv2Invoke(t, srv, "sesv2_list_email_identities", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeSESv2ReadOnly(t *testing.T) {
	srv, port := newSESv2AdapterServer(t, true)
	for _, name := range []string{"sesv2_create_email_template", "sesv2_delete_email_template"} {
		res := sesv2Invoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListEmailIdentities", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := sesv2Invoke(t, srv, "sesv2_list_email_identities", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
