package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const snsServicePrefix = "sns"

// SNSService exposes SNS proxy operations as MCP tools. It depends only on
// ports.ProxyService.
type SNSService struct {
	proxy ports.ProxyService
}

// NewSNSService creates the SNS MCP service.
func NewSNSService(proxy ports.ProxyService) *SNSService {
	return &SNSService{proxy: proxy}
}

// RegisterSNS registers all SNS operation tools into reg.
func RegisterSNS(reg *Registry, proxy ports.ProxyService) error {
	return NewSNSService(proxy).Register(reg)
}

// Register adds the 8 SNS tools to reg.
func (s *SNSService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listTopics", ReadOnly: true, Description: "List SNS topics with optional pagination.", Handler: s.listTopics},
		{OperationID: "createTopic", Description: "Create an SNS topic with optional attributes and tags.", Handler: s.createTopic},
		{OperationID: "deleteTopic", Destructive: true, Description: "Delete an SNS topic by ARN.", Handler: s.deleteTopic},
		{OperationID: "subscribe", Description: "Subscribe an endpoint to an SNS topic.", Handler: s.subscribe},
		{OperationID: "listSubscriptions", ReadOnly: true, Description: "List SNS subscriptions with optional pagination.", Handler: s.listSubscriptions},
		{OperationID: "unsubscribe", Destructive: true, Description: "Delete an SNS subscription by ARN.", Handler: s.unsubscribe},
		{OperationID: "listSubscriptionsByTopic", ReadOnly: true, Description: "List SNS subscriptions for a topic.", Handler: s.listSubscriptionsByTopic},
		{OperationID: "publish", Description: "Publish a message to an SNS topic, target ARN, or phone number.", Handler: s.publish},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(snsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type snsPaginationInput struct {
	NextToken string `json:"nextToken,omitempty"`
}

type snsTag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type snsCreateTopicInput struct {
	Name                 string            `json:"name"`
	Attributes           map[string]string `json:"attributes,omitempty"`
	Tags                 []snsTag          `json:"tags,omitempty"`
	DataProtectionPolicy string            `json:"dataProtectionPolicy,omitempty"`
}

type snsArnInput struct {
	TopicArn string `json:"topicArn"`
}

type snsSubscribeInput struct {
	TopicArn            string            `json:"topicArn"`
	Protocol            string            `json:"protocol"`
	Endpoint            string            `json:"endpoint"`
	Attributes          map[string]string `json:"attributes,omitempty"`
	ReturnSubscriptionArn bool   `json:"returnSubscriptionArn,omitempty"`
}

type snsUnsubscribeInput struct {
	SubscriptionArn string `json:"subscriptionArn"`
}

type snsListByTopicInput struct {
	TopicArn  string `json:"topicArn"`
	NextToken string `json:"nextToken,omitempty"`
}

type snsPublishInput struct {
	TopicArn               string                 `json:"topicArn,omitempty"`
	TargetArn              string                 `json:"targetArn,omitempty"`
	PhoneNumber            string                 `json:"phoneNumber,omitempty"`
	Message                string                 `json:"message"`
	Subject                string                 `json:"subject,omitempty"`
	MessageStructure       string                 `json:"messageStructure,omitempty"`
	MessageAttributes      map[string]json.RawMessage `json:"messageAttributes,omitempty"`
	MessageDeduplicationID string                 `json:"messageDeduplicationId,omitempty"`
	MessageGroupID         string                 `json:"messageGroupId,omitempty"`
}

func (s *SNSService) listTopics(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeSNSPagination(args)
	if err != nil {
		return nil, err
	}
	input := &sns.ListTopicsInput{}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.SNS().ListTopics(ctx, input)
}

func (s *SNSService) createTopic(ctx context.Context, args json.RawMessage) (any, error) {
	var in snsCreateTopicInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidArguments)
	}
	input := &sns.CreateTopicInput{Name: aws.String(in.Name)}
	if len(in.Attributes) > 0 {
		input.Attributes = in.Attributes
	}
	for _, t := range in.Tags {
		input.Tags = append(input.Tags, snstypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	if in.DataProtectionPolicy != "" {
		input.DataProtectionPolicy = aws.String(in.DataProtectionPolicy)
	}
	return s.proxy.SNS().CreateTopic(ctx, input)
}

func (s *SNSService) deleteTopic(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeSNSTopicArn(args)
	if err != nil {
		return nil, err
	}
	return s.proxy.SNS().DeleteTopic(ctx, &sns.DeleteTopicInput{TopicArn: aws.String(in.TopicArn)})
}

func (s *SNSService) subscribe(ctx context.Context, args json.RawMessage) (any, error) {
	var in snsSubscribeInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.TopicArn) == "" {
		return nil, fmt.Errorf("%w: topicArn is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.Protocol) == "" {
		return nil, fmt.Errorf("%w: protocol is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.Endpoint) == "" {
		return nil, fmt.Errorf("%w: endpoint is required", ErrInvalidArguments)
	}
	input := &sns.SubscribeInput{
		TopicArn: aws.String(in.TopicArn),
		Protocol: aws.String(in.Protocol),
		Endpoint: aws.String(in.Endpoint),
	}
	if len(in.Attributes) > 0 {
		input.Attributes = in.Attributes
	}
	if in.ReturnSubscriptionArn {
		input.ReturnSubscriptionArn = true
	}
	return s.proxy.SNS().Subscribe(ctx, input)
}

func (s *SNSService) listSubscriptions(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeSNSPagination(args)
	if err != nil {
		return nil, err
	}
	input := &sns.ListSubscriptionsInput{}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.SNS().ListSubscriptions(ctx, input)
}

func (s *SNSService) unsubscribe(ctx context.Context, args json.RawMessage) (any, error) {
	var in snsUnsubscribeInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SubscriptionArn) == "" {
		return nil, fmt.Errorf("%w: subscriptionArn is required", ErrInvalidArguments)
	}
	return s.proxy.SNS().Unsubscribe(ctx, &sns.UnsubscribeInput{
		SubscriptionArn: aws.String(in.SubscriptionArn),
	})
}

func (s *SNSService) listSubscriptionsByTopic(ctx context.Context, args json.RawMessage) (any, error) {
	var in snsListByTopicInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.TopicArn) == "" {
		return nil, fmt.Errorf("%w: topicArn is required", ErrInvalidArguments)
	}
	input := &sns.ListSubscriptionsByTopicInput{TopicArn: aws.String(in.TopicArn)}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.SNS().ListSubscriptionsByTopic(ctx, input)
}

func (s *SNSService) publish(ctx context.Context, args json.RawMessage) (any, error) {
	var in snsPublishInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Message) == "" {
		return nil, fmt.Errorf("%w: message is required", ErrInvalidArguments)
	}
	if in.TopicArn == "" && in.TargetArn == "" && in.PhoneNumber == "" {
		return nil, fmt.Errorf("%w: one of topicArn, targetArn or phoneNumber is required", ErrInvalidArguments)
	}
	input := &sns.PublishInput{Message: aws.String(in.Message)}
	if in.TopicArn != "" {
		input.TopicArn = aws.String(in.TopicArn)
	}
	if in.TargetArn != "" {
		input.TargetArn = aws.String(in.TargetArn)
	}
	if in.PhoneNumber != "" {
		input.PhoneNumber = aws.String(in.PhoneNumber)
	}
	if in.Subject != "" {
		input.Subject = aws.String(in.Subject)
	}
	if in.MessageStructure != "" {
		input.MessageStructure = aws.String(in.MessageStructure)
	}
	if in.MessageDeduplicationID != "" {
		input.MessageDeduplicationId = aws.String(in.MessageDeduplicationID)
	}
	if in.MessageGroupID != "" {
		input.MessageGroupId = aws.String(in.MessageGroupID)
	}
	if len(in.MessageAttributes) > 0 {
		input.MessageAttributes = make(map[string]snstypes.MessageAttributeValue, len(in.MessageAttributes))
		for name, raw := range in.MessageAttributes {
			var attr snstypes.MessageAttributeValue
			if err := decodeAWSConfig(raw, &attr); err != nil {
				return nil, fmt.Errorf("%w: messageAttributes.%s: %v", ErrInvalidArguments, name, err)
			}
			input.MessageAttributes[name] = attr
		}
	}
	return s.proxy.SNS().Publish(ctx, input)
}

func decodeSNSPagination(args json.RawMessage) (snsPaginationInput, error) {
	var in snsPaginationInput
	if err := DecodeArguments(args, &in); err != nil {
		return in, err
	}
	return in, nil
}

func decodeSNSTopicArn(args json.RawMessage) (snsArnInput, error) {
	var in snsArnInput
	if err := DecodeArguments(args, &in); err != nil {
		return in, err
	}
	if strings.TrimSpace(in.TopicArn) == "" {
		return in, fmt.Errorf("%w: topicArn is required", ErrInvalidArguments)
	}
	return in, nil
}
