package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type snsAdapterProxy struct {
	ports.ProxyService
	sns ports.SNSPort
}

func (p *snsAdapterProxy) SNS() ports.SNSPort { return p.sns }

func newSNSAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.SNSPort) {
	t.Helper()
	snsPort := mockports.NewSNSPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterSNS(reg, &snsAdapterProxy{sns: snsPort}); err != nil {
		t.Fatalf("RegisterSNS() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterSNSTools(srv); err != nil {
		t.Fatalf("RegisterSNSTools() error = %v", err)
	}
	return srv, snsPort
}

func snsInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func decodeSNSPayload(t *testing.T, res *mcplib.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", resultText(res))
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return payload
}

func snsNestedItemSchema(t *testing.T, tool mcplib.Tool, prop string) map[string]any {
	t.Helper()
	propSchema, ok := tool.InputSchema.Properties[prop].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q schema = %T, want map", tool.Name, prop, tool.InputSchema.Properties[prop])
	}
	items, ok := propSchema["items"].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q items = %T, want map", tool.Name, prop, propSchema["items"])
	}
	return items
}

func snsAssertNestedRequired(t *testing.T, tool mcplib.Tool, prop string, want ...string) {
	t.Helper()
	items := snsNestedItemSchema(t, tool, prop)
	req, _ := items["required"].([]string)
	reqSet := make(map[string]bool, len(req))
	for _, r := range req {
		reqSet[r] = true
	}
	for _, w := range want {
		if !reqSet[w] {
			t.Errorf("%s property %q item required = %v, want %q", tool.Name, prop, req, w)
		}
	}
	props, ok := items["properties"].(map[string]any)
	if !ok {
		t.Errorf("%s property %q item properties = %T, want map", tool.Name, prop, items["properties"])
		return
	}
	for _, w := range want {
		if _, ok := props[w]; !ok {
			t.Errorf("%s property %q item missing property %q", tool.Name, prop, w)
		}
	}
}

