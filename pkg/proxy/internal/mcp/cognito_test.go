package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type CognitoTestProxy struct {
	ports.ProxyService
	port ports.CognitoPort
}

func (p *CognitoTestProxy) Cognito() ports.CognitoPort { return p.port }
func (p *CognitoTestProxy) Region() string             { return "us-east-1" }

func newCognitoTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.CognitoPort) {
	t.Helper()
	port := mockports.NewCognitoPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterCognito(reg, &CognitoTestProxy{port: port}))
	return reg, port
}

func TestCognito_Registration(t *testing.T) {
	reg, _ := newCognitoTestRegistry(t, false)
	want := []string{
		"cognito_list_user_pools",
		"cognito_create_user_pool",
		"cognito_describe_user_pool",
		"cognito_delete_user_pool",
		"cognito_update_user_pool",
		"cognito_cognito_list_users",
		"cognito_admin_create_user",
		"cognito_admin_get_user",
		"cognito_admin_update_user_attributes",
		"cognito_admin_delete_user",
		"cognito_cognito_list_groups",
		"cognito_cognito_create_group",
		"cognito_cognito_get_group",
		"cognito_update_group",
		"cognito_cognito_delete_group",
		"cognito_list_user_pool_clients",
		"cognito_create_user_pool_client",
		"cognito_describe_user_pool_client",
		"cognito_update_user_pool_client",
		"cognito_delete_user_pool_client",
		"cognito_admin_add_user_to_group",
		"cognito_admin_list_groups_for_user",
		"cognito_admin_remove_user_from_group",
		"cognito_cognito_list_users_in_group",
		"cognito_admin_set_user_password",
		"cognito_list_resource_servers",
		"cognito_create_resource_server",
		"cognito_describe_resource_server",
		"cognito_delete_resource_server",
		"cognito_cognito_list_tags_for_resource",
		"cognito_cognito_update_tags",
		"cognito_initiate_auth",
		"cognito_admin_initiate_auth",
		"cognito_respond_to_auth_challenge",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"cognito_list_user_pools": true, "cognito_create_user_pool": false, "cognito_describe_user_pool": true, "cognito_delete_user_pool": false, "cognito_update_user_pool": false, "cognito_cognito_list_users": true, "cognito_admin_create_user": false, "cognito_admin_get_user": true, "cognito_admin_update_user_attributes": false, "cognito_admin_delete_user": false, "cognito_cognito_list_groups": true, "cognito_cognito_create_group": false, "cognito_cognito_get_group": true, "cognito_update_group": false, "cognito_cognito_delete_group": false, "cognito_list_user_pool_clients": true, "cognito_create_user_pool_client": false, "cognito_describe_user_pool_client": true, "cognito_update_user_pool_client": false, "cognito_delete_user_pool_client": false, "cognito_admin_add_user_to_group": false, "cognito_admin_list_groups_for_user": true, "cognito_admin_remove_user_from_group": false, "cognito_cognito_list_users_in_group": true, "cognito_admin_set_user_password": false, "cognito_list_resource_servers": true, "cognito_create_resource_server": false, "cognito_describe_resource_server": true, "cognito_delete_resource_server": false, "cognito_cognito_list_tags_for_resource": true, "cognito_cognito_update_tags": false, "cognito_initiate_auth": false, "cognito_admin_initiate_auth": false, "cognito_respond_to_auth_challenge": false}
	wantDestructive := map[string]bool{"cognito_list_user_pools": false, "cognito_create_user_pool": false, "cognito_describe_user_pool": false, "cognito_delete_user_pool": true, "cognito_update_user_pool": false, "cognito_cognito_list_users": false, "cognito_admin_create_user": false, "cognito_admin_get_user": false, "cognito_admin_update_user_attributes": false, "cognito_admin_delete_user": true, "cognito_cognito_list_groups": false, "cognito_cognito_create_group": false, "cognito_cognito_get_group": false, "cognito_update_group": false, "cognito_cognito_delete_group": true, "cognito_list_user_pool_clients": false, "cognito_create_user_pool_client": false, "cognito_describe_user_pool_client": false, "cognito_update_user_pool_client": false, "cognito_delete_user_pool_client": true, "cognito_admin_add_user_to_group": false, "cognito_admin_list_groups_for_user": false, "cognito_admin_remove_user_from_group": true, "cognito_cognito_list_users_in_group": false, "cognito_admin_set_user_password": false, "cognito_list_resource_servers": false, "cognito_create_resource_server": false, "cognito_describe_resource_server": false, "cognito_delete_resource_server": true, "cognito_cognito_list_tags_for_resource": false, "cognito_cognito_update_tags": false, "cognito_initiate_auth": false, "cognito_admin_initiate_auth": false, "cognito_respond_to_auth_challenge": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestCognito_Validation(t *testing.T) {
	reg, _ := newCognitoTestRegistry(t, false)
	_, err := callTool(t, reg, "cognito_list_user_pools", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "cognito_describe_user_pool", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "userPoolId is required")
	_, err = callTool(t, reg, "cognito_list_user_pools", `{"maxResults":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "maxResults must be positive")
}

func TestCognito_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newCognitoTestRegistry(t, false)
	port.Mock.On("ListUserPools", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "cognito_list_user_pools", `{"maxResults":10,"nextToken":"tok"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListUserPools", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "cognito_list_user_pools", `{"maxResults":10,"nextToken":"tok"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestCognito_ReadOnlyMode(t *testing.T) {
	reg, port := newCognitoTestRegistry(t, true)
	for _, def := range cognitoOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("cognito", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListUserPools", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "cognito_list_user_pools", `{"maxResults":10,"nextToken":"tok"}`)
	require.NoError(t, err)
}

func TestCognito_ReadWriteDestructive(t *testing.T) {
	reg, port := newCognitoTestRegistry(t, false)
	port.EXPECT().ListUserPools(mock.Anything, mock.MatchedBy(func(in *cip.ListUserPoolsInput) bool {
		return aws.ToInt32(in.MaxResults) == 10 && aws.ToString(in.NextToken) == "tok"
	})).Return(&cip.ListUserPoolsOutput{NextToken: aws.String("next")}, nil).Once()
	res, err := callTool(t, reg, "cognito_list_user_pools", `{"maxResults":10,"nextToken":"tok"}`)
	require.NoError(t, err)
	require.Equal(t, "next", asJSONMap(t, res)["NextToken"])

	port.EXPECT().CreateUserPool(mock.Anything, mock.MatchedBy(func(in *cip.CreateUserPoolInput) bool {
		return aws.ToString(in.PoolName) == "alpha"
	})).Return(&cip.CreateUserPoolOutput{}, nil).Once()
	_, err = callTool(t, reg, "cognito_create_user_pool", `{"poolName":"alpha"}`)
	require.NoError(t, err)

	port.EXPECT().DeleteUserPool(mock.Anything, mock.MatchedBy(func(in *cip.DeleteUserPoolInput) bool {
		return aws.ToString(in.UserPoolId) == "pool-1"
	})).Return(&cip.DeleteUserPoolOutput{}, nil).Once()
	_, err = callTool(t, reg, "cognito_delete_user_pool", `{"userPoolId":"pool-1"}`)
	require.NoError(t, err)
}

func TestCognito_Quirks(t *testing.T) {
	reg, port := newCognitoTestRegistry(t, false)
	for _, name := range []string{"cognito_cognito_list_users", "cognito_cognito_list_groups", "cognito_cognito_update_tags"} {
		_, ok := reg.Tool(name)
		require.True(t, ok, "missing mixed-opId tool %q", name)
	}
	for _, name := range []string{"cognito_initiate_auth", "cognito_admin_initiate_auth", "cognito_respond_to_auth_challenge"} {
		spec, ok := reg.Tool(name)
		require.True(t, ok, "missing auth tool %q", name)
		require.False(t, spec.ReadOnly, "auth tool %q must be mutating", name)
	}
	port.EXPECT().ListTagsForResource(mock.Anything, mock.MatchedBy(func(in *cip.ListTagsForResourceInput) bool {
		return aws.ToString(in.ResourceArn) == "arn:aws:cognito-idp:us-east-1:000000000000:userpool/p1"
	})).Return(&cip.ListTagsForResourceOutput{Tags: map[string]string{"env": "dev"}}, nil).Once()
	res, err := callTool(t, reg, "cognito_cognito_list_tags_for_resource", `{"userPoolId":"p1"}`)
	require.NoError(t, err)
	require.Equal(t, "dev", asJSONMap(t, res)["Tags"].(map[string]any)["env"])

	port.EXPECT().TagResource(mock.Anything, mock.MatchedBy(func(in *cip.TagResourceInput) bool {
		return aws.ToString(in.ResourceArn) == "arn:aws:cognito-idp:us-east-1:000000000000:userpool/p1" && in.Tags["a"] == "1"
	})).Return(&cip.TagResourceOutput{}, nil).Once()
	port.EXPECT().UntagResource(mock.Anything, mock.MatchedBy(func(in *cip.UntagResourceInput) bool {
		return aws.ToString(in.ResourceArn) == "arn:aws:cognito-idp:us-east-1:000000000000:userpool/p1" && len(in.TagKeys) == 1 && in.TagKeys[0] == "b"
	})).Return(&cip.UntagResourceOutput{}, nil).Once()
	res, err = callTool(t, reg, "cognito_cognito_update_tags", `{"userPoolId":"p1","tags":{"a":"1"},"removedKeys":["b"]}`)
	require.NoError(t, err)
	require.Equal(t, "Tags updated successfully", asJSONMap(t, res)["message"])
}
