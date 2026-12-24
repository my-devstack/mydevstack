package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	apigwtypes "github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	"github.com/aws/aws-sdk-go-v2/service/apigatewayv2"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const apiGatewayServicePrefix = "apigateway"

// APIGatewayService exposes API Gateway REST (v1) and HTTP/WebSocket (v2)
// operations as MCP tools. V1 operations call ports.ProxyService.APIGateway and
// V2 operations call ports.ProxyService.APIGatewayV2.
type APIGatewayService struct {
	proxy ports.ProxyService
}

// NewAPIGatewayService creates the API Gateway MCP service.
func NewAPIGatewayService(proxy ports.ProxyService) *APIGatewayService {
	return &APIGatewayService{proxy: proxy}
}

// RegisterAPIGateway registers all API Gateway operation tools into reg.
func RegisterAPIGateway(reg *Registry, proxy ports.ProxyService) error {
	return NewAPIGatewayService(proxy).Register(reg)
}

// Register adds the 53 API Gateway tools to reg.
func (s *APIGatewayService) Register(reg *Registry) error {
	specs := []ToolSpec{
		// HTTP API v2 (apis)
		{OperationID: "getApis", ReadOnly: true, Description: "List API Gateway v2 HTTP/WebSocket APIs with pagination.", Handler: s.getApis},
		{OperationID: "createApi", Description: "Create an API Gateway v2 HTTP or WebSocket API.", Handler: s.createApi},
		{OperationID: "getApi", ReadOnly: true, Description: "Get an API Gateway v2 API by ID.", Handler: s.getApi},
		{OperationID: "deleteApi", Destructive: true, Description: "Delete an API Gateway v2 API by ID.", Handler: s.deleteApi},
		{OperationID: "getRoutes", ReadOnly: true, Description: "List routes for an API Gateway v2 API.", Handler: s.getRoutes},
		{OperationID: "createRoute", Description: "Create a route on an API Gateway v2 API.", Handler: s.createRoute},
		{OperationID: "getRoute", ReadOnly: true, Description: "Get a route on an API Gateway v2 API.", Handler: s.getRoute},
		{OperationID: "updateRoute", Description: "Update a route on an API Gateway v2 API.", Handler: s.updateRoute},
		{OperationID: "deleteRoute", Destructive: true, Description: "Delete a route from an API Gateway v2 API.", Handler: s.deleteRoute},
		{OperationID: "getIntegrations", ReadOnly: true, Description: "List integrations for an API Gateway v2 API.", Handler: s.getIntegrations},
		{OperationID: "createIntegration", Description: "Create an integration on an API Gateway v2 API.", Handler: s.createIntegration},
		{OperationID: "updateIntegration", Description: "Update an integration on an API Gateway v2 API.", Handler: s.updateIntegration},
		{OperationID: "deleteIntegration", Destructive: true, Description: "Delete an integration from an API Gateway v2 API.", Handler: s.deleteIntegration},
		{OperationID: "getStages", ReadOnly: true, Description: "List stages for an API Gateway v2 API.", Handler: s.getStages},
		{OperationID: "createStage", Description: "Create a stage on an API Gateway v2 API.", Handler: s.createStage},
		{OperationID: "getStage", ReadOnly: true, Description: "Get a stage on an API Gateway v2 API.", Handler: s.getStage},
		{OperationID: "updateStage", Description: "Update a stage on an API Gateway v2 API.", Handler: s.updateStage},
		{OperationID: "deleteStage", Destructive: true, Description: "Delete a stage from an API Gateway v2 API.", Handler: s.deleteStage},
		{OperationID: "ListAuthorizers", ReadOnly: true, Description: "List authorizers for an API Gateway v2 API.", Handler: s.listAuthorizersV2},
		{OperationID: "CreateAuthorizer", Description: "Create an authorizer on an API Gateway v2 API.", Handler: s.createAuthorizerV2},
		{OperationID: "GetAuthorizer", ReadOnly: true, Description: "Get an authorizer on an API Gateway v2 API.", Handler: s.getAuthorizerV2},
		{OperationID: "UpdateAuthorizer", Description: "Update an authorizer on an API Gateway v2 API.", Handler: s.updateAuthorizerV2},
		{OperationID: "DeleteAuthorizer", Destructive: true, Description: "Delete an authorizer from an API Gateway v2 API.", Handler: s.deleteAuthorizerV2},
		{OperationID: "getInvokeUrlV2GET", ReadOnly: true, Description: "Build the invoke URL for an API Gateway v2 API stage.", Handler: s.getInvokeURLV2},
		// REST API v1 (rest-apis)
		{OperationID: "getRestApis", ReadOnly: true, Description: "List API Gateway REST APIs with optional limit and position.", Handler: s.getRestApis},
		{OperationID: "createRestApi", Description: "Create an API Gateway REST API.", Handler: s.createRestApi},
		{OperationID: "updateRestApi", Description: "Update an API Gateway REST API name/description or patch operations.", Handler: s.updateRestApi},
		{OperationID: "getRestApi", ReadOnly: true, Description: "Get an API Gateway REST API by ID.", Handler: s.getRestApi},
		{OperationID: "deleteRestApi", Destructive: true, Description: "Delete an API Gateway REST API by ID.", Handler: s.deleteRestApi},
		{OperationID: "importRestApi", Description: "Import a REST API from an OpenAPI definition body.", Handler: s.importRestApi},
		{OperationID: "getResources", ReadOnly: true, Description: "List resources for an API Gateway REST API.", Handler: s.getResources},
		{OperationID: "createResource", Description: "Create a resource under an API Gateway REST API parent resource.", Handler: s.createResource},
		{OperationID: "getResource", ReadOnly: true, Description: "Get a resource on an API Gateway REST API.", Handler: s.getResource},
		{OperationID: "deleteResource", Destructive: true, Description: "Delete a resource from an API Gateway REST API.", Handler: s.deleteResource},
		{OperationID: "putMethod", Description: "Create or replace a method on a REST API resource.", Handler: s.putMethod},
		{OperationID: "getMethod", ReadOnly: true, Description: "Get a method on a REST API resource.", Handler: s.getMethod},
		{OperationID: "deleteMethod", Destructive: true, Description: "Delete a method from a REST API resource.", Handler: s.deleteMethod},
		{OperationID: "putIntegration", Description: "Create or replace an integration on a REST API method.", Handler: s.putIntegration},
		{OperationID: "getIntegration", ReadOnly: true, Description: "Get an integration on a REST API method.", Handler: s.getIntegration},
		{OperationID: "deleteIntegrationV1", Destructive: true, Description: "Delete an integration from a REST API method.", Handler: s.deleteIntegrationV1},
		{OperationID: "createDeployment", Description: "Create a deployment for an API Gateway REST API.", Handler: s.createDeployment},
		{OperationID: "getDeployments", ReadOnly: true, Description: "List deployments for an API Gateway REST API.", Handler: s.getDeployments},
		{OperationID: "deleteDeployment", Destructive: true, Description: "Delete a deployment from an API Gateway REST API.", Handler: s.deleteDeployment},
		{OperationID: "createStageV1", Description: "Create a stage on an API Gateway REST API.", Handler: s.createStageV1},
		{OperationID: "getStagesV1", ReadOnly: true, Description: "List stages for an API Gateway REST API.", Handler: s.getStagesV1},
		{OperationID: "updateStageV1", Description: "Update a stage on an API Gateway REST API.", Handler: s.updateStageV1},
		{OperationID: "deleteStageV1", Destructive: true, Description: "Delete a stage from an API Gateway REST API.", Handler: s.deleteStageV1},
		{OperationID: "ListAuthorizersV1", ReadOnly: true, Description: "List authorizers for an API Gateway REST API.", Handler: s.listAuthorizersV1},
		{OperationID: "CreateAuthorizerV1", Description: "Create an authorizer on an API Gateway REST API.", Handler: s.createAuthorizerV1},
		{OperationID: "GetAuthorizerV1", ReadOnly: true, Description: "Get an authorizer on an API Gateway REST API.", Handler: s.getAuthorizerV1},
		{OperationID: "UpdateAuthorizerV1", Description: "Update an authorizer on an API Gateway REST API.", Handler: s.updateAuthorizerV1},
		{OperationID: "DeleteAuthorizerV1", Destructive: true, Description: "Delete an authorizer from an API Gateway REST API.", Handler: s.deleteAuthorizerV1},
		{OperationID: "getInvokeUrlV1GET", ReadOnly: true, Description: "Build the invoke URL for an API Gateway REST API stage.", Handler: s.getInvokeURLV1},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(apiGatewayServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

// ---------- argument models ----------

type apigwPatchArg struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value string `json:"value,omitempty"`
	From  string `json:"from,omitempty"`
}

type apigwV2ListApisArgs struct {
	MaxResults *int32 `json:"maxResults,omitempty"`
	NextToken  string `json:"nextToken,omitempty"`
}

type apigwV2CreateApiArgs struct {
	ApiKeySelectionExpression string            `json:"apiKeySelectionExpression,omitempty"`
	CorsConfiguration         json.RawMessage   `json:"corsConfiguration,omitempty"`
	CredentialsArn            string            `json:"credentialsArn,omitempty"`
	Description               string            `json:"description,omitempty"`
	DisableExecuteApiEndpoint *bool             `json:"disableExecuteApiEndpoint,omitempty"`
	DisableSchemaValidation   *bool             `json:"disableSchemaValidation,omitempty"`
	Name                      string            `json:"name"`
	ProtocolType              string            `json:"protocolType,omitempty"`
	RouteKey                  string            `json:"routeKey,omitempty"`
	RouteSelectionExpression  string            `json:"routeSelectionExpression,omitempty"`
	Tags                      map[string]string `json:"tags,omitempty"`
	Target                    string            `json:"target,omitempty"`
	Version                   string            `json:"version,omitempty"`
}

type apigwV2ApiArgs struct {
	ApiID string `json:"apiId"`
}

type apigwV2RouteArgs struct {
	ApiID                           string          `json:"apiId"`
	RouteID                         string          `json:"routeId,omitempty"`
	RouteKey                        string          `json:"routeKey,omitempty"`
	ApiKeyRequired                  *bool           `json:"apiKeyRequired,omitempty"`
	AuthorizationScopes             []string        `json:"authorizationScopes,omitempty"`
	AuthorizationType               string          `json:"authorizationType,omitempty"`
	AuthorizerID                    string          `json:"authorizerId,omitempty"`
	ModelSelectionExpression        string          `json:"modelSelectionExpression,omitempty"`
	OperationName                   string          `json:"operationName,omitempty"`
	RequestModels                   map[string]string `json:"requestModels,omitempty"`
	RequestParameters               json.RawMessage `json:"requestParameters,omitempty"`
	RouteResponseSelectionExpression string         `json:"routeResponseSelectionExpression,omitempty"`
	Target                          string          `json:"target,omitempty"`
}

type apigwV2IntegrationArgs struct {
	ApiID                         string          `json:"apiId"`
	IntegrationID                 string          `json:"integrationId,omitempty"`
	ConnectionID                  string          `json:"connectionId,omitempty"`
	ConnectionType                string          `json:"connectionType,omitempty"`
	ContentHandlingStrategy       string          `json:"contentHandlingStrategy,omitempty"`
	CredentialsArn                string          `json:"credentialsArn,omitempty"`
	Description                   string          `json:"description,omitempty"`
	IntegrationMethod             string          `json:"integrationMethod,omitempty"`
	IntegrationSubtype            string          `json:"integrationSubtype,omitempty"`
	IntegrationType               string          `json:"integrationType,omitempty"`
	IntegrationURI                string          `json:"integrationUri,omitempty"`
	PassthroughBehavior           string          `json:"passthroughBehavior,omitempty"`
	PayloadFormatVersion          string          `json:"payloadFormatVersion,omitempty"`
	RequestParameters             json.RawMessage `json:"requestParameters,omitempty"`
	RequestTemplates              map[string]string `json:"requestTemplates,omitempty"`
	ResponseParameters            json.RawMessage `json:"responseParameters,omitempty"`
	TemplateSelectionExpression   string          `json:"templateSelectionExpression,omitempty"`
	TimeoutInMillis               *int32          `json:"timeoutInMillis,omitempty"`
	TlsConfig                     json.RawMessage `json:"tlsConfig,omitempty"`
}

type apigwV2StageArgs struct {
	ApiID                string            `json:"apiId"`
	StageName            string            `json:"stageName,omitempty"`
	AccessLogSettings    json.RawMessage   `json:"accessLogSettings,omitempty"`
	AutoDeploy           *bool             `json:"autoDeploy,omitempty"`
	ClientCertificateID  string            `json:"clientCertificateId,omitempty"`
	DefaultRouteSettings json.RawMessage   `json:"defaultRouteSettings,omitempty"`
	DeploymentID         string            `json:"deploymentId,omitempty"`
	Description          string            `json:"description,omitempty"`
	RouteSettings        json.RawMessage   `json:"routeSettings,omitempty"`
	StageVariables       map[string]string `json:"stageVariables,omitempty"`
	Tags                 map[string]string `json:"tags,omitempty"`
}

type apigwV2AuthorizerArgs struct {
	ApiID                          string          `json:"apiId"`
	AuthorizerID                   string          `json:"authorizerId,omitempty"`
	Name                           string          `json:"name,omitempty"`
	AuthorizerType                 string          `json:"authorizerType,omitempty"`
	AuthorizerURI                  string          `json:"authorizerUri,omitempty"`
	AuthorizerCredentialsArn       string          `json:"authorizerCredentialsArn,omitempty"`
	AuthorizerResultTtlInSeconds   *int32          `json:"authorizerResultTtlInSeconds,omitempty"`
	JwtConfiguration               json.RawMessage `json:"jwtConfiguration,omitempty"`
	IdentitySource                 []string        `json:"identitySource,omitempty"`
	InvokeMode                     string          `json:"invokeMode,omitempty"`
	AuthorizerPayloadFormatVersion string          `json:"authorizerPayloadFormatVersion,omitempty"`
	EnableSimpleResponses          *bool           `json:"enableSimpleResponses,omitempty"`
	IdentityValidationExpression   string          `json:"identityValidationExpression,omitempty"`
}

type apigwV2InvokeURLArgs struct {
	ApiID        string `json:"apiId"`
	Stage        string `json:"stage"`
	ProtocolType string `json:"protocolType,omitempty"`
}

type apigwV1ListRestApisArgs struct {
	Limit    *int32 `json:"limit,omitempty"`
	Position string `json:"position,omitempty"`
}

type apigwV1CreateRestApiArgs struct {
	Name                       string            `json:"name"`
	Description                string            `json:"description,omitempty"`
	CloneFrom                  string            `json:"cloneFrom,omitempty"`
	BinaryMediaTypes           []string          `json:"binaryMediaTypes,omitempty"`
	MinimumCompressionSize     *int32            `json:"minimumCompressionSize,omitempty"`
	ApiKeySource               string            `json:"apiKeySource,omitempty"`
	EndpointConfiguration      json.RawMessage   `json:"endpointConfiguration,omitempty"`
	Policy                     string            `json:"policy,omitempty"`
	Tags                       map[string]string `json:"tags,omitempty"`
	Version                    string            `json:"version,omitempty"`
	DisableExecuteApiEndpoint  *bool             `json:"disableExecuteApiEndpoint,omitempty"`
}

type apigwV1UpdateRestApiArgs struct {
	RestAPIID       string          `json:"restApiId"`
	Name            string          `json:"name,omitempty"`
	Description     string          `json:"description,omitempty"`
	PatchOperations []apigwPatchArg `json:"patchOperations,omitempty"`
}

type apigwV1RestApiArgs struct {
	RestAPIID string `json:"restApiId"`
}

type apigwV1ImportRestApiArgs struct {
	RestAPIID      string            `json:"restApiId,omitempty"`
	Body           string            `json:"body"`
	FailOnWarnings *bool             `json:"failOnWarnings,omitempty"`
	Parameters     map[string]string `json:"parameters,omitempty"`
}

type apigwV1ResourceArgs struct {
	RestAPIID  string `json:"restApiId"`
	ResourceID string `json:"resourceId,omitempty"`
	ParentID   string `json:"parentId,omitempty"`
	PathPart   string `json:"pathPart,omitempty"`
}

type apigwV1MethodArgs struct {
	RestAPIID        string            `json:"restApiId"`
	ResourceID       string            `json:"resourceId"`
	HttpMethod       string            `json:"httpMethod"`
	AuthorizationType string           `json:"authorizationType,omitempty"`
	ApiKeyRequired   *bool             `json:"apiKeyRequired,omitempty"`
	AuthorizerID     string            `json:"authorizerId,omitempty"`
	AuthorizationScopes []string       `json:"authorizationScopes,omitempty"`
	OperationName    string            `json:"operationName,omitempty"`
	RequestModels    map[string]string `json:"requestModels,omitempty"`
	RequestParameters json.RawMessage  `json:"requestParameters,omitempty"`
	RequestValidatorID string          `json:"requestValidatorId,omitempty"`
}

type apigwV1IntegrationArgs struct {
	RestAPIID             string            `json:"restApiId"`
	ResourceID            string            `json:"resourceId"`
	HttpMethod            string            `json:"httpMethod"`
	Type                  string            `json:"type,omitempty"`
	IntegrationHttpMethod string            `json:"integrationHttpMethod,omitempty"`
	Uri                   string            `json:"uri,omitempty"`
	Credentials           string            `json:"credentials,omitempty"`
	RequestParameters     map[string]string `json:"requestParameters,omitempty"`
	RequestTemplates      map[string]string `json:"requestTemplates,omitempty"`
	PassthroughBehavior   string            `json:"passthroughBehavior,omitempty"`
	ContentHandling       string            `json:"contentHandling,omitempty"`
	CacheNamespace        string            `json:"cacheNamespace,omitempty"`
	CacheKeyParameters    []string          `json:"cacheKeyParameters,omitempty"`
	TlsConfig             json.RawMessage   `json:"tlsConfig,omitempty"`
	TimeoutInMillis       *int32            `json:"timeoutInMillis,omitempty"`
}

type apigwV1DeploymentArgs struct {
	RestAPIID           string            `json:"restApiId"`
	DeploymentID        string            `json:"deploymentId,omitempty"`
	Description         string            `json:"description,omitempty"`
	CacheClusterEnabled *bool             `json:"cacheClusterEnabled,omitempty"`
	CacheClusterSize    string            `json:"cacheClusterSize,omitempty"`
	StageName           string            `json:"stageName,omitempty"`
	StageDescription    string            `json:"stageDescription,omitempty"`
	Variables           map[string]string `json:"variables,omitempty"`
	CanarySettings      json.RawMessage   `json:"canarySettings,omitempty"`
	TracingEnabled      *bool             `json:"tracingEnabled,omitempty"`
}

type apigwV1StageArgs struct {
	RestAPIID           string            `json:"restApiId"`
	StageName           string            `json:"stageName,omitempty"`
	DeploymentID        string            `json:"deploymentId,omitempty"`
	Description         string            `json:"description,omitempty"`
	CacheClusterEnabled *bool             `json:"cacheClusterEnabled,omitempty"`
	CacheClusterSize    string            `json:"cacheClusterSize,omitempty"`
	Variables           map[string]string `json:"variables,omitempty"`
	DocumentationVersion string           `json:"documentationVersion,omitempty"`
	AccessLogSettings   json.RawMessage   `json:"accessLogSettings,omitempty"`
	CanarySettings      json.RawMessage   `json:"canarySettings,omitempty"`
	TracingEnabled      *bool             `json:"tracingEnabled,omitempty"`
	Tags                map[string]string `json:"tags,omitempty"`
	PatchOperations     []apigwPatchArg   `json:"patchOperations,omitempty"`
}

type apigwV1AuthorizerArgs struct {
	RestAPIID                   string          `json:"restApiId"`
	AuthorizerID                string          `json:"authorizerId,omitempty"`
	Name                        string          `json:"name,omitempty"`
	Type                        string          `json:"type,omitempty"`
	AuthorizerURI               string          `json:"authorizerUri,omitempty"`
	AuthorizerCredentials       string          `json:"authorizerCredentials,omitempty"`
	AuthorizerResultTtlInSeconds *int32         `json:"authorizerResultTtlInSeconds,omitempty"`
	IdentitySource              string          `json:"identitySource,omitempty"`
	AuthType                    string          `json:"authType,omitempty"`
	PatchOperations             []apigwPatchArg `json:"patchOperations,omitempty"`
}

type apigwV1InvokeURLArgs struct {
	RestAPIID string `json:"restApiId"`
	Stage     string `json:"stage"`
}

// ---------- helpers ----------

func decodeArgsIntoAWSStruct(in any, out any) error {
	data, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidArguments, err)
	}
	if err := decodeAWSConfig(data, out); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidArguments, err)
	}
	return nil
}