func TestRegisterSNSTools_Coverage(t *testing.T) {
	srv, _ := newSNSAdapterServer(t, false)

	want := []string{
		"sns_create_topic",
		"sns_delete_topic",
		"sns_list_subscriptions",
		"sns_list_subscriptions_by_topic",
		"sns_list_topics",
		"sns_publish",
		"sns_subscribe",
		"sns_unsubscribe",
	}
	got := srv.ToolNames()
	if len(got) != len(want) {
		t.Fatalf("registered tools = %d (%v), want %d", len(got), got, len(want))
	}
	seen := make(map[string]bool, len(got))
	for _, name := range got {
		if seen[name] {
			t.Errorf("duplicate tool name %q", name)
		}
		seen[name] = true
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing tool %q", name)
		}
	}

	readOnly := map[string]bool{
		"sns_list_topics":                 true,
		"sns_list_subscriptions":          true,
		"sns_list_subscriptions_by_topic": true,
		"sns_create_topic":                false,
		"sns_delete_topic":                false,
		"sns_subscribe":                   false,
		"sns_unsubscribe":                 false,
		"sns_publish":                     false,
	}
	destructive := map[string]bool{
		"sns_delete_topic": true,
		"sns_unsubscribe":  true,
	}

	byName := make(map[string]mcplib.Tool, len(got))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
		if tool.Description == "" {
			t.Errorf("tool %s missing description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("tool %s input schema type = %q, want object", tool.Name, tool.InputSchema.Type)
		}
		wantRO := readOnly[tool.Name]
		if tool.Annotations.ReadOnlyHint == nil || *tool.Annotations.ReadOnlyHint != wantRO {
			t.Errorf("tool %s ReadOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, wantRO)
		}
		wantDest := destructive[tool.Name]
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != wantDest {
			t.Errorf("tool %s DestructiveHint = %v, want %v", tool.Name, tool.Annotations.DestructiveHint, wantDest)
		}
	}

	assertRequired(t, byName["sns_create_topic"], "name")
	assertRequired(t, byName["sns_delete_topic"], "topicArn")
	assertRequired(t, byName["sns_subscribe"], "topicArn", "protocol", "endpoint")
	assertRequired(t, byName["sns_unsubscribe"], "subscriptionArn")
	assertRequired(t, byName["sns_list_subscriptions_by_topic"], "topicArn")
	assertRequired(t, byName["sns_publish"], "message")
	for _, name := range []string{"sns_list_topics", "sns_list_subscriptions"} {
		if len(byName[name].InputSchema.Required) != 0 {
			t.Errorf("%s required = %v, want none", name, byName[name].InputSchema.Required)
		}
		if !hasProperty(byName[name], "nextToken") {
			t.Errorf("%s missing property %q", name, "nextToken")
		}
	}
	for _, p := range []string{"attributes", "tags", "dataProtectionPolicy"} {
		if !hasProperty(byName["sns_create_topic"], p) {
			t.Errorf("sns_create_topic missing property %q", p)
		}
	}
	for _, p := range []string{"attributes", "returnSubscriptionArn"} {
		if !hasProperty(byName["sns_subscribe"], p) {
			t.Errorf("sns_subscribe missing property %q", p)
		}
	}
	for _, p := range []string{"topicArn", "targetArn", "phoneNumber", "subject", "messageStructure", "messageAttributes", "messageDeduplicationId", "messageGroupId"} {
		if !hasProperty(byName["sns_publish"], p) {
			t.Errorf("sns_publish missing property %q", p)
		}
	}
	if !hasProperty(byName["sns_list_subscriptions_by_topic"], "nextToken") {
		t.Error("sns_list_subscriptions_by_topic missing property nextToken")
	}

	snsAssertNestedRequired(t, byName["sns_create_topic"], "tags", "key", "value")
	attrsSchema, ok := byName["sns_create_topic"].InputSchema.Properties["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("attributes schema = %T, want map", byName["sns_create_topic"].InputSchema.Properties["attributes"])
	}
	additional, ok := attrsSchema["additionalProperties"].(map[string]any)
	if !ok || additional["type"] != "string" {
		t.Errorf("attributes additionalProperties = %v, want string schema", attrsSchema["additionalProperties"])
	}
	msgAttrsSchema, ok := byName["sns_publish"].InputSchema.Properties["messageAttributes"].(map[string]any)
	if !ok {
		t.Fatalf("messageAttributes schema = %T, want map", byName["sns_publish"].InputSchema.Properties["messageAttributes"])
	}
	if _, ok := msgAttrsSchema["additionalProperties"].(map[string]any); !ok {
		t.Errorf("messageAttributes additionalProperties = %v, want map schema", msgAttrsSchema["additionalProperties"])
	}
}

