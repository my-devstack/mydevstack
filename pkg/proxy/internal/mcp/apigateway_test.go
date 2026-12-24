package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	apigwtypes "github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	"github.com/aws/aws-sdk-go-v2/service/apigatewayv2"
	apigwv2types "github.com/aws/aws-sdk-go-v2/service/apigatewayv2/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type apigwTestProxy struct {
	ports.ProxyService
	v1 ports.APIGatewayPort
	v2 ports.APIGatewayV2Port
}

func (p *apigwTestProxy) APIGateway() ports.APIGatewayPort     { return p.v1 }
func (p *apigwTestProxy) APIGatewayV2() ports.APIGatewayV2Port { return p.v2 }

func newAPIGWTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.APIGatewayPort, *mockports.APIGatewayV2Port) {
	t.Helper()
	v1 := mockports.NewAPIGatewayPort(t)
	v2 := mockports.NewAPIGatewayV2Port(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterAPIGateway(reg, &apigwTestProxy{v1: v1, v2: v2}))
	return reg, v1, v2
}

func TestAPIGateway_Registration(t *testing.T) {
	reg, _, _ := newAPIGWTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 53)
	byName := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	for _, name := range []string{
		"apigateway_get_apis",
		"apigateway_create_api",
		"apigateway_get_api",
		"apigateway_delete_api",
		"apigateway_get_routes",
		"apigateway_create_route",
		"apigateway_get_route",
		"apigateway_update_route",
		"apigateway_delete_route",
		"apigateway_get_integrations",
		"apigateway_create_integration",
		"apigateway_update_integration",
		"apigateway_delete_integration",
		"apigateway_get_stages",
		"apigateway_create_stage",
		"apigateway_get_stage",
		"apigateway_update_stage",
		"apigateway_delete_stage",
		"apigateway_list_authorizers",
		"apigateway_create_authorizer",
		"apigateway_get_authorizer",
		"apigateway_update_authorizer",
		"apigateway_delete_authorizer",
		"apigateway_get_invoke_url_v2_get",
		"apigateway_get_rest_apis",
		"apigateway_create_rest_api",
		"apigateway_update_rest_api",
		"apigateway_get_rest_api",
		"apigateway_delete_rest_api",
		"apigateway_import_rest_api",
		"apigateway_get_resources",
		"apigateway_create_resource",
		"apigateway_get_resource",
		"apigateway_delete_resource",
		"apigateway_put_method",
		"apigateway_get_method",
		"apigateway_delete_method",
		"apigateway_put_integration",
		"apigateway_get_integration",
		"apigateway_delete_integration_v1",
		"apigateway_create_deployment",
		"apigateway_get_deployments",
		"apigateway_delete_deployment",
		"apigateway_create_stage_v1",
		"apigateway_get_stages_v1",
		"apigateway_update_stage_v1",
		"apigateway_delete_stage_v1",
		"apigateway_list_authorizers_v1",
		"apigateway_create_authorizer_v1",
		"apigateway_get_authorizer_v1",
		"apigateway_update_authorizer_v1",
		"apigateway_delete_authorizer_v1",
		"apigateway_get_invoke_url_v1_get",
	} {
		_, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
	}
	// Read-only flags
	for _, name := range []string{
		"apigateway_get_apis",
		"apigateway_get_api",
		"apigateway_get_routes",
		"apigateway_get_stages",
		"apigateway_list_authorizers",
		"apigateway_get_invoke_url_v2_get",
		"apigateway_get_rest_apis",
		"apigateway_get_rest_api",
		"apigateway_get_resources",
		"apigateway_get_method",
		"apigateway_get_integration",
		"apigateway_get_deployments",
		"apigateway_get_stages_v1",
		"apigateway_list_authorizers_v1",
		"apigateway_get_invoke_url_v1_get",
	} {
		require.True(t, byName[name].ReadOnly, "%q must be read-only", name)
	}
	// Writes are not read-only and not destructive
	for _, name := range []string{
		"apigateway_create_api",
		"apigateway_create_route",
		"apigateway_update_route",
		"apigateway_create_integration",
		"apigateway_create_stage",
		"apigateway_create_authorizer",
		"apigateway_create_rest_api",
		"apigateway_update_rest_api",
		"apigateway_import_rest_api",
		"apigateway_create_resource",
		"apigateway_put_method",
		"apigateway_put_integration",
		"apigateway_create_deployment",
		"apigateway_create_stage_v1",
		"apigateway_update_stage_v1",
		"apigateway_create_authorizer_v1",
		"apigateway_update_authorizer_v1",
	} {
		require.False(t, byName[name].ReadOnly, "%q must not be read-only", name)
		require.False(t, byName[name].Destructive, "%q must not be destructive", name)
	}
	// Deletes are destructive
	for _, name := range []string{
		"apigateway_delete_api",
		"apigateway_delete_route",
		"apigateway_delete_integration",
		"apigateway_delete_stage",
		"apigateway_delete_authorizer",
		"apigateway_delete_rest_api",
		"apigateway_delete_resource",
		"apigateway_delete_method",
		"apigateway_delete_integration_v1",
		"apigateway_delete_deployment",
		"apigateway_delete_stage_v1",
		"apigateway_delete_authorizer_v1",
	} {
		require.True(t, byName[name].Destructive, "%q must be destructive", name)
	}
}

