// Package mcp contains the MCP transport adapter: a Streamable HTTP server and
// per-service tool definitions. Handlers delegate only to internal/mcp.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"sort"
	"sync"
	"time"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
)

const (
	// EndpointPath is the Streamable HTTP MCP endpoint path.
	EndpointPath = "/mcp"
	serverName   = "mydevstack"
	// ServerVersion is the MCP serverInfo.version and must match the OpenAPI
	// info.version / release version.
	ServerVersion = "1.20.0"
	serverVer     = ServerVersion
)

// State is the live runtime state of the MCP server reported by /health.
type State string

const (
	// StateDisabled means MCP_ENABLED is false; the server is never started.
	StateDisabled State = "disabled"
	// StateRunning means the listener is bound and serving MCP requests.
	StateRunning State = "running"
	// StateError means the server failed to bind or serve.
	StateError State = "error"
	// StateStopped means MCP is enabled but no listener is active (never
	// started, or shut down gracefully).
	StateStopped State = "stopped"
)

// String returns the wire value of the state.
func (s State) String() string { return string(s) }

func (s State) valid() bool {
	switch s {
	case StateDisabled, StateRunning, StateError, StateStopped:
		return true
	default:
		return false
	}
}

// ServerInstructions is the cross-tool manual sent in the MCP initialize
// response. It is intentionally concise and does not repeat per-tool
// descriptions.
const ServerInstructions = `MyDevStack is a local AWS emulator proxy that exposes AWS-like services as MCP tools. Tools are named <service>_<operation> (for example s3_list_buckets, cognito_cognito_list_users) across 28 services and 421 tools. Discover every operation, its JSON schema, description and annotations with tools/list; never assume a tool exists.

Workflow and safety: prefer read/list/describe tools before create/update/delete; inspect readOnlyHint and destructiveHint annotations. Destructive tools delete or replace resources. When the server runs with READ_ONLY_MODE=true, mutating tools are blocked with a read-only error while read-only tools still work.

Shared conventions: paginate large results with the operation's pagination arguments (maxResults, limit, maxItems, pageSize) plus continuation tokens (nextToken, marker, position, and similar). Binary/bytes fields use base64 strings (for example KMS plaintext/ciphertext, Kinesis data, Lambda payload and zip). Failed calls return structured tool errors that can be used to correct arguments. Never echo or log secrets, tokens, plaintext, or credentials. The emulator must be running at the configured AWS_ENDPOINT.`

// Server wraps mcp-go's MCP server behind a Streamable HTTP transport and
// tracks registered tool definitions for coverage tests.
type Server struct {
	registry   *mcpservice.Registry
	mcpServer  *mcpserver.MCPServer
	streamable *mcpserver.StreamableHTTPServer

	mu         sync.RWMutex
	tools      map[string]mcplib.Tool
	httpServer *http.Server
	boundAddr  string
	state      State
}

// NewServer creates an MCP server for the given service registry.
func NewServer(reg *mcpservice.Registry) *Server {
	ms := mcpserver.NewMCPServer(serverName, serverVer,
		mcpserver.WithToolCapabilities(true),
		mcpserver.WithRecovery(),
		mcpserver.WithInstructions(ServerInstructions),
	)
	streamable := mcpserver.NewStreamableHTTPServer(ms, mcpserver.WithEndpointPath(EndpointPath))
	return &Server{
		registry:   reg,
		mcpServer:  ms,
		streamable: streamable,
		tools:      make(map[string]mcplib.Tool),
		state:      StateStopped,
	}
}

// State returns the live runtime state of the server. A zero-value or unknown
// state is reported as StateStopped.
func (s *Server) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.state.valid() {
		return StateStopped
	}
	return s.state
}

// setState updates the runtime state; the caller must not hold s.mu.
func (s *Server) setState(state State) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = state
}

// Registry returns the backing tool registry.
func (s *Server) Registry() *mcpservice.Registry { return s.registry }

