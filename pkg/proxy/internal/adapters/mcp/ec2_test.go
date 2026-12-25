package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestEC2Adapter(t *testing.T) {
	port := mockports.NewEC2Port(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{ec2: port}, mcpservice.RegisterEC2, RegisterEC2Tools)
	if len(srv.ToolNames()) != 14 {
		t.Fatalf("registered tools = %d, want 14", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	assertRequired(t, byName["ec2_run_instance"], "imageId", "instanceType")
	assertRequired(t, byName["ec2_create_key_pair"], "keyName")
	if !*byName["ec2_terminate_instance"].Annotations.DestructiveHint {
		t.Error("terminate instance should be destructive")
	}
	if !*byName["ec2_stop_instance"].Annotations.DestructiveHint {
		t.Error("stop instance should be destructive")
	}

	port.EXPECT().DescribeInstances(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeInstancesInput) bool {
		return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 10
	})).Return(&ec2.DescribeInstancesOutput{
		Reservations: []ec2types.Reservation{{Instances: []ec2types.Instance{{InstanceId: aws.String("i-1")}}}},
		NextToken:    aws.String("next"),
	}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "ec2_describe_instances", map[string]any{"nextToken": "tok", "maxResults": 10}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	port.EXPECT().CreateKeyPair(mock.Anything, mock.MatchedBy(func(in *ec2.CreateKeyPairInput) bool {
		return aws.ToString(in.KeyName) == "test-key"
	})).Return(&ec2.CreateKeyPairOutput{KeyName: aws.String("test-key")}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "ec2_create_key_pair", map[string]any{"keyName": "test-key"}))
	if payload["KeyName"] != "test-key" {
		t.Errorf("KeyName = %v", payload["KeyName"])
	}

	res := srv.Invoke(t.Context(), "ec2_create_key_pair", map[string]any{})
	if !res.IsError || resultText(res) != `tool "ec2_create_key_pair": invalid arguments: keyName is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	port.EXPECT().DescribeInstances(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "ec2_describe_instances", map[string]any{})
	if !res.IsError || resultText(res) != `tool "ec2_describe_instances": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{ec2: port}, mcpservice.RegisterEC2, RegisterEC2Tools)
	res = roSrv.Invoke(t.Context(), "ec2_terminate_instance", map[string]any{"instanceId": "i-1"})
	if !res.IsError || resultText(res) != `tool "ec2_terminate_instance": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
