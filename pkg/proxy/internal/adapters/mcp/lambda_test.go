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

type LambdaAdapterProxy struct {
	ports.ProxyService
	port ports.LambdaPort
}

func (p *LambdaAdapterProxy) Lambda() ports.LambdaPort { return p.port }
func (p *LambdaAdapterProxy) Region() string           { return "us-east-1" }

func newLambdaAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.LambdaPort) {
	t.Helper()
	port := mockports.NewLambdaPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterLambda(reg, &LambdaAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterLambdaTools(srv))
	return srv, port
}

func lambdaInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterLambdaTools_Coverage(t *testing.T) {
	srv, _ := newLambdaAdapterServer(t, false)
	want := []string{
		"lambda_list_functions",
		"lambda_create_function",
		"lambda_get_function",
		"lambda_delete_function",
		"lambda_invoke_function",
		"lambda_update_function_configuration",
		"lambda_update_function_code",
		"lambda_get_function_configuration",
		"lambda_list_event_source_mappings",
		"lambda_create_event_source_mapping",
		"lambda_get_event_source_mapping",
		"lambda_delete_event_source_mapping",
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
	wantReadOnly := map[string]bool{"lambda_list_functions": true, "lambda_create_function": false, "lambda_get_function": true, "lambda_delete_function": false, "lambda_invoke_function": false, "lambda_update_function_configuration": false, "lambda_update_function_code": false, "lambda_get_function_configuration": true, "lambda_list_event_source_mappings": true, "lambda_create_event_source_mapping": false, "lambda_get_event_source_mapping": true, "lambda_delete_event_source_mapping": false}
	wantDestructive := map[string]bool{"lambda_list_functions": false, "lambda_create_function": false, "lambda_get_function": false, "lambda_delete_function": true, "lambda_invoke_function": false, "lambda_update_function_configuration": false, "lambda_update_function_code": false, "lambda_get_function_configuration": false, "lambda_list_event_source_mappings": false, "lambda_create_event_source_mapping": false, "lambda_get_event_source_mapping": false, "lambda_delete_event_source_mapping": true}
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
	assertRequired(t, byName["lambda_create_function"], "functionName", "runtime", "role", "handler", "code")
	assertRequired(t, byName["lambda_invoke_function"], "functionName")
}

func TestServer_InvokeLambda(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newLambdaAdapterServer(t, false)
		port.Mock.On("ListFunctions", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := lambdaInvoke(t, srv, "lambda_list_functions", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newLambdaAdapterServer(t, false)
		port.Mock.On("CreateFunction", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := lambdaInvoke(t, srv, "lambda_create_function", map[string]any{"functionName": "fn", "runtime": "python3.12", "role": "arn", "handler": "index.handler", "code": map[string]any{"zipFile": "aGVsbG8="}})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newLambdaAdapterServer(t, false)
		port.Mock.On("DeleteFunction", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := lambdaInvoke(t, srv, "lambda_delete_function", map[string]any{"functionName": "fn"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newLambdaAdapterServer(t, false)
		res := lambdaInvoke(t, srv, "lambda_get_function", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "functionName is required")
		res = lambdaInvoke(t, srv, "lambda_list_functions", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = lambdaInvoke(t, srv, "lambda_list_functions", map[string]any{"maxItems": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "maxItems must be positive")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newLambdaAdapterServer(t, false)
		port.Mock.On("ListFunctions", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := lambdaInvoke(t, srv, "lambda_list_functions", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeLambdaReadOnly(t *testing.T) {
	srv, port := newLambdaAdapterServer(t, true)
	for _, name := range []string{"lambda_create_function", "lambda_delete_function"} {
		res := lambdaInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListFunctions", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := lambdaInvoke(t, srv, "lambda_list_functions", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
