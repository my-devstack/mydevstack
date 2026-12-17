package httphandlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/go-chi/chi/v5"
)

func (h *ProxyHandler) listBuckets(w http.ResponseWriter, r *http.Request) {
	result, err := h.Svc.S3().ListBuckets(h.ctx)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to list buckets", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) listObjectsV2(w http.ResponseWriter, r *http.Request) {
	// Read params from body (POST) or query string (GET)
	prefix := r.URL.Query().Get("prefix")
	delimiter := r.URL.Query().Get("delimiter")
	maxKeysStr := r.URL.Query().Get("maxKeys")
	continuationToken := r.URL.Query().Get("continuationToken")
	startAfter := r.URL.Query().Get("startAfter")
	encodingType := r.URL.Query().Get("encodingType")

	// Also try parsing JSON body for backward compatibility (POST calls)
	if bodyBytes := readBody(r); len(bodyBytes) > 0 {
		var body struct {
			Prefix            string `json:"Prefix"`
			Delimiter         string `json:"Delimiter"`
			MaxKeys           int32  `json:"MaxKeys"`
			ContinuationToken string `json:"ContinuationToken"`
			StartAfter        string `json:"StartAfter"`
			FetchOwner        bool   `json:"FetchOwner"`
			EncodingType      string `json:"EncodingType"`
		}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			sendError(w, http.StatusBadRequest, "Invalid request body", err)
			return
		}
		if body.Prefix != "" {
			prefix = body.Prefix
		}
		if body.Delimiter != "" {
			delimiter = body.Delimiter
		}
		if body.MaxKeys > 0 {
			maxKeysStr = fmt.Sprint(body.MaxKeys)
		}
		if body.ContinuationToken != "" {
			continuationToken = body.ContinuationToken
		}
		if body.StartAfter != "" {
			startAfter = body.StartAfter
		}
		if body.EncodingType != "" {
			encodingType = body.EncodingType
		}
	}

	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	if prefix != "" {
		input.Prefix = aws.String(prefix)
	}
	if delimiter != "" {
		input.Delimiter = aws.String(delimiter)
	}
	if maxKeysStr != "" {
		var mk int
		if _, err := fmt.Sscanf(maxKeysStr, "%d", &mk); err == nil && mk > 0 {
			input.MaxKeys = aws.Int32(int32(mk))
		}
	}
	if continuationToken != "" {
		input.ContinuationToken = aws.String(continuationToken)
	}
	if startAfter != "" {
		input.StartAfter = aws.String(startAfter)
	}
	if encodingType != "" {
		input.EncodingType = s3types.EncodingType(encodingType)
	}

	result, err := h.Svc.S3().ListObjectsV2(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to list objects", err)
		return
	}

	type objInfo struct {
		Key          string
		LastModified string
		ETag         string
		Size         int64
		StorageClass string
	}

	type listObjectsV2Output struct {
		IsTruncated           bool
		NextContinuationToken *string
		Contents              []objInfo
		CommonPrefixes        []struct{ Prefix string }
	}

	output := listObjectsV2Output{
		IsTruncated:           result.IsTruncated != nil && *result.IsTruncated,
		NextContinuationToken: result.NextContinuationToken,
	}

	for _, obj := range result.Contents {
		output.Contents = append(output.Contents, objInfo{
			Key:          *obj.Key,
			LastModified: obj.LastModified.UTC().Format("2006-01-02T15:04:05Z"),
			ETag:         *obj.ETag,
			Size:         *obj.Size,
			StorageClass: string(obj.StorageClass),
		})
	}

	for _, p := range result.CommonPrefixes {
		output.CommonPrefixes = append(output.CommonPrefixes, struct{ Prefix string }{Prefix: *p.Prefix})
	}

	writeJSON(w, http.StatusOK, output)
}

