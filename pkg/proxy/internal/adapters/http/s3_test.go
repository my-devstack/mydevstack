package httphandlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ---------------------------------------------------------------------------
// S3 — listBuckets
// ---------------------------------------------------------------------------

func TestS3_ListBuckets(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListBuckets(mock.Anything).Return(&s3.ListBucketsOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets", []byte("{}"))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListBuckets(mock.Anything).Return(nil, errors.New("s3 error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets", []byte("{}"))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — listObjectsV2
// ---------------------------------------------------------------------------

func TestS3_ListObjectsV2(t *testing.T) {
	t.Parallel()

	t.Run("success with contents and common prefixes", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		owner := &types.Owner{DisplayName: strPtr("owner"), ID: strPtr("id123")}
		now := time.Now()
		mp.EXPECT().ListObjectsV2(mock.Anything, mock.Anything).Return(&s3.ListObjectsV2Output{
			IsTruncated: boolPtr(true),
			NextContinuationToken: strPtr("nextToken"),
			Contents: []types.Object{
				{Key: strPtr("file1.txt"), LastModified: &now, ETag: strPtr(`"abc123"`), Size: int64Ptr(1024), StorageClass: types.ObjectStorageClassStandard, Owner: owner},
			},
			CommonPrefixes: []types.CommonPrefix{{Prefix: strPtr("subdir/")}},
		}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/my-bucket/objects", []byte(`{"Bucket":"my-bucket"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, true, resp["IsTruncated"])
		assert.Equal(t, "nextToken", resp["NextContinuationToken"])
		// Verify Contents transformation
		contents, ok := resp["Contents"].([]interface{})
		assert.True(t, ok)
		assert.Len(t, contents, 1)
		item := contents[0].(map[string]interface{})
		assert.Equal(t, "file1.txt", item["Key"])
		assert.EqualValues(t, 1024, item["Size"])
		assert.Equal(t, "STANDARD", item["StorageClass"])
		// Verify CommonPrefixes
		prefixes, ok := resp["CommonPrefixes"].([]interface{})
		assert.True(t, ok)
		assert.Len(t, prefixes, 1)
		prefixItem := prefixes[0].(map[string]interface{})
		assert.Equal(t, "subdir/", prefixItem["Prefix"])
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectsV2(mock.Anything, mock.Anything).Return(&s3.ListObjectsV2Output{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/my-bucket/objects", []byte(`{"Bucket":"my-bucket"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, false, resp["IsTruncated"])
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectsV2(mock.Anything, mock.Anything).Return(nil, errors.New("list error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/my-bucket/objects", []byte(`{"Bucket":"my-bucket"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/my-bucket/objects", []byte(`{invalid json`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — presignGetObject
// ---------------------------------------------------------------------------

func TestS3_PresignGetObject(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PresignGetObject(mock.Anything, "my-bucket", "my-key", 3600*time.Second).
			Return("https://presigned.url", nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-get", []byte(`{"Bucket":"my-bucket","Key":"my-key"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "https://presigned.url", resp["url"])
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PresignGetObject(mock.Anything, "my-bucket", "my-key", 3600*time.Second).
			Return("", errors.New("presign error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-get", []byte(`{"Bucket":"my-bucket","Key":"my-key"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("custom Expires", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PresignGetObject(mock.Anything, "my-bucket", "my-key", 100*time.Second).
			Return("https://presigned.url", nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-get", []byte(`{"Bucket":"my-bucket","Key":"my-key","Expires":100}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-get", []byte(`{bad json`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — presignPutObject
// ---------------------------------------------------------------------------

func TestS3_PresignPutObject(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PresignPutObject(mock.Anything, "my-bucket", "my-key", 3600*time.Second).
			Return("https://presigned.url", nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-put", []byte(`{"Bucket":"my-bucket","Key":"my-key"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "https://presigned.url", resp["url"])
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PresignPutObject(mock.Anything, "my-bucket", "my-key", 3600*time.Second).
			Return("", errors.New("presign error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-put", []byte(`{"Bucket":"my-bucket","Key":"my-key"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("custom Expires", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PresignPutObject(mock.Anything, "my-bucket", "my-key", 200*time.Second).
			Return("https://presigned.url", nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-put", []byte(`{"Bucket":"my-bucket","Key":"my-key","Expires":200}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/my-bucket/presign-put", []byte(`{bad json`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — listObjectVersions
// ---------------------------------------------------------------------------

func TestS3_ListObjectVersions(t *testing.T) {
	t.Parallel()

	t.Run("success with versions, delete markers, pagination and query forwarding", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		owner := &types.Owner{DisplayName: strPtr("owner"), ID: strPtr("id123")}
		now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return in != nil &&
				in.Bucket != nil && *in.Bucket == "my-bucket" &&
				in.Prefix != nil && *in.Prefix == "dir/" &&
				in.Delimiter != nil && *in.Delimiter == "/" &&
				in.KeyMarker != nil && *in.KeyMarker == "dir/key1" &&
				in.VersionIdMarker != nil && *in.VersionIdMarker == "v1" &&
				in.MaxKeys != nil && *in.MaxKeys == 50
		})).Return(&s3.ListObjectVersionsOutput{
			Name:                strPtr("my-bucket"),
			Prefix:              strPtr("dir/"),
			Delimiter:           strPtr("/"),
			MaxKeys:             int32Ptr(50),
			KeyMarker:           strPtr("dir/key1"),
			VersionIdMarker:     strPtr("v1"),
			IsTruncated:         boolPtr(true),
			NextKeyMarker:       strPtr("dir/key2"),
			NextVersionIdMarker: strPtr("v2"),
			Versions: []types.ObjectVersion{
				{
					Key:          strPtr("dir/key1"),
					VersionId:    strPtr("v1"),
					IsLatest:     boolPtr(false),
					LastModified: &now,
					ETag:         strPtr(`"abc123"`),
					Size:         int64Ptr(1024),
					StorageClass: types.ObjectVersionStorageClassStandard,
					Owner:        owner,
				},
			},
			DeleteMarkers: []types.DeleteMarkerEntry{
				{
					Key:          strPtr("dir/deleted.txt"),
					VersionId:    strPtr("v-dm"),
					IsLatest:     boolPtr(true),
					LastModified: &now,
					Owner:        owner,
				},
			},
			CommonPrefixes: []types.CommonPrefix{{Prefix: strPtr("dir/sub/")}},
		}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/my-bucket/versions?prefix=dir%2F&delimiter=/&keyMarker=dir/key1&versionIdMarker=v1&maxKeys=50", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "my-bucket", resp["Name"])
		assert.Equal(t, "dir/", resp["Prefix"])
		assert.Equal(t, "/", resp["Delimiter"])
		assert.EqualValues(t, 50, resp["MaxKeys"])
		assert.Equal(t, "dir/key1", resp["KeyMarker"])
		assert.Equal(t, "v1", resp["VersionIdMarker"])
		assert.Equal(t, true, resp["IsTruncated"])
		assert.Equal(t, "dir/key2", resp["NextKeyMarker"])
		assert.Equal(t, "v2", resp["NextVersionIdMarker"])

		versions, ok := resp["Versions"].([]interface{})
		assert.True(t, ok)
		assert.Len(t, versions, 1)
		v := versions[0].(map[string]interface{})
		assert.Equal(t, "dir/key1", v["Key"])
		assert.Equal(t, "v1", v["VersionId"])
		assert.Equal(t, false, v["IsLatest"])
		assert.Equal(t, "2026-01-02T03:04:05Z", v["LastModified"])
		assert.Equal(t, `"abc123"`, v["ETag"])
		assert.EqualValues(t, 1024, v["Size"])
		assert.Equal(t, "STANDARD", v["StorageClass"])
		ownerResp, ok := v["Owner"].(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "owner", ownerResp["DisplayName"])
		assert.Equal(t, "id123", ownerResp["ID"])

		markers, ok := resp["DeleteMarkers"].([]interface{})
		assert.True(t, ok)
		assert.Len(t, markers, 1)
		dm := markers[0].(map[string]interface{})
		assert.Equal(t, "dir/deleted.txt", dm["Key"])
		assert.Equal(t, "v-dm", dm["VersionId"])
		assert.Equal(t, true, dm["IsLatest"])
		assert.Equal(t, "2026-01-02T03:04:05Z", dm["LastModified"])

		prefixes, ok := resp["CommonPrefixes"].([]interface{})
		assert.True(t, ok)
		assert.Len(t, prefixes, 1)
		assert.Equal(t, "dir/sub/", prefixes[0].(map[string]interface{})["Prefix"])
	})

	t.Run("empty bucket", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/empty-bucket/versions", nil)
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, false, resp["IsTruncated"])
		assert.Nil(t, resp["Versions"])
		assert.Nil(t, resp["DeleteMarkers"])
	})

	t.Run("pointer safety with nil fields", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{
			Versions:      []types.ObjectVersion{{}},
			DeleteMarkers: []types.DeleteMarkerEntry{{}},
			CommonPrefixes: []types.CommonPrefix{{}},
		}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/versions", nil)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(nil, errors.New("list versions error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/versions", nil)
		assert.Equal(t, http.StatusInternalServerError, w.Code)

		var resp map[string]interface{}
		assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Contains(t, resp["error"], "Failed to list object versions")
	})
}

// ---------------------------------------------------------------------------
// S3 — getObject
// ---------------------------------------------------------------------------

func TestS3_GetObject(t *testing.T) {
	t.Parallel()

	t.Run("success with body reading and ContentType", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		contentType := "text/plain"
		mp.EXPECT().GetObject(mock.Anything, mock.Anything).Return(&s3.GetObjectOutput{
			Body:        io.NopCloser(strings.NewReader("data")),
			ContentType: &contentType,
		}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "text/plain", w.Header().Get("Content-Type"))
		assert.Equal(t, "data", w.Body.String())
	})

	t.Run("body read error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		// Return a body that fails on read
		mp.EXPECT().GetObject(mock.Anything, mock.Anything).Return(&s3.GetObjectOutput{
			Body: io.NopCloser(&errReader{errors.New("read error")}),
		}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetObject(mock.Anything, mock.Anything).Return(nil, errors.New("get error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// errReader implements io.Reader which always returns an error.
type errReader struct{ err error }

func (r *errReader) Read([]byte) (int, error) { return 0, r.err }

// ---------------------------------------------------------------------------
// S3 — putObject
// ---------------------------------------------------------------------------

func TestS3_PutObject(t *testing.T) {
	t.Parallel()

	t.Run("success with body as string", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutObject(mock.Anything, mock.Anything).Return(&s3.PutObjectOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/b/objects",
			[]byte(`{"Bucket":"b","Key":"k","Body":"hello world","ContentType":"text/plain"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("success with body as []byte array", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutObject(mock.Anything, mock.Anything).Return(&s3.PutObjectOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/b/objects",
			[]byte(`{"Bucket":"b","Key":"k","Body":[72,101,108,108,111]}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutObject(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/b/objects",
			[]byte(`{"Bucket":"b","Key":"k","Body":"data"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("invalid body format", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/b/objects",
			[]byte(`{"Bucket":"b","Key":"k","Body":[72,"not-a-byte",108]}`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets/b/objects", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — deleteObject
// ---------------------------------------------------------------------------

func TestS3_DeleteObject(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().DeleteObject(mock.Anything, mock.Anything).Return(&s3.DeleteObjectOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().DeleteObject(mock.Anything, mock.Anything).Return(nil, errors.New("delete error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — deleteBucket
// ---------------------------------------------------------------------------

func TestS3_DeleteBucket(t *testing.T) {
	t.Parallel()

	t.Run("success empty bucket", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{}, nil).Once()
		mp.EXPECT().DeleteBucket(mock.Anything, mock.Anything).Return(&s3.DeleteBucketOutput{}, nil).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("success versioned bucket multi-page versions and delete markers", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		var order []string
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return in.Bucket != nil && *in.Bucket == "b" && in.KeyMarker == nil && in.VersionIdMarker == nil
		})).Return(&s3.ListObjectVersionsOutput{
			IsTruncated:         boolPtr(true),
			NextKeyMarker:       strPtr("k1"),
			NextVersionIdMarker: strPtr("v1"),
			Versions: []types.ObjectVersion{
				{Key: strPtr("k1"), VersionId: strPtr("v1")},
			},
			DeleteMarkers: []types.DeleteMarkerEntry{
				{Key: strPtr("dm"), VersionId: strPtr("dm1")},
			},
		}, nil).Run(func(_ context.Context, _ *s3.ListObjectVersionsInput) {
			order = append(order, "list-page-1")
		}).Once()
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return in.Bucket != nil && *in.Bucket == "b" &&
				in.KeyMarker != nil && *in.KeyMarker == "k1" &&
				in.VersionIdMarker != nil && *in.VersionIdMarker == "v1"
		})).Return(&s3.ListObjectVersionsOutput{
			IsTruncated: boolPtr(false),
			Versions: []types.ObjectVersion{
				{Key: strPtr("k2"), VersionId: strPtr("v2")},
			},
		}, nil).Run(func(_ context.Context, _ *s3.ListObjectVersionsInput) {
			order = append(order, "list-page-2")
		}).Once()
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return in.Bucket != nil && *in.Bucket == "b" && in.KeyMarker == nil && in.VersionIdMarker == nil
		})).Return(&s3.ListObjectVersionsOutput{}, nil).Run(func(_ context.Context, _ *s3.ListObjectVersionsInput) {
			order = append(order, "list-empty")
		}).Once()
		mp.EXPECT().DeleteObjects(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectsInput) bool {
			if in.Bucket == nil || *in.Bucket != "b" || in.Delete == nil || !boolPtrValue(in.Delete.Quiet) {
				return false
			}
			if len(in.Delete.Objects) != 3 {
				return false
			}
			got := map[string]string{}
			for _, o := range in.Delete.Objects {
				got[strPtrValue(o.Key)] = strPtrValue(o.VersionId)
			}
			return got["k1"] == "v1" && got["k2"] == "v2" && got["dm"] == "dm1"
		})).Return(&s3.DeleteObjectsOutput{}, nil).Run(func(_ context.Context, _ *s3.DeleteObjectsInput) {
			order = append(order, "delete-objects")
		}).Once()
		mp.EXPECT().DeleteBucket(mock.Anything, mock.MatchedBy(func(in *s3.DeleteBucketInput) bool {
			return in.Bucket != nil && *in.Bucket == "b"
		})).Return(&s3.DeleteBucketOutput{}, nil).Run(func(_ context.Context, _ *s3.DeleteBucketInput) {
			order = append(order, "delete-bucket")
		}).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, []string{"list-page-1", "list-page-2", "delete-objects", "list-empty", "delete-bucket"}, order)
	})

	t.Run("success non-versioned objects purge", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{
			Versions: []types.ObjectVersion{
				{Key: strPtr("obj"), VersionId: strPtr("null")},
			},
		}, nil).Once()
		mp.EXPECT().DeleteObjects(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectsInput) bool {
			if in.Delete == nil || len(in.Delete.Objects) != 1 {
				return false
			}
			o := in.Delete.Objects[0]
			return strPtrValue(o.Key) == "obj" && strPtrValue(o.VersionId) == "null" && boolPtrValue(in.Delete.Quiet)
		})).Return(&s3.DeleteObjectsOutput{}, nil).Once()
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{}, nil).Once()
		mp.EXPECT().DeleteBucket(mock.Anything, mock.Anything).Return(&s3.DeleteBucketOutput{}, nil).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("list object versions error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(nil, errors.New("list error")).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("delete objects error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{
			Versions: []types.ObjectVersion{{Key: strPtr("k"), VersionId: strPtr("v")}},
		}, nil).Once()
		mp.EXPECT().DeleteObjects(mock.Anything, mock.Anything).Return(nil, errors.New("batch delete error")).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("repeated pagination markers error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return in.KeyMarker == nil && in.VersionIdMarker == nil
		})).Return(&s3.ListObjectVersionsOutput{
			IsTruncated:         boolPtr(true),
			NextKeyMarker:       strPtr("k1"),
			NextVersionIdMarker: strPtr("v1"),
			Versions:            []types.ObjectVersion{{Key: strPtr("k1"), VersionId: strPtr("v1")}},
		}, nil).Once()
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return in.KeyMarker != nil && *in.KeyMarker == "k1" &&
				in.VersionIdMarker != nil && *in.VersionIdMarker == "v1"
		})).Return(&s3.ListObjectVersionsOutput{
			IsTruncated:         boolPtr(true),
			NextKeyMarker:       strPtr("k1"),
			NextVersionIdMarker: strPtr("v1"),
			Versions:            []types.ObjectVersion{{Key: strPtr("k1"), VersionId: strPtr("v1")}},
		}, nil).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("object versions split into batches over 1000", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		versions := make([]types.ObjectVersion, 0, 1500)
		for i := 0; i < 1500; i++ {
			versions = append(versions, types.ObjectVersion{
				Key:       strPtr("k" + fmt.Sprint(i)),
				VersionId: strPtr("v" + fmt.Sprint(i)),
			})
		}
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{
			Versions: versions,
		}, nil).Once()
		var batchSizes []int
		mp.EXPECT().DeleteObjects(mock.Anything, mock.Anything).Return(&s3.DeleteObjectsOutput{}, nil).Run(func(_ context.Context, in *s3.DeleteObjectsInput) {
			batchSizes = append(batchSizes, len(in.Delete.Objects))
		}).Twice()
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{}, nil).Once()
		mp.EXPECT().DeleteBucket(mock.Anything, mock.Anything).Return(&s3.DeleteBucketOutput{}, nil).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, []int{1000, 500}, batchSizes)
	})

	t.Run("delete objects per-key errors", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{
			Versions: []types.ObjectVersion{{Key: strPtr("k"), VersionId: strPtr("v")}},
		}, nil).Once()
		mp.EXPECT().DeleteObjects(mock.Anything, mock.Anything).Return(&s3.DeleteObjectsOutput{
			Errors: []types.Error{
				{Key: strPtr("k"), Code: strPtr("AccessDenied"), Message: strPtr("denied")},
			},
		}, nil).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("delete bucket error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{}, nil).Once()
		mp.EXPECT().DeleteBucket(mock.Anything, mock.Anything).Return(nil, errors.New("delete error")).Once()
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — headBucket
// ---------------------------------------------------------------------------

func TestS3_HeadBucket(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().HeadBucket(mock.Anything, mock.Anything).Return(&s3.HeadBucketOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "HEAD", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "OK", resp["status"])
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().HeadBucket(mock.Anything, mock.Anything).Return(nil, errors.New("head error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "HEAD", "/s3/buckets/b", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — headObject
// ---------------------------------------------------------------------------

func TestS3_HeadObject(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(&s3.HeadObjectOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "HEAD", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(nil, errors.New("head error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "HEAD", "/s3/buckets/b/objects/k", []byte(`{"Bucket":"b","Key":"k"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — createBucket
// ---------------------------------------------------------------------------

func TestS3_CreateBucket(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().CreateBucket(mock.Anything, mock.Anything).Return(&s3.CreateBucketOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets", []byte(`{"Bucket":"new-bucket"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().CreateBucket(mock.Anything, mock.Anything).Return(nil, errors.New("create error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets", []byte(`{"Bucket":"new-bucket"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "POST", "/s3/buckets", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — getBucketVersioning
// ---------------------------------------------------------------------------

func TestS3_GetBucketVersioning(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketVersioning(mock.Anything, mock.Anything).Return(
			&s3.GetBucketVersioningOutput{Status: types.BucketVersioningStatusEnabled}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/versioning", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "Enabled", resp["Status"])
	})

	t.Run("error returns empty status", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketVersioning(mock.Anything, mock.Anything).Return(nil, errors.New("not found"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/versioning", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "", resp["Status"])
	})
}

// ---------------------------------------------------------------------------
// S3 — getBucketEncryption
// ---------------------------------------------------------------------------

func TestS3_GetBucketEncryption(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketEncryption(mock.Anything, mock.Anything).Return(
			&s3.GetBucketEncryptionOutput{
				ServerSideEncryptionConfiguration: &types.ServerSideEncryptionConfiguration{
					Rules: []types.ServerSideEncryptionRule{
						{ApplyServerSideEncryptionByDefault: &types.ServerSideEncryptionByDefault{SSEAlgorithm: types.ServerSideEncryptionAes256}},
					},
				},
			}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/encryption", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error returns empty config", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketEncryption(mock.Anything, mock.Anything).Return(nil, errors.New("not found"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/encryption", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Nil(t, resp["ServerSideEncryptionConfiguration"])
	})
}

// ---------------------------------------------------------------------------
// S3 — getBucketTagging
// ---------------------------------------------------------------------------

func TestS3_GetBucketTagging(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketTagging(mock.Anything, mock.Anything).Return(
			&s3.GetBucketTaggingOutput{TagSet: []types.Tag{{Key: strPtr("k1"), Value: strPtr("v1")}}}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/tagging", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.NotNil(t, resp["TagSet"])
	})

	t.Run("error returns empty tags", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketTagging(mock.Anything, mock.Anything).Return(nil, errors.New("not found"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/tagging", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Nil(t, resp["TagSet"])
	})
}

// ---------------------------------------------------------------------------
// S3 — putBucketPolicy
// ---------------------------------------------------------------------------

func TestS3_PutBucketPolicy(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketPolicy(mock.Anything, mock.Anything).Return(&s3.PutBucketPolicyOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/policy", []byte(`{"Bucket":"b","Policy":"{}"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketPolicy(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/policy", []byte(`{"Bucket":"b","Policy":"{}"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/policy", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — putBucketVersioning
// ---------------------------------------------------------------------------

func TestS3_PutBucketVersioning(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketVersioning(mock.Anything, mock.Anything).Return(&s3.PutBucketVersioningOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/versioning", []byte(`{"Bucket":"b","VersioningConfiguration":{"Status":"Enabled"}}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketVersioning(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/versioning", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/versioning", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — putBucketEncryption
// ---------------------------------------------------------------------------

func TestS3_PutBucketEncryption(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketEncryption(mock.Anything, mock.Anything).Return(&s3.PutBucketEncryptionOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/encryption", []byte(`{"Bucket":"b","ServerSideEncryptionConfiguration":{"Rules":[]}}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketEncryption(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/encryption", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/encryption", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — putBucketTagging
// ---------------------------------------------------------------------------

func TestS3_PutBucketTagging(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketTagging(mock.Anything, mock.Anything).Return(&s3.PutBucketTaggingOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/tagging", []byte(`{"Bucket":"b","Tagging":{"TagSet":[]}}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketTagging(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/tagging", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/tagging", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — putPublicAccessBlock
// ---------------------------------------------------------------------------

func TestS3_PutPublicAccessBlock(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutPublicAccessBlock(mock.Anything, mock.Anything).Return(&s3.PutPublicAccessBlockOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/public-access-block", []byte(`{"Bucket":"b","PublicAccessBlockConfiguration":{}}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutPublicAccessBlock(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/public-access-block", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/public-access-block", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — getPublicAccessBlock
// ---------------------------------------------------------------------------

func TestS3_GetPublicAccessBlock(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetPublicAccessBlock(mock.Anything, mock.Anything).Return(&s3.GetPublicAccessBlockOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/public-access-block", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetPublicAccessBlock(mock.Anything, mock.Anything).Return(nil, errors.New("get error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/public-access-block", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — putBucketNotificationConfiguration
// ---------------------------------------------------------------------------

func TestS3_PutBucketNotificationConfiguration(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketNotificationConfiguration(mock.Anything, mock.Anything).Return(&s3.PutBucketNotificationConfigurationOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/notification", []byte(`{"Bucket":"b","NotificationConfiguration":{}}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketNotificationConfiguration(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/notification", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/notification", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — getBucketNotificationConfiguration
// ---------------------------------------------------------------------------

func TestS3_GetBucketNotificationConfiguration(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketNotificationConfiguration(mock.Anything, mock.Anything).Return(&s3.GetBucketNotificationConfigurationOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/notification", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketNotificationConfiguration(mock.Anything, mock.Anything).Return(nil, errors.New("get error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/notification", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — getBucketPolicy
// ---------------------------------------------------------------------------

func TestS3_GetBucketPolicy(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketPolicy(mock.Anything, mock.Anything).Return(
			&s3.GetBucketPolicyOutput{Policy: strPtr(`{"Version":"2012-10-17"}`)}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/policy", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.NotNil(t, resp["Policy"])
	})

	t.Run("error returns empty output", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketPolicy(mock.Anything, mock.Anything).Return(nil, errors.New("not found"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/policy", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — getBucketLifecycleConfiguration
// ---------------------------------------------------------------------------

func TestS3_GetBucketLifecycleConfiguration(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketLifecycleConfiguration(mock.Anything, mock.Anything).Return(
			&s3.GetBucketLifecycleConfigurationOutput{
				Rules: []types.LifecycleRule{
					{ID: strPtr("rule1"), Status: types.ExpirationStatusEnabled},
				},
			}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/lifecycle", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.NotNil(t, resp["Rules"])
	})

	t.Run("error returns empty rules", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().GetBucketLifecycleConfiguration(mock.Anything, mock.Anything).Return(nil, errors.New("not found"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "GET", "/s3/buckets/b/lifecycle", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Nil(t, resp["Rules"])
	})
}

// ---------------------------------------------------------------------------
// S3 — putBucketLifecycleConfiguration
// ---------------------------------------------------------------------------

func TestS3_PutBucketLifecycleConfiguration(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketLifecycleConfiguration(mock.Anything, mock.Anything).Return(&s3.PutBucketLifecycleConfigurationOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/lifecycle", []byte(`{"Bucket":"b","LifecycleConfiguration":{"Rules":[{"ID":"rule1","Status":"Enabled","Filter":{}}]}}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().PutBucketLifecycleConfiguration(mock.Anything, mock.Anything).Return(nil, errors.New("put error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/lifecycle", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("parse error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "PUT", "/s3/buckets/b/lifecycle", []byte(`{bad`))
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — deleteBucketLifecycleConfiguration
// ---------------------------------------------------------------------------

func TestS3_DeleteBucketLifecycleConfiguration(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().DeleteBucketLifecycle(mock.Anything, mock.Anything).Return(&s3.DeleteBucketLifecycleOutput{}, nil)
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b/lifecycle", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		svc := createMockSvc(t, nil)
		mp := mockports.NewS3Port(t)
		mp.EXPECT().DeleteBucketLifecycle(mock.Anything, mock.Anything).Return(nil, errors.New("delete error"))
		svc.EXPECT().S3().Return(mp)
		versionSvc := createTestVersionService(t)
		handler := NewProxyHandler(context.Background(), svc, versionSvc)
		r := setupTestRouter(handler)
		w := performRequest(r, "DELETE", "/s3/buckets/b/lifecycle", []byte(`{"Bucket":"b"}`))
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

// ---------------------------------------------------------------------------
// S3 — unknown action
// ---------------------------------------------------------------------------

func TestS3_UnknownAction(t *testing.T) {
	t.Parallel()

	svc := createMockSvc(t, nil)
	versionSvc := createTestVersionService(t)
	handler := NewProxyHandler(context.Background(), svc, versionSvc)
	r := setupTestRouter(handler)
	w := performRequest(r, "GET", "/s3/unknown", []byte("{}"))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func strPtr(s string) *string { return &s }

func strPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func boolPtrValue(b *bool) bool { return b != nil && *b }

func boolPtr(b bool) *bool { return &b }

func int64Ptr(i int64) *int64 { return &i }

func int32Ptr(i int32) *int32 { return &i }
