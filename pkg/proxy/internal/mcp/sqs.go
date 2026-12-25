package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const sqsServicePrefix = "sqs"

// SQSService exposes SQS proxy operations as MCP tools. It depends only on
// ports.ProxyService.
type SQSService struct {
	proxy ports.ProxyService
}

// NewSQSService creates the SQS MCP service.
func NewSQSService(proxy ports.ProxyService) *SQSService {
	return &SQSService{proxy: proxy}
}

// RegisterSQS registers all SQS operation tools into reg.
func RegisterSQS(reg *Registry, proxy ports.ProxyService) error {
	return NewSQSService(proxy).Register(reg)
}

// Register adds the 10 SQS tools to reg.
func (s *SQSService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listQueues", ReadOnly: true, Description: "List SQS queues with optional name prefix and pagination.", Handler: s.listQueues},
		{OperationID: "createQueue", Description: "Create a standard or FIFO SQS queue with optional attributes and tags.", Handler: s.createQueue},
		{OperationID: "getQueueUrl", ReadOnly: true, Description: "Get the URL for an SQS queue by name.", Handler: s.getQueueUrl},
		{OperationID: "deleteQueue", Destructive: true, Description: "Delete an SQS queue by name or URL.", Handler: s.deleteQueue},
		{OperationID: "getQueueAttributes", ReadOnly: true, Description: "Get attributes for an SQS queue by name or URL.", Handler: s.getQueueAttributes},
		{OperationID: "setQueueAttributes", Description: "Set attributes on an SQS queue by name or URL.", Handler: s.setQueueAttributes},
		{OperationID: "sendMessage", Description: "Send a message to an SQS queue by name or URL.", Handler: s.sendMessage},
		{OperationID: "receiveMessage", ReadOnly: true, Description: "Receive messages from an SQS queue by name or URL.", Handler: s.receiveMessage},
		{OperationID: "deleteMessage", Destructive: true, Description: "Delete a message from an SQS queue using its receipt handle.", Handler: s.deleteMessage},
		{OperationID: "purgeQueue", Destructive: true, Description: "Purge all messages from an SQS queue.", Handler: s.purgeQueue},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(sqsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type sqsQueueRefArgs struct {
	QueueName string `json:"queueName,omitempty"`
	QueueUrl  string `json:"queueUrl,omitempty"`
}

type sqsListQueuesArgs struct {
	QueueNamePrefix string `json:"queueNamePrefix,omitempty"`
	MaxResults      *int32 `json:"maxResults,omitempty"`
	NextToken       string `json:"nextToken,omitempty"`
}

type sqsCreateQueueArgs struct {
	QueueName  string            `json:"queueName"`
	Attributes map[string]string `json:"attributes,omitempty"`
	Tags       map[string]string `json:"tags,omitempty"`
}

type sqsGetQueueUrlArgs struct {
	QueueName string `json:"queueName"`
}

type sqsGetQueueAttributesArgs struct {
	QueueName      string   `json:"queueName,omitempty"`
	QueueUrl       string   `json:"queueUrl,omitempty"`
	AttributeNames []string `json:"attributeNames,omitempty"`
}

type sqsSetQueueAttributesArgs struct {
	QueueName  string            `json:"queueName,omitempty"`
	QueueUrl   string            `json:"queueUrl,omitempty"`
	Attributes map[string]string `json:"attributes"`
}

type sqsMessageAttributeArg struct {
	StringValue string `json:"stringValue,omitempty"`
	BinaryValue string `json:"binaryValue,omitempty"`
	DataType    string `json:"dataType,omitempty"`
}

type sqsSendMessageArgs struct {
	QueueName              string                            `json:"queueName,omitempty"`
	QueueUrl               string                            `json:"queueUrl,omitempty"`
	MessageBody            string                            `json:"messageBody"`
	DelaySeconds           *int32                            `json:"delaySeconds,omitempty"`
	MessageAttributes      map[string]sqsMessageAttributeArg `json:"messageAttributes,omitempty"`
	MessageDeduplicationId string                            `json:"messageDeduplicationId,omitempty"`
	MessageGroupId         string                            `json:"messageGroupId,omitempty"`
}

type sqsReceiveMessageArgs struct {
	QueueName             string   `json:"queueName,omitempty"`
	QueueUrl              string   `json:"queueUrl,omitempty"`
	MaxNumberOfMessages   *int32   `json:"maxNumberOfMessages,omitempty"`
	WaitTimeSeconds       *int32   `json:"waitTimeSeconds,omitempty"`
	VisibilityTimeout     *int32   `json:"visibilityTimeout,omitempty"`
	MessageAttributeNames []string `json:"messageAttributeNames,omitempty"`
}

type sqsDeleteMessageArgs struct {
	QueueName     string `json:"queueName,omitempty"`
	QueueUrl      string `json:"queueUrl,omitempty"`
	ReceiptHandle string `json:"receiptHandle"`
}

type sqsPurgeQueueArgs struct {
	QueueName string `json:"queueName,omitempty"`
	QueueUrl  string `json:"queueUrl,omitempty"`
}

func (s *SQSService) resolveQueueURL(ctx context.Context, name, rawURL string) (string, error) {
	if strings.TrimSpace(rawURL) != "" {
		return rawURL, nil
	}
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("%w: queueName or queueUrl is required", ErrInvalidArguments)
	}
	out, err := s.proxy.SQS().GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String(name)})
	if err != nil {
		return "", err
	}
	if out == nil || strings.TrimSpace(aws.ToString(out.QueueUrl)) == "" {
		return "", fmt.Errorf("could not resolve queue URL for %q", name)
	}
	return aws.ToString(out.QueueUrl), nil
}

