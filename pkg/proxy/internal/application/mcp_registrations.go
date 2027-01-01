package application

import (
	"fmt"

	mcpadapter "github.com/my-devstack/mydevstack/pkg/proxy/internal/adapters/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

// mcpServiceRegistration pairs a service's MCP domain registration with its
// transport adapter tool registration.
type mcpServiceRegistration struct {
	service    string
	register   func(*mcpservice.Registry, ports.ProxyService) error
	adapterFor func(*mcpadapter.Server) error
}

// mcpServiceRegistrations is the single source of truth for MCP service
// registrations in NewContainer.
var mcpServiceRegistrations = []mcpServiceRegistration{
	{"S3", mcpservice.RegisterS3, mcpadapter.RegisterS3Tools},
	{"API Gateway", mcpservice.RegisterAPIGateway, mcpadapter.RegisterAPIGatewayTools},
	{"DynamoDB", mcpservice.RegisterDynamoDB, mcpadapter.RegisterDynamoDBTools},
	{"DynamoDB Streams", mcpservice.RegisterDynamoDBStreams, mcpadapter.RegisterDynamoDBStreamsTools},
	{"MSK", mcpservice.RegisterMSK, mcpadapter.RegisterMSKTools},
	{"CloudFormation", mcpservice.RegisterCloudFormation, mcpadapter.RegisterCloudFormationTools},
	{"RDS", mcpservice.RegisterRDS, mcpadapter.RegisterRDSTools},
	{"SNS", mcpservice.RegisterSNS, mcpadapter.RegisterSNSTools},
	{"SSM", mcpservice.RegisterSSM, mcpadapter.RegisterSSMTools},
	{"ECS", mcpservice.RegisterECS, mcpadapter.RegisterECSTools},
	{"VPC", mcpservice.RegisterVPC, mcpadapter.RegisterVPCTools},
	{"IAM", mcpservice.RegisterIAM, mcpadapter.RegisterIAMTools},
	{"EC2", mcpservice.RegisterEC2, mcpadapter.RegisterEC2Tools},
	{"CloudFront", mcpservice.RegisterCloudFront, mcpadapter.RegisterCloudFrontTools},
	{"SQS", mcpservice.RegisterSQS, mcpadapter.RegisterSQSTools},
	{"Secrets Manager", mcpservice.RegisterSecretsManager, mcpadapter.RegisterSecretsManagerTools},
	{"CloudWatch Logs", mcpservice.RegisterCloudWatchLogs, mcpadapter.RegisterCloudWatchLogsTools},
	{"CloudWatch", mcpservice.RegisterCloudWatch, mcpadapter.RegisterCloudWatchTools},
	{"Step Functions", mcpservice.RegisterStepFunctions, mcpadapter.RegisterStepFunctionsTools},
	{"Cognito", mcpservice.RegisterCognito, mcpadapter.RegisterCognitoTools},
	{"Lambda", mcpservice.RegisterLambda, mcpadapter.RegisterLambdaTools},
	{"KMS", mcpservice.RegisterKMS, mcpadapter.RegisterKMSTools},
	{"ElastiCache", mcpservice.RegisterElastiCache, mcpadapter.RegisterElastiCacheTools},
	{"Kinesis", mcpservice.RegisterKinesis, mcpadapter.RegisterKinesisTools},
	{"ECR", mcpservice.RegisterECR, mcpadapter.RegisterECRTools},
	{"OpenSearch", mcpservice.RegisterOpenSearch, mcpadapter.RegisterOpenSearchTools},
	{"SESv2", mcpservice.RegisterSESv2, mcpadapter.RegisterSESv2Tools},
	{"Firehose", mcpservice.RegisterFirehose, mcpadapter.RegisterFirehoseTools},
}

// registerMCPServices registers every service's MCP domain tools and adapter
// tools. Failures are wrapped with the service name.
func registerMCPServices(registry *mcpservice.Registry, proxy ports.ProxyService, server *mcpadapter.Server) error {
	for _, reg := range mcpServiceRegistrations {
		if err := reg.register(registry, proxy); err != nil {
			return fmt.Errorf("register %s MCP tools: %w", reg.service, err)
		}
	}
	for _, reg := range mcpServiceRegistrations {
		if err := reg.adapterFor(server); err != nil {
			return fmt.Errorf("register %s MCP adapter tools: %w", reg.service, err)
		}
	}
	return nil
}
