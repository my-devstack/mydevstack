package mcp

import (
	"testing"

	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/require"
)

// TestGlobalToolRegistration_AllServices registers the 27 S3 tools plus all
// 394 service tools into one registry/server and asserts the total count and
// global name uniqueness (421 tools, no collisions).
func TestGlobalToolRegistration_AllServices(t *testing.T) {
	registry := mcpservice.NewRegistry(false)
	proxy := mockports.NewProxyService(t)

	registrations := []struct {
		name     string
		register func(*mcpservice.Registry, ports.ProxyService) error
		adapter  func(*Server) error
	}{
		{"S3", mcpservice.RegisterS3, RegisterS3Tools},
		{"API Gateway", mcpservice.RegisterAPIGateway, RegisterAPIGatewayTools},
		{"DynamoDB", mcpservice.RegisterDynamoDB, RegisterDynamoDBTools},
		{"DynamoDB Streams", mcpservice.RegisterDynamoDBStreams, RegisterDynamoDBStreamsTools},
		{"MSK", mcpservice.RegisterMSK, RegisterMSKTools},
		{"CloudFormation", mcpservice.RegisterCloudFormation, RegisterCloudFormationTools},
		{"RDS", mcpservice.RegisterRDS, RegisterRDSTools},
		{"SNS", mcpservice.RegisterSNS, RegisterSNSTools},
		{"SSM", mcpservice.RegisterSSM, RegisterSSMTools},
		{"ECS", mcpservice.RegisterECS, RegisterECSTools},
		{"VPC", mcpservice.RegisterVPC, RegisterVPCTools},
		{"IAM", mcpservice.RegisterIAM, RegisterIAMTools},
		{"EC2", mcpservice.RegisterEC2, RegisterEC2Tools},
		{"CloudFront", mcpservice.RegisterCloudFront, RegisterCloudFrontTools},
		{"SQS", mcpservice.RegisterSQS, RegisterSQSTools},
		{"Secrets Manager", mcpservice.RegisterSecretsManager, RegisterSecretsManagerTools},
		{"CloudWatch Logs", mcpservice.RegisterCloudWatchLogs, RegisterCloudWatchLogsTools},
		{"CloudWatch", mcpservice.RegisterCloudWatch, RegisterCloudWatchTools},
		{"Step Functions", mcpservice.RegisterStepFunctions, RegisterStepFunctionsTools},
		{"Cognito", mcpservice.RegisterCognito, RegisterCognitoTools},
		{"Lambda", mcpservice.RegisterLambda, RegisterLambdaTools},
		{"KMS", mcpservice.RegisterKMS, RegisterKMSTools},
		{"ElastiCache", mcpservice.RegisterElastiCache, RegisterElastiCacheTools},
		{"Kinesis", mcpservice.RegisterKinesis, RegisterKinesisTools},
		{"ECR", mcpservice.RegisterECR, RegisterECRTools},
		{"OpenSearch", mcpservice.RegisterOpenSearch, RegisterOpenSearchTools},
		{"SESv2", mcpservice.RegisterSESv2, RegisterSESv2Tools},
		{"Firehose", mcpservice.RegisterFirehose, RegisterFirehoseTools},
	}
	for _, reg := range registrations {
		require.NoError(t, reg.register(registry, proxy), "register %s MCP tools", reg.name)
	}

	srv := NewServer(registry)
	for _, reg := range registrations {
		require.NoError(t, reg.adapter(srv), "register %s MCP adapter tools", reg.name)
	}

	const wantTotal = 421 // 27 S3 + 125 batch 1 + 135 batch 2 + 123 batch 3 + 11 Firehose
	names := srv.ToolNames()
	require.Len(t, names, wantTotal)

	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		_, dup := seen[name]
		require.False(t, dup, "duplicate tool name %q", name)
		seen[name] = struct{}{}
	}

	// Registry and server must agree on the exact tool set.
	registered := registry.Tools()
	require.Len(t, registered, wantTotal)
	for _, spec := range registered {
		_, ok := seen[spec.Name]
		require.True(t, ok, "registry tool %q missing from server schema", spec.Name)
	}
}
