package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const firehoseServicePrefix = "firehose"

// FirehoseService exposes firehose operations as MCP tools. It depends only on ports.ProxyService.
type FirehoseService struct {
	proxy ports.ProxyService
}

// NewFirehoseService creates the firehose MCP service.
func NewFirehoseService(proxy ports.ProxyService) *FirehoseService {
	return &FirehoseService{proxy: proxy}
}

// RegisterFirehose registers all firehose operation tools into reg.
func RegisterFirehose(reg *Registry, proxy ports.ProxyService) error {
	return NewFirehoseService(proxy).Register(reg)
}

// Register adds the 11 firehose tools to reg.
func (s *FirehoseService) Register(reg *Registry) error {
	for _, def := range firehoseOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(firehoseServicePrefix, def.operationID),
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

type firehoseOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*FirehoseService) ToolHandler
}

var firehoseOpDefs = []firehoseOpDef{
	{operationID: "listDeliveryStreams", readOnly: true, destructive: false, description: "List delivery streams", handler: firehoseHandler(ports.FirehosePort.ListDeliveryStreams, []string{})},
	{operationID: "createDeliveryStream", readOnly: false, destructive: false, description: "Create delivery stream", handler: firehoseHandler(ports.FirehosePort.CreateDeliveryStream, []string{"deliveryStreamName"})},
	{operationID: "describeDeliveryStream", readOnly: true, destructive: false, description: "Describe delivery stream", handler: firehoseHandler(ports.FirehosePort.DescribeDeliveryStream, []string{"deliveryStreamName"})},
	{operationID: "deleteDeliveryStream", readOnly: false, destructive: true, description: "Delete delivery stream", handler: firehoseHandler(ports.FirehosePort.DeleteDeliveryStream, []string{"deliveryStreamName"})},
	{operationID: "updateDestination", readOnly: false, destructive: false, description: "Update destination", handler: firehoseHandler(ports.FirehosePort.UpdateDestination, []string{"deliveryStreamName", "currentDeliveryStreamVersionId", "destinationId"})},
	{operationID: "startDeliveryStreamEncryption", readOnly: false, destructive: false, description: "Start delivery stream encryption", handler: firehoseHandler(ports.FirehosePort.StartDeliveryStreamEncryption, []string{"deliveryStreamName"})},
	{operationID: "stopDeliveryStreamEncryption", readOnly: false, destructive: false, description: "Stop delivery stream encryption", handler: firehoseHandler(ports.FirehosePort.StopDeliveryStreamEncryption, []string{"deliveryStreamName"})},
	{operationID: "listTagsForDeliveryStream", readOnly: true, destructive: false, description: "List tags for delivery stream", handler: firehoseHandler(ports.FirehosePort.ListTagsForDeliveryStream, []string{"deliveryStreamName"})},
	{operationID: "tagDeliveryStream", readOnly: false, destructive: false, description: "Tag delivery stream", handler: firehoseHandler(ports.FirehosePort.TagDeliveryStream, []string{"deliveryStreamName", "tags"})},
	{operationID: "untagDeliveryStream", readOnly: false, destructive: true, description: "Untag delivery stream", handler: firehoseHandler(ports.FirehosePort.UntagDeliveryStream, []string{"deliveryStreamName", "tagKeys"})},
	{operationID: "putDeliveryStreamRecord", readOnly: false, destructive: false, description: "Put delivery stream record", handler: firehoseHandler(ports.FirehosePort.PutRecord, []string{"deliveryStreamName", "record"})},
}

func firehoseHandler[I any, O any](call func(ports.FirehosePort, context.Context, *I) (*O, error), required []string) func(*FirehoseService) ToolHandler {
	return func(s *FirehoseService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := firehoseRequire(args, required); err != nil {
				return nil, err
			}
			if err := firehoseValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.Firehose(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return firehoseGuardOutput(out), nil
		}
	}
}

func firehoseRequire(args json.RawMessage, required []string) error {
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
		if !found || firehoseEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func firehoseEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func firehoseValidatePagination(in any) error {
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

func firehoseGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}
