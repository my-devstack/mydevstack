package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const sesv2ServicePrefix = "sesv2"

// SESv2Service exposes sesv2 operations as MCP tools. It depends only on ports.ProxyService.
type SESv2Service struct {
	proxy ports.ProxyService
}

// NewSESv2Service creates the sesv2 MCP service.
func NewSESv2Service(proxy ports.ProxyService) *SESv2Service {
	return &SESv2Service{proxy: proxy}
}

// RegisterSESv2 registers all sesv2 operation tools into reg.
func RegisterSESv2(reg *Registry, proxy ports.ProxyService) error {
	return NewSESv2Service(proxy).Register(reg)
}

// Register adds the 17 sesv2 tools to reg.
func (s *SESv2Service) Register(reg *Registry) error {
	for _, def := range sesv2OpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(sesv2ServicePrefix, def.operationID),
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

type sesv2OpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*SESv2Service) ToolHandler
}

var sesv2OpDefs = []sesv2OpDef{
	{operationID: "listEmailIdentities", readOnly: true, destructive: false, description: "List email identities", handler: sesv2Handler(ports.SESv2Port.ListEmailIdentities, []string{})},
	{operationID: "createEmailIdentity", readOnly: false, destructive: false, description: "Create email identity", handler: sesv2Handler(ports.SESv2Port.CreateEmailIdentity, []string{"emailIdentity"})},
	{operationID: "getEmailIdentity", readOnly: true, destructive: false, description: "Get email identity", handler: sesv2Handler(ports.SESv2Port.GetEmailIdentity, []string{"emailIdentity"})},
	{operationID: "deleteEmailIdentity", readOnly: false, destructive: true, description: "Delete email identity", handler: sesv2Handler(ports.SESv2Port.DeleteEmailIdentity, []string{"emailIdentity"})},
	{operationID: "sendEmail", readOnly: false, destructive: false, description: "Send email", handler: sesv2Handler(ports.SESv2Port.SendEmail, []string{"destination", "content"})},
	{operationID: "sendBulkEmail", readOnly: false, destructive: false, description: "Send bulk email", handler: sesv2Handler(ports.SESv2Port.SendBulkEmail, []string{"defaultContent", "bulkEmailEntries"})},
	{operationID: "listEmailTemplates", readOnly: true, destructive: false, description: "List email templates", handler: sesv2Handler(ports.SESv2Port.ListEmailTemplates, []string{})},
	{operationID: "createEmailTemplate", readOnly: false, destructive: false, description: "Create email template", handler: sesv2Handler(ports.SESv2Port.CreateEmailTemplate, []string{"templateName", "templateContent"})},
	{operationID: "getEmailTemplate", readOnly: true, destructive: false, description: "Get email template", handler: sesv2Handler(ports.SESv2Port.GetEmailTemplate, []string{"templateName"})},
	{operationID: "updateEmailTemplate", readOnly: false, destructive: false, description: "Update email template", handler: sesv2Handler(ports.SESv2Port.UpdateEmailTemplate, []string{"templateName", "templateContent"})},
	{operationID: "deleteEmailTemplate", readOnly: false, destructive: true, description: "Delete email template", handler: sesv2Handler(ports.SESv2Port.DeleteEmailTemplate, []string{"templateName"})},
	{operationID: "listCustomVerificationEmailTemplates", readOnly: true, destructive: false, description: "List custom verification email templates", handler: sesv2Handler(ports.SESv2Port.ListCustomVerificationEmailTemplates, []string{})},
	{operationID: "getCustomVerificationEmailTemplate", readOnly: true, destructive: false, description: "Get custom verification email template", handler: func(s *SESv2Service) ToolHandler {
		return s.stubTool(map[string]any{"message": "getCustomVerificationEmailTemplate not yet implemented"}, "templateName")
	}},
	{operationID: "listDedicatedIpPools", readOnly: true, destructive: false, description: "List dedicated IP pools", handler: func(s *SESv2Service) ToolHandler {
		return s.stubTool(map[string]any{"pools": []any{}})
	}},
	{operationID: "getDedicatedIpPool", readOnly: true, destructive: false, description: "Get dedicated IP pool", handler: func(s *SESv2Service) ToolHandler {
		return s.stubTool(map[string]any{"message": "getDedicatedIpPool not yet implemented"}, "poolName")
	}},
	{operationID: "getDedicatedIpPoolWarmupAttributes", readOnly: true, destructive: false, description: "Get dedicated IP pool warmup attributes", handler: func(s *SESv2Service) ToolHandler {
		return s.stubTool(map[string]any{"message": "getDedicatedIpWarmupAttributes not yet implemented"}, "poolName")
	}},
	{operationID: "listSuppressedDestinations", readOnly: true, destructive: false, description: "List suppressed destinations", handler: sesv2Handler(ports.SESv2Port.ListSuppressedDestinations, []string{})},
}

func sesv2Handler[I any, O any](call func(ports.SESv2Port, context.Context, *I) (*O, error), required []string) func(*SESv2Service) ToolHandler {
	return func(s *SESv2Service) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := sesv2Require(args, required); err != nil {
				return nil, err
			}
			if err := sesv2ValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.SESv2(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return sesv2GuardOutput(out), nil
		}
	}
}

func sesv2Require(args json.RawMessage, required []string) error {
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
		if !found || sesv2EmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func sesv2EmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func sesv2ValidatePagination(in any) error {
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

func sesv2GuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}

func (s *SESv2Service) stubTool(result any, required ...string) ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in map[string]any
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := sesv2Require(args, required); err != nil {
			return nil, err
		}
		return result, nil
	}
}
