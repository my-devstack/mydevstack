package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
)

func TestRegisterTools_EmptyRegistryAndMissingSchema(t *testing.T) {
	registrations := []struct {
		service string
		fake    string
		call    func(*Server) error
	}{
		{"S3", "s3_bogus", RegisterS3Tools},
		{"API Gateway", "apigateway_bogus", RegisterAPIGatewayTools},
		{"DynamoDB", "dynamodb_bogus", RegisterDynamoDBTools},
		{"DynamoDB Streams", "dynamodbstreams_bogus", RegisterDynamoDBStreamsTools},
		{"MSK", "msk_bogus", RegisterMSKTools},
		{"CloudFormation", "cloudformation_bogus", RegisterCloudFormationTools},
		{"RDS", "rds_bogus", RegisterRDSTools},
		{"SNS", "sns_bogus", RegisterSNSTools},
		{"SSM", "ssm_bogus", RegisterSSMTools},
		{"ECS", "ecs_bogus", RegisterECSTools},
		{"VPC", "vpc_bogus", RegisterVPCTools},
		{"IAM", "iam_bogus", RegisterIAMTools},
		{"EC2", "ec2_bogus", RegisterEC2Tools},
		{"CloudFront", "cloudfront_bogus", RegisterCloudFrontTools},
		{"SQS", "sqs_bogus", RegisterSQSTools},
		{"Secrets Manager", "secretsmanager_bogus", RegisterSecretsManagerTools},
		{"CloudWatch Logs", "cloudwatchlogs_bogus", RegisterCloudWatchLogsTools},
		{"CloudWatch", "cloudwatch_bogus", RegisterCloudWatchTools},
		{"Step Functions", "stepfunctions_bogus", RegisterStepFunctionsTools},
	}
	handler := func(ctx context.Context, args json.RawMessage) (any, error) { return map[string]any{}, nil }
	for _, reg := range registrations {
		t.Run(reg.service+"/empty_registry", func(t *testing.T) {
			srv := NewServer(mcpservice.NewRegistry(false))
			err := reg.call(srv)
			if err == nil || !strings.Contains(err.Error(), "registration failed") || !strings.Contains(err.Error(), "schema without registry tool") {
				t.Fatalf("error = %v", err)
			}
			if len(srv.ToolNames()) != 0 {
				t.Fatalf("registered tools = %v, want none", srv.ToolNames())
			}
		})
		t.Run(reg.service+"/missing_schema", func(t *testing.T) {
			registry := mcpservice.NewRegistry(false)
			if err := registry.Register(mcpservice.ToolSpec{Name: reg.fake, Handler: handler}); err != nil {
				t.Fatal(err)
			}
			srv := NewServer(registry)
			err := reg.call(srv)
			if err == nil || !strings.Contains(err.Error(), "missing schema for "+reg.fake) {
				t.Fatalf("error = %v", err)
			}
			if len(srv.ToolNames()) != 0 {
				t.Fatalf("registered tools = %v, want none", srv.ToolNames())
			}
		})
	}
}
