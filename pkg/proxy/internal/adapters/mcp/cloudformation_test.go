package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	cftypes "github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type cfAdapterProxy struct {
	ports.ProxyService
	cf ports.CloudFormationPort
}

func (p *cfAdapterProxy) CloudFormation() ports.CloudFormationPort { return p.cf }

func newCFAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.CloudFormationPort) {
	t.Helper()
	cfPort := mockports.NewCloudFormationPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterCloudFormation(reg, &cfAdapterProxy{cf: cfPort}); err != nil {
		t.Fatalf("RegisterCloudFormation() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterCloudFormationTools(srv); err != nil {
		t.Fatalf("RegisterCloudFormationTools() error = %v", err)
	}
	return srv, cfPort
}

func cfInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func decodeCFPayload(t *testing.T, res *mcplib.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", resultText(res))
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return payload
}

func cfNestedItemSchema(t *testing.T, tool mcplib.Tool, prop string) map[string]any {
	t.Helper()
	propSchema, ok := tool.InputSchema.Properties[prop].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q schema = %T, want map", tool.Name, prop, tool.InputSchema.Properties[prop])
	}
	items, ok := propSchema["items"].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q items = %T, want map", tool.Name, prop, propSchema["items"])
	}
	return items
}

func cfAssertNestedRequired(t *testing.T, tool mcplib.Tool, prop string, want ...string) {
	t.Helper()
	items := cfNestedItemSchema(t, tool, prop)
	req, _ := items["required"].([]string)
	reqSet := make(map[string]bool, len(req))
	for _, r := range req {
		reqSet[r] = true
	}
	for _, w := range want {
		if !reqSet[w] {
			t.Errorf("%s property %q item required = %v, want %q", tool.Name, prop, req, w)
		}
	}
	props, ok := items["properties"].(map[string]any)
	if !ok {
		t.Errorf("%s property %q item properties = %T, want map", tool.Name, prop, items["properties"])
		return
	}
	for _, w := range want {
		if _, ok := props[w]; !ok {
			t.Errorf("%s property %q item missing property %q", tool.Name, prop, w)
		}
	}
}

func TestRegisterCloudFormationTools_Coverage(t *testing.T) {
	srv, _ := newCFAdapterServer(t, false)

	want := []string{
		"cloudformation_create_stack",
		"cloudformation_delete_stack",
		"cloudformation_describe_stacks",
		"cloudformation_get_template",
		"cloudformation_list_stack_resources",
		"cloudformation_list_stacks",
	}
	got := srv.ToolNames()
	if len(got) != len(want) {
		t.Fatalf("registered tools = %d (%v), want %d", len(got), got, len(want))
	}
	seen := make(map[string]bool, len(got))
	for _, name := range got {
		if seen[name] {
			t.Errorf("duplicate tool name %q", name)
		}
		seen[name] = true
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing tool %q", name)
		}
	}

	readOnly := map[string]bool{
		"cloudformation_list_stacks":          true,
		"cloudformation_describe_stacks":      true,
		"cloudformation_get_template":         true,
		"cloudformation_list_stack_resources": true,
		"cloudformation_create_stack":         false,
		"cloudformation_delete_stack":         false,
	}
	destructive := map[string]bool{
		"cloudformation_delete_stack": true,
	}

	byName := make(map[string]mcplib.Tool, len(got))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
		if tool.Description == "" {
			t.Errorf("tool %s missing description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("tool %s input schema type = %q, want object", tool.Name, tool.InputSchema.Type)
		}
		wantRO := readOnly[tool.Name]
		if tool.Annotations.ReadOnlyHint == nil || *tool.Annotations.ReadOnlyHint != wantRO {
			t.Errorf("tool %s ReadOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, wantRO)
		}
		wantDest := destructive[tool.Name]
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != wantDest {
			t.Errorf("tool %s DestructiveHint = %v, want %v", tool.Name, tool.Annotations.DestructiveHint, wantDest)
		}
	}

	assertRequired(t, byName["cloudformation_create_stack"], "stackName")
	assertRequired(t, byName["cloudformation_describe_stacks"], "stackName")
	assertRequired(t, byName["cloudformation_delete_stack"], "stackName")
	assertRequired(t, byName["cloudformation_get_template"], "stackName")
	assertRequired(t, byName["cloudformation_list_stack_resources"], "stackName")
	if len(byName["cloudformation_list_stacks"].InputSchema.Required) != 0 {
		t.Errorf("cloudformation_list_stacks required = %v, want none", byName["cloudformation_list_stacks"].InputSchema.Required)
	}
	for _, p := range []string{"nextToken", "stackStatusFilter"} {
		if !hasProperty(byName["cloudformation_list_stacks"], p) {
			t.Errorf("cloudformation_list_stacks missing property %q", p)
		}
	}
	for _, p := range []string{
		"templateBody", "templateUrl", "parameters", "capabilities", "resourceTypes",
		"roleArn", "onFailure", "stackPolicyBody", "stackPolicyUrl", "tags",
		"clientRequestToken", "enableTerminationProtection", "notificationArns", "timeoutInMinutes",
	} {
		if !hasProperty(byName["cloudformation_create_stack"], p) {
			t.Errorf("cloudformation_create_stack missing property %q", p)
		}
	}
	for _, p := range []string{"stackName", "nextToken"} {
		if !hasProperty(byName["cloudformation_list_stack_resources"], p) {
			t.Errorf("cloudformation_list_stack_resources missing property %q", p)
		}
	}

	createStack := byName["cloudformation_create_stack"]
	cfAssertNestedRequired(t, createStack, "parameters", "parameterKey")
	cfAssertNestedRequired(t, createStack, "tags", "key", "value")

	if schema, ok := createStack.InputSchema.Properties["enableTerminationProtection"].(map[string]any); !ok || schema["type"] != "boolean" {
		t.Errorf("enableTerminationProtection schema = %v, want boolean", createStack.InputSchema.Properties["enableTerminationProtection"])
	}
	if schema, ok := createStack.InputSchema.Properties["timeoutInMinutes"].(map[string]any); !ok || schema["type"] != "number" {
		t.Errorf("timeoutInMinutes schema = %v, want number", createStack.InputSchema.Properties["timeoutInMinutes"])
	}
	if items := cfNestedItemSchema(t, byName["cloudformation_list_stacks"], "stackStatusFilter"); items["type"] != "string" {
		t.Errorf("stackStatusFilter item schema = %v, want string", items)
	}
}

