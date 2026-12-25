package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSecretsManager_Handlers(t *testing.T) {
	reg, port := newSecretsTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"secretsmanager_list_secrets", `{"maxResults":0}`, "maxResults must be between 1 and 100"},
		{"secretsmanager_list_secrets", `{"maxResults":101}`, "maxResults must be between 1 and 100"},
		{"secretsmanager_create_secret", `{}`, "name is required"},
		{"secretsmanager_create_secret", `{"name":"s","secretBinary":"!!!"}`, "secretBinary must be base64"},
		{"secretsmanager_create_secret", `{"name":"s","tags":[{"value":"v"}]}`, "tags[0].key is required"},
		{"secretsmanager_describe_secret", `{}`, "secretId is required"},
		{"secretsmanager_update_secret", `{}`, "secretId is required"},
		{"secretsmanager_update_secret", `{"secretId":"s","secretBinary":"!!!"}`, "secretBinary must be base64"},
		{"secretsmanager_delete_secret", `{}`, "secretId is required"},
		{"secretsmanager_delete_secret", `{"secretId":"s","recoveryWindowInDays":0}`, "recoveryWindowInDays must be positive"},
		{"secretsmanager_restore_secret", `{}`, "secretId is required"},
		{"secretsmanager_rotate_secret", `{}`, "secretId is required"},
		{"secretsmanager_put_secret_value", `{}`, "secretId is required"},
		{"secretsmanager_put_secret_value", `{"secretId":"s"}`, "secretString or secretBinary is required"},
		{"secretsmanager_put_secret_value", `{"secretId":"s","secretBinary":"!!!"}`, "secretBinary must be base64"},
		{"secretsmanager_get_secret_value", `{}`, "secretId is required"},
		{"secretsmanager_get_random_password_get", `{"passwordLength":0}`, "passwordLength must be between 1 and 4096"},
		{"secretsmanager_get_random_password_get", `{"passwordLength":4097}`, "passwordLength must be between 1 and 4096"},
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
		port.EXPECT().ListSecrets(mock.Anything, mock.MatchedBy(func(in *secretsmanager.ListSecretsInput) bool {
			return in.IncludePlannedDeletion != nil && aws.ToInt32(in.MaxResults) == 20 &&
				aws.ToString(in.NextToken) == "tok" && string(in.SortOrder) == "desc" && len(in.Filters) == 1
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "secretsmanager_list_secrets", `{"includePlannedDeletion":true,"maxResults":20,"nextToken":"tok","sortOrder":"desc","filters":[{"key":"name","values":["s"]}]}`)
		require.NoError(t, err)

		port.EXPECT().CreateSecret(mock.Anything, mock.MatchedBy(func(in *secretsmanager.CreateSecretInput) bool {
			return aws.ToString(in.Name) == "s" && aws.ToString(in.ClientRequestToken) == "tok" &&
				aws.ToString(in.Description) == "d" && aws.ToString(in.KmsKeyId) == "key" &&
				aws.ToString(in.SecretString) == "value" && string(in.SecretBinary) == "bin" &&
				len(in.Tags) == 1
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_create_secret", `{"name":"s","clientRequestToken":"tok","description":"d","kmsKeyId":"key","secretString":"value","secretBinary":"Ymlu","tags":[{"key":"env","value":"dev"}]}`)
		require.NoError(t, err)

		port.EXPECT().DescribeSecret(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_describe_secret", `{"secretId":"s"}`)
		require.NoError(t, err)

		port.EXPECT().UpdateSecret(mock.Anything, mock.MatchedBy(func(in *secretsmanager.UpdateSecretInput) bool {
			return aws.ToString(in.SecretId) == "s" && aws.ToString(in.ClientRequestToken) == "tok" &&
				aws.ToString(in.Description) == "d" && aws.ToString(in.KmsKeyId) == "key" &&
				aws.ToString(in.SecretString) == "value" && string(in.SecretBinary) == "bin"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_update_secret", `{"secretId":"s","clientRequestToken":"tok","description":"d","kmsKeyId":"key","secretString":"value","secretBinary":"Ymlu"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteSecret(mock.Anything, mock.MatchedBy(func(in *secretsmanager.DeleteSecretInput) bool {
			return aws.ToString(in.SecretId) == "s" && aws.ToInt64(in.RecoveryWindowInDays) == 7 &&
				in.ForceDeleteWithoutRecovery != nil && *in.ForceDeleteWithoutRecovery
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_delete_secret", `{"secretId":"s","recoveryWindowInDays":7,"forceDeleteWithoutRecovery":true}`)
		require.NoError(t, err)

		port.EXPECT().RestoreSecret(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_restore_secret", `{"secretId":"s"}`)
		require.NoError(t, err)

		port.EXPECT().RotateSecret(mock.Anything, mock.MatchedBy(func(in *secretsmanager.RotateSecretInput) bool {
			return aws.ToString(in.SecretId) == "s" && aws.ToString(in.ClientRequestToken) == "tok" &&
				aws.ToString(in.RotationLambdaARN) == "arn:lambda" && in.RotateImmediately != nil &&
				in.RotationRules != nil && aws.ToInt64(in.RotationRules.AutomaticallyAfterDays) == 30 &&
				aws.ToString(in.RotationRules.Duration) == "2h" &&
				aws.ToString(in.RotationRules.ScheduleExpression) == "rate(30 days)"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_rotate_secret", `{"secretId":"s","clientRequestToken":"tok","rotationLambdaArn":"arn:lambda","rotateImmediately":true,"rotationRules":{"automaticallyAfterDays":30,"duration":"2h","scheduleExpression":"rate(30 days)"}}`)
		require.NoError(t, err)

		port.EXPECT().PutSecretValue(mock.Anything, mock.MatchedBy(func(in *secretsmanager.PutSecretValueInput) bool {
			return aws.ToString(in.SecretId) == "s" && aws.ToString(in.ClientRequestToken) == "tok" &&
				aws.ToString(in.SecretString) == "value" && len(in.VersionStages) == 1
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_put_secret_value", `{"secretId":"s","clientRequestToken":"tok","secretString":"value","versionStages":["AWSCURRENT"]}`)
		require.NoError(t, err)

		port.EXPECT().PutSecretValue(mock.Anything, mock.MatchedBy(func(in *secretsmanager.PutSecretValueInput) bool {
			return string(in.SecretBinary) == "bin"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_put_secret_value", `{"secretId":"s","secretBinary":"Ymlu"}`)
		require.NoError(t, err)

		port.EXPECT().GetSecretValue(mock.Anything, mock.MatchedBy(func(in *secretsmanager.GetSecretValueInput) bool {
			return aws.ToString(in.SecretId) == "s" && aws.ToString(in.VersionId) == "v1" && aws.ToString(in.VersionStage) == "AWSCURRENT"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_get_secret_value", `{"secretId":"s","versionId":"v1","versionStage":"AWSCURRENT"}`)
		require.NoError(t, err)

		port.EXPECT().GetRandomPassword(mock.Anything, mock.MatchedBy(func(in *secretsmanager.GetRandomPasswordInput) bool {
			return aws.ToInt64(in.PasswordLength) == 32 && aws.ToString(in.ExcludeCharacters) == "abc" &&
				in.ExcludeNumbers != nil && in.ExcludePunctuation != nil && in.ExcludeUppercase != nil &&
				in.ExcludeLowercase != nil && in.IncludeSpace != nil && in.RequireEachIncludedType != nil
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "secretsmanager_get_random_password_get", `{"passwordLength":32,"excludeCharacters":"abc","excludeNumbers":true,"excludePunctuation":true,"excludeUppercase":true,"excludeLowercase":true,"includeSpace":true,"requireEachIncludedType":true}`)
		require.NoError(t, err)
	})
}