func TestAPIGateway_V1AndV2Routing(t *testing.T) {
	t.Run("v2 read tool hits APIGatewayV2 only", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetApis(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetApisInput) bool {
			return aws.ToString(in.MaxResults) == "2" && aws.ToString(in.NextToken) == "tok"
		})).Return(&apigatewayv2.GetApisOutput{NextToken: aws.String("tok2")}, nil)
		result, err := callTool(t, reg, "apigateway_get_apis", `{"maxResults":2,"nextToken":"tok"}`)
		require.NoError(t, err)
		require.Equal(t, "tok2", asJSONMap(t, result)["NextToken"])
	})

	t.Run("v1 read tool hits APIGateway only", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().GetRestApis(mock.Anything, mock.MatchedBy(func(in *apigateway.GetRestApisInput) bool {
			return aws.ToInt32(in.Limit) == 4 && aws.ToString(in.Position) == "pos-1"
		})).Return(&apigateway.GetRestApisOutput{
			Items:    []apigwtypes.RestApi{{Id: aws.String("rest-1"), Name: aws.String("alpha")}},
			Position: aws.String("pos-2"),
		}, nil)
		result, err := callTool(t, reg, "apigateway_get_rest_apis", `{"limit":4,"position":"pos-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Items"].([]any), 1)
		require.Equal(t, "pos-2", m["Position"])
	})

	t.Run("get stages v2 hits APIGatewayV2, get stages v1 hits APIGateway", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetStages(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetStagesInput) bool {
			return aws.ToString(in.ApiId) == "api-1"
		})).Return(&apigatewayv2.GetStagesOutput{
			Items: []apigwv2types.Stage{{StageName: aws.String("prod")}},
		}, nil)
		result, err := callTool(t, reg, "apigateway_get_stages", `{"apiId":"api-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Items"].([]any), 1)

		v1.EXPECT().GetStages(mock.Anything, mock.MatchedBy(func(in *apigateway.GetStagesInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1"
		})).Return(&apigateway.GetStagesOutput{
			Item: []apigwtypes.Stage{{StageName: aws.String("dev")}},
		}, nil)
		result, err = callTool(t, reg, "apigateway_get_stages_v1", `{"restApiId":"rest-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Item"].([]any), 1)
	})

	t.Run("create api v2 vs create rest api v1", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateApi(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateApiInput) bool {
			return aws.ToString(in.Name) == "http-api" && in.ProtocolType == apigwv2types.ProtocolTypeHttp
		})).Return(&apigatewayv2.CreateApiOutput{ApiId: aws.String("api-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_api", `{"name":"http-api"}`)
		require.NoError(t, err)
		require.Equal(t, "api-1", asJSONMap(t, result)["ApiId"])

		v1.EXPECT().CreateRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.CreateRestApiInput) bool {
			return aws.ToString(in.Name) == "rest-api" && aws.ToString(in.Description) == "desc"
		})).Return(&apigateway.CreateRestApiOutput{Id: aws.String("rest-1")}, nil)
		result, err = callTool(t, reg, "apigateway_create_rest_api", `{"name":"rest-api","description":"desc"}`)
		require.NoError(t, err)
		require.Equal(t, "rest-1", asJSONMap(t, result)["Id"])
	})

	t.Run("authorizers v2 vs v1 ports", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetAuthorizers(mock.Anything, "api-1").
			Return([]apigwv2types.Authorizer{{AuthorizerId: aws.String("auth-1")}}, nil)
		result, err := callTool(t, reg, "apigateway_list_authorizers", `{"apiId":"api-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["items"].([]any), 1)

		v1.EXPECT().GetAuthorizers(mock.Anything, "rest-1").
			Return([]apigwtypes.Authorizer{{Id: aws.String("auth-v1")}}, nil)
		result, err = callTool(t, reg, "apigateway_list_authorizers_v1", `{"restApiId":"rest-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["items"].([]any), 1)
	})

	t.Run("invoke url v2 uses protocol default, v1 uses APIGateway", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetInvokeUrl(mock.Anything, "api-1", "prod", "HTTP").Return("https://api-1.execute-api.us-east-1.amazonaws.com/prod", nil)
		result, err := callTool(t, reg, "apigateway_get_invoke_url_v2_get", `{"apiId":"api-1","stage":"prod"}`)
		require.NoError(t, err)
		require.Equal(t, "https://api-1.execute-api.us-east-1.amazonaws.com/prod", asJSONMap(t, result)["invokeUrl"])

		v1.EXPECT().GetInvokeUrl(mock.Anything, "rest-1", "dev").Return("https://rest-1.execute-api.us-east-1.amazonaws.com/dev", nil)
		result, err = callTool(t, reg, "apigateway_get_invoke_url_v1_get", `{"restApiId":"rest-1","stage":"dev"}`)
		require.NoError(t, err)
		require.Equal(t, "https://rest-1.execute-api.us-east-1.amazonaws.com/dev", asJSONMap(t, result)["invokeUrl"])
	})

	t.Run("delete integration v2 vs v1 ports", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().DeleteIntegration(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.DeleteIntegrationInput) bool {
			return aws.ToString(in.ApiId) == "api-1" && aws.ToString(in.IntegrationId) == "int-1"
		})).Return((*apigatewayv2.DeleteIntegrationOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_integration", `{"apiId":"api-1","integrationId":"int-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "int-1", m["integrationId"])

		v1.EXPECT().DeleteIntegration(mock.Anything, mock.MatchedBy(func(in *apigateway.DeleteIntegrationInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.ResourceId) == "res-1" && aws.ToString(in.HttpMethod) == "GET"
		})).Return((*apigateway.DeleteIntegrationOutput)(nil), nil)
		result, err = callTool(t, reg, "apigateway_delete_integration_v1",
			`{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET"}`)
		require.NoError(t, err)
		m = asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "GET", m["httpMethod"])
	})
}

