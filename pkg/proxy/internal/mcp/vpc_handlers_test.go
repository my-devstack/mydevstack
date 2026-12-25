package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestVPC_Handlers(t *testing.T) {
	reg, port := newVPCTestRegistry(t, false)

	validation := []struct {
		name string
		args string
		want string
	}{
		{"vpc_vpc_describe_vpcs", `{"maxResults":0}`, "maxResults must be positive"},
		{"vpc_vpc_create_vpc", `{}`, "cidrBlock is required"},
		{"vpc_vpc_delete_vpc", `{}`, "vpcId is required"},
		{"vpc_vpc_describe_subnets", `{"maxResults":-1}`, "maxResults must be positive"},
		{"vpc_vpc_create_subnet", `{"vpcId":"vpc-1"}`, "vpcId and cidrBlock are required"},
		{"vpc_vpc_delete_subnet", `{}`, "subnetId is required"},
		{"vpc_vpc_describe_route_tables", `{"maxResults":0}`, "maxResults must be positive"},
		{"vpc_vpc_create_route_table", `{}`, "vpcId is required"},
		{"vpc_vpc_delete_route_table", `{}`, "routeTableId is required"},
		{"vpc_vpc_create_route", `{}`, "routeTableId is required"},
		{"vpc_vpc_create_route", `{"routeTableId":"rtb-1"}`, "destinationCidrBlock or destinationIpv6CidrBlock is required"},
		{"vpc_vpc_delete_route", `{}`, "routeTableId is required"},
		{"vpc_vpc_delete_route", `{"routeTableId":"rtb-1"}`, "destinationCidrBlock or destinationIpv6CidrBlock is required"},
		{"vpc_vpc_associate_route_table", `{"routeTableId":"rtb-1"}`, "routeTableId and subnetId are required"},
		{"vpc_vpc_disassociate_route_table", `{}`, "associationId is required"},
		{"vpc_vpc_describe_internet_gateways", `{"maxResults":0}`, "maxResults must be positive"},
		{"vpc_vpc_delete_internet_gateway", `{}`, "internetGatewayId is required"},
		{"vpc_vpc_attach_internet_gateway", `{"internetGatewayId":"igw-1"}`, "internetGatewayId and vpcId are required"},
		{"vpc_vpc_detach_internet_gateway", `{"vpcId":"vpc-1"}`, "internetGatewayId and vpcId are required"},
		{"vpc_vpc_describe_nat_gateways", `{"maxResults":0}`, "maxResults must be positive"},
		{"vpc_vpc_create_nat_gateway", `{}`, "subnetId is required"},
		{"vpc_vpc_delete_nat_gateway", `{}`, "natGatewayId is required"},
		{"vpc_vpc_describe_network_acls", `{"maxResults":0}`, "maxResults must be positive"},
		{"vpc_vpc_create_network_acl", `{}`, "vpcId is required"},
		{"vpc_vpc_delete_network_acl", `{}`, "networkAclId is required"},
		{"vpc_vpc_create_network_acl_entry", `{"networkAclId":"acl-1"}`, "networkAclId and ruleNumber are required"},
		{"vpc_vpc_create_network_acl_entry", `{"networkAclId":"acl-1","ruleNumber":100}`, "protocol and ruleAction are required"},
		{"vpc_vpc_create_network_acl_entry", `{"networkAclId":"acl-1","ruleNumber":100,"protocol":"6","ruleAction":"allow"}`, "cidrBlock is required"},
		{"vpc_vpc_delete_network_acl_entry", `{}`, "networkAclId and ruleNumber are required"},
		{"vpc_vpc_describe_flow_logs", `{"maxResults":0}`, "maxResults must be positive"},
		{"vpc_vpc_create_flow_logs", `{}`, "resourceIds is required"},
		{"vpc_vpc_create_flow_logs", `{"resourceIds":["vpc-1"]}`, "trafficType is required"},
		{"vpc_vpc_delete_flow_logs", `{}`, "flowLogId or flowLogIds is required"},
		{"vpc_vpc_release_elastic_ip", `{}`, "allocationId or publicIp is required"},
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

	t.Run("success handlers", func(t *testing.T) {
		// Each expectation is consumed by the corresponding handler call below.
		port.EXPECT().DescribeVpcs(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeVpcsInput) bool {
			return len(in.VpcIds) == 1 && aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 10 && len(in.Filters) == 1
		})).Return(nil, nil).Once()
		_, err := callTool(t, reg, "vpc_vpc_describe_vpcs", `{"vpcIds":["vpc-1"],"filters":[{"name":"tag:env","values":["test"]},{"name":""}],"nextToken":"tok","maxResults":10}`)
		require.NoError(t, err)

		port.EXPECT().CreateVpc(mock.Anything, mock.MatchedBy(func(in *ec2.CreateVpcInput) bool {
			return aws.ToString(in.CidrBlock) == "10.0.0.0/16" && in.AmazonProvidedIpv6CidrBlock != nil && string(in.InstanceTenancy) == "dedicated"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_vpc", `{"cidrBlock":"10.0.0.0/16","amazonProvidedIpv6CidrBlock":true,"instanceTenancy":"dedicated"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteVpc(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_vpc", `{"vpcId":"vpc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeSubnets(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_subnets", `{"subnetIds":["subnet-1"],"filters":[{"name":"vpc-id","values":["vpc-1"]}],"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateSubnet(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_subnet", `{"vpcId":"vpc-1","cidrBlock":"10.0.1.0/24","availabilityZone":"us-east-1a","availabilityZoneId":"use1-az1"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteSubnet(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_subnet", `{"subnetId":"subnet-1"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeRouteTables(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_route_tables", `{"routeTableIds":["rtb-1"],"filters":[{"name":"vpc-id","values":["vpc-1"]}],"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateRouteTable(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_route_table", `{"vpcId":"vpc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteRouteTable(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_route_table", `{"routeTableId":"rtb-1"}`)
		require.NoError(t, err)

		port.EXPECT().CreateRoute(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_route", `{"routeTableId":"rtb-1","destinationCidrBlock":"0.0.0.0/0","destinationIpv6CidrBlock":"::/0","gatewayId":"igw-1","natGatewayId":"nat-1","instanceId":"i-1"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteRoute(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_route", `{"routeTableId":"rtb-1","destinationCidrBlock":"0.0.0.0/0","destinationIpv6CidrBlock":"::/0"}`)
		require.NoError(t, err)

		port.EXPECT().AssociateRouteTable(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_associate_route_table", `{"routeTableId":"rtb-1","subnetId":"subnet-1"}`)
		require.NoError(t, err)

		port.EXPECT().DisassociateRouteTable(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_disassociate_route_table", `{"associationId":"rtbassoc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeInternetGateways(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_internet_gateways", `{"internetGatewayIds":["igw-1"],"filters":[{"name":"attachment.vpc-id","values":["vpc-1"]}],"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateInternetGateway(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_internet_gateway", `{}`)
		require.NoError(t, err)

		port.EXPECT().DeleteInternetGateway(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_internet_gateway", `{"internetGatewayId":"igw-1"}`)
		require.NoError(t, err)

		port.EXPECT().AttachInternetGateway(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_attach_internet_gateway", `{"internetGatewayId":"igw-1","vpcId":"vpc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DetachInternetGateway(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_detach_internet_gateway", `{"internetGatewayId":"igw-1","vpcId":"vpc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeNatGateways(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_nat_gateways", `{"natGatewayIds":["nat-1"],"filters":[{"name":"vpc-id","values":["vpc-1"]}],"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateNatGateway(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_nat_gateway", `{"subnetId":"subnet-1","allocationId":"eipalloc-1","connectivityType":"public","privateIpAddress":"10.0.1.10"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteNatGateway(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_nat_gateway", `{"natGatewayId":"nat-1"}`)
		require.NoError(t, err)

		port.EXPECT().DescribeNetworkAcls(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_network_acls", `{"networkAclIds":["acl-1"],"filters":[{"name":"vpc-id","values":["vpc-1"]}],"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateNetworkAcl(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_network_acl", `{"vpcId":"vpc-1"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteNetworkAcl(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_network_acl", `{"networkAclId":"acl-1"}`)
		require.NoError(t, err)

		port.EXPECT().CreateNetworkAclEntry(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_network_acl_entry", `{"networkAclId":"acl-1","ruleNumber":100,"protocol":"6","ruleAction":"allow","egress":true,"cidrBlock":"10.0.0.0/16","fromPort":443,"toPort":443}`)
		require.NoError(t, err)

		port.EXPECT().DeleteNetworkAclEntry(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_network_acl_entry", `{"networkAclId":"acl-1","ruleNumber":100,"egress":false}`)
		require.NoError(t, err)

		port.EXPECT().DescribeFlowLogs(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_flow_logs", `{"flowLogIds":["fl-1"],"filters":[{"name":"resource-id","values":["vpc-1"]}],"nextToken":"tok","maxResults":5}`)
		require.NoError(t, err)

		port.EXPECT().CreateFlowLogs(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_create_flow_logs", `{"resourceIds":["vpc-1"],"logGroupName":"/aws/vpc","trafficType":"ALL","deliverLogsPermissionArn":"arn:role","logDestination":"arn:dest","logDestinationType":"cloud-watch-logs"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteFlowLogs(mock.Anything, mock.MatchedBy(func(in *ec2.DeleteFlowLogsInput) bool {
			return len(in.FlowLogIds) == 1 && in.FlowLogIds[0] == "fl-single"
		})).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_flow_logs", `{"flowLogId":"fl-single"}`)
		require.NoError(t, err)

		port.EXPECT().DeleteFlowLogs(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_delete_flow_logs", `{"flowLogIds":["fl-1","fl-2"]}`)
		require.NoError(t, err)

		port.EXPECT().DescribeAddresses(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_describe_elastic_ips", `{"allocationIds":["eipalloc-1"],"publicIps":["1.2.3.4"],"filters":[{"name":"domain","values":["vpc"]}]}`)
		require.NoError(t, err)

		port.EXPECT().AllocateAddress(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_allocate_elastic_ip", `{"domain":"vpc","publicIpv4Pool":"pool-1"}`)
		require.NoError(t, err)

		port.EXPECT().ReleaseAddress(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_release_elastic_ip", `{"allocationId":"eipalloc-1"}`)
		require.NoError(t, err)
		port.EXPECT().ReleaseAddress(mock.Anything, mock.Anything).Return(nil, nil).Once()
		_, err = callTool(t, reg, "vpc_vpc_release_elastic_ip", `{"publicIp":"1.2.3.4"}`)
		require.NoError(t, err)
	})
}
