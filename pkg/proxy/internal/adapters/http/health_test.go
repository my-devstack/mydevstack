package httphandlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	configloader "github.com/my-devstack/mydevstack/pkg/proxy/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// healthTestConfig returns a config with the given MCP section; an empty
// emulator keeps the backend healthy (no emulator probe) so tests exercise the
// 200 path unless they opt into the 503 path.
func healthTestConfig(mcp configloader.MCPConfig) *configloader.Config {
	return &configloader.Config{
		AWS: configloader.AWSProxyConfig{Endpoint: "http://localhost:4566"},
		MCP: mcp,
	}
}

func TestHealthCheck_MCPDisabledByDefault(t *testing.T) {
	t.Parallel()

	svc := createMockSvc(t, healthTestConfig(configloader.MCPConfig{Host: "127.0.0.1:8082"}))
	handler := createHandler(svc, createTestVersionService(t))
	r := setupTestRouter(handler)

	w := performRequest(r, "GET", "/health", nil)
	require.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, false, response["mcp_enabled"])
	assert.Equal(t, "disabled", response["mcp_status"])
	assert.Equal(t, "", response["mcp_endpoint"])
}

func TestHealthCheck_MCPEnabledRunning(t *testing.T) {
	t.Parallel()

	cfg := healthTestConfig(configloader.MCPConfig{Enabled: true, Host: "127.0.0.1:8082"})
	svc := createMockSvc(t, cfg)
	handler := createHandler(svc, createTestVersionService(t))
	handler.SetMCPStatus(func() string { return "running" })
	r := setupTestRouter(handler)

	w := performRequest(r, "GET", "/health", nil)
	require.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, true, response["mcp_enabled"])
	assert.Equal(t, "running", response["mcp_status"])
	assert.Equal(t, "http://127.0.0.1:8082/mcp", response["mcp_endpoint"])
}

func TestHealthCheck_MCPEnabledWithoutRuntimeReporterIsStopped(t *testing.T) {
	t.Parallel()

	cfg := healthTestConfig(configloader.MCPConfig{Enabled: true, Host: "127.0.0.1:8082"})
	svc := createMockSvc(t, cfg)
	handler := createHandler(svc, createTestVersionService(t))
	r := setupTestRouter(handler)

	w := performRequest(r, "GET", "/health", nil)
	require.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, true, response["mcp_enabled"])
	assert.Equal(t, "stopped", response["mcp_status"])
	assert.Equal(t, "http://127.0.0.1:8082/mcp", response["mcp_endpoint"])
}

func TestHealthCheck_MCPStatusFromReporter(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		reported    string
		wantStatus  string
		wantEnabled bool
	}{
		{name: "running", reported: "running", wantStatus: "running", wantEnabled: true},
		{name: "error", reported: "error", wantStatus: "error", wantEnabled: true},
		{name: "stopped", reported: "stopped", wantStatus: "stopped", wantEnabled: true},
		{name: "disabled", reported: "disabled", wantStatus: "disabled", wantEnabled: true},
		{name: "empty falls back to stopped", reported: "", wantStatus: "stopped", wantEnabled: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := healthTestConfig(configloader.MCPConfig{Enabled: true, Host: "127.0.0.1:8082"})
			svc := createMockSvc(t, cfg)
			handler := createHandler(svc, createTestVersionService(t))
			handler.SetMCPStatus(func() string { return tc.reported })
			r := setupTestRouter(handler)

			w := performRequest(r, "GET", "/health", nil)
			require.Equal(t, http.StatusOK, w.Code)

			var response map[string]interface{}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			assert.Equal(t, tc.wantEnabled, response["mcp_enabled"])
			assert.Equal(t, tc.wantStatus, response["mcp_status"])
			assert.Equal(t, "http://127.0.0.1:8082/mcp", response["mcp_endpoint"])
		})
	}
}

func TestHealthCheck_MCPEnabledEmptyHostLeavesEndpointEmpty(t *testing.T) {
	t.Parallel()

	cfg := healthTestConfig(configloader.MCPConfig{Enabled: true})
	svc := createMockSvc(t, cfg)
	handler := createHandler(svc, createTestVersionService(t))
	handler.SetMCPStatus(func() string { return "running" })
	r := setupTestRouter(handler)

	w := performRequest(r, "GET", "/health", nil)
	require.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, true, response["mcp_enabled"])
	assert.Equal(t, "running", response["mcp_status"])
	assert.Equal(t, "", response["mcp_endpoint"])
}

func TestHealthCheck_UnhealthyPayloadCarriesMCPFields(t *testing.T) {
	t.Parallel()

	cfg := &configloader.Config{
		AWS: configloader.AWSProxyConfig{Endpoint: "http://127.0.0.1:1"},
		// Emulator set → backend health probe against the unreachable endpoint.
		Emulator: "localstack",
		MCP:      configloader.MCPConfig{Enabled: true, Host: "127.0.0.1:8082"},
	}
	svc := createMockSvc(t, cfg)
	handler := createHandler(svc, createTestVersionService(t))
	handler.SetMCPStatus(func() string { return "running" })
	handler.mu.Lock()
	handler.lastHealthCheck = time.Time{}
	handler.mu.Unlock()

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/health", nil)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, "unhealthy", response["status"])
	assert.Equal(t, true, response["mcp_enabled"])
	assert.Equal(t, "running", response["mcp_status"])
	assert.Equal(t, "http://127.0.0.1:8082/mcp", response["mcp_endpoint"])
}

func TestHealthCheck_UnhealthyPayloadDisabledMCP(t *testing.T) {
	t.Parallel()

	cfg := &configloader.Config{
		AWS:      configloader.AWSProxyConfig{Endpoint: "http://127.0.0.1:1"},
		Emulator: "localstack",
	}
	svc := createMockSvc(t, cfg)
	handler := createHandler(svc, createTestVersionService(t))
	handler.mu.Lock()
	handler.lastHealthCheck = time.Time{}
	handler.mu.Unlock()

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/health", nil)
	require.Equal(t, http.StatusServiceUnavailable, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	assert.Equal(t, "unhealthy", response["status"])
	assert.Equal(t, false, response["mcp_enabled"])
	assert.Equal(t, "disabled", response["mcp_status"])
	assert.Equal(t, "", response["mcp_endpoint"])
}
