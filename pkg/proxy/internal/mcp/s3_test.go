package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type fakeProxy struct {
	ports.ProxyService
	s3 ports.S3Port
}

func (f *fakeProxy) S3() ports.S3Port { return f.s3 }

func newTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.S3Port) {
	t.Helper()
	s3port := mockports.NewS3Port(t)
	proxy := &fakeProxy{s3: s3port}
	reg := NewRegistry(readOnly)
	if err := RegisterS3(reg, proxy); err != nil {
		t.Fatalf("RegisterS3() error = %v", err)
	}
	return reg, s3port
}

func callTool(t *testing.T, reg *Registry, name, args string) (any, error) {
	t.Helper()
	if args == "" {
		args = "{}"
	}
	return reg.Call(context.Background(), name, json.RawMessage(args))
}

func asJSONMap(t *testing.T, v any) map[string]any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	return out
}

func TestNormalizeOperationID(t *testing.T) {
	cases := map[string]string{
		"listBuckets":                         "list_buckets",
		"listObjectsV2":                       "list_objects_v2",
		"getBucketLifecycleConfiguration":     "get_bucket_lifecycle_configuration",
		"deleteBucketLifecycleConfiguration":  "delete_bucket_lifecycle_configuration",
		"presignGetObject":                    "presign_get_object",
		"XMLHttpRequest":                      "xml_http_request",
		"getURLInfo":                          "get_url_info",
		"already_snake":                       "already_snake",
		"  spacedName  ":                      "spaced_name",
		"getBucketNotificationConfiguration":  "get_bucket_notification_configuration",
		"putBucketNotificationConfiguration":  "put_bucket_notification_configuration",
	}
	for in, want := range cases {
		if got := NormalizeOperationID(in); got != want {
			t.Errorf("NormalizeOperationID(%q) = %q, want %q", in, got, want)
		}
	}
	if got := NamespacedToolName("s3", "listBuckets"); got != "s3_list_buckets" {
		t.Errorf("NamespacedToolName = %q, want s3_list_buckets", got)
	}
}

func TestRegistry_RegisterValidation(t *testing.T) {
	reg := NewRegistry(false)
	handler := func(ctx context.Context, args json.RawMessage) (any, error) { return nil, nil }

	if err := reg.Register(ToolSpec{Name: "Bad Name", Handler: handler}); err == nil {
		t.Error("Register with invalid name expected error")
	}
	if err := reg.Register(ToolSpec{Name: "ok_tool"}); err == nil {
		t.Error("Register with nil handler expected error")
	}
	if err := reg.Register(ToolSpec{Name: "ok_tool", Handler: handler}); err != nil {
		t.Fatalf("Register first tool error = %v", err)
	}
	if err := reg.Register(ToolSpec{Name: "ok_tool", Handler: handler}); err == nil {
		t.Error("Register duplicate expected error")
	}
	tools := reg.Tools()
	if len(tools) != 1 || tools[0].Name != "ok_tool" {
		t.Errorf("Tools() = %+v, want single ok_tool", tools)
	}
}

func TestRegistry_CallErrors(t *testing.T) {
	reg := NewRegistry(false)
	if err := RegisterS3(reg, &fakeProxy{s3: mockports.NewS3Port(t)}); err != nil {
		t.Fatalf("RegisterS3() error = %v", err)
	}

	t.Run("unknown tool", func(t *testing.T) {
		_, err := reg.Call(context.Background(), "nope", json.RawMessage(`{}`))
		var toolErr *ToolError
		if !errors.As(err, &toolErr) || toolErr.Kind != KindNotFound {
			t.Fatalf("err = %v, want KindNotFound", err)
		}
	})

	t.Run("invalid JSON args", func(t *testing.T) {
		_, err := reg.Call(context.Background(), "s3_list_buckets", json.RawMessage(`[]`))
		var toolErr *ToolError
		if !errors.As(err, &toolErr) || toolErr.Kind != KindInvalidArguments {
			t.Fatalf("err = %v, want KindInvalidArguments", err)
		}
	})

	t.Run("unknown argument field", func(t *testing.T) {
		_, err := callTool(t, reg, "s3_list_buckets", `{"bogus":1}`)
		var toolErr *ToolError
		if !errors.As(err, &toolErr) || toolErr.Kind != KindInvalidArguments {
			t.Fatalf("err = %v, want KindInvalidArguments", err)
		}
	})

	t.Run("missing required field", func(t *testing.T) {
		_, err := callTool(t, reg, "s3_get_object", `{"bucket":"b"}`)
		var toolErr *ToolError
		if !errors.As(err, &toolErr) || toolErr.Kind != KindInvalidArguments {
			t.Fatalf("err = %v, want KindInvalidArguments", err)
		}
		if !strings.Contains(ErrorText(err), "key is required") {
			t.Errorf("ErrorText = %q, want key is required", ErrorText(err))
		}
	})
}

