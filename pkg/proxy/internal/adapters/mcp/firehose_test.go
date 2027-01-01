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

type FirehoseAdapterProxy struct {
	ports.ProxyService
	port ports.FirehosePort
}

func (p *FirehoseAdapterProxy) Firehose() ports.FirehosePort { return p.port }
func (p *FirehoseAdapterProxy) Region() string               { return "us-east-1" }

func newFirehoseAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.FirehosePort) {
	t.Helper()
	port := mockports.NewFirehosePort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterFirehose(reg, &FirehoseAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterFirehoseTools(srv))
	return srv, port
}

func firehoseInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterFirehoseTools_Coverage(t *testing.T) {
	srv, _ := newFirehoseAdapterServer(t, false)
	want := []string{
		"firehose_list_delivery_streams",
		"firehose_create_delivery_stream",
		"firehose_describe_delivery_stream",
		"firehose_delete_delivery_stream",
		"firehose_update_destination",
		"firehose_start_delivery_stream_encryption",
		"firehose_stop_delivery_stream_encryption",
		"firehose_list_tags_for_delivery_stream",
		"firehose_tag_delivery_stream",
		"firehose_untag_delivery_stream",
		"firehose_put_delivery_stream_record",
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
	wantReadOnly := map[string]bool{
		"firehose_list_delivery_streams":            true,
		"firehose_create_delivery_stream":           false,
		"firehose_describe_delivery_stream":         true,
		"firehose_delete_delivery_stream":           false,
		"firehose_update_destination":               false,
		"firehose_start_delivery_stream_encryption": false,
		"firehose_stop_delivery_stream_encryption":  false,
		"firehose_list_tags_for_delivery_stream":    true,
		"firehose_tag_delivery_stream":              false,
		"firehose_untag_delivery_stream":            false,
		"firehose_put_delivery_stream_record":       false,
	}
	wantDestructive := map[string]bool{
		"firehose_list_delivery_streams":            false,
		"firehose_create_delivery_stream":           false,
		"firehose_describe_delivery_stream":         false,
		"firehose_delete_delivery_stream":           true,
		"firehose_update_destination":               false,
		"firehose_start_delivery_stream_encryption": false,
		"firehose_stop_delivery_stream_encryption":  false,
		"firehose_list_tags_for_delivery_stream":    false,
		"firehose_tag_delivery_stream":              false,
		"firehose_untag_delivery_stream":            true,
		"firehose_put_delivery_stream_record":       false,
	}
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
	assertRequired(t, byName["firehose_update_destination"], "deliveryStreamName", "currentDeliveryStreamVersionId", "destinationId")
	assertRequired(t, byName["firehose_tag_delivery_stream"], "deliveryStreamName", "tags")
	assertRequired(t, byName["firehose_untag_delivery_stream"], "deliveryStreamName", "tagKeys")
	assertRequired(t, byName["firehose_put_delivery_stream_record"], "deliveryStreamName", "record")
}

func TestServer_InvokeFirehose(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newFirehoseAdapterServer(t, false)
		port.Mock.On("ListDeliveryStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := firehoseInvoke(t, srv, "firehose_list_delivery_streams", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newFirehoseAdapterServer(t, false)
		port.Mock.On("CreateDeliveryStream", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := firehoseInvoke(t, srv, "firehose_create_delivery_stream", map[string]any{"deliveryStreamName": "s"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newFirehoseAdapterServer(t, false)
		port.Mock.On("DeleteDeliveryStream", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := firehoseInvoke(t, srv, "firehose_delete_delivery_stream", map[string]any{"deliveryStreamName": "s"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newFirehoseAdapterServer(t, false)
		res := firehoseInvoke(t, srv, "firehose_describe_delivery_stream", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "deliveryStreamName is required")
		res = firehoseInvoke(t, srv, "firehose_list_delivery_streams", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = firehoseInvoke(t, srv, "firehose_list_delivery_streams", map[string]any{"limit": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "limit must be positive")
		res = firehoseInvoke(t, srv, "firehose_update_destination", map[string]any{"deliveryStreamName": "s", "destinationId": "d"})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "invalid arguments: currentDeliveryStreamVersionId is required")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newFirehoseAdapterServer(t, false)
		port.Mock.On("ListDeliveryStreams", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := firehoseInvoke(t, srv, "firehose_list_delivery_streams", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeFirehoseReadOnly(t *testing.T) {
	srv, port := newFirehoseAdapterServer(t, true)
	for _, name := range []string{"firehose_create_delivery_stream", "firehose_delete_delivery_stream", "firehose_put_delivery_stream_record"} {
		res := firehoseInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListDeliveryStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := firehoseInvoke(t, srv, "firehose_list_delivery_streams", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
