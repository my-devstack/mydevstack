package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	cftypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newCloudFrontTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.CloudFrontPort) {
	t.Helper()
	port := mockports.NewCloudFrontPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterCloudFront(reg, &mcpAllTestProxy{cf: port}))
	return reg, port
}

func TestCloudFront_RegistrationAndTools(t *testing.T) {
	reg, port := newCloudFrontTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 10)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	require.True(t, byName["cloudfront_list_distributions"].ReadOnly)
	require.True(t, byName["cloudfront_delete_distribution"].Destructive)
	require.True(t, byName["cloudfront_delete_origin_access_control"].Destructive)
	require.False(t, byName["cloudfront_create_invalidation"].ReadOnly)

	t.Run("list pagination and upstream error", func(t *testing.T) {
		port.EXPECT().ListDistributions(mock.Anything, mock.MatchedBy(func(in *cloudfront.ListDistributionsInput) bool {
			return aws.ToString(in.Marker) == "m1" && aws.ToInt32(in.MaxItems) == 5
		})).Return(&cloudfront.ListDistributionsOutput{
			DistributionList: &cftypes.DistributionList{Quantity: aws.Int32(1)},
		}, nil)
		_, err := callTool(t, reg, "cloudfront_list_distributions", `{"marker":"m1","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().ListDistributions(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "cloudfront_list_distributions", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("create invalidation validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "cloudfront_create_invalidation", `{"distributionId":"dist-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "paths is required")
		port.EXPECT().CreateInvalidation(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateInvalidationInput) bool {
			return aws.ToString(in.DistributionId) == "dist-1" &&
				in.InvalidationBatch != nil && len(in.InvalidationBatch.Paths.Items) == 1 &&
				in.InvalidationBatch.Paths.Items[0] == "/*"
		})).Return(&cloudfront.CreateInvalidationOutput{}, nil)
		_, err = callTool(t, reg, "cloudfront_create_invalidation", `{"distributionId":"dist-1","paths":["/*"]}`)
		require.NoError(t, err)
	})

	t.Run("read-only blocks create distribution", func(t *testing.T) {
		ro, _ := newCloudFrontTestRegistry(t, true)
		_, err := callTool(t, ro, "cloudfront_create_distribution", `{"origins":[{"domainName":"example.s3.amazonaws.com"}]}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}
