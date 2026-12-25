package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func ec2FilterSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":   map[string]any{"type": "string"},
			"values": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"required": []string{"name"},
	}
}

var ec2ToolOptions = map[string]func() []mcplib.ToolOption{
	"ec2_describe_instances": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			arrayOpt("filters", "EC2 filters.", false, ec2FilterSchema()),
			mcpStringArrayOpt("instanceIds", "Instance IDs to describe.", false),
			numberOpt("maxResults", "Maximum number of instances to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"ec2_run_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("imageId", "AMI image ID.", true),
			stringOpt("instanceType", "EC2 instance type (for example t2.micro).", true),
			stringOpt("keyName", "Key pair name.", false),
			mcpStringArrayOpt("securityGroupIds", "Security group IDs.", false),
			stringOpt("subnetId", "Subnet ID.", false),
			stringOpt("userData", "User data script.", false),
			numberOpt("minCount", "Minimum number of instances.", false),
			numberOpt("maxCount", "Maximum number of instances.", false),
		}
	},
	"ec2_describe_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("instanceId", "EC2 instance ID.", true)}
	},
	"ec2_terminate_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("instanceId", "EC2 instance ID.", true)}
	},
	"ec2_start_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("instanceId", "EC2 instance ID.", true)}
	},
	"ec2_stop_instance": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("instanceId", "EC2 instance ID.", true),
			mcpBoolOpt("force", "Force stop the instance.", false),
		}
	},
	"ec2_describe_key_pairs": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			arrayOpt("filters", "EC2 filters.", false, ec2FilterSchema()),
			mcpStringArrayOpt("keyNames", "Key pair names to describe.", false),
		}
	},
	"ec2_create_key_pair": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("keyName", "Key pair name.", true)}
	},
	"ec2_import_key_pair": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("keyName", "Key pair name.", true),
			stringOpt("publicKeyMaterial", "Base64-encoded SSH public key material.", true),
		}
	},
	"ec2_delete_key_pair": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("keyName", "Key pair name.", true)}
	},
	"ec2_describe_security_groups": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			arrayOpt("filters", "EC2 filters.", false, ec2FilterSchema()),
			mcpStringArrayOpt("groupIds", "Security group IDs.", false),
			mcpStringArrayOpt("groupNames", "Security group names.", false),
			numberOpt("maxResults", "Maximum number of security groups to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"ec2_create_security_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("groupName", "Security group name.", true),
			stringOpt("description", "Security group description.", true),
			stringOpt("vpcId", "VPC ID.", false),
		}
	},
	"ec2_delete_security_group": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("groupId", "Security group ID.", true)}
	},
	"ec2_authorize_security_group_ingress": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("groupId", "Security group ID.", true),
			stringOpt("ipProtocol", "IP protocol (for example tcp).", true),
			numberOpt("fromPort", "Start of port range.", false),
			numberOpt("toPort", "End of port range.", false),
			stringOpt("cidrIp", "Source CIDR IP range.", false),
		}
	},
}

// RegisterEC2Tools registers all EC2 tool definitions.
func RegisterEC2Tools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(ec2ToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "ec2_") {
			continue
		}
		optsFn, ok := ec2ToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range ec2ToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("EC2 MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