func TestServer_InvokeCloudFormation(t *testing.T) {
	t.Run("list stacks delegates pagination and status filter", func(t *testing.T) {
		srv, cfPort := newCFAdapterServer(t, false)
		cfPort.EXPECT().ListStacks(mock.Anything, mock.MatchedBy(func(in *cloudformation.ListStacksInput) bool {
			if aws.ToString(in.NextToken) != "tok-1" || len(in.StackStatusFilter) != 2 {
				return false
			}
			return in.StackStatusFilter[0] == cftypes.StackStatusCreateComplete &&
				in.StackStatusFilter[1] == cftypes.StackStatusRollbackComplete
		})).Return(&cloudformation.ListStacksOutput{
			StackSummaries: []cftypes.StackSummary{
				{StackName: aws.String("alpha"), StackStatus: cftypes.StackStatusCreateComplete},
			},
			NextToken: aws.String("next"),
		}, nil)
		payload := decodeCFPayload(t, cfInvoke(t, srv, "cloudformation_list_stacks", map[string]any{
			"nextToken":         "tok-1",
			"stackStatusFilter": []string{"CREATE_COMPLETE", "ROLLBACK_COMPLETE"},
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
		summaries, ok := payload["StackSummaries"].([]any)
		if !ok || len(summaries) != 1 {
			t.Errorf("StackSummaries = %v", payload["StackSummaries"])
		}
	})

	t.Run("create stack delegates fields", func(t *testing.T) {
		srv, cfPort := newCFAdapterServer(t, false)
		cfPort.EXPECT().CreateStack(mock.Anything, mock.MatchedBy(func(in *cloudformation.CreateStackInput) bool {
			return aws.ToString(in.StackName) == "alpha" &&
				aws.ToString(in.TemplateBody) == "{}" &&
				len(in.Parameters) == 1 &&
				aws.ToString(in.Parameters[0].ParameterKey) == "Key" &&
				aws.ToString(in.Parameters[0].ParameterValue) == "Val" &&
				len(in.Capabilities) == 1 &&
				in.Capabilities[0] == cftypes.CapabilityCapabilityIam &&
				len(in.Tags) == 1 &&
				aws.ToString(in.Tags[0].Key) == "env" &&
				in.OnFailure == cftypes.OnFailureRollback &&
				aws.ToBool(in.EnableTerminationProtection) &&
				aws.ToInt32(in.TimeoutInMinutes) == 15
		})).Return(&cloudformation.CreateStackOutput{StackId: aws.String("arn:stack:alpha")}, nil)
		payload := decodeCFPayload(t, cfInvoke(t, srv, "cloudformation_create_stack", map[string]any{
			"stackName":                   "alpha",
			"templateBody":                "{}",
			"parameters":                  []any{map[string]any{"parameterKey": "Key", "parameterValue": "Val"}},
			"capabilities":                []string{"CAPABILITY_IAM"},
			"tags":                        []any{map[string]any{"key": "env", "value": "dev"}},
			"onFailure":                   "ROLLBACK",
			"enableTerminationProtection": true,
			"timeoutInMinutes":            15,
		}))
		if payload["StackId"] != "arn:stack:alpha" {
			t.Errorf("StackId = %v", payload["StackId"])
		}
	})

	t.Run("describe stacks delegates stackName", func(t *testing.T) {
		srv, cfPort := newCFAdapterServer(t, false)
		cfPort.EXPECT().DescribeStacks(mock.Anything, mock.MatchedBy(func(in *cloudformation.DescribeStacksInput) bool {
			return aws.ToString(in.StackName) == "alpha"
		})).Return(&cloudformation.DescribeStacksOutput{
			Stacks: []cftypes.Stack{{StackName: aws.String("alpha"), StackStatus: cftypes.StackStatusCreateComplete}},
		}, nil)
		payload := decodeCFPayload(t, cfInvoke(t, srv, "cloudformation_describe_stacks", map[string]any{"stackName": "alpha"}))
		stacks, ok := payload["Stacks"].([]any)
		if !ok || len(stacks) != 1 {
			t.Errorf("Stacks = %v", payload["Stacks"])
		}
	})

	t.Run("get template delegates stackName", func(t *testing.T) {
		srv, cfPort := newCFAdapterServer(t, false)
		cfPort.EXPECT().GetTemplate(mock.Anything, mock.MatchedBy(func(in *cloudformation.GetTemplateInput) bool {
			return aws.ToString(in.StackName) == "alpha"
		})).Return(&cloudformation.GetTemplateOutput{TemplateBody: aws.String("{}")}, nil)
		payload := decodeCFPayload(t, cfInvoke(t, srv, "cloudformation_get_template", map[string]any{"stackName": "alpha"}))
		if payload["TemplateBody"] != "{}" {
			t.Errorf("TemplateBody = %v", payload["TemplateBody"])
		}
	})

	t.Run("list stack resources delegates stackName and nextToken", func(t *testing.T) {
		srv, cfPort := newCFAdapterServer(t, false)
		cfPort.EXPECT().ListStackResources(mock.Anything, mock.MatchedBy(func(in *cloudformation.ListStackResourcesInput) bool {
			return aws.ToString(in.StackName) == "alpha" && aws.ToString(in.NextToken) == "tok"
		})).Return(&cloudformation.ListStackResourcesOutput{
			StackResourceSummaries: []cftypes.StackResourceSummary{
				{LogicalResourceId: aws.String("Bucket"), ResourceType: aws.String("AWS::S3::Bucket")},
			},
			NextToken: aws.String("next"),
		}, nil)
		payload := decodeCFPayload(t, cfInvoke(t, srv, "cloudformation_list_stack_resources", map[string]any{
			"stackName": "alpha", "nextToken": "tok",
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
		resources, ok := payload["StackResourceSummaries"].([]any)
		if !ok || len(resources) != 1 {
			t.Errorf("StackResourceSummaries = %v", payload["StackResourceSummaries"])
		}
	})

	t.Run("delete stack delegates stackName", func(t *testing.T) {
		srv, cfPort := newCFAdapterServer(t, false)
		cfPort.EXPECT().DeleteStack(mock.Anything, mock.MatchedBy(func(in *cloudformation.DeleteStackInput) bool {
			return aws.ToString(in.StackName) == "alpha"
		})).Return(&cloudformation.DeleteStackOutput{}, nil)
		decodeCFPayload(t, cfInvoke(t, srv, "cloudformation_delete_stack", map[string]any{"stackName": "alpha"}))
	})
}

func TestServer_InvokeCloudFormationValidation(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{
			name: "create requires stackName",
			tool: "cloudformation_create_stack",
			args: map[string]any{},
			want: `tool "cloudformation_create_stack": invalid arguments: stackName is required`,
		},
		{
			name: "create requires templateBody or templateUrl",
			tool: "cloudformation_create_stack",
			args: map[string]any{"stackName": "alpha"},
			want: `tool "cloudformation_create_stack": invalid arguments: templateBody or templateUrl is required`,
		},
		{
			name: "describe requires stackName",
			tool: "cloudformation_describe_stacks",
			args: map[string]any{},
			want: `tool "cloudformation_describe_stacks": invalid arguments: stackName is required`,
		},
		{
			name: "delete requires stackName",
			tool: "cloudformation_delete_stack",
			args: map[string]any{},
			want: `tool "cloudformation_delete_stack": invalid arguments: stackName is required`,
		},
		{
			name: "get template requires stackName",
			tool: "cloudformation_get_template",
			args: map[string]any{},
			want: `tool "cloudformation_get_template": invalid arguments: stackName is required`,
		},
		{
			name: "list stack resources requires stackName",
			tool: "cloudformation_list_stack_resources",
			args: map[string]any{},
			want: `tool "cloudformation_list_stack_resources": invalid arguments: stackName is required`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newCFAdapterServer(t, false)
			res := cfInvoke(t, srv, tc.tool, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeCloudFormationReadOnly(t *testing.T) {
	srv, cfPort := newCFAdapterServer(t, true)

	for _, name := range []string{"cloudformation_create_stack", "cloudformation_delete_stack"} {
		res := cfInvoke(t, srv, name, map[string]any{"stackName": "alpha", "templateBody": "{}"})
		if !res.IsError {
			t.Fatalf("%s expected read-only error", name)
		}
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		if got := resultText(res); got != want {
			t.Errorf("%s error text = %q, want %q", name, got, want)
		}
	}

	cfPort.EXPECT().ListStacks(mock.Anything, mock.Anything).Return(&cloudformation.ListStacksOutput{}, nil)
	if res := cfInvoke(t, srv, "cloudformation_list_stacks", map[string]any{}); res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
