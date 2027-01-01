package httphandlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
	"github.com/aws/smithy-go"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Test error types
// ---------------------------------------------------------------------------

type firehoseAPIError struct {
	code    string
	message string
}

func (e *firehoseAPIError) Error() string                 { return e.code + ": " + e.message }
func (e *firehoseAPIError) ErrorCode() string             { return e.code }
func (e *firehoseAPIError) ErrorMessage() string          { return e.message }
func (e *firehoseAPIError) ErrorFault() smithy.ErrorFault { return smithy.FaultClient }

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func setupFirehoseTest(t *testing.T) (*mockports.FirehosePort, *ProxyHandler) {
	t.Helper()
	svc := createMockSvc(t, nil)
	fp := mockports.NewFirehosePort(t)
	svc.EXPECT().Firehose().Return(fp).Maybe()
	versionSvc := createTestVersionService(t)
	handler := createHandler(svc, versionSvc)
	return fp, handler
}

// ---------------------------------------------------------------------------
// ListDeliveryStreams
// ---------------------------------------------------------------------------

func TestFirehose_ListDeliveryStreams_SuccessAndPagination(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	expected := &firehose.ListDeliveryStreamsOutput{
		DeliveryStreamNames:    []string{"stream-c", "stream-d"},
		HasMoreDeliveryStreams: aws.Bool(true),
	}
	var captured *firehose.ListDeliveryStreamsInput
	fp.EXPECT().ListDeliveryStreams(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.ListDeliveryStreamsInput) { captured = input }).
		Return(expected, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams?exclusiveStartDeliveryStreamName=stream-b&limit=2", nil)
	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, []any{"stream-c", "stream-d"}, resp["DeliveryStreamNames"])
	assert.Equal(t, true, resp["HasMoreDeliveryStreams"])

	require.NotNil(t, captured)
	assert.Equal(t, "stream-b", aws.ToString(captured.ExclusiveStartDeliveryStreamName))
	assert.Equal(t, int32(2), aws.ToInt32(captured.Limit))
}

func TestFirehose_ListDeliveryStreams_InvalidLimit(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)

	for _, q := range []string{"limit=0", "limit=10001", "limit=abc"} {
		w := performRequest(r, "GET", "/firehose/streams?"+q, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code, q)
	}
}

func TestFirehose_ListDeliveryStreams_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().ListDeliveryStreams(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var resp map[string]any
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Contains(t, resp["error"], "Failed to list delivery streams")
}

// ---------------------------------------------------------------------------
// CreateDeliveryStream
// ---------------------------------------------------------------------------

func TestFirehose_CreateDeliveryStream_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	expected := &firehose.CreateDeliveryStreamOutput{
		DeliveryStreamARN: aws.String("arn:aws:firehose:us-east-1:123456789012:deliverystream/test-stream"),
	}
	var captured *firehose.CreateDeliveryStreamInput
	fp.EXPECT().CreateDeliveryStream(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.CreateDeliveryStreamInput) { captured = input }).
		Return(expected, nil)

	body := []byte(`{
		"DeliveryStreamName": "test-stream",
		"DeliveryStreamType": "DirectPut",
		"ExtendedS3DestinationConfiguration": {
			"RoleARN": "arn:aws:iam::123456789012:role/firehose",
			"BucketARN": "arn:aws:s3:::test-bucket",
			"Prefix": "logs/",
			"BufferingHints": {"IntervalInSeconds": 60, "SizeInMBs": 1},
			"CompressionFormat": "GZIP"
		}
	}`)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams", body)
	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "arn:aws:firehose:us-east-1:123456789012:deliverystream/test-stream", resp["DeliveryStreamARN"])

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	assert.Equal(t, types.DeliveryStreamTypeDirectPut, captured.DeliveryStreamType)
	require.NotNil(t, captured.ExtendedS3DestinationConfiguration)
	assert.Equal(t, "arn:aws:s3:::test-bucket", aws.ToString(captured.ExtendedS3DestinationConfiguration.BucketARN))
	assert.Equal(t, "logs/", aws.ToString(captured.ExtendedS3DestinationConfiguration.Prefix))
	assert.Equal(t, types.CompressionFormatGzip, captured.ExtendedS3DestinationConfiguration.CompressionFormat)
	require.NotNil(t, captured.ExtendedS3DestinationConfiguration.BufferingHints)
	assert.Equal(t, int32(60), aws.ToInt32(captured.ExtendedS3DestinationConfiguration.BufferingHints.IntervalInSeconds))
	assert.Equal(t, int32(1), aws.ToInt32(captured.ExtendedS3DestinationConfiguration.BufferingHints.SizeInMBs))
}

