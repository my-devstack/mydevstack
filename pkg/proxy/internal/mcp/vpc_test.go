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

func newVPCTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.VpcPort) {
	t.Helper()
	port := mockports.NewVpcPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterVPC(reg, &mcpAllTestProxy{vpc: port}))
	return reg, port
}

func TestVPC_RegistrationAndTools(t *testing.T) {
	reg, port := newVPCTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 32)
	byName := map[string]ToolSpec{}
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	// VPC operationIds already carry the vpc prefix, producing vpc_vpc_* names.
	for _, name := range []string{"vpc_vpc_describe_vpcs", "vpc_vpc_create_vpc", "vpc_vpc_delete_vpc", "vpc_vpc_describe_elastic_ips"} {
		_, ok := byName[name]
		require.True(t, ok, "missing %s", name)
	}
	require.True(t, byName["vpc_vpc_describe_vpcs"].ReadOnly)
	require.True(t, byName["vpc_vpc_delete_vpc"].Destructive)
	require.True(t, byName["vpc_vpc_release_elastic_ip"].Destructive)
	require.True(t, byName["vpc_vpc_detach_internet_gateway"].Destructive)

	t.Run("describe vpcs pagination and upstream error", func(t *testing.T) {
		port.EXPECT().DescribeVpcs(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeVpcsInput) bool {
			return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 5
		})).Return(&ec2.DescribeVpcsOutput{
			Vpcs:      []ec2types.Vpc{{VpcId: aws.String("vpc-1")}},
			NextToken: aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "vpc_vpc_describe_vpcs", `{"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])

		port.EXPECT().DescribeVpcs(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err = callTool(t, reg, "vpc_vpc_describe_vpcs", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})

	t.Run("create vpc validation and success", func(t *testing.T) {
		_, err := callTool(t, reg, "vpc_vpc_create_vpc", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "cidrBlock is required")
		port.EXPECT().CreateVpc(mock.Anything, mock.MatchedBy(func(in *ec2.CreateVpcInput) bool {
			return aws.ToString(in.CidrBlock) == "10.0.0.0/16"
		})).Return(&ec2.CreateVpcOutput{Vpc: &ec2types.Vpc{VpcId: aws.String("vpc-1")}}, nil)
		result, err := callTool(t, reg, "vpc_vpc_create_vpc", `{"cidrBlock":"10.0.0.0/16"}`)
		require.NoError(t, err)
		require.Equal(t, "vpc-1", asJSONMap(t, result)["Vpc"].(map[string]any)["VpcId"])
	})

	t.Run("read-only blocks delete vpc", func(t *testing.T) {
		ro, _ := newVPCTestRegistry(t, true)
		_, err := callTool(t, ro, "vpc_vpc_delete_vpc", `{"vpcId":"vpc-1"}`)
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrReadOnlyMode))
	})
}

func TestVPC_DescribeElasticIps_RejectsUnsupportedPagination(t *testing.T) {
	reg, port := newVPCTestRegistry(t, false)

	_, err := callTool(t, reg, "vpc_vpc_describe_elastic_ips", `{"nextToken":"tok"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindInvalidArguments, toolErr.Kind)

	_, err = callTool(t, reg, "vpc_vpc_describe_elastic_ips", `{"maxResults":5}`)
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindInvalidArguments, toolErr.Kind)

	port.EXPECT().DescribeAddresses(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeAddressesInput) bool {
		return len(in.AllocationIds) == 1 && in.AllocationIds[0] == "eipalloc-1"
	})).Return(&ec2.DescribeAddressesOutput{
		Addresses: []ec2types.Address{{AllocationId: aws.String("eipalloc-1")}},
	}, nil)
	result, err := callTool(t, reg, "vpc_vpc_describe_elastic_ips", `{"allocationIds":["eipalloc-1"]}`)
	require.NoError(t, err)
	require.Len(t, asJSONMap(t, result)["Addresses"].([]any), 1)
}