func requireStringField(label, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s is required", ErrInvalidArguments, label)
	}
	return nil
}

func toPatchOperations(in []apigwPatchArg) []apigwtypes.PatchOperation {
	if len(in) == 0 {
		return nil
	}
	out := make([]apigwtypes.PatchOperation, 0, len(in))
	for _, op := range in {
		p := apigwtypes.PatchOperation{Op: apigwtypes.Op(op.Op)}
		if op.Path != "" {
			p.Path = aws.String(op.Path)
		}
		if op.Value != "" {
			p.Value = aws.String(op.Value)
		}
		if op.From != "" {
			p.From = aws.String(op.From)
		}
		out = append(out, p)
	}
	return out
}

func appendReplacePatch(ops []apigwtypes.PatchOperation, path string, value *string) []apigwtypes.PatchOperation {
	if value == nil {
		return ops
	}
	return append(ops, apigwtypes.PatchOperation{
		Op:    apigwtypes.OpReplace,
		Path:  aws.String(path),
		Value: value,
	})
}

// ---------- v2 handlers ----------

func (s *APIGatewayService) getApis(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ListApisArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &apigatewayv2.GetApisInput{}
	if in.MaxResults != nil {
		input.MaxResults = aws.String(fmt.Sprintf("%d", *in.MaxResults))
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.APIGatewayV2().GetApis(ctx, input)
}

func (s *APIGatewayService) createApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2CreateApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("name", in.Name); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ProtocolType) == "" {
		in.ProtocolType = "HTTP"
	}
	input := &apigatewayv2.CreateApiInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().CreateApi(ctx, input)
}

