package mcp

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newEC2TestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.EC2Port) {
	t.Helper()
	port := mockports.NewEC2Port(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterEC2(reg, &mcpAllTestProxy{ec2: port}))
	return reg, port
}

func TestEC2_RegistrationAndTools(t *testing.T) {
	reg, port := newEC2TestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 14)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	require.True(t, byName["ec2_describe_instances"].ReadOnly)
	require.True(t, byName["ec2_describe_instance"].ReadOnly)
	require.True(t, byName["ec2_terminate_instance"].Destructive)
	require.True(t, byName["ec2_delete_key_pair"].Destructive)
	require.True(t, byName["ec2_stop_instance"].Destructive)

	t.Run("describe pagination and upstream error", func(t *testing.T) {
		port.EXPECT().DescribeInstances(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeInstancesInput) bool {
			return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 10
		})).Return(&ec2.DescribeInstancesOutput{
			Reservations: []ec2types.Reservation{{Instances: []ec2types.Instance{{InstanceId: aws.String("i-1")}}}},
			NextToken:    aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "ec2_describe_instances", `{"nextToken":"tok","maxResults":10}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])

		port.EXPECT().DescribeInstances(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "ec2_describe_instances", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("create key pair validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "ec2_create_key_pair", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "keyName is required")
		port.EXPECT().CreateKeyPair(mock.Anything, mock.MatchedBy(func(in *ec2.CreateKeyPairInput) bool {
			return aws.ToString(in.KeyName) == "test-key"
		})).Return(&ec2.CreateKeyPairOutput{KeyName: aws.String("test-key")}, nil)
		result, err := callTool(t, reg, "ec2_create_key_pair", `{"keyName":"test-key"}`)
		require.NoError(t, err)
		require.Equal(t, "test-key", asJSONMap(t, result)["KeyName"])
	})

	t.Run("read-only blocks terminate", func(t *testing.T) {
		ro, _ := newEC2TestRegistry(t, true)
		_, err := callTool(t, ro, "ec2_terminate_instance", `{"instanceId":"i-1"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}
