package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	ecrtypes "github.com/aws/aws-sdk-go-v2/service/ecr/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type ECRTestProxy struct {
	ports.ProxyService
	port ports.ECRPort
}

func (p *ECRTestProxy) ECR() ports.ECRPort { return p.port }
func (p *ECRTestProxy) Region() string     { return "us-east-1" }

func newECRTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.ECRPort) {
	t.Helper()
	port := mockports.NewECRPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterECR(reg, &ECRTestProxy{port: port}))
	return reg, port
}

func TestECR_Registration(t *testing.T) {
	reg, _ := newECRTestRegistry(t, false)
	want := []string{
		"ecr_describe_repositories",
		"ecr_create_repository",
		"ecr_describe_repository",
		"ecr_delete_repository",
		"ecr_get_authorization_token",
		"ecr_list_images",
		"ecr_describe_images",
		"ecr_batch_get_image",
		"ecr_batch_delete_image",
		"ecr_list_tags_for_resource",
		"ecr_update_tags",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"ecr_describe_repositories": true, "ecr_create_repository": false, "ecr_describe_repository": true, "ecr_delete_repository": false, "ecr_get_authorization_token": true, "ecr_list_images": true, "ecr_describe_images": true, "ecr_batch_get_image": true, "ecr_batch_delete_image": false, "ecr_list_tags_for_resource": true, "ecr_update_tags": false}
	wantDestructive := map[string]bool{"ecr_describe_repositories": false, "ecr_create_repository": false, "ecr_describe_repository": false, "ecr_delete_repository": true, "ecr_get_authorization_token": false, "ecr_list_images": false, "ecr_describe_images": false, "ecr_batch_get_image": false, "ecr_batch_delete_image": true, "ecr_list_tags_for_resource": false, "ecr_update_tags": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestECR_Validation(t *testing.T) {
	reg, _ := newECRTestRegistry(t, false)
	_, err := callTool(t, reg, "ecr_describe_repositories", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "ecr_create_repository", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "repositoryName is required")
	_, err = callTool(t, reg, "ecr_describe_repositories", `{"maxResults":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "maxResults must be positive")
}

func TestECR_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newECRTestRegistry(t, false)
	port.Mock.On("DescribeRepositories", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "ecr_describe_repositories", `{"maxResults":5,"nextToken":"t"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("DescribeRepositories", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "ecr_describe_repositories", `{"maxResults":5,"nextToken":"t"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestECR_ReadOnlyMode(t *testing.T) {
	reg, port := newECRTestRegistry(t, true)
	for _, def := range ecrOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("ecr", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("DescribeRepositories", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "ecr_describe_repositories", `{"maxResults":5,"nextToken":"t"}`)
	require.NoError(t, err)
}

func TestECR_ReadWriteDestructive(t *testing.T) {
	reg, port := newECRTestRegistry(t, false)
	port.EXPECT().DescribeRepositories(mock.Anything, mock.MatchedBy(func(in *ecr.DescribeRepositoriesInput) bool {
		return aws.ToInt32(in.MaxResults) == 5 && aws.ToString(in.NextToken) == "t"
	})).Return(&ecr.DescribeRepositoriesOutput{NextToken: aws.String("next")}, nil).Once()
	res, err := callTool(t, reg, "ecr_describe_repositories", `{"maxResults":5,"nextToken":"t"}`)
	require.NoError(t, err)
	require.Equal(t, "next", asJSONMap(t, res)["NextToken"])

	port.EXPECT().CreateRepository(mock.Anything, mock.MatchedBy(func(in *ecr.CreateRepositoryInput) bool {
		return aws.ToString(in.RepositoryName) == "repo"
	})).Return(&ecr.CreateRepositoryOutput{}, nil).Once()
	_, err = callTool(t, reg, "ecr_create_repository", `{"repositoryName":"repo"}`)
	require.NoError(t, err)

	port.EXPECT().DeleteRepository(mock.Anything, mock.MatchedBy(func(in *ecr.DeleteRepositoryInput) bool {
		return aws.ToString(in.RepositoryName) == "repo"
	})).Return(&ecr.DeleteRepositoryOutput{}, nil).Once()
	_, err = callTool(t, reg, "ecr_delete_repository", `{"repositoryName":"repo"}`)
	require.NoError(t, err)
}

func TestECR_CustomQuirks(t *testing.T) {
	reg, port := newECRTestRegistry(t, false)
	port.EXPECT().DescribeRepositories(mock.Anything, mock.MatchedBy(func(in *ecr.DescribeRepositoriesInput) bool {
		return len(in.RepositoryNames) == 1 && in.RepositoryNames[0] == "team/*"
	})).Return(&ecr.DescribeRepositoriesOutput{}, nil).Once()
	_, err := callTool(t, reg, "ecr_describe_repository", `{"repositoryName":"team/*"}`)
	require.NoError(t, err)

	port.EXPECT().ListTagsForResource(mock.Anything, mock.MatchedBy(func(in *ecr.ListTagsForResourceInput) bool {
		return aws.ToString(in.ResourceArn) == "arn:aws:ecr:us-east-1:000000000000:repository/repo"
	})).Return(&ecr.ListTagsForResourceOutput{}, nil).Once()
	_, err = callTool(t, reg, "ecr_list_tags_for_resource", `{"repositoryName":"repo"}`)
	require.NoError(t, err)

	port.EXPECT().TagResource(mock.Anything, mock.MatchedBy(func(in *ecr.TagResourceInput) bool {
		return aws.ToString(in.ResourceArn) == "arn:aws:ecr:us-east-1:000000000000:repository/repo" &&
			len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "a" && aws.ToString(in.Tags[0].Value) == "1"
	})).Return(&ecr.TagResourceOutput{}, nil).Once()
	port.EXPECT().UntagResource(mock.Anything, mock.MatchedBy(func(in *ecr.UntagResourceInput) bool {
		return aws.ToString(in.ResourceArn) == "arn:aws:ecr:us-east-1:000000000000:repository/repo" && len(in.TagKeys) == 1 && in.TagKeys[0] == "b"
	})).Return(&ecr.UntagResourceOutput{}, nil).Once()
	res, err := callTool(t, reg, "ecr_update_tags", `{"repositoryName":"repo","tags":{"a":"1"},"removedKeys":["b"]}`)
	require.NoError(t, err)
	require.Equal(t, "Tags updated successfully", asJSONMap(t, res)["message"])
	_ = ecrtypes.Tag{}
}
