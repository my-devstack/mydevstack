package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newIAMTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.IAMPort) {
	t.Helper()
	port := mockports.NewIAMPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterIAM(reg, &mcpAllTestProxy{iam: port}))
	return reg, port
}

func TestIAM_RegistrationAndTools(t *testing.T) {
	reg, port := newIAMTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 29)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	require.True(t, byName["iam_list_users"].ReadOnly)
	require.True(t, byName["iam_list_policies_or_get_by_arn"].ReadOnly)
	require.True(t, byName["iam_list_users_for_group"].ReadOnly)
	require.True(t, byName["iam_delete_user"].Destructive)
	require.True(t, byName["iam_detach_role_policy"].Destructive)
	require.Equal(t, "listPoliciesOrGetByArn", byName["iam_list_policies_or_get_by_arn"].OperationID)

	t.Run("list pagination and upstream error", func(t *testing.T) {
		port.EXPECT().ListUsers(mock.Anything, mock.MatchedBy(func(in *iam.ListUsersInput) bool {
			return aws.ToString(in.Marker) == "tok" && aws.ToInt32(in.MaxItems) == 15
		})).Return(&iam.ListUsersOutput{
			Users:       []iamtypes.User{{UserName: aws.String("test-user")}},
			Marker:      aws.String("next"),
			IsTruncated: true,
		}, nil)
		result, err := callTool(t, reg, "iam_list_users", `{"marker":"tok","maxItems":15}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["Marker"])

		port.EXPECT().ListUsers(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "iam_list_users", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("combined policies list and get by arn", func(t *testing.T) {
		port.EXPECT().ListPolicies(mock.Anything, mock.MatchedBy(func(in *iam.ListPoliciesInput) bool {
			return aws.ToString(in.Marker) == "tok"
		})).Return(&iam.ListPoliciesOutput{Policies: []iamtypes.Policy{{PolicyName: aws.String("p")}}}, nil)
		result, err := callTool(t, reg, "iam_list_policies_or_get_by_arn", `{"marker":"tok"}`)
		require.NoError(t, err)
		require.Equal(t, "p", asJSONMap(t, result)["Policies"].([]any)[0].(map[string]any)["PolicyName"])

		port.EXPECT().GetPolicy(mock.Anything, mock.MatchedBy(func(in *iam.GetPolicyInput) bool {
			return aws.ToString(in.PolicyArn) == "arn:policy"
		})).Return(&iam.GetPolicyOutput{Policy: &iamtypes.Policy{PolicyName: aws.String("p")}}, nil)
		_, err = callTool(t, reg, "iam_list_policies_or_get_by_arn", `{"policyArn":"arn:policy"}`)
		require.NoError(t, err)
	})

	t.Run("listUsersForGroup uses GetGroup shaping", func(t *testing.T) {
		port.EXPECT().GetGroup(mock.Anything, mock.MatchedBy(func(in *iam.GetGroupInput) bool {
			return aws.ToString(in.GroupName) == "test-group"
		})).Return(&iam.GetGroupOutput{
			Users: []iamtypes.User{{UserName: aws.String("u1")}},
		}, nil)
		result, err := callTool(t, reg, "iam_list_users_for_group", `{"groupName":"test-group"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Users"].([]any), 1)
	})

	t.Run("create user validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "iam_create_user", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "userName is required")
		port.EXPECT().CreateUser(mock.Anything, mock.MatchedBy(func(in *iam.CreateUserInput) bool {
			return aws.ToString(in.UserName) == "test-user"
		})).Return(&iam.CreateUserOutput{User: &iamtypes.User{UserName: aws.String("test-user")}}, nil)
		_, err = callTool(t, reg, "iam_create_user", `{"userName":"test-user"}`)
		require.NoError(t, err)
	})

	t.Run("read-only blocks delete user", func(t *testing.T) {
		ro, _ := newIAMTestRegistry(t, true)
		_, err := callTool(t, ro, "iam_delete_user", `{"userName":"test-user"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}

func TestIAM_ListUsersForGroupNilOutputSafe(t *testing.T) {
	reg, port := newIAMTestRegistry(t, false)
	port.EXPECT().GetGroup(mock.Anything, mock.Anything).Return(nil, nil)
	result, err := callTool(t, reg, "iam_list_users_for_group", `{"groupName":"test-group"}`)
	require.NoError(t, err)
	m := asJSONMap(t, result)
	require.Empty(t, m["Users"])
	require.Equal(t, false, m["IsTruncated"])
	require.Equal(t, "", m["Marker"])
}