func (s *APIGatewayService) getApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetApi(ctx, &apigatewayv2.GetApiInput{ApiId: aws.String(in.ApiID)})
}

func (s *APIGatewayService) deleteApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGatewayV2().DeleteApi(ctx, &apigatewayv2.DeleteApiInput{ApiId: aws.String(in.ApiID)})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"apiId": in.ApiID, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) getRoutes(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetRoutes(ctx, &apigatewayv2.GetRoutesInput{ApiId: aws.String(in.ApiID)})
}

func (s *APIGatewayService) createRoute(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2RouteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("routeKey", in.RouteKey); err != nil {
		return nil, err
	}
	in.RouteID = ""
	input := &apigatewayv2.CreateRouteInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().CreateRoute(ctx, input)
}

func (s *APIGatewayService) getRoute(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2RouteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("routeId", in.RouteID); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetRoute(ctx, &apigatewayv2.GetRouteInput{
		ApiId:   aws.String(in.ApiID),
		RouteId: aws.String(in.RouteID),
	})
}

func (s *APIGatewayService) updateRoute(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2RouteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("routeId", in.RouteID); err != nil {
		return nil, err
	}
	input := &apigatewayv2.UpdateRouteInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().UpdateRoute(ctx, input)
}

func (s *APIGatewayService) deleteRoute(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2RouteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("routeId", in.RouteID); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGatewayV2().DeleteRoute(ctx, &apigatewayv2.DeleteRouteInput{
		ApiId:   aws.String(in.ApiID),
		RouteId: aws.String(in.RouteID),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"apiId": in.ApiID, "routeId": in.RouteID, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) getIntegrations(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetIntegrations(ctx, &apigatewayv2.GetIntegrationsInput{ApiId: aws.String(in.ApiID)})
}

func (s *APIGatewayService) createIntegration(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2IntegrationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("integrationType", in.IntegrationType); err != nil {
		return nil, err
	}
	in.IntegrationID = ""
	input := &apigatewayv2.CreateIntegrationInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().CreateIntegration(ctx, input)
}

func (s *APIGatewayService) updateIntegration(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2IntegrationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("integrationId", in.IntegrationID); err != nil {
		return nil, err
	}
	input := &apigatewayv2.UpdateIntegrationInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().UpdateIntegration(ctx, input)
}

func (s *APIGatewayService) deleteIntegration(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2IntegrationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("integrationId", in.IntegrationID); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGatewayV2().DeleteIntegration(ctx, &apigatewayv2.DeleteIntegrationInput{
		ApiId:         aws.String(in.ApiID),
		IntegrationId: aws.String(in.IntegrationID),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"apiId": in.ApiID, "integrationId": in.IntegrationID, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) getStages(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetStages(ctx, &apigatewayv2.GetStagesInput{ApiId: aws.String(in.ApiID)})
}

func (s *APIGatewayService) createStage(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	input := &apigatewayv2.CreateStageInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().CreateStage(ctx, input)
}

func (s *APIGatewayService) getStage(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetStage(ctx, &apigatewayv2.GetStageInput{
		ApiId:     aws.String(in.ApiID),
		StageName: aws.String(in.StageName),
	})
}

func (s *APIGatewayService) updateStage(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	input := &apigatewayv2.UpdateStageInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().UpdateStage(ctx, input)
}

func (s *APIGatewayService) deleteStage(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGatewayV2().DeleteStage(ctx, &apigatewayv2.DeleteStageInput{
		ApiId:     aws.String(in.ApiID),
		StageName: aws.String(in.StageName),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"apiId": in.ApiID, "stageName": in.StageName, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) listAuthorizersV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2ApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	items, err := s.proxy.APIGatewayV2().GetAuthorizers(ctx, in.ApiID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items}, nil
}

func (s *APIGatewayService) createAuthorizerV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("name", in.Name); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerType", in.AuthorizerType); err != nil {
		return nil, err
	}
	if len(in.IdentitySource) == 0 {
		in.IdentitySource = []string{"$request.header.Authorization"}
	}
	input := &apigatewayv2.CreateAuthorizerInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().CreateAuthorizer(ctx, in.ApiID, input)
}

func (s *APIGatewayService) getAuthorizerV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerId", in.AuthorizerID); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().GetAuthorizer(ctx, in.ApiID, in.AuthorizerID)
}

func (s *APIGatewayService) updateAuthorizerV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerId", in.AuthorizerID); err != nil {
		return nil, err
	}
	if len(in.IdentitySource) == 0 {
		in.IdentitySource = []string{"$request.header.Authorization"}
	}
	input := &apigatewayv2.UpdateAuthorizerInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGatewayV2().UpdateAuthorizer(ctx, in.ApiID, in.AuthorizerID, input)
}

