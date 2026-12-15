package httphandlers

import (
	"net/http"
	"testing"

	configloader "github.com/my-devstack/mydevstack/pkg/proxy/internal/config"
	"github.com/stretchr/testify/assert"
)

// ---------------------------------------------------------------------------
// Handler tests for handleElastiCache
// ---------------------------------------------------------------------------

func TestHandleElastiCache(t *testing.T) {
	t.Parallel()

	cfg := &configloader.Config{
		AWS: configloader.AWSProxyConfig{
			Endpoint: "http://127.0.0.1:1",
		},
	}
	svc := createMockSvc(t, cfg)
	versionSvc := createTestVersionService(t)
	handler := createHandler(svc, versionSvc)
	r := setupTestRouter(handler)

	t.Run("valid body endpoint unreachable returns 500", func(t *testing.T) {
		w := performRequest(r, "GET", "/elasticache/cache-clusters", []byte(`{"CacheClusterId":"test"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("invalid body endpoint unreachable returns 500", func(t *testing.T) {
		w := performRequest(r, "GET", "/elasticache/cache-clusters", []byte(`{invalid`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestHandleElastiCache_Routes(t *testing.T) {
	t.Parallel()

	cfg := &configloader.Config{
		AWS: configloader.AWSProxyConfig{
			Endpoint: "http://127.0.0.1:1",
		},
	}
	svc := createMockSvc(t, cfg)
	handler := createHandler(svc, createTestVersionService(t))
	r := setupTestRouter(handler)

	tests := []struct {
		name   string
		method string
		path   string
		body   []byte
	}{
		{name: "CreateCacheCluster", method: "POST", path: "/elasticache/cache-clusters", body: []byte(`{"CacheClusterId":"c1"}`)},
		{name: "DeleteCacheCluster", method: "DELETE", path: "/elasticache/cache-clusters/c1"},
		{name: "DescribeReplicationGroups", method: "GET", path: "/elasticache/replication-groups"},
		{name: "CreateReplicationGroup", method: "POST", path: "/elasticache/replication-groups", body: []byte(`{"ReplicationGroupId":"rg1"}`)},
		{name: "DeleteReplicationGroup", method: "DELETE", path: "/elasticache/replication-groups/rg1"},
		{name: "DescribeCacheParameterGroups", method: "GET", path: "/elasticache/cache-parameter-groups"},
		{name: "DescribeCacheParameters", method: "GET", path: "/elasticache/cache-parameters"},
		{name: "DescribeCacheSubnetGroups", method: "GET", path: "/elasticache/cache-subnet-groups"},
		{name: "DescribeCacheSecurityGroups", method: "GET", path: "/elasticache/cache-security-groups"},
		{name: "DescribeSnapshots", method: "GET", path: "/elasticache/snapshots"},
		{name: "DescribeUpdateActions", method: "GET", path: "/elasticache/update-actions"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := performRequest(r, tt.method, tt.path, tt.body)
			assert.Equal(t, http.StatusInternalServerError, w.Code, "body=%s", w.Body.String())
		})
	}
}
