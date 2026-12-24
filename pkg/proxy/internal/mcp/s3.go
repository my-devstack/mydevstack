package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const (
	s3ServicePrefix  = "s3"
	s3DefaultExpires = int64(3600)
)

// S3Service exposes the S3 proxy port as MCP tools. It depends only on
// ports.ProxyService and never on HTTP handlers or AWS adapters.
type S3Service struct {
	proxy ports.ProxyService
}

// NewS3Service creates the S3 MCP service.
func NewS3Service(proxy ports.ProxyService) *S3Service {
	return &S3Service{proxy: proxy}
}

// RegisterS3 registers every S3 operation tool into reg.
func RegisterS3(reg *Registry, proxy ports.ProxyService) error {
	return NewS3Service(proxy).Register(reg)
}

// Register adds the 27 S3 tools to reg.
func (s *S3Service) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listBuckets", ReadOnly: true, Description: "List all S3 buckets owned by the caller.", Handler: s.listBuckets},
		{OperationID: "createBucket", Description: "Create a new S3 bucket.", Handler: s.createBucket},
		{OperationID: "deleteBucket", Destructive: true, Description: "Permanently delete an S3 bucket after purging all objects and versions.", Handler: s.deleteBucket},
		{OperationID: "headBucket", ReadOnly: true, Description: "Check whether an S3 bucket exists and is accessible.", Handler: s.headBucket},
		{OperationID: "listObjectsV2", ReadOnly: true, Description: "List objects in an S3 bucket with prefix, delimiter and pagination filters.", Handler: s.listObjectsV2},
		{OperationID: "putObject", Description: "Create or overwrite an S3 object with a string body.", Handler: s.putObject},
		{OperationID: "getObject", ReadOnly: true, Description: "Get S3 object metadata and a presigned GET URL; raw bytes are never returned.", Handler: s.getObject},
		{OperationID: "deleteObject", Destructive: true, Description: "Delete an S3 object (optionally a specific version).", Handler: s.deleteObject},
		{OperationID: "headObject", ReadOnly: true, Description: "Get S3 object metadata without reading the object body.", Handler: s.headObject},
		{OperationID: "listObjectVersions", ReadOnly: true, Description: "List object versions and delete markers in an S3 bucket.", Handler: s.listObjectVersions},
		{OperationID: "presignGetObject", ReadOnly: true, Description: "Generate a presigned GET URL for an S3 object.", Handler: s.presignGetObject},
		{OperationID: "presignPutObject", Description: "Generate a presigned PUT URL for an S3 object.", Handler: s.presignPutObject},
		{OperationID: "getBucketVersioning", ReadOnly: true, Description: "Get the versioning state of an S3 bucket.", Handler: s.getBucketVersioning},
		{OperationID: "putBucketVersioning", Description: "Set the versioning state of an S3 bucket.", Handler: s.putBucketVersioning},
		{OperationID: "getBucketEncryption", ReadOnly: true, Description: "Get the default encryption configuration of an S3 bucket.", Handler: s.getBucketEncryption},
		{OperationID: "putBucketEncryption", Description: "Set the default encryption configuration of an S3 bucket.", Handler: s.putBucketEncryption},
		{OperationID: "getBucketTagging", ReadOnly: true, Description: "Get the tag set of an S3 bucket.", Handler: s.getBucketTagging},
		{OperationID: "putBucketTagging", Destructive: true, Description: "Replace the tag set of an S3 bucket.", Handler: s.putBucketTagging},
		{OperationID: "getBucketPolicy", ReadOnly: true, Description: "Get the policy document of an S3 bucket.", Handler: s.getBucketPolicy},
		{OperationID: "putBucketPolicy", Destructive: true, Description: "Replace the policy document of an S3 bucket.", Handler: s.putBucketPolicy},
		{OperationID: "getPublicAccessBlock", ReadOnly: true, Description: "Get the public access block configuration of an S3 bucket.", Handler: s.getPublicAccessBlock},
		{OperationID: "putPublicAccessBlock", Destructive: true, Description: "Set the public access block configuration of an S3 bucket.", Handler: s.putPublicAccessBlock},
		{OperationID: "getBucketNotificationConfiguration", ReadOnly: true, Description: "Get the notification configuration of an S3 bucket.", Handler: s.getBucketNotificationConfiguration},
		{OperationID: "putBucketNotificationConfiguration", Destructive: true, Description: "Replace the notification configuration of an S3 bucket.", Handler: s.putBucketNotificationConfiguration},
		{OperationID: "getBucketLifecycleConfiguration", ReadOnly: true, Description: "Get the lifecycle configuration of an S3 bucket.", Handler: s.getBucketLifecycleConfiguration},
		{OperationID: "putBucketLifecycleConfiguration", Destructive: true, Description: "Replace the lifecycle configuration of an S3 bucket.", Handler: s.putBucketLifecycleConfiguration},
		{OperationID: "deleteBucketLifecycleConfiguration", Destructive: true, Description: "Delete the lifecycle configuration of an S3 bucket.", Handler: s.deleteBucketLifecycleConfiguration},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(s3ServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

func (s *S3Service) client() ports.S3Port { return s.proxy.S3() }

// ---------- input models ----------

type emptyInput struct{}

type createBucketInput struct {
	Bucket string `json:"bucket"`
	ACL    string `json:"acl,omitempty"`
	Region string `json:"region,omitempty"`
}

type deleteBucketInput struct {
	Bucket              string `json:"bucket"`
	ExpectedBucketOwner string `json:"expectedBucketOwner,omitempty"`
}

type bucketInput struct {
	Bucket string `json:"bucket"`
}

type listObjectsV2Input struct {
	Bucket            string `json:"bucket"`
	Prefix            string `json:"prefix,omitempty"`
	Delimiter         string `json:"delimiter,omitempty"`
	MaxKeys           int32  `json:"maxKeys,omitempty"`
	ContinuationToken string `json:"continuationToken,omitempty"`
	StartAfter        string `json:"startAfter,omitempty"`
	EncodingType      string `json:"encodingType,omitempty"`
}

type putObjectInput struct {
	Bucket      string            `json:"bucket"`
	Key         string            `json:"key"`
	Body        string            `json:"body"`
	ContentType string            `json:"contentType,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type objectInput struct {
	Bucket    string `json:"bucket"`
	Key       string `json:"key"`
	VersionID string `json:"versionId,omitempty"`
}

type listObjectVersionsInput struct {
	Bucket          string `json:"bucket"`
	Prefix          string `json:"prefix,omitempty"`
	Delimiter       string `json:"delimiter,omitempty"`
	KeyMarker       string `json:"keyMarker,omitempty"`
	VersionIDMarker string `json:"versionIdMarker,omitempty"`
	MaxKeys         int32  `json:"maxKeys,omitempty"`
}

type presignInput struct {
	Bucket         string `json:"bucket"`
	Key            string `json:"key"`
	ExpiresSeconds int64  `json:"expiresSeconds,omitempty"`
}

type putBucketVersioningInput struct {
	Bucket    string `json:"bucket"`
	Status    string `json:"status"`
	MFADelete string `json:"mfaDelete,omitempty"`
}

type putBucketEncryptionInput struct {
	Bucket           string `json:"bucket"`
	SSEAlgorithm     string `json:"sseAlgorithm"`
	KMSKeyID         string `json:"kmsKeyId,omitempty"`
	BucketKeyEnabled *bool  `json:"bucketKeyEnabled,omitempty"`
}

type tagKV struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type putBucketTaggingInput struct {
	Bucket string  `json:"bucket"`
	Tags   []tagKV `json:"tags"`
}

type putBucketPolicyInput struct {
	Bucket string `json:"bucket"`
	Policy string `json:"policy"`
}

type putPublicAccessBlockInput struct {
	Bucket                string `json:"bucket"`
	BlockPublicACLs       *bool  `json:"blockPublicAcls,omitempty"`
	IgnorePublicACLs      *bool  `json:"ignorePublicAcls,omitempty"`
	BlockPublicPolicy     *bool  `json:"blockPublicPolicy,omitempty"`
	RestrictPublicBuckets *bool  `json:"restrictPublicBuckets,omitempty"`
}

type rawConfigInput struct {
	Bucket        string          `json:"bucket"`
	Configuration json.RawMessage `json:"configuration"`
}

// ---------- output models ----------

type ownerInfo struct {
	DisplayName string `json:"displayName"`
	ID          string `json:"id"`
}

type bucketInfo struct {
	Name         string `json:"name"`
	CreationDate string `json:"creationDate"`
}

type listBucketsResult struct {
	Buckets []bucketInfo `json:"buckets"`
	Owner   *ownerInfo   `json:"owner,omitempty"`
}

type createBucketResult struct {
	Bucket   string `json:"bucket"`
	Location string `json:"location,omitempty"`
}

type deleteBucketResult struct {
	Bucket  string `json:"bucket"`
	Deleted bool   `json:"deleted"`
}

type headBucketResult struct {
	Bucket string `json:"bucket"`
	Status string `json:"status"`
}

type objectInfo struct {
	Key          string `json:"key"`
	LastModified string `json:"lastModified"`
	ETag         string `json:"etag"`
	Size         int64  `json:"size"`
	StorageClass string `json:"storageClass"`
}

type commonPrefix struct {
	Prefix string `json:"prefix"`
}

type listObjectsV2Result struct {
	Name                  string         `json:"name"`
	Prefix                string         `json:"prefix"`
	Delimiter             string         `json:"delimiter"`
	MaxKeys               int32          `json:"maxKeys"`
	KeyCount              int32          `json:"keyCount"`
	IsTruncated           bool           `json:"isTruncated"`
	NextContinuationToken string         `json:"nextContinuationToken,omitempty"`
	Contents              []objectInfo   `json:"contents"`
	CommonPrefixes        []commonPrefix `json:"commonPrefixes"`
}

type putObjectResult struct {
	Bucket    string `json:"bucket"`
	Key       string `json:"key"`
	ETag      string `json:"etag"`
	VersionID string `json:"versionId,omitempty"`
}

type getObjectResult struct {
	Bucket           string            `json:"bucket"`
	Key              string            `json:"key"`
	ContentType      string            `json:"contentType"`
	ContentLength    int64             `json:"contentLength"`
	ETag             string            `json:"etag"`
	LastModified     string            `json:"lastModified"`
	VersionID        string            `json:"versionId,omitempty"`
	Metadata         map[string]string `json:"metadata"`
	PresignedURL     string            `json:"presignedUrl"`
	ExpiresInSeconds int64             `json:"expiresInSeconds"`
	BodyOmitted      bool              `json:"bodyOmitted"`
}

type deleteObjectResult struct {
	Bucket       string `json:"bucket"`
	Key          string `json:"key"`
	VersionID    string `json:"versionId,omitempty"`
	DeleteMarker bool   `json:"deleteMarker"`
	Deleted      bool   `json:"deleted"`
}

type headObjectResult struct {
	Bucket        string            `json:"bucket"`
	Key           string            `json:"key"`
	ContentType   string            `json:"contentType"`
	ContentLength int64             `json:"contentLength"`
	ETag          string            `json:"etag"`
	LastModified  string            `json:"lastModified"`
	VersionID     string            `json:"versionId,omitempty"`
	Metadata      map[string]string `json:"metadata"`
}

type versionInfo struct {
	Key          string     `json:"key"`
	VersionID    string     `json:"versionId"`
	IsLatest     bool       `json:"isLatest"`
	LastModified string     `json:"lastModified"`
	ETag         string     `json:"etag"`
	Size         int64      `json:"size"`
	StorageClass string     `json:"storageClass"`
	Owner        *ownerInfo `json:"owner,omitempty"`
}

type deleteMarkerInfo struct {
	Key          string     `json:"key"`
	VersionID    string     `json:"versionId"`
	IsLatest     bool       `json:"isLatest"`
	LastModified string     `json:"lastModified"`
	Owner        *ownerInfo `json:"owner,omitempty"`
}

type listObjectVersionsResult struct {
	Name                string             `json:"name"`
	Prefix              string             `json:"prefix"`
	Delimiter           string             `json:"delimiter"`
	KeyMarker           string             `json:"keyMarker"`
	VersionIDMarker     string             `json:"versionIdMarker"`
	MaxKeys             int32              `json:"maxKeys"`
	IsTruncated         bool               `json:"isTruncated"`
	NextKeyMarker       string             `json:"nextKeyMarker,omitempty"`
	NextVersionIDMarker string             `json:"nextVersionIdMarker,omitempty"`
	Versions            []versionInfo      `json:"versions"`
	DeleteMarkers       []deleteMarkerInfo `json:"deleteMarkers"`
	CommonPrefixes      []commonPrefix     `json:"commonPrefixes"`
}

type presignResult struct {
	Bucket           string `json:"bucket"`
	Key              string `json:"key"`
	Method           string `json:"method"`
	URL              string `json:"url"`
	ExpiresInSeconds int64  `json:"expiresInSeconds"`
}

type bucketVersioningResult struct {
	Bucket    string `json:"bucket"`
	Status    string `json:"status"`
	MFADelete string `json:"mfaDelete"`
}

type encryptionRule struct {
	SSEAlgorithm     string `json:"sseAlgorithm"`
	KMSKeyID         string `json:"kmsKeyId,omitempty"`
	BucketKeyEnabled bool   `json:"bucketKeyEnabled"`
}

type bucketEncryptionResult struct {
	Bucket string           `json:"bucket"`
	Rules  []encryptionRule `json:"rules"`
}

type bucketTaggingResult struct {
	Bucket string  `json:"bucket"`
	Tags   []tagKV `json:"tags"`
}

type bucketPolicyResult struct {
	Bucket string `json:"bucket"`
	Policy string `json:"policy"`
}

type publicAccessBlockResult struct {
	Bucket                string `json:"bucket"`
	BlockPublicACLs       bool   `json:"blockPublicAcls"`
	IgnorePublicACLs      bool   `json:"ignorePublicAcls"`
	BlockPublicPolicy     bool   `json:"blockPublicPolicy"`
	RestrictPublicBuckets bool   `json:"restrictPublicBuckets"`
}

type bucketConfigResult struct {
	Bucket        string          `json:"bucket"`
	Configuration json.RawMessage `json:"configuration"`
}

type bucketMutationResult struct {
	Bucket  string `json:"bucket"`
	Updated bool   `json:"updated"`
}

// ---------- handlers ----------

func (s *S3Service) listBuckets(ctx context.Context, args json.RawMessage) (any, error) {
	var in emptyInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	out, err := s.client().ListBuckets(ctx)
	if err != nil {
		return nil, err
	}
	result := listBucketsResult{Buckets: []bucketInfo{}}
	if out == nil {
		return result, nil
	}
	for _, b := range out.Buckets {
		result.Buckets = append(result.Buckets, bucketInfo{
			Name:         strVal(b.Name),
			CreationDate: formatTime(b.CreationDate),
		})
	}
	if out.Owner != nil {
		result.Owner = &ownerInfo{DisplayName: strVal(out.Owner.DisplayName), ID: strVal(out.Owner.ID)}
	}
	return result, nil
}

func (s *S3Service) createBucket(ctx context.Context, args json.RawMessage) (any, error) {
	var in createBucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	input := &s3.CreateBucketInput{Bucket: aws.String(in.Bucket)}
	if in.ACL != "" {
		input.ACL = s3types.BucketCannedACL(in.ACL)
	}
	if in.Region != "" {
		input.CreateBucketConfiguration = &s3types.CreateBucketConfiguration{
			LocationConstraint: s3types.BucketLocationConstraint(in.Region),
		}
	}
	out, err := s.client().CreateBucket(ctx, input)
	if err != nil {
		return nil, err
	}
	result := createBucketResult{Bucket: in.Bucket}
	if out != nil {
		result.Location = strVal(out.Location)
	}
	return result, nil
}

func (s *S3Service) deleteBucket(ctx context.Context, args json.RawMessage) (any, error) {
	var in deleteBucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if err := s.purgeBucketObjects(ctx, in.Bucket); err != nil {
		return nil, err
	}
	input := &s3.DeleteBucketInput{Bucket: aws.String(in.Bucket)}
	if in.ExpectedBucketOwner != "" {
		input.ExpectedBucketOwner = aws.String(in.ExpectedBucketOwner)
	}
	if _, err := s.client().DeleteBucket(ctx, input); err != nil {
		return nil, err
	}
	return deleteBucketResult{Bucket: in.Bucket, Deleted: true}, nil
}

func (s *S3Service) purgeBucketObjects(ctx context.Context, bucket string) error {
	for iteration := 0; iteration < 1000; iteration++ {
		var objects []s3types.ObjectIdentifier
		var keyMarker, versionIDMarker *string
		for {
			input := &s3.ListObjectVersionsInput{
				Bucket:  aws.String(bucket),
				MaxKeys: aws.Int32(1000),
			}
			if keyMarker != nil {
				input.KeyMarker = keyMarker
			}
			if versionIDMarker != nil {
				input.VersionIdMarker = versionIDMarker
			}
			page, err := s.client().ListObjectVersions(ctx, input)
			if err != nil {
				return fmt.Errorf("list object versions: %w", err)
			}
			if page == nil {
				break
			}
			for _, v := range page.Versions {
				if v.Key == nil {
					continue
				}
				obj := s3types.ObjectIdentifier{Key: v.Key}
				if v.VersionId != nil {
					obj.VersionId = v.VersionId
				}
				objects = append(objects, obj)
			}
			for _, dm := range page.DeleteMarkers {
				if dm.Key == nil {
					continue
				}
				obj := s3types.ObjectIdentifier{Key: dm.Key}
				if dm.VersionId != nil {
					obj.VersionId = dm.VersionId
				}
				objects = append(objects, obj)
			}
			if page.IsTruncated == nil || !*page.IsTruncated {
				break
			}
			if page.NextKeyMarker == nil && page.NextVersionIdMarker == nil {
				break
			}
			if strVal(page.NextKeyMarker) == strVal(keyMarker) && strVal(page.NextVersionIdMarker) == strVal(versionIDMarker) {
				return fmt.Errorf("list object versions: pagination markers did not advance for bucket %s", bucket)
			}
			keyMarker = page.NextKeyMarker
			versionIDMarker = page.NextVersionIdMarker
		}
		if len(objects) == 0 {
			return nil
		}
		for start := 0; start < len(objects); start += 1000 {
			end := min(start+1000, len(objects))
			result, err := s.client().DeleteObjects(ctx, &s3.DeleteObjectsInput{
				Bucket: aws.String(bucket),
				Delete: &s3types.Delete{Objects: objects[start:end], Quiet: aws.Bool(true)},
			})
			if err != nil {
				return fmt.Errorf("delete objects: %w", err)
			}
			if result != nil && len(result.Errors) > 0 {
				first := result.Errors[0]
				return fmt.Errorf("delete object %s: %s: %s", strVal(first.Key), strVal(first.Code), strVal(first.Message))
			}
		}
	}
	return fmt.Errorf("bucket %s purge exceeded iterations", bucket)
}

func (s *S3Service) headBucket(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if _, err := s.client().HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(in.Bucket)}); err != nil {
		return nil, err
	}
	return headBucketResult{Bucket: in.Bucket, Status: "OK"}, nil
}

func (s *S3Service) listObjectsV2(ctx context.Context, args json.RawMessage) (any, error) {
	var in listObjectsV2Input
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	input := &s3.ListObjectsV2Input{Bucket: aws.String(in.Bucket)}
	if in.Prefix != "" {
		input.Prefix = aws.String(in.Prefix)
	}
	if in.Delimiter != "" {
		input.Delimiter = aws.String(in.Delimiter)
	}
	if in.MaxKeys > 0 {
		input.MaxKeys = aws.Int32(in.MaxKeys)
	}
	if in.ContinuationToken != "" {
		input.ContinuationToken = aws.String(in.ContinuationToken)
	}
	if in.StartAfter != "" {
		input.StartAfter = aws.String(in.StartAfter)
	}
	if in.EncodingType != "" {
		input.EncodingType = s3types.EncodingType(in.EncodingType)
	}
	out, err := s.client().ListObjectsV2(ctx, input)
	if err != nil {
		return nil, err
	}
	result := listObjectsV2Result{
		Name:           in.Bucket,
		Prefix:         in.Prefix,
		Delimiter:      in.Delimiter,
		Contents:       []objectInfo{},
		CommonPrefixes: []commonPrefix{},
	}
	if out == nil {
		return result, nil
	}
	result.Name = strVal(out.Name)
	result.Prefix = strVal(out.Prefix)
	result.Delimiter = strVal(out.Delimiter)
	result.MaxKeys = int32Val(out.MaxKeys)
	result.KeyCount = int32Val(out.KeyCount)
	result.IsTruncated = boolVal(out.IsTruncated)
	result.NextContinuationToken = strVal(out.NextContinuationToken)
	for _, obj := range out.Contents {
		result.Contents = append(result.Contents, objectInfo{
			Key:          strVal(obj.Key),
			LastModified: formatTime(obj.LastModified),
			ETag:         strVal(obj.ETag),
			Size:         int64Val(obj.Size),
			StorageClass: string(obj.StorageClass),
		})
	}
	for _, p := range out.CommonPrefixes {
		result.CommonPrefixes = append(result.CommonPrefixes, commonPrefix{Prefix: strVal(p.Prefix)})
	}
	return result, nil
}

func (s *S3Service) putObject(ctx context.Context, args json.RawMessage) (any, error) {
	var in putObjectInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if err := requireKey(in.Key); err != nil {
		return nil, err
	}
	input := &s3.PutObjectInput{
		Bucket: aws.String(in.Bucket),
		Key:    aws.String(in.Key),
		Body:   strings.NewReader(in.Body),
	}
	if in.ContentType != "" {
		input.ContentType = aws.String(in.ContentType)
	}
	if len(in.Metadata) > 0 {
		input.Metadata = in.Metadata
	}
	out, err := s.client().PutObject(ctx, input)
	if err != nil {
		return nil, err
	}
	result := putObjectResult{Bucket: in.Bucket, Key: in.Key}
	if out != nil {
		result.ETag = strVal(out.ETag)
		result.VersionID = strVal(out.VersionId)
	}
	return result, nil
}

func (s *S3Service) getObject(ctx context.Context, args json.RawMessage) (any, error) {
	var in objectInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if err := requireKey(in.Key); err != nil {
		return nil, err
	}
	input := &s3.GetObjectInput{Bucket: aws.String(in.Bucket), Key: aws.String(in.Key)}
	if in.VersionID != "" {
		input.VersionId = aws.String(in.VersionID)
	}
	out, err := s.client().GetObject(ctx, input)
	if err != nil {
		return nil, err
	}
	if out != nil && out.Body != nil {
		_ = out.Body.Close()
	}
	expires := time.Duration(s3DefaultExpires) * time.Second
	url, err := s.client().PresignGetObject(ctx, in.Bucket, in.Key, expires)
	if err != nil {
		return nil, fmt.Errorf("presign get object: %w", err)
	}
	result := getObjectResult{
		Bucket:           in.Bucket,
		Key:              in.Key,
		Metadata:         map[string]string{},
		PresignedURL:     url,
		ExpiresInSeconds: s3DefaultExpires,
		BodyOmitted:      true,
	}
	if out != nil {
		result.ContentType = strVal(out.ContentType)
		result.ContentLength = int64Val(out.ContentLength)
		result.ETag = strVal(out.ETag)
		result.LastModified = formatTime(out.LastModified)
		result.VersionID = strVal(out.VersionId)
		if out.Metadata != nil {
			result.Metadata = out.Metadata
		}
	}
	return result, nil
}

func (s *S3Service) deleteObject(ctx context.Context, args json.RawMessage) (any, error) {
	var in objectInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if err := requireKey(in.Key); err != nil {
		return nil, err
	}
	input := &s3.DeleteObjectInput{Bucket: aws.String(in.Bucket), Key: aws.String(in.Key)}
	if in.VersionID != "" {
		input.VersionId = aws.String(in.VersionID)
	}
	out, err := s.client().DeleteObject(ctx, input)
	if err != nil {
		return nil, err
	}
	result := deleteObjectResult{Bucket: in.Bucket, Key: in.Key, Deleted: true}
	if out != nil {
		result.VersionID = strVal(out.VersionId)
		result.DeleteMarker = boolVal(out.DeleteMarker)
	}
	return result, nil
}

func (s *S3Service) headObject(ctx context.Context, args json.RawMessage) (any, error) {
	var in objectInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if err := requireKey(in.Key); err != nil {
		return nil, err
	}
	input := &s3.HeadObjectInput{Bucket: aws.String(in.Bucket), Key: aws.String(in.Key)}
	if in.VersionID != "" {
		input.VersionId = aws.String(in.VersionID)
	}
	out, err := s.client().HeadObject(ctx, input)
	if err != nil {
		return nil, err
	}
	result := headObjectResult{Bucket: in.Bucket, Key: in.Key, Metadata: map[string]string{}}
	if out != nil {
		result.ContentType = strVal(out.ContentType)
		result.ContentLength = int64Val(out.ContentLength)
		result.ETag = strVal(out.ETag)
		result.LastModified = formatTime(out.LastModified)
		result.VersionID = strVal(out.VersionId)
		if out.Metadata != nil {
			result.Metadata = out.Metadata
		}
	}
	return result, nil
}

func (s *S3Service) listObjectVersions(ctx context.Context, args json.RawMessage) (any, error) {
	var in listObjectVersionsInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	input := &s3.ListObjectVersionsInput{Bucket: aws.String(in.Bucket)}
	if in.Prefix != "" {
		input.Prefix = aws.String(in.Prefix)
	}
	if in.Delimiter != "" {
		input.Delimiter = aws.String(in.Delimiter)
	}
	if in.KeyMarker != "" {
		input.KeyMarker = aws.String(in.KeyMarker)
	}
	if in.VersionIDMarker != "" {
		input.VersionIdMarker = aws.String(in.VersionIDMarker)
	}
	if in.MaxKeys > 0 {
		input.MaxKeys = aws.Int32(in.MaxKeys)
	}
	out, err := s.client().ListObjectVersions(ctx, input)
	if err != nil {
		return nil, err
	}
	result := listObjectVersionsResult{
		Name:           in.Bucket,
		Versions:       []versionInfo{},
		DeleteMarkers:  []deleteMarkerInfo{},
		CommonPrefixes: []commonPrefix{},
	}
	if out == nil {
		return result, nil
	}
	result.Name = strVal(out.Name)
	result.Prefix = strVal(out.Prefix)
	result.Delimiter = strVal(out.Delimiter)
	result.KeyMarker = strVal(out.KeyMarker)
	result.VersionIDMarker = strVal(out.VersionIdMarker)
	result.MaxKeys = int32Val(out.MaxKeys)
	result.IsTruncated = boolVal(out.IsTruncated)
	result.NextKeyMarker = strVal(out.NextKeyMarker)
	result.NextVersionIDMarker = strVal(out.NextVersionIdMarker)
	for _, v := range out.Versions {
		result.Versions = append(result.Versions, versionInfo{
			Key:          strVal(v.Key),
			VersionID:    strVal(v.VersionId),
			IsLatest:     boolVal(v.IsLatest),
			LastModified: formatTime(v.LastModified),
			ETag:         strVal(v.ETag),
			Size:         int64Val(v.Size),
			StorageClass: string(v.StorageClass),
			Owner:        mapOwner(v.Owner),
		})
	}
	for _, dm := range out.DeleteMarkers {
		result.DeleteMarkers = append(result.DeleteMarkers, deleteMarkerInfo{
			Key:          strVal(dm.Key),
			VersionID:    strVal(dm.VersionId),
			IsLatest:     boolVal(dm.IsLatest),
			LastModified: formatTime(dm.LastModified),
			Owner:        mapOwner(dm.Owner),
		})
	}
	for _, p := range out.CommonPrefixes {
		result.CommonPrefixes = append(result.CommonPrefixes, commonPrefix{Prefix: strVal(p.Prefix)})
	}
	return result, nil
}

func (s *S3Service) presignGetObject(ctx context.Context, args json.RawMessage) (any, error) {
	return s.presign(ctx, args, "GET", s.client().PresignGetObject)
}

func (s *S3Service) presignPutObject(ctx context.Context, args json.RawMessage) (any, error) {
	return s.presign(ctx, args, "PUT", s.client().PresignPutObject)
}

func (s *S3Service) presign(ctx context.Context, args json.RawMessage, method string, fn func(context.Context, string, string, time.Duration) (string, error)) (any, error) {
	var in presignInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if err := requireKey(in.Key); err != nil {
		return nil, err
	}
	expires := in.ExpiresSeconds
	if expires == 0 {
		expires = s3DefaultExpires
	}
	if expires < 0 {
		return nil, fmt.Errorf("%w: expiresSeconds must be positive", ErrInvalidArguments)
	}
	url, err := fn(ctx, in.Bucket, in.Key, time.Duration(expires)*time.Second)
	if err != nil {
		return nil, err
	}
	return presignResult{
		Bucket:           in.Bucket,
		Key:              in.Key,
		Method:           method,
		URL:              url,
		ExpiresInSeconds: expires,
	}, nil
}

func (s *S3Service) getBucketVersioning(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	out, err := s.client().GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	result := bucketVersioningResult{Bucket: in.Bucket}
	if out != nil {
		result.Status = string(out.Status)
		result.MFADelete = string(out.MFADelete)
	}
	return result, nil
}

func (s *S3Service) putBucketVersioning(ctx context.Context, args json.RawMessage) (any, error) {
	var in putBucketVersioningInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if in.Status == "" {
		return nil, fmt.Errorf("%w: status is required", ErrInvalidArguments)
	}
	vc := &s3types.VersioningConfiguration{Status: s3types.BucketVersioningStatus(in.Status)}
	if in.MFADelete != "" {
		vc.MFADelete = s3types.MFADelete(in.MFADelete)
	}
	if _, err := s.client().PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{
		Bucket:                 aws.String(in.Bucket),
		VersioningConfiguration: vc,
	}); err != nil {
		return nil, err
	}
	return bucketVersioningResult(in), nil
}

func (s *S3Service) getBucketEncryption(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	result := bucketEncryptionResult{Bucket: in.Bucket, Rules: []encryptionRule{}}
	out, err := s.client().GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	if out == nil || out.ServerSideEncryptionConfiguration == nil {
		return result, nil
	}
	for _, rule := range out.ServerSideEncryptionConfiguration.Rules {
		r := encryptionRule{BucketKeyEnabled: boolVal(rule.BucketKeyEnabled)}
		if rule.ApplyServerSideEncryptionByDefault != nil {
			r.SSEAlgorithm = string(rule.ApplyServerSideEncryptionByDefault.SSEAlgorithm)
			r.KMSKeyID = strVal(rule.ApplyServerSideEncryptionByDefault.KMSMasterKeyID)
		}
		result.Rules = append(result.Rules, r)
	}
	return result, nil
}

func (s *S3Service) putBucketEncryption(ctx context.Context, args json.RawMessage) (any, error) {
	var in putBucketEncryptionInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if in.SSEAlgorithm == "" {
		return nil, fmt.Errorf("%w: sseAlgorithm is required", ErrInvalidArguments)
	}
	rule := s3types.ServerSideEncryptionRule{
		ApplyServerSideEncryptionByDefault: &s3types.ServerSideEncryptionByDefault{
			SSEAlgorithm: s3types.ServerSideEncryption(in.SSEAlgorithm),
		},
		BucketKeyEnabled: in.BucketKeyEnabled,
	}
	if in.KMSKeyID != "" {
		rule.ApplyServerSideEncryptionByDefault.KMSMasterKeyID = aws.String(in.KMSKeyID)
	}
	if _, err := s.client().PutBucketEncryption(ctx, &s3.PutBucketEncryptionInput{
		Bucket: aws.String(in.Bucket),
		ServerSideEncryptionConfiguration: &s3types.ServerSideEncryptionConfiguration{
			Rules: []s3types.ServerSideEncryptionRule{rule},
		},
	}); err != nil {
		return nil, err
	}
	return bucketMutationResult{Bucket: in.Bucket, Updated: true}, nil
}

func (s *S3Service) getBucketTagging(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	result := bucketTaggingResult{Bucket: in.Bucket, Tags: []tagKV{}}
	out, err := s.client().GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	if out != nil {
		for _, t := range out.TagSet {
			result.Tags = append(result.Tags, tagKV{Key: strVal(t.Key), Value: strVal(t.Value)})
		}
	}
	return result, nil
}

func (s *S3Service) putBucketTagging(ctx context.Context, args json.RawMessage) (any, error) {
	var in putBucketTaggingInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	tags := make([]s3types.Tag, 0, len(in.Tags))
	for _, t := range in.Tags {
		tags = append(tags, s3types.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	if _, err := s.client().PutBucketTagging(ctx, &s3.PutBucketTaggingInput{
		Bucket:  aws.String(in.Bucket),
		Tagging: &s3types.Tagging{TagSet: tags},
	}); err != nil {
		return nil, err
	}
	return bucketMutationResult{Bucket: in.Bucket, Updated: true}, nil
}

func (s *S3Service) getBucketPolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	result := bucketPolicyResult{Bucket: in.Bucket}
	out, err := s.client().GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return result, nil
	}
	result.Policy = strVal(out.Policy)
	return result, nil
}

func (s *S3Service) putBucketPolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in putBucketPolicyInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Policy) == "" {
		return nil, fmt.Errorf("%w: policy is required", ErrInvalidArguments)
	}
	if !json.Valid([]byte(in.Policy)) {
		return nil, fmt.Errorf("%w: policy must be valid JSON", ErrInvalidArguments)
	}
	if _, err := s.client().PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(in.Bucket),
		Policy: aws.String(in.Policy),
	}); err != nil {
		return nil, err
	}
	return bucketMutationResult{Bucket: in.Bucket, Updated: true}, nil
}

func (s *S3Service) getPublicAccessBlock(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	out, err := s.client().GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	result := publicAccessBlockResult{Bucket: in.Bucket}
	if out != nil && out.PublicAccessBlockConfiguration != nil {
		cfg := out.PublicAccessBlockConfiguration
		result.BlockPublicACLs = boolVal(cfg.BlockPublicAcls)
		result.IgnorePublicACLs = boolVal(cfg.IgnorePublicAcls)
		result.BlockPublicPolicy = boolVal(cfg.BlockPublicPolicy)
		result.RestrictPublicBuckets = boolVal(cfg.RestrictPublicBuckets)
	}
	return result, nil
}

func (s *S3Service) putPublicAccessBlock(ctx context.Context, args json.RawMessage) (any, error) {
	var in putPublicAccessBlockInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	cfg := &s3types.PublicAccessBlockConfiguration{
		BlockPublicAcls:       in.BlockPublicACLs,
		IgnorePublicAcls:      in.IgnorePublicACLs,
		BlockPublicPolicy:     in.BlockPublicPolicy,
		RestrictPublicBuckets: in.RestrictPublicBuckets,
	}
	if _, err := s.client().PutPublicAccessBlock(ctx, &s3.PutPublicAccessBlockInput{
		Bucket:                         aws.String(in.Bucket),
		PublicAccessBlockConfiguration: cfg,
	}); err != nil {
		return nil, err
	}
	return bucketMutationResult{Bucket: in.Bucket, Updated: true}, nil
}

func (s *S3Service) getBucketNotificationConfiguration(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	out, err := s.client().GetBucketNotificationConfiguration(ctx, &s3.GetBucketNotificationConfigurationInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	raw := json.RawMessage(`{}`)
	if out != nil {
		data, mErr := json.Marshal(out)
		if mErr != nil {
			return nil, fmt.Errorf("encode notification configuration: %w", mErr)
		}
		raw = data
	}
	return bucketConfigResult{Bucket: in.Bucket, Configuration: raw}, nil
}

func (s *S3Service) putBucketNotificationConfiguration(ctx context.Context, args json.RawMessage) (any, error) {
	var in rawConfigInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(in.Configuration)) == 0 {
		return nil, fmt.Errorf("%w: configuration is required", ErrInvalidArguments)
	}
	var cfg s3types.NotificationConfiguration
	if err := decodeAWSConfig(in.Configuration, &cfg); err != nil {
		return nil, fmt.Errorf("%w: configuration: %v", ErrInvalidArguments, err)
	}
	if _, err := s.client().PutBucketNotificationConfiguration(ctx, &s3.PutBucketNotificationConfigurationInput{
		Bucket:                  aws.String(in.Bucket),
		NotificationConfiguration: &cfg,
	}); err != nil {
		return nil, err
	}
	return bucketMutationResult{Bucket: in.Bucket, Updated: true}, nil
}

func (s *S3Service) getBucketLifecycleConfiguration(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	raw := json.RawMessage(`{"Rules":[]}`)
	out, err := s.client().GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{Bucket: aws.String(in.Bucket)})
	if err != nil {
		return nil, err
	}
	if out != nil {
		data, mErr := json.Marshal(out)
		if mErr != nil {
			return nil, fmt.Errorf("encode lifecycle configuration: %w", mErr)
		}
		raw = data
	}
	return bucketConfigResult{Bucket: in.Bucket, Configuration: raw}, nil
}

func (s *S3Service) putBucketLifecycleConfiguration(ctx context.Context, args json.RawMessage) (any, error) {
	var in rawConfigInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(in.Configuration)) == 0 {
		return nil, fmt.Errorf("%w: configuration is required", ErrInvalidArguments)
	}
	var cfg s3types.BucketLifecycleConfiguration
	if err := decodeAWSConfig(in.Configuration, &cfg); err != nil {
		return nil, fmt.Errorf("%w: configuration: %v", ErrInvalidArguments, err)
	}
	if _, err := s.client().PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{
		Bucket:                 aws.String(in.Bucket),
		LifecycleConfiguration: &cfg,
	}); err != nil {
		return nil, err
	}
	return bucketMutationResult{Bucket: in.Bucket, Updated: true}, nil
}

func (s *S3Service) deleteBucketLifecycleConfiguration(ctx context.Context, args json.RawMessage) (any, error) {
	var in bucketInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireBucket(in.Bucket); err != nil {
		return nil, err
	}
	if _, err := s.client().DeleteBucketLifecycle(ctx, &s3.DeleteBucketLifecycleInput{Bucket: aws.String(in.Bucket)}); err != nil {
		return nil, err
	}
	return deleteBucketResult{Bucket: in.Bucket, Deleted: true}, nil
}

// ---------- helpers ----------

func requireBucket(bucket string) error {
	if strings.TrimSpace(bucket) == "" {
		return fmt.Errorf("%w: bucket is required", ErrInvalidArguments)
	}
	return nil
}

func requireKey(key string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("%w: key is required", ErrInvalidArguments)
	}
	return nil
}

func strVal(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func int64Val(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

func int32Val(v *int32) int32 {
	if v == nil {
		return 0
	}
	return *v
}

func boolVal(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}

func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func mapOwner(owner *s3types.Owner) *ownerInfo {
	if owner == nil {
		return nil
	}
	return &ownerInfo{DisplayName: strVal(owner.DisplayName), ID: strVal(owner.ID)}
}

// decodeAWSConfig decodes a JSON object into AWS SDK structs. encoding/json
// matches SDK struct field names case-insensitively, so user-supplied map keys
// (tags, stage variables, request templates, ...) are preserved verbatim.
func decodeAWSConfig(raw json.RawMessage, target any) error {
	return json.Unmarshal(raw, target)
}

// capitalizeJSONKeys upper-cases the first letter of every JSON object key
// while leaving string values untouched. Escaped quotes inside strings are
// handled so values are never corrupted.
func capitalizeJSONKeys(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '"' {
			b.WriteByte(s[i])
			i++
			continue
		}
		start := i
		i++
		escaped := false
		for i < len(s) {
			c := s[i]
			if escaped {
				escaped = false
				i++
				continue
			}
			if c == '\\' {
				escaped = true
				i++
				continue
			}
			if c == '"' {
				i++
				break
			}
			i++
		}
		literal := s[start:i]
		j := i
		for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
			j++
		}
		if j < len(s) && s[j] == ':' {
			literal = capitalizeFirstKeyLetter(literal)
		}
		b.WriteString(literal)
	}
	return b.String()
}

// capitalizeFirstKeyLetter upper-cases the first ASCII letter in a quoted
// JSON key literal. Escaped keys and non-letter starts are left as-is.
func capitalizeFirstKeyLetter(literal string) string {
	if len(literal) < 2 || literal[0] != '"' {
		return literal
	}
	c := literal[1]
	if c == '\\' || c == '"' {
		return literal
	}
	if c >= 'a' && c <= 'z' {
		return literal[:1] + string(c-'a'+'A') + literal[2:]
	}
	return literal
}
