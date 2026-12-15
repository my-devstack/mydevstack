package aws

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/ecr/types"
	ecrmocks "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNewECRAdapter(t *testing.T) {
	adapter := NewECRAdapter(aws.Config{Region: "us-east-1"}, "http://localhost:4566")
	assert.NotNil(t, adapter)
	assert.IsType(t, &ECRAdapter{}, adapter)
}

func TestECRAdapter_Delegates(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		setup func(m *ecrmocks.ECRClientPort)
		call  func(a *ECRAdapter) error
	}{
		{
			name: "CreateRepository",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().CreateRepository(ctx, &ecr.CreateRepositoryInput{RepositoryName: aws.String("repo")}).
					Return(&ecr.CreateRepositoryOutput{Repository: &types.Repository{RepositoryName: aws.String("repo")}}, nil)
			},
			call: func(a *ECRAdapter) error {
				out, err := a.CreateRepository(ctx, &ecr.CreateRepositoryInput{RepositoryName: aws.String("repo")})
				if assert.NoError(t, err) {
					assert.Equal(t, "repo", aws.ToString(out.Repository.RepositoryName))
				}
				return err
			},
		},
		{
			name: "DescribeRepositories",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().DescribeRepositories(ctx, &ecr.DescribeRepositoriesInput{}).
					Return(&ecr.DescribeRepositoriesOutput{Repositories: []types.Repository{{RepositoryName: aws.String("repo")}}}, nil)
			},
			call: func(a *ECRAdapter) error {
				out, err := a.DescribeRepositories(ctx, &ecr.DescribeRepositoriesInput{})
				if assert.NoError(t, err) {
					assert.Len(t, out.Repositories, 1)
				}
				return err
			},
		},
		{
			name: "DeleteRepository",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().DeleteRepository(ctx, &ecr.DeleteRepositoryInput{RepositoryName: aws.String("repo")}).
					Return(&ecr.DeleteRepositoryOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.DeleteRepository(ctx, &ecr.DeleteRepositoryInput{RepositoryName: aws.String("repo")})
				return err
			},
		},
		{
			name: "GetAuthorizationToken",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().GetAuthorizationToken(ctx, &ecr.GetAuthorizationTokenInput{}).
					Return(&ecr.GetAuthorizationTokenOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.GetAuthorizationToken(ctx, &ecr.GetAuthorizationTokenInput{})
				return err
			},
		},
		{
			name: "ListImages",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().ListImages(ctx, &ecr.ListImagesInput{RepositoryName: aws.String("repo")}).
					Return(&ecr.ListImagesOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.ListImages(ctx, &ecr.ListImagesInput{RepositoryName: aws.String("repo")})
				return err
			},
		},
		{
			name: "DescribeImages",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().DescribeImages(ctx, &ecr.DescribeImagesInput{RepositoryName: aws.String("repo")}).
					Return(&ecr.DescribeImagesOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.DescribeImages(ctx, &ecr.DescribeImagesInput{RepositoryName: aws.String("repo")})
				return err
			},
		},
		{
			name: "BatchGetImage",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().BatchGetImage(ctx, &ecr.BatchGetImageInput{RepositoryName: aws.String("repo")}).
					Return(&ecr.BatchGetImageOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.BatchGetImage(ctx, &ecr.BatchGetImageInput{RepositoryName: aws.String("repo")})
				return err
			},
		},
		{
			name: "BatchDeleteImage",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().BatchDeleteImage(ctx, &ecr.BatchDeleteImageInput{RepositoryName: aws.String("repo")}).
					Return(&ecr.BatchDeleteImageOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.BatchDeleteImage(ctx, &ecr.BatchDeleteImageInput{RepositoryName: aws.String("repo")})
				return err
			},
		},
		{
			name: "TagResource",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().TagResource(ctx, &ecr.TagResourceInput{ResourceArn: aws.String("arn:repo")}).
					Return(&ecr.TagResourceOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.TagResource(ctx, &ecr.TagResourceInput{ResourceArn: aws.String("arn:repo")})
				return err
			},
		},
		{
			name: "UntagResource",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().UntagResource(ctx, &ecr.UntagResourceInput{ResourceArn: aws.String("arn:repo")}).
					Return(&ecr.UntagResourceOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.UntagResource(ctx, &ecr.UntagResourceInput{ResourceArn: aws.String("arn:repo")})
				return err
			},
		},
		{
			name: "ListTagsForResource",
			setup: func(m *ecrmocks.ECRClientPort) {
				m.EXPECT().ListTagsForResource(ctx, &ecr.ListTagsForResourceInput{ResourceArn: aws.String("arn:repo")}).
					Return(&ecr.ListTagsForResourceOutput{}, nil)
			},
			call: func(a *ECRAdapter) error {
				_, err := a.ListTagsForResource(ctx, &ecr.ListTagsForResourceInput{ResourceArn: aws.String("arn:repo")})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := ecrmocks.NewECRClientPort(t)
			tt.setup(mockClient)
			adapter := &ECRAdapter{client: mockClient}
			assert.NoError(t, tt.call(adapter))
		})
	}
}

func TestECRAdapter_PropagatesError(t *testing.T) {
	ctx := context.Background()
	wantErr := assert.AnError
	mockClient := ecrmocks.NewECRClientPort(t)
	mockClient.EXPECT().CreateRepository(ctx, mock.Anything).Return(nil, wantErr)

	adapter := &ECRAdapter{client: mockClient}
	out, err := adapter.CreateRepository(ctx, &ecr.CreateRepositoryInput{})

	assert.Nil(t, out)
	assert.ErrorIs(t, err, wantErr)
}
