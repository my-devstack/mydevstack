package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type ssmAdapterProxy struct {
	ports.ProxyService
	ssm ports.SSMPort
}

func (p *ssmAdapterProxy) SSM() ports.SSMPort { return p.ssm }

func newSSMAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.SSMPort) {
	t.Helper()
	ssmPort := mockports.NewSSMPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterSSM(reg, &ssmAdapterProxy{ssm: ssmPort}); err != nil {
		t.Fatalf("RegisterSSM() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterSSMTools(srv); err != nil {
		t.Fatalf("RegisterSSMTools() error = %v", err)
	}
	return srv, ssmPort
}

func ssmInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func decodeSSMPayload(t *testing.T, res *mcplib.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", resultText(res))
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return payload
}

func ssmNestedItemSchema(t *testing.T, tool mcplib.Tool, prop string) map[string]any {
	t.Helper()
	propSchema, ok := tool.InputSchema.Properties[prop].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q schema = %T, want map", tool.Name, prop, tool.InputSchema.Properties[prop])
	}
	items, ok := propSchema["items"].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q items = %T, want map", tool.Name, prop, propSchema["items"])
	}
	return items
}

func ssmAssertNestedRequired(t *testing.T, tool mcplib.Tool, prop string, want ...string) {
	t.Helper()
	items := ssmNestedItemSchema(t, tool, prop)
	req, _ := items["required"].([]string)
	reqSet := make(map[string]bool, len(req))
	for _, r := range req {
		reqSet[r] = true
	}
	for _, w := range want {
		if !reqSet[w] {
			t.Errorf("%s property %q item required = %v, want %q", tool.Name, prop, req, w)
		}
	}
	props, ok := items["properties"].(map[string]any)
	if !ok {
		t.Errorf("%s property %q item properties = %T, want map", tool.Name, prop, items["properties"])
		return
	}
	for _, w := range want {
		if _, ok := props[w]; !ok {
			t.Errorf("%s property %q item missing property %q", tool.Name, prop, w)
		}
	}
}

func TestRegisterSSMTools_Coverage(t *testing.T) {
	srv, _ := newSSMAdapterServer(t, false)

	want := []string{
		"ssm_add_tags_to_resource",
		"ssm_delete_parameter",
		"ssm_describe_parameters_or_batch_get",
		"ssm_get_parameter",
		"ssm_get_parameter_history",
		"ssm_get_parameters_by_path",
		"ssm_list_tags_for_resource_get",
		"ssm_put_parameter",
		"ssm_remove_tags_from_resource",
	}
	got := srv.ToolNames()
	if len(got) != len(want) {
		t.Fatalf("registered tools = %d (%v), want %d", len(got), got, len(want))
	}
	seen := make(map[string]bool, len(got))
	for _, name := range got {
		if seen[name] {
			t.Errorf("duplicate tool name %q", name)
		}
		seen[name] = true
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing tool %q", name)
		}
	}

	readOnly := map[string]bool{
		"ssm_describe_parameters_or_batch_get": true,
		"ssm_get_parameter":                    true,
		"ssm_get_parameter_history":            true,
		"ssm_get_parameters_by_path":           true,
		"ssm_list_tags_for_resource_get":       true,
		"ssm_put_parameter":                    false,
		"ssm_delete_parameter":                 false,
		"ssm_add_tags_to_resource":             false,
		"ssm_remove_tags_from_resource":        false,
	}
	destructive := map[string]bool{
		"ssm_delete_parameter":          true,
		"ssm_remove_tags_from_resource": true,
	}

	byName := make(map[string]mcplib.Tool, len(got))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
		if tool.Description == "" {
			t.Errorf("tool %s missing description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("tool %s input schema type = %q, want object", tool.Name, tool.InputSchema.Type)
		}
		wantRO := readOnly[tool.Name]
		if tool.Annotations.ReadOnlyHint == nil || *tool.Annotations.ReadOnlyHint != wantRO {
			t.Errorf("tool %s ReadOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, wantRO)
		}
		wantDest := destructive[tool.Name]
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != wantDest {
			t.Errorf("tool %s DestructiveHint = %v, want %v", tool.Name, tool.Annotations.DestructiveHint, wantDest)
		}
	}

	assertRequired(t, byName["ssm_put_parameter"], "name", "value", "type")
	assertRequired(t, byName["ssm_get_parameter"], "parameterName")
	assertRequired(t, byName["ssm_delete_parameter"], "parameterName")
	assertRequired(t, byName["ssm_get_parameter_history"], "parameterName")
	assertRequired(t, byName["ssm_get_parameters_by_path"], "path")
	assertRequired(t, byName["ssm_list_tags_for_resource_get"], "resourceId", "resourceType")
	assertRequired(t, byName["ssm_add_tags_to_resource"], "resourceId", "resourceType", "tags")
	assertRequired(t, byName["ssm_remove_tags_from_resource"], "resourceId", "resourceType", "tagKeys")
	if len(byName["ssm_describe_parameters_or_batch_get"].InputSchema.Required) != 0 {
		t.Errorf("ssm_describe_parameters_or_batch_get required = %v, want none", byName["ssm_describe_parameters_or_batch_get"].InputSchema.Required)
	}
	for _, p := range []string{"names", "withDecryption", "parameterFilters", "maxResults", "nextToken"} {
		if !hasProperty(byName["ssm_describe_parameters_or_batch_get"], p) {
			t.Errorf("ssm_describe_parameters_or_batch_get missing property %q", p)
		}
	}
	for _, p := range []string{"description", "keyId", "overwrite", "allowedPattern", "tags", "tier", "policy", "dataType"} {
		if !hasProperty(byName["ssm_put_parameter"], p) {
			t.Errorf("ssm_put_parameter missing property %q", p)
		}
	}
	for _, p := range []string{"withDecryption", "maxResults", "nextToken"} {
		if !hasProperty(byName["ssm_get_parameter_history"], p) {
			t.Errorf("ssm_get_parameter_history missing property %q", p)
		}
	}
	for _, p := range []string{"recursive", "parameterFilters", "maxResults", "nextToken", "withDecryption"} {
		if !hasProperty(byName["ssm_get_parameters_by_path"], p) {
			t.Errorf("ssm_get_parameters_by_path missing property %q", p)
		}
	}

	ssmAssertNestedRequired(t, byName["ssm_put_parameter"], "tags", "key")
	ssmAssertNestedRequired(t, byName["ssm_add_tags_to_resource"], "tags", "key")
	ssmAssertNestedRequired(t, byName["ssm_describe_parameters_or_batch_get"], "parameterFilters", "key")
	filterItems := ssmNestedItemSchema(t, byName["ssm_get_parameters_by_path"], "parameterFilters")
	if _, ok := filterItems["properties"].(map[string]any)["values"]; !ok {
		t.Error("parameterFilters item missing property values")
	}
	namesSchema, ok := byName["ssm_describe_parameters_or_batch_get"].InputSchema.Properties["names"].(map[string]any)
	if !ok || namesSchema["type"] != "array" {
		t.Errorf("names schema = %v, want array", byName["ssm_describe_parameters_or_batch_get"].InputSchema.Properties["names"])
	}
}

