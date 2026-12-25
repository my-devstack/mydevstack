package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestCloudFrontAdapter(t *testing.T) {
	port := mockports.NewCloudFrontPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{cf: port}, mcpservice.RegisterCloudFront, RegisterCloudFrontTools)
	if len(srv.ToolNames()) != 10 {
		t.Fatalf("registered tools = %d, want 10", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	assertRequired(t, byName["cloudfront_get_distribution"], "distributionId")
	assertRequired(t, byName["cloudfront_create_invalidation"], "distributionId", "paths")
	if !*byName["cloudfront_delete_distribution"].Annotations.DestructiveHint {
		t.Error("delete distribution should be destructive")
	}

	port.EXPECT().ListDistributions(mock.Anything, mock.MatchedBy(func(in *cloudfront.ListDistributionsInput) bool {
		return aws.ToString(in.Marker) == "m1" && aws.ToInt32(in.MaxItems) == 5
	})).Return(&cloudfront.ListDistributionsOutput{}, nil)
	adapterJSONMap(t, srv.Invoke(t.Context(), "cloudfront_list_distributions", map[string]any{"marker": "m1", "maxItems": 5}))

	port.EXPECT().CreateInvalidation(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateInvalidationInput) bool {
		return aws.ToString(in.DistributionId) == "dist-1" && len(in.InvalidationBatch.Paths.Items) == 1
	})).Return(&cloudfront.CreateInvalidationOutput{}, nil)
	adapterJSONMap(t, srv.Invoke(t.Context(), "cloudfront_create_invalidation", map[string]any{"distributionId": "dist-1", "paths": []any{"/*"}}))

	res := srv.Invoke(t.Context(), "cloudfront_create_invalidation", map[string]any{"distributionId": "dist-1"})
	if !res.IsError || resultText(res) != `tool "cloudfront_create_invalidation": invalid arguments: paths is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	port.EXPECT().ListDistributions(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "cloudfront_list_distributions", map[string]any{})
	if !res.IsError || resultText(res) != `tool "cloudfront_list_distributions": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{cf: port}, mcpservice.RegisterCloudFront, RegisterCloudFrontTools)
	res = roSrv.Invoke(t.Context(), "cloudfront_delete_distribution", map[string]any{"distributionId": "dist-1"})
	if !res.IsError || resultText(res) != `tool "cloudfront_delete_distribution": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
