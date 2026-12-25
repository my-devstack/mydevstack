package mcp

import (
	"fmt"
	"sort"
	"strings"

	mcplib "github.com/mark3labs/mcp-go/mcp"
)

var stepFunctionsToolOptions = map[string]func() []mcplib.ToolOption{
	"stepfunctions_list_state_machines": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			numberOpt("maxResults", "Maximum number of state machines to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"stepfunctions_create_state_machine": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("name", "State machine name.", true),
			stringOpt("definition", "Amazon States Language definition JSON.", true),
			stringOpt("roleArn", "IAM role ARN for execution.", true),
			stringOpt("type", "State machine type (STANDARD or EXPRESS).", false),
			mcpBoolOpt("publish", "Publish a version of the state machine.", false),
			stringOpt("versionDescription", "Version description.", false),
		}
	},
	"stepfunctions_describe_state_machine": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("stateMachineArn", "State machine ARN.", true)}
	},
	"stepfunctions_update_state_machine": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stateMachineArn", "State machine ARN.", true),
			stringOpt("definition", "Amazon States Language definition JSON.", false),
			stringOpt("roleArn", "IAM role ARN for execution.", false),
			mcpBoolOpt("publish", "Publish a version of the state machine.", false),
			stringOpt("versionDescription", "Version description.", false),
		}
	},
	"stepfunctions_delete_state_machine": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("stateMachineArn", "State machine ARN.", true)}
	},
	"stepfunctions_start_execution": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stateMachineArn", "State machine ARN.", true),
			stringOpt("name", "Execution name.", false),
			stringOpt("input", "Execution input JSON string.", false),
			stringOpt("traceHeader", "X-Ray trace header.", false),
		}
	},
	"stepfunctions_list_executions": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("stateMachineArn", "State machine ARN.", true),
			stringOpt("statusFilter", "Execution status filter.", false),
			numberOpt("maxResults", "Maximum number of executions to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
		}
	},
	"stepfunctions_describe_execution": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{stringOpt("executionArn", "Execution ARN.", true)}
	},
	"stepfunctions_get_execution_history": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("executionArn", "Execution ARN.", true),
			numberOpt("maxResults", "Maximum number of history events to return.", false),
			stringOpt("nextToken", "Pagination token.", false),
			mcpBoolOpt("reverseOrder", "Return events in reverse chronological order.", false),
			mcpBoolOpt("includeExecutionData", "Include execution data in events.", false),
		}
	},
	"stepfunctions_stop_execution": func() []mcplib.ToolOption {
		return []mcplib.ToolOption{
			stringOpt("executionArn", "Execution ARN.", true),
			stringOpt("cause", "Reason for stopping the execution.", false),
			stringOpt("error", "Error code.", false),
		}
	},
}

// RegisterStepFunctionsTools registers all Step Functions tool definitions.
func RegisterStepFunctionsTools(s *Server) error {
	specs := s.Registry().Tools()
	used := make(map[string]bool, len(stepFunctionsToolOptions))
	var problems []string
	for _, spec := range specs {
		if !strings.HasPrefix(spec.Name, "stepfunctions_") {
			continue
		}
		optsFn, ok := stepFunctionsToolOptions[spec.Name]
		if !ok {
			problems = append(problems, "missing schema for "+spec.Name)
			continue
		}
		if err := s.RegisterTool(buildTool(spec, optsFn())); err != nil {
			return err
		}
		used[spec.Name] = true
	}
	for name := range stepFunctionsToolOptions {
		if !used[name] {
			problems = append(problems, "schema without registry tool: "+name)
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("step functions MCP adapter registration failed: %s", strings.Join(problems, "; "))
	}
	return nil
}
