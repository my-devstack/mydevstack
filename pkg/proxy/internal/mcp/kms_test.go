package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type KMSTestProxy struct {
	ports.ProxyService
	port ports.KMSPort
}

func (p *KMSTestProxy) KMS() ports.KMSPort { return p.port }
func (p *KMSTestProxy) Region() string     { return "us-east-1" }

func newKMSTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.KMSPort) {
	t.Helper()
	port := mockports.NewKMSPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterKMS(reg, &KMSTestProxy{port: port}))
	return reg, port
}

func TestKMS_Registration(t *testing.T) {
	reg, _ := newKMSTestRegistry(t, false)
	want := []string{
		"kms_list_keys",
		"kms_create_key",
		"kms_describe_key",
		"kms_get_key_policy",
		"kms_enable_key",
		"kms_disable_key",
		"kms_schedule_key_deletion",
		"kms_delete_alias",
		"kms_encrypt",
		"kms_decrypt",
		"kms_generate_data_key",
		"kms_generate_random",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"kms_list_keys": true, "kms_create_key": false, "kms_describe_key": true, "kms_get_key_policy": true, "kms_enable_key": false, "kms_disable_key": false, "kms_schedule_key_deletion": false, "kms_delete_alias": false, "kms_encrypt": false, "kms_decrypt": false, "kms_generate_data_key": false, "kms_generate_random": false}
	wantDestructive := map[string]bool{"kms_list_keys": false, "kms_create_key": false, "kms_describe_key": false, "kms_get_key_policy": false, "kms_enable_key": false, "kms_disable_key": false, "kms_schedule_key_deletion": true, "kms_delete_alias": true, "kms_encrypt": false, "kms_decrypt": false, "kms_generate_data_key": false, "kms_generate_random": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestKMS_Validation(t *testing.T) {
	reg, _ := newKMSTestRegistry(t, false)
	_, err := callTool(t, reg, "kms_list_keys", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "kms_encrypt", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "keyId is required")
	_, err = callTool(t, reg, "kms_list_keys", `{"limit":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "limit must be positive")
}

func TestKMS_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newKMSTestRegistry(t, false)
	port.Mock.On("ListKeys", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "kms_list_keys", `{"limit":5,"marker":"m"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListKeys", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "kms_list_keys", `{"limit":5,"marker":"m"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestKMS_ReadOnlyMode(t *testing.T) {
	reg, port := newKMSTestRegistry(t, true)
	for _, def := range kmsOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("kms", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListKeys", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "kms_list_keys", `{"limit":5,"marker":"m"}`)
	require.NoError(t, err)
}

func TestKMS_ReadWriteDestructive(t *testing.T) {
	reg, port := newKMSTestRegistry(t, false)
	port.EXPECT().ListKeys(mock.Anything, mock.MatchedBy(func(in *kms.ListKeysInput) bool {
		return aws.ToInt32(in.Limit) == 5 && aws.ToString(in.Marker) == "m"
	})).Return(&kms.ListKeysOutput{NextMarker: aws.String("next")}, nil).Once()
	res, err := callTool(t, reg, "kms_list_keys", `{"limit":5,"marker":"m"}`)
	require.NoError(t, err)
	require.Equal(t, "next", asJSONMap(t, res)["NextMarker"])

	port.EXPECT().Encrypt(mock.Anything, mock.MatchedBy(func(in *kms.EncryptInput) bool {
		return aws.ToString(in.KeyId) == "k" && string(in.Plaintext) == "hello"
	})).Return(&kms.EncryptOutput{CiphertextBlob: []byte("cipher")}, nil).Once()
	res, err = callTool(t, reg, "kms_encrypt", `{"keyId":"k","plaintext":"aGVsbG8="}`)
	require.NoError(t, err)
	require.Equal(t, "Y2lwaGVy", asJSONMap(t, res)["CiphertextBlob"])

	port.EXPECT().ScheduleKeyDeletion(mock.Anything, mock.MatchedBy(func(in *kms.ScheduleKeyDeletionInput) bool {
		return aws.ToString(in.KeyId) == "k" && aws.ToInt32(in.PendingWindowInDays) == 7
	})).Return(&kms.ScheduleKeyDeletionOutput{}, nil).Once()
	_, err = callTool(t, reg, "kms_schedule_key_deletion", `{"keyId":"k","pendingWindowInDays":7}`)
	require.NoError(t, err)
}

func TestKMS_PlaintextBase64Quirk(t *testing.T) {
	reg, port := newKMSTestRegistry(t, false)
	port.EXPECT().Decrypt(mock.Anything, mock.MatchedBy(func(in *kms.DecryptInput) bool {
		return string(in.CiphertextBlob) == "cipher"
	})).Return(&kms.DecryptOutput{Plaintext: []byte("secret")}, nil).Once()
	res, err := callTool(t, reg, "kms_decrypt", `{"ciphertextBlob":"Y2lwaGVy"}`)
	require.NoError(t, err)
	m := asJSONMap(t, res)
	require.Equal(t, "c2VjcmV0", m["Plaintext"])
	require.NotContains(t, m, "secret")

	port.EXPECT().GenerateRandom(mock.Anything, mock.Anything).Return(&kms.GenerateRandomOutput{Plaintext: []byte("rand")}, nil).Once()
	res, err = callTool(t, reg, "kms_generate_random", `{}`)
	require.NoError(t, err)
	require.Equal(t, "cmFuZA==", asJSONMap(t, res)["Plaintext"])
}
