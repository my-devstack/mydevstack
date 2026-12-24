// Package mcp contains the transport-agnostic MCP service layer: a tool
// registry that enforces read-only mode, validates arguments and maps
// upstream errors into structured tool errors. Service-specific tools live in
// sibling files (for example s3.go) and depend only on ports.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var (
	// ErrToolNotFound is returned when a tool name is not registered.
	ErrToolNotFound = errors.New("tool not found")
	// ErrReadOnlyMode is returned when a mutating tool is called in read-only mode.
	ErrReadOnlyMode = errors.New("read-only mode")
	// ErrInvalidArguments is returned when tool arguments fail validation.
	ErrInvalidArguments = errors.New("invalid arguments")
)

var validToolName = regexp.MustCompile(`^[a-z0-9_]+$`)

// ErrorKind classifies tool dispatch failures for callers and tests.
type ErrorKind string

const (
	KindInvalidArguments ErrorKind = "invalid_arguments"
	KindReadOnly         ErrorKind = "read_only_mode"
	KindNotFound         ErrorKind = "not_found"
	KindUpstream         ErrorKind = "upstream_error"
	KindExecution        ErrorKind = "execution_error"
)

// ToolError is a structured error returned by Registry.Call. ToolError is
// transport-agnostic; the MCP adapter renders it as an MCP tool error result.
type ToolError struct {
	Kind    ErrorKind
	Tool    string
	Message string
	Err     error
}

func (e *ToolError) Error() string {
	if e.Tool == "" {
		return e.Message
	}
	return fmt.Sprintf("tool %q: %s", e.Tool, e.Message)
}

func (e *ToolError) Unwrap() error { return e.Err }

// ToolHandler executes a tool with raw JSON arguments and returns a value that
// is serialized as structured JSON.
type ToolHandler func(ctx context.Context, args json.RawMessage) (any, error)

// ToolSpec describes one registered tool.
type ToolSpec struct {
	Name        string
	OperationID string
	Description string
	ReadOnly    bool
	Destructive bool
	Handler     ToolHandler
}

// Registry holds tool handlers and the global read-only flag.
type Registry struct {
	mu       sync.RWMutex
	readOnly bool
	tools    map[string]ToolSpec
}

// NewRegistry creates a registry. When readOnly is true, every tool whose spec
// is not marked ReadOnly is rejected with a KindReadOnly ToolError.
func NewRegistry(readOnly bool) *Registry {
	return &Registry{
		readOnly: readOnly,
		tools:    make(map[string]ToolSpec),
	}
}

// ReadOnly reports whether mutating tools are blocked.
func (r *Registry) ReadOnly() bool { return r.readOnly }

// Register adds a tool spec. Duplicate names, invalid names and nil handlers
// are rejected.
func (r *Registry) Register(spec ToolSpec) error {
	if !validToolName.MatchString(spec.Name) {
		return fmt.Errorf("invalid tool name %q: must match %s", spec.Name, validToolName.String())
	}
	if spec.Handler == nil {
		return fmt.Errorf("tool %q has nil handler", spec.Name)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tools[spec.Name]; exists {
		return fmt.Errorf("duplicate tool name %q", spec.Name)
	}
	r.tools[spec.Name] = spec
	return nil
}

// Tools returns a copy of all tool specs sorted by name.
func (r *Registry) Tools() []ToolSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ToolSpec, 0, len(r.tools))
	for _, spec := range r.tools {
		out = append(out, spec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Tool looks up a single tool spec by name.
func (r *Registry) Tool(name string) (ToolSpec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	spec, ok := r.tools[name]
	return spec, ok
}

// Call dispatches a tool call. It validates the JSON argument object, enforces
// read-only mode and maps handler errors into ToolError values.
func (r *Registry) Call(ctx context.Context, name string, args json.RawMessage) (any, error) {
	spec, ok := r.Tool(name)
	if !ok {
		return nil, &ToolError{
			Kind:    KindNotFound,
			Tool:    name,
			Message: "tool is not registered",
			Err:     ErrToolNotFound,
		}
	}
	if r.readOnly && !spec.ReadOnly {
		return nil, &ToolError{
			Kind:    KindReadOnly,
			Tool:    name,
			Message: "blocked: server is in read-only mode (READ_ONLY_MODE=true)",
			Err:     ErrReadOnlyMode,
		}
	}
	trimmed := bytes.TrimSpace(args)
	if len(trimmed) == 0 {
		trimmed = []byte("{}")
	}
	if trimmed[0] != '{' || !json.Valid(trimmed) {
		return nil, &ToolError{
			Kind:    KindInvalidArguments,
			Tool:    name,
			Message: "arguments must be a valid JSON object",
			Err:     ErrInvalidArguments,
		}
	}
	result, err := spec.Handler(ctx, trimmed)
	if err != nil {
		return nil, mapHandlerError(name, err)
	}
	return result, nil
}

func mapHandlerError(tool string, err error) error {
	var toolErr *ToolError
	if errors.As(err, &toolErr) {
		if toolErr.Tool == "" {
			toolErr.Tool = tool
		}
		return toolErr
	}
	if errors.Is(err, ErrInvalidArguments) {
		return &ToolError{
			Kind:    KindInvalidArguments,
			Tool:    tool,
			Message: err.Error(),
			Err:     err,
		}
	}
	var apiErr interface {
		ErrorCode() string
		ErrorMessage() string
	}
	if errors.As(err, &apiErr) {
		msg := apiErr.ErrorCode()
		if detail := apiErr.ErrorMessage(); detail != "" {
			msg = msg + ": " + detail
		}
		return &ToolError{
			Kind:    KindUpstream,
			Tool:    tool,
			Message: msg,
			Err:     err,
		}
	}
	return &ToolError{
		Kind:    KindExecution,
		Tool:    tool,
		Message: err.Error(),
		Err:     err,
	}
}

// ErrorText renders a tool error as text suitable for an MCP error response.
func ErrorText(err error) string {
	if err == nil {
		return ""
	}
	var toolErr *ToolError
	if errors.As(err, &toolErr) {
		return toolErr.Error()
	}
	return err.Error()
}

// NormalizeOperationID converts an operationId (camelCase/PascalCase) into
// snake_case. It is deterministic and collision-safe for the registered tools.
func NormalizeOperationID(operationID string) string {
	runes := []rune(strings.TrimSpace(operationID))
	var b strings.Builder
	for i, r := range runes {
		isUpper := r >= 'A' && r <= 'Z'
		isLower := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if isUpper {
			if i > 0 {
				prev := runes[i-1]
				prevUpper := prev >= 'A' && prev <= 'Z'
				nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
				if !prevUpper || nextLower {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		if isLower || isDigit {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('_')
	}
	out := b.String()
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	return strings.Trim(out, "_")
}

// NamespacedToolName builds service_<normalized_operation_id>.
func NamespacedToolName(service, operationID string) string {
	return NormalizeOperationID(service) + "_" + NormalizeOperationID(operationID)
}

// DecodeArguments strictly decodes a JSON object into target.
func DecodeArguments(args json.RawMessage, target any) error {
	data := bytes.TrimSpace(args)
	if len(data) == 0 {
		data = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidArguments, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("%w: unexpected trailing data", ErrInvalidArguments)
	}
	return nil
}
