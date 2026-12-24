package mcp

import (
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type snsTestProxy struct {
	ports.ProxyService
	sns ports.SNSPort
}

func (p *snsTestProxy) SNS() ports.SNSPort { return p.sns }

func newSNSTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.SNSPort) {
	t.Helper()
	snsPort := mockports.NewSNSPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterSNS(reg, &snsTestProxy{sns: snsPort}))
	return reg, snsPort
}

func snsToolNames() []string {
	return []string{
		"sns_list_topics",
		"sns_create_topic",
		"sns_delete_topic",
		"sns_subscribe",
		"sns_list_subscriptions",
		"sns_unsubscribe",
		"sns_list_subscriptions_by_topic",
		"sns_publish",
	}
}

func TestSNS_Registration(t *testing.T) {
	reg, _ := newSNSTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 8)
	got := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		got[tool.Name] = tool
	}
	for _, name := range snsToolNames() {
		spec, ok := got[name]
		require.True(t, ok, "missing tool %q", name)
		if strings.HasPrefix(name, "sns_list_") {
			require.True(t, spec.ReadOnly, "%q should be read-only", name)
		}
	}
	require.True(t, got["sns_delete_topic"].Destructive)
	require.True(t, got["sns_unsubscribe"].Destructive)
}

func TestSNS_ReadTools(t *testing.T) {
	t.Run("list topics pagination passthrough", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListTopics(mock.Anything, mock.MatchedBy(func(in *sns.ListTopicsInput) bool {
			return aws.ToString(in.NextToken) == "tok-2"
		})).Return(&sns.ListTopicsOutput{
			Topics:    []snstypes.Topic{{TopicArn: aws.String("arn:aws:sns:us-east-1:000000000000:alpha")}},
			NextToken: aws.String("tok-3"),
		}, nil)
		result, err := callTool(t, reg, "sns_list_topics", `{"nextToken":"tok-2"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "tok-3", m["NextToken"])
		require.Len(t, m["Topics"].([]any), 1)
	})

	t.Run("list subscriptions by topic requires topicArn", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		_, err := callTool(t, reg, "sns_list_subscriptions_by_topic", `{}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
	})

	t.Run("list subscriptions pagination passthrough", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListSubscriptions(mock.Anything, mock.MatchedBy(func(in *sns.ListSubscriptionsInput) bool {
			return aws.ToString(in.NextToken) == "tok-1"
		})).Return(&sns.ListSubscriptionsOutput{NextToken: aws.String("tok-2")}, nil)
		result, err := callTool(t, reg, "sns_list_subscriptions", `{"nextToken":"tok-1"}`)
		require.NoError(t, err)
		require.Equal(t, "tok-2", asJSONMap(t, result)["NextToken"])
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListTopics(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AuthorizationError", message: "denied"})
		_, err := callTool(t, reg, "sns_list_topics", "{}")
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "AuthorizationError")
	})
}

func TestSNS_WriteTools(t *testing.T) {
	t.Run("create topic validation", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		_, err := callTool(t, reg, "sns_create_topic", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "name is required")
	})

	t.Run("create topic passes fields", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().CreateTopic(mock.Anything, mock.MatchedBy(func(in *sns.CreateTopicInput) bool {
			return aws.ToString(in.Name) == "alpha" && in.Attributes["DisplayName"] == "Alpha"
		})).Return(&sns.CreateTopicOutput{TopicArn: aws.String("arn:topic")}, nil)
		result, err := callTool(t, reg, "sns_create_topic", `{"name":"alpha","attributes":{"DisplayName":"Alpha"}}`)
		require.NoError(t, err)
		require.Equal(t, "arn:topic", asJSONMap(t, result)["TopicArn"])
	})

	t.Run("publish validation", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		_, err := callTool(t, reg, "sns_publish", `{"topicArn":"arn:topic"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "message is required")
		_, err = callTool(t, reg, "sns_publish", `{"message":"hello"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "topicArn")
	})

	t.Run("publish success", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().Publish(mock.Anything, mock.MatchedBy(func(in *sns.PublishInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic" && aws.ToString(in.Message) == "hello" && aws.ToString(in.Subject) == "subj"
		})).Return(&sns.PublishOutput{MessageId: aws.String("msg-1")}, nil)
		result, err := callTool(t, reg, "sns_publish", `{"topicArn":"arn:topic","message":"hello","subject":"subj"}`)
		require.NoError(t, err)
		require.Equal(t, "msg-1", asJSONMap(t, result)["MessageId"])
	})

	t.Run("unsubscribe validates subscriptionArn", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		_, err := callTool(t, reg, "sns_unsubscribe", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "subscriptionArn is required")
	})
}

