package httphandlers

import (
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestKMSHandler(t *testing.T) {
	t.Parallel()

	type kmsCase struct {
		name       string
		method     string
		path       string
		body       string
		setupMock  func(mp *mockports.KMSPort, svc *mockports.ProxyService)
		wantStatus int
	}

	cases := []kmsCase{
		// ListKeys
		{name: "ListKeys/success", method: "GET", path: "/kms/keys", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().ListKeys(mock.Anything, mock.Anything).Return(&kms.ListKeysOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "ListKeys/error", method: "GET", path: "/kms/keys", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().ListKeys(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},
		{name: "ListKeys/parse-error", method: "GET", path: "/kms/keys", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},

		// CreateKey
		{name: "CreateKey/success", method: "POST", path: "/kms/keys", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().CreateKey(mock.Anything, mock.Anything).Return(&kms.CreateKeyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "CreateKey/error", method: "POST", path: "/kms/keys", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().CreateKey(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},
		{name: "CreateKey/parse-error", method: "POST", path: "/kms/keys", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},

		// DeleteAlias
		{name: "DeleteAlias/success", method: "DELETE", path: "/kms/aliases/testalias", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().DeleteAlias(mock.Anything, mock.Anything).Return(&kms.DeleteAliasOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "DeleteAlias/error", method: "DELETE", path: "/kms/aliases/testalias", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().DeleteAlias(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},

		// DescribeKey
		{name: "DescribeKey/success", method: "GET", path: "/kms/keys/testkey", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().DescribeKey(mock.Anything, mock.Anything).Return(&kms.DescribeKeyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "DescribeKey/error", method: "GET", path: "/kms/keys/testkey", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().DescribeKey(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},

		// Encrypt
		{name: "Encrypt/success", method: "POST", path: "/kms/encrypt", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().Encrypt(mock.Anything, mock.Anything).Return(&kms.EncryptOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "Encrypt/error", method: "POST", path: "/kms/encrypt", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().Encrypt(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},
		{name: "Encrypt/parse-error", method: "POST", path: "/kms/encrypt", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},

		// Decrypt
		{name: "Decrypt/success", method: "POST", path: "/kms/decrypt", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().Decrypt(mock.Anything, mock.Anything).Return(&kms.DecryptOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "Decrypt/error", method: "POST", path: "/kms/decrypt", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().Decrypt(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},
		{name: "Decrypt/parse-error", method: "POST", path: "/kms/decrypt", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},

		// GenerateDataKey
		{name: "GenerateDataKey/success", method: "POST", path: "/kms/generate-data-key", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GenerateDataKey(mock.Anything, mock.Anything).Return(&kms.GenerateDataKeyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "GenerateDataKey/error", method: "POST", path: "/kms/generate-data-key", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GenerateDataKey(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},
		{name: "GenerateDataKey/parse-error", method: "POST", path: "/kms/generate-data-key", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},

		// GenerateRandom
		{name: "GenerateRandom/success", method: "POST", path: "/kms/generate-random", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GenerateRandom(mock.Anything, mock.Anything).Return(&kms.GenerateRandomOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "GenerateRandom/error", method: "POST", path: "/kms/generate-random", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GenerateRandom(mock.Anything, mock.Anything).Return(nil, errors.New("test error"))
			}, wantStatus: http.StatusInternalServerError},
		{name: "GenerateRandom/parse-error", method: "POST", path: "/kms/generate-random", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},

		// GetKeyPolicy
		{name: "GetKeyPolicy/default-policy-name", method: "GET", path: "/kms/keys/testkey/policy", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GetKeyPolicy(mock.Anything, mock.MatchedBy(func(in *kms.GetKeyPolicyInput) bool {
					return aws.ToString(in.KeyId) == "testkey" && aws.ToString(in.PolicyName) == "default"
				})).Return(&kms.GetKeyPolicyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "GetKeyPolicy/explicit-policy-name", method: "GET", path: "/kms/keys/testkey/policy?policyName=custom", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GetKeyPolicy(mock.Anything, mock.MatchedBy(func(in *kms.GetKeyPolicyInput) bool {
					return aws.ToString(in.PolicyName) == "custom"
				})).Return(&kms.GetKeyPolicyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "GetKeyPolicy/error-returns-empty-policy", method: "GET", path: "/kms/keys/testkey/policy", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().GetKeyPolicy(mock.Anything, mock.Anything).Return(nil, errors.New("not supported"))
			}, wantStatus: http.StatusOK},

		// EnableKey
		{name: "EnableKey/success", method: "POST", path: "/kms/keys/testkey/enable", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().EnableKey(mock.Anything, mock.Anything).Return(&kms.EnableKeyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "EnableKey/error-returns-success", method: "POST", path: "/kms/keys/testkey/enable", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().EnableKey(mock.Anything, mock.Anything).Return(nil, errors.New("not supported"))
			}, wantStatus: http.StatusOK},

		// DisableKey
		{name: "DisableKey/success", method: "POST", path: "/kms/keys/testkey/disable", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().DisableKey(mock.Anything, mock.Anything).Return(&kms.DisableKeyOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "DisableKey/error-returns-success", method: "POST", path: "/kms/keys/testkey/disable", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().DisableKey(mock.Anything, mock.Anything).Return(nil, errors.New("not supported"))
			}, wantStatus: http.StatusOK},

		// ScheduleKeyDeletion
		{name: "ScheduleKeyDeletion/success", method: "POST", path: "/kms/keys/testkey/schedule-deletion", body: `{"PendingWindowInDays":7}`,
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().ScheduleKeyDeletion(mock.Anything, mock.MatchedBy(func(in *kms.ScheduleKeyDeletionInput) bool {
					return aws.ToString(in.KeyId) == "testkey" && in.PendingWindowInDays != nil && *in.PendingWindowInDays == 7
				})).Return(&kms.ScheduleKeyDeletionOutput{}, nil)
			}, wantStatus: http.StatusOK},
		{name: "ScheduleKeyDeletion/error-returns-key-id", method: "POST", path: "/kms/keys/testkey/schedule-deletion", body: "{}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
				svc.EXPECT().KMS().Return(mp)
				mp.EXPECT().ScheduleKeyDeletion(mock.Anything, mock.Anything).Return(nil, errors.New("not supported"))
			}, wantStatus: http.StatusOK},
		{name: "ScheduleKeyDeletion/parse-error", method: "POST", path: "/kms/keys/testkey/schedule-deletion", body: "{invalid}",
			setupMock: func(mp *mockports.KMSPort, svc *mockports.ProxyService) {
			}, wantStatus: http.StatusBadRequest},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := createMockSvc(t, nil)
			mp := mockports.NewKMSPort(t)
			tc.setupMock(mp, svc)
			versionSvc := createTestVersionService(t)
			handler := createHandler(svc, versionSvc)
			r := setupTestRouter(handler)

			w := performRequest(r, tc.method, tc.path, []byte(tc.body))
			assert.Equal(t, tc.wantStatus, w.Code, "method=%q path=%q body=%q response=%s", tc.method, tc.path, tc.body, w.Body.String())
		})
	}
}