func (s *SQSService) listQueues(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsListQueuesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &sqs.ListQueuesInput{}
	if in.QueueNamePrefix != "" {
		input.QueueNamePrefix = aws.String(in.QueueNamePrefix)
	}
	if in.MaxResults != nil {
		if *in.MaxResults < 1 {
			return nil, fmt.Errorf("%w: maxResults must be positive", ErrInvalidArguments)
		}
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.SQS().ListQueues(ctx, input)
}

func (s *SQSService) createQueue(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsCreateQueueArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.QueueName) == "" {
		return nil, fmt.Errorf("%w: queueName is required", ErrInvalidArguments)
	}
	input := &sqs.CreateQueueInput{QueueName: aws.String(in.QueueName)}
	if len(in.Attributes) > 0 {
		input.Attributes = in.Attributes
	}
	if len(in.Tags) > 0 {
		input.Tags = in.Tags
	}
	return s.proxy.SQS().CreateQueue(ctx, input)
}

func (s *SQSService) getQueueUrl(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsGetQueueUrlArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.QueueName) == "" {
		return nil, fmt.Errorf("%w: queueName is required", ErrInvalidArguments)
	}
	return s.proxy.SQS().GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String(in.QueueName)})
}

func (s *SQSService) deleteQueue(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsQueueRefArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	return s.proxy.SQS().DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: aws.String(queueURL)})
}

func (s *SQSService) getQueueAttributes(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsGetQueueAttributesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	input := &sqs.GetQueueAttributesInput{QueueUrl: aws.String(queueURL)}
	for _, name := range in.AttributeNames {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%w: attributeNames must not contain empty values", ErrInvalidArguments)
		}
		input.AttributeNames = append(input.AttributeNames, sqstypes.QueueAttributeName(name))
	}
	return s.proxy.SQS().GetQueueAttributes(ctx, input)
}

func (s *SQSService) setQueueAttributes(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsSetQueueAttributesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	if len(in.Attributes) == 0 {
		return nil, fmt.Errorf("%w: attributes is required", ErrInvalidArguments)
	}
	return s.proxy.SQS().SetQueueAttributes(ctx, &sqs.SetQueueAttributesInput{
		QueueUrl:   aws.String(queueURL),
		Attributes: in.Attributes,
	})
}