// RegisterTool adds a tool definition. The tool must have a matching handler
// in the service registry; duplicate tool names are rejected.
func (s *Server) RegisterTool(tool mcplib.Tool) error {
	if _, ok := s.registry.Tool(tool.Name); !ok {
		return fmt.Errorf("tool %q is not registered in the MCP service registry", tool.Name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tools[tool.Name]; exists {
		return fmt.Errorf("duplicate MCP tool %q", tool.Name)
	}
	s.tools[tool.Name] = tool
	s.mcpServer.AddTool(tool, s.handlerFor(tool.Name))
	return nil
}

// Tools returns registered tool definitions sorted by name.
func (s *Server) Tools() []mcplib.Tool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]mcplib.Tool, 0, len(s.tools))
	for _, tool := range s.tools {
		out = append(out, tool)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ToolNames returns registered tool names sorted alphabetically.
func (s *Server) ToolNames() []string {
	tools := s.Tools()
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name
	}
	return names
}

// Handler returns the HTTP handler exposing the Streamable HTTP endpoint.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(EndpointPath, s.streamable)
	return mux
}

// Start binds addr and serves Streamable HTTP until Shutdown is called.
// Bind failures are returned with the address and cause.
func (s *Server) Start(addr string) error {
	return s.Run(context.Background(), addr)
}

// Run binds addr and serves Streamable HTTP until ctx is cancelled or
// Shutdown is called. If ctx is already cancelled (or cancels before the
// listener is bound), Run returns nil without leaving a server running.
func (s *Server) Run(ctx context.Context, addr string) error {
	if ctx.Err() != nil {
		return nil
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.setState(StateError)
		return fmt.Errorf("mcp server: listen on %s: %w", addr, err)
	}
	if ctx.Err() != nil {
		_ = ln.Close()
		return nil
	}
	srv := &http.Server{Addr: addr, Handler: s.Handler()}
	s.mu.Lock()
	s.httpServer = srv
	s.boundAddr = ln.Addr().String()
	bound := s.boundAddr
	s.mu.Unlock()
	// Listener is bound: report running only from here on.
	s.setState(StateRunning)

	log.Printf("MCP server listening on http://%s%s", bound, EndpointPath)

	stopWatch := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := s.Shutdown(shutdownCtx); err != nil {
				log.Printf("mcp server shutdown error: %v", err)
			}
		case <-stopWatch:
		}
	}()

	err = srv.Serve(ln)
	close(stopWatch)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.setState(StateError)
		return fmt.Errorf("mcp server: serve on %s: %w", addr, err)
	}
	s.setState(StateStopped)
	return nil
}

// Shutdown gracefully stops the HTTP server and closes MCP sessions.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.RLock()
	srv := s.httpServer
	s.mu.RUnlock()
	var errs []error
	if err := s.streamable.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		errs = append(errs, err)
	}
	if srv != nil {
		if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Addr returns the bound host:port after Start, or "" before binding.
func (s *Server) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.boundAddr
}

// Endpoint returns the full Streamable HTTP URL once started.
func (s *Server) Endpoint() string {
	addr := s.Addr()
	if addr == "" {
		return ""
	}
	return "http://" + addr + EndpointPath
}

// Invoke executes a registered tool through the adapter mapping and returns
// the MCP CallToolResult. Errors are reported as tool error results.
func (s *Server) Invoke(ctx context.Context, name string, args map[string]any) *mcplib.CallToolResult {
	if args == nil {
		args = map[string]any{}
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("tool %q: invalid arguments: %v", name, err))
	}
	return s.invokeRaw(ctx, name, raw)
}

func (s *Server) invokeRaw(ctx context.Context, name string, args json.RawMessage) *mcplib.CallToolResult {
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}
	result, err := s.registry.Call(ctx, name, args)
	if err != nil {
		return mcplib.NewToolResultError(mcpservice.ErrorText(err))
	}
	res, err := mcplib.NewToolResultJSON(result)
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("tool %q: encode result: %v", name, err))
	}
	return res
}

func (s *Server) handlerFor(name string) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		args, err := requestArguments(req)
		if err != nil {
			return mcplib.NewToolResultError(fmt.Sprintf("tool %q: invalid arguments: %v", name, err)), nil
		}
		return s.invokeRaw(ctx, name, args), nil
	}
}

func requestArguments(req mcplib.CallToolRequest) (json.RawMessage, error) {
	if len(req.Params.RawArguments) > 0 {
		return req.Params.RawArguments, nil
	}
	switch v := req.Params.Arguments.(type) {
	case nil:
		return json.RawMessage("{}"), nil
	case json.RawMessage:
		return v, nil
	default:
		data, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
}
