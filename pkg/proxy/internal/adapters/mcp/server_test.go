package mcp

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
)

func TestServer_RegisterToolAndTools(t *testing.T) {
	reg := mcpservice.NewRegistry(false)
	handler := func(ctx context.Context, args json.RawMessage) (any, error) {
		return map[string]any{"ok": true, "args": string(args)}, nil
	}
	if err := reg.Register(mcpservice.ToolSpec{Name: "test_echo", Handler: handler}); err != nil {
		t.Fatalf("register test_echo: %v", err)
	}
	if err := reg.Register(mcpservice.ToolSpec{Name: "test_alpha", Handler: handler}); err != nil {
		t.Fatalf("register test_alpha: %v", err)
	}
	srv := NewServer(reg)
	if srv.Registry() != reg {
		t.Fatal("Registry() did not return backing registry")
	}
	if err := srv.RegisterTool(mcplib.NewTool("unknown_tool")); err == nil || !strings.Contains(err.Error(), "not registered") {
		t.Fatalf("RegisterTool unknown error = %v", err)
	}
	if err := srv.RegisterTool(mcplib.NewTool("test_echo")); err != nil {
		t.Fatalf("RegisterTool test_echo: %v", err)
	}
	if err := srv.RegisterTool(mcplib.NewTool("test_echo")); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("RegisterTool duplicate error = %v", err)
	}
	if err := srv.RegisterTool(mcplib.NewTool("test_alpha")); err != nil {
		t.Fatalf("RegisterTool test_alpha: %v", err)
	}
	names := srv.ToolNames()
	if len(names) != 2 || names[0] != "test_alpha" || names[1] != "test_echo" {
		t.Fatalf("ToolNames() = %v", names)
	}
	if len(srv.Tools()) != 2 {
		t.Fatalf("Tools() = %d", len(srv.Tools()))
	}
	if srv.Handler() == nil {
		t.Fatal("Handler() = nil")
	}
}

func TestRequestArguments(t *testing.T) {
	raw, err := requestArguments(mcplib.CallToolRequest{Params: mcplib.CallToolParams{
		RawArguments: json.RawMessage(`{"raw":true}`),
		Arguments:    map[string]any{"ignored": true},
	}})
	if err != nil || string(raw) != `{"raw":true}` {
		t.Fatalf("raw arguments = %q, err=%v", raw, err)
	}

	raw, err = requestArguments(mcplib.CallToolRequest{})
	if err != nil || string(raw) != "{}" {
		t.Fatalf("nil arguments = %q, err=%v", raw, err)
	}

	raw, err = requestArguments(mcplib.CallToolRequest{Params: mcplib.CallToolParams{
		Arguments: json.RawMessage(`{"direct":1}`),
	}})
	if err != nil || string(raw) != `{"direct":1}` {
		t.Fatalf("json.RawMessage arguments = %q, err=%v", raw, err)
	}

	raw, err = requestArguments(mcplib.CallToolRequest{Params: mcplib.CallToolParams{
		Arguments: map[string]any{"a": "b"},
	}})
	if err != nil || string(raw) != `{"a":"b"}` {
		t.Fatalf("map arguments = %q, err=%v", raw, err)
	}

	if _, err := requestArguments(mcplib.CallToolRequest{Params: mcplib.CallToolParams{
		Arguments: make(chan int),
	}}); err == nil {
		t.Fatal("unmarshalable arguments expected error")
	}
}

