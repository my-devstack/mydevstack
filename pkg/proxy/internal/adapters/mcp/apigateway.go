package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// apiGatewayToolOptions holds the typed input schema for every API Gateway tool. Tool names
// match mcpservice.NamespacedToolName("apigateway", operationId).
var apiGatewayToolOptions = map[string]func() []mcplib.ToolOption{
	"apigateway_get_apis": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			numberOpt("maxResults", "Maximum number of results.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"apigateway_create_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiKeySelectionExpression", "Api key selection expression.", false),
			apigwMapOpt("corsConfiguration", "Cors configuration.", false, map[string]any{}),
			stringOpt("credentialsArn", "Credentials arn.", false),
			stringOpt("description", "Description.", false),
			apigwBoolOpt("disableExecuteApiEndpoint", "Disable execute api endpoint.", false),
			apigwBoolOpt("disableSchemaValidation", "Disable schema validation.", false),
			stringOpt("name", "Name.", true),
			stringOpt("protocolType", "Protocol type.", false),
			stringOpt("routeKey", "Route key (for example GET /items).", false),
			stringOpt("routeSelectionExpression", "Route selection expression.", false),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
			stringOpt("target", "Target.", false),
			stringOpt("version", "Version.", false),
		}
	},
	"apigateway_get_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
		}
	},
	"apigateway_delete_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
		}
	},
	"apigateway_get_routes": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
		}
	},
	"apigateway_create_route": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("routeId", "Route ID.", false),
			stringOpt("routeKey", "Route key (for example GET /items).", true),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("authorizationType", "Authorization type.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			stringOpt("modelSelectionExpression", "Model selection expression.", false),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("routeResponseSelectionExpression", "Route response selection expression.", false),
			stringOpt("target", "Target.", false),
		}
	},
	"apigateway_get_route": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("routeId", "Route ID.", true),
			stringOpt("routeKey", "Route key (for example GET /items).", false),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("authorizationType", "Authorization type.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			stringOpt("modelSelectionExpression", "Model selection expression.", false),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("routeResponseSelectionExpression", "Route response selection expression.", false),
			stringOpt("target", "Target.", false),
		}
	},
	"apigateway_update_route": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("routeId", "Route ID.", true),
			stringOpt("routeKey", "Route key (for example GET /items).", false),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("authorizationType", "Authorization type.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			stringOpt("modelSelectionExpression", "Model selection expression.", false),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("routeResponseSelectionExpression", "Route response selection expression.", false),
			stringOpt("target", "Target.", false),
		}
	},
	"apigateway_delete_route": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("routeId", "Route ID.", true),
			stringOpt("routeKey", "Route key (for example GET /items).", false),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("authorizationType", "Authorization type.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			stringOpt("modelSelectionExpression", "Model selection expression.", false),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("routeResponseSelectionExpression", "Route response selection expression.", false),
			stringOpt("target", "Target.", false),
		}
	},
	"apigateway_get_integrations": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
		}
	},
	"apigateway_create_integration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("integrationId", "Integration ID.", false),
			stringOpt("connectionId", "Connection id.", false),
			stringOpt("connectionType", "Connection type.", false),
			stringOpt("contentHandlingStrategy", "Content handling strategy.", false),
			stringOpt("credentialsArn", "Credentials arn.", false),
			stringOpt("description", "Description.", false),
			stringOpt("integrationMethod", "Integration method.", false),
			stringOpt("integrationSubtype", "Integration subtype.", false),
			stringOpt("integrationType", "Integration type.", true),
			stringOpt("integrationUri", "Integration uri.", false),
			stringOpt("passthroughBehavior", "Passthrough behavior.", false),
			stringOpt("payloadFormatVersion", "Payload format version.", false),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			apigwMapOpt("requestTemplates", "Request templates.", false, map[string]any{"type": "string"}),
			apigwMapOpt("responseParameters", "Response parameters.", false, map[string]any{}),
			stringOpt("templateSelectionExpression", "Template selection expression.", false),
			numberOpt("timeoutInMillis", "Timeout in milliseconds.", false),
			apigwMapOpt("tlsConfig", "Tls config.", false, map[string]any{}),
		}
	},
	"apigateway_update_integration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("integrationId", "Integration ID.", true),
			stringOpt("connectionId", "Connection id.", false),
			stringOpt("connectionType", "Connection type.", false),
			stringOpt("contentHandlingStrategy", "Content handling strategy.", false),
			stringOpt("credentialsArn", "Credentials arn.", false),
			stringOpt("description", "Description.", false),
			stringOpt("integrationMethod", "Integration method.", false),
			stringOpt("integrationSubtype", "Integration subtype.", false),
			stringOpt("integrationType", "Integration type.", false),
			stringOpt("integrationUri", "Integration uri.", false),
			stringOpt("passthroughBehavior", "Passthrough behavior.", false),
			stringOpt("payloadFormatVersion", "Payload format version.", false),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			apigwMapOpt("requestTemplates", "Request templates.", false, map[string]any{"type": "string"}),
			apigwMapOpt("responseParameters", "Response parameters.", false, map[string]any{}),
			stringOpt("templateSelectionExpression", "Template selection expression.", false),
			numberOpt("timeoutInMillis", "Timeout in milliseconds.", false),
			apigwMapOpt("tlsConfig", "Tls config.", false, map[string]any{}),
		}
	},
	"apigateway_delete_integration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("integrationId", "Integration ID.", true),
			stringOpt("connectionId", "Connection id.", false),
			stringOpt("connectionType", "Connection type.", false),
			stringOpt("contentHandlingStrategy", "Content handling strategy.", false),
			stringOpt("credentialsArn", "Credentials arn.", false),
			stringOpt("description", "Description.", false),
			stringOpt("integrationMethod", "Integration method.", false),
			stringOpt("integrationSubtype", "Integration subtype.", false),
			stringOpt("integrationType", "Integration type.", false),
			stringOpt("integrationUri", "Integration uri.", false),
			stringOpt("passthroughBehavior", "Passthrough behavior.", false),
			stringOpt("payloadFormatVersion", "Payload format version.", false),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			apigwMapOpt("requestTemplates", "Request templates.", false, map[string]any{"type": "string"}),
			apigwMapOpt("responseParameters", "Response parameters.", false, map[string]any{}),
			stringOpt("templateSelectionExpression", "Template selection expression.", false),
			numberOpt("timeoutInMillis", "Timeout in milliseconds.", false),
			apigwMapOpt("tlsConfig", "Tls config.", false, map[string]any{}),
		}
	},
	"apigateway_get_stages": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
		}
	},
	"apigateway_create_stage": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			apigwMapOpt("accessLogSettings", "Access log settings.", false, map[string]any{}),
			apigwBoolOpt("autoDeploy", "Auto deploy.", false),
			stringOpt("clientCertificateId", "Client certificate id.", false),
			apigwMapOpt("defaultRouteSettings", "Default route settings.", false, map[string]any{}),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwMapOpt("routeSettings", "Route settings.", false, map[string]any{}),
			apigwMapOpt("stageVariables", "Stage variables.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
		}
	},
	"apigateway_get_stage": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			apigwMapOpt("accessLogSettings", "Access log settings.", false, map[string]any{}),
			apigwBoolOpt("autoDeploy", "Auto deploy.", false),
			stringOpt("clientCertificateId", "Client certificate id.", false),
			apigwMapOpt("defaultRouteSettings", "Default route settings.", false, map[string]any{}),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwMapOpt("routeSettings", "Route settings.", false, map[string]any{}),
			apigwMapOpt("stageVariables", "Stage variables.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
		}
	},
	"apigateway_update_stage": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			apigwMapOpt("accessLogSettings", "Access log settings.", false, map[string]any{}),
			apigwBoolOpt("autoDeploy", "Auto deploy.", false),
			stringOpt("clientCertificateId", "Client certificate id.", false),
			apigwMapOpt("defaultRouteSettings", "Default route settings.", false, map[string]any{}),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwMapOpt("routeSettings", "Route settings.", false, map[string]any{}),
			apigwMapOpt("stageVariables", "Stage variables.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
		}
	},
	"apigateway_delete_stage": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			apigwMapOpt("accessLogSettings", "Access log settings.", false, map[string]any{}),
			apigwBoolOpt("autoDeploy", "Auto deploy.", false),
			stringOpt("clientCertificateId", "Client certificate id.", false),
			apigwMapOpt("defaultRouteSettings", "Default route settings.", false, map[string]any{}),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwMapOpt("routeSettings", "Route settings.", false, map[string]any{}),
			apigwMapOpt("stageVariables", "Stage variables.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
		}
	},
	"apigateway_list_authorizers": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
		}
	},
	"apigateway_create_authorizer": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", false),
			stringOpt("name", "Name.", true),
			stringOpt("authorizerType", "Authorizer type.", true),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentialsArn", "Authorizer credentials arn.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			apigwMapOpt("jwtConfiguration", "Jwt configuration.", false, map[string]any{}),
			arrayOpt("identitySource", "Identity source.", false, map[string]any{"type": "string"}),
			stringOpt("invokeMode", "Invoke mode.", false),
			stringOpt("authorizerPayloadFormatVersion", "Authorizer payload format version.", false),
			apigwBoolOpt("enableSimpleResponses", "Enable simple responses.", false),
			stringOpt("identityValidationExpression", "Identity validation expression.", false),
		}
	},
	"apigateway_get_authorizer": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("authorizerType", "Authorizer type.", false),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentialsArn", "Authorizer credentials arn.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			apigwMapOpt("jwtConfiguration", "Jwt configuration.", false, map[string]any{}),
			arrayOpt("identitySource", "Identity source.", false, map[string]any{"type": "string"}),
			stringOpt("invokeMode", "Invoke mode.", false),
			stringOpt("authorizerPayloadFormatVersion", "Authorizer payload format version.", false),
			apigwBoolOpt("enableSimpleResponses", "Enable simple responses.", false),
			stringOpt("identityValidationExpression", "Identity validation expression.", false),
		}
	},
	"apigateway_update_authorizer": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("authorizerType", "Authorizer type.", false),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentialsArn", "Authorizer credentials arn.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			apigwMapOpt("jwtConfiguration", "Jwt configuration.", false, map[string]any{}),
			arrayOpt("identitySource", "Identity source.", false, map[string]any{"type": "string"}),
			stringOpt("invokeMode", "Invoke mode.", false),
			stringOpt("authorizerPayloadFormatVersion", "Authorizer payload format version.", false),
			apigwBoolOpt("enableSimpleResponses", "Enable simple responses.", false),
			stringOpt("identityValidationExpression", "Identity validation expression.", false),
		}
	},
	"apigateway_delete_authorizer": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("authorizerType", "Authorizer type.", false),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentialsArn", "Authorizer credentials arn.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			apigwMapOpt("jwtConfiguration", "Jwt configuration.", false, map[string]any{}),
			arrayOpt("identitySource", "Identity source.", false, map[string]any{"type": "string"}),
			stringOpt("invokeMode", "Invoke mode.", false),
			stringOpt("authorizerPayloadFormatVersion", "Authorizer payload format version.", false),
			apigwBoolOpt("enableSimpleResponses", "Enable simple responses.", false),
			stringOpt("identityValidationExpression", "Identity validation expression.", false),
		}
	},
	"apigateway_get_invoke_url_v2_get": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("apiId", "API Gateway v2 API ID.", true),
			stringOpt("stage", "Stage name.", true),
			stringOpt("protocolType", "Protocol type.", false),
		}
	},
	"apigateway_get_rest_apis": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			numberOpt("limit", "Maximum number of items to return.", false),
			stringOpt("position", "Pagination position token.", false),
		}
	},
	"apigateway_create_rest_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("name", "Name.", true),
			stringOpt("description", "Description.", false),
			stringOpt("cloneFrom", "Clone from.", false),
			arrayOpt("binaryMediaTypes", "Binary media types.", false, map[string]any{"type": "string"}),
			numberOpt("minimumCompressionSize", "Minimum compression size.", false),
			stringOpt("apiKeySource", "Api key source.", false),
			apigwMapOpt("endpointConfiguration", "Endpoint configuration.", false, map[string]any{}),
			stringOpt("policy", "Policy.", false),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
			stringOpt("version", "Version.", false),
			apigwBoolOpt("disableExecuteApiEndpoint", "Disable execute api endpoint.", false),
		}
	},
	"apigateway_update_rest_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("description", "Description.", false),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_get_rest_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
		}
	},
	"apigateway_delete_rest_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
		}
	},
	"apigateway_import_rest_api": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", false),
			stringOpt("body", "Request body.", true),
			apigwBoolOpt("failOnWarnings", "Fail on warnings.", false),
			apigwMapOpt("parameters", "Request parameters.", false, map[string]any{"type": "string"}),
		}
	},
	"apigateway_get_resources": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", false),
			stringOpt("parentId", "Parent resource ID.", false),
			stringOpt("pathPart", "Path part for the new resource.", false),
		}
	},
	"apigateway_create_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", false),
			stringOpt("parentId", "Parent resource ID.", true),
			stringOpt("pathPart", "Path part for the new resource.", true),
		}
	},
	"apigateway_get_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("parentId", "Parent resource ID.", false),
			stringOpt("pathPart", "Path part for the new resource.", false),
		}
	},
	"apigateway_delete_resource": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("parentId", "Parent resource ID.", false),
			stringOpt("pathPart", "Path part for the new resource.", false),
		}
	},
	"apigateway_put_method": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("httpMethod", "HTTP method.", true),
			stringOpt("authorizationType", "Authorization type.", true),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("requestValidatorId", "Request validator id.", false),
		}
	},
	"apigateway_get_method": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("httpMethod", "HTTP method.", true),
			stringOpt("authorizationType", "Authorization type.", false),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("requestValidatorId", "Request validator id.", false),
		}
	},
	"apigateway_delete_method": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("httpMethod", "HTTP method.", true),
			stringOpt("authorizationType", "Authorization type.", false),
			apigwBoolOpt("apiKeyRequired", "Api key required.", false),
			stringOpt("authorizerId", "Authorizer ID.", false),
			arrayOpt("authorizationScopes", "Authorization scopes.", false, map[string]any{"type": "string"}),
			stringOpt("operationName", "Operation name.", false),
			apigwMapOpt("requestModels", "Request models.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{}),
			stringOpt("requestValidatorId", "Request validator id.", false),
		}
	},
	"apigateway_put_integration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("httpMethod", "HTTP method.", true),
			stringOpt("type", "Type.", true),
			stringOpt("integrationHttpMethod", "Integration http method.", false),
			stringOpt("uri", "Uri.", false),
			stringOpt("credentials", "Credentials.", false),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestTemplates", "Request templates.", false, map[string]any{"type": "string"}),
			stringOpt("passthroughBehavior", "Passthrough behavior.", false),
			stringOpt("contentHandling", "Content handling.", false),
			stringOpt("cacheNamespace", "Cache namespace.", false),
			arrayOpt("cacheKeyParameters", "Cache key parameters.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tlsConfig", "Tls config.", false, map[string]any{}),
			numberOpt("timeoutInMillis", "Timeout in milliseconds.", false),
		}
	},
	"apigateway_get_integration": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("httpMethod", "HTTP method.", true),
			stringOpt("type", "Type.", false),
			stringOpt("integrationHttpMethod", "Integration http method.", false),
			stringOpt("uri", "Uri.", false),
			stringOpt("credentials", "Credentials.", false),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestTemplates", "Request templates.", false, map[string]any{"type": "string"}),
			stringOpt("passthroughBehavior", "Passthrough behavior.", false),
			stringOpt("contentHandling", "Content handling.", false),
			stringOpt("cacheNamespace", "Cache namespace.", false),
			arrayOpt("cacheKeyParameters", "Cache key parameters.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tlsConfig", "Tls config.", false, map[string]any{}),
			numberOpt("timeoutInMillis", "Timeout in milliseconds.", false),
		}
	},
	"apigateway_delete_integration_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("resourceId", "Resource ID.", true),
			stringOpt("httpMethod", "HTTP method.", true),
			stringOpt("type", "Type.", false),
			stringOpt("integrationHttpMethod", "Integration http method.", false),
			stringOpt("uri", "Uri.", false),
			stringOpt("credentials", "Credentials.", false),
			apigwMapOpt("requestParameters", "Request parameters.", false, map[string]any{"type": "string"}),
			apigwMapOpt("requestTemplates", "Request templates.", false, map[string]any{"type": "string"}),
			stringOpt("passthroughBehavior", "Passthrough behavior.", false),
			stringOpt("contentHandling", "Content handling.", false),
			stringOpt("cacheNamespace", "Cache namespace.", false),
			arrayOpt("cacheKeyParameters", "Cache key parameters.", false, map[string]any{"type": "string"}),
			apigwMapOpt("tlsConfig", "Tls config.", false, map[string]any{}),
			numberOpt("timeoutInMillis", "Timeout in milliseconds.", false),
		}
	},
	"apigateway_create_deployment": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwBoolOpt("cacheClusterEnabled", "Cache cluster enabled.", false),
			stringOpt("cacheClusterSize", "Cache cluster size.", false),
			stringOpt("stageName", "Stage name.", false),
			stringOpt("stageDescription", "Stage description.", false),
			apigwMapOpt("variables", "Stage variables.", false, map[string]any{"type": "string"}),
			apigwMapOpt("canarySettings", "Canary settings.", false, map[string]any{}),
			apigwBoolOpt("tracingEnabled", "Tracing enabled.", false),
		}
	},
	"apigateway_get_deployments": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
		}
	},
	"apigateway_delete_deployment": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("deploymentId", "Deployment ID.", true),
			stringOpt("description", "Description.", false),
			apigwBoolOpt("cacheClusterEnabled", "Cache cluster enabled.", false),
			stringOpt("cacheClusterSize", "Cache cluster size.", false),
			stringOpt("stageName", "Stage name.", false),
			stringOpt("stageDescription", "Stage description.", false),
			apigwMapOpt("variables", "Stage variables.", false, map[string]any{"type": "string"}),
			apigwMapOpt("canarySettings", "Canary settings.", false, map[string]any{}),
			apigwBoolOpt("tracingEnabled", "Tracing enabled.", false),
		}
	},
	"apigateway_create_stage_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			stringOpt("deploymentId", "Deployment ID.", true),
			stringOpt("description", "Description.", false),
			apigwBoolOpt("cacheClusterEnabled", "Cache cluster enabled.", false),
			stringOpt("cacheClusterSize", "Cache cluster size.", false),
			apigwMapOpt("variables", "Stage variables.", false, map[string]any{"type": "string"}),
			stringOpt("documentationVersion", "Documentation version.", false),
			apigwMapOpt("accessLogSettings", "Access log settings.", false, map[string]any{}),
			apigwMapOpt("canarySettings", "Canary settings.", false, map[string]any{}),
			apigwBoolOpt("tracingEnabled", "Tracing enabled.", false),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_get_stages_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
		}
	},
	"apigateway_update_stage_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwBoolOpt("cacheClusterEnabled", "Cache cluster enabled.", false),
			stringOpt("cacheClusterSize", "Cache cluster size.", false),
			stringOpt("documentationVersion", "Documentation version.", false),
			apigwBoolOpt("tracingEnabled", "Tracing enabled.", false),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_delete_stage_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("stageName", "Stage name.", true),
			stringOpt("deploymentId", "Deployment ID.", false),
			stringOpt("description", "Description.", false),
			apigwBoolOpt("cacheClusterEnabled", "Cache cluster enabled.", false),
			stringOpt("cacheClusterSize", "Cache cluster size.", false),
			apigwMapOpt("variables", "Stage variables.", false, map[string]any{"type": "string"}),
			stringOpt("documentationVersion", "Documentation version.", false),
			apigwMapOpt("accessLogSettings", "Access log settings.", false, map[string]any{}),
			apigwMapOpt("canarySettings", "Canary settings.", false, map[string]any{}),
			apigwBoolOpt("tracingEnabled", "Tracing enabled.", false),
			apigwMapOpt("tags", "Tag key/value pairs.", false, map[string]any{"type": "string"}),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_list_authorizers_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
		}
	},
	"apigateway_create_authorizer_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", false),
			stringOpt("name", "Name.", true),
			stringOpt("type", "Type.", true),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentials", "Authorizer credentials.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			stringOpt("identitySource", "Identity source.", false),
			stringOpt("authType", "Auth type.", false),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_get_authorizer_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("type", "Type.", false),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentials", "Authorizer credentials.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			stringOpt("identitySource", "Identity source.", false),
			stringOpt("authType", "Auth type.", false),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_update_authorizer_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentials", "Authorizer credentials.", false),
			stringOpt("identitySource", "Identity source.", false),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_delete_authorizer_v1": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("authorizerId", "Authorizer ID.", true),
			stringOpt("name", "Name.", false),
			stringOpt("type", "Type.", false),
			stringOpt("authorizerUri", "Authorizer uri.", false),
			stringOpt("authorizerCredentials", "Authorizer credentials.", false),
			numberOpt("authorizerResultTtlInSeconds", "Authorizer result ttl in seconds.", false),
			stringOpt("identitySource", "Identity source.", false),
			stringOpt("authType", "Auth type.", false),
			arrayOpt("patchOperations", "Patch operations.", false, map[string]any{"type": "object", "properties": map[string]any{"op": map[string]any{"type": "string"}, "path": map[string]any{"type": "string"}, "value": map[string]any{"type": "string"}, "from": map[string]any{"type": "string"}}, "required": []string{"op"}}),
		}
	},
	"apigateway_get_invoke_url_v1_get": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("restApiId", "API Gateway REST API ID.", true),
			stringOpt("stage", "Stage name.", true),
		}
	},
}

// RegisterAPIGatewayTools registers all API Gateway tool definitions with the MCP server.
// Registration fails if any API Gateway registry tool has no schema or any schema
// has no matching registry tool.
func RegisterAPIGatewayTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(apiGatewayToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "apigateway_") {
			continue
		}
		optsFn, ok := apiGatewayToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		tool := buildTool(spec, optsFn())
		if err := s.RegisterTool(tool); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range apiGatewayToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("API Gateway MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func apigwBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}

func apigwMapOpt(name, description string, required bool, valueSchema map[string]any) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if valueSchema == nil {
		valueSchema = map[string]any{}
	}
	opts = append(opts, mcplib.AdditionalProperties(valueSchema))
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithObject(name, opts...)
}
