package httphandlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/smithy-go"
	"github.com/go-chi/chi/v5"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

// MCP health status values reported by /health.
const (
	mcpStatusDisabled = "disabled"
	mcpStatusStopped  = "stopped"
	// mcpEndpointPath mirrors adapters/mcp.EndpointPath.
	mcpEndpointPath = "/mcp"
)

// MCPStatusFunc reports the live MCP server runtime state ("running", "error",
// "stopped", or "disabled").
type MCPStatusFunc func() string

type ProxyHandler struct {
	Svc        ports.ProxyService
	VersionSvc ports.VersionServicePort
	ctx        context.Context

	// health check cache
	mu              sync.RWMutex
	lastHealthCheck time.Time
	backendHealthy  bool
	healthCheckURL  string
	// mcpStatus reports the MCP server runtime state; nil when not wired.
	mcpStatus MCPStatusFunc
}

func NewProxyHandler(ctx context.Context, svc ports.ProxyService, versionSvc ports.VersionServicePort) *ProxyHandler {
	h := &ProxyHandler{Svc: svc, VersionSvc: versionSvc, ctx: ctx}
	// Compute health check URL from emulator config
	if emulator := svc.Config().Emulator; emulator != "" {
		h.healthCheckURL = strings.TrimRight(svc.Config().AWS.Endpoint, "/") + "/_localstack/health"
	}
	return h
}

// checkBackendHealth probes the emulator health endpoint with 30s cache.
// If no health check URL configured, returns healthy by default.
func (h *ProxyHandler) checkBackendHealth() bool {
	h.mu.RLock()
	if !h.lastHealthCheck.IsZero() && time.Since(h.lastHealthCheck) < 30*time.Second {
		defer h.mu.RUnlock()
		return h.backendHealthy
	}
	h.mu.RUnlock()

	h.mu.Lock()
	defer h.mu.Unlock()

	// Double-check after acquiring write lock
	if !h.lastHealthCheck.IsZero() && time.Since(h.lastHealthCheck) < 30*time.Second {
		return h.backendHealthy
	}

	h.lastHealthCheck = time.Now()
	h.backendHealthy = false

	// No health check URL → healthy by default
	if h.healthCheckURL == "" {
		h.backendHealthy = true
		return true
	}

	client := &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(h.healthCheckURL)
	if err != nil {
		return false
	}

	if err = resp.Body.Close(); err != nil {
		log.Printf("Failed to close response body for %s: %v", h.healthCheckURL, err)
		return false
	}
	h.backendHealthy = resp.StatusCode >= 200 && resp.StatusCode < 400
	return h.backendHealthy
}

// writeJSON writes a JSON response with the given status code and data.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON encode error: %v", err)
	}
}

// writeData writes raw data response with the given status code and content type.
func writeData(w http.ResponseWriter, status int, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		log.Printf("writeData write error: %v", err)
	}
}

// SetMCPStatus wires a live MCP runtime status reporter (for example
// adapters/mcp.Server.State wrapped as a string). It is optional: when never
// called, /health reports "disabled" if MCP is disabled in config and
// "stopped" if MCP is enabled but no runtime state is available.
func (h *ProxyHandler) SetMCPStatus(fn MCPStatusFunc) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.mcpStatus = fn
}

func (h *ProxyHandler) getMCPStatus() MCPStatusFunc {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.mcpStatus
}

// mcpHealth returns the mcp_enabled, mcp_status and mcp_endpoint values for
// /health. Status is never derived from config alone: when MCP is enabled the
// state comes from the live runtime reporter, defaulting to "stopped" when no
// listener is known to be running.
func (h *ProxyHandler) mcpHealth() (enabled bool, status, endpoint string) {
	cfg := h.Svc.Config()
	if !cfg.MCP.Enabled {
		return false, mcpStatusDisabled, ""
	}
	if host := cfg.MCP.Host; host != "" {
		endpoint = "http://" + host + mcpEndpointPath
	}
	status = mcpStatusStopped
	if fn := h.getMCPStatus(); fn != nil {
		if reported := fn(); reported != "" {
			status = reported
		}
	}
	return true, status, endpoint
}

// HealthCheck is a simple endpoint to check if the proxy and backend are healthy.
func (h *ProxyHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	status := "unhealthy"
	statusCode := http.StatusServiceUnavailable
	if h.checkBackendHealth() {
		status = "healthy"
		statusCode = http.StatusOK
	}

	mcpEnabled, mcpStatus, mcpEndpoint := h.mcpHealth()

	response := map[string]interface{}{
		"status":         status,
		"proxy":          "aws-proxy",
		"target":         h.Svc.Config().AWS.Endpoint,
		"endpoint_url":   h.Svc.Config().AWS.Endpoint,
		"region":         h.Svc.Region(),
		"emulator":       h.Svc.Config().Emulator,
		"github_repo":    h.VersionSvc.GetGitHubRepo(),
		"latestVersion":  "",
		"read_only_mode": h.Svc.Config().ReadOnlyMode,
		"mcp_enabled":    mcpEnabled,
		"mcp_status":     mcpStatus,
		"mcp_endpoint":   mcpEndpoint,
	}

	// Add latest version if available
	if latest, ok := h.VersionSvc.GetLatestVersion(); ok && latest != "" {
		response["latestVersion"] = latest
	}

	writeJSON(w, statusCode, response)
}

