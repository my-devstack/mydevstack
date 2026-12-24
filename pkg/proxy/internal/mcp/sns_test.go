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
