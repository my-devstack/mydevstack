package aws

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	cfmocks "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNewCloudFrontAdapter(t *testing.T) {
	adapter := NewCloudFrontAdapter(aws.Config{Region: "us-east-1"}, "http://localhost:4566")
	assert.NotNil(t, adapter)
	assert.IsType(t, &CloudFrontAdapter{}, adapter)
}

func TestCloudFrontAdapter_Delegates(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		setup func(m *cfmocks.CloudFrontClientPort)
		call  func(a *CloudFrontAdapter) error
	}{
		{
			name: "ListDistributions",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().ListDistributions(ctx, &cloudfront.ListDistributionsInput{}).
					Return(&cloudfront.ListDistributionsOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				out, err := a.ListDistributions(ctx, &cloudfront.ListDistributionsInput{})
				if assert.NoError(t, err) {
					assert.NotNil(t, out)
				}
				return err
			},
		},
		{
			name: "GetDistribution",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().GetDistribution(ctx, &cloudfront.GetDistributionInput{Id: aws.String("d")}).
					Return(&cloudfront.GetDistributionOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.GetDistribution(ctx, &cloudfront.GetDistributionInput{Id: aws.String("d")})
				return err
			},
		},
		{
			name: "CreateDistribution",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().CreateDistribution(ctx, &cloudfront.CreateDistributionInput{}).
					Return(&cloudfront.CreateDistributionOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.CreateDistribution(ctx, &cloudfront.CreateDistributionInput{})
				return err
			},
		},
		{
			name: "UpdateDistribution",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().UpdateDistribution(ctx, &cloudfront.UpdateDistributionInput{Id: aws.String("d")}).
					Return(&cloudfront.UpdateDistributionOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.UpdateDistribution(ctx, &cloudfront.UpdateDistributionInput{Id: aws.String("d")})
				return err
			},
		},
		{
			name: "DeleteDistribution",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().DeleteDistribution(ctx, &cloudfront.DeleteDistributionInput{Id: aws.String("d")}).
					Return(&cloudfront.DeleteDistributionOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				return a.DeleteDistribution(ctx, &cloudfront.DeleteDistributionInput{Id: aws.String("d")})
			},
		},
		{
			name: "DeleteDistribution_Error",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().DeleteDistribution(ctx, mock.Anything).
					Return(nil, assert.AnError)
			},
			call: func(a *CloudFrontAdapter) error {
				err := a.DeleteDistribution(ctx, &cloudfront.DeleteDistributionInput{Id: aws.String("d")})
				assert.ErrorIs(t, err, assert.AnError)
				return nil
			},
		},
		{
			name: "GetDistributionConfig",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().GetDistributionConfig(ctx, &cloudfront.GetDistributionConfigInput{Id: aws.String("d")}).
					Return(&cloudfront.GetDistributionConfigOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.GetDistributionConfig(ctx, &cloudfront.GetDistributionConfigInput{Id: aws.String("d")})
				return err
			},
		},
		{
			name: "ListInvalidations",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().ListInvalidations(ctx, &cloudfront.ListInvalidationsInput{DistributionId: aws.String("d")}).
					Return(&cloudfront.ListInvalidationsOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.ListInvalidations(ctx, &cloudfront.ListInvalidationsInput{DistributionId: aws.String("d")})
				return err
			},
		},
		{
			name: "CreateInvalidation",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().CreateInvalidation(ctx, &cloudfront.CreateInvalidationInput{DistributionId: aws.String("d")}).
					Return(&cloudfront.CreateInvalidationOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.CreateInvalidation(ctx, &cloudfront.CreateInvalidationInput{DistributionId: aws.String("d")})
				return err
			},
		},
		{
			name: "ListOriginAccessControls",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().ListOriginAccessControls(ctx, &cloudfront.ListOriginAccessControlsInput{}).
					Return(&cloudfront.ListOriginAccessControlsOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.ListOriginAccessControls(ctx, &cloudfront.ListOriginAccessControlsInput{})
				return err
			},
		},
		{
			name: "CreateOriginAccessControl",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().CreateOriginAccessControl(ctx, &cloudfront.CreateOriginAccessControlInput{}).
					Return(&cloudfront.CreateOriginAccessControlOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.CreateOriginAccessControl(ctx, &cloudfront.CreateOriginAccessControlInput{})
				return err
			},
		},
		{
			name: "GetOriginAccessControl",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().GetOriginAccessControl(ctx, &cloudfront.GetOriginAccessControlInput{Id: aws.String("o")}).
					Return(&cloudfront.GetOriginAccessControlOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				_, err := a.GetOriginAccessControl(ctx, &cloudfront.GetOriginAccessControlInput{Id: aws.String("o")})
				return err
			},
		},
		{
			name: "DeleteOriginAccessControl",
			setup: func(m *cfmocks.CloudFrontClientPort) {
				m.EXPECT().DeleteOriginAccessControl(ctx, &cloudfront.DeleteOriginAccessControlInput{Id: aws.String("o")}).
					Return(&cloudfront.DeleteOriginAccessControlOutput{}, nil)
			},
			call: func(a *CloudFrontAdapter) error {
				return a.DeleteOriginAccessControl(ctx, &cloudfront.DeleteOriginAccessControlInput{Id: aws.String("o")})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := cfmocks.NewCloudFrontClientPort(t)
			tt.setup(mockClient)
			adapter := &CloudFrontAdapter{client: mockClient}
			assert.NoError(t, tt.call(adapter))
		})
	}
}