func TestSNS_ReadOnlyMode(t *testing.T) {
	reg, snsPort := newSNSTestRegistry(t, true)
	_, err := callTool(t, reg, "sns_create_topic", `{"name":"alpha"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindReadOnly, toolErr.Kind)
	require.True(t, errors.Is(err, ErrReadOnlyMode))

	snsPort.EXPECT().ListTopics(mock.Anything, mock.Anything).Return(&sns.ListTopicsOutput{}, nil)
	result, err := callTool(t, reg, "sns_list_topics", "{}")
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestSNS_RegisterDuplicateFails(t *testing.T) {
	snsPort := mockports.NewSNSPort(t)
	proxy := &snsTestProxy{sns: snsPort}
	reg := NewRegistry(false)
	require.NoError(t, RegisterSNS(reg, proxy))
	err := RegisterSNS(reg, proxy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate tool name")
}

func TestSNS_DecodeErrors(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args string
	}{
		{"list topics", "sns_list_topics", `{"bogus":1}`},
		{"create topic", "sns_create_topic", `{"bogus":1}`},
		{"delete topic", "sns_delete_topic", `{"bogus":1}`},
		{"subscribe", "sns_subscribe", `{"bogus":1}`},
		{"list subscriptions", "sns_list_subscriptions", `{"bogus":1}`},
		{"unsubscribe", "sns_unsubscribe", `{"bogus":1}`},
		{"list subscriptions by topic", "sns_list_subscriptions_by_topic", `{"bogus":1}`},
		{"publish", "sns_publish", `{"bogus":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg, _ := newSNSTestRegistry(t, false)
			_, err := callTool(t, reg, tc.tool, tc.args)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindInvalidArguments, toolErr.Kind)
		})
	}
}

func TestSNS_OptionalFields(t *testing.T) {
	t.Run("list topics without token", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListTopics(mock.Anything, mock.MatchedBy(func(in *sns.ListTopicsInput) bool {
			return in.NextToken == nil
		})).Return(&sns.ListTopicsOutput{}, nil)
		_, err := callTool(t, reg, "sns_list_topics", "{}")
		require.NoError(t, err)
	})

	t.Run("list subscriptions without token", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListSubscriptions(mock.Anything, mock.MatchedBy(func(in *sns.ListSubscriptionsInput) bool {
			return in.NextToken == nil
		})).Return(&sns.ListSubscriptionsOutput{}, nil)
		_, err := callTool(t, reg, "sns_list_subscriptions", "{}")
		require.NoError(t, err)
	})

	t.Run("create topic tags and policy", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().CreateTopic(mock.Anything, mock.MatchedBy(func(in *sns.CreateTopicInput) bool {
			return aws.ToString(in.Name) == "alpha" && in.Attributes == nil &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env" && aws.ToString(in.Tags[0].Value) == "dev" &&
				aws.ToString(in.DataProtectionPolicy) == "policy-json"
		})).Return(&sns.CreateTopicOutput{TopicArn: aws.String("arn:topic")}, nil)
		result, err := callTool(t, reg, "sns_create_topic", `{"name":"alpha","tags":[{"key":"env","value":"dev"}],"dataProtectionPolicy":"policy-json"}`)
		require.NoError(t, err)
		require.Equal(t, "arn:topic", asJSONMap(t, result)["TopicArn"])
	})
}

