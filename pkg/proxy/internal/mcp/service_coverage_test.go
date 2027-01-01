package mcp

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

// serviceSpecs maps each OpenAPI spec file to its MCP tool prefix.
var serviceSpecs = []struct {
	prefix string
	spec   string
	count  int
}{
	{"apigateway", "apigateway.yaml", 53},
	{"dynamodb", "dynamodb.yaml", 16},
	{"dynamodbstreams", "dynamodb-streams.yaml", 4},
	{"msk", "msk.yaml", 5},
	{"cloudformation", "cloudformation.yaml", 6},
	{"rds", "rds.yaml", 7},
	{"sns", "sns.yaml", 8},
	{"ssm", "ssm.yaml", 9},
	{"ecs", "ecs.yaml", 17},
	{"vpc", "vpc.yaml", 32},
	{"iam", "iam.yaml", 29},
	{"ec2", "ec2.yaml", 14},
	{"cloudfront", "cloudfront.yaml", 10},
	{"sqs", "sqs.yaml", 10},
	{"secretsmanager", "secrets-manager.yaml", 10},
	{"cloudwatchlogs", "cloudwatch-logs.yaml", 10},
	{"cloudwatch", "cloudwatch.yaml", 10},
	{"stepfunctions", "step-functions.yaml", 10},
	{"cognito", "cognito.yaml", 34},
	{"sesv2", "sesv2.yaml", 17},
	{"kinesis", "kinesis.yaml", 15},
	{"lambda", "lambda.yaml", 12},
	{"kms", "kms.yaml", 12},
	{"elasticache", "elasticache.yaml", 12},
	{"ecr", "ecr.yaml", 11},
	{"opensearch", "opensearch.yaml", 10},
	{"firehose", "firehose.yaml", 11},
}

// batch2ServiceSpecs are the B-31 service specs (exact batch total 135).
var batch2ServiceSpecs = serviceSpecs[9:18]

// batch3ServiceSpecs are the B-32 service specs (exact batch total 123).
var batch3ServiceSpecs = serviceSpecs[18:26]

func operationIDsFromSpec(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	var doc any
	require.NoError(t, yaml.Unmarshal(data, &doc))

	var ids []string
	var walk func(v any)
	walk = func(v any) {
		switch node := v.(type) {
		case map[string]any:
			for key, value := range node {
				if key == "operationId" {
					if s, ok := value.(string); ok {
						ids = append(ids, s)
					}
					continue
				}
				walk(value)
			}
		case []any:
			for _, item := range node {
				walk(item)
			}
		}
	}
	walk(doc)
	sort.Strings(ids)
	return ids
}

func TestServiceCoverage_AllSpecsMatch(t *testing.T) {
	registry := NewRegistry(false)
	proxy := mockports.NewProxyService(t)

	require.NoError(t, RegisterAPIGateway(registry, proxy))
	require.NoError(t, RegisterDynamoDB(registry, proxy))
	require.NoError(t, RegisterDynamoDBStreams(registry, proxy))
	require.NoError(t, RegisterMSK(registry, proxy))
	require.NoError(t, RegisterCloudFormation(registry, proxy))
	require.NoError(t, RegisterRDS(registry, proxy))
	require.NoError(t, RegisterSNS(registry, proxy))
	require.NoError(t, RegisterSSM(registry, proxy))
	require.NoError(t, RegisterECS(registry, proxy))
	require.NoError(t, RegisterVPC(registry, proxy))
	require.NoError(t, RegisterIAM(registry, proxy))
	require.NoError(t, RegisterEC2(registry, proxy))
	require.NoError(t, RegisterCloudFront(registry, proxy))
	require.NoError(t, RegisterSQS(registry, proxy))
	require.NoError(t, RegisterSecretsManager(registry, proxy))
	require.NoError(t, RegisterCloudWatchLogs(registry, proxy))
	require.NoError(t, RegisterCloudWatch(registry, proxy))
	require.NoError(t, RegisterStepFunctions(registry, proxy))
	require.NoError(t, RegisterCognito(registry, proxy))
	require.NoError(t, RegisterSESv2(registry, proxy))
	require.NoError(t, RegisterKinesis(registry, proxy))
	require.NoError(t, RegisterLambda(registry, proxy))
	require.NoError(t, RegisterKMS(registry, proxy))
	require.NoError(t, RegisterElastiCache(registry, proxy))
	require.NoError(t, RegisterECR(registry, proxy))
	require.NoError(t, RegisterOpenSearch(registry, proxy))
	require.NoError(t, RegisterFirehose(registry, proxy))

	tools := registry.Tools()
	byName := make(map[string]ToolSpec, len(tools))
	for _, spec := range tools {
		if _, dup := byName[spec.Name]; dup {
			t.Fatalf("duplicate tool name %q", spec.Name)
		}
		byName[spec.Name] = spec
	}

	expected := make(map[string]string)
	total := 0
	for _, svc := range serviceSpecs {
		specPath := filepath.Join("..", "..", "..", "api", "services", svc.spec)
		ids := operationIDsFromSpec(t, specPath)
		if len(ids) != svc.count {
			t.Fatalf("%s: parsed %d operationIds, want %d", svc.spec, len(ids), svc.count)
		}
		total += len(ids)
		for _, id := range ids {
			name := NamespacedToolName(svc.prefix, id)
			if prev, dup := expected[name]; dup {
				t.Fatalf("duplicate expected tool %q (from %s and %s)", name, prev, svc.spec)
			}
			expected[name] = svc.spec
			if _, ok := byName[name]; !ok {
				t.Errorf("%s: missing tool %q for operationId %q", svc.spec, name, id)
			}
		}
	}

	if total != 394 {
		t.Fatalf("total spec tools = %d, want 394 (125 batch 1 + 135 batch 2 + 123 batch 3 + 11 Firehose B-37)", total)
	}
	if len(tools) != total {
		t.Fatalf("registered tools = %d, want %d", len(tools), total)
	}
	for name := range byName {
		if _, ok := expected[name]; !ok {
			t.Errorf("extra registered tool %q not present in any service spec", name)
		}
	}
}