func (s *APIGatewayService) deleteAuthorizerV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerId", in.AuthorizerID); err != nil {
		return nil, err
	}
	if err := s.proxy.APIGatewayV2().DeleteAuthorizer(ctx, in.ApiID, in.AuthorizerID); err != nil {
		return nil, err
	}
	return map[string]any{"apiId": in.ApiID, "authorizerId": in.AuthorizerID, "deleted": true}, nil
}

func (s *APIGatewayService) getInvokeURLV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV2InvokeURLArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("apiId", in.ApiID); err != nil {
		return nil, err
	}
	if err := requireStringField("stage", in.Stage); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ProtocolType) == "" {
		in.ProtocolType = "HTTP"
	}
	url, err := s.proxy.APIGatewayV2().GetInvokeUrl(ctx, in.ApiID, in.Stage, in.ProtocolType)
	if err != nil {
		return nil, err
	}
	return map[string]any{"invokeUrl": url}, nil
}

// ---------- v1 handlers ----------

func (s *APIGatewayService) getRestApis(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1ListRestApisArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &apigateway.GetRestApisInput{}
	if in.Limit != nil {
		input.Limit = in.Limit
	}
	if in.Position != "" {
		input.Position = aws.String(in.Position)
	}
	return s.proxy.APIGateway().GetRestApis(ctx, input)
}

