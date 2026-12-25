package application

import (
	"errors"
	"testing"

	mcpadapter "github.com/my-devstack/mydevstack/pkg/proxy/internal/adapters/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterMCPServices_ServiceRegistrationError(t *testing.T) {
	orig := mcpServiceRegistrations
	t.Cleanup(func() { mcpServiceRegistrations = orig })

	boom := errors.New("boom")
	mcpServiceRegistrations = []mcpServiceRegistration{
		{
			service:    "Broken",
			register:   func(*mcpservice.Registry, ports.ProxyService) error { return boom },
			adapterFor: func(*mcpadapter.Server) error { return nil },
		},
	}

	reg := mcpservice.NewRegistry(false)
	server := mcpadapter.NewServer(reg)

	err := registerMCPServices(reg, nil, server)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "register Broken MCP tools")
	assert.ErrorIs(t, err, boom)
}

func TestRegisterMCPServices_AdapterRegistrationError(t *testing.T) {
	orig := mcpServiceRegistrations
	t.Cleanup(func() { mcpServiceRegistrations = orig })

	boom := errors.New("adapter boom")
	mcpServiceRegistrations = []mcpServiceRegistration{
		{
			service:    "Broken",
			register:   func(*mcpservice.Registry, ports.ProxyService) error { return nil },
			adapterFor: func(*mcpadapter.Server) error { return boom },
		},
	}

	reg := mcpservice.NewRegistry(false)
	server := mcpadapter.NewServer(reg)

	err := registerMCPServices(reg, nil, server)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "register Broken MCP adapter tools")
	assert.ErrorIs(t, err, boom)
}

func TestMCPServiceRegistrations_S3FirstAndUnique(t *testing.T) {
	assert.Len(t, mcpServiceRegistrations, 27)
	assert.Equal(t, "S3", mcpServiceRegistrations[0].service)

	seen := map[string]bool{}
	for _, reg := range mcpServiceRegistrations {
		require.NotEmpty(t, reg.service)
		require.NotNil(t, reg.register)
		require.NotNil(t, reg.adapterFor)
		assert.False(t, seen[reg.service], "duplicate service %q", reg.service)
		seen[reg.service] = true
	}
}
