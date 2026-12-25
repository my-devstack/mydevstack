package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	cftypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCloudFront_Builders(t *testing.T) {
	_, err := buildCFOrigins(nil)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "origins is required")

	_, err = buildCFOrigins([]cfOriginArg{{}})
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "origins[0].domainName is required")

	_, err = buildCFDefaultCacheBehavior(nil, nil)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "defaultCacheBehavior.targetOriginId is required")

	origins, err := buildCFOrigins([]cfOriginArg{
		{Id: "o1", DomainName: "a.example.com", OriginPath: "/p", OriginAccessControlId: "oac", S3OriginConfig: &struct {
			OriginAccessIdentity string `json:"originAccessIdentity,omitempty"`
		}{OriginAccessIdentity: "id"}},
		{DomainName: "b.example.com", CustomOriginConfig: &struct {
			HTTPPort             int32  `json:"httpPort,omitempty"`
			HTTPSPort            int32  `json:"httpsPort,omitempty"`
			OriginProtocolPolicy string `json:"originProtocolPolicy,omitempty"`
		}{HTTPPort: 80, HTTPSPort: 443, OriginProtocolPolicy: "https-only"}},
		{DomainName: "c.example.com"},
	})
	require.NoError(t, err)
	require.Equal(t, int32(3), aws.ToInt32(origins.Quantity))
	require.Equal(t, "o1", aws.ToString(origins.Items[0].Id))
	require.Equal(t, "/p", aws.ToString(origins.Items[0].OriginPath))
	require.Equal(t, "https-only", string(origins.Items[1].CustomOriginConfig.OriginProtocolPolicy))
	require.Equal(t, "origin-2", aws.ToString(origins.Items[2].Id))
	require.Equal(t, "", aws.ToString(origins.Items[2].S3OriginConfig.OriginAccessIdentity))

	dcb, err := buildCFDefaultCacheBehavior(nil, []cfOriginArg{{DomainName: "a"}})
	require.NoError(t, err)
	require.Equal(t, "origin-0", aws.ToString(dcb.TargetOriginId))
	require.Equal(t, int32(2), aws.ToInt32(dcb.AllowedMethods.Quantity))
	require.True(t, aws.ToBool(dcb.Compress))

	compress := false
	dcb, err = buildCFDefaultCacheBehavior(&cfDefaultCacheBehaviorArg{
		TargetOriginId:       "o1",
		ViewerProtocolPolicy: "allow-all",
		CachePolicyId:        "cp-1",
		AllowedMethods:       []string{"GET", "POST"},
		Compress:             &compress,
	}, []cfOriginArg{{Id: "ignored", DomainName: "a"}})
	require.NoError(t, err)
	require.Equal(t, "o1", aws.ToString(dcb.TargetOriginId))
	require.Equal(t, "cp-1", aws.ToString(dcb.CachePolicyId))
	require.False(t, aws.ToBool(dcb.Compress))
	require.Equal(t, 2, len(dcb.AllowedMethods.Items))

	enabled := false
	cfg, err := buildCFDistributionConfig(&cfDistributionArgs{
		Comment:              "c",
		Enabled:              &enabled,
		DefaultRootObject:    "index.html",
		Origins:              []cfOriginArg{{DomainName: "a.example.com"}},
		DefaultCacheBehavior: &cfDefaultCacheBehaviorArg{},
		PriceClass:           "PriceClass_All",
		Aliases:              []string{"www.example.com"},
	})
	require.NoError(t, err)
	require.False(t, aws.ToBool(cfg.Enabled))
	require.Equal(t, "PriceClass_All", string(cfg.PriceClass))
	require.Equal(t, "index.html", aws.ToString(cfg.DefaultRootObject))
	require.Equal(t, int32(1), aws.ToInt32(cfg.Aliases.Quantity))
}

