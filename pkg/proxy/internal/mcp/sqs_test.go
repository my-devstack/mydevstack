package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mcpAllTestProxy struct {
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

func (p *mcpAllTestProxy) Vpc() ports.VpcPort                       { return p.vpc }
func (p *mcpAllTestProxy) IAM() ports.IAMPort                       { return p.iam }
func (p *mcpAllTestProxy) EC2() ports.EC2Port                       { return p.ec2 }
func (p *mcpAllTestProxy) CloudFront() ports.CloudFrontPort         { return p.cf }
func (p *mcpAllTestProxy) SQS() ports.SQSPort                       { return p.sqs }
func (p *mcpAllTestProxy) SecretsManager() ports.SecretsManagerPort { return p.sm }
func (p *mcpAllTestProxy) CloudWatchLogs() ports.CloudWatchLogsPort { return p.cwl }
func (p *mcpAllTestProxy) CloudWatch() ports.CloudWatchPort         { return p.cw }
func (p *mcpAllTestProxy) StepFunctions() ports.StepFunctionsPort   { return p.sfn }

func TestSQS_RegistrationAndTools(t *testing.T) {
	sqsPort := mockports.NewSQSPort(t)
	reg := NewRegistry(false)
	require.NoError(t, RegisterSQS(reg, &mcpAllTestProxy{sqs: sqsPort}))
	tools := reg.Tools()
	require.Len(t, tools, 10)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	for _, name := range []string{"sqs_list_queues", "sqs_get_queue_url", "sqs_get_queue_attributes", "sqs_receive_message"} {
		require.True(t, byName[name].ReadOnly, name)
	}
	for _, name := range []string{"sqs_create_queue", "sqs_send_message", "sqs_set_queue_attributes", "sqs_delete_message", "sqs_delete_queue", "sqs_purge_queue"} {
		require.False(t, byName[name].ReadOnly, name)
	}
	require.True(t, byName["sqs_delete_message"].Destructive)
	require.True(t, byName["sqs_purge_queue"].Destructive)

	t.Run("pagination and upstream error", func(t *testing.T) {
		sqsPort.EXPECT().ListQueues(mock.Anything, mock.MatchedBy(func(in *sqs.ListQueuesInput) bool {
			return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 5
		})).Return(&sqs.ListQueuesOutput{QueueUrls: []string{"http://q/one"}, NextToken: aws.String("next")}, nil)
		result, err := callTool(t, reg, "sqs_list_queues", `{"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "next", m["NextToken"])
		require.Len(t, m["QueueUrls"].([]any), 1)

		sqsPort.EXPECT().ListQueues(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "sqs_list_queues", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("create queue validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "sqs_create_queue", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "queueName is required")
		sqsPort.EXPECT().CreateQueue(mock.Anything, mock.MatchedBy(func(in *sqs.CreateQueueInput) bool {
			return aws.ToString(in.QueueName) == "test-q" && in.Attributes["DelaySeconds"] == "0"
		})).Return(&sqs.CreateQueueOutput{QueueUrl: aws.String("http://q/test-q")}, nil)
		result, err := callTool(t, reg, "sqs_create_queue", `{"queueName":"test-q","attributes":{"DelaySeconds":"0"}}`)
		require.NoError(t, err)
		require.Equal(t, "http://q/test-q", asJSONMap(t, result)["QueueUrl"])
	})

	t.Run("read-only blocks write", func(t *testing.T) {
		ro := NewRegistry(true)
		require.NoError(t, RegisterSQS(ro, &mcpAllTestProxy{sqs: sqsPort}))
		_, err := callTool(t, ro, "sqs_purge_queue", `{"queueName":"test-q"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}
