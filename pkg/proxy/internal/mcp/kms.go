package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const kmsServicePrefix = "kms"

// KMSService exposes kms operations as MCP tools. It depends only on ports.ProxyService.
type KMSService struct {
	proxy ports.ProxyService
}

// NewKMSService creates the kms MCP service.
func NewKMSService(proxy ports.ProxyService) *KMSService {
	return &KMSService{proxy: proxy}
}

// RegisterKMS registers all kms operation tools into reg.
func RegisterKMS(reg *Registry, proxy ports.ProxyService) error {
	return NewKMSService(proxy).Register(reg)
}

// Register adds the 12 kms tools to reg.
func (s *KMSService) Register(reg *Registry) error {
	for _, def := range kmsOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(kmsServicePrefix, def.operationID),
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

type kmsOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*KMSService) ToolHandler
}

var kmsOpDefs = []kmsOpDef{
	{operationID: "listKeys", readOnly: true, destructive: false, description: "List keys", handler: kmsHandler(ports.KMSPort.ListKeys, []string{})},
	{operationID: "createKey", readOnly: false, destructive: false, description: "Create key", handler: kmsHandler(ports.KMSPort.CreateKey, []string{})},
	{operationID: "describeKey", readOnly: true, destructive: false, description: "Describe key", handler: kmsHandler(ports.KMSPort.DescribeKey, []string{"keyId"})},
	{operationID: "getKeyPolicy", readOnly: true, destructive: false, description: "Get key policy", handler: kmsHandler(ports.KMSPort.GetKeyPolicy, []string{"keyId"})},
	{operationID: "enableKey", readOnly: false, destructive: false, description: "Enable key", handler: kmsHandler(ports.KMSPort.EnableKey, []string{"keyId"})},
	{operationID: "disableKey", readOnly: false, destructive: false, description: "Disable key", handler: kmsHandler(ports.KMSPort.DisableKey, []string{"keyId"})},
	{operationID: "scheduleKeyDeletion", readOnly: false, destructive: true, description: "Schedule key deletion", handler: kmsHandler(ports.KMSPort.ScheduleKeyDeletion, []string{"keyId"})},
	{operationID: "deleteAlias", readOnly: false, destructive: true, description: "Delete alias", handler: kmsHandler(ports.KMSPort.DeleteAlias, []string{"aliasName"})},
	{operationID: "encrypt", readOnly: false, destructive: false, description: "Encrypt", handler: kmsHandler(ports.KMSPort.Encrypt, []string{"keyId", "plaintext"})},
	{operationID: "decrypt", readOnly: false, destructive: false, description: "Decrypt", handler: kmsHandler(ports.KMSPort.Decrypt, []string{"ciphertextBlob"})},
	{operationID: "generateDataKey", readOnly: false, destructive: false, description: "Generate data key", handler: kmsHandler(ports.KMSPort.GenerateDataKey, []string{"keyId"})},
	{operationID: "generateRandom", readOnly: false, destructive: false, description: "Generate random", handler: kmsHandler(ports.KMSPort.GenerateRandom, []string{})},
}

func kmsHandler[I any, O any](call func(ports.KMSPort, context.Context, *I) (*O, error), required []string) func(*KMSService) ToolHandler {
	return func(s *KMSService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := kmsRequire(args, required); err != nil {
				return nil, err
			}
			if err := kmsValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.KMS(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return kmsGuardOutput(out), nil
		}
	}
}

func kmsRequire(args json.RawMessage, required []string) error {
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
		if !found || kmsEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func kmsEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func kmsValidatePagination(in any) error {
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

func kmsGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}