func TestCloudFront_Handlers(t *testing.T) {
	reg, port := newCloudFrontTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"cloudfront_create_distribution", `{}`, "origins is required"},
		{"cloudfront_create_distribution", `{"origins":[{}]}`, "origins[0].domainName is required"},
		{"cloudfront_get_distribution", `{}`, "distributionId is required"},
		{"cloudfront_update_distribution", `{}`, "distributionId is required"},
		{"cloudfront_delete_distribution", `{}`, "distributionId is required"},
		{"cloudfront_list_invalidations", `{}`, "distributionId is required"},
		{"cloudfront_create_invalidation", `{}`, "distributionId is required"},
		{"cloudfront_create_invalidation", `{"distributionId":"d1"}`, "paths is required"},
		{"cloudfront_create_invalidation", `{"distributionId":"d1","paths":["/a",""]}`, "paths[1] must not be empty"},
		{"cloudfront_create_origin_access_control", `{}`, "originAccessControlConfig is required"},
		{"cloudfront_create_origin_access_control", `{"originAccessControlConfig":{"name":"n"}}`, "requires name, signingBehavior and signingProtocol"},
		{"cloudfront_delete_origin_access_control", `{}`, "originAccessControlId is required"},
	}
	for _, tc := range validation {
		t.Run("invalid_"+tc.name+"_"+tc.want, func(t *testing.T) {
			_, err := callTool(t, reg, tc.name, tc.args)
			require.Error(t, err)
			require.Contains(t, ErrorText(err), tc.want)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindInvalidArguments, toolErr.Kind)
		})
	}

	t.Run("list distributions pagination", func(t *testing.T) {
		port.EXPECT().ListDistributions(mock.Anything, mock.MatchedBy(func(in *cloudfront.ListDistributionsInput) bool {
			return aws.ToString(in.Marker) == "m1" && aws.ToInt32(in.MaxItems) == 5
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_list_distributions", `{"marker":"m1","maxItems":5}`)
		require.NoError(t, err)
	})

	t.Run("create distribution shapes config", func(t *testing.T) {
		port.EXPECT().CreateDistribution(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateDistributionInput) bool {
			return in.DistributionConfig != nil &&
				len(in.DistributionConfig.Origins.Items) == 1 &&
				aws.ToString(in.DistributionConfig.Origins.Items[0].DomainName) == "a.example.com" &&
				aws.ToBool(in.DistributionConfig.Enabled)
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_create_distribution", `{"comment":"c","defaultRootObject":"index.html","aliases":["www.example.com"],"origins":[{"domainName":"a.example.com"}],"defaultCacheBehavior":{"viewerProtocolPolicy":"allow-all"}}`)
		require.NoError(t, err)
	})

	t.Run("get distribution", func(t *testing.T) {
		port.EXPECT().GetDistribution(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_get_distribution", `{"distributionId":"d1"}`)
		require.NoError(t, err)
	})

	t.Run("update distribution found and missing config", func(t *testing.T) {
		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_update_distribution", `{"distributionId":"d1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "config not found")

		enabled := false
		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(&cloudfront.GetDistributionConfigOutput{
			ETag: aws.String("etag-1"),
			DistributionConfig: &cftypes.DistributionConfig{
				CallerReference: aws.String("ref"),
				Enabled:         aws.Bool(true),
				Origins:         &cftypes.Origins{Quantity: aws.Int32(1)},
			},
		}, nil).Once()
		port.EXPECT().UpdateDistribution(mock.Anything, mock.MatchedBy(func(in *cloudfront.UpdateDistributionInput) bool {
			return aws.ToString(in.IfMatch) == "etag-1" &&
				in.DistributionConfig != nil &&
				!aws.ToBool(in.DistributionConfig.Enabled) &&
				aws.ToString(in.DistributionConfig.Comment) == "new" &&
				aws.ToString(in.DistributionConfig.DefaultRootObject) == "index.html" &&
				string(in.DistributionConfig.PriceClass) == "PriceClass_All" &&
				len(in.DistributionConfig.Aliases.Items) == 1 &&
				len(in.DistributionConfig.Origins.Items) == 1
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudfront_update_distribution", `{"distributionId":"d1","comment":"new","enabled":false,"defaultRootObject":"index.html","origins":[{"domainName":"a.example.com"}],"defaultCacheBehavior":{"targetOriginId":"o1"},"priceClass":"PriceClass_All","aliases":["www.example.com"]}`)
		require.NoError(t, err)
		_ = enabled

		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(&cloudfront.GetDistributionConfigOutput{}, nil).Once()
		_, err = callTool(t, reg, "cloudfront_update_distribution", `{"distributionId":"d1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "config not found")
	})

	t.Run("delete distribution disabled and enabled branches", func(t *testing.T) {
		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_delete_distribution", `{"distributionId":"d1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "config not found")

		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(&cloudfront.GetDistributionConfigOutput{
			ETag:               aws.String("e1"),
			DistributionConfig: &cftypes.DistributionConfig{Enabled: aws.Bool(false)},
		}, nil).Once()
		port.EXPECT().DeleteDistribution(mock.Anything, mock.MatchedBy(func(in *cloudfront.DeleteDistributionInput) bool {
			return aws.ToString(in.IfMatch) == "e1"
		})).Return(nil).Once()
		result, err := callTool(t, reg, "cloudfront_delete_distribution", `{"distributionId":"d1"}`)
		require.NoError(t, err)
		require.Equal(t, true, asJSONMap(t, result)["deleted"])

		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(&cloudfront.GetDistributionConfigOutput{
			ETag:               aws.String("e2"),
			DistributionConfig: &cftypes.DistributionConfig{Enabled: aws.Bool(true)},
		}, nil).Once()
		port.EXPECT().UpdateDistribution(mock.Anything, mock.Anything).Return(nil, nil).Once()
		port.EXPECT().GetDistributionConfig(mock.Anything, mock.Anything).Return(&cloudfront.GetDistributionConfigOutput{
			ETag:               aws.String("e3"),
			DistributionConfig: &cftypes.DistributionConfig{Enabled: aws.Bool(false)},
		}, nil).Once()
		port.EXPECT().DeleteDistribution(mock.Anything, mock.MatchedBy(func(in *cloudfront.DeleteDistributionInput) bool {
			return aws.ToString(in.IfMatch) == "e3"
		})).Return(nil).Once()
		_, err = callTool(t, reg, "cloudfront_delete_distribution", `{"distributionId":"d1"}`)
		require.NoError(t, err)
	})

	t.Run("list invalidations success", func(t *testing.T) {
		port.EXPECT().ListInvalidations(mock.Anything, mock.MatchedBy(func(in *cloudfront.ListInvalidationsInput) bool {
			return aws.ToString(in.DistributionId) == "d1" && aws.ToString(in.Marker) == "m" && aws.ToInt32(in.MaxItems) == 3
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_list_invalidations", `{"distributionId":"d1","marker":"m","maxItems":3}`)
		require.NoError(t, err)
	})

	t.Run("create invalidation success and caller reference", func(t *testing.T) {
		port.EXPECT().CreateInvalidation(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateInvalidationInput) bool {
			return len(in.InvalidationBatch.Paths.Items) == 2 && aws.ToString(in.InvalidationBatch.CallerReference) == "ref"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_create_invalidation", `{"distributionId":"d1","paths":["/a","/b"],"callerReference":"ref"}`)
		require.NoError(t, err)

		port.EXPECT().CreateInvalidation(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateInvalidationInput) bool {
			return aws.ToString(in.InvalidationBatch.CallerReference) != ""
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudfront_create_invalidation", `{"distributionId":"d1","paths":["/*"]}`)
		require.NoError(t, err)
	})

	t.Run("list origin access controls", func(t *testing.T) {
		port.EXPECT().ListOriginAccessControls(mock.Anything, mock.MatchedBy(func(in *cloudfront.ListOriginAccessControlsInput) bool {
			return aws.ToString(in.Marker) == "m" && aws.ToInt32(in.MaxItems) == 4
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_list_origin_access_controls", `{"marker":"m","maxItems":4}`)
		require.NoError(t, err)
	})

	t.Run("create origin access control defaults and explicit type", func(t *testing.T) {
		port.EXPECT().CreateOriginAccessControl(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateOriginAccessControlInput) bool {
			return in.OriginAccessControlConfig != nil &&
				string(in.OriginAccessControlConfig.OriginAccessControlOriginType) == "s3"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "cloudfront_create_origin_access_control", `{"originAccessControlConfig":{"name":"n","signingBehavior":"always","signingProtocol":"sigv4"}}`)
		require.NoError(t, err)

		port.EXPECT().CreateOriginAccessControl(mock.Anything, mock.MatchedBy(func(in *cloudfront.CreateOriginAccessControlInput) bool {
			return string(in.OriginAccessControlConfig.OriginAccessControlOriginType) == "mediastore" &&
				aws.ToString(in.OriginAccessControlConfig.Description) == "desc"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "cloudfront_create_origin_access_control", `{"originAccessControlConfig":{"name":"n","description":"desc","signingBehavior":"never","signingProtocol":"sigv4","originAccessControlOriginType":"mediastore"}}`)
		require.NoError(t, err)
	})

	t.Run("delete origin access control", func(t *testing.T) {
		port.EXPECT().GetOriginAccessControl(mock.Anything, mock.Anything).Return(nil, nil).Once()
		port.EXPECT().DeleteOriginAccessControl(mock.Anything, mock.MatchedBy(func(in *cloudfront.DeleteOriginAccessControlInput) bool {
			return in.IfMatch == nil
		})).Return(nil).Once()
		result, err := callTool(t, reg, "cloudfront_delete_origin_access_control", `{"originAccessControlId":"oac-1"}`)
		require.NoError(t, err)
		require.Equal(t, true, asJSONMap(t, result)["deleted"])

		port.EXPECT().GetOriginAccessControl(mock.Anything, mock.Anything).Return(&cloudfront.GetOriginAccessControlOutput{
			ETag: aws.String("etag-oac"),
		}, nil).Once()
		port.EXPECT().DeleteOriginAccessControl(mock.Anything, mock.MatchedBy(func(in *cloudfront.DeleteOriginAccessControlInput) bool {
			return aws.ToString(in.IfMatch) == "etag-oac"
		})).Return(nil).Once()
		_, err = callTool(t, reg, "cloudfront_delete_origin_access_control", `{"originAccessControlId":"oac-1"}`)
		require.NoError(t, err)
	})
}
