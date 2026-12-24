package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type ecsTestProxy struct {
	ports.ProxyService
	ecs ports.ECSPort
}

func (p *ecsTestProxy) ECS() ports.ECSPort { return p.ecs }

func newECSTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.ECSPort) {
	t.Helper()
	ecsPort := mockports.NewECSPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterECS(reg, &ecsTestProxy{ecs: ecsPort}))
	return reg, ecsPort
}

func ecsToolNames() []string {
	return []string{
		"ecs_list_clusters",
		"ecs_create_cluster",
		"ecs_describe_cluster",
		"ecs_delete_cluster",
		"ecs_list_task_definitions",
		"ecs_register_task_definition",
		"ecs_describe_task_definition",
		"ecs_deregister_task_definition",
		"ecs_list_task_definition_families",
		"ecs_list_tasks",
		"ecs_run_task",
		"ecs_stop_task",
		"ecs_describe_task",
		"ecs_list_services",
		"ecs_create_service",
		"ecs_describe_service",
		"ecs_delete_service",
	}
}

func TestECS_Registration(t *testing.T) {
	reg, _ := newECSTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 17)
	got := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		got[tool.Name] = tool
	}
	for _, name := range ecsToolNames() {
		_, ok := got[name]
		require.True(t, ok, "missing tool %q", name)
	}
	require.True(t, got["ecs_list_clusters"].ReadOnly)
	require.True(t, got["ecs_describe_cluster"].ReadOnly)
	require.True(t, got["ecs_list_task_definitions"].ReadOnly)
	require.True(t, got["ecs_list_tasks"].ReadOnly)
	require.True(t, got["ecs_describe_task"].ReadOnly)
	require.True(t, got["ecs_list_services"].ReadOnly)
	require.True(t, got["ecs_describe_service"].ReadOnly)
	require.True(t, got["ecs_delete_cluster"].Destructive)
	require.True(t, got["ecs_deregister_task_definition"].Destructive)
	require.True(t, got["ecs_stop_task"].Destructive)
	require.True(t, got["ecs_delete_service"].Destructive)
}