func TestServer_InvokeSNS(t *testing.T) {
	t.Run("list topics delegates nextToken", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().ListTopics(mock.Anything, mock.MatchedBy(func(in *sns.ListTopicsInput) bool {
			return aws.ToString(in.NextToken) == "tok"
		})).Return(&sns.ListTopicsOutput{
			Topics:    []snstypes.Topic{{TopicArn: aws.String("arn:topic")}},
			NextToken: aws.String("next"),
		}, nil)
		payload := decodeSNSPayload(t, snsInvoke(t, srv, "sns_list_topics", map[string]any{"nextToken": "tok"}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
		topics, ok := payload["Topics"].([]any)
		if !ok || len(topics) != 1 {
			t.Errorf("Topics = %v", payload["Topics"])
		}
	})

	t.Run("create topic delegates fields", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().CreateTopic(mock.Anything, mock.MatchedBy(func(in *sns.CreateTopicInput) bool {
			return aws.ToString(in.Name) == "alpha" &&
				in.Attributes["DisplayName"] == "Alpha" &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env" && aws.ToString(in.Tags[0].Value) == "dev" &&
				aws.ToString(in.DataProtectionPolicy) == "{}"
		})).Return(&sns.CreateTopicOutput{TopicArn: aws.String("arn:topic")}, nil)
		payload := decodeSNSPayload(t, snsInvoke(t, srv, "sns_create_topic", map[string]any{
			"name":                 "alpha",
			"attributes":           map[string]any{"DisplayName": "Alpha"},
			"tags":                 []any{map[string]any{"key": "env", "value": "dev"}},
			"dataProtectionPolicy": "{}",
		}))
		if payload["TopicArn"] != "arn:topic" {
			t.Errorf("TopicArn = %v", payload["TopicArn"])
		}
	})

	t.Run("delete topic delegates arn", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().DeleteTopic(mock.Anything, mock.MatchedBy(func(in *sns.DeleteTopicInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic"
		})).Return(&sns.DeleteTopicOutput{}, nil)
		decodeSNSPayload(t, snsInvoke(t, srv, "sns_delete_topic", map[string]any{"topicArn": "arn:topic"}))
	})

	t.Run("subscribe delegates fields", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().Subscribe(mock.Anything, mock.MatchedBy(func(in *sns.SubscribeInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic" &&
				aws.ToString(in.Protocol) == "sqs" &&
				aws.ToString(in.Endpoint) == "arn:queue" &&
				in.Attributes["RawMessageDelivery"] == "true" &&
				in.ReturnSubscriptionArn
		})).Return(&sns.SubscribeOutput{SubscriptionArn: aws.String("arn:sub")}, nil)
		payload := decodeSNSPayload(t, snsInvoke(t, srv, "sns_subscribe", map[string]any{
			"topicArn":              "arn:topic",
			"protocol":              "sqs",
			"endpoint":              "arn:queue",
			"attributes":            map[string]any{"RawMessageDelivery": "true"},
			"returnSubscriptionArn": true,
		}))
		if payload["SubscriptionArn"] != "arn:sub" {
			t.Errorf("SubscriptionArn = %v", payload["SubscriptionArn"])
		}
	})

	t.Run("list subscriptions delegates nextToken", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().ListSubscriptions(mock.Anything, mock.MatchedBy(func(in *sns.ListSubscriptionsInput) bool {
			return aws.ToString(in.NextToken) == "tok"
		})).Return(&sns.ListSubscriptionsOutput{
			Subscriptions: []snstypes.Subscription{{SubscriptionArn: aws.String("arn:sub")}},
			NextToken:     aws.String("next"),
		}, nil)
		payload := decodeSNSPayload(t, snsInvoke(t, srv, "sns_list_subscriptions", map[string]any{"nextToken": "tok"}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("unsubscribe delegates arn", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().Unsubscribe(mock.Anything, mock.MatchedBy(func(in *sns.UnsubscribeInput) bool {
			return aws.ToString(in.SubscriptionArn) == "arn:sub"
		})).Return(&sns.UnsubscribeOutput{}, nil)
		decodeSNSPayload(t, snsInvoke(t, srv, "sns_unsubscribe", map[string]any{"subscriptionArn": "arn:sub"}))
	})

	t.Run("list subscriptions by topic delegates fields", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().ListSubscriptionsByTopic(mock.Anything, mock.MatchedBy(func(in *sns.ListSubscriptionsByTopicInput) bool {
			return aws.ToString(in.TopicArn) == "arn:topic" && aws.ToString(in.NextToken) == "tok"
		})).Return(&sns.ListSubscriptionsByTopicOutput{
			Subscriptions: []snstypes.Subscription{{SubscriptionArn: aws.String("arn:sub")}},
			NextToken:     aws.String("next"),
		}, nil)
		payload := decodeSNSPayload(t, snsInvoke(t, srv, "sns_list_subscriptions_by_topic", map[string]any{
			"topicArn": "arn:topic", "nextToken": "tok",
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("publish delegates fields", func(t *testing.T) {
		srv, snsPort := newSNSAdapterServer(t, false)
		snsPort.EXPECT().Publish(mock.Anything, mock.MatchedBy(func(in *sns.PublishInput) bool {
			attr, ok := in.MessageAttributes["env"]
			return aws.ToString(in.TopicArn) == "arn:topic" &&
				aws.ToString(in.TargetArn) == "arn:target" &&
				aws.ToString(in.Subject) == "subj" &&
				aws.ToString(in.Message) == "hello" &&
				aws.ToString(in.MessageGroupId) == "g1" &&
				aws.ToString(in.MessageDeduplicationId) == "d1" &&
				ok && aws.ToString(attr.DataType) == "String" &&
				aws.ToString(attr.StringValue) == "dev"
		})).Return(&sns.PublishOutput{MessageId: aws.String("msg-1")}, nil)
		payload := decodeSNSPayload(t, snsInvoke(t, srv, "sns_publish", map[string]any{
			"topicArn":               "arn:topic",
			"targetArn":              "arn:target",
			"message":                "hello",
			"subject":                "subj",
			"messageGroupId":         "g1",
			"messageDeduplicationId": "d1",
			"messageAttributes": map[string]any{
				"env": map[string]any{"DataType": "String", "StringValue": "dev"},
			},
		}))
		if payload["MessageId"] != "msg-1" {
			t.Errorf("MessageId = %v", payload["MessageId"])
		}
	})
}

func TestServer_InvokeSNSValidation(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{
			name: "create requires name",
			tool: "sns_create_topic",
			args: map[string]any{},
			want: `tool "sns_create_topic": invalid arguments: name is required`,
		},
		{
			name: "delete requires topicArn",
			tool: "sns_delete_topic",
			args: map[string]any{},
			want: `tool "sns_delete_topic": invalid arguments: topicArn is required`,
		},
		{
			name: "subscribe requires topicArn",
			tool: "sns_subscribe",
			args: map[string]any{},
			want: `tool "sns_subscribe": invalid arguments: topicArn is required`,
		},
		{
			name: "subscribe requires protocol",
			tool: "sns_subscribe",
			args: map[string]any{"topicArn": "arn:topic"},
			want: `tool "sns_subscribe": invalid arguments: protocol is required`,
		},
		{
			name: "subscribe requires endpoint",
			tool: "sns_subscribe",
			args: map[string]any{"topicArn": "arn:topic", "protocol": "sqs"},
			want: `tool "sns_subscribe": invalid arguments: endpoint is required`,
		},
		{
			name: "unsubscribe requires subscriptionArn",
			tool: "sns_unsubscribe",
			args: map[string]any{},
			want: `tool "sns_unsubscribe": invalid arguments: subscriptionArn is required`,
		},
		{
			name: "list subscriptions by topic requires topicArn",
			tool: "sns_list_subscriptions_by_topic",
			args: map[string]any{},
			want: `tool "sns_list_subscriptions_by_topic": invalid arguments: topicArn is required`,
		},
		{
			name: "publish requires message",
			tool: "sns_publish",
			args: map[string]any{"topicArn": "arn:topic"},
			want: `tool "sns_publish": invalid arguments: message is required`,
		},
		{
			name: "publish requires a target",
			tool: "sns_publish",
			args: map[string]any{"message": "hello"},
			want: `tool "sns_publish": invalid arguments: one of topicArn, targetArn or phoneNumber is required`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newSNSAdapterServer(t, false)
			res := snsInvoke(t, srv, tc.tool, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeSNSReadOnly(t *testing.T) {
	srv, snsPort := newSNSAdapterServer(t, true)

	for _, name := range []string{"sns_create_topic", "sns_delete_topic", "sns_subscribe", "sns_unsubscribe", "sns_publish"} {
		res := snsInvoke(t, srv, name, map[string]any{})
		if !res.IsError {
			t.Fatalf("%s expected read-only error", name)
		}
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		if got := resultText(res); got != want {
			t.Errorf("%s error text = %q, want %q", name, got, want)
		}
	}

	snsPort.EXPECT().ListTopics(mock.Anything, mock.Anything).Return(&sns.ListTopicsOutput{}, nil)
	if res := snsInvoke(t, srv, "sns_list_topics", map[string]any{}); res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