func TestServer_InvokeSSM(t *testing.T) {
	t.Run("describe parameters delegates filters and pagination", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().DescribeParameters(mock.Anything, mock.MatchedBy(func(in *ssm.DescribeParametersInput) bool {
			return aws.ToInt32(in.MaxResults) == 10 &&
				aws.ToString(in.NextToken) == "tok" &&
				len(in.ParameterFilters) == 1 &&
				aws.ToString(in.ParameterFilters[0].Key) == "Name" &&
				aws.ToString(in.ParameterFilters[0].Option) == "Equals" &&
				len(in.ParameterFilters[0].Values) == 1 && in.ParameterFilters[0].Values[0] == "/app"
		})).Return(&ssm.DescribeParametersOutput{
			Parameters: []ssmtypes.ParameterMetadata{{Name: aws.String("/app/a")}},
			NextToken:  aws.String("next"),
		}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_describe_parameters_or_batch_get", map[string]any{
			"maxResults":       10,
			"nextToken":        "tok",
			"parameterFilters": []any{map[string]any{"key": "Name", "option": "Equals", "values": []string{"/app"}}},
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("describe parameters with names delegates batch get", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().GetParameters(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersInput) bool {
			return len(in.Names) == 2 && in.Names[0] == "/a" && in.Names[1] == "/b" && aws.ToBool(in.WithDecryption)
		})).Return(&ssm.GetParametersOutput{
			Parameters: []ssmtypes.Parameter{{Name: aws.String("/a"), Value: aws.String("1")}},
		}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_describe_parameters_or_batch_get", map[string]any{
			"names": []string{"/a", "/b"}, "withDecryption": true,
		}))
		params, ok := payload["Parameters"].([]any)
		if !ok || len(params) != 1 {
			t.Errorf("Parameters = %v", payload["Parameters"])
		}
	})

	t.Run("put parameter delegates fields", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().PutParameter(mock.Anything, mock.MatchedBy(func(in *ssm.PutParameterInput) bool {
			return aws.ToString(in.Name) == "/a" &&
				aws.ToString(in.Value) == "v" &&
				in.Type == ssmtypes.ParameterTypeString &&
				aws.ToString(in.Description) == "desc" &&
				aws.ToString(in.KeyId) == "kms-1" &&
				aws.ToBool(in.Overwrite) &&
				aws.ToString(in.AllowedPattern) == "[a-z]+" &&
				in.Tier == ssmtypes.ParameterTierStandard &&
				aws.ToString(in.Policies) == "{}" &&
				aws.ToString(in.DataType) == "text" &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
		})).Return(&ssm.PutParameterOutput{Version: 2}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_put_parameter", map[string]any{
			"name":           "/a",
			"value":          "v",
			"type":           "String",
			"description":    "desc",
			"keyId":          "kms-1",
			"overwrite":      true,
			"allowedPattern": "[a-z]+",
			"tags":           []any{map[string]any{"key": "env", "value": "dev"}},
			"tier":           "Standard",
			"policy":         "{}",
			"dataType":       "text",
		}))
		if payload["Version"] != float64(2) {
			t.Errorf("Version = %v", payload["Version"])
		}
	})

	t.Run("get parameter delegates name", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().GetParameter(mock.Anything, mock.MatchedBy(func(in *ssm.GetParameterInput) bool {
			return aws.ToString(in.Name) == "/app/key"
		})).Return(&ssm.GetParameterOutput{Parameter: &ssmtypes.Parameter{Value: aws.String("v")}}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_get_parameter", map[string]any{"parameterName": "/app/key"}))
		param, ok := payload["Parameter"].(map[string]any)
		if !ok || param["Value"] != "v" {
			t.Errorf("Parameter = %v", payload["Parameter"])
		}
	})

	t.Run("delete parameter delegates name", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().DeleteParameter(mock.Anything, mock.MatchedBy(func(in *ssm.DeleteParameterInput) bool {
			return aws.ToString(in.Name) == "/a"
		})).Return(&ssm.DeleteParameterOutput{}, nil)
		decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_delete_parameter", map[string]any{"parameterName": "/a"}))
	})

	t.Run("get parameter history delegates fields", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().GetParameterHistory(mock.Anything, mock.MatchedBy(func(in *ssm.GetParameterHistoryInput) bool {
			return aws.ToString(in.Name) == "/a" && aws.ToBool(in.WithDecryption) &&
				aws.ToInt32(in.MaxResults) == 5 && aws.ToString(in.NextToken) == "tok"
		})).Return(&ssm.GetParameterHistoryOutput{
			Parameters: []ssmtypes.ParameterHistory{{Name: aws.String("/a")}},
			NextToken:  aws.String("next"),
		}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_get_parameter_history", map[string]any{
			"parameterName": "/a", "withDecryption": true, "maxResults": 5, "nextToken": "tok",
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("get parameters by path delegates fields", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().GetParametersByPath(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersByPathInput) bool {
			return aws.ToString(in.Path) == "/app" && aws.ToBool(in.Recursive) &&
				aws.ToInt32(in.MaxResults) == 5 && aws.ToString(in.NextToken) == "tok" &&
				aws.ToBool(in.WithDecryption) && len(in.ParameterFilters) == 1
		})).Return(&ssm.GetParametersByPathOutput{NextToken: aws.String("next")}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_get_parameters_by_path", map[string]any{
			"path":             "/app",
			"recursive":        true,
			"parameterFilters": []any{map[string]any{"key": "Type", "values": []string{"String"}}},
			"maxResults":       5,
			"nextToken":        "tok",
			"withDecryption":   true,
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("list tags for resource delegates fields", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().ListTagsForResource(mock.Anything, mock.MatchedBy(func(in *ssm.ListTagsForResourceInput) bool {
			return aws.ToString(in.ResourceId) == "p" && in.ResourceType == ssmtypes.ResourceTypeForTaggingParameter
		})).Return(&ssm.ListTagsForResourceOutput{
			TagList: []ssmtypes.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
		}, nil)
		payload := decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_list_tags_for_resource_get", map[string]any{
			"resourceId": "p", "resourceType": "Parameter",
		}))
		tags, ok := payload["TagList"].([]any)
		if !ok || len(tags) != 1 {
			t.Errorf("TagList = %v", payload["TagList"])
		}
	})

	t.Run("add tags to resource delegates fields", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().AddTagsToResource(mock.Anything, mock.MatchedBy(func(in *ssm.AddTagsToResourceInput) bool {
			return aws.ToString(in.ResourceId) == "p" && in.ResourceType == ssmtypes.ResourceTypeForTaggingParameter &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env" && aws.ToString(in.Tags[0].Value) == "dev"
		})).Return(&ssm.AddTagsToResourceOutput{}, nil)
		decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_add_tags_to_resource", map[string]any{
			"resourceId":   "p",
			"resourceType": "Parameter",
			"tags":         []any{map[string]any{"key": "env", "value": "dev"}},
		}))
	})

	t.Run("remove tags from resource delegates fields", func(t *testing.T) {
		srv, ssmPort := newSSMAdapterServer(t, false)
		ssmPort.EXPECT().RemoveTagsFromResource(mock.Anything, mock.MatchedBy(func(in *ssm.RemoveTagsFromResourceInput) bool {
			return aws.ToString(in.ResourceId) == "p" && in.ResourceType == ssmtypes.ResourceTypeForTaggingParameter &&
				len(in.TagKeys) == 1 && in.TagKeys[0] == "env"
		})).Return(&ssm.RemoveTagsFromResourceOutput{}, nil)
		decodeSSMPayload(t, ssmInvoke(t, srv, "ssm_remove_tags_from_resource", map[string]any{
			"resourceId": "p", "resourceType": "Parameter", "tagKeys": []string{"env"},
		}))
	})
}

