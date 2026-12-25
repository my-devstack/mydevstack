package mcp

import (
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type adapterAllTestProxy struct {
	ports.ProxyService
	vpc ports.VpcPort
	iam ports.IAMPort
	ec2 ports.EC2Port
	cf  ports.CloudFrontPort
	sqs ports.SQSPort
	sm  ports.SecretsManagerPort
	cwl ports.CloudWatchLogsPort
	cw  ports.CloudWatchPort
	sfn ports.StepFunctionsPort
}

func (p *adapterAllTestProxy) Vpc() ports.VpcPort                       { return p.vpc }
func (p *adapterAllTestProxy) IAM() ports.IAMPort                       { return p.iam }
func (p *adapterAllTestProxy) EC2() ports.EC2Port                       { return p.ec2 }
func (p *adapterAllTestProxy) CloudFront() ports.CloudFrontPort         { return p.cf }
func (p *adapterAllTestProxy) SQS() ports.SQSPort                       { return p.sqs }
func (p *adapterAllTestProxy) SecretsManager() ports.SecretsManagerPort { return p.sm }
func (p *adapterAllTestProxy) CloudWatchLogs() ports.CloudWatchLogsPort { return p.cwl }
func (p *adapterAllTestProxy) CloudWatch() ports.CloudWatchPort         { return p.cw }
func (p *adapterAllTestProxy) StepFunctions() ports.StepFunctionsPort   { return p.sfn }

func newAdapterServerFor(t *testing.T, readOnly bool, proxy ports.ProxyService, register func(*mcpservice.Registry, ports.ProxyService) error, registerTools func(*Server) error) *Server {
	t.Helper()
	reg := mcpservice.NewRegistry(readOnly)
	if err := register(reg, proxy); err != nil {
		t.Fatalf("register: %v", err)
	}
	srv := NewServer(reg)
	if err := registerTools(srv); err != nil {
		t.Fatalf("register tools: %v", err)
	}
	return srv
}

func adapterJSONMap(t *testing.T, res *mcplib.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", resultText(res))
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(resultText(res)), &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}

func TestSQSAdapter(t *testing.T) {
	sqsPort := mockports.NewSQSPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{sqs: sqsPort}, mcpservice.RegisterSQS, RegisterSQSTools)
	if len(srv.ToolNames()) != 10 {
		t.Fatalf("registered tools = %d, want 10", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	if byName["sqs_list_queues"].Annotations.ReadOnlyHint == nil || !*byName["sqs_list_queues"].Annotations.ReadOnlyHint {
		t.Error("sqs_list_queues should be read-only")
	}
	if byName["sqs_purge_queue"].Annotations.DestructiveHint == nil || !*byName["sqs_purge_queue"].Annotations.DestructiveHint {
		t.Error("sqs_purge_queue should be destructive")
	}
	assertRequired(t, byName["sqs_create_queue"], "queueName")

	sqsPort.EXPECT().ListQueues(mock.Anything, mock.MatchedBy(func(in *sqs.ListQueuesInput) bool {
		return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 5
	})).Return(&sqs.ListQueuesOutput{QueueUrls: []string{"http://q/one"}, NextToken: aws.String("next")}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "sqs_list_queues", map[string]any{"nextToken": "tok", "maxResults": 5}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	sqsPort.EXPECT().CreateQueue(mock.Anything, mock.MatchedBy(func(in *sqs.CreateQueueInput) bool {
		return aws.ToString(in.QueueName) == "test-q"
	})).Return(&sqs.CreateQueueOutput{QueueUrl: aws.String("http://q/test-q")}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "sqs_create_queue", map[string]any{"queueName": "test-q"}))
	if payload["QueueUrl"] != "http://q/test-q" {
		t.Errorf("QueueUrl = %v", payload["QueueUrl"])
	}

	res := srv.Invoke(t.Context(), "sqs_create_queue", map[string]any{})
	if !res.IsError || resultText(res) != `tool "sqs_create_queue": invalid arguments: queueName is required` {
		t.Errorf("validation error = %q, isError=%v", resultText(res), res.IsError)
	}

	sqsPort.EXPECT().ListQueues(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "sqs_list_queues", map[string]any{})
	if !res.IsError || resultText(res) != `tool "sqs_list_queues": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{sqs: sqsPort}, mcpservice.RegisterSQS, RegisterSQSTools)
	res = roSrv.Invoke(t.Context(), "sqs_purge_queue", map[string]any{"queueName": "test-q"})
	if !res.IsError || resultText(res) != `tool "sqs_purge_queue": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