func (h *ProxyHandler) listObjectVersions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	input := &s3.ListObjectVersionsInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	if prefix := q.Get("prefix"); prefix != "" {
		input.Prefix = aws.String(prefix)
	}
	if delimiter := q.Get("delimiter"); delimiter != "" {
		input.Delimiter = aws.String(delimiter)
	}
	if keyMarker := q.Get("keyMarker"); keyMarker != "" {
		input.KeyMarker = aws.String(keyMarker)
	}
	if versionIdMarker := q.Get("versionIdMarker"); versionIdMarker != "" {
		input.VersionIdMarker = aws.String(versionIdMarker)
	}
	if maxKeysStr := q.Get("maxKeys"); maxKeysStr != "" {
		var mk int
		if _, err := fmt.Sscanf(maxKeysStr, "%d", &mk); err == nil && mk > 0 {
			input.MaxKeys = aws.Int32(int32(mk))
		}
	}

	result, err := h.Svc.S3().ListObjectVersions(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to list object versions", err)
		return
	}

	type versionInfo struct {
		Key          string
		VersionId    string
		IsLatest     bool
		LastModified string
		ETag         string
		Size         int64
		StorageClass string
		Owner        *s3OwnerInfo
	}
	type deleteMarkerInfo struct {
		Key          string
		VersionId    string
		IsLatest     bool
		LastModified string
		Owner        *s3OwnerInfo
	}
	type listObjectVersionsOutput struct {
		Name                *string
		Prefix              *string
		Delimiter           *string
		MaxKeys             *int32
		KeyMarker           *string
		VersionIdMarker     *string
		IsTruncated         bool
		NextKeyMarker       *string
		NextVersionIdMarker *string
		Versions            []versionInfo
		DeleteMarkers       []deleteMarkerInfo
		CommonPrefixes      []struct{ Prefix string }
	}

	output := listObjectVersionsOutput{
		Name:                result.Name,
		Prefix:              result.Prefix,
		Delimiter:           result.Delimiter,
		MaxKeys:             result.MaxKeys,
		KeyMarker:           result.KeyMarker,
		VersionIdMarker:     result.VersionIdMarker,
		IsTruncated:         result.IsTruncated != nil && *result.IsTruncated,
		NextKeyMarker:       result.NextKeyMarker,
		NextVersionIdMarker: result.NextVersionIdMarker,
	}

	for _, v := range result.Versions {
		output.Versions = append(output.Versions, versionInfo{
			Key:          derefString(v.Key),
			VersionId:    derefString(v.VersionId),
			IsLatest:     v.IsLatest != nil && *v.IsLatest,
			LastModified: formatSDKTime(v.LastModified),
			ETag:         derefString(v.ETag),
			Size:         derefInt64(v.Size),
			StorageClass: string(v.StorageClass),
			Owner:        mapOwner(v.Owner),
		})
	}

	for _, dm := range result.DeleteMarkers {
		output.DeleteMarkers = append(output.DeleteMarkers, deleteMarkerInfo{
			Key:          derefString(dm.Key),
			VersionId:    derefString(dm.VersionId),
			IsLatest:     dm.IsLatest != nil && *dm.IsLatest,
			LastModified: formatSDKTime(dm.LastModified),
			Owner:        mapOwner(dm.Owner),
		})
	}

	for _, p := range result.CommonPrefixes {
		output.CommonPrefixes = append(output.CommonPrefixes, struct{ Prefix string }{Prefix: derefString(p.Prefix)})
	}

	writeJSON(w, http.StatusOK, output)
}

type s3OwnerInfo struct {
	DisplayName string
	ID          string
}

func mapOwner(owner *s3types.Owner) *s3OwnerInfo {
	if owner == nil {
		return nil
	}
	return &s3OwnerInfo{
		DisplayName: derefString(owner.DisplayName),
		ID:          derefString(owner.ID),
	}
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

func formatSDKTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

func (h *ProxyHandler) getObject(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
		Key:    aws.String(urlParam(r, "key")),
	}
	result, err := h.Svc.S3().GetObject(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to get object", err)
		return
	}

	data, err := io.ReadAll(result.Body)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to read object body", err)
		return
	}
	if closeErr := result.Body.Close(); closeErr != nil {
		log.Printf("Failed to close response body: %v", closeErr)
	}

	contentType := "application/octet-stream"
	if result.ContentType != nil {
		contentType = *result.ContentType
	}
	writeData(w, http.StatusOK, contentType, data)
}

type PutObjectInputJSON struct {
	Bucket      *string `json:"Bucket"`
	Key         *string `json:"Key"`
	Body        any     `json:"Body"`
	ContentType *string `json:"ContentType"`
}