func TestECS_ReadTools(t *testing.T) {
	t.Run("list clusters pagination passthrough", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().ListClusters(mock.Anything, mock.MatchedBy(func(in *ecs.ListClustersInput) bool {
			return aws.ToString(in.NextToken) == "tok-1" && aws.ToInt32(in.MaxResults) == 25
		})).Return(&ecs.ListClustersOutput{
			ClusterArns: []string{"arn:cluster:alpha"},
			NextToken:   aws.String("tok-2"),
		}, nil)

		result, err := callTool(t, reg, "ecs_list_clusters", `{"nextToken":"tok-1","maxResults":25}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "tok-2", m["NextToken"])
		require.Equal(t, []any{"arn:cluster:alpha"}, m["ClusterArns"])
	})

	t.Run("describe cluster validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_describe_cluster", `{}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "clusterName is required")

		ecsPort.EXPECT().DescribeClusters(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeClustersInput) bool {
			return len(in.Clusters) == 1 && in.Clusters[0] == "alpha"
		})).Return(&ecs.DescribeClustersOutput{
			Clusters: []ecstypes.Cluster{{ClusterName: aws.String("alpha")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		result, err := callTool(t, reg, "ecs_describe_cluster", `{"clusterName":"alpha"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Clusters"].([]any), 1)
		require.Len(t, m["Failures"].([]any), 1)
	})

	t.Run("list task definitions pagination passthrough", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().ListTaskDefinitions(mock.Anything, mock.MatchedBy(func(in *ecs.ListTaskDefinitionsInput) bool {
			return aws.ToString(in.FamilyPrefix) == "web" && aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 10 && in.Sort == ecstypes.SortOrderAsc &&
				in.Status == ecstypes.TaskDefinitionStatusActive
		})).Return(&ecs.ListTaskDefinitionsOutput{
			TaskDefinitionArns: []string{"arn:taskdef:web:1"},
			NextToken:          aws.String("tok-2"),
		}, nil)

		result, err := callTool(t, reg, "ecs_list_task_definitions",
			`{"familyPrefix":"web","nextToken":"tok-1","maxResults":10,"sort":"ASC","status":"ACTIVE"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "tok-2", m["NextToken"])
		require.Equal(t, []any{"arn:taskdef:web:1"}, m["TaskDefinitionArns"])
	})

	t.Run("list task definition families pagination passthrough", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().ListTaskDefinitionFamilies(mock.Anything, mock.MatchedBy(func(in *ecs.ListTaskDefinitionFamiliesInput) bool {
			return aws.ToString(in.FamilyPrefix) == "web" && aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 5 && in.Status == ecstypes.TaskDefinitionFamilyStatusActive
		})).Return(&ecs.ListTaskDefinitionFamiliesOutput{
			Families:  []string{"web"},
			NextToken: aws.String("tok-2"),
		}, nil)

		result, err := callTool(t, reg, "ecs_list_task_definition_families",
			`{"familyPrefix":"web","nextToken":"tok-1","maxResults":5,"status":"ACTIVE"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "tok-2", m["NextToken"])
		require.Equal(t, []any{"web"}, m["Families"])
	})

	t.Run("list tasks pagination and filters passthrough", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().ListTasks(mock.Anything, mock.MatchedBy(func(in *ecs.ListTasksInput) bool {
			return aws.ToString(in.Cluster) == "alpha" && aws.ToString(in.ServiceName) == "web" &&
				aws.ToString(in.NextToken) == "tok-1" && aws.ToInt32(in.MaxResults) == 10 &&
				in.DesiredStatus == ecstypes.DesiredStatusRunning
		})).Return(&ecs.ListTasksOutput{
			TaskArns:  []string{"arn:task:1"},
			NextToken: aws.String("tok-2"),
		}, nil)

		result, err := callTool(t, reg, "ecs_list_tasks",
			`{"cluster":"alpha","serviceName":"web","nextToken":"tok-1","maxResults":10,"desiredStatus":"RUNNING"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "tok-2", m["NextToken"])
		require.Equal(t, []any{"arn:task:1"}, m["TaskArns"])
	})

	t.Run("describe task definition requires arn and succeeds", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_describe_task_definition", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "taskDefinitionArn is required")

		ecsPort.EXPECT().DescribeTaskDefinition(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeTaskDefinitionInput) bool {
			return aws.ToString(in.TaskDefinition) == "arn:taskdef:web:1"
		})).Return(&ecs.DescribeTaskDefinitionOutput{
			TaskDefinition: &ecstypes.TaskDefinition{Family: aws.String("web"), Revision: 1},
			Tags:           []ecstypes.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
		}, nil)
		result, err := callTool(t, reg, "ecs_describe_task_definition", `{"taskDefinitionArn":"arn:taskdef:web:1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Contains(t, m, "TaskDefinition")
		require.Len(t, m["Tags"].([]any), 1)
	})

	t.Run("describe task requires arn and succeeds", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_describe_task", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "taskArn is required")

		ecsPort.EXPECT().DescribeTasks(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeTasksInput) bool {
			return aws.ToString(in.Cluster) == "alpha" && len(in.Tasks) == 1 && in.Tasks[0] == "arn:task:1"
		})).Return(&ecs.DescribeTasksOutput{
			Tasks:    []ecstypes.Task{{TaskArn: aws.String("arn:task:1"), LastStatus: aws.String("RUNNING")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		result, err := callTool(t, reg, "ecs_describe_task", `{"taskArn":"arn:task:1","cluster":"alpha"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Tasks"].([]any), 1)
		require.Len(t, m["Failures"].([]any), 1)
	})

	t.Run("list services pagination passthrough", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().ListServices(mock.Anything, mock.MatchedBy(func(in *ecs.ListServicesInput) bool {
			return aws.ToString(in.Cluster) == "alpha" && aws.ToString(in.NextToken) == "tok-1" &&
				aws.ToInt32(in.MaxResults) == 10 && in.LaunchType == ecstypes.LaunchTypeFargate &&
				in.SchedulingStrategy == ecstypes.SchedulingStrategyReplica
		})).Return(&ecs.ListServicesOutput{
			ServiceArns: []string{"arn:service:web"},
			NextToken:   aws.String("tok-2"),
		}, nil)

		result, err := callTool(t, reg, "ecs_list_services",
			`{"cluster":"alpha","nextToken":"tok-1","maxResults":10,"launchType":"FARGATE","schedulingStrategy":"REPLICA"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "tok-2", m["NextToken"])
		require.Equal(t, []any{"arn:service:web"}, m["ServiceArns"])
	})

	t.Run("describe service validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_describe_service", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "service is required")

		ecsPort.EXPECT().DescribeServices(mock.Anything, mock.MatchedBy(func(in *ecs.DescribeServicesInput) bool {
			return aws.ToString(in.Cluster) == "alpha" && len(in.Services) == 1 && in.Services[0] == "web"
		})).Return(&ecs.DescribeServicesOutput{
			Services: []ecstypes.Service{{ServiceName: aws.String("web"), Status: aws.String("ACTIVE")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		result, err := callTool(t, reg, "ecs_describe_service", `{"service":"web","cluster":"alpha"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Services"].([]any), 1)
		require.Len(t, m["Failures"].([]any), 1)
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().ListClusters(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "ClusterNotFoundException", message: "missing"})
		_, err := callTool(t, reg, "ecs_list_clusters", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ClusterNotFoundException")
	})
}

func TestECS_WriteTools(t *testing.T) {
	t.Run("create cluster passes fields", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().CreateCluster(mock.Anything, mock.MatchedBy(func(in *ecs.CreateClusterInput) bool {
			return aws.ToString(in.ClusterName) == "alpha" &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env" && aws.ToString(in.Tags[0].Value) == "dev"
		})).Return(&ecs.CreateClusterOutput{
			Cluster: &ecstypes.Cluster{ClusterName: aws.String("alpha")},
		}, nil)
		result, err := callTool(t, reg, "ecs_create_cluster", `{"clusterName":"alpha","tags":[{"key":"env","value":"dev"}]}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "Cluster")
	})

	t.Run("delete cluster validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_delete_cluster", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "clusterName is required")

		ecsPort.EXPECT().DeleteCluster(mock.Anything, mock.MatchedBy(func(in *ecs.DeleteClusterInput) bool {
			return aws.ToString(in.Cluster) == "alpha"
		})).Return(&ecs.DeleteClusterOutput{Cluster: &ecstypes.Cluster{ClusterName: aws.String("alpha")}}, nil)
		result, err := callTool(t, reg, "ecs_delete_cluster", `{"clusterName":"alpha"}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "Cluster")
	})

	t.Run("register task definition validation", func(t *testing.T) {
		reg, _ := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_register_task_definition", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "family is required")

		_, err = callTool(t, reg, "ecs_register_task_definition", `{"family":"web"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "containerDefinitions is required")

		_, err = callTool(t, reg, "ecs_register_task_definition", `{"family":"web","containerDefinitions":[]}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "containerDefinitions must not be empty")

		_, err = callTool(t, reg, "ecs_register_task_definition", `{"family":"web","containerDefinitions":"nope"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "containerDefinitions must be a JSON array")
	})

	t.Run("register task definition passes fields", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().RegisterTaskDefinition(mock.Anything, mock.MatchedBy(func(in *ecs.RegisterTaskDefinitionInput) bool {
			if aws.ToString(in.Family) != "web" || aws.ToString(in.Cpu) != "256" || aws.ToString(in.Memory) != "512" {
				return false
			}
			if len(in.ContainerDefinitions) != 1 {
				return false
			}
			cd := in.ContainerDefinitions[0]
			return aws.ToString(cd.Name) == "app" && aws.ToString(cd.Image) == "nginx:latest" &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
		})).Return(&ecs.RegisterTaskDefinitionOutput{
			TaskDefinition: &ecstypes.TaskDefinition{Family: aws.String("web"), Revision: 1},
		}, nil)

		result, err := callTool(t, reg, "ecs_register_task_definition",
			`{"family":"web","containerDefinitions":[{"name":"app","image":"nginx:latest"}],"cpu":"256","memory":"512","tags":[{"key":"env","value":"dev"}]}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "TaskDefinition")
	})

	t.Run("deregister task definition validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_deregister_task_definition", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "taskDefinitionArn is required")

		ecsPort.EXPECT().DeregisterTaskDefinition(mock.Anything, mock.MatchedBy(func(in *ecs.DeregisterTaskDefinitionInput) bool {
			return aws.ToString(in.TaskDefinition) == "arn:taskdef:web:1"
		})).Return(&ecs.DeregisterTaskDefinitionOutput{
			TaskDefinition: &ecstypes.TaskDefinition{Family: aws.String("web"), Status: ecstypes.TaskDefinitionStatusInactive},
		}, nil)
		result, err := callTool(t, reg, "ecs_deregister_task_definition", `{"taskDefinitionArn":"arn:taskdef:web:1"}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "TaskDefinition")
	})

	t.Run("run task validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_run_task", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "taskDefinition is required")

		ecsPort.EXPECT().RunTask(mock.Anything, mock.MatchedBy(func(in *ecs.RunTaskInput) bool {
			return aws.ToString(in.TaskDefinition) == "web:1" && aws.ToString(in.Cluster) == "alpha" &&
				aws.ToInt32(in.Count) == 2 && in.LaunchType == ecstypes.LaunchTypeFargate
		})).Return(&ecs.RunTaskOutput{
			Tasks:    []ecstypes.Task{{TaskArn: aws.String("arn:task:1")}},
			Failures: []ecstypes.Failure{{Arn: aws.String("arn:missing")}},
		}, nil)
		result, err := callTool(t, reg, "ecs_run_task",
			`{"taskDefinition":"web:1","cluster":"alpha","count":2,"launchType":"FARGATE"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Tasks"].([]any), 1)
		require.Len(t, m["Failures"].([]any), 1)
	})

	t.Run("stop task validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_stop_task", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "task is required")

		ecsPort.EXPECT().StopTask(mock.Anything, mock.MatchedBy(func(in *ecs.StopTaskInput) bool {
			return aws.ToString(in.Task) == "arn:task:1" && aws.ToString(in.Cluster) == "alpha"
		})).Return(&ecs.StopTaskOutput{
			Task: &ecstypes.Task{TaskArn: aws.String("arn:task:1"), LastStatus: aws.String("STOPPED")},
		}, nil)
		result, err := callTool(t, reg, "ecs_stop_task", `{"task":"arn:task:1","cluster":"alpha"}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "Task")
	})

	t.Run("create service validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_create_service", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "serviceName is required")

		ecsPort.EXPECT().CreateService(mock.Anything, mock.MatchedBy(func(in *ecs.CreateServiceInput) bool {
			return aws.ToString(in.ServiceName) == "web" && aws.ToString(in.Cluster) == "alpha" &&
				aws.ToString(in.TaskDefinition) == "web:1" && aws.ToInt32(in.DesiredCount) == 1
		})).Return(&ecs.CreateServiceOutput{
			Service: &ecstypes.Service{ServiceName: aws.String("web")},
		}, nil)
		result, err := callTool(t, reg, "ecs_create_service",
			`{"serviceName":"web","cluster":"alpha","taskDefinition":"web:1","desiredCount":1}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "Service")
	})

	t.Run("delete service validation and success", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		_, err := callTool(t, reg, "ecs_delete_service", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "service is required")

		ecsPort.EXPECT().DeleteService(mock.Anything, mock.MatchedBy(func(in *ecs.DeleteServiceInput) bool {
			return aws.ToString(in.Service) == "web" && aws.ToString(in.Cluster) == "alpha" && aws.ToBool(in.Force)
		})).Return(&ecs.DeleteServiceOutput{
			Service: &ecstypes.Service{ServiceName: aws.String("web")},
		}, nil)
		result, err := callTool(t, reg, "ecs_delete_service", `{"service":"web","cluster":"alpha","force":true}`)
		require.NoError(t, err)
		require.Contains(t, asJSONMap(t, result), "Service")
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, ecsPort := newECSTestRegistry(t, false)
		ecsPort.EXPECT().CreateCluster(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "InvalidParameterException", message: "bad"})
		_, err := callTool(t, reg, "ecs_create_cluster", `{"clusterName":"alpha"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "InvalidParameterException")
	})
}

func TestECS_ReadOnlyMode(t *testing.T) {
	reg, ecsPort := newECSTestRegistry(t, true)
	for _, name := range []string{
		"ecs_create_cluster", "ecs_delete_cluster", "ecs_register_task_definition",
		"ecs_deregister_task_definition", "ecs_run_task", "ecs_stop_task",
		"ecs_create_service", "ecs_delete_service",
	} {
		_, err := callTool(t, reg, name, `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", name)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", name)
	}

	ecsPort.EXPECT().ListClusters(mock.Anything, mock.Anything).Return(&ecs.ListClustersOutput{}, nil)
	_, err := callTool(t, reg, "ecs_list_clusters", `{}`)
	require.NoError(t, err)
}
