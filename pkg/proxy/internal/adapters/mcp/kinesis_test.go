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

type KinesisAdapterProxy struct {
	ports.ProxyService
	port ports.KinesisPort
}

func (p *KinesisAdapterProxy) Kinesis() ports.KinesisPort { return p.port }
func (p *KinesisAdapterProxy) Region() string             { return "us-east-1" }

func newKinesisAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.KinesisPort) {
	t.Helper()
	port := mockports.NewKinesisPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	require.NoError(t, mcpservice.RegisterKinesis(reg, &KinesisAdapterProxy{port: port}))
	srv := NewServer(reg)
	require.NoError(t, RegisterKinesisTools(srv))
	return srv, port
}

func kinesisInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterKinesisTools_Coverage(t *testing.T) {
	srv, _ := newKinesisAdapterServer(t, false)
	want := []string{
		"kinesis_list_streams",
		"kinesis_create_stream",
		"kinesis_delete_stream",
		"kinesis_describe_stream",
		"kinesis_describe_stream_summary",
		"kinesis_list_shards",
		"kinesis_get_shard_iterator",
		"kinesis_get_records",
		"kinesis_put_record",
		"kinesis_put_records",
		"kinesis_merge_shards",
		"kinesis_split_shard",
		"kinesis_update_shard_count",
		"kinesis_enable_enhanced_monitoring",
		"kinesis_disable_enhanced_monitoring",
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
	wantReadOnly := map[string]bool{"kinesis_list_streams": true, "kinesis_create_stream": false, "kinesis_delete_stream": false, "kinesis_describe_stream": true, "kinesis_describe_stream_summary": true, "kinesis_list_shards": true, "kinesis_get_shard_iterator": true, "kinesis_get_records": true, "kinesis_put_record": false, "kinesis_put_records": false, "kinesis_merge_shards": false, "kinesis_split_shard": false, "kinesis_update_shard_count": false, "kinesis_enable_enhanced_monitoring": false, "kinesis_disable_enhanced_monitoring": false}
	wantDestructive := map[string]bool{"kinesis_list_streams": false, "kinesis_create_stream": false, "kinesis_delete_stream": true, "kinesis_describe_stream": false, "kinesis_describe_stream_summary": false, "kinesis_list_shards": false, "kinesis_get_shard_iterator": false, "kinesis_get_records": false, "kinesis_put_record": false, "kinesis_put_records": false, "kinesis_merge_shards": false, "kinesis_split_shard": false, "kinesis_update_shard_count": false, "kinesis_enable_enhanced_monitoring": false, "kinesis_disable_enhanced_monitoring": false}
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
	assertRequired(t, byName["kinesis_put_record"], "streamName", "data", "partitionKey")
	assertRequired(t, byName["kinesis_get_shard_iterator"], "streamName", "shardId", "shardIteratorType")
	assertRequired(t, byName["kinesis_update_shard_count"], "streamName", "targetShardCount", "scalingType")
}

func TestServer_InvokeKinesis(t *testing.T) {
	t.Run("read success", func(t *testing.T) {
		srv, port := newKinesisAdapterServer(t, false)
		port.Mock.On("ListStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := kinesisInvoke(t, srv, "kinesis_list_streams", map[string]any{})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("write success", func(t *testing.T) {
		srv, port := newKinesisAdapterServer(t, false)
		port.Mock.On("CreateStream", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := kinesisInvoke(t, srv, "kinesis_create_stream", map[string]any{"streamName": "s", "shardCount": 1})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("destructive success", func(t *testing.T) {
		srv, port := newKinesisAdapterServer(t, false)
		port.Mock.On("DeleteStream", mock.Anything, mock.Anything).Return(nil, nil).Once()
		res := kinesisInvoke(t, srv, "kinesis_delete_stream", map[string]any{"streamName": "s"})
		require.False(t, res.IsError, "unexpected error: %s", resultText(res))
	})
	t.Run("validation errors", func(t *testing.T) {
		srv, _ := newKinesisAdapterServer(t, false)
		res := kinesisInvoke(t, srv, "kinesis_put_record", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "streamName is required")
		res = kinesisInvoke(t, srv, "kinesis_list_streams", map[string]any{"bogus": true})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "unknown field")
		res = kinesisInvoke(t, srv, "kinesis_list_streams", map[string]any{"limit": -1})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "limit must be positive")
		res = kinesisInvoke(t, srv, "kinesis_update_shard_count", map[string]any{"streamName": "s", "targetShardCount": 2})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "invalid arguments: scalingType is required")
	})
	t.Run("upstream error", func(t *testing.T) {
		srv, port := newKinesisAdapterServer(t, false)
		port.Mock.On("ListStreams", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
		res := kinesisInvoke(t, srv, "kinesis_list_streams", map[string]any{})
		require.True(t, res.IsError)
		require.Contains(t, resultText(res), "AccessDeniedException")
	})
}

func TestServer_InvokeKinesisReadOnly(t *testing.T) {
	srv, port := newKinesisAdapterServer(t, true)
	for _, name := range []string{"kinesis_create_stream", "kinesis_delete_stream"} {
		res := kinesisInvoke(t, srv, name, map[string]any{})
		require.True(t, res.IsError, "%s expected read-only error", name)
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		require.Equal(t, want, resultText(res))
	}
	port.Mock.On("ListStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res := kinesisInvoke(t, srv, "kinesis_list_streams", map[string]any{})
	require.False(t, res.IsError, "read tool blocked in read-only mode: %s", resultText(res))
}