func (s *APIGatewayService) createRestApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1CreateRestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("name", in.Name); err != nil {
		return nil, err
	}
	input := &apigateway.CreateRestApiInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().CreateRestApi(ctx, input)
}

func (s *APIGatewayService) updateRestApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1UpdateRestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	ops := toPatchOperations(in.PatchOperations)
	if len(ops) == 0 {
		if in.Name != "" {
			ops = appendReplacePatch(ops, "/name", aws.String(in.Name))
		}
		if in.Description != "" {
			ops = appendReplacePatch(ops, "/description", aws.String(in.Description))
		}
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("%w: patchOperations or name/description is required", ErrInvalidArguments)
	}
	return s.proxy.APIGateway().UpdateRestApi(ctx, &apigateway.UpdateRestApiInput{
		RestApiId:       aws.String(in.RestAPIID),
		PatchOperations: ops,
	})
}

func (s *APIGatewayService) getRestApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1RestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetRestApi(ctx, &apigateway.GetRestApiInput{RestApiId: aws.String(in.RestAPIID)})
}

func (s *APIGatewayService) deleteRestApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1RestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGateway().DeleteRestApi(ctx, &apigateway.DeleteRestApiInput{RestApiId: aws.String(in.RestAPIID)})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"restApiId": in.RestAPIID, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) importRestApi(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1ImportRestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Body) == "" {
		return nil, fmt.Errorf("%w: body is required", ErrInvalidArguments)
	}
	body := []byte(in.Body)
	if decoded, err := base64.StdEncoding.DecodeString(in.Body); err == nil && len(decoded) > 0 {
		body = decoded
	}
	input := &apigateway.ImportRestApiInput{Body: body}
	if in.FailOnWarnings != nil {
		input.FailOnWarnings = *in.FailOnWarnings
	}
	if len(in.Parameters) > 0 {
		input.Parameters = in.Parameters
	}
	return s.proxy.APIGateway().ImportRestApi(ctx, input)
}