func TestServer_InvokeAndHandlerErrors(t *testing.T) {
	reg := mcpservice.NewRegistry(false)
	if err := reg.Register(mcpservice.ToolSpec{Name: "test_echo", Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
		return map[string]any{"echo": string(args)}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(mcpservice.ToolSpec{Name: "test_chan", Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
		return make(chan int), nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(mcpservice.ToolSpec{Name: "test_fail", Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
		return nil, mcpservice.ErrInvalidArguments
	}}); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(reg)
	ctx := context.Background()

	res := srv.Invoke(ctx, "test_echo", nil)
	if res.IsError || !strings.Contains(resultText(res), `"ok":true`) && !strings.Contains(resultText(res), `"echo":"{}"`) {
		t.Fatalf("Invoke(nil) = %q", resultText(res))
	}

	res = srv.Invoke(ctx, "test_echo", map[string]any{"a": 1})
	if res.IsError || !strings.Contains(resultText(res), `\"a\":1`) {
		t.Fatalf("Invoke(args) = %q", resultText(res))
	}

	res = srv.Invoke(ctx, "test_echo", map[string]any{"bad": make(chan int)})
	if !res.IsError || !strings.Contains(resultText(res), "invalid arguments") {
		t.Fatalf("Invoke marshal error = %q", resultText(res))
	}

	res = srv.Invoke(ctx, "unknown_tool", map[string]any{})
	if !res.IsError || !strings.Contains(resultText(res), "not registered") {
		t.Fatalf("Invoke unknown = %q", resultText(res))
	}

	res = srv.Invoke(ctx, "test_fail", map[string]any{})
	if !res.IsError || !strings.Contains(resultText(res), "invalid arguments") {
		t.Fatalf("Invoke handler error = %q", resultText(res))
	}

	res = srv.invokeRaw(ctx, "test_echo", nil)
	if res.IsError {
		t.Fatalf("invokeRaw empty = %q", resultText(res))
	}

	res = srv.invokeRaw(ctx, "test_chan", json.RawMessage(`{}`))
	if !res.IsError || !strings.Contains(resultText(res), "encode result") {
		t.Fatalf("invokeRaw encode error = %q", resultText(res))
	}

	h := srv.handlerFor("test_echo")
	res, err := h(ctx, mcplib.CallToolRequest{Params: mcplib.CallToolParams{
		Name:      "test_echo",
		Arguments: map[string]any{"x": "y"},
	}})
	if err != nil || res.IsError {
		t.Fatalf("handlerFor valid = %q, err=%v", resultText(res), err)
	}

	res, err = h(ctx, mcplib.CallToolRequest{Params: mcplib.CallToolParams{
		Name:      "test_echo",
		Arguments: make(chan int),
	}})
	if err != nil || !res.IsError || !strings.Contains(resultText(res), "invalid arguments") {
		t.Fatalf("handlerFor bad args = %q, err=%v", resultText(res), err)
	}
}

func TestServer_RunBindErrorAndShutdownBeforeStart(t *testing.T) {
	srv := NewServer(mcpservice.NewRegistry(false))
	if srv.Endpoint() != "" {
		t.Fatalf("Endpoint before start = %q", srv.Endpoint())
	}
	if err := srv.Start("bad addr"); err == nil || !strings.Contains(err.Error(), "listen on") {
		t.Fatalf("Start invalid addr error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := srv.Run(ctx, "127.0.0.1:0"); err != nil {
		t.Fatalf("Run cancelled ctx error = %v", err)
	}
	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown before start error = %v", err)
	}
}

func TestServer_RunServeAndCancel(t *testing.T) {
	reg := mcpservice.NewRegistry(false)
	if err := reg.Register(mcpservice.ToolSpec{Name: "test_echo", Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
		return map[string]any{"ok": true}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(reg)
	if err := srv.RegisterTool(mcplib.NewTool("test_echo")); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Run(context.Background(), "127.0.0.1:0") }()
	deadline := time.Now().Add(2 * time.Second)
	for srv.Addr() == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if srv.Addr() == "" {
		t.Fatal("server did not bind address")
	}
	if got := srv.Endpoint(); !strings.HasPrefix(got, "http://") || !strings.HasSuffix(got, EndpointPath) {
		t.Fatalf("Endpoint() = %q", got)
	}
	if res := srv.Invoke(context.Background(), "test_echo", nil); res.IsError {
		t.Fatalf("Invoke while running = %q", resultText(res))
	}
	if err := srv.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown error = %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after Shutdown")
	}

	// Cancellation path shuts the server down via context watcher.
	srv2 := NewServer(reg)
	ctx, cancel := context.WithCancel(context.Background())
	done2 := make(chan error, 1)
	go func() { done2 <- srv2.Run(ctx, "127.0.0.1:0") }()
	deadline = time.Now().Add(2 * time.Second)
	for srv2.Addr() == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if srv2.Addr() == "" {
		t.Fatal("second server did not bind address")
	}
	cancel()
	select {
	case err := <-done2:
		if err != nil {
			t.Fatalf("Run after cancel error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestServerVersion_MatchesOpenAPISpec(t *testing.T) {
	const want = "1.20.0"
	if ServerVersion != want {
		t.Fatalf("ServerVersion = %q, want %q", ServerVersion, want)
	}
	if serverVer != ServerVersion {
		t.Fatalf("serverVer = %q, want %q", serverVer, ServerVersion)
	}
	specPath := filepath.Join("..", "..", "..", "..", "api", "openapi.definitions.yaml")
	data, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read openapi spec: %v", err)
	}
	m := regexp.MustCompile(`(?m)^\s{2}version:\s*"([^"]+)"`).FindSubmatch(data)
	if len(m) < 2 {
		t.Fatalf("could not parse info.version from %s", specPath)
	}
	got := string(m[1])
	if got != ServerVersion {
		t.Fatalf("OpenAPI info.version = %q, ServerVersion = %q", got, ServerVersion)
	}
	if got != want {
		t.Fatalf("OpenAPI info.version = %q, want %q", got, want)
	}
}

func TestServerInstructions(t *testing.T) {
	if ServerInstructions == "" {
		t.Fatal("ServerInstructions is empty")
	}
	if n := len(ServerInstructions); n < 800 || n >= 1500 {
		t.Fatalf("ServerInstructions length = %d, want 800..1499", n)
	}
	for _, want := range []string{
		"tools/list",
		"<service>_<operation>",
		"28 services and 421 tools",
		"readOnlyHint",
		"destructiveHint",
		"READ_ONLY_MODE=true",
		"maxResults",
		"nextToken",
		"base64",
		"KMS plaintext",
		"Kinesis data",
		"Lambda payload",
		"AWS_ENDPOINT",
		"never assume a tool exists",
		"Never echo or log secrets",
		"s3_list_buckets",
		"cognito_cognito_list_users",
	} {
		if !strings.Contains(ServerInstructions, want) {
			t.Errorf("ServerInstructions missing %q", want)
		}
	}
	if got := mcpservice.NamespacedToolName("s3", "listBuckets"); got != "s3_list_buckets" {
		t.Errorf("example s3_list_buckets does not match NamespacedToolName: %q", got)
	}
	if got := mcpservice.NamespacedToolName("cognito", "cognitoListUsers"); got != "cognito_cognito_list_users" {
		t.Errorf("example cognito_cognito_list_users does not match NamespacedToolName: %q", got)
	}
}

func TestServerInstructions_InInitializeResult(t *testing.T) {
	srv := NewServer(mcpservice.NewRegistry(false))
	message := json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`)
	resp := srv.mcpServer.HandleMessage(context.Background(), message)
	rpcResp, ok := resp.(mcplib.JSONRPCResponse)
	if !ok {
		t.Fatalf("initialize response = %T, want JSONRPCResponse", resp)
	}
	initResult, ok := rpcResp.Result.(mcplib.InitializeResult)
	if !ok {
		t.Fatalf("initialize result = %T, want InitializeResult", rpcResp.Result)
	}
	if initResult.Instructions != ServerInstructions {
		t.Fatalf("initialize instructions mismatch: got %d chars, want %d", len(initResult.Instructions), len(ServerInstructions))
	}
	if initResult.ServerInfo.Version != ServerVersion {
		t.Fatalf("serverInfo.version = %q, want %q", initResult.ServerInfo.Version, ServerVersion)
	}
}

func TestServer_StateLifecycle(t *testing.T) {
	reg := mcpservice.NewRegistry(false)
	srv := NewServer(reg)
	if got := srv.State(); got != StateStopped {
		t.Fatalf("new server State() = %q, want %q", got, StateStopped)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx, "127.0.0.1:0") }()

	deadline := time.Now().Add(2 * time.Second)
	for srv.State() != StateRunning && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := srv.State(); got != StateRunning {
		t.Fatalf("running server State() = %q, want %q", got, StateRunning)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
	if got := srv.State(); got != StateStopped {
		t.Fatalf("stopped server State() = %q, want %q", got, StateStopped)
	}
}

func TestServer_StateErrorOnBindFailure(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	srv := NewServer(mcpservice.NewRegistry(false))
	if err := srv.Run(context.Background(), ln.Addr().String()); err == nil {
		t.Fatal("Run on busy address expected error, got nil")
	}
	if got := srv.State(); got != StateError {
		t.Fatalf("State() after bind failure = %q, want %q", got, StateError)
	}
}

func TestServer_StateStoppedWhenContextAlreadyCancelled(t *testing.T) {
	srv := NewServer(mcpservice.NewRegistry(false))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := srv.Run(ctx, "127.0.0.1:0"); err != nil {
		t.Fatalf("Run with cancelled ctx error = %v", err)
	}
	if got := srv.State(); got != StateStopped {
		t.Fatalf("State() = %q, want %q", got, StateStopped)
	}
	if srv.Addr() != "" {
		t.Fatalf("Addr() = %q, want empty", srv.Addr())
	}
}

func TestState_StringAndValid(t *testing.T) {
	cases := []struct {
		state State
		want  string
		valid bool
	}{
		{StateDisabled, "disabled", true},
		{StateRunning, "running", true},
		{StateError, "error", true},
		{StateStopped, "stopped", true},
		{State("bogus"), "bogus", false},
		{State(""), "", false},
	}
	for _, tc := range cases {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("State(%q).String() = %q, want %q", tc.state, got, tc.want)
		}
		if got := tc.state.valid(); got != tc.valid {
			t.Errorf("State(%q).valid() = %v, want %v", tc.state, got, tc.valid)
		}
	}
}
