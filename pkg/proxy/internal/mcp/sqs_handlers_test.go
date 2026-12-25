package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newSQSTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.SQSPort) {
	t.Helper()
	port := mockports.NewSQSPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterSQS(reg, &mcpAllTestProxy{sqs: port}))
	return reg, port
}

func TestSQS_Handlers(t *testing.T) {
	reg, port := newSQSTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"sqs_list_queues", `{"maxResults":0}`, "maxResults must be positive"},
		{"sqs_create_queue", `{}`, "queueName is required"},
		{"sqs_get_queue_url", `{}`, "queueName is required"},
		{"sqs_delete_queue", `{}`, "queueName or queueUrl is required"},
		{"sqs_get_queue_attributes", `{}`, "queueName or queueUrl is required"},
		{"sqs_set_queue_attributes", `{}`, "queueName or queueUrl is required"},
		{"sqs_send_message", `{}`, "queueName or queueUrl is required"},
		{"sqs_receive_message", `{}`, "queueName or queueUrl is required"},
		{"sqs_delete_message", `{}`, "queueName or queueUrl is required"},
		{"sqs_purge_queue", `{}`, "queueName or queueUrl is required"},
		{"sqs_get_queue_attributes", `{"queueUrl":"http://q/1","attributeNames":[""]}`, "attributeNames must not contain empty values"},
		{"sqs_set_queue_attributes", `{"queueUrl":"http://q/1"}`, "attributes is required"},
		{"sqs_send_message", `{"queueUrl":"http://q/1"}`, "messageBody is required"},
		{"sqs_send_message", `{"queueUrl":"http://q/1","messageBody":"m","delaySeconds":-1}`, "delaySeconds must not be negative"},
		{"sqs_send_message", `{"queueUrl":"http://q/1","messageBody":"m","messageAttributes":{"k":{"binaryValue":"!!!"}}}`, "messageAttributes.k.binaryValue must be base64"},
		{"sqs_receive_message", `{"queueUrl":"http://q/1","maxNumberOfMessages":0}`, "maxNumberOfMessages must be between 1 and 10"},
		{"sqs_receive_message", `{"queueUrl":"http://q/1","maxNumberOfMessages":11}`, "maxNumberOfMessages must be between 1 and 10"},
		{"sqs_receive_message", `{"queueUrl":"http://q/1","waitTimeSeconds":-1}`, "waitTimeSeconds must be between 0 and 20"},
		{"sqs_receive_message", `{"queueUrl":"http://q/1","waitTimeSeconds":21}`, "waitTimeSeconds must be between 0 and 20"},
		{"sqs_receive_message", `{"queueUrl":"http://q/1","visibilityTimeout":-1}`, "visibilityTimeout must not be negative"},
		{"sqs_delete_message", `{"queueUrl":"http://q/1"}`, "receiptHandle is required"},
	}
	for _, tc := range validation {
		t.Run("invalid_"+tc.name+"_"+tc.want, func(t *testing.T) {
			_, err := callTool(t, reg, tc.name, tc.args)
			require.Error(t, err)
			require.Contains(t, ErrorText(err), tc.want)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindInvalidArguments, toolErr.Kind)
		})
	}

	t.Run("queue resolution errors", func(t *testing.T) {
		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "QueueDoesNotExist", message: "missing"}).Once()
		_, err := callTool(t, reg, "sqs_delete_queue", `{"queueName":"q"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)

		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_purge_queue", `{"queueName":"q"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "could not resolve queue URL")

		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(&sqs.GetQueueUrlOutput{}, nil).Once()
		_, err = callTool(t, reg, "sqs_purge_queue", `{"queueName":"q"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "could not resolve queue URL")
	})

	t.Run("success handlers", func(t *testing.T) {
		port.EXPECT().ListQueues(mock.Anything, mock.MatchedBy(func(in *sqs.ListQueuesInput) bool {
			return aws.ToString(in.QueueNamePrefix) == "pre" && aws.ToInt32(in.MaxResults) == 10 && aws.ToString(in.NextToken) == "tok"
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "sqs_list_queues", `{"queueNamePrefix":"pre","maxResults":10,"nextToken":"tok"}`)
		require.NoError(t, err)

		port.EXPECT().CreateQueue(mock.Anything, mock.MatchedBy(func(in *sqs.CreateQueueInput) bool {
			return aws.ToString(in.QueueName) == "q" && in.Attributes["DelaySeconds"] == "0" && in.Tags["env"] == "dev"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_create_queue", `{"queueName":"q","attributes":{"DelaySeconds":"0"},"tags":{"env":"dev"}}`)
		require.NoError(t, err)

		port.EXPECT().GetQueueUrl(mock.Anything, mock.MatchedBy(func(in *sqs.GetQueueUrlInput) bool {
			return aws.ToString(in.QueueName) == "q"
		})).Return(&sqs.GetQueueUrlOutput{QueueUrl: aws.String("http://q/q")}, nil).Once()
		_, err = callTool(t, reg, "sqs_get_queue_url", `{"queueName":"q"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteQueue(mock.Anything, mock.MatchedBy(func(in *sqs.DeleteQueueInput) bool {
			return aws.ToString(in.QueueUrl) == "http://q/raw"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_delete_queue", `{"queueUrl":"http://q/raw"}`)
		require.NoError(t, err)

		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(&sqs.GetQueueUrlOutput{QueueUrl: aws.String("http://q/q")}, nil).Once()
		port.EXPECT().GetQueueAttributes(mock.Anything, mock.MatchedBy(func(in *sqs.GetQueueAttributesInput) bool {
			return aws.ToString(in.QueueUrl) == "http://q/q" && len(in.AttributeNames) == 1 && string(in.AttributeNames[0]) == "All"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_get_queue_attributes", `{"queueName":"q","attributeNames":["All"]}`)
		require.NoError(t, err)
		port.EXPECT().GetQueueAttributes(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_get_queue_attributes", `{"queueUrl":"http://q/1"}`)
		require.NoError(t, err)

		port.EXPECT().SetQueueAttributes(mock.Anything, mock.MatchedBy(func(in *sqs.SetQueueAttributesInput) bool {
			return aws.ToString(in.QueueUrl) == "http://q/q" && in.Attributes["DelaySeconds"] == "5"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_set_queue_attributes", `{"queueUrl":"http://q/q","attributes":{"DelaySeconds":"5"}}`)
		require.NoError(t, err)

		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(&sqs.GetQueueUrlOutput{QueueUrl: aws.String("http://q/q")}, nil).Once()
		port.EXPECT().SendMessage(mock.Anything, mock.MatchedBy(func(in *sqs.SendMessageInput) bool {
			return aws.ToString(in.QueueUrl) == "http://q/q" && aws.ToString(in.MessageBody) == "hello" &&
				in.DelaySeconds == 2 && aws.ToString(in.MessageDeduplicationId) == "dedup" &&
				aws.ToString(in.MessageGroupId) == "grp" && len(in.MessageAttributes) == 2 &&
				aws.ToString(in.MessageAttributes["str"].StringValue) == "v" &&
				aws.ToString(in.MessageAttributes["str"].DataType) == "String" &&
				aws.ToString(in.MessageAttributes["bin"].DataType) == "Binary" &&
				string(in.MessageAttributes["bin"].BinaryValue) == "bin"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_send_message", `{"queueName":"q","messageBody":"hello","delaySeconds":2,"messageDeduplicationId":"dedup","messageGroupId":"grp","messageAttributes":{"str":{"stringValue":"v"},"bin":{"binaryValue":"Ymlu","dataType":"Binary"}}}`)
		require.NoError(t, err)

		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(&sqs.GetQueueUrlOutput{QueueUrl: aws.String("http://q/q")}, nil).Once()
		port.EXPECT().ReceiveMessage(mock.Anything, mock.MatchedBy(func(in *sqs.ReceiveMessageInput) bool {
			return aws.ToString(in.QueueUrl) == "http://q/q" && in.MaxNumberOfMessages == 5 &&
				in.WaitTimeSeconds == 10 && in.VisibilityTimeout == 30 &&
				len(in.MessageAttributeNames) == 1
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_receive_message", `{"queueName":"q","maxNumberOfMessages":5,"waitTimeSeconds":10,"visibilityTimeout":30,"messageAttributeNames":["All"]}`)
		require.NoError(t, err)
		port.EXPECT().ReceiveMessage(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_receive_message", `{"queueUrl":"http://q/1"}`)
		require.NoError(t, err)

		port.EXPECT().GetQueueUrl(mock.Anything, mock.Anything).Return(&sqs.GetQueueUrlOutput{QueueUrl: aws.String("http://q/q")}, nil).Once()
		port.EXPECT().DeleteMessage(mock.Anything, mock.MatchedBy(func(in *sqs.DeleteMessageInput) bool {
			return aws.ToString(in.QueueUrl) == "http://q/q" && aws.ToString(in.ReceiptHandle) == "rh"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_delete_message", `{"queueName":"q","receiptHandle":"rh"}`)
		require.NoError(t, err)

		port.EXPECT().PurgeQueue(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "sqs_purge_queue", `{"queueUrl":"http://q/1"}`)
		require.NoError(t, err)
	})
}
