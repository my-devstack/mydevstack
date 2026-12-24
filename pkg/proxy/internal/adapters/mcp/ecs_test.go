package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type ecsAdapterProxy struct {
	ports.ProxyService
	ecs ports.ECSPort
}

func (p *ecsAdapterProxy) ECS() ports.ECSPort { return p.ecs }

func newECSAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.ECSPort) {
	t.Helper()
	ecsPort := mockports.NewECSPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterECS(reg, &ecsAdapterProxy{ecs: ecsPort}); err != nil {
		t.Fatalf("RegisterECS() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterECSTools(srv); err != nil {
		t.Fatalf("RegisterECSTools() error = %v", err)
	}
	return srv, ecsPort
}

func ecsInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func decodeECSPayload(t *testing.T, res *mcplib.CallToolResult) map[string]any {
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

func ecsNestedItemSchema(t *testing.T, tool mcplib.Tool, prop string) map[string]any {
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

func ecsAssertNestedRequired(t *testing.T, tool mcplib.Tool, prop string, want ...string) {
	t.Helper()
	items := ecsNestedItemSchema(t, tool, prop)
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

func TestRegisterECSTools_Coverage(t *testing.T) {
	srv, _ := newECSAdapterServer(t, false)

	want := []string{
		"ecs_create_cluster",
		"ecs_create_service",
		"ecs_delete_cluster",
		"ecs_delete_service",
		"ecs_deregister_task_definition",
		"ecs_describe_cluster",
		"ecs_describe_service",
		"ecs_describe_task",
		"ecs_describe_task_definition",
		"ecs_list_clusters",
		"ecs_list_services",
		"ecs_list_task_definition_families",
		"ecs_list_task_definitions",
		"ecs_list_tasks",
		"ecs_register_task_definition",
		"ecs_run_task",
		"ecs_stop_task",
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
		"ecs_list_clusters":                 true,
		"ecs_describe_cluster":              true,
		"ecs_list_task_definitions":         true,
		"ecs_describe_task_definition":      true,
		"ecs_list_task_definition_families": true,
		"ecs_list_tasks":                    true,
		"ecs_describe_task":                 true,
		"ecs_list_services":                 true,
		"ecs_describe_service":              true,
		"ecs_create_cluster":                false,
		"ecs_delete_cluster":                false,
		"ecs_register_task_definition":      false,
		"ecs_deregister_task_definition":    false,
		"ecs_run_task":                      false,
		"ecs_stop_task":                     false,
		"ecs_create_service":                false,
		"ecs_delete_service":                false,
	}
	destructive := map[string]bool{
		"ecs_delete_cluster":             true,
		"ecs_deregister_task_definition": true,
		"ecs_stop_task":                  true,
		"ecs_delete_service":             true,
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

	assertRequired(t, byName["ecs_describe_cluster"], "clusterName")
	assertRequired(t, byName["ecs_delete_cluster"], "clusterName")
	assertRequired(t, byName["ecs_register_task_definition"], "family", "containerDefinitions")
	assertRequired(t, byName["ecs_describe_task_definition"], "taskDefinitionArn")
	assertRequired(t, byName["ecs_deregister_task_definition"], "taskDefinitionArn")
	assertRequired(t, byName["ecs_run_task"], "taskDefinition")
	assertRequired(t, byName["ecs_stop_task"], "task")
	assertRequired(t, byName["ecs_describe_task"], "taskArn")
	assertRequired(t, byName["ecs_create_service"], "serviceName")
	assertRequired(t, byName["ecs_describe_service"], "service")
	assertRequired(t, byName["ecs_delete_service"], "service")

	for _, name := range []string{
		"ecs_list_clusters", "ecs_create_cluster", "ecs_list_task_definitions",
		"ecs_list_task_definition_families", "ecs_list_tasks", "ecs_list_services",
	} {
		if len(byName[name].InputSchema.Required) != 0 {
			t.Errorf("%s required = %v, want none", name, byName[name].InputSchema.Required)
		}
	}
	for _, p := range []string{"nextToken", "maxResults"} {
		if !hasProperty(byName["ecs_list_clusters"], p) {
			t.Errorf("ecs_list_clusters missing property %q", p)
		}
	}
	for _, p := range []string{"clusterName", "tags"} {
		if !hasProperty(byName["ecs_create_cluster"], p) {
			t.Errorf("ecs_create_cluster missing property %q", p)
		}
	}
	for _, p := range []string{"familyPrefix", "nextToken", "maxResults", "sort", "status"} {
		if !hasProperty(byName["ecs_list_task_definitions"], p) {
			t.Errorf("ecs_list_task_definitions missing property %q", p)
		}
	}
	for _, p := range []string{"volumes", "cpu", "memory", "networkMode", "executionRoleArn", "taskRoleArn", "requiresCompatibilities", "tags"} {
		if !hasProperty(byName["ecs_register_task_definition"], p) {
			t.Errorf("ecs_register_task_definition missing property %q", p)
		}
	}
	for _, p := range []string{"familyPrefix", "nextToken", "maxResults", "status"} {
		if !hasProperty(byName["ecs_list_task_definition_families"], p) {
			t.Errorf("ecs_list_task_definition_families missing property %q", p)
		}
	}
	for _, p := range []string{"cluster", "family", "nextToken", "maxResults", "startedBy", "serviceName", "desiredStatus"} {
		if !hasProperty(byName["ecs_list_tasks"], p) {
			t.Errorf("ecs_list_tasks missing property %q", p)
		}
	}
	for _, p := range []string{"cluster", "count", "launchType", "startedBy", "group", "enableExecuteCommand", "overrides"} {
		if !hasProperty(byName["ecs_run_task"], p) {
			t.Errorf("ecs_run_task missing property %q", p)
		}
	}
	for _, p := range []string{"cluster", "reason"} {
		if !hasProperty(byName["ecs_stop_task"], p) {
			t.Errorf("ecs_stop_task missing property %q", p)
		}
	}
	if !hasProperty(byName["ecs_describe_task"], "cluster") {
		t.Error("ecs_describe_task missing property cluster")
	}
	for _, p := range []string{"cluster", "nextToken", "maxResults", "launchType", "schedulingStrategy"} {
		if !hasProperty(byName["ecs_list_services"], p) {
			t.Errorf("ecs_list_services missing property %q", p)
		}
	}
	for _, p := range []string{"cluster", "taskDefinition", "desiredCount", "role", "launchType", "enableExecuteCommand", "tags"} {
		if !hasProperty(byName["ecs_create_service"], p) {
			t.Errorf("ecs_create_service missing property %q", p)
		}
	}
	if !hasProperty(byName["ecs_describe_service"], "cluster") {
		t.Error("ecs_describe_service missing property cluster")
	}
	for _, p := range []string{"cluster", "force"} {
		if !hasProperty(byName["ecs_delete_service"], p) {
			t.Errorf("ecs_delete_service missing property %q", p)
		}
	}

	ecsAssertNestedRequired(t, byName["ecs_create_cluster"], "tags", "key", "value")
	ecsAssertNestedRequired(t, byName["ecs_register_task_definition"], "tags", "key", "value")
	ecsAssertNestedRequired(t, byName["ecs_create_service"], "tags", "key", "value")
	cdSchema, ok := byName["ecs_register_task_definition"].InputSchema.Properties["containerDefinitions"].(map[string]any)
	if !ok || cdSchema["type"] != "array" {
		t.Errorf("containerDefinitions schema = %v, want array", byName["ecs_register_task_definition"].InputSchema.Properties["containerDefinitions"])
	}
}

func TestServer_InvokeECS(t *testing.T) {
	t.Run("list clusters delegates pagination", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().ListClusters(mock.Anything, mock.MatchedBy(func(in *ecs.ListClustersInput) bool {
			return aws.ToString(in.NextToken) == "tok-1" && aws.ToInt32(in.MaxResults) == 25
		})).Return(&ecs.ListClustersOutput{
			ClusterArns: []string{"arn:cluster:alpha"},
			NextToken:   aws.String("tok-2"),
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_list_clusters", map[string]any{
			"nextToken": "tok-1", "maxResults": 25,
		}))
		if payload["NextToken"] != "tok-2" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
		arns, ok := payload["ClusterArns"].([]any)
		if !ok || len(arns) != 1 {
			t.Errorf("ClusterArns = %v", payload["ClusterArns"])
		}
	})

	t.Run("create cluster delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().CreateCluster(mock.Anything, mock.MatchedBy(func(in *ecs.CreateClusterInput) bool {
			return aws.ToString(in.ClusterName) == "alpha" &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env" && aws.ToString(in.Tags[0].Value) == "dev"
		})).Return(&ecs.CreateClusterOutput{
			Cluster: &ecstypes.Cluster{ClusterName: aws.String("alpha")},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_create_cluster", map[string]any{
			"clusterName": "alpha",
			"tags":        []any{map[string]any{"key": "env", "value": "dev"}},
		}))
		if _, ok := payload["Cluster"].(map[string]any); !ok {
			t.Errorf("Cluster = %v", payload["Cluster"])
		}
	})

	t.Run("describe cluster delegates name", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DescribeClusters(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeClustersInput) bool {
			return len(in.Clusters) == 1 && in.Clusters[0] == "alpha"
		})).Return(&ecs.DescribeClustersOutput{
			Clusters: []ecstypes.Cluster{{ClusterName: aws.String("alpha")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_describe_cluster", map[string]any{"clusterName": "alpha"}))
		clusters, ok := payload["Clusters"].([]any)
		if !ok || len(clusters) != 1 {
			t.Errorf("Clusters = %v", payload["Clusters"])
		}
		failures, ok := payload["Failures"].([]any)
		if !ok || len(failures) != 1 {
			t.Errorf("Failures = %v", payload["Failures"])
		}
	})

	t.Run("delete cluster delegates name", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DeleteCluster(mock.Anything, mock.MatchedBy(func(in *ecs.DeleteClusterInput) bool {
			return aws.ToString(in.Cluster) == "alpha"
		})).Return(&ecs.DeleteClusterOutput{
			Cluster: &ecstypes.Cluster{ClusterName: aws.String("alpha")},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_delete_cluster", map[string]any{"clusterName": "alpha"}))
		if _, ok := payload["Cluster"].(map[string]any); !ok {
			t.Errorf("Cluster = %v", payload["Cluster"])
		}
	})

	t.Run("list task definitions delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().ListTaskDefinitions(mock.Anything, mock.MatchedBy(func(in *ecs.ListTaskDefinitionsInput) bool {
			return aws.ToString(in.FamilyPrefix) == "web" &&
				aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 10 &&
				in.Sort == ecstypes.SortOrderAsc &&
				in.Status == ecstypes.TaskDefinitionStatusActive
		})).Return(&ecs.ListTaskDefinitionsOutput{
			TaskDefinitionArns: []string{"arn:taskdef:web:1"},
			NextToken:          aws.String("tok-2"),
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_list_task_definitions", map[string]any{
			"familyPrefix": "web", "nextToken": "tok-1", "maxResults": 10, "sort": "ASC", "status": "ACTIVE",
		}))
		if payload["NextToken"] != "tok-2" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("register task definition delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().RegisterTaskDefinition(mock.Anything, mock.MatchedBy(func(in *ecs.RegisterTaskDefinitionInput) bool {
			if aws.ToString(in.Family) != "web" || aws.ToString(in.Cpu) != "256" ||
				aws.ToString(in.Memory) != "512" || in.NetworkMode != ecstypes.NetworkModeAwsvpc ||
				aws.ToString(in.ExecutionRoleArn) != "arn:role:exec" || aws.ToString(in.TaskRoleArn) != "arn:role:task" {
				return false
			}
			if len(in.ContainerDefinitions) != 1 {
				return false
			}
			cd := in.ContainerDefinitions[0]
			return aws.ToString(cd.Name) == "app" &&
				aws.ToString(cd.Image) == "nginx:latest" &&
				len(in.Volumes) == 1 && aws.ToString(in.Volumes[0].Name) == "data" &&
				len(in.RequiresCompatibilities) == 1 && in.RequiresCompatibilities[0] == ecstypes.CompatibilityFargate &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
		})).Return(&ecs.RegisterTaskDefinitionOutput{
			TaskDefinition: &ecstypes.TaskDefinition{Family: aws.String("web"), Revision: 1},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_register_task_definition", map[string]any{
			"family":                  "web",
			"containerDefinitions":    []any{map[string]any{"name": "app", "image": "nginx:latest"}},
			"volumes":                 []any{map[string]any{"name": "data"}},
			"cpu":                     "256",
			"memory":                  "512",
			"networkMode":             "awsvpc",
			"executionRoleArn":        "arn:role:exec",
			"taskRoleArn":             "arn:role:task",
			"requiresCompatibilities": []string{"FARGATE"},
			"tags":                    []any{map[string]any{"key": "env", "value": "dev"}},
		}))
		if _, ok := payload["TaskDefinition"].(map[string]any); !ok {
			t.Errorf("TaskDefinition = %v", payload["TaskDefinition"])
		}
	})

	t.Run("describe task definition delegates arn", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DescribeTaskDefinition(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeTaskDefinitionInput) bool {
			return aws.ToString(in.TaskDefinition) == "arn:taskdef:web:1"
		})).Return(&ecs.DescribeTaskDefinitionOutput{
			TaskDefinition: &ecstypes.TaskDefinition{Family: aws.String("web"), Revision: 1},
			Tags:           []ecstypes.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_describe_task_definition", map[string]any{
			"taskDefinitionArn": "arn:taskdef:web:1",
		}))
		if _, ok := payload["TaskDefinition"].(map[string]any); !ok {
			t.Errorf("TaskDefinition = %v", payload["TaskDefinition"])
		}
		if tags, ok := payload["Tags"].([]any); !ok || len(tags) != 1 {
			t.Errorf("Tags = %v", payload["Tags"])
		}
	})

	t.Run("deregister task definition delegates arn", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DeregisterTaskDefinition(mock.Anything, mock.MatchedBy(func(in *ecs.DeregisterTaskDefinitionInput) bool {
			return aws.ToString(in.TaskDefinition) == "arn:taskdef:web:1"
		})).Return(&ecs.DeregisterTaskDefinitionOutput{
			TaskDefinition: &ecstypes.TaskDefinition{Family: aws.String("web")},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_deregister_task_definition", map[string]any{
			"taskDefinitionArn": "arn:taskdef:web:1",
		}))
		if _, ok := payload["TaskDefinition"].(map[string]any); !ok {
			t.Errorf("TaskDefinition = %v", payload["TaskDefinition"])
		}
	})

	t.Run("list task definition families delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().ListTaskDefinitionFamilies(mock.Anything, mock.MatchedBy(func(in *ecs.ListTaskDefinitionFamiliesInput) bool {
			return aws.ToString(in.FamilyPrefix) == "web" &&
				aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 5 &&
				in.Status == ecstypes.TaskDefinitionFamilyStatusActive
		})).Return(&ecs.ListTaskDefinitionFamiliesOutput{
			Families:  []string{"web"},
			NextToken: aws.String("tok-2"),
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_list_task_definition_families", map[string]any{
			"familyPrefix": "web", "nextToken": "tok-1", "maxResults": 5, "status": "ACTIVE",
		}))
		if payload["NextToken"] != "tok-2" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("list tasks delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().ListTasks(mock.Anything, mock.MatchedBy(func(in *ecs.ListTasksInput) bool {
			return aws.ToString(in.Cluster) == "alpha" &&
				aws.ToString(in.Family) == "web" &&
				aws.ToString(in.ServiceName) == "svc" &&
				aws.ToString(in.StartedBy) == "user" &&
				aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 10 &&
				in.DesiredStatus == ecstypes.DesiredStatusRunning
		})).Return(&ecs.ListTasksOutput{
			TaskArns:  []string{"arn:task:1"},
			NextToken: aws.String("tok-2"),
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_list_tasks", map[string]any{
			"cluster": "alpha", "family": "web", "serviceName": "svc", "startedBy": "user",
			"nextToken": "tok-1", "maxResults": 10, "desiredStatus": "RUNNING",
		}))
		if payload["NextToken"] != "tok-2" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("run task delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().RunTask(mock.Anything, mock.MatchedBy(func(in *ecs.RunTaskInput) bool {
			return aws.ToString(in.TaskDefinition) == "web:1" &&
				aws.ToString(in.Cluster) == "alpha" &&
				aws.ToInt32(in.Count) == 2 &&
				in.LaunchType == ecstypes.LaunchTypeFargate &&
				aws.ToString(in.StartedBy) == "user" &&
				aws.ToString(in.Group) == "grp" &&
				in.EnableExecuteCommand &&
				in.Overrides != nil && aws.ToString(in.Overrides.ContainerOverrides[0].Name) == "app"
		})).Return(&ecs.RunTaskOutput{
			Tasks:    []ecstypes.Task{{TaskArn: aws.String("arn:task:1")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_run_task", map[string]any{
			"taskDefinition":       "web:1",
			"cluster":              "alpha",
			"count":                2,
			"launchType":           "FARGATE",
			"startedBy":            "user",
			"group":                "grp",
			"enableExecuteCommand": true,
			"overrides": map[string]any{
				"containerOverrides": []any{map[string]any{"name": "app"}},
			},
		}))
		tasks, ok := payload["Tasks"].([]any)
		if !ok || len(tasks) != 1 {
			t.Errorf("Tasks = %v", payload["Tasks"])
		}
		failures, ok := payload["Failures"].([]any)
		if !ok || len(failures) != 1 {
			t.Errorf("Failures = %v", payload["Failures"])
		}
	})

	t.Run("stop task delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().StopTask(mock.Anything, mock.MatchedBy(func(in *ecs.StopTaskInput) bool {
			return aws.ToString(in.Task) == "arn:task:1" &&
				aws.ToString(in.Cluster) == "alpha" &&
				aws.ToString(in.Reason) == "manual"
		})).Return(&ecs.StopTaskOutput{
			Task: &ecstypes.Task{TaskArn: aws.String("arn:task:1")},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_stop_task", map[string]any{
			"task": "arn:task:1", "cluster": "alpha", "reason": "manual",
		}))
		if _, ok := payload["Task"].(map[string]any); !ok {
			t.Errorf("Task = %v", payload["Task"])
		}
	})

	t.Run("describe task delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DescribeTasks(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeTasksInput) bool {
			return aws.ToString(in.Cluster) == "alpha" &&
				len(in.Tasks) == 1 && in.Tasks[0] == "arn:task:1"
		})).Return(&ecs.DescribeTasksOutput{
			Tasks:    []ecstypes.Task{{TaskArn: aws.String("arn:task:1")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_describe_task", map[string]any{
			"taskArn": "arn:task:1", "cluster": "alpha",
		}))
		if tasks, ok := payload["Tasks"].([]any); !ok || len(tasks) != 1 {
			t.Errorf("Tasks = %v", payload["Tasks"])
		}
		if failures, ok := payload["Failures"].([]any); !ok || len(failures) != 1 {
			t.Errorf("Failures = %v", payload["Failures"])
		}
	})

	t.Run("list services delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().ListServices(mock.Anything, mock.MatchedBy(func(in *ecs.ListServicesInput) bool {
			return aws.ToString(in.Cluster) == "alpha" &&
				aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 10 &&
				in.LaunchType == ecstypes.LaunchTypeFargate &&
				in.SchedulingStrategy == ecstypes.SchedulingStrategyReplica
		})).Return(&ecs.ListServicesOutput{
			ServiceArns: []string{"arn:service:web"},
			NextToken:   aws.String("tok-2"),
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_list_services", map[string]any{
			"cluster": "alpha", "nextToken": "tok-1", "maxResults": 10,
			"launchType": "FARGATE", "schedulingStrategy": "REPLICA",
		}))
		if payload["NextToken"] != "tok-2" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
	})

	t.Run("create service delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().CreateService(mock.Anything, mock.MatchedBy(func(in *ecs.CreateServiceInput) bool {
			return aws.ToString(in.ServiceName) == "web" &&
				aws.ToString(in.Cluster) == "alpha" &&
				aws.ToString(in.TaskDefinition) == "web:1" &&
				aws.ToInt32(in.DesiredCount) == 1 &&
				aws.ToString(in.Role) == "arn:role:svc" &&
				in.LaunchType == ecstypes.LaunchTypeFargate &&
				in.EnableExecuteCommand &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
		})).Return(&ecs.CreateServiceOutput{
			Service: &ecstypes.Service{ServiceName: aws.String("web")},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_create_service", map[string]any{
			"serviceName":          "web",
			"cluster":              "alpha",
			"taskDefinition":       "web:1",
			"desiredCount":         1,
			"role":                 "arn:role:svc",
			"launchType":           "FARGATE",
			"enableExecuteCommand": true,
			"tags":                 []any{map[string]any{"key": "env", "value": "dev"}},
		}))
		if _, ok := payload["Service"].(map[string]any); !ok {
			t.Errorf("Service = %v", payload["Service"])
		}
	})

	t.Run("describe service delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DescribeServices(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeServicesInput) bool {
			return aws.ToString(in.Cluster) == "alpha" &&
				len(in.Services) == 1 && in.Services[0] == "web"
		})).Return(&ecs.DescribeServicesOutput{
			Services: []ecstypes.Service{{ServiceName: aws.String("web")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_describe_service", map[string]any{
			"service": "web", "cluster": "alpha",
		}))
		if services, ok := payload["Services"].([]any); !ok || len(services) != 1 {
			t.Errorf("Services = %v", payload["Services"])
		}
		if failures, ok := payload["Failures"].([]any); !ok || len(failures) != 1 {
			t.Errorf("Failures = %v", payload["Failures"])
		}
	})

	t.Run("delete service delegates fields", func(t *testing.T) {
		srv, ecsPort := newECSAdapterServer(t, false)
		ecsPort.EXPECT().DeleteService(mock.Anything, mock.MatchedBy(func(in *ecs.DeleteServiceInput) bool {
			return aws.ToString(in.Service) == "web" &&
				aws.ToString(in.Cluster) == "alpha" &&
				aws.ToBool(in.Force)
		})).Return(&ecs.DeleteServiceOutput{
			Service: &ecstypes.Service{ServiceName: aws.String("web")},
		}, nil)
		payload := decodeECSPayload(t, ecsInvoke(t, srv, "ecs_delete_service", map[string]any{
			"service": "web", "cluster": "alpha", "force": true,
		}))
		if _, ok := payload["Service"].(map[string]any); !ok {
			t.Errorf("Service = %v", payload["Service"])
		}
	})
}