// SetRegion allows updating the AWS region at runtime via a POST request with JSON body {"region": "new-region"}.
func (h *ProxyHandler) SetRegion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Region string `json:"region"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request: region is required"})
		return
	}

	if req.Region == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Region cannot be empty"})
		return
	}

	if err := h.Svc.SetRegion(req.Region); err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to update region", err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"region": req.Region, "message": "Region updated successfully"})
}

// readBody reads the request body and returns it as a byte slice.
func readBody(r *http.Request) []byte {
	if r.Body != nil {
		bodyBytes, err := io.ReadAll(r.Body)
		if err == nil && len(bodyBytes) > 0 {
			return bodyBytes
		}
	}
	return nil
}

// parseBody parses the JSON body of the request into the provided target struct.
// It also transforms JSON keys to TitleCase to ensure compatibility with AWS SDK expectations.
func parseBody(bodyBytes []byte, target any) error {
	if len(bodyBytes) == 0 {
		return nil
	}
	// Transform keys to TitleCase for AWS SDK compatibility
	transformed := transformJSONKeys(string(bodyBytes))
	bodyBytes = []byte(transformed)
	if err := json.Unmarshal(bodyBytes, target); err != nil {
		return fmt.Errorf("failed to parse request body: %w", err)
	}
	return nil
}

func transformJSONKeys(s string) string {
	var result strings.Builder
	result.Grow(len(s))
	inString := false
	capitalizeNext := false

	for _, ch := range s {
		if ch == '"' {
			inString = !inString
			result.WriteRune(ch)
			if !inString {
				capitalizeNext = true
			}
		} else if inString && capitalizeNext && ch >= 'a' && ch <= 'z' {
			result.WriteRune(ch - 'a' + 'A')
			capitalizeNext = false
		} else {
			result.WriteRune(ch)
			capitalizeNext = false
		}
	}
	return result.String()
}

func sendError(w http.ResponseWriter, status int, message string, err error) {
	if err != nil {
		log.Printf("%s: %v", message, err)
	}
	writeJSON(w, status, map[string]string{"error": message})
}

// urlParam returns the URL parameter value, URL-decoded.
// Chi v5 does not automatically URL-decode path parameters.
func urlParam(r *http.Request, key string) string {
	v := chi.URLParam(r, key)
	decoded, err := url.QueryUnescape(v)
	if err != nil {
		return v
	}
	return decoded
}

// isNotFoundError checks if the error is an AWS "not found" type error
// that should map to HTTP 404 instead of 500.
func isNotFoundError(err error) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	code := apiErr.ErrorCode()
	switch code {
	case "ParameterNotFound",
		"StateMachineDoesNotExist",
		"NoSuchEntity",
		"ResourceNotFoundException",
		"NotFoundException",
		"NotFound",
		"NoSuchDistribution",
		"NoSuchOriginAccessControl":
		return true
	}
	return false
}

// isUnsupportedError checks if the error is an AWS "UnsupportedOperation" type error
// indicating the emulator does not support this operation.
func isUnsupportedError(err error) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.ErrorCode() == "UnsupportedOperation"
}

// sendErrorWithStatus sends an error response with a status derived from the error type.
// Returns 404 for "not found" errors, 500 otherwise.
func sendErrorWithStatus(w http.ResponseWriter, message string, err error) {
	status := http.StatusInternalServerError
	if isNotFoundError(err) {
		status = http.StatusNotFound
	}
	sendError(w, status, message, err)
}

// splitCSV splits a comma-separated string, trimming whitespace and dropping empty entries.
func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseQueryInto populates a struct from URL query parameters using JSON struct tags.// Supports: string, bool, int32, int64, []string (CSV).
func parseQueryInto(r *http.Request, dst any) error {
	q := r.URL.Query()
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("parseQueryInto: dst must be pointer to struct")
	}
	v = v.Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if name == "" {
			continue
		}
		vals, ok := q[name]
		if !ok || len(vals) == 0 || vals[0] == "" {
			continue
		}
		fv := v.Field(i)
		if !fv.CanSet() {
			continue
		}
		switch fv.Kind() {
		case reflect.String:
			fv.SetString(vals[0])
		case reflect.Bool:
			b, _ := strconv.ParseBool(vals[0])
			fv.SetBool(b)
		case reflect.Int, reflect.Int32, reflect.Int64:
			n, _ := strconv.ParseInt(vals[0], 10, 64)
			fv.SetInt(n)
		case reflect.Slice:
			if fv.Type().Elem().Kind() == reflect.String {
				parts := strings.Split(vals[0], ",")
				fv.Set(reflect.ValueOf(parts))
			}
		}
	}
	return nil
}