func (s *APIGatewayService) getResources(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1ResourceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetResources(ctx, &apigateway.GetResourcesInput{RestApiId: aws.String(in.RestAPIID)})
}

func (s *APIGatewayService) createResource(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1ResourceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("parentId", in.ParentID); err != nil {
		return nil, err
	}
	if err := requireStringField("pathPart", in.PathPart); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().CreateResource(ctx, &apigateway.CreateResourceInput{
		RestApiId: aws.String(in.RestAPIID),
		ParentId:  aws.String(in.ParentID),
		PathPart:  aws.String(in.PathPart),
	})
}

func (s *APIGatewayService) getResource(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1ResourceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetResource(ctx, &apigateway.GetResourceInput{
		RestApiId:  aws.String(in.RestAPIID),
		ResourceId: aws.String(in.ResourceID),
	})
}

func (s *APIGatewayService) deleteResource(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1ResourceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGateway().DeleteResource(ctx, &apigateway.DeleteResourceInput{
		RestApiId:  aws.String(in.RestAPIID),
		ResourceId: aws.String(in.ResourceID),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"restApiId": in.RestAPIID, "resourceId": in.ResourceID, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) putMethod(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1MethodArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	if err := requireStringField("httpMethod", in.HttpMethod); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizationType", in.AuthorizationType); err != nil {
		return nil, err
	}
	input := &apigateway.PutMethodInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().PutMethod(ctx, input)
}

func (s *APIGatewayService) getMethod(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1MethodArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	if err := requireStringField("httpMethod", in.HttpMethod); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetMethod(ctx, &apigateway.GetMethodInput{
		RestApiId:  aws.String(in.RestAPIID),
		ResourceId: aws.String(in.ResourceID),
		HttpMethod: aws.String(in.HttpMethod),
	})
}

func (s *APIGatewayService) deleteMethod(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1MethodArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	if err := requireStringField("httpMethod", in.HttpMethod); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGateway().DeleteMethod(ctx, &apigateway.DeleteMethodInput{
		RestApiId:  aws.String(in.RestAPIID),
		ResourceId: aws.String(in.ResourceID),
		HttpMethod: aws.String(in.HttpMethod),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"restApiId": in.RestAPIID, "resourceId": in.ResourceID, "httpMethod": in.HttpMethod, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) putIntegration(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1IntegrationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	if err := requireStringField("httpMethod", in.HttpMethod); err != nil {
		return nil, err
	}
	if err := requireStringField("type", in.Type); err != nil {
		return nil, err
	}
	input := &apigateway.PutIntegrationInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().PutIntegration(ctx, input)
}

func (s *APIGatewayService) getIntegration(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1IntegrationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	if err := requireStringField("httpMethod", in.HttpMethod); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetIntegration(ctx, &apigateway.GetIntegrationInput{
		RestApiId:  aws.String(in.RestAPIID),
		ResourceId: aws.String(in.ResourceID),
		HttpMethod: aws.String(in.HttpMethod),
	})
}

func (s *APIGatewayService) deleteIntegrationV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1IntegrationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceID); err != nil {
		return nil, err
	}
	if err := requireStringField("httpMethod", in.HttpMethod); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGateway().DeleteIntegration(ctx, &apigateway.DeleteIntegrationInput{
		RestApiId:  aws.String(in.RestAPIID),
		ResourceId: aws.String(in.ResourceID),
		HttpMethod: aws.String(in.HttpMethod),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"restApiId": in.RestAPIID, "resourceId": in.ResourceID, "httpMethod": in.HttpMethod, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) createDeployment(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1DeploymentArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	input := &apigateway.CreateDeploymentInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().CreateDeployment(ctx, input)
}

func (s *APIGatewayService) getDeployments(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1RestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetDeployments(ctx, &apigateway.GetDeploymentsInput{RestApiId: aws.String(in.RestAPIID)})
}

func (s *APIGatewayService) deleteDeployment(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1DeploymentArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("deploymentId", in.DeploymentID); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGateway().DeleteDeployment(ctx, &apigateway.DeleteDeploymentInput{
		RestApiId:    aws.String(in.RestAPIID),
		DeploymentId: aws.String(in.DeploymentID),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"restApiId": in.RestAPIID, "deploymentId": in.DeploymentID, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) createStageV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	if err := requireStringField("deploymentId", in.DeploymentID); err != nil {
		return nil, err
	}
	input := &apigateway.CreateStageInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().CreateStage(ctx, input)
}

func (s *APIGatewayService) getStagesV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1RestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetStages(ctx, &apigateway.GetStagesInput{RestApiId: aws.String(in.RestAPIID)})
}

func (s *APIGatewayService) updateStageV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	ops := toPatchOperations(in.PatchOperations)
	if len(ops) == 0 {
		if in.DeploymentID != "" {
			ops = appendReplacePatch(ops, "/deploymentId", aws.String(in.DeploymentID))
		}
		if in.Description != "" {
			ops = appendReplacePatch(ops, "/description", aws.String(in.Description))
		}
		if in.CacheClusterEnabled != nil {
			ops = appendReplacePatch(ops, "/cacheClusterEnabled", aws.String(fmt.Sprintf("%t", *in.CacheClusterEnabled)))
		}
		if in.CacheClusterSize != "" {
			ops = appendReplacePatch(ops, "/cacheClusterSize", aws.String(in.CacheClusterSize))
		}
		if in.DocumentationVersion != "" {
			ops = appendReplacePatch(ops, "/documentationVersion", aws.String(in.DocumentationVersion))
		}
		if in.TracingEnabled != nil {
			ops = appendReplacePatch(ops, "/tracingEnabled", aws.String(fmt.Sprintf("%t", *in.TracingEnabled)))
		}
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("%w: patchOperations or updatable stage fields required", ErrInvalidArguments)
	}
	return s.proxy.APIGateway().UpdateStage(ctx, &apigateway.UpdateStageInput{
		RestApiId:       aws.String(in.RestAPIID),
		StageName:       aws.String(in.StageName),
		PatchOperations: ops,
	})
}

func (s *APIGatewayService) deleteStageV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1StageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("stageName", in.StageName); err != nil {
		return nil, err
	}
	out, err := s.proxy.APIGateway().DeleteStage(ctx, &apigateway.DeleteStageInput{
		RestApiId: aws.String(in.RestAPIID),
		StageName: aws.String(in.StageName),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{"restApiId": in.RestAPIID, "stageName": in.StageName, "deleted": true}, nil
	}
	return out, nil
}

func (s *APIGatewayService) listAuthorizersV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1RestApiArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	items, err := s.proxy.APIGateway().GetAuthorizers(ctx, in.RestAPIID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items}, nil
}

func (s *APIGatewayService) createAuthorizerV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("name", in.Name); err != nil {
		return nil, err
	}
	if err := requireStringField("type", in.Type); err != nil {
		return nil, err
	}
	input := &apigateway.CreateAuthorizerInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().CreateAuthorizer(ctx, in.RestAPIID, input)
}

