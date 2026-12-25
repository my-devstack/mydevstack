package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const lambdaServicePrefix = "lambda"

// LambdaService exposes lambda operations as MCP tools. It depends only on ports.ProxyService.
type LambdaService struct {
	proxy ports.ProxyService
}

// NewLambdaService creates the lambda MCP service.
func NewLambdaService(proxy ports.ProxyService) *LambdaService {
	return &LambdaService{proxy: proxy}
}

// RegisterLambda registers all lambda operation tools into reg.
func RegisterLambda(reg *Registry, proxy ports.ProxyService) error {
	return NewLambdaService(proxy).Register(reg)
}

// Register adds the 12 lambda tools to reg.
func (s *LambdaService) Register(reg *Registry) error {
	for _, def := range lambdaOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(lambdaServicePrefix, def.operationID),
			OperationID: def.operationID,
			ReadOnly:    def.readOnly,
			Destructive: def.destructive,
			Description: def.description,
			Handler:     def.handler(s),
		}
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type lambdaOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*LambdaService) ToolHandler
}

var lambdaOpDefs = []lambdaOpDef{
	{operationID: "listFunctions", readOnly: true, destructive: false, description: "List functions", handler: lambdaHandler(ports.LambdaPort.ListFunctions, []string{})},
	{operationID: "createFunction", readOnly: false, destructive: false, description: "Create function", handler: lambdaHandler(ports.LambdaPort.CreateFunction, []string{"functionName", "runtime", "role", "handler", "code"})},
	{operationID: "getFunction", readOnly: true, destructive: false, description: "Get function", handler: lambdaHandler(ports.LambdaPort.GetFunction, []string{"functionName"})},
	{operationID: "deleteFunction", readOnly: false, destructive: true, description: "Delete function", handler: lambdaHandler(ports.LambdaPort.DeleteFunction, []string{"functionName"})},
	{operationID: "invokeFunction", readOnly: false, destructive: false, description: "Invoke function", handler: lambdaHandler(ports.LambdaPort.Invoke, []string{"functionName"})},
	{operationID: "updateFunctionConfiguration", readOnly: false, destructive: false, description: "Update function configuration", handler: lambdaHandler(ports.LambdaPort.UpdateFunctionConfiguration, []string{"functionName"})},
	{operationID: "updateFunctionCode", readOnly: false, destructive: false, description: "Update function code", handler: lambdaHandler(ports.LambdaPort.UpdateFunctionCode, []string{"functionName"})},
	{operationID: "getFunctionConfiguration", readOnly: true, destructive: false, description: "Get function configuration", handler: lambdaHandler(ports.LambdaPort.GetFunctionConfiguration, []string{"functionName"})},
	{operationID: "listEventSourceMappings", readOnly: true, destructive: false, description: "List event source mappings", handler: lambdaHandler(ports.LambdaPort.ListEventSourceMappings, []string{})},
	{operationID: "createEventSourceMapping", readOnly: false, destructive: false, description: "Create event source mapping", handler: lambdaHandler(ports.LambdaPort.CreateEventSourceMapping, []string{"eventSourceArn", "functionName"})},
	{operationID: "getEventSourceMapping", readOnly: true, destructive: false, description: "Get event source mapping", handler: lambdaHandler(ports.LambdaPort.GetEventSourceMapping, []string{"uuid"})},
	{operationID: "deleteEventSourceMapping", readOnly: false, destructive: true, description: "Delete event source mapping", handler: lambdaHandler(ports.LambdaPort.DeleteEventSourceMapping, []string{"uuid"})},
}

func lambdaHandler[I any, O any](call func(ports.LambdaPort, context.Context, *I) (*O, error), required []string) func(*LambdaService) ToolHandler {
	return func(s *LambdaService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := lambdaRequire(args, required); err != nil {
				return nil, err
			}
			if err := lambdaValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.Lambda(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return lambdaGuardOutput(out), nil
		}
	}
}

func lambdaRequire(args json.RawMessage, required []string) error {
	if len(required) == 0 {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(args, &fields); err != nil {
		return fmt.Errorf("%w: arguments must be a JSON object", ErrInvalidArguments)
	}
	for _, name := range required {
		var raw json.RawMessage
		found := false
		for key, value := range fields {
			if strings.EqualFold(key, name) {
				raw = value
				found = true
				break
			}
		}
		if !found || lambdaEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func lambdaEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func lambdaValidatePagination(in any) error {
	v := reflect.ValueOf(in)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil
	}
	v = v.Elem()
	checks := []struct{ field, arg string }{
		{"MaxResults", "maxResults"}, {"MaxItems", "maxItems"}, {"Limit", "limit"},
		{"MaxKeys", "maxKeys"}, {"MaxRecords", "maxRecords"}, {"PageSize", "pageSize"},
	}
	for _, c := range checks {
		f := v.FieldByName(c.field)
		if !f.IsValid() {
			continue
		}
		for f.Kind() == reflect.Pointer && !f.IsNil() {
			f = f.Elem()
		}
		switch f.Kind() {
		case reflect.Int, reflect.Int32, reflect.Int64:
			if f.Int() < 0 {
				return fmt.Errorf("%w: %s must be positive", ErrInvalidArguments, c.arg)
			}
		}
	}
	return nil
}

func lambdaGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}
