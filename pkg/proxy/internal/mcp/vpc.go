package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const vpcServicePrefix = "vpc"

// VpcService exposes VPC operations as MCP tools. It depends only on
// ports.ProxyService.
type VpcService struct {
	proxy ports.ProxyService
}

// NewVpcService creates the VPC MCP service.
func NewVpcService(proxy ports.ProxyService) *VpcService {
	return &VpcService{proxy: proxy}
}

// RegisterVPC registers all VPC operation tools into reg.
func RegisterVPC(reg *Registry, proxy ports.ProxyService) error {
	return NewVpcService(proxy).Register(reg)
}

// Register adds the 32 VPC tools to reg.
func (s *VpcService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "vpcDescribeVpcs", ReadOnly: true, Description: "Describe VPCs with optional IDs, filters and pagination.", Handler: s.describeVpcs},
		{OperationID: "vpcCreateVpc", Description: "Create a VPC with a CIDR block.", Handler: s.createVpc},
		{OperationID: "vpcDeleteVpc", Destructive: true, Description: "Delete a VPC by ID.", Handler: s.deleteVpc},
		{OperationID: "vpcDescribeSubnets", ReadOnly: true, Description: "Describe subnets with optional IDs, filters and pagination.", Handler: s.describeSubnets},
		{OperationID: "vpcCreateSubnet", Description: "Create a subnet in a VPC.", Handler: s.createSubnet},
		{OperationID: "vpcDeleteSubnet", Destructive: true, Description: "Delete a subnet by ID.", Handler: s.deleteSubnet},
		{OperationID: "vpcDescribeRouteTables", ReadOnly: true, Description: "Describe route tables with optional IDs, filters and pagination.", Handler: s.describeRouteTables},
		{OperationID: "vpcCreateRouteTable", Description: "Create a route table in a VPC.", Handler: s.createRouteTable},
		{OperationID: "vpcDeleteRouteTable", Destructive: true, Description: "Delete a route table by ID.", Handler: s.deleteRouteTable},
		{OperationID: "vpcCreateRoute", Description: "Create a route in a route table.", Handler: s.createRoute},
		{OperationID: "vpcDeleteRoute", Destructive: true, Description: "Delete a route from a route table.", Handler: s.deleteRoute},
		{OperationID: "vpcAssociateRouteTable", Description: "Associate a route table with a subnet.", Handler: s.associateRouteTable},
		{OperationID: "vpcDisassociateRouteTable", Description: "Disassociate a route table association.", Handler: s.disassociateRouteTable},
		{OperationID: "vpcDescribeInternetGateways", ReadOnly: true, Description: "Describe internet gateways with optional filters and pagination.", Handler: s.describeInternetGateways},
		{OperationID: "vpcCreateInternetGateway", Description: "Create an internet gateway.", Handler: s.createInternetGateway},
		{OperationID: "vpcDeleteInternetGateway", Destructive: true, Description: "Delete an internet gateway by ID.", Handler: s.deleteInternetGateway},
		{OperationID: "vpcAttachInternetGateway", Description: "Attach an internet gateway to a VPC.", Handler: s.attachInternetGateway},
		{OperationID: "vpcDetachInternetGateway", Destructive: true, Description: "Detach an internet gateway from a VPC.", Handler: s.detachInternetGateway},
		{OperationID: "vpcDescribeNatGateways", ReadOnly: true, Description: "Describe NAT gateways with optional filters and pagination.", Handler: s.describeNatGateways},
		{OperationID: "vpcCreateNatGateway", Description: "Create a NAT gateway in a subnet.", Handler: s.createNatGateway},
		{OperationID: "vpcDeleteNatGateway", Destructive: true, Description: "Delete a NAT gateway by ID.", Handler: s.deleteNatGateway},
		{OperationID: "vpcDescribeNetworkAcls", ReadOnly: true, Description: "Describe network ACLs with optional filters and pagination.", Handler: s.describeNetworkAcls},
		{OperationID: "vpcCreateNetworkAcl", Description: "Create a network ACL in a VPC.", Handler: s.createNetworkAcl},
		{OperationID: "vpcDeleteNetworkAcl", Destructive: true, Description: "Delete a network ACL by ID.", Handler: s.deleteNetworkAcl},
		{OperationID: "vpcCreateNetworkAclEntry", Description: "Create an entry in a network ACL.", Handler: s.createNetworkAclEntry},
		{OperationID: "vpcDeleteNetworkAclEntry", Destructive: true, Description: "Delete an entry from a network ACL.", Handler: s.deleteNetworkAclEntry},
		{OperationID: "vpcDescribeFlowLogs", ReadOnly: true, Description: "Describe VPC flow logs with optional filters and pagination.", Handler: s.describeFlowLogs},
		{OperationID: "vpcCreateFlowLogs", Description: "Create VPC flow logs for resources.", Handler: s.createFlowLogs},
		{OperationID: "vpcDeleteFlowLogs", Destructive: true, Description: "Delete VPC flow logs by ID.", Handler: s.deleteFlowLogs},
		{OperationID: "vpcDescribeElasticIps", ReadOnly: true, Description: "Describe Elastic IP addresses.", Handler: s.describeElasticIps},
		{OperationID: "vpcAllocateElasticIp", Description: "Allocate an Elastic IP address.", Handler: s.allocateElasticIP},
		{OperationID: "vpcReleaseElasticIp", Destructive: true, Description: "Release an Elastic IP address.", Handler: s.releaseElasticIP},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(vpcServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type vpcFilterArg struct {
	Name   string   `json:"name"`
	Values []string `json:"values,omitempty"`
}

type vpcDescribeVpcsArgs struct {
	VpcIds     []string       `json:"vpcIds,omitempty"`
	Filters    []vpcFilterArg `json:"filters,omitempty"`
	NextToken  string         `json:"nextToken,omitempty"`
	MaxResults *int32         `json:"maxResults,omitempty"`
}

type vpcCreateVpcArgs struct {
	CidrBlock                   string `json:"cidrBlock"`
	AmazonProvidedIpv6CidrBlock *bool  `json:"amazonProvidedIpv6CidrBlock,omitempty"`
	InstanceTenancy             string `json:"instanceTenancy,omitempty"`
}

type vpcIdArgs struct {
	VpcId string `json:"vpcId"`
}

type vpcDescribeSubnetsArgs struct {
	SubnetIds  []string       `json:"subnetIds,omitempty"`
	Filters    []vpcFilterArg `json:"filters,omitempty"`
	NextToken  string         `json:"nextToken,omitempty"`
	MaxResults *int32         `json:"maxResults,omitempty"`
}

type vpcCreateSubnetArgs struct {
	VpcId              string `json:"vpcId"`
	CidrBlock          string `json:"cidrBlock"`
	AvailabilityZone   string `json:"availabilityZone,omitempty"`
	AvailabilityZoneId string `json:"availabilityZoneId,omitempty"`
}

type vpcSubnetIdArgs struct {
	SubnetId string `json:"subnetId"`
}

type vpcDescribeRouteTablesArgs struct {
	RouteTableIds []string       `json:"routeTableIds,omitempty"`
	Filters       []vpcFilterArg `json:"filters,omitempty"`
	NextToken     string         `json:"nextToken,omitempty"`
	MaxResults    *int32         `json:"maxResults,omitempty"`
}

type vpcCreateRouteTableArgs struct {
	VpcId string `json:"vpcId"`
}

type vpcRouteTableIdArgs struct {
	RouteTableId string `json:"routeTableId"`
}

type vpcCreateRouteArgs struct {
	RouteTableId             string `json:"routeTableId"`
	DestinationCidrBlock     string `json:"destinationCidrBlock,omitempty"`
	DestinationIpv6CidrBlock string `json:"destinationIpv6CidrBlock,omitempty"`
	GatewayId                string `json:"gatewayId,omitempty"`
	NatGatewayId             string `json:"natGatewayId,omitempty"`
	InstanceId               string `json:"instanceId,omitempty"`
}

type vpcDeleteRouteArgs struct {
	RouteTableId             string `json:"routeTableId"`
	DestinationCidrBlock     string `json:"destinationCidrBlock,omitempty"`
	DestinationIpv6CidrBlock string `json:"destinationIpv6CidrBlock,omitempty"`
}

type vpcAssociateRouteTableArgs struct {
	RouteTableId string `json:"routeTableId"`
	SubnetId     string `json:"subnetId"`
}

type vpcDisassociateRouteTableArgs struct {
	AssociationId string `json:"associationId"`
}

type vpcDescribeInternetGatewaysArgs struct {
	InternetGatewayIds []string       `json:"internetGatewayIds,omitempty"`
	Filters            []vpcFilterArg `json:"filters,omitempty"`
	NextToken          string         `json:"nextToken,omitempty"`
	MaxResults         *int32         `json:"maxResults,omitempty"`
}

type vpcEmptyArgs struct{}

type vpcInternetGatewayIdArgs struct {
	InternetGatewayId string `json:"internetGatewayId"`
}

type vpcInternetGatewayAttachmentArgs struct {
	InternetGatewayId string `json:"internetGatewayId"`
	VpcId             string `json:"vpcId"`
}

type vpcDescribeNatGatewaysArgs struct {
	NatGatewayIds []string       `json:"natGatewayIds,omitempty"`
	Filters       []vpcFilterArg `json:"filters,omitempty"`
	NextToken     string         `json:"nextToken,omitempty"`
	MaxResults    *int32         `json:"maxResults,omitempty"`
}

type vpcCreateNatGatewayArgs struct {
	SubnetId         string `json:"subnetId"`
	AllocationId     string `json:"allocationId,omitempty"`
	ConnectivityType string `json:"connectivityType,omitempty"`
	PrivateIpAddress string `json:"privateIpAddress,omitempty"`
}

type vpcNatGatewayIdArgs struct {
	NatGatewayId string `json:"natGatewayId"`
}

type vpcDescribeNetworkAclsArgs struct {
	NetworkAclIds []string       `json:"networkAclIds,omitempty"`
	Filters       []vpcFilterArg `json:"filters,omitempty"`
	NextToken     string         `json:"nextToken,omitempty"`
	MaxResults    *int32         `json:"maxResults,omitempty"`
}

type vpcCreateNetworkAclArgs struct {
	VpcId string `json:"vpcId"`
}

type vpcNetworkAclIdArgs struct {
	NetworkAclId string `json:"networkAclId"`
}

type vpcCreateNetworkAclEntryArgs struct {
	NetworkAclId string `json:"networkAclId"`
	RuleNumber   *int32 `json:"ruleNumber"`
	Protocol     string `json:"protocol"`
	RuleAction   string `json:"ruleAction"`
	Egress       *bool  `json:"egress,omitempty"`
	CidrBlock    string `json:"cidrBlock"`
	FromPort     *int32 `json:"fromPort,omitempty"`
	ToPort       *int32 `json:"toPort,omitempty"`
}

type vpcDeleteNetworkAclEntryArgs struct {
	NetworkAclId string `json:"networkAclId"`
	RuleNumber   *int32 `json:"ruleNumber"`
	Egress       *bool  `json:"egress,omitempty"`
}

type vpcDescribeFlowLogsArgs struct {
	FlowLogIds []string       `json:"flowLogIds,omitempty"`
	Filters    []vpcFilterArg `json:"filters,omitempty"`
	NextToken  string         `json:"nextToken,omitempty"`
	MaxResults *int32         `json:"maxResults,omitempty"`
}

type vpcCreateFlowLogsArgs struct {
	ResourceIds              []string `json:"resourceIds"`
	LogGroupName             string   `json:"logGroupName,omitempty"`
	TrafficType              string   `json:"trafficType"`
	DeliverLogsPermissionArn string   `json:"deliverLogsPermissionArn,omitempty"`
	LogDestination           string   `json:"logDestination,omitempty"`
	LogDestinationType       string   `json:"logDestinationType,omitempty"`
}

type vpcDeleteFlowLogsArgs struct {
	FlowLogId  string   `json:"flowLogId,omitempty"`
	FlowLogIds []string `json:"flowLogIds,omitempty"`
}

type vpcDescribeElasticIpsArgs struct {
	AllocationIds []string       `json:"allocationIds,omitempty"`
	PublicIps     []string       `json:"publicIps,omitempty"`
	Filters       []vpcFilterArg `json:"filters,omitempty"`
}

type vpcAllocateElasticIpArgs struct {
	Domain         string `json:"domain,omitempty"`
	PublicIpv4Pool string `json:"publicIpv4Pool,omitempty"`
}

type vpcReleaseElasticIpArgs struct {
	AllocationId string `json:"allocationId,omitempty"`
	PublicIp     string `json:"publicIp,omitempty"`
}

func vpcFilters(filters []vpcFilterArg) []ec2types.Filter {
	if len(filters) == 0 {
		return nil
	}
	out := make([]ec2types.Filter, 0, len(filters))
	for _, f := range filters {
		if strings.TrimSpace(f.Name) == "" {
			continue
		}
		out = append(out, ec2types.Filter{Name: aws.String(f.Name), Values: f.Values})
	}
	return out
}

func checkPagination(nextToken string, maxResults *int32) (string, *int32, error) {
	if maxResults != nil && *maxResults < 1 {
		return "", nil, fmt.Errorf("%w: maxResults must be positive", ErrInvalidArguments)
	}
	return nextToken, maxResults, nil
}

func (s *VpcService) describeVpcs(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeVpcsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeVpcsInput{Filters: vpcFilters(in.Filters), MaxResults: max}
	if len(in.VpcIds) > 0 {
		input.VpcIds = in.VpcIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeVpcs(ctx, input)
}

func (s *VpcService) createVpc(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateVpcArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.CidrBlock) == "" {
		return nil, fmt.Errorf("%w: cidrBlock is required", ErrInvalidArguments)
	}
	input := &ec2.CreateVpcInput{CidrBlock: aws.String(in.CidrBlock)}
	if in.AmazonProvidedIpv6CidrBlock != nil {
		input.AmazonProvidedIpv6CidrBlock = in.AmazonProvidedIpv6CidrBlock
	}
	if in.InstanceTenancy != "" {
		input.InstanceTenancy = ec2types.Tenancy(in.InstanceTenancy)
	}
	return s.proxy.Vpc().CreateVpc(ctx, input)
}

func (s *VpcService) deleteVpc(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.VpcId) == "" {
		return nil, fmt.Errorf("%w: vpcId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteVpc(ctx, &ec2.DeleteVpcInput{VpcId: aws.String(in.VpcId)})
}

func (s *VpcService) describeSubnets(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeSubnetsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeSubnetsInput{Filters: vpcFilters(in.Filters), MaxResults: max}
	if len(in.SubnetIds) > 0 {
		input.SubnetIds = in.SubnetIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeSubnets(ctx, input)
}

func (s *VpcService) createSubnet(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateSubnetArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.VpcId) == "" || strings.TrimSpace(in.CidrBlock) == "" {
		return nil, fmt.Errorf("%w: vpcId and cidrBlock are required", ErrInvalidArguments)
	}
	input := &ec2.CreateSubnetInput{VpcId: aws.String(in.VpcId), CidrBlock: aws.String(in.CidrBlock)}
	if in.AvailabilityZone != "" {
		input.AvailabilityZone = aws.String(in.AvailabilityZone)
	}
	if in.AvailabilityZoneId != "" {
		input.AvailabilityZoneId = aws.String(in.AvailabilityZoneId)
	}
	return s.proxy.Vpc().CreateSubnet(ctx, input)
}

func (s *VpcService) deleteSubnet(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcSubnetIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SubnetId) == "" {
		return nil, fmt.Errorf("%w: subnetId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteSubnet(ctx, &ec2.DeleteSubnetInput{SubnetId: aws.String(in.SubnetId)})
}

func (s *VpcService) describeRouteTables(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeRouteTablesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeRouteTablesInput{Filters: vpcFilters(in.Filters), MaxResults: max}
	if len(in.RouteTableIds) > 0 {
		input.RouteTableIds = in.RouteTableIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeRouteTables(ctx, input)
}

func (s *VpcService) createRouteTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateRouteTableArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.VpcId) == "" {
		return nil, fmt.Errorf("%w: vpcId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().CreateRouteTable(ctx, &ec2.CreateRouteTableInput{VpcId: aws.String(in.VpcId)})
}

func (s *VpcService) deleteRouteTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcRouteTableIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RouteTableId) == "" {
		return nil, fmt.Errorf("%w: routeTableId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteRouteTable(ctx, &ec2.DeleteRouteTableInput{RouteTableId: aws.String(in.RouteTableId)})
}

func (s *VpcService) createRoute(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateRouteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RouteTableId) == "" {
		return nil, fmt.Errorf("%w: routeTableId is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.DestinationCidrBlock) == "" && strings.TrimSpace(in.DestinationIpv6CidrBlock) == "" {
		return nil, fmt.Errorf("%w: destinationCidrBlock or destinationIpv6CidrBlock is required", ErrInvalidArguments)
	}
	input := &ec2.CreateRouteInput{RouteTableId: aws.String(in.RouteTableId)}
	if in.DestinationCidrBlock != "" {
		input.DestinationCidrBlock = aws.String(in.DestinationCidrBlock)
	}
	if in.DestinationIpv6CidrBlock != "" {
		input.DestinationIpv6CidrBlock = aws.String(in.DestinationIpv6CidrBlock)
	}
	if in.GatewayId != "" {
		input.GatewayId = aws.String(in.GatewayId)
	}
	if in.NatGatewayId != "" {
		input.NatGatewayId = aws.String(in.NatGatewayId)
	}
	if in.InstanceId != "" {
		input.InstanceId = aws.String(in.InstanceId)
	}
	return s.proxy.Vpc().CreateRoute(ctx, input)
}

func (s *VpcService) deleteRoute(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDeleteRouteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RouteTableId) == "" {
		return nil, fmt.Errorf("%w: routeTableId is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.DestinationCidrBlock) == "" && strings.TrimSpace(in.DestinationIpv6CidrBlock) == "" {
		return nil, fmt.Errorf("%w: destinationCidrBlock or destinationIpv6CidrBlock is required", ErrInvalidArguments)
	}
	input := &ec2.DeleteRouteInput{RouteTableId: aws.String(in.RouteTableId)}
	if in.DestinationCidrBlock != "" {
		input.DestinationCidrBlock = aws.String(in.DestinationCidrBlock)
	}
	if in.DestinationIpv6CidrBlock != "" {
		input.DestinationIpv6CidrBlock = aws.String(in.DestinationIpv6CidrBlock)
	}
	return s.proxy.Vpc().DeleteRoute(ctx, input)
}

func (s *VpcService) associateRouteTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcAssociateRouteTableArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RouteTableId) == "" || strings.TrimSpace(in.SubnetId) == "" {
		return nil, fmt.Errorf("%w: routeTableId and subnetId are required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().AssociateRouteTable(ctx, &ec2.AssociateRouteTableInput{
		RouteTableId: aws.String(in.RouteTableId),
		SubnetId:     aws.String(in.SubnetId),
	})
}

func (s *VpcService) disassociateRouteTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDisassociateRouteTableArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AssociationId) == "" {
		return nil, fmt.Errorf("%w: associationId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DisassociateRouteTable(ctx, &ec2.DisassociateRouteTableInput{AssociationId: aws.String(in.AssociationId)})
}

func (s *VpcService) describeInternetGateways(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeInternetGatewaysArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeInternetGatewaysInput{Filters: vpcFilters(in.Filters), MaxResults: max}
	if len(in.InternetGatewayIds) > 0 {
		input.InternetGatewayIds = in.InternetGatewayIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeInternetGateways(ctx, input)
}

func (s *VpcService) createInternetGateway(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcEmptyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	return s.proxy.Vpc().CreateInternetGateway(ctx, &ec2.CreateInternetGatewayInput{})
}

func (s *VpcService) deleteInternetGateway(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcInternetGatewayIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.InternetGatewayId) == "" {
		return nil, fmt.Errorf("%w: internetGatewayId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteInternetGateway(ctx, &ec2.DeleteInternetGatewayInput{InternetGatewayId: aws.String(in.InternetGatewayId)})
}

func (s *VpcService) attachInternetGateway(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcInternetGatewayAttachmentArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.InternetGatewayId) == "" || strings.TrimSpace(in.VpcId) == "" {
		return nil, fmt.Errorf("%w: internetGatewayId and vpcId are required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().AttachInternetGateway(ctx, &ec2.AttachInternetGatewayInput{
		InternetGatewayId: aws.String(in.InternetGatewayId),
		VpcId:             aws.String(in.VpcId),
	})
}

func (s *VpcService) detachInternetGateway(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcInternetGatewayAttachmentArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.InternetGatewayId) == "" || strings.TrimSpace(in.VpcId) == "" {
		return nil, fmt.Errorf("%w: internetGatewayId and vpcId are required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DetachInternetGateway(ctx, &ec2.DetachInternetGatewayInput{
		InternetGatewayId: aws.String(in.InternetGatewayId),
		VpcId:             aws.String(in.VpcId),
	})
}

func (s *VpcService) describeNatGateways(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeNatGatewaysArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeNatGatewaysInput{Filter: vpcFilters(in.Filters), MaxResults: max}
	if len(in.NatGatewayIds) > 0 {
		input.NatGatewayIds = in.NatGatewayIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeNatGateways(ctx, input)
}

func (s *VpcService) createNatGateway(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateNatGatewayArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SubnetId) == "" {
		return nil, fmt.Errorf("%w: subnetId is required", ErrInvalidArguments)
	}
	input := &ec2.CreateNatGatewayInput{SubnetId: aws.String(in.SubnetId)}
	if in.AllocationId != "" {
		input.AllocationId = aws.String(in.AllocationId)
	}
	if in.ConnectivityType != "" {
		input.ConnectivityType = ec2types.ConnectivityType(in.ConnectivityType)
	}
	if in.PrivateIpAddress != "" {
		input.PrivateIpAddress = aws.String(in.PrivateIpAddress)
	}
	return s.proxy.Vpc().CreateNatGateway(ctx, input)
}

func (s *VpcService) deleteNatGateway(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcNatGatewayIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.NatGatewayId) == "" {
		return nil, fmt.Errorf("%w: natGatewayId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteNatGateway(ctx, &ec2.DeleteNatGatewayInput{NatGatewayId: aws.String(in.NatGatewayId)})
}

func (s *VpcService) describeNetworkAcls(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeNetworkAclsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeNetworkAclsInput{Filters: vpcFilters(in.Filters), MaxResults: max}
	if len(in.NetworkAclIds) > 0 {
		input.NetworkAclIds = in.NetworkAclIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeNetworkAcls(ctx, input)
}

func (s *VpcService) createNetworkAcl(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateNetworkAclArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.VpcId) == "" {
		return nil, fmt.Errorf("%w: vpcId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().CreateNetworkAcl(ctx, &ec2.CreateNetworkAclInput{VpcId: aws.String(in.VpcId)})
}

func (s *VpcService) deleteNetworkAcl(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcNetworkAclIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.NetworkAclId) == "" {
		return nil, fmt.Errorf("%w: networkAclId is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteNetworkAcl(ctx, &ec2.DeleteNetworkAclInput{NetworkAclId: aws.String(in.NetworkAclId)})
}

func (s *VpcService) createNetworkAclEntry(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateNetworkAclEntryArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.NetworkAclId) == "" || in.RuleNumber == nil {
		return nil, fmt.Errorf("%w: networkAclId and ruleNumber are required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.Protocol) == "" || strings.TrimSpace(in.RuleAction) == "" {
		return nil, fmt.Errorf("%w: protocol and ruleAction are required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.CidrBlock) == "" {
		return nil, fmt.Errorf("%w: cidrBlock is required", ErrInvalidArguments)
	}
	egress := false
	if in.Egress != nil {
		egress = *in.Egress
	}
	input := &ec2.CreateNetworkAclEntryInput{
		NetworkAclId: aws.String(in.NetworkAclId),
		RuleNumber:   in.RuleNumber,
		Protocol:     aws.String(in.Protocol),
		RuleAction:   ec2types.RuleAction(in.RuleAction),
		Egress:       aws.Bool(egress),
		CidrBlock:    aws.String(in.CidrBlock),
	}
	if in.FromPort != nil || in.ToPort != nil {
		input.PortRange = &ec2types.PortRange{From: in.FromPort, To: in.ToPort}
	}
	return s.proxy.Vpc().CreateNetworkAclEntry(ctx, input)
}

func (s *VpcService) deleteNetworkAclEntry(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDeleteNetworkAclEntryArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.NetworkAclId) == "" || in.RuleNumber == nil {
		return nil, fmt.Errorf("%w: networkAclId and ruleNumber are required", ErrInvalidArguments)
	}
	input := &ec2.DeleteNetworkAclEntryInput{
		NetworkAclId: aws.String(in.NetworkAclId),
		RuleNumber:   in.RuleNumber,
	}
	if in.Egress != nil {
		input.Egress = in.Egress
	}
	return s.proxy.Vpc().DeleteNetworkAclEntry(ctx, input)
}

func (s *VpcService) describeFlowLogs(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeFlowLogsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	next, max, err := checkPagination(in.NextToken, in.MaxResults)
	if err != nil {
		return nil, err
	}
	input := &ec2.DescribeFlowLogsInput{Filter: vpcFilters(in.Filters), MaxResults: max}
	if len(in.FlowLogIds) > 0 {
		input.FlowLogIds = in.FlowLogIds
	}
	if next != "" {
		input.NextToken = aws.String(next)
	}
	return s.proxy.Vpc().DescribeFlowLogs(ctx, input)
}

func (s *VpcService) createFlowLogs(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcCreateFlowLogsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if len(in.ResourceIds) == 0 {
		return nil, fmt.Errorf("%w: resourceIds is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.TrafficType) == "" {
		return nil, fmt.Errorf("%w: trafficType is required", ErrInvalidArguments)
	}
	input := &ec2.CreateFlowLogsInput{
		ResourceIds: in.ResourceIds,
		TrafficType: ec2types.TrafficType(in.TrafficType),
	}
	if in.LogGroupName != "" {
		input.LogGroupName = aws.String(in.LogGroupName)
	}
	if in.DeliverLogsPermissionArn != "" {
		input.DeliverLogsPermissionArn = aws.String(in.DeliverLogsPermissionArn)
	}
	if in.LogDestination != "" {
		input.LogDestination = aws.String(in.LogDestination)
	}
	if in.LogDestinationType != "" {
		input.LogDestinationType = ec2types.LogDestinationType(in.LogDestinationType)
	}
	return s.proxy.Vpc().CreateFlowLogs(ctx, input)
}

func (s *VpcService) deleteFlowLogs(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDeleteFlowLogsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	ids := in.FlowLogIds
	if len(ids) == 0 && strings.TrimSpace(in.FlowLogId) != "" {
		ids = []string{in.FlowLogId}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: flowLogId or flowLogIds is required", ErrInvalidArguments)
	}
	return s.proxy.Vpc().DeleteFlowLogs(ctx, &ec2.DeleteFlowLogsInput{FlowLogIds: ids})
}

func (s *VpcService) describeElasticIps(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcDescribeElasticIpsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ec2.DescribeAddressesInput{Filters: vpcFilters(in.Filters)}
	if len(in.AllocationIds) > 0 {
		input.AllocationIds = in.AllocationIds
	}
	if len(in.PublicIps) > 0 {
		input.PublicIps = in.PublicIps
	}
	return s.proxy.Vpc().DescribeAddresses(ctx, input)
}

func (s *VpcService) allocateElasticIP(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcAllocateElasticIpArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ec2.AllocateAddressInput{}
	if in.Domain != "" {
		input.Domain = ec2types.DomainType(in.Domain)
	}
	if in.PublicIpv4Pool != "" {
		input.PublicIpv4Pool = aws.String(in.PublicIpv4Pool)
	}
	return s.proxy.Vpc().AllocateAddress(ctx, input)
}

func (s *VpcService) releaseElasticIP(ctx context.Context, args json.RawMessage) (any, error) {
	var in vpcReleaseElasticIpArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AllocationId) == "" && strings.TrimSpace(in.PublicIp) == "" {
		return nil, fmt.Errorf("%w: allocationId or publicIp is required", ErrInvalidArguments)
	}
	input := &ec2.ReleaseAddressInput{}
	if in.AllocationId != "" {
		input.AllocationId = aws.String(in.AllocationId)
	}
	if in.PublicIp != "" {
		input.PublicIp = aws.String(in.PublicIp)
	}
	return s.proxy.Vpc().ReleaseAddress(ctx, input)
}
