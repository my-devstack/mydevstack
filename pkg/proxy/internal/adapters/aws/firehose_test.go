package aws

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
	fhmocks "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFirehoseAdapter(t *testing.T) {
	adapter := NewFirehoseAdapter(aws.Config{Region: "us-east-1"}, "http://localhost:4566")
	assert.NotNil(t, adapter)
	assert.IsType(t, &FirehoseAdapter{}, adapter)
}

func TestFirehoseAdapter_CreateDeliveryStream(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.CreateDeliveryStreamInput{
		DeliveryStreamName: aws.String("test-stream"),
		DeliveryStreamType: types.DeliveryStreamTypeDirectPut,
		ExtendedS3DestinationConfiguration: &types.ExtendedS3DestinationConfiguration{
			RoleARN:           aws.String("arn:aws:iam::123456789012:role/firehose"),
			BucketARN:         aws.String("arn:aws:s3:::test-bucket"),
			Prefix:            aws.String("logs/"),
			CompressionFormat: types.CompressionFormatGzip,
			BufferingHints: &types.BufferingHints{
				IntervalInSeconds: aws.Int32(60),
				SizeInMBs:         aws.Int32(1),
			},
		},
	}
	expectedOutput := &firehose.CreateDeliveryStreamOutput{
		DeliveryStreamARN: aws.String("arn:aws:firehose:us-east-1:123456789012:deliverystream/test-stream"),
	}

	mockClient.EXPECT().CreateDeliveryStream(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.CreateDeliveryStream(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_CreateDeliveryStream_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.CreateDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().CreateDeliveryStream(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.CreateDeliveryStream(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose create delivery stream")
	assert.ErrorContains(t, err, "boom")
}

func TestFirehoseAdapter_DescribeDeliveryStream(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.DescribeDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}
	expectedOutput := &firehose.DescribeDeliveryStreamOutput{
		DeliveryStreamDescription: &types.DeliveryStreamDescription{
			DeliveryStreamName:   aws.String("test-stream"),
			DeliveryStreamStatus: types.DeliveryStreamStatusActive,
			DeliveryStreamType:   types.DeliveryStreamTypeDirectPut,
		},
	}

	mockClient.EXPECT().DescribeDeliveryStream(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.DescribeDeliveryStream(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_DescribeDeliveryStream_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.DescribeDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().DescribeDeliveryStream(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.DescribeDeliveryStream(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose describe delivery stream")
}

func TestFirehoseAdapter_ListDeliveryStreams_Pagination(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.ListDeliveryStreamsInput{
		ExclusiveStartDeliveryStreamName: aws.String("stream-b"),
		Limit:                            aws.Int32(2),
	}
	expectedOutput := &firehose.ListDeliveryStreamsOutput{
		DeliveryStreamNames:    []string{"stream-c", "stream-d"},
		HasMoreDeliveryStreams: aws.Bool(true),
	}

	mockClient.EXPECT().ListDeliveryStreams(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.ListDeliveryStreams(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
	assert.True(t, aws.ToBool(output.HasMoreDeliveryStreams))
	// pagination inputs are passed through to the SDK client untouched
	called := mockClient.ExpectedCalls[0].Arguments.Get(1).(*firehose.ListDeliveryStreamsInput)
	assert.Equal(t, "stream-b", aws.ToString(called.ExclusiveStartDeliveryStreamName))
	assert.Equal(t, int32(2), aws.ToInt32(called.Limit))
}

func TestFirehoseAdapter_ListDeliveryStreams_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.ListDeliveryStreamsInput{}

	mockClient.EXPECT().ListDeliveryStreams(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.ListDeliveryStreams(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose list delivery streams")
}

func TestFirehoseAdapter_DeleteDeliveryStream(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.DeleteDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}
	expectedOutput := &firehose.DeleteDeliveryStreamOutput{}

	mockClient.EXPECT().DeleteDeliveryStream(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.DeleteDeliveryStream(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_DeleteDeliveryStream_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.DeleteDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().DeleteDeliveryStream(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.DeleteDeliveryStream(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose delete delivery stream")
}

func TestFirehoseAdapter_UpdateDestination(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.UpdateDestinationInput{
		DeliveryStreamName:             aws.String("test-stream"),
		CurrentDeliveryStreamVersionId: aws.String("1"),
		DestinationId:                  aws.String("destinationId-000000000001"),
		ExtendedS3DestinationUpdate: &types.ExtendedS3DestinationUpdate{
			Prefix: aws.String("updated/"),
		},
	}
	expectedOutput := &firehose.UpdateDestinationOutput{}

	mockClient.EXPECT().UpdateDestination(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.UpdateDestination(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_UpdateDestination_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.UpdateDestinationInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().UpdateDestination(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.UpdateDestination(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose update destination")
}

func TestFirehoseAdapter_StartDeliveryStreamEncryption(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.StartDeliveryStreamEncryptionInput{
		DeliveryStreamName: aws.String("test-stream"),
		DeliveryStreamEncryptionConfigurationInput: &types.DeliveryStreamEncryptionConfigurationInput{
			KeyType: types.KeyTypeAwsOwnedCmk,
		},
	}
	expectedOutput := &firehose.StartDeliveryStreamEncryptionOutput{}

	mockClient.EXPECT().StartDeliveryStreamEncryption(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.StartDeliveryStreamEncryption(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_StartDeliveryStreamEncryption_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.StartDeliveryStreamEncryptionInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().StartDeliveryStreamEncryption(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.StartDeliveryStreamEncryption(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose start delivery stream encryption")
}

func TestFirehoseAdapter_StopDeliveryStreamEncryption(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.StopDeliveryStreamEncryptionInput{DeliveryStreamName: aws.String("test-stream")}
	expectedOutput := &firehose.StopDeliveryStreamEncryptionOutput{}

	mockClient.EXPECT().StopDeliveryStreamEncryption(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.StopDeliveryStreamEncryption(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_StopDeliveryStreamEncryption_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.StopDeliveryStreamEncryptionInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().StopDeliveryStreamEncryption(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.StopDeliveryStreamEncryption(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose stop delivery stream encryption")
}

func TestFirehoseAdapter_PutRecord(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.PutRecordInput{
		DeliveryStreamName: aws.String("test-stream"),
		Record:             &types.Record{Data: []byte(`{"hello":"world"}`)},
	}
	expectedOutput := &firehose.PutRecordOutput{RecordId: aws.String("rec-1")}

	mockClient.EXPECT().PutRecord(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.PutRecord(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_PutRecord_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.PutRecordInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().PutRecord(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.PutRecord(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose put record")
}

func TestFirehoseAdapter_TagDeliveryStream(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.TagDeliveryStreamInput{
		DeliveryStreamName: aws.String("test-stream"),
		Tags:               []types.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
	}
	expectedOutput := &firehose.TagDeliveryStreamOutput{}

	mockClient.EXPECT().TagDeliveryStream(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.TagDeliveryStream(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_TagDeliveryStream_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.TagDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().TagDeliveryStream(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.TagDeliveryStream(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose tag delivery stream")
}

func TestFirehoseAdapter_UntagDeliveryStream(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.UntagDeliveryStreamInput{
		DeliveryStreamName: aws.String("test-stream"),
		TagKeys:            []string{"env"},
	}
	expectedOutput := &firehose.UntagDeliveryStreamOutput{}

	mockClient.EXPECT().UntagDeliveryStream(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.UntagDeliveryStream(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_UntagDeliveryStream_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.UntagDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().UntagDeliveryStream(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.UntagDeliveryStream(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose untag delivery stream")
}

func TestFirehoseAdapter_ListTagsForDeliveryStream(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.ListTagsForDeliveryStreamInput{
		DeliveryStreamName:   aws.String("test-stream"),
		ExclusiveStartTagKey: aws.String("a"),
		Limit:                aws.Int32(50),
	}
	expectedOutput := &firehose.ListTagsForDeliveryStreamOutput{
		Tags:        []types.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
		HasMoreTags: aws.Bool(false),
	}

	mockClient.EXPECT().ListTagsForDeliveryStream(ctx, input).Return(expectedOutput, nil)
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.ListTagsForDeliveryStream(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestFirehoseAdapter_ListTagsForDeliveryStream_Error(t *testing.T) {
	mockClient := fhmocks.NewFirehoseClientPort(t)
	ctx := context.Background()
	input := &firehose.ListTagsForDeliveryStreamInput{DeliveryStreamName: aws.String("test-stream")}

	mockClient.EXPECT().ListTagsForDeliveryStream(ctx, input).Return(nil, errors.New("boom"))
	adapter := &FirehoseAdapter{client: mockClient}

	output, err := adapter.ListTagsForDeliveryStream(ctx, input)
	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "firehose list tags for delivery stream")
}
