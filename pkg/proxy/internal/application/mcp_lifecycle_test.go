package application

import (
	"context"
	"net"
	"testing"
	"time"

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
