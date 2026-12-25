package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func vpcFilterSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":   map[string]any{"type": "string"},
			"values": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"required": []string{"name"},
	}
}

func vpcPageOptions() []mcplib.ToolOption {
	return []mcplib.ToolOption{
		arrayOpt("filters", "VPC filters.", false, vpcFilterSchema()),
		stringOpt("nextToken", "Pagination token.", false),
		numberOpt("maxResults", "Maximum number of results to return.", false),
	}
}

var vpcToolOptions = map[string]func() []mcplib.ToolOption{
	"vpc_vpc_describe_vpcs": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("vpcIds", "VPC IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_vpc": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cidrBlock", "IPv4 CIDR block for the VPC.", true),
			mcpBoolOpt("amazonProvidedIpv6CidrBlock", "Request an Amazon-provided IPv6 CIDR block.", false),
			stringOpt("instanceTenancy", "Instance tenancy (default or dedicated).", false),
		}
	},
	"vpc_vpc_delete_vpc": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("vpcId", "VPC ID.", true)}
	},
	"vpc_vpc_describe_subnets": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("subnetIds", "Subnet IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_subnet": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("vpcId", "VPC ID.", true),
			stringOpt("cidrBlock", "IPv4 CIDR block for the subnet.", true),
			stringOpt("availabilityZone", "Availability zone.", false),
			stringOpt("availabilityZoneId", "Availability zone ID.", false),
		}
	},
	"vpc_vpc_delete_subnet": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("subnetId", "Subnet ID.", true)}
	},
	"vpc_vpc_describe_route_tables": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("routeTableIds", "Route table IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_route_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("vpcId", "VPC ID.", true)}
	},
	"vpc_vpc_delete_route_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("routeTableId", "Route table ID.", true)}
	},
	"vpc_vpc_create_route": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("routeTableId", "Route table ID.", true),
			stringOpt("destinationCidrBlock", "Destination IPv4 CIDR block.", false),
			stringOpt("destinationIpv6CidrBlock", "Destination IPv6 CIDR block.", false),
			stringOpt("gatewayId", "Internet gateway ID.", false),
			stringOpt("natGatewayId", "NAT gateway ID.", false),
			stringOpt("instanceId", "Instance ID target.", false),
		}
	},
	"vpc_vpc_delete_route": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("routeTableId", "Route table ID.", true),
			stringOpt("destinationCidrBlock", "Destination IPv4 CIDR block.", false),
			stringOpt("destinationIpv6CidrBlock", "Destination IPv6 CIDR block.", false),
		}
	},
	"vpc_vpc_associate_route_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("routeTableId", "Route table ID.", true),
			stringOpt("subnetId", "Subnet ID.", true),
		}
	},
	"vpc_vpc_disassociate_route_table": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("associationId", "Route table association ID.", true)}
	},
	"vpc_vpc_describe_internet_gateways": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("internetGatewayIds", "Internet gateway IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_internet_gateway": func() []mcplib.ToolOption {
		return nil
	},
	"vpc_vpc_delete_internet_gateway": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("internetGatewayId", "Internet gateway ID.", true)}
	},
	"vpc_vpc_attach_internet_gateway": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("internetGatewayId", "Internet gateway ID.", true),
			stringOpt("vpcId", "VPC ID.", true),
		}
	},
	"vpc_vpc_detach_internet_gateway": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("internetGatewayId", "Internet gateway ID.", true),
			stringOpt("vpcId", "VPC ID.", true),
		}
	},
	"vpc_vpc_describe_nat_gateways": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("natGatewayIds", "NAT gateway IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_nat_gateway": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("subnetId", "Subnet ID.", true),
			stringOpt("allocationId", "Elastic IP allocation ID.", false),
			stringOpt("connectivityType", "Connectivity type (public or private).", false),
			stringOpt("privateIpAddress", "Private IPv4 address.", false),
		}
	},
	"vpc_vpc_delete_nat_gateway": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("natGatewayId", "NAT gateway ID.", true)}
	},
	"vpc_vpc_describe_network_acls": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("networkAclIds", "Network ACL IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_network_acl": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("vpcId", "VPC ID.", true)}
	},
	"vpc_vpc_delete_network_acl": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("networkAclId", "Network ACL ID.", true)}
	},
	"vpc_vpc_create_network_acl_entry": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("networkAclId", "Network ACL ID.", true),
			numberOpt("ruleNumber", "Rule number.", true),
			stringOpt("protocol", "Protocol number or name.", true),
			stringOpt("ruleAction", "Rule action (allow or deny).", true),
			mcpBoolOpt("egress", "True for egress, false for ingress.", false),
			stringOpt("cidrBlock", "IPv4 CIDR block.", true),
			numberOpt("fromPort", "Start of port range.", false),
			numberOpt("toPort", "End of port range.", false),
		}
	},
	"vpc_vpc_delete_network_acl_entry": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("networkAclId", "Network ACL ID.", true),
			numberOpt("ruleNumber", "Rule number.", true),
			mcpBoolOpt("egress", "True for egress, false for ingress.", false),
		}
	},
	"vpc_vpc_describe_flow_logs": func() []mcplib.ToolOption {
		return append([]mcplib.ToolOption{mcpStringArrayOpt("flowLogIds", "Flow log IDs to describe.", false)}, vpcPageOptions()...)
	},
	"vpc_vpc_create_flow_logs": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpStringArrayOpt("resourceIds", "Resource IDs to monitor.", true),
			stringOpt("logGroupName", "CloudWatch log group name.", false),
			stringOpt("trafficType", "Traffic type (ACCEPT, REJECT, ALL).", true),
			stringOpt("deliverLogsPermissionArn", "IAM role ARN for log delivery.", false),
			stringOpt("logDestination", "Log destination ARN.", false),
			stringOpt("logDestinationType", "Log destination type.", false),
		}
	},
	"vpc_vpc_delete_flow_logs": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("flowLogId", "Single flow log ID to delete.", false),
			mcpStringArrayOpt("flowLogIds", "Flow log IDs to delete.", false),
		}
	},
	"vpc_vpc_describe_elastic_ips": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			mcpStringArrayOpt("allocationIds", "Elastic IP allocation IDs.", false),
			mcpStringArrayOpt("publicIps", "Elastic IP addresses.", false),
			arrayOpt("filters", "VPC filters.", false, vpcFilterSchema()),
		}
	},
	"vpc_vpc_allocate_elastic_ip": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("domain", "Domain (vpc or standard).", false),
			stringOpt("publicIpv4Pool", "Public IPv4 pool.", false),
		}
	},
	"vpc_vpc_release_elastic_ip": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("allocationId", "Elastic IP allocation ID.", false),
			stringOpt("publicIp", "Elastic IP address.", false),
		}
	},
}

// RegisterVPCTools registers all VPC tool definitions.
func RegisterVPCTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(vpcToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "vpc_") {
			continue
		}
		optsFn, ok := vpcToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range vpcToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("VPC MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