func TestServer_InvokeECSValidation(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{
			name: "describe cluster requires clusterName",
			tool: "ecs_describe_cluster",
			args: map[string]any{},
			want: `tool "ecs_describe_cluster": invalid arguments: clusterName is required`,
		},
		{
			name: "delete cluster requires clusterName",
			tool: "ecs_delete_cluster",
			args: map[string]any{},
			want: `tool "ecs_delete_cluster": invalid arguments: clusterName is required`,
		},
		{
			name: "register task definition requires family",
			tool: "ecs_register_task_definition",
			args: map[string]any{},
			want: `tool "ecs_register_task_definition": invalid arguments: family is required`,
		},
		{
			name: "register task definition requires containerDefinitions",
			tool: "ecs_register_task_definition",
			args: map[string]any{"family": "web"},
			want: `tool "ecs_register_task_definition": invalid arguments: containerDefinitions is required`,
		},
		{
			name: "register task definition rejects empty containerDefinitions",
			tool: "ecs_register_task_definition",
			args: map[string]any{"family": "web", "containerDefinitions": []any{}},
			want: `tool "ecs_register_task_definition": invalid arguments: containerDefinitions must not be empty`,
		},
		{
			name: "register task definition rejects non-array containerDefinitions",
			tool: "ecs_register_task_definition",
			args: map[string]any{"family": "web", "containerDefinitions": "nope"},
			want: `tool "ecs_register_task_definition": invalid arguments: containerDefinitions must be a JSON array`,
		},
		{
			name: "describe task definition requires taskDefinitionArn",
			tool: "ecs_describe_task_definition",
			args: map[string]any{},
			want: `tool "ecs_describe_task_definition": invalid arguments: taskDefinitionArn is required`,
		},
		{
			name: "deregister task definition requires taskDefinitionArn",
			tool: "ecs_deregister_task_definition",
			args: map[string]any{},
			want: `tool "ecs_deregister_task_definition": invalid arguments: taskDefinitionArn is required`,
		},
		{
			name: "run task requires taskDefinition",
			tool: "ecs_run_task",
			args: map[string]any{},
			want: `tool "ecs_run_task": invalid arguments: taskDefinition is required`,
		},
		{
			name: "stop task requires task",
			tool: "ecs_stop_task",
			args: map[string]any{},
			want: `tool "ecs_stop_task": invalid arguments: task is required`,
		},
		{
			name: "describe task requires taskArn",
			tool: "ecs_describe_task",
			args: map[string]any{},
			want: `tool "ecs_describe_task": invalid arguments: taskArn is required`,
		},
		{
			name: "create service requires serviceName",
			tool: "ecs_create_service",
			args: map[string]any{},
			want: `tool "ecs_create_service": invalid arguments: serviceName is required`,
		},
		{
			name: "describe service requires service",
			tool: "ecs_describe_service",
			args: map[string]any{},
			want: `tool "ecs_describe_service": invalid arguments: service is required`,
		},
		{
			name: "delete service requires service",
			tool: "ecs_delete_service",
			args: map[string]any{},
			want: `tool "ecs_delete_service": invalid arguments: service is required`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newECSAdapterServer(t, false)
			res := ecsInvoke(t, srv, tc.tool, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeECSReadOnly(t *testing.T) {
	srv, ecsPort := newECSAdapterServer(t, true)

	for _, name := range []string{
		"ecs_create_cluster", "ecs_delete_cluster", "ecs_register_task_definition",
		"ecs_deregister_task_definition", "ecs_run_task", "ecs_stop_task",
		"ecs_create_service", "ecs_delete_service",
	} {
		res := ecsInvoke(t, srv, name, map[string]any{})
		if !res.IsError {
			t.Fatalf("%s expected read-only error", name)
		}
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		if got := resultText(res); got != want {
			t.Errorf("%s error text = %q, want %q", name, got, want)
		}
	}

	ecsPort.EXPECT().ListClusters(mock.Anything, mock.Anything).Return(&ecs.ListClustersOutput{}, nil)
	if res := ecsInvoke(t, srv, "ecs_list_clusters", map[string]any{}); res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
