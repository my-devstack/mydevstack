package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newSecretsTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.SecretsManagerPort) {
	t.Helper()
	port := mockports.NewSecretsManagerPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterSecretsManager(reg, &mcpAllTestProxy{sm: port}))
	return reg, port
}

func TestSecretsManager_RegistrationAndTools(t *testing.T) {
	reg, port := newSecretsTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 10)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	for _, name := range []string{"secretsmanager_list_secrets", "secretsmanager_describe_secret", "secretsmanager_get_secret_value", "secretsmanager_get_random_password_get"} {
		require.True(t, byName[name].ReadOnly, name)
	}
	require.True(t, byName["secretsmanager_delete_secret"].Destructive)
	require.True(t, byName["secretsmanager_create_secret"].OperationID == "createSecret")
	require.True(t, byName["secretsmanager_get_random_password_get"].OperationID == "getRandomPasswordGET")

	t.Run("list pagination and upstream error", func(t *testing.T) {
		port.EXPECT().ListSecrets(mock.Anything, mock.MatchedBy(func(in *secretsmanager.ListSecretsInput) bool {
			return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 10
		})).Return(&secretsmanager.ListSecretsOutput{NextToken: aws.String("next")}, nil)
		result, err := callTool(t, reg, "secretsmanager_list_secrets", `{"nextToken":"tok","maxResults":10}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])

		port.EXPECT().ListSecrets(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "secretsmanager_list_secrets", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("get random password quirk and create validation", func(t *testing.T) {
		port.EXPECT().GetRandomPassword(mock.Anything, mock.MatchedBy(func(in *secretsmanager.GetRandomPasswordInput) bool {
			return aws.ToInt64(in.PasswordLength) == 20
		})).Return(&secretsmanager.GetRandomPasswordOutput{RandomPassword: aws.String("secret")}, nil)
		result, err := callTool(t, reg, "secretsmanager_get_random_password_get", `{"passwordLength":20}`)
		require.NoError(t, err)
		require.Equal(t, "secret", asJSONMap(t, result)["RandomPassword"])

		_, err = callTool(t, reg, "secretsmanager_create_secret", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
		port.EXPECT().CreateSecret(mock.Anything, mock.MatchedBy(func(in *secretsmanager.CreateSecretInput) bool {
			return aws.ToString(in.Name) == "test-secret" && aws.ToString(in.SecretString) == "value"
		})).Return(&secretsmanager.CreateSecretOutput{ARN: aws.String("arn:secret")}, nil)
		result, err = callTool(t, reg, "secretsmanager_create_secret", `{"name":"test-secret","secretString":"value"}`)
		require.NoError(t, err)
		require.Equal(t, "arn:secret", asJSONMap(t, result)["ARN"])
	})

	t.Run("read-only blocks mutating", func(t *testing.T) {
		ro, _ := newSecretsTestRegistry(t, true)
		_, err := callTool(t, ro, "secretsmanager_put_secret_value", `{"secretId":"test","secretString":"x"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
	_ = ports.ProxyService(nil)
}
