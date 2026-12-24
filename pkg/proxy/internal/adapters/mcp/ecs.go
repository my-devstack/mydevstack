package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

// ecsTagItemSchema is the shared JSON schema for one ECS tag argument.
var ecsTagItemSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"key":   map[string]any{"type": "string"},
		"value": map[string]any{"type": "string"},
	},
	"required": []string{"key", "value"},
}

// ecsToolOptions holds the typed input schema for every ECS tool. Tool names
// match mcpservice.NamespacedToolName("ecs", operationId).
var ecsToolOptions = map[string]func() []mcplib.ToolOption{
	"ecs_list_clusters": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("nextToken", "Pagination token.", false),
			numberOpt("maxResults", "Maximum number of clusters to return.", false),
		}
	},
	"ecs_create_cluster": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterName", "ECS cluster name.", false),
			arrayOpt("tags", "Cluster tags.", false, ecsTagItemSchema),
		}
	},
	"ecs_describe_cluster": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterName", "ECS cluster name.", true),
		}
	},
	"ecs_delete_cluster": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("clusterName", "ECS cluster name.", true),
		}
	},
	"ecs_list_task_definitions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("familyPrefix", "Task definition family prefix.", false),
			stringOpt("nextToken", "Pagination token.", false),
			numberOpt("maxResults", "Maximum number of task definitions to return.", false),
			stringOpt("sort", "Sort order (ASC or DESC).", false),
			stringOpt("status", "Task definition status (ACTIVE, INACTIVE, DELETE_IN_PROGRESS).", false),
		}
	},
	"ecs_register_task_definition": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("family", "Task definition family.", true),
			arrayOpt("containerDefinitions", "Container definitions.", true, map[string]any{"type": "object"}),
			arrayOpt("volumes", "Task volumes.", false, map[string]any{"type": "object"}),
			stringOpt("cpu", "Task CPU units.", false),
			stringOpt("memory", "Task memory.", false),
			stringOpt("networkMode", "Network mode.", false),
			stringOpt("executionRoleArn", "Execution role ARN.", false),
			stringOpt("taskRoleArn", "Task role ARN.", false),
			arrayOpt("requiresCompatibilities", "Launch type compatibilities.", false, map[string]any{"type": "string"}),
			arrayOpt("tags", "Task definition tags.", false, ecsTagItemSchema),
		}
	},
	"ecs_describe_task_definition": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("taskDefinitionArn", "Task definition ARN.", true),
		}
	},
	"ecs_deregister_task_definition": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("taskDefinitionArn", "Task definition ARN.", true),
		}
	},
	"ecs_list_task_definition_families": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("familyPrefix", "Family prefix.", false),
			stringOpt("nextToken", "Pagination token.", false),
			numberOpt("maxResults", "Maximum number of families to return.", false),
			stringOpt("status", "Family status (ACTIVE, INACTIVE, ALL).", false),
		}
	},
	"ecs_list_tasks": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cluster", "ECS cluster name or ARN.", false),
			stringOpt("family", "Task definition family.", false),
			stringOpt("nextToken", "Pagination token.", false),
			numberOpt("maxResults", "Maximum number of tasks to return.", false),
			stringOpt("startedBy", "Filter by startedBy.", false),
			stringOpt("serviceName", "Filter by service name.", false),
			stringOpt("desiredStatus", "Filter by desired status.", false),
		}
	},
	"ecs_run_task": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cluster", "ECS cluster name or ARN.", false),
			stringOpt("taskDefinition", "Task definition name or ARN.", true),
			numberOpt("count", "Number of tasks to run.", false),
			stringOpt("launchType", "Launch type (FARGATE or EC2).", false),
			stringOpt("startedBy", "Started by identifier.", false),
			stringOpt("group", "Task group.", false),
			ecsBoolOpt("enableExecuteCommand", "Enable ECS Exec.", false),
			ecsObjectOpt("overrides", "Task overrides object.", false),
		}
	},
	"ecs_stop_task": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("task", "Task ARN.", true),
			stringOpt("cluster", "ECS cluster name or ARN.", false),
			stringOpt("reason", "Reason for stopping the task.", false),
		}
	},
	"ecs_describe_task": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("taskArn", "Task ARN.", true),
			stringOpt("cluster", "ECS cluster name or ARN.", false),
		}
	},
	"ecs_list_services": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cluster", "ECS cluster name or ARN.", false),
			stringOpt("nextToken", "Pagination token.", false),
			numberOpt("maxResults", "Maximum number of services to return.", false),
			stringOpt("launchType", "Launch type (FARGATE or EC2).", false),
			stringOpt("schedulingStrategy", "Scheduling strategy (REPLICA or DAEMON).", false),
		}
	},
	"ecs_create_service": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("cluster", "ECS cluster name or ARN.", false),
			stringOpt("serviceName", "ECS service name.", true),
			stringOpt("taskDefinition", "Task definition name or ARN.", false),
			numberOpt("desiredCount", "Desired task count.", false),
			stringOpt("role", "IAM role ARN for the service.", false),
			stringOpt("launchType", "Launch type (FARGATE or EC2).", false),
			ecsBoolOpt("enableExecuteCommand", "Enable ECS Exec.", false),
			arrayOpt("tags", "Service tags.", false, ecsTagItemSchema),
		}
	},
	"ecs_describe_service": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("service", "ECS service name or ARN.", true),
			stringOpt("cluster", "ECS cluster name or ARN.", false),
		}
	},
	"ecs_delete_service": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("service", "ECS service name or ARN.", true),
			stringOpt("cluster", "ECS cluster name or ARN.", false),
			ecsBoolOpt("force", "Force delete the service.", false),
		}
	},
}

// RegisterECSTools registers all ECS tool definitions with the MCP server.
// Registration fails if any ECS registry tool has no schema or any schema
// has no matching registry tool.
func RegisterECSTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(ecsToolOptions))
	var problems []string

	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "ecs_") {
			continue
		}
		optsFn, ok := ecsToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		tool := buildTool(spec, optsFn())
		if err := s.RegisterTool(tool); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range ecsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("ECS MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}

func ecsBoolOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithBoolean(name, opts...)
}

func ecsObjectOpt(name, description string, required bool) mcplib.ToolOption {
	opts := []mcplib.PropertyOption{mcplib.Description(description)}
	if required {
		opts = append(opts, mcplib.Required())
	}
	return mcplib.WithObject(name, opts...)
}
