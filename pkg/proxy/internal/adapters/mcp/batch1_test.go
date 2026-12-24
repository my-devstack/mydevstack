package mcp

import (
	"testing"

	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/require"
)

// TestGlobalToolRegistration_AllBatchServicesAndS3 registers the 27 S3 tools
// plus all 125 batch-1 tools into one registry/server and asserts the total
// count and global name uniqueness (152 tools, no collisions).
func TestGlobalToolRegistration_AllBatchServicesAndS3(t *testing.T) {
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
	}
	for _, reg := range registrations {
		require.NoError(t, reg.register(registry, proxy), "register %s MCP tools", reg.name)
	}

	srv := NewServer(registry)
	for _, reg := range registrations {
		require.NoError(t, reg.adapter(srv), "register %s MCP adapter tools", reg.name)
	}

	const wantTotal = 152 // 27 S3 + 125 batch 1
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