func TestRegistry_ReadOnlyMode(t *testing.T) {
	reg, s3port := newTestRegistry(t, true)

	_, err := callTool(t, reg, "s3_create_bucket", `{"bucket":"b"}`)
	var toolErr *ToolError
	if !errors.As(err, &toolErr) || toolErr.Kind != KindReadOnly {
		t.Fatalf("err = %v, want KindReadOnly", err)
	}
	if !errors.Is(err, ErrReadOnlyMode) {
		t.Errorf("err = %v, want ErrReadOnlyMode", err)
	}
	want := `tool "s3_create_bucket": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
	if got := ErrorText(err); got != want {
		t.Errorf("ErrorText = %q, want %q", got, want)
	}

	s3port.EXPECT().ListBuckets(mock.Anything).Return(&s3.ListBucketsOutput{
		Buckets: []s3types.Bucket{{Name: aws.String("b1")}},
	}, nil)
	result, err := callTool(t, reg, "s3_list_buckets", "")
	if err != nil {
		t.Fatalf("read tool in read-only mode error = %v", err)
	}
	if got := asJSONMap(t, result)["buckets"].([]any); len(got) != 1 {
		t.Errorf("buckets = %v, want 1", got)
	}

	_, err = callTool(t, reg, "s3_delete_object", `{"bucket":"b","key":"k"}`)
	if !errors.Is(err, ErrReadOnlyMode) {
		t.Errorf("delete_object err = %v, want read-only", err)
	}
}

type trackingReadCloser struct {
	data   []byte
	pos    int
	closed bool
}

func (r *trackingReadCloser) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func (r *trackingReadCloser) Close() error {
	r.closed = true
	return nil
}

func TestS3Handlers_ReadOperations(t *testing.T) {
	t.Run("list buckets", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().ListBuckets(mock.Anything).Return(&s3.ListBucketsOutput{
			Buckets: []s3types.Bucket{{Name: aws.String("alpha"), CreationDate: aws.Time(time.Unix(1700000000, 0))}},
			Owner:   &s3types.Owner{ID: aws.String("owner-id"), DisplayName: aws.String("owner")},
		}, nil)
		result, err := callTool(t, reg, "s3_list_buckets", "")
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		buckets := m["buckets"].([]any)
		if len(buckets) != 1 || buckets[0].(map[string]any)["name"] != "alpha" {
			t.Errorf("buckets = %v", buckets)
		}
	})

	t.Run("head bucket", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().HeadBucket(mock.Anything, mock.MatchedBy(func(in *s3.HeadBucketInput) bool {
			return aws.ToString(in.Bucket) == "b1"
		})).Return(&s3.HeadBucketOutput{}, nil)
		result, err := callTool(t, reg, "s3_head_bucket", `{"bucket":"b1"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["status"] != "OK" || m["bucket"] != "b1" {
			t.Errorf("result = %v", m)
		}
	})

	t.Run("list objects v2 pagination passthrough", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().ListObjectsV2(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectsV2Input) bool {
			return aws.ToString(in.Bucket) == "b1" &&
				aws.ToString(in.Prefix) == "logs/" &&
				aws.ToString(in.Delimiter) == "/" &&
				aws.ToInt32(in.MaxKeys) == 25 &&
				aws.ToString(in.ContinuationToken) == "tok" &&
				aws.ToString(in.StartAfter) == "logs/a" &&
				string(in.EncodingType) == "url"
		})).Return(&s3.ListObjectsV2Output{
			Name:                  aws.String("b1"),
			Prefix:                aws.String("logs/"),
			MaxKeys:               aws.Int32(25),
			KeyCount:              aws.Int32(1),
			IsTruncated:           aws.Bool(true),
			NextContinuationToken: aws.String("next"),
			Contents: []s3types.Object{{
				Key:          aws.String("logs/a.txt"),
				ETag:         aws.String("etag1"),
				Size:         aws.Int64(12),
				StorageClass: s3types.ObjectStorageClassStandard,
			}},
			CommonPrefixes: []s3types.CommonPrefix{{Prefix: aws.String("logs/sub/")}},
		}, nil)
		result, err := callTool(t, reg, "s3_list_objects_v2", `{"bucket":"b1","prefix":"logs/","delimiter":"/","maxKeys":25,"continuationToken":"tok","startAfter":"logs/a","encodingType":"url"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["isTruncated"] != true || m["nextContinuationToken"] != "next" {
			t.Errorf("pagination mismatch: %v", m)
		}
		contents := m["contents"].([]any)
		if len(contents) != 1 || contents[0].(map[string]any)["key"] != "logs/a.txt" {
			t.Errorf("contents = %v", contents)
		}
	})

	t.Run("get object returns metadata and presigned url not bytes", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		body := &trackingReadCloser{data: []byte("RAW_SECRET_BYTES")}
		s3port.EXPECT().GetObject(mock.Anything, mock.MatchedBy(func(in *s3.GetObjectInput) bool {
			return aws.ToString(in.Bucket) == "b1" && aws.ToString(in.Key) == "file.bin"
		})).Return(&s3.GetObjectOutput{
			Body:          body,
			ContentType:   aws.String("application/octet-stream"),
			ContentLength: aws.Int64(16),
			ETag:          aws.String("etag"),
			Metadata:      map[string]string{"k": "v"},
		}, nil)
		s3port.EXPECT().PresignGetObject(mock.Anything, "b1", "file.bin", time.Hour).Return("http://presigned/get", nil)

		result, err := callTool(t, reg, "s3_get_object", `{"bucket":"b1","key":"file.bin"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if !body.closed {
			t.Error("GetObject body was not closed")
		}
		raw, _ := json.Marshal(result)
		if strings.Contains(string(raw), "RAW_SECRET_BYTES") {
			t.Errorf("get_object leaked raw bytes: %s", raw)
		}
		m := asJSONMap(t, result)
		if m["presignedUrl"] != "http://presigned/get" || m["bodyOmitted"] != true {
			t.Errorf("result = %v", m)
		}
		if m["metadata"].(map[string]any)["k"] != "v" {
			t.Errorf("metadata = %v", m["metadata"])
		}
	})

	t.Run("head object", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(&s3.HeadObjectOutput{
			ContentLength: aws.Int64(5),
			ContentType:   aws.String("text/plain"),
			ETag:          aws.String("e"),
			VersionId:     aws.String("v1"),
		}, nil)
		result, err := callTool(t, reg, "s3_head_object", `{"bucket":"b","key":"k","versionId":"v1"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["contentLength"].(float64) != 5 || m["versionId"] != "v1" {
			t.Errorf("result = %v", m)
		}
	})

	t.Run("list object versions", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().ListObjectVersions(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectVersionsInput) bool {
			return aws.ToString(in.Bucket) == "b" && aws.ToString(in.KeyMarker) == "km" && aws.ToInt32(in.MaxKeys) == 10
		})).Return(&s3.ListObjectVersionsOutput{
			Name:        aws.String("b"),
			IsTruncated: aws.Bool(true),
			Versions: []s3types.ObjectVersion{{
				Key: aws.String("k"), VersionId: aws.String("v1"), IsLatest: aws.Bool(true), Size: aws.Int64(3),
			}},
			DeleteMarkers: []s3types.DeleteMarkerEntry{{Key: aws.String("d"), VersionId: aws.String("v0")}},
		}, nil)
		result, err := callTool(t, reg, "s3_list_object_versions", `{"bucket":"b","keyMarker":"km","maxKeys":10}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if len(m["versions"].([]any)) != 1 || len(m["deleteMarkers"].([]any)) != 1 {
			t.Errorf("result = %v", m)
		}
	})

	t.Run("presign get and put", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().PresignGetObject(mock.Anything, "b", "k", 3600*time.Second).Return("http://get", nil)
		result, err := callTool(t, reg, "s3_presign_get_object", `{"bucket":"b","key":"k"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["url"] != "http://get" || m["method"] != "GET" || m["expiresInSeconds"].(float64) != 3600 {
			t.Errorf("result = %v", m)
		}
		s3port.EXPECT().PresignPutObject(mock.Anything, "b", "k", 60*time.Second).Return("http://put", nil)
		result, err = callTool(t, reg, "s3_presign_put_object", `{"bucket":"b","key":"k","expiresSeconds":60}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m = asJSONMap(t, result)
		if m["url"] != "http://put" || m["method"] != "PUT" {
			t.Errorf("result = %v", m)
		}
		_, err = callTool(t, reg, "s3_presign_get_object", `{"bucket":"b","key":"k","expiresSeconds":-1}`)
		if err == nil || !strings.Contains(ErrorText(err), "expiresSeconds") {
			t.Errorf("negative expiry err = %v", err)
		}
	})

	t.Run("versioning get and put", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetBucketVersioning(mock.Anything, mock.Anything).Return(&s3.GetBucketVersioningOutput{
			Status:    s3types.BucketVersioningStatusEnabled,
			MFADelete: s3types.MFADeleteStatusDisabled,
		}, nil)
		result, err := callTool(t, reg, "s3_get_bucket_versioning", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["status"] != "Enabled" || m["mfaDelete"] != "Disabled" {
			t.Errorf("result = %v, want versioning status", m)
		}
		s3port.EXPECT().PutBucketVersioning(mock.Anything, mock.MatchedBy(func(in *s3.PutBucketVersioningInput) bool {
			return in.VersioningConfiguration != nil &&
				in.VersioningConfiguration.Status == s3types.BucketVersioningStatusEnabled &&
				in.VersioningConfiguration.MFADelete == s3types.MFADeleteEnabled
		})).Return(&s3.PutBucketVersioningOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_bucket_versioning", `{"bucket":"b","status":"Enabled","mfaDelete":"Enabled"}`)
		if err != nil {
			t.Fatalf("put versioning error = %v", err)
		}
	})

	t.Run("encryption get and put", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetBucketEncryption(mock.Anything, mock.Anything).Return(&s3.GetBucketEncryptionOutput{
			ServerSideEncryptionConfiguration: &s3types.ServerSideEncryptionConfiguration{
				Rules: []s3types.ServerSideEncryptionRule{{
					ApplyServerSideEncryptionByDefault: &s3types.ServerSideEncryptionByDefault{
						SSEAlgorithm:   s3types.ServerSideEncryptionAes256,
						KMSMasterKeyID: aws.String("key-1"),
					},
					BucketKeyEnabled: aws.Bool(true),
				}},
			},
		}, nil)
		result, err := callTool(t, reg, "s3_get_bucket_encryption", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		rules := asJSONMap(t, result)["rules"].([]any)
		if len(rules) != 1 || rules[0].(map[string]any)["sseAlgorithm"] != "AES256" ||
			rules[0].(map[string]any)["kmsKeyId"] != "key-1" || rules[0].(map[string]any)["bucketKeyEnabled"] != true {
			t.Errorf("rules = %v", rules)
		}
		s3port.EXPECT().PutBucketEncryption(mock.Anything, mock.MatchedBy(func(in *s3.PutBucketEncryptionInput) bool {
			r := in.ServerSideEncryptionConfiguration.Rules[0]
			return r.ApplyServerSideEncryptionByDefault.SSEAlgorithm == s3types.ServerSideEncryptionAwsKms &&
				aws.ToString(r.ApplyServerSideEncryptionByDefault.KMSMasterKeyID) == "key-1"
		})).Return(&s3.PutBucketEncryptionOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_bucket_encryption", `{"bucket":"b","sseAlgorithm":"aws:kms","kmsKeyId":"key-1"}`)
		if err != nil {
			t.Fatalf("put encryption error = %v", err)
		}
	})

	t.Run("tagging get and put", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetBucketTagging(mock.Anything, mock.Anything).Return(&s3.GetBucketTaggingOutput{
			TagSet: []s3types.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
		}, nil)
		result, err := callTool(t, reg, "s3_get_bucket_tagging", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		tags := asJSONMap(t, result)["tags"].([]any)
		if len(tags) != 1 || tags[0].(map[string]any)["key"] != "env" || tags[0].(map[string]any)["value"] != "dev" {
			t.Errorf("tags = %v", tags)
		}
		s3port.EXPECT().PutBucketTagging(mock.Anything, mock.MatchedBy(func(in *s3.PutBucketTaggingInput) bool {
			return len(in.Tagging.TagSet) == 1 && aws.ToString(in.Tagging.TagSet[0].Key) == "env"
		})).Return(&s3.PutBucketTaggingOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_bucket_tagging", `{"bucket":"b","tags":[{"key":"env","value":"dev"}]}`)
		if err != nil {
			t.Fatalf("put tagging error = %v", err)
		}
	})

	t.Run("policy get and put validation", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetBucketPolicy(mock.Anything, mock.Anything).Return(&s3.GetBucketPolicyOutput{
			Policy: aws.String(`{"Version":"2012-10-17"}`),
		}, nil)
		result, err := callTool(t, reg, "s3_get_bucket_policy", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if asJSONMap(t, result)["policy"] != `{"Version":"2012-10-17"}` {
			t.Errorf("result = %v", result)
		}
		_, err = callTool(t, reg, "s3_put_bucket_policy", `{"bucket":"b","policy":"not-json"}`)
		if err == nil {
			t.Fatal("invalid policy expected error")
		}
		s3port.EXPECT().PutBucketPolicy(mock.Anything, mock.MatchedBy(func(in *s3.PutBucketPolicyInput) bool {
			return strings.Contains(aws.ToString(in.Policy), "Version")
		})).Return(&s3.PutBucketPolicyOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_bucket_policy", `{"bucket":"b","policy":"{\"Version\":\"2012-10-17\"}"}`)
		if err != nil {
			t.Fatalf("put policy error = %v", err)
		}
	})

	t.Run("public access block get and put", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetPublicAccessBlock(mock.Anything, mock.Anything).Return(&s3.GetPublicAccessBlockOutput{
			PublicAccessBlockConfiguration: &s3types.PublicAccessBlockConfiguration{
				BlockPublicAcls: aws.Bool(true), RestrictPublicBuckets: aws.Bool(true),
			},
		}, nil)
		result, err := callTool(t, reg, "s3_get_public_access_block", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["blockPublicAcls"] != true || m["restrictPublicBuckets"] != true || m["ignorePublicAcls"] != false {
			t.Errorf("result = %v", m)
		}
		s3port.EXPECT().PutPublicAccessBlock(mock.Anything, mock.MatchedBy(func(in *s3.PutPublicAccessBlockInput) bool {
			c := in.PublicAccessBlockConfiguration
			return aws.ToBool(c.BlockPublicPolicy) && aws.ToBool(c.IgnorePublicAcls)
		})).Return(&s3.PutPublicAccessBlockOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_public_access_block", `{"bucket":"b","blockPublicPolicy":true,"ignorePublicAcls":true}`)
		if err != nil {
			t.Fatalf("put public access block error = %v", err)
		}
	})

	t.Run("notification get and put configuration", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetBucketNotificationConfiguration(mock.Anything, mock.Anything).Return(&s3.GetBucketNotificationConfigurationOutput{}, nil)
		result, err := callTool(t, reg, "s3_get_bucket_notification_configuration", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if _, ok := asJSONMap(t, result)["configuration"]; !ok {
			t.Errorf("result missing configuration: %v", result)
		}
		s3port.EXPECT().PutBucketNotificationConfiguration(mock.Anything, mock.MatchedBy(func(in *s3.PutBucketNotificationConfigurationInput) bool {
			c := in.NotificationConfiguration
			return c != nil && len(c.LambdaFunctionConfigurations) == 1 &&
				aws.ToString(c.LambdaFunctionConfigurations[0].LambdaFunctionArn) == "arn:lambda"
		})).Return(&s3.PutBucketNotificationConfigurationOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_bucket_notification_configuration",
			`{"bucket":"b","configuration":{"LambdaFunctionConfigurations":[{"LambdaFunctionArn":"arn:lambda","Events":["s3:ObjectCreated:*"]}]}}`)
		if err != nil {
			t.Fatalf("put notification error = %v", err)
		}
	})

	t.Run("lifecycle get, put and delete", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().GetBucketLifecycleConfiguration(mock.Anything, mock.Anything).Return(&s3.GetBucketLifecycleConfigurationOutput{
			Rules: []s3types.LifecycleRule{{
				ID:     aws.String("r1"),
				Status: s3types.ExpirationStatusEnabled,
			}},
		}, nil)
		result, err := callTool(t, reg, "s3_get_bucket_lifecycle_configuration", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		raw, err := json.Marshal(asJSONMap(t, result)["configuration"])
		if err != nil {
			t.Fatalf("marshal configuration: %v", err)
		}
		if !strings.Contains(string(raw), "r1") {
			t.Errorf("configuration = %s, want rule id r1", raw)
		}
		s3port.EXPECT().PutBucketLifecycleConfiguration(mock.Anything, mock.MatchedBy(func(in *s3.PutBucketLifecycleConfigurationInput) bool {
			c := in.LifecycleConfiguration
			return c != nil && len(c.Rules) == 1 && aws.ToString(c.Rules[0].ID) == "r1"
		})).Return(&s3.PutBucketLifecycleConfigurationOutput{}, nil)
		_, err = callTool(t, reg, "s3_put_bucket_lifecycle_configuration",
			`{"bucket":"b","configuration":{"Rules":[{"ID":"r1","Status":"Enabled","Filter":{"Prefix":"logs/"}}]}}`)
		if err != nil {
			t.Fatalf("put lifecycle error = %v", err)
		}
		s3port.EXPECT().DeleteBucketLifecycle(mock.Anything, mock.MatchedBy(func(in *s3.DeleteBucketLifecycleInput) bool {
			return aws.ToString(in.Bucket) == "b"
		})).Return(&s3.DeleteBucketLifecycleOutput{}, nil)
		result, err = callTool(t, reg, "s3_delete_bucket_lifecycle_configuration", `{"bucket":"b"}`)
		if err != nil {
			t.Fatalf("delete lifecycle error = %v", err)
		}
		if asJSONMap(t, result)["deleted"] != true {
			t.Errorf("result = %v", result)
		}
	})
}

func TestS3Handlers_MutatingOperations(t *testing.T) {
	t.Run("create bucket validation and call", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		_, err := callTool(t, reg, "s3_create_bucket", `{}`)
		if err == nil || !strings.Contains(ErrorText(err), "bucket is required") {
			t.Fatalf("err = %v, want bucket required", err)
		}
		s3port.EXPECT().CreateBucket(mock.Anything, mock.MatchedBy(func(in *s3.CreateBucketInput) bool {
			return aws.ToString(in.Bucket) == "new-bucket" && in.ACL == s3types.BucketCannedACLPrivate &&
				in.CreateBucketConfiguration.LocationConstraint == s3types.BucketLocationConstraintUsWest2
		})).Return(&s3.CreateBucketOutput{Location: aws.String("/new-bucket")}, nil)
		result, err := callTool(t, reg, "s3_create_bucket", `{"bucket":"new-bucket","acl":"private","region":"us-west-2"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["location"] != "/new-bucket" {
			t.Errorf("result = %v", m)
		}
	})

	t.Run("delete bucket purges then deletes", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{
			IsTruncated: aws.Bool(false),
			Versions:    []s3types.ObjectVersion{{Key: aws.String("k1"), VersionId: aws.String("v1")}},
		}, nil).Once()
		s3port.EXPECT().DeleteObjects(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectsInput) bool {
			return aws.ToString(in.Bucket) == "doomed" && len(in.Delete.Objects) == 1
		})).Return(&s3.DeleteObjectsOutput{}, nil)
		s3port.EXPECT().ListObjectVersions(mock.Anything, mock.Anything).Return(&s3.ListObjectVersionsOutput{}, nil).Once()
		s3port.EXPECT().DeleteBucket(mock.Anything, mock.MatchedBy(func(in *s3.DeleteBucketInput) bool {
			return aws.ToString(in.Bucket) == "doomed"
		})).Return(&s3.DeleteBucketOutput{}, nil)
		result, err := callTool(t, reg, "s3_delete_bucket", `{"bucket":"doomed","expectedBucketOwner":"123"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if asJSONMap(t, result)["deleted"] != true {
			t.Errorf("result = %v", result)
		}
	})

	t.Run("put object and delete object", func(t *testing.T) {
		reg, s3port := newTestRegistry(t, false)
		s3port.EXPECT().PutObject(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectInput) bool {
			buf, _ := io.ReadAll(in.Body)
			return aws.ToString(in.Bucket) == "b" && aws.ToString(in.Key) == "k" &&
				string(buf) == "hello" && aws.ToString(in.ContentType) == "text/plain" &&
				in.Metadata["m"] == "1"
		})).Return(&s3.PutObjectOutput{ETag: aws.String("etag")}, nil)
		result, err := callTool(t, reg, "s3_put_object", `{"bucket":"b","key":"k","body":"hello","contentType":"text/plain","metadata":{"m":"1"}}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if asJSONMap(t, result)["etag"] != "etag" {
			t.Errorf("result = %v", result)
		}
		s3port.EXPECT().DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return aws.ToString(in.Key) == "k" && aws.ToString(in.VersionId) == "v1"
		})).Return(&s3.DeleteObjectOutput{DeleteMarker: aws.Bool(true), VersionId: aws.String("v2")}, nil)
		result, err = callTool(t, reg, "s3_delete_object", `{"bucket":"b","key":"k","versionId":"v1"}`)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		m := asJSONMap(t, result)
		if m["deleted"] != true || m["deleteMarker"] != true {
			t.Errorf("result = %v", m)
		}
	})
}

