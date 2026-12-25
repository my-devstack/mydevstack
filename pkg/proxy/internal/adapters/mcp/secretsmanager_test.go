package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestSecretsManagerAdapter(t *testing.T) {
	port := mockports.NewSecretsManagerPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{sm: port}, mcpservice.RegisterSecretsManager, RegisterSecretsManagerTools)
	if len(srv.ToolNames()) != 10 {
		t.Fatalf("registered tools = %d, want 10", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	if _, ok := byName["secretsmanager_get_random_password_get"]; !ok {
		t.Fatal("missing secretsmanager_get_random_password_get")
	}
	assertRequired(t, byName["secretsmanager_create_secret"], "name")
	if !*byName["secretsmanager_delete_secret"].Annotations.DestructiveHint {
		t.Error("delete secret should be destructive")
	}

	port.EXPECT().ListSecrets(mock.Anything, mock.MatchedBy(func(in *secretsmanager.ListSecretsInput) bool {
		return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 10
	})).Return(&secretsmanager.ListSecretsOutput{NextToken: aws.String("next")}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "secretsmanager_list_secrets", map[string]any{"nextToken": "tok", "maxResults": 10}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	port.EXPECT().GetRandomPassword(mock.Anything, mock.MatchedBy(func(in *secretsmanager.GetRandomPasswordInput) bool {
		return aws.ToInt64(in.PasswordLength) == 20
	})).Return(&secretsmanager.GetRandomPasswordOutput{RandomPassword: aws.String("generated")}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "secretsmanager_get_random_password_get", map[string]any{"passwordLength": 20}))
	if payload["RandomPassword"] != "generated" {
		t.Errorf("RandomPassword = %v", payload["RandomPassword"])
	}

	port.EXPECT().CreateSecret(mock.Anything, mock.MatchedBy(func(in *secretsmanager.CreateSecretInput) bool {
		return aws.ToString(in.Name) == "test-secret" && aws.ToString(in.SecretString) == "value"
	})).Return(&secretsmanager.CreateSecretOutput{ARN: aws.String("arn:secret")}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "secretsmanager_create_secret", map[string]any{"name": "test-secret", "secretString": "value"}))
	if payload["ARN"] != "arn:secret" {
		t.Errorf("ARN = %v", payload["ARN"])
	}

	res := srv.Invoke(t.Context(), "secretsmanager_create_secret", map[string]any{})
	if !res.IsError || resultText(res) != `tool "secretsmanager_create_secret": invalid arguments: name is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{sm: port}, mcpservice.RegisterSecretsManager, RegisterSecretsManagerTools)
	res = roSrv.Invoke(t.Context(), "secretsmanager_delete_secret", map[string]any{"secretId": "test-secret"})
	if !res.IsError || resultText(res) != `tool "secretsmanager_delete_secret": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
