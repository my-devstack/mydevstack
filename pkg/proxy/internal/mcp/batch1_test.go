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

// batch1Services maps each batch-1 OpenAPI spec file to its MCP tool prefix.
var batch1Services = []struct {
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
}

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

func TestBatch1_Coverage_AllServicesMatchSpecs(t *testing.T) {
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
	for _, svc := range batch1Services {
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

	if total != 125 {
		t.Fatalf("total spec tools = %d, want 125", total)
	}
	if len(tools) != total {
		t.Fatalf("registered tools = %d, want %d", len(tools), total)
	}
	for name := range byName {
		if _, ok := expected[name]; !ok {
			t.Errorf("extra registered tool %q not present in any batch-1 spec", name)
		}
	}
}

func TestBatch1_GlobalUniquenessWithS3(t *testing.T) {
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
	} {
		require.NoError(t, register(registry, proxy))
	}

	tools := registry.Tools()
	const wantTotal = 152 // 27 S3 + 125 batch 1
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

func TestBatch1_ServiceRegistrationCounts(t *testing.T) {
	proxy := mockports.NewProxyService(t)

	cases := []struct {
		name     string
		prefix   string
		count    int
		register func(*Registry) error
	}{
		{"apigateway", "apigateway", 53, func(r *Registry) error { return RegisterAPIGateway(r, proxy) }},
		{"dynamodb", "dynamodb", 16, func(r *Registry) error { return RegisterDynamoDB(r, proxy) }},
		{"dynamodbstreams", "dynamodbstreams", 4, func(r *Registry) error { return RegisterDynamoDBStreams(r, proxy) }},
		{"msk", "msk", 5, func(r *Registry) error { return RegisterMSK(r, proxy) }},
		{"cloudformation", "cloudformation", 6, func(r *Registry) error { return RegisterCloudFormation(r, proxy) }},
		{"rds", "rds", 7, func(r *Registry) error { return RegisterRDS(r, proxy) }},
		{"sns", "sns", 8, func(r *Registry) error { return RegisterSNS(r, proxy) }},
		{"ssm", "ssm", 9, func(r *Registry) error { return RegisterSSM(r, proxy) }},
		{"ecs", "ecs", 17, func(r *Registry) error { return RegisterECS(r, proxy) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg := NewRegistry(false)
			require.NoError(t, tc.register(reg))
			tools := reg.Tools()
			require.Len(t, tools, tc.count)
			prefix := tc.prefix + "_"
			for _, tool := range tools {
				require.Contains(t, tool.Name, prefix, "tool %q missing prefix %q", tool.Name, prefix)
			}
		})
	}
}