func TestSNS_DeleteTopic(t *testing.T) {
	t.Run("requires topicArn", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		_, err := callTool(t, reg, "sns_delete_topic", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "topicArn is required")
	})

	t.Run("deletes topic", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().DeleteTopic(mock.Anything, mock.MatchedBy(func(in *sns.DeleteTopicInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic"
		})).Return(&sns.DeleteTopicOutput{}, nil)
		_, err := callTool(t, reg, "sns_delete_topic", `{"topicArn":"arn:topic"}`)
		require.NoError(t, err)
	})

	t.Run("upstream error", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().DeleteTopic(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "NotFound", message: "gone"})
		_, err := callTool(t, reg, "sns_delete_topic", `{"topicArn":"arn:topic"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})
}

func TestSNS_Subscribe(t *testing.T) {
	t.Run("validation", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		for _, tc := range []struct {
			args string
			want string
		}{
			{`{}`, "topicArn is required"},
			{`{"topicArn":"arn:topic"}`, "protocol is required"},
			{`{"topicArn":"arn:topic","protocol":"email"}`, "endpoint is required"},
		} {
			_, err := callTool(t, reg, "sns_subscribe", tc.args)
			require.Error(t, err)
			require.Contains(t, ErrorText(err), tc.want)
		}
	})

	t.Run("minimal subscribe", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().Subscribe(mock.Anything, mock.MatchedBy(func(in *sns.SubscribeInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic" && aws.ToString(in.Protocol) == "email" &&
				aws.ToString(in.Endpoint) == "a@b.c" && in.Attributes == nil && !in.ReturnSubscriptionArn
		})).Return(&sns.SubscribeOutput{SubscriptionArn: aws.String("arn:sub")}, nil)
		result, err := callTool(t, reg, "sns_subscribe", `{"topicArn":"arn:topic","protocol":"email","endpoint":"a@b.c"}`)
		require.NoError(t, err)
		require.Equal(t, "arn:sub", asJSONMap(t, result)["SubscriptionArn"])
	})

	t.Run("attributes and return arn", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().Subscribe(mock.Anything, mock.MatchedBy(func(in *sns.SubscribeInput) bool {
			return in.Attributes["RawMessageDelivery"] == "true" && in.ReturnSubscriptionArn
		})).Return(&sns.SubscribeOutput{SubscriptionArn: aws.String("arn:sub")}, nil)
		_, err := callTool(t, reg, "sns_subscribe", `{"topicArn":"arn:topic","protocol":"sqs","endpoint":"arn:q","attributes":{"RawMessageDelivery":"true"},"returnSubscriptionArn":true}`)
		require.NoError(t, err)
	})
}

func TestSNS_ListSubscriptionsByTopic(t *testing.T) {
	t.Run("with token", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListSubscriptionsByTopic(mock.Anything, mock.MatchedBy(func(in *sns.ListSubscriptionsByTopicInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic" && aws.ToString(in.NextToken) == "tok"
		})).Return(&sns.ListSubscriptionsByTopicOutput{NextToken: aws.String("next")}, nil)
		result, err := callTool(t, reg, "sns_list_subscriptions_by_topic", `{"topicArn":"arn:topic","nextToken":"tok"}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])
	})

	t.Run("without token", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().ListSubscriptionsByTopic(mock.Anything, mock.MatchedBy(func(in *sns.ListSubscriptionsByTopicInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic" && in.NextToken == nil
		})).Return(&sns.ListSubscriptionsByTopicOutput{}, nil)
		_, err := callTool(t, reg, "sns_list_subscriptions_by_topic", `{"topicArn":"arn:topic"}`)
		require.NoError(t, err)
	})
}

func TestSNS_UnsubscribeSuccess(t *testing.T) {
	reg, snsPort := newSNSTestRegistry(t, false)
	snsPort.EXPECT().Unsubscribe(mock.Anything, mock.MatchedBy(func(in *sns.UnsubscribeInput) bool {
		return aws.ToString(in.SubscriptionArn) == "arn:sub"
	})).Return(&sns.UnsubscribeOutput{}, nil)
	_, err := callTool(t, reg, "sns_unsubscribe", `{"subscriptionArn":"arn:sub"}`)
	require.NoError(t, err)
}

func TestSNS_PublishTargetsAndAttributes(t *testing.T) {
	t.Run("targetArn with optional fields", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().Publish(mock.Anything, mock.MatchedBy(func(in *sns.PublishInput) bool {
			return aws.ToString(in.TargetArn) == "arn:target" && in.TopicArn == nil &&
				aws.ToString(in.MessageStructure) == "json" &&
				aws.ToString(in.MessageDeduplicationId) == "dedup" &&
				aws.ToString(in.MessageGroupId) == "grp" &&
				aws.ToString(in.MessageAttributes["k"].DataType) == "String" && aws.ToString(in.MessageAttributes["k"].StringValue) == "v"
		})).Return(&sns.PublishOutput{MessageId: aws.String("msg-2")}, nil)
		result, err := callTool(t, reg, "sns_publish", `{"targetArn":"arn:target","message":"hello","messageStructure":"json","messageDeduplicationId":"dedup","messageGroupId":"grp","messageAttributes":{"k":{"DataType":"String","StringValue":"v"}}}`)
		require.NoError(t, err)
		require.Equal(t, "msg-2", asJSONMap(t, result)["MessageId"])
	})

	t.Run("phone number", func(t *testing.T) {
		reg, snsPort := newSNSTestRegistry(t, false)
		snsPort.EXPECT().Publish(mock.Anything, mock.MatchedBy(func(in *sns.PublishInput) bool {
			return aws.ToString(in.PhoneNumber) == "+15551234567" && in.TargetArn == nil
		})).Return(&sns.PublishOutput{MessageId: aws.String("msg-3")}, nil)
		_, err := callTool(t, reg, "sns_publish", `{"phoneNumber":"+15551234567","message":"hello"}`)
		require.NoError(t, err)
	})

	t.Run("invalid message attribute", func(t *testing.T) {
		reg, _ := newSNSTestRegistry(t, false)
		_, err := callTool(t, reg, "sns_publish", `{"topicArn":"arn:topic","message":"hello","messageAttributes":{"k":123}}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "messageAttributes.k")
	})
}