func TestFirehose_CreateDeliveryStream_MissingName(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams", []byte(`{}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_CreateDeliveryStream_InvalidBody(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams", []byte(`{not json`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_CreateDeliveryStream_ValidationError(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().CreateDeliveryStream(mock.Anything, mock.Anything).
		Return(nil, &firehoseAPIError{code: "ValidationException", message: "invalid bucket"})

	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams", []byte(`{"DeliveryStreamName":"test-stream"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_CreateDeliveryStream_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().CreateDeliveryStream(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams", []byte(`{"DeliveryStreamName":"test-stream"}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// DescribeDeliveryStream
// ---------------------------------------------------------------------------

func TestFirehose_DescribeDeliveryStream_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	expected := &firehose.DescribeDeliveryStreamOutput{
		DeliveryStreamDescription: &types.DeliveryStreamDescription{
			DeliveryStreamName:   aws.String("test-stream"),
			DeliveryStreamStatus: types.DeliveryStreamStatusActive,
			DeliveryStreamType:   types.DeliveryStreamTypeDirectPut,
			Destinations: []types.DestinationDescription{
				{
					DestinationId: aws.String("destinationId-000000000001"),
					ExtendedS3DestinationDescription: &types.ExtendedS3DestinationDescription{
						BucketARN: aws.String("arn:aws:s3:::test-bucket"),
						Prefix:    aws.String("logs/"),
					},
				},
			},
		},
	}
	var captured *firehose.DescribeDeliveryStreamInput
	fp.EXPECT().DescribeDeliveryStream(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.DescribeDeliveryStreamInput) { captured = input }).
		Return(expected, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams/test-stream", nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	desc, ok := resp["DeliveryStreamDescription"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "test-stream", desc["DeliveryStreamName"])
	assert.Equal(t, "ACTIVE", desc["DeliveryStreamStatus"])
}

func TestFirehose_DescribeDeliveryStream_NotFound(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().DescribeDeliveryStream(mock.Anything, mock.Anything).
		Return(nil, &firehoseAPIError{code: "ResourceNotFoundException", message: "not found"})

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams/missing", nil)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestFirehose_DescribeDeliveryStream_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().DescribeDeliveryStream(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams/test-stream", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// DeleteDeliveryStream
// ---------------------------------------------------------------------------

func TestFirehose_DeleteDeliveryStream_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.DeleteDeliveryStreamInput
	fp.EXPECT().DeleteDeliveryStream(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.DeleteDeliveryStreamInput) { captured = input }).
		Return(&firehose.DeleteDeliveryStreamOutput{}, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
}

func TestFirehose_DeleteDeliveryStream_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().DeleteDeliveryStream(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// UpdateDestination
// ---------------------------------------------------------------------------

func TestFirehose_UpdateDestination_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.UpdateDestinationInput
	fp.EXPECT().UpdateDestination(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.UpdateDestinationInput) { captured = input }).
		Return(&firehose.UpdateDestinationOutput{}, nil)

	body := []byte(`{
		"CurrentDeliveryStreamVersionId": "1",
		"DestinationId": "destinationId-000000000001",
		"ExtendedS3DestinationUpdate": {
			"BucketARN": "arn:aws:s3:::new-bucket",
			"Prefix": "new/",
			"CompressionFormat": "UNCOMPRESSED",
			"BufferingHints": {"IntervalInSeconds": 120, "SizeInMBs": 5}
		}
	}`)
	r := setupTestRouter(handler)
	w := performRequest(r, "PUT", "/firehose/streams/test-stream/destination", body)
	require.Equal(t, http.StatusOK, w.Code)

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	assert.Equal(t, "1", aws.ToString(captured.CurrentDeliveryStreamVersionId))
	assert.Equal(t, "destinationId-000000000001", aws.ToString(captured.DestinationId))
	require.NotNil(t, captured.ExtendedS3DestinationUpdate)
	assert.Equal(t, "arn:aws:s3:::new-bucket", aws.ToString(captured.ExtendedS3DestinationUpdate.BucketARN))
	assert.Equal(t, "new/", aws.ToString(captured.ExtendedS3DestinationUpdate.Prefix))
}

func TestFirehose_UpdateDestination_InvalidBody(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "PUT", "/firehose/streams/test-stream/destination", []byte(`{bad`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_UpdateDestination_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().UpdateDestination(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "PUT", "/firehose/streams/test-stream/destination", []byte(`{}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// StartDeliveryStreamEncryption
// ---------------------------------------------------------------------------

func TestFirehose_StartDeliveryStreamEncryption_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.StartDeliveryStreamEncryptionInput
	fp.EXPECT().StartDeliveryStreamEncryption(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.StartDeliveryStreamEncryptionInput) { captured = input }).
		Return(&firehose.StartDeliveryStreamEncryptionOutput{}, nil)

	body := []byte(`{"DeliveryStreamEncryptionConfigurationInput":{"KeyType":"CUSTOMER_MANAGED_CMK","KeyARN":"arn:aws:kms:us-east-1:123456789012:key/abc"}}`)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/encryption", body)
	require.Equal(t, http.StatusOK, w.Code)

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	require.NotNil(t, captured.DeliveryStreamEncryptionConfigurationInput)
	assert.Equal(t, types.KeyTypeCustomerManagedCmk, captured.DeliveryStreamEncryptionConfigurationInput.KeyType)
	assert.Equal(t, "arn:aws:kms:us-east-1:123456789012:key/abc", aws.ToString(captured.DeliveryStreamEncryptionConfigurationInput.KeyARN))
}

func TestFirehose_StartDeliveryStreamEncryption_NoBody(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().StartDeliveryStreamEncryption(mock.Anything, mock.Anything).
		Return(&firehose.StartDeliveryStreamEncryptionOutput{}, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/encryption", nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestFirehose_StartDeliveryStreamEncryption_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().StartDeliveryStreamEncryption(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/encryption", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// StopDeliveryStreamEncryption
// ---------------------------------------------------------------------------

func TestFirehose_StopDeliveryStreamEncryption_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.StopDeliveryStreamEncryptionInput
	fp.EXPECT().StopDeliveryStreamEncryption(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.StopDeliveryStreamEncryptionInput) { captured = input }).
		Return(&firehose.StopDeliveryStreamEncryptionOutput{}, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream/encryption", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
}

func TestFirehose_StopDeliveryStreamEncryption_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().StopDeliveryStreamEncryption(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream/encryption", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// ListTagsForDeliveryStream
// ---------------------------------------------------------------------------

func TestFirehose_ListTagsForDeliveryStream_SuccessAndPagination(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	expected := &firehose.ListTagsForDeliveryStreamOutput{
		Tags:        []types.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
		HasMoreTags: aws.Bool(false),
	}
	var captured *firehose.ListTagsForDeliveryStreamInput
	fp.EXPECT().ListTagsForDeliveryStream(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.ListTagsForDeliveryStreamInput) { captured = input }).
		Return(expected, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams/test-stream/tags?exclusiveStartTagKey=a&limit=10", nil)
	require.Equal(t, http.StatusOK, w.Code)

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	assert.Equal(t, "a", aws.ToString(captured.ExclusiveStartTagKey))
	assert.Equal(t, int32(10), aws.ToInt32(captured.Limit))

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, false, resp["HasMoreTags"])
	tags, ok := resp["Tags"].([]any)
	require.True(t, ok)
	require.Len(t, tags, 1)
	assert.Equal(t, "env", tags[0].(map[string]any)["Key"])
}

func TestFirehose_ListTagsForDeliveryStream_InvalidLimit(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams/test-stream/tags?limit=51", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_ListTagsForDeliveryStream_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().ListTagsForDeliveryStream(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/firehose/streams/test-stream/tags", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// TagDeliveryStream
// ---------------------------------------------------------------------------

func TestFirehose_TagDeliveryStream_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.TagDeliveryStreamInput
	fp.EXPECT().TagDeliveryStream(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.TagDeliveryStreamInput) { captured = input }).
		Return(&firehose.TagDeliveryStreamOutput{}, nil)

	body := []byte(`{"Tags":[{"Key":"env","Value":"dev"}]}`)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/tags", body)
	require.Equal(t, http.StatusOK, w.Code)

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	require.Len(t, captured.Tags, 1)
	assert.Equal(t, "env", aws.ToString(captured.Tags[0].Key))
	assert.Equal(t, "dev", aws.ToString(captured.Tags[0].Value))
}

func TestFirehose_TagDeliveryStream_EmptyTags(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/tags", []byte(`{"Tags":[]}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_TagDeliveryStream_InvalidBody(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/tags", []byte(`{bad`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_TagDeliveryStream_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().TagDeliveryStream(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/tags", []byte(`{"Tags":[{"Key":"k","Value":"v"}]}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// UntagDeliveryStream
// ---------------------------------------------------------------------------

func TestFirehose_UntagDeliveryStream_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.UntagDeliveryStreamInput
	fp.EXPECT().UntagDeliveryStream(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.UntagDeliveryStreamInput) { captured = input }).
		Return(&firehose.UntagDeliveryStreamOutput{}, nil)

	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream/tags?tagKeys=env&tagKeys=team", nil)
	require.Equal(t, http.StatusOK, w.Code)

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	assert.Equal(t, []string{"env", "team"}, captured.TagKeys)
}

func TestFirehose_UntagDeliveryStream_MissingTagKeys(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream/tags", nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_UntagDeliveryStream_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().UntagDeliveryStream(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "DELETE", "/firehose/streams/test-stream/tags?tagKeys=env", nil)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ---------------------------------------------------------------------------
// PutDeliveryStreamRecord
// ---------------------------------------------------------------------------

func TestFirehose_PutDeliveryStreamRecord_Success(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	var captured *firehose.PutRecordInput
	fp.EXPECT().PutRecord(mock.Anything, mock.Anything).
		Run(func(_ context.Context, input *firehose.PutRecordInput) { captured = input }).
		Return(&firehose.PutRecordOutput{RecordId: aws.String("rec-1")}, nil)

	// {"hello":"world"} base64 = eyJoZWxsbyI6IndvcmxkIn0=
	body := []byte(`{"Data":"eyJoZWxsbyI6IndvcmxkIn0="}`)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/records", body)
	require.Equal(t, http.StatusOK, w.Code)

	require.NotNil(t, captured)
	assert.Equal(t, "test-stream", aws.ToString(captured.DeliveryStreamName))
	require.NotNil(t, captured.Record)
	assert.Equal(t, []byte(`{"hello":"world"}`), captured.Record.Data)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "rec-1", resp["RecordId"])
}

func TestFirehose_PutDeliveryStreamRecord_MissingData(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/records", []byte(`{}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_PutDeliveryStreamRecord_InvalidBase64(t *testing.T) {
	t.Parallel()
	_, handler := setupFirehoseTest(t)
	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/records", []byte(`{"Data":"!!!not-base64!!!"}`))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestFirehose_PutDeliveryStreamRecord_Error(t *testing.T) {
	t.Parallel()
	fp, handler := setupFirehoseTest(t)
	fp.EXPECT().PutRecord(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	r := setupTestRouter(handler)
	w := performRequest(r, "POST", "/firehose/streams/test-stream/records", []byte(`{"Data":"aGVsbG8="}`))
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
