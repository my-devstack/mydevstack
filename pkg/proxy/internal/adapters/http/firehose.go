package httphandlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
	"github.com/aws/smithy-go"
)

// firehoseErrorStatus maps Firehose SDK errors to HTTP status codes.
// Validation errors -> 400, not found -> 404, else 500.
func firehoseErrorStatus(err error) int {
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.ErrorCode()
		switch {
		case strings.Contains(code, "Validation"),
			strings.Contains(code, "InvalidArgument"),
			strings.Contains(code, "InvalidParameter"):
			return http.StatusBadRequest
		case strings.Contains(code, "NotFound"):
			return http.StatusNotFound
		}
	}
	return http.StatusInternalServerError
}

// sendFirehoseError sends an error response with a status derived from the Firehose error type.
func sendFirehoseError(w http.ResponseWriter, message string, err error) {
	sendError(w, firehoseErrorStatus(err), message, err)
}

// firehoseQueryParam returns the first non-empty value among names, so both the
// spec's camelCase query params and AWS-style TitleCase variants are accepted.
func firehoseQueryParam(r *http.Request, names ...string) string {
	q := r.URL.Query()
	for _, name := range names {
		if v := q.Get(name); v != "" {
			return v
		}
	}
	return ""
}

// listDeliveryStreams serves GET /firehose/streams.
// Query params: exclusiveStartDeliveryStreamName, limit (1..10000, default 10).
func (h *ProxyHandler) listDeliveryStreams(w http.ResponseWriter, r *http.Request) {
	input := &firehose.ListDeliveryStreamsInput{}
	if v := firehoseQueryParam(r, "exclusiveStartDeliveryStreamName", "ExclusiveStartDeliveryStreamName"); v != "" {
		input.ExclusiveStartDeliveryStreamName = aws.String(v)
	}
	if v := firehoseQueryParam(r, "limit", "Limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 10000 {
			sendError(w, http.StatusBadRequest, "Invalid limit: must be an integer between 1 and 10000", err)
			return
		}
		input.Limit = aws.Int32(int32(n))
	}

	result, err := h.Svc.Firehose().ListDeliveryStreams(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to list delivery streams", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// createDeliveryStream serves POST /firehose/streams.
func (h *ProxyHandler) createDeliveryStream(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &firehose.CreateDeliveryStreamInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if input.DeliveryStreamName == nil || *input.DeliveryStreamName == "" {
		sendError(w, http.StatusBadRequest, "DeliveryStreamName is required", nil)
		return
	}

	result, err := h.Svc.Firehose().CreateDeliveryStream(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to create delivery stream", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// describeDeliveryStream serves GET /firehose/streams/{streamName}.
func (h *ProxyHandler) describeDeliveryStream(w http.ResponseWriter, r *http.Request) {
	input := &firehose.DescribeDeliveryStreamInput{
		DeliveryStreamName: aws.String(urlParam(r, "streamName")),
	}
	result, err := h.Svc.Firehose().DescribeDeliveryStream(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to describe delivery stream", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// deleteDeliveryStream serves DELETE /firehose/streams/{streamName}.
func (h *ProxyHandler) deleteDeliveryStream(w http.ResponseWriter, r *http.Request) {
	input := &firehose.DeleteDeliveryStreamInput{
		DeliveryStreamName: aws.String(urlParam(r, "streamName")),
	}
	result, err := h.Svc.Firehose().DeleteDeliveryStream(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to delete delivery stream", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// updateDestination serves PUT /firehose/streams/{streamName}/destination.
func (h *ProxyHandler) updateDestination(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &firehose.UpdateDestinationInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.DeliveryStreamName = aws.String(urlParam(r, "streamName"))

	result, err := h.Svc.Firehose().UpdateDestination(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to update destination", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// startDeliveryStreamEncryption serves POST /firehose/streams/{streamName}/encryption.
func (h *ProxyHandler) startDeliveryStreamEncryption(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &firehose.StartDeliveryStreamEncryptionInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	input.DeliveryStreamName = aws.String(urlParam(r, "streamName"))

	result, err := h.Svc.Firehose().StartDeliveryStreamEncryption(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to start delivery stream encryption", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// stopDeliveryStreamEncryption serves DELETE /firehose/streams/{streamName}/encryption.
func (h *ProxyHandler) stopDeliveryStreamEncryption(w http.ResponseWriter, r *http.Request) {
	input := &firehose.StopDeliveryStreamEncryptionInput{
		DeliveryStreamName: aws.String(urlParam(r, "streamName")),
	}
	result, err := h.Svc.Firehose().StopDeliveryStreamEncryption(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to stop delivery stream encryption", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// listTagsForDeliveryStream serves GET /firehose/streams/{streamName}/tags.
// Query params: exclusiveStartTagKey, limit (1..50, default 50).
func (h *ProxyHandler) listTagsForDeliveryStream(w http.ResponseWriter, r *http.Request) {
	input := &firehose.ListTagsForDeliveryStreamInput{
		DeliveryStreamName: aws.String(urlParam(r, "streamName")),
	}
	if v := firehoseQueryParam(r, "exclusiveStartTagKey", "ExclusiveStartTagKey"); v != "" {
		input.ExclusiveStartTagKey = aws.String(v)
	}
	if v := firehoseQueryParam(r, "limit", "Limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 50 {
			sendError(w, http.StatusBadRequest, "Invalid limit: must be an integer between 1 and 50", err)
			return
		}
		input.Limit = aws.Int32(int32(n))
	}

	result, err := h.Svc.Firehose().ListTagsForDeliveryStream(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to list tags for delivery stream", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// tagDeliveryStream serves POST /firehose/streams/{streamName}/tags.
func (h *ProxyHandler) tagDeliveryStream(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	input := &firehose.TagDeliveryStreamInput{}
	if err := parseBody(bodyBytes, input); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if len(input.Tags) == 0 || len(input.Tags) > 50 {
		sendError(w, http.StatusBadRequest, "Tags must contain between 1 and 50 entries", nil)
		return
	}
	input.DeliveryStreamName = aws.String(urlParam(r, "streamName"))

	result, err := h.Svc.Firehose().TagDeliveryStream(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to tag delivery stream", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// untagDeliveryStream serves DELETE /firehose/streams/{streamName}/tags.
// Tag keys are passed as the repeated query parameter tagKeys.
func (h *ProxyHandler) untagDeliveryStream(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var keys []string
	for _, name := range []string{"tagKeys", "TagKeys"} {
		for _, v := range q[name] {
			if v != "" {
				keys = append(keys, v)
			}
		}
	}
	if len(keys) == 0 || len(keys) > 50 {
		sendError(w, http.StatusBadRequest, "tagKeys must contain between 1 and 50 tag keys", nil)
		return
	}

	input := &firehose.UntagDeliveryStreamInput{
		DeliveryStreamName: aws.String(urlParam(r, "streamName")),
		TagKeys:            keys,
	}
	result, err := h.Svc.Firehose().UntagDeliveryStream(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to untag delivery stream", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// putDeliveryStreamRecord serves POST /firehose/streams/{streamName}/records.
// Body: {"Data": "<base64>"}. Maps to AWS PutRecordInput{DeliveryStreamName, Record:{Data}}.
func (h *ProxyHandler) putDeliveryStreamRecord(w http.ResponseWriter, r *http.Request) {
	bodyBytes := readBody(r)
	var body struct {
		Data []byte `json:"Data"`
	}
	if err := parseBody(bodyBytes, &body); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if len(body.Data) == 0 {
		sendError(w, http.StatusBadRequest, "Data is required", nil)
		return
	}

	input := &firehose.PutRecordInput{
		DeliveryStreamName: aws.String(urlParam(r, "streamName")),
		Record:             &types.Record{Data: body.Data},
	}
	result, err := h.Svc.Firehose().PutRecord(h.ctx, input)
	if err != nil {
		sendFirehoseError(w, "Failed to put record", err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