func (h *ProxyHandler) putObject(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	var inputJSON PutObjectInputJSON
	if err := json.Unmarshal(bodyBytes, &inputJSON); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	input := &s3.PutObjectInput{
		Bucket:      aws.String(chi.URLParam(r, "bucket")),
		Key:         inputJSON.Key,
		ContentType: inputJSON.ContentType,
	}

	if inputJSON.Body != nil {
		switch v := inputJSON.Body.(type) {
		case string:
			input.Body = strings.NewReader(v)
		case []interface{}:
			data := make([]byte, len(v))
			for i, b := range v {
				f, ok := b.(float64)
				if !ok {
					sendError(w, http.StatusBadRequest, "Invalid body format", nil)
					return
				}
				data[i] = byte(int(f))
			}
			input.Body = bytes.NewReader(data)
		}
	}

	result, err := h.Svc.S3().PutObject(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put object", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) deleteObject(w http.ResponseWriter, r *http.Request) {
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
		Key:    aws.String(urlParam(r, "key")),
	}
	result, err := h.Svc.S3().DeleteObject(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to delete object", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

const (
	s3PurgeBatchSize     = 1000
	s3PurgeMaxIterations = 1000
)

// purgeBucketObjects deletes every object version and delete marker in the
// bucket. It lists versions page by page, batch-deletes them with
// DeleteObjects, and repeats until ListObjectVersions reports no versions or
// delete markers. A bounded iteration count guards against infinite loops.
func (h *ProxyHandler) purgeBucketObjects(bucket string) error {
	for iteration := 0; iteration < s3PurgeMaxIterations; iteration++ {
		var objects []s3types.ObjectIdentifier

		var keyMarker, versionIdMarker *string
		for {
			listInput := &s3.ListObjectVersionsInput{
				Bucket:  aws.String(bucket),
				MaxKeys: aws.Int32(s3PurgeBatchSize),
			}
			if keyMarker != nil {
				listInput.KeyMarker = keyMarker
			}
			if versionIdMarker != nil {
				listInput.VersionIdMarker = versionIdMarker
			}
			page, err := h.Svc.S3().ListObjectVersions(h.ctx, listInput)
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
			if derefString(page.NextKeyMarker) == derefString(keyMarker) &&
				derefString(page.NextVersionIdMarker) == derefString(versionIdMarker) {
				return fmt.Errorf("list object versions: pagination markers did not advance for bucket %s", bucket)
			}
			keyMarker = page.NextKeyMarker
			versionIdMarker = page.NextVersionIdMarker
		}

		if len(objects) == 0 {
			return nil
		}

		for start := 0; start < len(objects); start += s3PurgeBatchSize {
			end := start + s3PurgeBatchSize
			if end > len(objects) {
				end = len(objects)
			}
			batch := objects[start:end]
			result, err := h.Svc.S3().DeleteObjects(h.ctx, &s3.DeleteObjectsInput{
				Bucket: aws.String(bucket),
				Delete: &s3types.Delete{
					Objects: batch,
					Quiet:   aws.Bool(true),
				},
			})
			if err != nil {
				return fmt.Errorf("delete objects: %w", err)
			}
			if result != nil && len(result.Errors) > 0 {
				first := result.Errors[0]
				return fmt.Errorf("delete object %s: %s: %s",
					derefString(first.Key), derefString(first.Code), derefString(first.Message))
			}
		}
	}
	return fmt.Errorf("bucket %s purge exceeded %d iterations", bucket, s3PurgeMaxIterations)
}

func (h *ProxyHandler) deleteBucket(w http.ResponseWriter, r *http.Request) {
	bucket := chi.URLParam(r, "bucket")
	if err := h.purgeBucketObjects(bucket); err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to delete bucket", err)
		return
	}
	input := &s3.DeleteBucketInput{
		Bucket: aws.String(bucket),
	}
	result, err := h.Svc.S3().DeleteBucket(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to delete bucket", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) headBucket(w http.ResponseWriter, r *http.Request) {
	input := &s3.HeadBucketInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	_, err := h.Svc.S3().HeadBucket(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to head bucket", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "OK"})
}

func (h *ProxyHandler) headObject(w http.ResponseWriter, r *http.Request) {
	input := &s3.HeadObjectInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
		Key:    aws.String(urlParam(r, "key")),
	}
	result, err := h.Svc.S3().HeadObject(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to head object", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) createBucket(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.CreateBucketInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	result, err := h.Svc.S3().CreateBucket(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to create bucket", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getBucketVersioning(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetBucketVersioningInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetBucketVersioning(h.ctx, input)
	if err != nil {
		// Return empty versioning status instead of error (bucket may not have versioning)
		writeJSON(w, http.StatusOK, map[string]interface{}{"Status": ""})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getBucketEncryption(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetBucketEncryptionInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetBucketEncryption(h.ctx, input)
	if err != nil {
		// Return empty encryption config instead of error (bucket may not have encryption)
		writeJSON(w, http.StatusOK, &s3.GetBucketEncryptionOutput{
			ServerSideEncryptionConfiguration: nil,
		})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getBucketTagging(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetBucketTaggingInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetBucketTagging(h.ctx, input)
	if err != nil {
		// Return empty tags instead of error (bucket may not have tags)
		writeJSON(w, http.StatusOK, &s3.GetBucketTaggingOutput{
			TagSet: nil,
		})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type PresignInput struct {
	Bucket  *string `json:"Bucket"`
	Key     *string `json:"Key"`
	Expires *int64  `json:"Expires"`
}

func (h *ProxyHandler) presignGetObject(w http.ResponseWriter, r *http.Request) {
	input := &PresignInput{}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))

	bodyBytes := readBody(r)
	if len(bodyBytes) > 0 {
		var body PresignInput
		if err := json.Unmarshal(bodyBytes, &body); err == nil {
			input.Key = body.Key
			input.Expires = body.Expires
		}
	}

	if input.Key == nil || *input.Key == "" {
		sendError(w, http.StatusBadRequest, "Key is required", nil)
		return
	}
	expires := time.Duration(3600) * time.Second
	if input.Expires != nil && *input.Expires > 0 {
		expires = time.Duration(*input.Expires) * time.Second
	}
	url, err := h.Svc.S3().PresignGetObject(h.ctx, *input.Bucket, *input.Key, expires)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to generate presigned URL", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"url": url})
}

func (h *ProxyHandler) presignPutObject(w http.ResponseWriter, r *http.Request) {
	input := &PresignInput{}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))

	bodyBytes := readBody(r)
	if len(bodyBytes) > 0 {
		var body PresignInput
		if err := json.Unmarshal(bodyBytes, &body); err == nil {
			input.Key = body.Key
			input.Expires = body.Expires
		}
	}

	if input.Key == nil || *input.Key == "" {
		sendError(w, http.StatusBadRequest, "Key is required", nil)
		return
	}
	expires := time.Duration(3600) * time.Second
	if input.Expires != nil && *input.Expires > 0 {
		expires = time.Duration(*input.Expires) * time.Second
	}
	url, err := h.Svc.S3().PresignPutObject(h.ctx, *input.Bucket, *input.Key, expires)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to generate presigned URL", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"url": url})
}

func (h *ProxyHandler) putBucketPolicy(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutBucketPolicyInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutBucketPolicy(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put bucket policy", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) putBucketVersioning(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutBucketVersioningInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutBucketVersioning(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put bucket versioning", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) putBucketEncryption(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutBucketEncryptionInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutBucketEncryption(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put bucket encryption", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) putBucketTagging(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutBucketTaggingInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutBucketTagging(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put bucket tagging", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) putPublicAccessBlock(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutPublicAccessBlockInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutPublicAccessBlock(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put public access block", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getPublicAccessBlock(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetPublicAccessBlockInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetPublicAccessBlock(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to get public access block", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) putBucketNotificationConfiguration(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutBucketNotificationConfigurationInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutBucketNotificationConfiguration(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put bucket notification configuration", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getBucketNotificationConfiguration(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetBucketNotificationConfigurationInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetBucketNotificationConfiguration(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to get bucket notification configuration", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getBucketLifecycleConfiguration(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetBucketLifecycleConfigurationInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetBucketLifecycleConfiguration(h.ctx, input)
	if err != nil {
		// Return empty rules array instead of error (bucket may not have lifecycle config)
		writeJSON(w, http.StatusOK, &s3.GetBucketLifecycleConfigurationOutput{
			Rules: nil,
		})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) putBucketLifecycleConfiguration(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &s3.PutBucketLifecycleConfigurationInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.Bucket = aws.String(chi.URLParam(r, "bucket"))
	result, err := h.Svc.S3().PutBucketLifecycleConfiguration(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to put bucket lifecycle configuration", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) deleteBucketLifecycleConfiguration(w http.ResponseWriter, r *http.Request) {
	input := &s3.DeleteBucketLifecycleInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().DeleteBucketLifecycle(h.ctx, input)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to delete bucket lifecycle configuration", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *ProxyHandler) getBucketPolicy(w http.ResponseWriter, r *http.Request) {
	input := &s3.GetBucketPolicyInput{
		Bucket: aws.String(chi.URLParam(r, "bucket")),
	}
	result, err := h.Svc.S3().GetBucketPolicy(h.ctx, input)
	if err != nil {
		// Return empty if no policy exists
		writeJSON(w, http.StatusOK, &s3.GetBucketPolicyOutput{})
		return
	}
	writeJSON(w, http.StatusOK, result)
}