type fakeAPIError struct {
	code    string
	message string
}

func (e fakeAPIError) Error() string        { return e.code + ": " + e.message }
func (e fakeAPIError) ErrorCode() string    { return e.code }
func (e fakeAPIError) ErrorMessage() string { return e.message }

func TestS3ReadGetters_PropagateUpstreamErrors(t *testing.T) {
	cases := []struct {
		name  string
		args  string
		setup func(*mockports.S3Port)
	}{
		{
			name: "s3_get_bucket_versioning",
			args: `{"bucket":"b"}`,
			setup: func(p *mockports.S3Port) {
				p.EXPECT().GetBucketVersioning(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "versioning denied"})
			},
		},
		{
			name: "s3_get_bucket_encryption",
			args: `{"bucket":"b"}`,
			setup: func(p *mockports.S3Port) {
				p.EXPECT().GetBucketEncryption(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "encryption denied"})
			},
		},
		{
			name: "s3_get_bucket_tagging",
			args: `{"bucket":"b"}`,
			setup: func(p *mockports.S3Port) {
				p.EXPECT().GetBucketTagging(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "tagging denied"})
			},
		},
		{
			name: "s3_get_bucket_policy",
			args: `{"bucket":"b"}`,
			setup: func(p *mockports.S3Port) {
				p.EXPECT().GetBucketPolicy(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "policy denied"})
			},
		},
		{
			name: "s3_get_bucket_lifecycle_configuration",
			args: `{"bucket":"b"}`,
			setup: func(p *mockports.S3Port) {
				p.EXPECT().GetBucketLifecycleConfiguration(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "lifecycle denied"})
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg, s3port := newTestRegistry(t, false)
			tc.setup(s3port)
			result, err := callTool(t, reg, tc.name, tc.args)
			if err == nil {
				t.Fatalf("expected error, got result %+v", result)
			}
			var toolErr *ToolError
			if !errors.As(err, &toolErr) || toolErr.Kind != KindUpstream {
				t.Fatalf("err = %v, want KindUpstream", err)
			}
			if !strings.Contains(ErrorText(err), "AccessDenied") {
				t.Errorf("ErrorText = %q, want upstream code", ErrorText(err))
			}
		})
	}
}

