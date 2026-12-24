package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	"github.com/aws/aws-sdk-go-v2/service/apigatewayv2"
	apigwv2types "github.com/aws/aws-sdk-go-v2/service/apigatewayv2/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type apigwAdapterProxy struct {
	ports.ProxyService
	v1 ports.APIGatewayPort
	v2 ports.APIGatewayV2Port
}

func (p *apigwAdapterProxy) APIGateway() ports.APIGatewayPort     { return p.v1 }
func (p *apigwAdapterProxy) APIGatewayV2() ports.APIGatewayV2Port { return p.v2 }

func newAPIGWAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.APIGatewayPort, *mockports.APIGatewayV2Port) {
	t.Helper()
	v1 := mockports.NewAPIGatewayPort(t)
	v2 := mockports.NewAPIGatewayV2Port(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterAPIGateway(reg, &apigwAdapterProxy{v1: v1, v2: v2}); err != nil {
		t.Fatalf("RegisterAPIGateway() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterAPIGatewayTools(srv); err != nil {
		t.Fatalf("RegisterAPIGatewayTools() error = %v", err)
	}
	return srv, v1, v2
}

func apigwInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterAPIGatewayTools_Coverage(t *testing.T) {
	srv, _, _ := newAPIGWAdapterServer(t, false)

	want := []string{
		"apigateway_create_api",
		"apigateway_create_authorizer",
		"apigateway_create_authorizer_v1",
		"apigateway_create_deployment",
		"apigateway_create_integration",
		"apigateway_create_resource",
		"apigateway_create_rest_api",
		"apigateway_create_route",
		"apigateway_create_stage",
		"apigateway_create_stage_v1",
		"apigateway_delete_api",
		"apigateway_delete_authorizer",
		"apigateway_delete_authorizer_v1",
		"apigateway_delete_deployment",
		"apigateway_delete_integration",
		"apigateway_delete_integration_v1",
		"apigateway_delete_method",
		"apigateway_delete_resource",
		"apigateway_delete_rest_api",
		"apigateway_delete_route",
		"apigateway_delete_stage",
		"apigateway_delete_stage_v1",
		"apigateway_get_api",
		"apigateway_get_apis",
		"apigateway_get_authorizer",
		"apigateway_get_authorizer_v1",
		"apigateway_get_deployments",
		"apigateway_get_integration",
		"apigateway_get_integrations",
		"apigateway_get_invoke_url_v1_get",
		"apigateway_get_invoke_url_v2_get",
		"apigateway_get_method",
		"apigateway_get_resource",
		"apigateway_get_resources",
		"apigateway_get_rest_api",
		"apigateway_get_rest_apis",
		"apigateway_get_route",
		"apigateway_get_routes",
		"apigateway_get_stage",
		"apigateway_get_stages",
		"apigateway_get_stages_v1",
		"apigateway_import_rest_api",
		"apigateway_list_authorizers",
		"apigateway_list_authorizers_v1",
		"apigateway_put_integration",
		"apigateway_put_method",
		"apigateway_update_authorizer",
		"apigateway_update_authorizer_v1",
		"apigateway_update_integration",
		"apigateway_update_rest_api",
		"apigateway_update_route",
		"apigateway_update_stage",
		"apigateway_update_stage_v1",
	}
	if len(want) != 53 {
		t.Fatalf("want list = %d, want 53", len(want))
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
		"apigateway_get_apis":              true,
		"apigateway_get_api":               true,
		"apigateway_get_routes":            true,
		"apigateway_get_route":             true,
		"apigateway_get_integrations":      true,
		"apigateway_get_stages":            true,
		"apigateway_get_stage":             true,
		"apigateway_list_authorizers":      true,
		"apigateway_get_authorizer":        true,
		"apigateway_get_invoke_url_v2_get": true,
		"apigateway_get_rest_apis":         true,
		"apigateway_get_rest_api":          true,
		"apigateway_get_resources":         true,
		"apigateway_get_resource":          true,
		"apigateway_get_method":            true,
		"apigateway_get_integration":       true,
		"apigateway_get_deployments":       true,
		"apigateway_get_stages_v1":         true,
		"apigateway_list_authorizers_v1":   true,
		"apigateway_get_authorizer_v1":     true,
		"apigateway_get_invoke_url_v1_get": true,
	}
	destructive := map[string]bool{
		"apigateway_delete_api":            true,
		"apigateway_delete_route":          true,
		"apigateway_delete_integration":    true,
		"apigateway_delete_stage":          true,
		"apigateway_delete_authorizer":     true,
		"apigateway_delete_rest_api":       true,
		"apigateway_delete_resource":       true,
		"apigateway_delete_method":         true,
		"apigateway_delete_integration_v1": true,
		"apigateway_delete_deployment":     true,
		"apigateway_delete_stage_v1":       true,
		"apigateway_delete_authorizer_v1":  true,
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

	assertRequired(t, byName["apigateway_create_api"], "name")
	for _, p := range []string{"protocolType", "description", "tags"} {
		if !hasProperty(byName["apigateway_create_api"], p) {
			t.Errorf("apigateway_create_api missing property %q", p)
		}
	}
	assertRequired(t, byName["apigateway_get_invoke_url_v2_get"], "apiId", "stage")
	assertRequired(t, byName["apigateway_create_route"], "apiId", "routeKey")
	assertRequired(t, byName["apigateway_update_route"], "apiId", "routeId")
	assertRequired(t, byName["apigateway_create_integration"], "apiId", "integrationType")
	assertRequired(t, byName["apigateway_create_stage"], "apiId", "stageName")
	assertRequired(t, byName["apigateway_create_authorizer"], "apiId", "name", "authorizerType")
	assertRequired(t, byName["apigateway_get_rest_api"], "restApiId")
	assertRequired(t, byName["apigateway_import_rest_api"], "body")
	assertRequired(t, byName["apigateway_create_resource"], "restApiId", "parentId", "pathPart")
	assertRequired(t, byName["apigateway_put_method"], "restApiId", "resourceId", "httpMethod", "authorizationType")
	assertRequired(t, byName["apigateway_put_integration"], "restApiId", "resourceId", "httpMethod", "type")
	assertRequired(t, byName["apigateway_create_stage_v1"], "restApiId", "stageName", "deploymentId")
	assertRequired(t, byName["apigateway_create_authorizer_v1"], "restApiId", "name", "type")
	assertRequired(t, byName["apigateway_get_invoke_url_v1_get"], "restApiId", "stage")
	if len(byName["apigateway_get_rest_apis"].InputSchema.Required) != 0 {
		t.Errorf("apigateway_get_rest_apis required = %v, want none", byName["apigateway_get_rest_apis"].InputSchema.Required)
	}
}

func TestServer_InvokeAPIGateway(t *testing.T) {
	t.Run("get apis delegates v2 pagination", func(t *testing.T) {
		srv, _, v2 := newAPIGWAdapterServer(t, false)
		v2.EXPECT().GetApis(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetApisInput) bool {
			return aws.ToString(in.MaxResults) == "10" && aws.ToString(in.NextToken) == "tok"
		})).Return(&apigatewayv2.GetApisOutput{}, nil)
		res := apigwInvoke(t, srv, "apigateway_get_apis", map[string]any{"maxResults": 10, "nextToken": "tok"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("create api defaults protocol type", func(t *testing.T) {
		srv, _, v2 := newAPIGWAdapterServer(t, false)
		v2.EXPECT().CreateApi(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateApiInput) bool {
			return aws.ToString(in.Name) == "demo" && in.ProtocolType == apigwv2types.ProtocolTypeHttp
		})).Return(&apigatewayv2.CreateApiOutput{
			ApiId:        aws.String("api-1"),
			Name:         aws.String("demo"),
			ProtocolType: apigwv2types.ProtocolTypeHttp,
		}, nil)
		res := apigwInvoke(t, srv, "apigateway_create_api", map[string]any{"name": "demo"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("get api delegates apiId", func(t *testing.T) {
		srv, _, v2 := newAPIGWAdapterServer(t, false)
		v2.EXPECT().GetApi(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetApiInput) bool {
			return aws.ToString(in.ApiId) == "api-1"
		})).Return(&apigatewayv2.GetApiOutput{ApiId: aws.String("api-1")}, nil)
		res := apigwInvoke(t, srv, "apigateway_get_api", map[string]any{"apiId": "api-1"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("get invoke url v2 defaults protocol type", func(t *testing.T) {
		srv, _, v2 := newAPIGWAdapterServer(t, false)
		v2.EXPECT().GetInvokeUrl(mock.Anything, "api-1", "prod", "HTTP").Return("https://api-1.execute-api.us-east-1.amazonaws.com/prod", nil)
		res := apigwInvoke(t, srv, "apigateway_get_invoke_url_v2_get", map[string]any{"apiId": "api-1", "stage": "prod"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if payload["invokeUrl"] != "https://api-1.execute-api.us-east-1.amazonaws.com/prod" {
			t.Errorf("invokeUrl = %v", payload["invokeUrl"])
		}
	})

	t.Run("get rest apis delegates v1", func(t *testing.T) {
		srv, v1, _ := newAPIGWAdapterServer(t, false)
		v1.EXPECT().GetRestApis(mock.Anything, mock.MatchedBy(func(in *apigateway.GetRestApisInput) bool {
			return aws.ToInt32(in.Limit) == 25 && aws.ToString(in.Position) == "pos"
		})).Return(&apigateway.GetRestApisOutput{}, nil)
		res := apigwInvoke(t, srv, "apigateway_get_rest_apis", map[string]any{"limit": 25, "position": "pos"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("create rest api delegates v1", func(t *testing.T) {
		srv, v1, _ := newAPIGWAdapterServer(t, false)
		v1.EXPECT().CreateRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.CreateRestApiInput) bool {
			return aws.ToString(in.Name) == "rest-demo" && aws.ToString(in.Description) == "desc"
		})).Return(&apigateway.CreateRestApiOutput{Id: aws.String("rest-1")}, nil)
		res := apigwInvoke(t, srv, "apigateway_create_rest_api", map[string]any{"name": "rest-demo", "description": "desc"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("get invoke url v1 delegates rest api", func(t *testing.T) {
		srv, v1, _ := newAPIGWAdapterServer(t, false)
		v1.EXPECT().GetInvokeUrl(mock.Anything, "rest-1", "prod").Return("https://v1.example/prod", nil)
		res := apigwInvoke(t, srv, "apigateway_get_invoke_url_v1_get", map[string]any{"restApiId": "rest-1", "stage": "prod"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if payload["invokeUrl"] != "https://v1.example/prod" {
			t.Errorf("invokeUrl = %v", payload["invokeUrl"])
		}
	})

	t.Run("list authorizers wraps items", func(t *testing.T) {
		srv, _, v2 := newAPIGWAdapterServer(t, false)
		v2.EXPECT().GetAuthorizers(mock.Anything, "api-1").Return([]apigwv2types.Authorizer{{AuthorizerId: aws.String("auth-1")}}, nil)
		res := apigwInvoke(t, srv, "apigateway_list_authorizers", map[string]any{"apiId": "api-1"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		items, ok := payload["items"].([]any)
		if !ok || len(items) != 1 {
			t.Errorf("items = %v", payload["items"])
		}
	})
}

func TestServer_InvokeAPIGatewayValidation(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "apigateway_create_api", args: map[string]any{}, want: `tool "apigateway_create_api": invalid arguments: name is required`},
		{name: "apigateway_get_route", args: map[string]any{"apiId": "api-1"}, want: `tool "apigateway_get_route": invalid arguments: routeId is required`},
		{name: "apigateway_create_integration", args: map[string]any{"apiId": "api-1"}, want: `tool "apigateway_create_integration": invalid arguments: integrationType is required`},
		{name: "apigateway_put_method", args: map[string]any{"restApiId": "r", "resourceId": "id", "httpMethod": "GET"}, want: `tool "apigateway_put_method": invalid arguments: authorizationType is required`},
		{name: "apigateway_import_rest_api", args: map[string]any{"body": "  "}, want: `tool "apigateway_import_rest_api": invalid arguments: body is required`},
		{name: "apigateway_get_invoke_url_v2_get", args: map[string]any{"apiId": "api-1"}, want: `tool "apigateway_get_invoke_url_v2_get": invalid arguments: stage is required`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _, _ := newAPIGWAdapterServer(t, false)
			res := apigwInvoke(t, srv, tc.name, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeAPIGatewayReadOnly(t *testing.T) {
	srv, _, _ := newAPIGWAdapterServer(t, true)

	res := apigwInvoke(t, srv, "apigateway_create_api", map[string]any{"name": "blocked"})
	if !res.IsError {
		t.Fatal("expected read-only tool error")
	}
	want := `tool "apigateway_create_api": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
	if got := resultText(res); got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}
}

func TestServer_InvokeAPIGatewayReadOnlyAllowsReadTools(t *testing.T) {
	srv, _, v2 := newAPIGWAdapterServer(t, true)
	v2.EXPECT().GetApis(mock.Anything, mock.Anything).Return(&apigatewayv2.GetApisOutput{}, nil)
	res := apigwInvoke(t, srv, "apigateway_get_apis", map[string]any{})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
