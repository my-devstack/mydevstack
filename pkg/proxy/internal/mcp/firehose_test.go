package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	firehosetypes "github.com/aws/aws-sdk-go-v2/service/firehose/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type FirehoseTestProxy struct {
	ports.ProxyService
	port ports.FirehosePort
}

func (p *FirehoseTestProxy) Firehose() ports.FirehosePort { return p.port }
func (p *FirehoseTestProxy) Region() string               { return "us-east-1" }

func newFirehoseTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.FirehosePort) {
	t.Helper()
	port := mockports.NewFirehosePort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterFirehose(reg, &FirehoseTestProxy{port: port}))
	return reg, port
}

func TestFirehose_Registration(t *testing.T) {
	reg, _ := newFirehoseTestRegistry(t, false)
	want := []string{
		"firehose_list_delivery_streams",
		"firehose_create_delivery_stream",
		"firehose_describe_delivery_stream",
		"firehose_delete_delivery_stream",
		"firehose_update_destination",
		"firehose_start_delivery_stream_encryption",
		"firehose_stop_delivery_stream_encryption",
		"firehose_list_tags_for_delivery_stream",
		"firehose_tag_delivery_stream",
		"firehose_untag_delivery_stream",
		"firehose_put_delivery_stream_record",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{
		"firehose_list_delivery_streams":                true,
		"firehose_create_delivery_stream":               false,
		"firehose_describe_delivery_stream":             true,
		"firehose_delete_delivery_stream":               false,
		"firehose_update_destination":                   false,
		"firehose_start_delivery_stream_encryption":     false,
		"firehose_stop_delivery_stream_encryption":      false,
		"firehose_list_tags_for_delivery_stream":        true,
		"firehose_tag_delivery_stream":                  false,
		"firehose_untag_delivery_stream":                false,
		"firehose_put_delivery_stream_record":           false,
	}
	wantDestructive := map[string]bool{
		"firehose_list_delivery_streams":                false,
		"firehose_create_delivery_stream":               false,
		"firehose_describe_delivery_stream":             false,
		"firehose_delete_delivery_stream":               true,
		"firehose_update_destination":                   false,
		"firehose_start_delivery_stream_encryption":     false,
		"firehose_stop_delivery_stream_encryption":      false,
		"firehose_list_tags_for_delivery_stream":        false,
		"firehose_tag_delivery_stream":                  false,
		"firehose_untag_delivery_stream":                true,
		"firehose_put_delivery_stream_record":           false,
	}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestFirehose_Validation(t *testing.T) {
	reg, _ := newFirehoseTestRegistry(t, false)
	_, err := callTool(t, reg, "firehose_list_delivery_streams", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "firehose_describe_delivery_stream", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "deliveryStreamName is required")
	_, err = callTool(t, reg, "firehose_list_delivery_streams", `{"limit":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "limit must be positive")
	_, err = callTool(t, reg, "firehose_update_destination", `{"deliveryStreamName":"s","destinationId":"d"}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "currentDeliveryStreamVersionId is required")
	_, err = callTool(t, reg, "firehose_untag_delivery_stream", `{"deliveryStreamName":"s"}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "tagKeys is required")
}

func TestFirehose_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newFirehoseTestRegistry(t, false)
	port.Mock.On("ListDeliveryStreams", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "firehose_list_delivery_streams", `{"limit":5,"exclusiveStartDeliveryStreamName":"s"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListDeliveryStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "firehose_list_delivery_streams", `{"limit":5,"exclusiveStartDeliveryStreamName":"s"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestFirehose_ReadOnlyMode(t *testing.T) {
	reg, port := newFirehoseTestRegistry(t, true)
	for _, def := range firehoseOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("firehose", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListDeliveryStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "firehose_list_delivery_streams", `{"limit":5}`)
	require.NoError(t, err)
}

func TestFirehose_ReadWriteDestructive(t *testing.T) {
	reg, port := newFirehoseTestRegistry(t, false)
	port.EXPECT().ListDeliveryStreams(mock.Anything, mock.MatchedBy(func(in *firehose.ListDeliveryStreamsInput) bool {
		return aws.ToInt32(in.Limit) == 5 && aws.ToString(in.ExclusiveStartDeliveryStreamName) == "s"
	})).Return(&firehose.ListDeliveryStreamsOutput{DeliveryStreamNames: []string{"s"}, HasMoreDeliveryStreams: aws.Bool(true)}, nil).Once()
	res, err := callTool(t, reg, "firehose_list_delivery_streams", `{"limit":5,"exclusiveStartDeliveryStreamName":"s"}`)
	require.NoError(t, err)
	require.Equal(t, "s", asJSONMap(t, res)["DeliveryStreamNames"].([]any)[0])

	port.EXPECT().CreateDeliveryStream(mock.Anything, mock.MatchedBy(func(in *firehose.CreateDeliveryStreamInput) bool {
		return aws.ToString(in.DeliveryStreamName) == "s" &&
			in.ExtendedS3DestinationConfiguration != nil &&
			aws.ToString(in.ExtendedS3DestinationConfiguration.BucketARN) == "arn:aws:s3:::b" &&
			len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "k"
	})).Return(&firehose.CreateDeliveryStreamOutput{DeliveryStreamARN: aws.String("arn")}, nil).Once()
	_, err = callTool(t, reg, "firehose_create_delivery_stream", `{"deliveryStreamName":"s","extendedS3DestinationConfiguration":{"bucketARN":"arn:aws:s3:::b","roleARN":"arn:aws:iam::1:role/r"},"tags":[{"Key":"k","Value":"v"}]}`)
	require.NoError(t, err)

	port.EXPECT().DeleteDeliveryStream(mock.Anything, mock.MatchedBy(func(in *firehose.DeleteDeliveryStreamInput) bool {
		return aws.ToString(in.DeliveryStreamName) == "s"
	})).Return(&firehose.DeleteDeliveryStreamOutput{}, nil).Once()
	_, err = callTool(t, reg, "firehose_delete_delivery_stream", `{"deliveryStreamName":"s"}`)
	require.NoError(t, err)
}

func TestFirehose_TagsAndRecord(t *testing.T) {
	reg, port := newFirehoseTestRegistry(t, false)
	port.EXPECT().ListTagsForDeliveryStream(mock.Anything, mock.MatchedBy(func(in *firehose.ListTagsForDeliveryStreamInput) bool {
		return aws.ToString(in.DeliveryStreamName) == "s" && aws.ToInt32(in.Limit) == 10
	})).Return(&firehose.ListTagsForDeliveryStreamOutput{Tags: []firehosetypes.Tag{{Key: aws.String("k"), Value: aws.String("v")}}}, nil).Once()
	res, err := callTool(t, reg, "firehose_list_tags_for_delivery_stream", `{"deliveryStreamName":"s","limit":10}`)
	require.NoError(t, err)
	tags := asJSONMap(t, res)["Tags"].([]any)
	require.Equal(t, "k", tags[0].(map[string]any)["Key"])

	port.EXPECT().TagDeliveryStream(mock.Anything, mock.MatchedBy(func(in *firehose.TagDeliveryStreamInput) bool {
		return aws.ToString(in.DeliveryStreamName) == "s" && len(in.Tags) == 1
	})).Return(&firehose.TagDeliveryStreamOutput{}, nil).Once()
	_, err = callTool(t, reg, "firehose_tag_delivery_stream", `{"deliveryStreamName":"s","tags":[{"Key":"k","Value":"v"}]}`)
	require.NoError(t, err)

	port.EXPECT().UntagDeliveryStream(mock.Anything, mock.MatchedBy(func(in *firehose.UntagDeliveryStreamInput) bool {
		return aws.ToString(in.DeliveryStreamName) == "s" && len(in.TagKeys) == 1 && in.TagKeys[0] == "k"
	})).Return(&firehose.UntagDeliveryStreamOutput{}, nil).Once()
	_, err = callTool(t, reg, "firehose_untag_delivery_stream", `{"deliveryStreamName":"s","tagKeys":["k"]}`)
	require.NoError(t, err)

	port.EXPECT().PutRecord(mock.Anything, mock.MatchedBy(func(in *firehose.PutRecordInput) bool {
		return aws.ToString(in.DeliveryStreamName) == "s" && in.Record != nil && string(in.Record.Data) == "hello"
	})).Return(&firehose.PutRecordOutput{RecordId: aws.String("rec")}, nil).Once()
	res, err = callTool(t, reg, "firehose_put_delivery_stream_record", `{"deliveryStreamName":"s","record":{"data":"aGVsbG8="}}`)
	require.NoError(t, err)
	require.Equal(t, "rec", asJSONMap(t, res)["RecordId"])
}

func TestFirehose_RegisterDuplicateError(t *testing.T) {
	reg := NewRegistry(false)
	require.NoError(t, reg.Register(ToolSpec{
		Name:        "firehose_list_delivery_streams",
		OperationID: "duplicate",
		Handler:     func(context.Context, json.RawMessage) (any, error) { return nil, nil },
	}))
	err := RegisterFirehose(reg, &FirehoseTestProxy{port: mockports.NewFirehosePort(t)})
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate tool name")
}

func TestFirehose_HelperGuardBranches(t *testing.T) {
	err := firehoseRequire(json.RawMessage(`[]`), []string{"deliveryStreamName"})
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "arguments must be a JSON object")

	require.NoError(t, firehoseRequire(json.RawMessage(`{}`), nil))
	require.NoError(t, firehoseValidatePagination(nil))
	require.NoError(t, firehoseValidatePagination(0))

	require.Empty(t, firehoseGuardOutput(nil).(map[string]any))
	require.Empty(t, firehoseGuardOutput((*firehose.DeleteDeliveryStreamOutput)(nil)).(map[string]any))
	out := &firehose.DeleteDeliveryStreamOutput{}
	require.Same(t, out, firehoseGuardOutput(out))
}
