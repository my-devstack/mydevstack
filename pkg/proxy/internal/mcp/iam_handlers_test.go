package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestIAM_Handlers(t *testing.T) {
	reg, port := newIAMTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"iam_create_user", `{}`, "userName is required"},
		{"iam_get_user", `{}`, "userName is required"},
		{"iam_delete_user", `{}`, "userName is required"},
		{"iam_delete_access_key", `{}`, "accessKeyId is required"},
		{"iam_update_access_key_status", `{}`, "accessKeyId is required"},
		{"iam_update_access_key_status", `{"accessKeyId":"AKIA"}`, "status is required"},
		{"iam_create_role", `{}`, "roleName is required"},
		{"iam_create_role", `{"roleName":"r"}`, "assumeRolePolicyDocument is required"},
		{"iam_get_role", `{}`, "roleName is required"},
		{"iam_delete_role", `{}`, "roleName is required"},
		{"iam_attach_role_policy", `{}`, "roleName and policyArn are required"},
		{"iam_list_attached_role_policies", `{}`, "roleName is required"},
		{"iam_detach_role_policy", `{}`, "roleName and policyArn are required"},
		{"iam_get_role_policy", `{}`, "roleName and policyName are required"},
		{"iam_list_role_policies", `{}`, "roleName is required"},
		{"iam_create_policy", `{}`, "policyName is required"},
		{"iam_create_policy", `{"policyName":"p"}`, "policyDocument is required"},
		{"iam_delete_policy", `{}`, "policyArn is required"},
		{"iam_create_group", `{}`, "groupName is required"},
		{"iam_get_group", `{}`, "groupName is required"},
		{"iam_delete_group", `{}`, "groupName is required"},
		{"iam_add_user_to_group", `{}`, "groupName and userName are required"},
		{"iam_list_users_for_group", `{}`, "groupName is required"},
		{"iam_remove_user_from_group", `{}`, "groupName and userName are required"},
		{"iam_list_groups_for_user", `{}`, "userName is required"},
		{"iam_list_user_policies", `{}`, "userName is required"},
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

	t.Run("success handlers", func(t *testing.T) {
		port.EXPECT().ListUsers(mock.Anything, mock.MatchedBy(func(in *iam.ListUsersInput) bool {
			return aws.ToString(in.PathPrefix) == "/" && aws.ToString(in.Marker) == "tok" && aws.ToInt32(in.MaxItems) == 10
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "iam_list_users", `{"pathPrefix":"/","marker":"tok","maxItems":10}`)
		require.NoError(t, err)

		port.EXPECT().CreateUser(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_create_user", `{"userName":"alice","path":"/dev/"}`)
		require.NoError(t, err)

		port.EXPECT().GetUser(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_get_user", `{"userName":"alice"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteUser(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_delete_user", `{"userName":"alice"}`)
		require.NoError(t, err)

		port.EXPECT().CreateAccessKey(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_create_access_key", `{"userName":"alice"}`)
		require.NoError(t, err)

		port.EXPECT().ListAccessKeys(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_access_keys", `{"userName":"alice","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().DeleteAccessKey(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_delete_access_key", `{"userName":"alice","accessKeyId":"AKIA"}`)
		require.NoError(t, err)

		port.EXPECT().UpdateAccessKeyStatus(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_update_access_key_status", `{"userName":"alice","accessKeyId":"AKIA","status":"Inactive"}`)
		require.NoError(t, err)

		port.EXPECT().ListRoles(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_roles", `{"pathPrefix":"/","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateRole(mock.Anything, mock.MatchedBy(func(in *iam.CreateRoleInput) bool {
			return aws.ToString(in.RoleName) == "role1" && aws.ToString(in.AssumeRolePolicyDocument) == "{}" && aws.ToInt32(in.MaxSessionDuration) == 3600
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_create_role", `{"roleName":"role1","assumeRolePolicyDocument":"{}","path":"/","description":"d","maxSessionDuration":3600}`)
		require.NoError(t, err)

		port.EXPECT().GetRole(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_get_role", `{"roleName":"role1"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteRole(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_delete_role", `{"roleName":"role1"}`)
		require.NoError(t, err)

		port.EXPECT().AttachRolePolicy(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_attach_role_policy", `{"roleName":"role1","policyArn":"arn:policy"}`)
		require.NoError(t, err)

		port.EXPECT().ListAttachedRolePolicies(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_attached_role_policies", `{"roleName":"role1","pathPrefix":"/","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().DetachRolePolicy(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_detach_role_policy", `{"roleName":"role1","policyArn":"arn:policy"}`)
		require.NoError(t, err)

		port.EXPECT().GetRolePolicy(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_get_role_policy", `{"roleName":"role1","policyName":"inline"}`)
		require.NoError(t, err)

		port.EXPECT().ListRolePolicies(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_role_policies", `{"roleName":"role1","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().ListPolicies(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_policies_or_get_by_arn", `{"pathPrefix":"/","scope":"Local","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().CreatePolicy(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_create_policy", `{"policyName":"p1","policyDocument":"{}","path":"/","description":"d"}`)
		require.NoError(t, err)

		port.EXPECT().DeletePolicy(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_delete_policy", `{"policyArn":"arn:policy"}`)
		require.NoError(t, err)

		port.EXPECT().CreateGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_create_group", `{"groupName":"g1","path":"/"}`)
		require.NoError(t, err)

		port.EXPECT().ListGroups(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_groups", `{"pathPrefix":"/","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().GetGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_get_group", `{"groupName":"g1","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().DeleteGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_delete_group", `{"groupName":"g1"}`)
		require.NoError(t, err)

		port.EXPECT().AddUserToGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_add_user_to_group", `{"groupName":"g1","userName":"alice"}`)
		require.NoError(t, err)

		port.EXPECT().GetGroup(mock.Anything, mock.Anything).Return(&iam.GetGroupOutput{
			Users: []iamtypes.User{{UserName: aws.String("alice")}},
		}, nil).Once()
		_, err = callTool(t, reg, "iam_list_users_for_group", `{"groupName":"g1","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().RemoveUserFromGroup(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_remove_user_from_group", `{"groupName":"g1","userName":"alice"}`)
		require.NoError(t, err)

		port.EXPECT().ListGroupsForUser(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_groups_for_user", `{"userName":"alice","marker":"tok","maxItems":5}`)
		require.NoError(t, err)

		port.EXPECT().ListUserPolicies(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "iam_list_user_policies", `{"userName":"alice","marker":"tok","maxItems":5}`)
		require.NoError(t, err)
	})
}