func TestGlobalToolUniquenessWithS3(t *testing.T) {
	registry := NewRegistry(false)
	proxy := mockports.NewProxyService(t)

	require.NoError(t, RegisterS3(registry, proxy))
	for _, register := range []func(*Registry, ports.ProxyService) error{
		RegisterAPIGateway,
		RegisterDynamoDB,
		RegisterDynamoDBStreams,
		RegisterMSK,
		RegisterCloudFormation,
		RegisterRDS,
		RegisterSNS,
		RegisterSSM,
		RegisterECS,
		RegisterVPC,
		RegisterIAM,
		RegisterEC2,
		RegisterCloudFront,
		RegisterSQS,
		RegisterSecretsManager,
		RegisterCloudWatchLogs,
		RegisterCloudWatch,
		RegisterStepFunctions,
		RegisterCognito,
		RegisterSESv2,
		RegisterKinesis,
		RegisterLambda,
		RegisterKMS,
		RegisterElastiCache,
		RegisterECR,
		RegisterOpenSearch,
		RegisterFirehose,
	} {
		require.NoError(t, register(registry, proxy))
	}

	tools := registry.Tools()
	const wantTotal = 421 // 27 S3 + 125 batch 1 + 135 batch 2 + 123 batch 3 + 11 Firehose
	if len(tools) != wantTotal {
		t.Fatalf("registered tools = %d, want %d", len(tools), wantTotal)
	}
	seen := make(map[string]struct{}, len(tools))
	for _, spec := range tools {
		if _, dup := seen[spec.Name]; dup {
			t.Fatalf("duplicate tool name %q", spec.Name)
		}
		seen[spec.Name] = struct{}{}
	}
}

func TestBatch2ServiceCoverage_Exact135(t *testing.T) {
	registry := NewRegistry(false)
	proxy := mockports.NewProxyService(t)
	for _, register := range []func(*Registry, ports.ProxyService) error{
		RegisterVPC, RegisterIAM, RegisterEC2, RegisterCloudFront, RegisterSQS,
		RegisterSecretsManager, RegisterCloudWatchLogs, RegisterCloudWatch, RegisterStepFunctions,
	} {
		require.NoError(t, register(registry, proxy))
	}
	batchTotal := 0
	for _, svc := range batch2ServiceSpecs {
		specPath := filepath.Join("..", "..", "..", "api", "services", svc.spec)
		ids := operationIDsFromSpec(t, specPath)
		if len(ids) != svc.count {
			t.Fatalf("%s: parsed %d operationIds, want %d", svc.spec, len(ids), svc.count)
		}
		batchTotal += len(ids)
	}
	if batchTotal != 135 {
		t.Fatalf("batch 2 spec tools = %d, want 135", batchTotal)
	}
	if len(registry.Tools()) != 135 {
		t.Fatalf("batch 2 registered tools = %d, want 135", len(registry.Tools()))
	}
}

func TestBatch3ServiceCoverage_Exact123(t *testing.T) {
	registry := NewRegistry(false)
	proxy := mockports.NewProxyService(t)
	for _, register := range []func(*Registry, ports.ProxyService) error{
		RegisterCognito, RegisterSESv2, RegisterKinesis, RegisterLambda,
		RegisterKMS, RegisterElastiCache, RegisterECR, RegisterOpenSearch,
	} {
		require.NoError(t, register(registry, proxy))
	}
	batchTotal := 0
	for _, svc := range batch3ServiceSpecs {
		specPath := filepath.Join("..", "..", "..", "api", "services", svc.spec)
		ids := operationIDsFromSpec(t, specPath)
		if len(ids) != svc.count {
			t.Fatalf("%s: parsed %d operationIds, want %d", svc.spec, len(ids), svc.count)
		}
		batchTotal += len(ids)
	}
	if batchTotal != 123 {
		t.Fatalf("batch 3 spec tools = %d, want 123", batchTotal)
	}
	if len(registry.Tools()) != 123 {
		t.Fatalf("batch 3 registered tools = %d, want 123", len(registry.Tools()))
	}
}