func TestAPIGateway_PreservesUserMapKeys(t *testing.T) {
	t.Run("v1 create rest api keeps lowercase tag keys", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().CreateRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.CreateRestApiInput) bool {
			return aws.ToString(in.Name) == "rest-1" &&
				len(in.Tags) == 2 &&
				in.Tags["env"] == "dev" &&
				in.Tags["team"] == "core"
		})).Return(&apigateway.CreateRestApiOutput{Id: aws.String("rest-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_rest_api",
			`{"name":"rest-1","tags":{"env":"dev","team":"core"}}`)
		require.NoError(t, err)
		require.Equal(t, "rest-1", asJSONMap(t, result)["Id"])
	})

	t.Run("v2 create stage keeps stage variables tags and route settings", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateStage(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateStageInput) bool {
			route, ok := in.RouteSettings["$default"]
			return ok &&
				aws.ToString(in.ApiId) == "api-1" &&
				aws.ToString(in.StageName) == "prod" &&
				in.StageVariables["env"] == "prod" &&
				in.Tags["owner"] == "team" &&
				aws.ToInt32(route.ThrottlingBurstLimit) == 7
		})).Return(&apigatewayv2.CreateStageOutput{StageName: aws.String("prod")}, nil)
		result, err := callTool(t, reg, "apigateway_create_stage",
			`{"apiId":"api-1","stageName":"prod","stageVariables":{"env":"prod"},"tags":{"owner":"team"},"routeSettings":{"$default":{"throttlingBurstLimit":7}}}`)
		require.NoError(t, err)
		require.Equal(t, "prod", asJSONMap(t, result)["StageName"])
	})

	t.Run("v2 create integration keeps request parameter and template keys", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateIntegration(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateIntegrationInput) bool {
			return aws.ToString(in.ApiId) == "api-1" &&
				in.IntegrationType == apigwv2types.IntegrationTypeMock &&
				in.RequestParameters["integration.request.header.x-env"] == "'dev'" &&
				in.RequestTemplates["application/json"] == "{}"
		})).Return(&apigatewayv2.CreateIntegrationOutput{IntegrationId: aws.String("int-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_integration",
			`{"apiId":"api-1","integrationType":"MOCK","requestParameters":{"integration.request.header.x-env":"'dev'"},"requestTemplates":{"application/json":"{}"}}`)
		require.NoError(t, err)
		require.Equal(t, "int-1", asJSONMap(t, result)["IntegrationId"])
	})

	t.Run("v1 put integration keeps request parameter and template keys", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().PutIntegration(mock.Anything, mock.MatchedBy(func(in *apigateway.PutIntegrationInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" &&
				aws.ToString(in.ResourceId) == "res-1" &&
				aws.ToString(in.HttpMethod) == "GET" &&
				in.Type == apigwtypes.IntegrationTypeMock &&
				in.RequestParameters["integration.request.header.x-env"] == "'dev'" &&
				in.RequestTemplates["application/json"] == "{}"
		})).Return(&apigateway.PutIntegrationOutput{Type: apigwtypes.IntegrationTypeMock}, nil)
		result, err := callTool(t, reg, "apigateway_put_integration",
			`{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET","type":"MOCK","requestParameters":{"integration.request.header.x-env":"'dev'"},"requestTemplates":{"application/json":"{}"}}`)
		require.NoError(t, err)
		require.Equal(t, "MOCK", asJSONMap(t, result)["Type"])
	})

	t.Run("v1 put method keeps request model keys", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().PutMethod(mock.Anything, mock.MatchedBy(func(in *apigateway.PutMethodInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" &&
				aws.ToString(in.ResourceId) == "res-1" &&
				aws.ToString(in.HttpMethod) == "GET" &&
				in.RequestModels["application/json"] == "Empty"
		})).Return(&apigateway.PutMethodOutput{HttpMethod: aws.String("GET")}, nil)
		result, err := callTool(t, reg, "apigateway_put_method",
			`{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET","authorizationType":"NONE","requestModels":{"application/json":"Empty"}}`)
		require.NoError(t, err)
		require.Equal(t, "GET", asJSONMap(t, result)["HttpMethod"])
	})
}