func TestCapitalizeJSONKeys(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "plain keys only",
			in:   `{"bucket":"my-bucket","nested":{"maxKeys":25}}`,
			want: `{"Bucket":"my-bucket","Nested":{"MaxKeys":25}}`,
		},
		{
			name: "escaped quotes in values preserved",
			in:   `{"command":"say \"hello\" now","note":"quote: \"x\" and backslash \\"}`,
			want: `{"Command":"say \"hello\" now","Note":"quote: \"x\" and backslash \\"}`,
		},
		{
			name: "escaped quotes inside nested value",
			in:   `{"rules":[{"id":"r1","value":"a \"b\" c"}]}`,
			want: `{"Rules":[{"Id":"r1","Value":"a \"b\" c"}]}`,
		},
		{
			name: "already capitalized keys unchanged",
			in:   `{"Rules":[{"ID":"r1","Status":"Enabled"}]}`,
			want: `{"Rules":[{"ID":"r1","Status":"Enabled"}]}`,
		},
		{
			name: "string containing colon is not a key",
			in:   `{"key":"not:a:key","next":"v"}`,
			want: `{"Key":"not:a:key","Next":"v"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := capitalizeJSONKeys(tc.in)
			if got != tc.want {
				t.Errorf("capitalizeJSONKeys(%s) = %s, want %s", tc.in, got, tc.want)
			}
			if !json.Valid([]byte(got)) {
				t.Errorf("result is not valid JSON: %s", got)
			}
		})
	}

	t.Run("decodeAWSConfig keeps escaped value content", func(t *testing.T) {
		var out struct {
			Value string `json:"Value"`
		}
		if err := decodeAWSConfig(json.RawMessage(`{"value":"say \"hi\" now"}`), &out); err != nil {
			t.Fatalf("decodeAWSConfig error = %v", err)
		}
		if out.Value != `say "hi" now` {
			t.Errorf("Value = %q, want %q", out.Value, `say "hi" now`)
		}
	})
}

func TestErrorMapping(t *testing.T) {
	reg, s3port := newTestRegistry(t, false)
	s3port.EXPECT().ListBuckets(mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied by emulator"})

	_, err := callTool(t, reg, "s3_list_buckets", "")
	var toolErr *ToolError
	if !errors.As(err, &toolErr) {
		t.Fatalf("err = %v, want ToolError", err)
	}
	if toolErr.Kind != KindUpstream {
		t.Errorf("Kind = %v, want %v", toolErr.Kind, KindUpstream)
	}
	text := ErrorText(err)
	if !strings.Contains(text, "AccessDenied: denied by emulator") {
		t.Errorf("ErrorText = %q, want upstream code and message", text)
	}
	if !strings.Contains(text, `tool "s3_list_buckets"`) {
		t.Errorf("ErrorText = %q, want tool name", text)
	}
}

func TestRegistry_GenericErrorMapping(t *testing.T) {
	reg := NewRegistry(false)
	if err := reg.Register(ToolSpec{
		Name:    "boom",
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) { return nil, errors.New("kaboom") },
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	_, err := callTool(t, reg, "boom", "")
	var toolErr *ToolError
	if !errors.As(err, &toolErr) || toolErr.Kind != KindExecution {
		t.Fatalf("err = %v, want KindExecution", err)
	}
	if ErrorText(err) != `tool "boom": kaboom` {
		t.Errorf("ErrorText = %q", ErrorText(err))
	}
}
