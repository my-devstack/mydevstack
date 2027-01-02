package application

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	mcpadapter "github.com/my-devstack/mydevstack/pkg/proxy/internal/adapters/mcp"
	configloader "github.com/my-devstack/mydevstack/pkg/proxy/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

func freeTCPAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return addr
}

func waitForTCP(t *testing.T, addr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("MCP server did not listen on %s in time: %v", addr, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForWait(t *testing.T, wg *errgroup.Group, timeout time.Duration) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- wg.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		t.Fatalf("wg.Wait did not return within %s", timeout)
		return nil
	}
}

func newMCPContainer(t *testing.T, ctx context.Context, cfgMCP configloader.MCPConfig) (*Container, *errgroup.Group, context.Context) {
	t.Helper()
	wg, ctx := errgroup.WithContext(ctx)
	cfg := testConfig()
	cfg.MCP = cfgMCP
	container, err := NewContainer(ctx, wg, cfg)
	require.NoError(t, err)
	return container, wg, ctx
}

func TestContainer_RunMCP_BindErrorPropagates(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container, wg, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: true, Host: ln.Addr().String()})

	container.RunMCP()

	waitErr := waitForWait(t, wg, 3*time.Second)
	require.Error(t, waitErr, "bind failure must propagate through errgroup")
	assert.Contains(t, waitErr.Error(), "mcp server: listen on "+ln.Addr().String())
}

func TestContainer_RunMCPIfEnabled_Disabled(t *testing.T) {
	addr := freeTCPAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container, wg, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: false, Host: addr})

	assert.False(t, container.RunMCPIfEnabled(), "MCP_ENABLED=false must not start MCP server")
	require.NoError(t, waitForWait(t, wg, 2*time.Second))

	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		t.Fatal("MCP listener unexpectedly bound when MCP_ENABLED=false")
	}
}

func TestContainer_RunMCP_ContextCancelledBeforeBind(t *testing.T) {
	addr := freeTCPAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	container, wg, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: true, Host: addr})

	// Cancel before RunMCP is launched: no bind, no leak, no hang.
	cancel()
	container.RunMCP()
	require.NoError(t, waitForWait(t, wg, 2*time.Second))

	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		t.Fatal("MCP listener unexpectedly bound after pre-bind cancellation")
	}
}

func TestContainer_RunMCP_GracefulShutdown(t *testing.T) {
	addr := freeTCPAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container, wg, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: true, Host: addr})

	container.RunMCP()
	waitForTCP(t, addr, 3*time.Second)

	cancel()
	require.NoError(t, waitForWait(t, wg, 3*time.Second))

	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		t.Fatal("MCP listener still accepting connections after shutdown")
	}
}

func TestContainer_RunMCPIfEnabled_DefaultConfigDisabled(t *testing.T) {
	addr := freeTCPAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wg, ctx := errgroup.WithContext(ctx)
	cfg := testConfig()
	cfg.MCP.Host = addr // MCP.Enabled zero value is false (opt-in default).
	container, err := NewContainer(ctx, wg, cfg)
	require.NoError(t, err)

	assert.False(t, cfg.MCP.Enabled)
	assert.False(t, container.RunMCPIfEnabled(), "default config must not start MCP server")
	require.NoError(t, waitForWait(t, wg, 2*time.Second))

	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		t.Fatal("MCP listener unexpectedly bound with default config")
	}
}

// healthJSON calls GET /health on the container router and returns the decoded payload.
func healthJSON(t *testing.T, container *Container) (int, map[string]any) {
	t.Helper()
	r := container.setupRoutes()
	w := performGet(r, "/health")
	var payload map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &payload))
	return w.Code, payload
}

func waitForMCPState(t *testing.T, container *Container, want mcpadapter.State, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for container.MCPServer.State() != want && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := container.MCPServer.State(); got != want {
		t.Fatalf("MCP state = %q, want %q", got, want)
	}
}

func TestContainer_Health_MCPDisabled(t *testing.T) {
	addr := freeTCPAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container, _, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: false, Host: addr})

	code, payload := healthJSON(t, container)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, false, payload["mcp_enabled"])
	assert.Equal(t, "disabled", payload["mcp_status"])
	assert.Equal(t, "", payload["mcp_endpoint"])
}

func TestContainer_Health_MCPRunningThenStopped(t *testing.T) {
	addr := freeTCPAddr(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container, wg, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: true, Host: addr})

	container.RunMCP()
	waitForMCPState(t, container, mcpadapter.StateRunning, 3*time.Second)

	code, payload := healthJSON(t, container)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, true, payload["mcp_enabled"])
	assert.Equal(t, "running", payload["mcp_status"])
	assert.Equal(t, "http://"+addr+"/mcp", payload["mcp_endpoint"])

	cancel()
	require.NoError(t, waitForWait(t, wg, 3*time.Second))

	code, payload = healthJSON(t, container)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, true, payload["mcp_enabled"])
	assert.Equal(t, "stopped", payload["mcp_status"])
	assert.Equal(t, "http://"+addr+"/mcp", payload["mcp_endpoint"])
}

func TestContainer_Health_MCPBindFailureReportsError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	container, wg, _ := newMCPContainer(t, ctx, configloader.MCPConfig{Enabled: true, Host: ln.Addr().String()})

	container.RunMCP()
	require.Error(t, waitForWait(t, wg, 3*time.Second), "bind failure must propagate through errgroup")

	code, payload := healthJSON(t, container)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, true, payload["mcp_enabled"])
	assert.Equal(t, "error", payload["mcp_status"])
	assert.Equal(t, "http://"+ln.Addr().String()+"/mcp", payload["mcp_endpoint"])
}