func TestServer_InvokeSSMValidation(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{
			name: "describe negative maxResults",
			tool: "ssm_describe_parameters_or_batch_get",
			args: map[string]any{"maxResults": -1},
			want: `tool "ssm_describe_parameters_or_batch_get": invalid arguments: maxResults must be positive`,
		},
		{
			name: "put requires name",
			tool: "ssm_put_parameter",
			args: map[string]any{},
			want: `tool "ssm_put_parameter": invalid arguments: name is required`,
		},
		{
			name: "put requires value",
			tool: "ssm_put_parameter",
			args: map[string]any{"name": "/a"},
			want: `tool "ssm_put_parameter": invalid arguments: value is required`,
		},
		{
			name: "put requires type",
			tool: "ssm_put_parameter",
			args: map[string]any{"name": "/a", "value": "v"},
			want: `tool "ssm_put_parameter": invalid arguments: type is required`,
		},
		{
			name: "get requires parameterName",
			tool: "ssm_get_parameter",
			args: map[string]any{},
			want: `tool "ssm_get_parameter": invalid arguments: parameterName is required`,
		},
		{
			name: "delete requires parameterName",
			tool: "ssm_delete_parameter",
			args: map[string]any{},
			want: `tool "ssm_delete_parameter": invalid arguments: parameterName is required`,
		},
		{
			name: "history requires parameterName",
			tool: "ssm_get_parameter_history",
			args: map[string]any{},
			want: `tool "ssm_get_parameter_history": invalid arguments: parameterName is required`,
		},
		{
			name: "history negative maxResults",
			tool: "ssm_get_parameter_history",
			args: map[string]any{"parameterName": "/a", "maxResults": -1},
			want: `tool "ssm_get_parameter_history": invalid arguments: maxResults must be positive`,
		},
		{
			name: "get parameters by path requires path",
			tool: "ssm_get_parameters_by_path",
			args: map[string]any{},
			want: `tool "ssm_get_parameters_by_path": invalid arguments: path is required`,
		},
		{
			name: "list tags requires resourceId",
			tool: "ssm_list_tags_for_resource_get",
			args: map[string]any{},
			want: `tool "ssm_list_tags_for_resource_get": invalid arguments: resourceId is required`,
		},
		{
			name: "list tags requires resourceType",
			tool: "ssm_list_tags_for_resource_get",
			args: map[string]any{"resourceId": "p"},
			want: `tool "ssm_list_tags_for_resource_get": invalid arguments: resourceType is required`,
		},
		{
			name: "add tags requires tags",
			tool: "ssm_add_tags_to_resource",
			args: map[string]any{"resourceId": "p", "resourceType": "Parameter"},
			want: `tool "ssm_add_tags_to_resource": invalid arguments: tags is required`,
		},
		{
			name: "remove tags requires tagKeys",
			tool: "ssm_remove_tags_from_resource",
			args: map[string]any{"resourceId": "p", "resourceType": "Parameter"},
			want: `tool "ssm_remove_tags_from_resource": invalid arguments: tagKeys is required`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newSSMAdapterServer(t, false)
			res := ssmInvoke(t, srv, tc.tool, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeSSMReadOnly(t *testing.T) {
	srv, ssmPort := newSSMAdapterServer(t, true)

	for _, name := range []string{
		"ssm_put_parameter", "ssm_delete_parameter",
		"ssm_add_tags_to_resource", "ssm_remove_tags_from_resource",
	} {
		res := ssmInvoke(t, srv, name, map[string]any{})
		if !res.IsError {
			t.Fatalf("%s expected read-only error", name)
		}
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		if got := resultText(res); got != want {
			t.Errorf("%s error text = %q, want %q", name, got, want)
		}
	}

	ssmPort.EXPECT().GetParameter(mock.Anything, mock.Anything).Return(&ssm.GetParameterOutput{}, nil)
	if res := ssmInvoke(t, srv, "ssm_get_parameter", map[string]any{"parameterName": "/a"}); res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