func (s *APIGatewayService) getAuthorizerV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerId", in.AuthorizerID); err != nil {
		return nil, err
	}
	return s.proxy.APIGateway().GetAuthorizer(ctx, in.RestAPIID, in.AuthorizerID)
}

func (s *APIGatewayService) updateAuthorizerV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerId", in.AuthorizerID); err != nil {
		return nil, err
	}
	ops := toPatchOperations(in.PatchOperations)
	if len(ops) == 0 {
		if in.Name != "" {
			ops = appendReplacePatch(ops, "/name", aws.String(in.Name))
		}
		if in.AuthorizerURI != "" {
			ops = appendReplacePatch(ops, "/authorizerUri", aws.String(in.AuthorizerURI))
		}
		if in.AuthorizerCredentials != "" {
			ops = appendReplacePatch(ops, "/authorizerCredentials", aws.String(in.AuthorizerCredentials))
		}
		if in.IdentitySource != "" {
			ops = appendReplacePatch(ops, "/identitySource", aws.String(in.IdentitySource))
		}
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("%w: patchOperations or updatable authorizer fields required", ErrInvalidArguments)
	}
	input := &apigateway.UpdateAuthorizerInput{
		RestApiId:       aws.String(in.RestAPIID),
		AuthorizerId:    aws.String(in.AuthorizerID),
		PatchOperations: ops,
	}
	return s.proxy.APIGateway().UpdateAuthorizer(ctx, in.RestAPIID, in.AuthorizerID, input)
}

func (s *APIGatewayService) deleteAuthorizerV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1AuthorizerArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("authorizerId", in.AuthorizerID); err != nil {
		return nil, err
	}
	if err := s.proxy.APIGateway().DeleteAuthorizer(ctx, in.RestAPIID, in.AuthorizerID); err != nil {
		return nil, err
	}
	return map[string]any{"restApiId": in.RestAPIID, "authorizerId": in.AuthorizerID, "deleted": true}, nil
}

func (s *APIGatewayService) getInvokeURLV1(ctx context.Context, args json.RawMessage) (any, error) {
	var in apigwV1InvokeURLArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("restApiId", in.RestAPIID); err != nil {
		return nil, err
	}
	if err := requireStringField("stage", in.Stage); err != nil {
		return nil, err
	}
	url, err := s.proxy.APIGateway().GetInvokeUrl(ctx, in.RestAPIID, in.Stage)
	if err != nil {
		return nil, err
	}
	return map[string]any{"invokeUrl": url}, nil
}
