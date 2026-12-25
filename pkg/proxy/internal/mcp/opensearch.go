package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const opensearchServicePrefix = "opensearch"

// OpenSearchService exposes opensearch operations as MCP tools. It depends only on ports.ProxyService.
type OpenSearchService struct {
	proxy ports.ProxyService
}

// NewOpenSearchService creates the opensearch MCP service.
func NewOpenSearchService(proxy ports.ProxyService) *OpenSearchService {
	return &OpenSearchService{proxy: proxy}
}

// RegisterOpenSearch registers all opensearch operation tools into reg.
func RegisterOpenSearch(reg *Registry, proxy ports.ProxyService) error {
	return NewOpenSearchService(proxy).Register(reg)
}

// Register adds the 10 opensearch tools to reg.
func (s *OpenSearchService) Register(reg *Registry) error {
	for _, def := range opensearchOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(opensearchServicePrefix, def.operationID),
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

type opensearchOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*OpenSearchService) ToolHandler
}

var opensearchOpDefs = []opensearchOpDef{
	{operationID: "listDomainNames", readOnly: true, destructive: false, description: "List domain names", handler: opensearchHandler(ports.OpenSearchPort.ListDomainNames, []string{})},
	{operationID: "createDomain", readOnly: false, destructive: false, description: "Create domain", handler: opensearchHandler(ports.OpenSearchPort.CreateDomain, []string{"domainName"})},
	{operationID: "describeDomain", readOnly: true, destructive: false, description: "Describe domain", handler: opensearchHandler(ports.OpenSearchPort.DescribeDomain, []string{"domainName"})},
	{operationID: "deleteDomain", readOnly: false, destructive: true, description: "Delete domain", handler: opensearchHandler(ports.OpenSearchPort.DeleteDomain, []string{"domainName"})},
	{operationID: "updateDomainConfig", readOnly: false, destructive: false, description: "Update domain config", handler: opensearchHandler(ports.OpenSearchPort.UpdateDomainConfig, []string{"domainName"})},
	{operationID: "describeDomainConfig", readOnly: true, destructive: false, description: "Describe domain config", handler: opensearchHandler(ports.OpenSearchPort.DescribeDomainConfig, []string{"domainName"})},
	{operationID: "listTags", readOnly: true, destructive: false, description: "List tags", handler: opensearchHandler(ports.OpenSearchPort.ListTags, []string{"arn"})},
	{operationID: "addTags", readOnly: false, destructive: false, description: "Add tags", handler: opensearchHandler(ports.OpenSearchPort.AddTags, []string{"arn", "tagList"})},
	{operationID: "removeTags", readOnly: false, destructive: true, description: "Remove tags", handler: opensearchHandler(ports.OpenSearchPort.RemoveTags, []string{"arn", "tagKeys"})},
	{operationID: "getCompatibleVersions", readOnly: true, destructive: false, description: "Get compatible versions", handler: opensearchHandler(ports.OpenSearchPort.GetCompatibleVersions, []string{})},
}

func opensearchHandler[I any, O any](call func(ports.OpenSearchPort, context.Context, *I) (*O, error), required []string) func(*OpenSearchService) ToolHandler {
	return func(s *OpenSearchService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := opensearchRequire(args, required); err != nil {
				return nil, err
			}
			if err := opensearchValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.OpenSearch(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return opensearchGuardOutput(out), nil
		}
	}
}

func opensearchRequire(args json.RawMessage, required []string) error {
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
		if !found || opensearchEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func opensearchEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func opensearchValidatePagination(in any) error {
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

func opensearchGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}