func TestAPIGateway_ReadTools(t *testing.T) {
	t.Run("get apis pagination passthrough", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetApis(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetApisInput) bool {
			return aws.ToString(in.MaxResults) == "25" && aws.ToString(in.NextToken) == "tok-1"
		})).Return(&apigatewayv2.GetApisOutput{
			Items:     []apigwv2types.Api{{ApiId: aws.String("api-1"), Name: aws.String("alpha")}},
			NextToken: aws.String("tok-2"),
		}, nil)
		result, err := callTool(t, reg, "apigateway_get_apis", `{"maxResults":25,"nextToken":"tok-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Items"].([]any), 1)
		require.Equal(t, "tok-2", m["NextToken"])
	})

	t.Run("get api validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_api", `{}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "apiId is required")
	})

	t.Run("get api success", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetApi(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetApiInput) bool {
			return aws.ToString(in.ApiId) == "api-1"
		})).Return(&apigatewayv2.GetApiOutput{ApiId: aws.String("api-1"), Name: aws.String("alpha")}, nil)
		result, err := callTool(t, reg, "apigateway_get_api", `{"apiId":"api-1"}`)
		require.NoError(t, err)
		require.Equal(t, "alpha", asJSONMap(t, result)["Name"])
	})

	t.Run("get routes validates apiId and returns routes", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_routes", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "apiId is required")

		v2.EXPECT().GetRoutes(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.GetRoutesInput) bool {
			return aws.ToString(in.ApiId) == "api-1"
		})).Return(&apigatewayv2.GetRoutesOutput{
			Items: []apigwv2types.Route{{RouteId: aws.String("r-1"), RouteKey: aws.String("GET /orders")}},
		}, nil)
		result, err := callTool(t, reg, "apigateway_get_routes", `{"apiId":"api-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Items"].([]any), 1)
	})

	t.Run("get route requires routeId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_route", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "routeId is required")
	})

	t.Run("get integrations requires apiId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_integrations", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "apiId is required")
	})

	t.Run("get stage requires stageName", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_stage", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stageName is required")
	})

	t.Run("get rest api requires restApiId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_rest_api", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "restApiId is required")
	})

	t.Run("get resources requires restApiId and returns items", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_resources", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "restApiId is required")

		v1.EXPECT().GetResources(mock.Anything, mock.MatchedBy(func(in *apigateway.GetResourcesInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1"
		})).Return(&apigateway.GetResourcesOutput{
			Items: []apigwtypes.Resource{{Id: aws.String("res-1"), Path: aws.String("/")}},
		}, nil)
		result, err := callTool(t, reg, "apigateway_get_resources", `{"restApiId":"rest-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Items"].([]any), 1)
	})

	t.Run("get method requires id fields", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_method", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "resourceId is required")
		_, err = callTool(t, reg, "apigateway_get_method", `{"restApiId":"rest-1","resourceId":"res-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "httpMethod is required")
	})

	t.Run("get method success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().GetMethod(mock.Anything, mock.MatchedBy(func(in *apigateway.GetMethodInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.ResourceId) == "res-1" && aws.ToString(in.HttpMethod) == "GET"
		})).Return(&apigateway.GetMethodOutput{HttpMethod: aws.String("GET")}, nil)
		result, err := callTool(t, reg, "apigateway_get_method", `{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET"}`)
		require.NoError(t, err)
		require.Equal(t, "GET", asJSONMap(t, result)["HttpMethod"])
	})

	t.Run("get deployments requires restApiId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_deployments", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "restApiId is required")
	})

	t.Run("get deployments success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().GetDeployments(mock.Anything, mock.MatchedBy(func(in *apigateway.GetDeploymentsInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1"
		})).Return(&apigateway.GetDeploymentsOutput{
			Items: []apigwtypes.Deployment{{Id: aws.String("dep-1")}},
		}, nil)
		result, err := callTool(t, reg, "apigateway_get_deployments", `{"restApiId":"rest-1"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Items"].([]any), 1)
	})

	t.Run("get authorizer validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_authorizer", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "authorizerId is required")
		_, err = callTool(t, reg, "apigateway_get_authorizer_v1", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "authorizerId is required")
	})

	t.Run("upstream errors mapped on v1 and v2 reads", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetApis(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "TooManyRequestsException", message: "slow down"})
		_, err := callTool(t, reg, "apigateway_get_apis", "{}")
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "TooManyRequestsException")
		require.Contains(t, ErrorText(err), "slow down")

		v1.EXPECT().GetRestApis(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "NotFoundException", message: "gone"})
		_, err = callTool(t, reg, "apigateway_get_rest_apis", "{}")
		toolErr = nil
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "NotFoundException")
	})

	t.Run("non-api execution error mapped", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().GetApis(mock.Anything, mock.Anything).Return(nil, errors.New("connection reset"))
		_, err := callTool(t, reg, "apigateway_get_apis", "{}")
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindExecution, toolErr.Kind)
		require.Contains(t, ErrorText(err), "connection reset")
	})
}

func TestAPIGateway_WriteTools(t *testing.T) {
	t.Run("create api validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_api", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
	})

	t.Run("create api keeps explicit protocol type", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateApi(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateApiInput) bool {
			return aws.ToString(in.Name) == "ws-api" && in.ProtocolType == apigwv2types.ProtocolTypeWebsocket
		})).Return(&apigatewayv2.CreateApiOutput{ApiId: aws.String("api-ws")}, nil)
		result, err := callTool(t, reg, "apigateway_create_api", `{"name":"ws-api","protocolType":"WEBSOCKET"}`)
		require.NoError(t, err)
		require.Equal(t, "api-ws", asJSONMap(t, result)["ApiId"])
	})

	t.Run("create route validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_route", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "apiId is required")
		_, err = callTool(t, reg, "apigateway_create_route", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "routeKey is required")
	})

	t.Run("create route clears routeId and passes fields", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateRoute(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateRouteInput) bool {
			return aws.ToString(in.ApiId) == "api-1" &&
				aws.ToString(in.RouteKey) == "GET /orders" &&
				aws.ToString(in.Target) == "integrations/int-1"
		})).Return(&apigatewayv2.CreateRouteOutput{RouteId: aws.String("r-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_route",
			`{"apiId":"api-1","routeId":"ignored","routeKey":"GET /orders","target":"integrations/int-1"}`)
		require.NoError(t, err)
		require.Equal(t, "r-1", asJSONMap(t, result)["RouteId"])
	})

	t.Run("update route requires routeId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_route", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "routeId is required")
	})

	t.Run("delete route returns deleted marker when no output", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().DeleteRoute(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.DeleteRouteInput) bool {
			return aws.ToString(in.ApiId) == "api-1" && aws.ToString(in.RouteId) == "r-1"
		})).Return((*apigatewayv2.DeleteRouteOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_route", `{"apiId":"api-1","routeId":"r-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "r-1", m["routeId"])
	})

	t.Run("create integration validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_integration", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "integrationType is required")
	})

	t.Run("create integration success", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateIntegration(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateIntegrationInput) bool {
			return aws.ToString(in.ApiId) == "api-1" &&
				in.IntegrationType == apigwv2types.IntegrationTypeAwsProxy &&
				aws.ToString(in.IntegrationUri) == "arn:aws:lambda:us-east-1:000000000000:function:fn" &&
				aws.ToInt32(in.TimeoutInMillis) == 30000
		})).Return(&apigatewayv2.CreateIntegrationOutput{IntegrationId: aws.String("int-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_integration",
			`{"apiId":"api-1","integrationType":"AWS_PROXY","integrationUri":"arn:aws:lambda:us-east-1:000000000000:function:fn","timeoutInMillis":30000}`)
		require.NoError(t, err)
		require.Equal(t, "int-1", asJSONMap(t, result)["IntegrationId"])
	})

	t.Run("update integration requires integrationId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_integration", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "integrationId is required")
	})

	t.Run("create stage validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_stage", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stageName is required")
	})

	t.Run("create stage success", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateStage(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.CreateStageInput) bool {
			return aws.ToString(in.ApiId) == "api-1" && aws.ToString(in.StageName) == "prod" && aws.ToBool(in.AutoDeploy)
		})).Return(&apigatewayv2.CreateStageOutput{StageName: aws.String("prod")}, nil)
		result, err := callTool(t, reg, "apigateway_create_stage", `{"apiId":"api-1","stageName":"prod","autoDeploy":true}`)
		require.NoError(t, err)
		require.Equal(t, "prod", asJSONMap(t, result)["StageName"])
	})

	t.Run("update and delete stage validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_stage", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stageName is required")
		_, err = callTool(t, reg, "apigateway_delete_stage", `{"stageName":"prod"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "apiId is required")
	})

	t.Run("delete stage returns deleted marker", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().DeleteStage(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.DeleteStageInput) bool {
			return aws.ToString(in.ApiId) == "api-1" && aws.ToString(in.StageName) == "prod"
		})).Return((*apigatewayv2.DeleteStageOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_stage", `{"apiId":"api-1","stageName":"prod"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "prod", m["stageName"])
	})

	t.Run("delete api returns deleted marker", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().DeleteApi(mock.Anything, mock.MatchedBy(func(in *apigatewayv2.DeleteApiInput) bool {
			return aws.ToString(in.ApiId) == "api-1"
		})).Return((*apigatewayv2.DeleteApiOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_api", `{"apiId":"api-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "api-1", m["apiId"])
	})

	t.Run("create authorizer v2 validation and defaults", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_authorizer", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
		_, err = callTool(t, reg, "apigateway_create_authorizer", `{"apiId":"api-1","name":"jwt-auth"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "authorizerType is required")

		v2.EXPECT().CreateAuthorizer(mock.Anything, "api-1", mock.MatchedBy(func(in *apigatewayv2.CreateAuthorizerInput) bool {
			return aws.ToString(in.Name) == "jwt-auth" &&
				in.AuthorizerType == apigwv2types.AuthorizerTypeJwt &&
				len(in.IdentitySource) == 1 &&
				in.IdentitySource[0] == "$request.header.Authorization"
		})).Return(&apigwv2types.Authorizer{AuthorizerId: aws.String("auth-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_authorizer",
			`{"apiId":"api-1","name":"jwt-auth","authorizerType":"JWT"}`)
		require.NoError(t, err)
		require.Equal(t, "auth-1", asJSONMap(t, result)["AuthorizerId"])
	})

	t.Run("delete authorizer tools return deleted marker", func(t *testing.T) {
		reg, v1, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().DeleteAuthorizer(mock.Anything, "api-1", "auth-1").Return(nil)
		result, err := callTool(t, reg, "apigateway_delete_authorizer", `{"apiId":"api-1","authorizerId":"auth-1"}`)
		require.NoError(t, err)
		require.Equal(t, true, asJSONMap(t, result)["deleted"])

		v1.EXPECT().DeleteAuthorizer(mock.Anything, "rest-1", "auth-v1").Return(nil)
		result, err = callTool(t, reg, "apigateway_delete_authorizer_v1", `{"restApiId":"rest-1","authorizerId":"auth-v1"}`)
		require.NoError(t, err)
		require.Equal(t, true, asJSONMap(t, result)["deleted"])
	})

	t.Run("create rest api validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_rest_api", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
	})

	t.Run("update rest api validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_rest_api", `{"name":"x"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "restApiId is required")
		_, err = callTool(t, reg, "apigateway_update_rest_api", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "patchOperations or name/description is required")
	})

	t.Run("update rest api maps name to patch operation", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().UpdateRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.UpdateRestApiInput) bool {
			if aws.ToString(in.RestApiId) != "rest-1" || len(in.PatchOperations) != 2 {
				return false
			}
			first := in.PatchOperations[0]
			second := in.PatchOperations[1]
			return first.Op == apigwtypes.OpReplace && aws.ToString(first.Path) == "/name" && aws.ToString(first.Value) == "renamed" &&
				second.Op == apigwtypes.OpReplace && aws.ToString(second.Path) == "/description" && aws.ToString(second.Value) == "new desc"
		})).Return(&apigateway.UpdateRestApiOutput{Name: aws.String("renamed")}, nil)
		result, err := callTool(t, reg, "apigateway_update_rest_api",
			`{"restApiId":"rest-1","name":"renamed","description":"new desc"}`)
		require.NoError(t, err)
		require.Equal(t, "renamed", asJSONMap(t, result)["Name"])
	})

	t.Run("delete rest api returns deleted marker", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().DeleteRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.DeleteRestApiInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1"
		})).Return((*apigateway.DeleteRestApiOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_rest_api", `{"restApiId":"rest-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "rest-1", m["restApiId"])
	})

	t.Run("import rest api validation and raw body", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_import_rest_api", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "body is required")

		v1.EXPECT().ImportRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.ImportRestApiInput) bool {
			return string(in.Body) == `{"swagger":"2.0"}` && in.FailOnWarnings && in.Parameters["mode"] == "overwrite"
		})).Return(&apigateway.ImportRestApiOutput{Id: aws.String("rest-1")}, nil)
		result, err := callTool(t, reg, "apigateway_import_rest_api",
			`{"body":"{\"swagger\":\"2.0\"}","failOnWarnings":true,"parameters":{"mode":"overwrite"}}`)
		require.NoError(t, err)
		require.Equal(t, "rest-1", asJSONMap(t, result)["Id"])
	})

	t.Run("import rest api decodes base64 body", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().ImportRestApi(mock.Anything, mock.MatchedBy(func(in *apigateway.ImportRestApiInput) bool {
			return string(in.Body) == `{"a":1}`
		})).Return(&apigateway.ImportRestApiOutput{Id: aws.String("rest-2")}, nil)
		result, err := callTool(t, reg, "apigateway_import_rest_api", `{"body":"eyJhIjoxfQ=="}`)
		require.NoError(t, err)
		require.Equal(t, "rest-2", asJSONMap(t, result)["Id"])
	})

	t.Run("create resource validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_resource", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "parentId is required")
		_, err = callTool(t, reg, "apigateway_create_resource", `{"restApiId":"rest-1","parentId":"res-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "pathPart is required")
	})

	t.Run("create resource success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().CreateResource(mock.Anything, mock.MatchedBy(func(in *apigateway.CreateResourceInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.ParentId) == "res-1" && aws.ToString(in.PathPart) == "orders"
		})).Return(&apigateway.CreateResourceOutput{Id: aws.String("res-2")}, nil)
		result, err := callTool(t, reg, "apigateway_create_resource",
			`{"restApiId":"rest-1","parentId":"res-1","pathPart":"orders"}`)
		require.NoError(t, err)
		require.Equal(t, "res-2", asJSONMap(t, result)["Id"])
	})

	t.Run("delete resource validation and delete marker", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_delete_resource", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "resourceId is required")

		v1.EXPECT().DeleteResource(mock.Anything, mock.MatchedBy(func(in *apigateway.DeleteResourceInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.ResourceId) == "res-1"
		})).Return((*apigateway.DeleteResourceOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_resource", `{"restApiId":"rest-1","resourceId":"res-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "res-1", m["resourceId"])
	})

	t.Run("put method validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_put_method", `{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "authorizationType is required")
	})

	t.Run("put method success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().PutMethod(mock.Anything, mock.MatchedBy(func(in *apigateway.PutMethodInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" &&
				aws.ToString(in.ResourceId) == "res-1" &&
				aws.ToString(in.HttpMethod) == "GET" &&
				aws.ToString(in.AuthorizationType) == "NONE"
		})).Return(&apigateway.PutMethodOutput{HttpMethod: aws.String("GET")}, nil)
		result, err := callTool(t, reg, "apigateway_put_method",
			`{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET","authorizationType":"NONE"}`)
		require.NoError(t, err)
		require.Equal(t, "GET", asJSONMap(t, result)["HttpMethod"])
	})

	t.Run("delete method validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_delete_method", `{"restApiId":"rest-1","resourceId":"res-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "httpMethod is required")
	})

	t.Run("put integration validation and success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_put_integration",
			`{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "type is required")

		v1.EXPECT().PutIntegration(mock.Anything, mock.MatchedBy(func(in *apigateway.PutIntegrationInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" &&
				aws.ToString(in.ResourceId) == "res-1" &&
				aws.ToString(in.HttpMethod) == "GET" &&
				in.Type == apigwtypes.IntegrationTypeMock &&
				aws.ToString(in.Uri) == "arn:aws:apigateway:us-east-1:lambda:path/functions"
		})).Return(&apigateway.PutIntegrationOutput{Type: apigwtypes.IntegrationTypeMock}, nil)
		result, err := callTool(t, reg, "apigateway_put_integration",
			`{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET","type":"MOCK","uri":"arn:aws:apigateway:us-east-1:lambda:path/functions"}`)
		require.NoError(t, err)
		require.Equal(t, "MOCK", asJSONMap(t, result)["Type"])
	})

	t.Run("get integration requires fields", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_get_integration", `{"restApiId":"rest-1","resourceId":"res-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "httpMethod is required")
	})

	t.Run("delete integration v1 requires fields", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_delete_integration_v1", `{"restApiId":"rest-1","resourceId":"res-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "httpMethod is required")
	})

	t.Run("create deployment validation and success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_deployment", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "restApiId is required")

		v1.EXPECT().CreateDeployment(mock.Anything, mock.MatchedBy(func(in *apigateway.CreateDeploymentInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.Description) == "v1"
		})).Return(&apigateway.CreateDeploymentOutput{Id: aws.String("dep-1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_deployment", `{"restApiId":"rest-1","description":"v1"}`)
		require.NoError(t, err)
		require.Equal(t, "dep-1", asJSONMap(t, result)["Id"])
	})

	t.Run("delete deployment validation and success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_delete_deployment", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "deploymentId is required")

		v1.EXPECT().DeleteDeployment(mock.Anything, mock.MatchedBy(func(in *apigateway.DeleteDeploymentInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.DeploymentId) == "dep-1"
		})).Return((*apigateway.DeleteDeploymentOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_deployment", `{"restApiId":"rest-1","deploymentId":"dep-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "dep-1", m["deploymentId"])
	})

	t.Run("create stage v1 validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_stage_v1", `{"restApiId":"rest-1","stageName":"prod"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "deploymentId is required")
	})

	t.Run("create stage v1 success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().CreateStage(mock.Anything, mock.MatchedBy(func(in *apigateway.CreateStageInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" &&
				aws.ToString(in.StageName) == "prod" &&
				aws.ToString(in.DeploymentId) == "dep-1"
		})).Return(&apigateway.CreateStageOutput{StageName: aws.String("prod")}, nil)
		result, err := callTool(t, reg, "apigateway_create_stage_v1",
			`{"restApiId":"rest-1","stageName":"prod","deploymentId":"dep-1"}`)
		require.NoError(t, err)
		require.Equal(t, "prod", asJSONMap(t, result)["StageName"])
	})

	t.Run("update stage v1 requires an updatable field", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_stage_v1", `{"restApiId":"rest-1","stageName":"prod"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "patchOperations or updatable stage fields required")
	})

	t.Run("update stage v1 maps description to patch operation", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().UpdateStage(mock.Anything, mock.MatchedBy(func(in *apigateway.UpdateStageInput) bool {
			if aws.ToString(in.RestApiId) != "rest-1" || aws.ToString(in.StageName) != "prod" || len(in.PatchOperations) != 2 {
				return false
			}
			return aws.ToString(in.PatchOperations[0].Path) == "/description" &&
				aws.ToString(in.PatchOperations[1].Path) == "/tracingEnabled" &&
				aws.ToString(in.PatchOperations[1].Value) == "true"
		})).Return(&apigateway.UpdateStageOutput{StageName: aws.String("prod")}, nil)
		result, err := callTool(t, reg, "apigateway_update_stage_v1",
			`{"restApiId":"rest-1","stageName":"prod","description":"new","tracingEnabled":true}`)
		require.NoError(t, err)
		require.Equal(t, "prod", asJSONMap(t, result)["StageName"])
	})

	t.Run("delete stage v1 returns deleted marker", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().DeleteStage(mock.Anything, mock.MatchedBy(func(in *apigateway.DeleteStageInput) bool {
			return aws.ToString(in.RestApiId) == "rest-1" && aws.ToString(in.StageName) == "prod"
		})).Return((*apigateway.DeleteStageOutput)(nil), nil)
		result, err := callTool(t, reg, "apigateway_delete_stage_v1", `{"restApiId":"rest-1","stageName":"prod"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "prod", m["stageName"])
	})

	t.Run("create authorizer v1 validation", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_create_authorizer_v1", `{"restApiId":"rest-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
		_, err = callTool(t, reg, "apigateway_create_authorizer_v1", `{"restApiId":"rest-1","name":"cognito"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "type is required")
	})

	t.Run("create authorizer v1 success", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().CreateAuthorizer(mock.Anything, "rest-1", mock.MatchedBy(func(in *apigateway.CreateAuthorizerInput) bool {
			return aws.ToString(in.Name) == "cognito" && in.Type == apigwtypes.AuthorizerTypeToken
		})).Return(&apigwtypes.Authorizer{Id: aws.String("auth-v1")}, nil)
		result, err := callTool(t, reg, "apigateway_create_authorizer_v1",
			`{"restApiId":"rest-1","name":"cognito","type":"TOKEN"}`)
		require.NoError(t, err)
		require.Equal(t, "auth-v1", asJSONMap(t, result)["Id"])
	})

	t.Run("update authorizer v1 requires updatable field", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_authorizer_v1", `{"restApiId":"rest-1","authorizerId":"auth-v1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "patchOperations or updatable authorizer fields required")
	})

	t.Run("update authorizer v1 maps name to patch operation", func(t *testing.T) {
		reg, v1, _ := newAPIGWTestRegistry(t, false)
		v1.EXPECT().UpdateAuthorizer(mock.Anything, "rest-1", "auth-v1", mock.MatchedBy(func(in *apigateway.UpdateAuthorizerInput) bool {
			if aws.ToString(in.RestApiId) != "rest-1" || aws.ToString(in.AuthorizerId) != "auth-v1" || len(in.PatchOperations) != 1 {
				return false
			}
			op := in.PatchOperations[0]
			return op.Op == apigwtypes.OpReplace && aws.ToString(op.Path) == "/name" && aws.ToString(op.Value) == "renamed"
		})).Return(&apigwtypes.Authorizer{Id: aws.String("auth-v1")}, nil)
		result, err := callTool(t, reg, "apigateway_update_authorizer_v1",
			`{"restApiId":"rest-1","authorizerId":"auth-v1","name":"renamed"}`)
		require.NoError(t, err)
		require.Equal(t, "auth-v1", asJSONMap(t, result)["Id"])
	})

	t.Run("update authorizer v2 requires authorizerId", func(t *testing.T) {
		reg, _, _ := newAPIGWTestRegistry(t, false)
		_, err := callTool(t, reg, "apigateway_update_authorizer", `{"apiId":"api-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "authorizerId is required")
	})

	t.Run("upstream errors mapped on writes", func(t *testing.T) {
		reg, _, v2 := newAPIGWTestRegistry(t, false)
		v2.EXPECT().CreateApi(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "BadRequestException", message: "bad protocol"})
		_, err := callTool(t, reg, "apigateway_create_api", `{"name":"alpha"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "BadRequestException")

		regV1, portV1, _ := newAPIGWTestRegistry(t, false)
		portV1.EXPECT().DeleteRestApi(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"})
		_, err = callTool(t, regV1, "apigateway_delete_rest_api", `{"restApiId":"rest-1"}`)
		toolErr = nil
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})
}

func TestAPIGateway_ReadOnlyMode(t *testing.T) {
	reg, v1, v2 := newAPIGWTestRegistry(t, true)
	require.True(t, reg.ReadOnly())

	writes := []struct {
		tool string
		args string
	}{
		{"apigateway_create_api", `{"name":"alpha"}`},
		{"apigateway_create_route", `{"apiId":"api-1","routeKey":"GET /orders"}`},
		{"apigateway_delete_api", `{"apiId":"api-1"}`},
		{"apigateway_create_integration", `{"apiId":"api-1","integrationType":"AWS_PROXY"}`},
		{"apigateway_create_stage", `{"apiId":"api-1","stageName":"prod"}`},
		{"apigateway_create_authorizer", `{"apiId":"api-1","name":"a","authorizerType":"JWT"}`},
		{"apigateway_create_rest_api", `{"name":"alpha"}`},
		{"apigateway_update_rest_api", `{"restApiId":"rest-1","name":"x"}`},
		{"apigateway_delete_rest_api", `{"restApiId":"rest-1"}`},
		{"apigateway_import_rest_api", `{"body":"{}"}`},
		{"apigateway_put_method", `{"restApiId":"rest-1","resourceId":"res-1","httpMethod":"GET","authorizationType":"NONE"}`},
		{"apigateway_create_deployment", `{"restApiId":"rest-1"}`},
	}
	for _, tc := range writes {
		t.Run(tc.tool, func(t *testing.T) {
			_, err := callTool(t, reg, tc.tool, tc.args)
			require.Error(t, err)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindReadOnly, toolErr.Kind)
			require.True(t, errors.Is(err, ErrReadOnlyMode))
		})
	}

	// Read tools stay available in read-only mode.
	v2.EXPECT().GetApis(mock.Anything, mock.Anything).Return(&apigatewayv2.GetApisOutput{}, nil)
	result, err := callTool(t, reg, "apigateway_get_apis", "{}")
	require.NoError(t, err)
	require.NotNil(t, result)

	v1.EXPECT().GetRestApis(mock.Anything, mock.Anything).Return(&apigateway.GetRestApisOutput{}, nil)
	result, err = callTool(t, reg, "apigateway_get_rest_apis", "{}")
	require.NoError(t, err)
	require.NotNil(t, result)
}
