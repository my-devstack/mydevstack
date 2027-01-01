package aws

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

type FirehoseAdapter struct {
	client ports.FirehoseClientPort
}

func NewFirehoseAdapter(awsCfg aws.Config, endpoint string) ports.FirehosePort {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	client := firehose.NewFromConfig(awsCfg, func(o *firehose.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.HTTPClient = httpClient
	})
	return &FirehoseAdapter{client: client}
}

func (a *FirehoseAdapter) CreateDeliveryStream(ctx context.Context, input *firehose.CreateDeliveryStreamInput) (*firehose.CreateDeliveryStreamOutput, error) {
	out, err := a.client.CreateDeliveryStream(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose create delivery stream: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) DescribeDeliveryStream(ctx context.Context, input *firehose.DescribeDeliveryStreamInput) (*firehose.DescribeDeliveryStreamOutput, error) {
	out, err := a.client.DescribeDeliveryStream(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose describe delivery stream: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) ListDeliveryStreams(ctx context.Context, input *firehose.ListDeliveryStreamsInput) (*firehose.ListDeliveryStreamsOutput, error) {
	out, err := a.client.ListDeliveryStreams(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose list delivery streams: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) DeleteDeliveryStream(ctx context.Context, input *firehose.DeleteDeliveryStreamInput) (*firehose.DeleteDeliveryStreamOutput, error) {
	out, err := a.client.DeleteDeliveryStream(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose delete delivery stream: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) UpdateDestination(ctx context.Context, input *firehose.UpdateDestinationInput) (*firehose.UpdateDestinationOutput, error) {
	out, err := a.client.UpdateDestination(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose update destination: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) StartDeliveryStreamEncryption(ctx context.Context, input *firehose.StartDeliveryStreamEncryptionInput) (*firehose.StartDeliveryStreamEncryptionOutput, error) {
	out, err := a.client.StartDeliveryStreamEncryption(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose start delivery stream encryption: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) StopDeliveryStreamEncryption(ctx context.Context, input *firehose.StopDeliveryStreamEncryptionInput) (*firehose.StopDeliveryStreamEncryptionOutput, error) {
	out, err := a.client.StopDeliveryStreamEncryption(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose stop delivery stream encryption: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) PutRecord(ctx context.Context, input *firehose.PutRecordInput) (*firehose.PutRecordOutput, error) {
	out, err := a.client.PutRecord(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose put record: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) TagDeliveryStream(ctx context.Context, input *firehose.TagDeliveryStreamInput) (*firehose.TagDeliveryStreamOutput, error) {
	out, err := a.client.TagDeliveryStream(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose tag delivery stream: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) UntagDeliveryStream(ctx context.Context, input *firehose.UntagDeliveryStreamInput) (*firehose.UntagDeliveryStreamOutput, error) {
	out, err := a.client.UntagDeliveryStream(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose untag delivery stream: %w", err)
	}
	return out, nil
}

func (a *FirehoseAdapter) ListTagsForDeliveryStream(ctx context.Context, input *firehose.ListTagsForDeliveryStreamInput) (*firehose.ListTagsForDeliveryStreamOutput, error) {
	out, err := a.client.ListTagsForDeliveryStream(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("firehose list tags for delivery stream: %w", err)
	}
	return out, nil
}