func (s *SQSService) sendMessage(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsSendMessageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.MessageBody) == "" {
		return nil, fmt.Errorf("%w: messageBody is required", ErrInvalidArguments)
	}
	input := &sqs.SendMessageInput{
		QueueUrl:    aws.String(queueURL),
		MessageBody: aws.String(in.MessageBody),
	}
	if in.DelaySeconds != nil {
		if *in.DelaySeconds < 0 {
			return nil, fmt.Errorf("%w: delaySeconds must not be negative", ErrInvalidArguments)
		}
		input.DelaySeconds = *in.DelaySeconds
	}
	if in.MessageDeduplicationId != "" {
		input.MessageDeduplicationId = aws.String(in.MessageDeduplicationId)
	}
	if in.MessageGroupId != "" {
		input.MessageGroupId = aws.String(in.MessageGroupId)
	}
	if len(in.MessageAttributes) > 0 {
		input.MessageAttributes = make(map[string]sqstypes.MessageAttributeValue, len(in.MessageAttributes))
		for name, attr := range in.MessageAttributes {
			value := sqstypes.MessageAttributeValue{}
			if attr.StringValue != "" {
				value.StringValue = aws.String(attr.StringValue)
			}
			if attr.BinaryValue != "" {
				decoded, err := base64.StdEncoding.DecodeString(attr.BinaryValue)
				if err != nil {
					return nil, fmt.Errorf("%w: messageAttributes.%s.binaryValue must be base64: %v", ErrInvalidArguments, name, err)
				}
				value.BinaryValue = decoded
			}
			if attr.DataType != "" {
				value.DataType = aws.String(attr.DataType)
			} else {
				value.DataType = aws.String("String")
			}
			input.MessageAttributes[name] = value
		}
	}
	return s.proxy.SQS().SendMessage(ctx, input)
}

func (s *SQSService) receiveMessage(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsReceiveMessageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	input := &sqs.ReceiveMessageInput{QueueUrl: aws.String(queueURL)}
	if in.MaxNumberOfMessages != nil {
		if *in.MaxNumberOfMessages < 1 || *in.MaxNumberOfMessages > 10 {
			return nil, fmt.Errorf("%w: maxNumberOfMessages must be between 1 and 10", ErrInvalidArguments)
		}
		input.MaxNumberOfMessages = *in.MaxNumberOfMessages
	}
	if in.WaitTimeSeconds != nil {
		if *in.WaitTimeSeconds < 0 || *in.WaitTimeSeconds > 20 {
			return nil, fmt.Errorf("%w: waitTimeSeconds must be between 0 and 20", ErrInvalidArguments)
		}
		input.WaitTimeSeconds = *in.WaitTimeSeconds
	}
	if in.VisibilityTimeout != nil {
		if *in.VisibilityTimeout < 0 {
			return nil, fmt.Errorf("%w: visibilityTimeout must not be negative", ErrInvalidArguments)
		}
		input.VisibilityTimeout = *in.VisibilityTimeout
	}
	if len(in.MessageAttributeNames) > 0 {
		input.MessageAttributeNames = in.MessageAttributeNames
	}
	return s.proxy.SQS().ReceiveMessage(ctx, input)
}

func (s *SQSService) deleteMessage(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsDeleteMessageArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ReceiptHandle) == "" {
		return nil, fmt.Errorf("%w: receiptHandle is required", ErrInvalidArguments)
	}
	return s.proxy.SQS().DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(queueURL),
		ReceiptHandle: aws.String(in.ReceiptHandle),
	})
}

func (s *SQSService) purgeQueue(ctx context.Context, args json.RawMessage) (any, error) {
	var in sqsPurgeQueueArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	queueURL, err := s.resolveQueueURL(ctx, in.QueueName, in.QueueUrl)
	if err != nil {
		return nil, err
	}
	return s.proxy.SQS().PurgeQueue(ctx, &sqs.PurgeQueueInput{QueueUrl: aws.String(queueURL)})
}
