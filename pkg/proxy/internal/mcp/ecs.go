package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const ecsServicePrefix = "ecs"

// ECSService exposes Amazon ECS proxy operations as MCP tools. It depends only
// on ports.ProxyService.
type ECSService struct {
	proxy ports.ProxyService
}

// NewECSService creates the ECS MCP service.
func NewECSService(proxy ports.ProxyService) *ECSService {
	return &ECSService{proxy: proxy}
}

// RegisterECS registers all ECS operation tools into reg.
func RegisterECS(reg *Registry, proxy ports.ProxyService) error {
	return NewECSService(proxy).Register(reg)
}

// Register adds the 17 ECS tools to reg.
func (s *ECSService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listClusters", ReadOnly: true, Description: "List ECS clusters with optional pagination.", Handler: s.listClusters},
		{OperationID: "createCluster", Description: "Create an ECS cluster.", Handler: s.createCluster},
		{OperationID: "describeCluster", ReadOnly: true, Description: "Describe an ECS cluster by name or ARN.", Handler: s.describeCluster},
		{OperationID: "deleteCluster", Destructive: true, Description: "Delete an ECS cluster.", Handler: s.deleteCluster},
		{OperationID: "listTaskDefinitions", ReadOnly: true, Description: "List ECS task definitions with optional filters and pagination.", Handler: s.listTaskDefinitions},
		{OperationID: "registerTaskDefinition", Description: "Register a new ECS task definition revision.", Handler: s.registerTaskDefinition},
		{OperationID: "describeTaskDefinition", ReadOnly: true, Description: "Describe an ECS task definition by ARN.", Handler: s.describeTaskDefinition},
		{OperationID: "deregisterTaskDefinition", Destructive: true, Description: "Deregister an ECS task definition by ARN.", Handler: s.deregisterTaskDefinition},
		{OperationID: "listTaskDefinitionFamilies", ReadOnly: true, Description: "List ECS task definition families with optional pagination.", Handler: s.listTaskDefinitionFamilies},
		{OperationID: "listTasks", ReadOnly: true, Description: "List ECS tasks with optional filters and pagination.", Handler: s.listTasks},
		{OperationID: "runTask", Description: "Run an ECS task from a task definition.", Handler: s.runTask},
		{OperationID: "stopTask", Destructive: true, Description: "Stop a running ECS task.", Handler: s.stopTask},
		{OperationID: "describeTask", ReadOnly: true, Description: "Describe an ECS task by ARN.", Handler: s.describeTask},
		{OperationID: "listServices", ReadOnly: true, Description: "List ECS services with optional filters and pagination.", Handler: s.listServices},
		{OperationID: "createService", Description: "Create an ECS service.", Handler: s.createService},
		{OperationID: "describeService", ReadOnly: true, Description: "Describe an ECS service by name or ARN.", Handler: s.describeService},
		{OperationID: "deleteService", Destructive: true, Description: "Delete an ECS service.", Handler: s.deleteService},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(ecsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

// ---------- argument models ----------

type ecsTagArg struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ecsListClustersArgs struct {
	NextToken  string `json:"nextToken,omitempty"`
	MaxResults *int32 `json:"maxResults,omitempty"`
}

type ecsCreateClusterArgs struct {
	ClusterName string      `json:"clusterName,omitempty"`
	Tags        []ecsTagArg `json:"tags,omitempty"`
}

type ecsClusterArgs struct {
	ClusterName string `json:"clusterName"`
}

type ecsListTaskDefinitionsArgs struct {
	FamilyPrefix string `json:"familyPrefix,omitempty"`
	NextToken    string `json:"nextToken,omitempty"`
	MaxResults   *int32 `json:"maxResults,omitempty"`
	Sort         string `json:"sort,omitempty"`
	Status       string `json:"status,omitempty"`
}

type ecsRegisterTaskDefinitionArgs struct {
	Family                  string      `json:"family"`
	ContainerDefinitions    json.RawMessage `json:"containerDefinitions"`
	Volumes                 json.RawMessage `json:"volumes,omitempty"`
	Cpu                     string      `json:"cpu,omitempty"`
	Memory                  string      `json:"memory,omitempty"`
	NetworkMode             string      `json:"networkMode,omitempty"`
	ExecutionRoleArn        string      `json:"executionRoleArn,omitempty"`
	TaskRoleArn             string      `json:"taskRoleArn,omitempty"`
	RequiresCompatibilities []string    `json:"requiresCompatibilities,omitempty"`
	Tags                    []ecsTagArg `json:"tags,omitempty"`
}

type ecsTaskDefinitionArnArgs struct {
	TaskDefinitionArn string `json:"taskDefinitionArn"`
}

type ecsListTaskDefinitionFamiliesArgs struct {
	FamilyPrefix string `json:"familyPrefix,omitempty"`
	NextToken    string `json:"nextToken,omitempty"`
	MaxResults   *int32 `json:"maxResults,omitempty"`
	Status       string `json:"status,omitempty"`
}

type ecsListTasksArgs struct {
	Cluster       string `json:"cluster,omitempty"`
	Family        string `json:"family,omitempty"`
	NextToken     string `json:"nextToken,omitempty"`
	MaxResults    *int32 `json:"maxResults,omitempty"`
	StartedBy     string `json:"startedBy,omitempty"`
	ServiceName   string `json:"serviceName,omitempty"`
	DesiredStatus string `json:"desiredStatus,omitempty"`
}

type ecsRunTaskArgs struct {
	Cluster              string          `json:"cluster,omitempty"`
	TaskDefinition       string          `json:"taskDefinition"`
	Count                *int32          `json:"count,omitempty"`
	LaunchType           string          `json:"launchType,omitempty"`
	StartedBy            string          `json:"startedBy,omitempty"`
	Group                string          `json:"group,omitempty"`
	EnableExecuteCommand *bool           `json:"enableExecuteCommand,omitempty"`
	Overrides            json.RawMessage `json:"overrides,omitempty"`
}

type ecsStopTaskArgs struct {
	Task    string `json:"task"`
	Cluster string `json:"cluster,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

type ecsDescribeTaskArgs struct {
	TaskArn string `json:"taskArn"`
	Cluster string `json:"cluster,omitempty"`
}

type ecsListServicesArgs struct {
	Cluster            string `json:"cluster,omitempty"`
	NextToken          string `json:"nextToken,omitempty"`
	MaxResults         *int32 `json:"maxResults,omitempty"`
	LaunchType         string `json:"launchType,omitempty"`
	SchedulingStrategy string `json:"schedulingStrategy,omitempty"`
}

type ecsCreateServiceArgs struct {
	Cluster              string      `json:"cluster,omitempty"`
	ServiceName          string      `json:"serviceName"`
	TaskDefinition       string      `json:"taskDefinition,omitempty"`
	DesiredCount         *int32      `json:"desiredCount,omitempty"`
	Role                 string      `json:"role,omitempty"`
	LaunchType           string      `json:"launchType,omitempty"`
	EnableExecuteCommand *bool       `json:"enableExecuteCommand,omitempty"`
	Tags                 []ecsTagArg `json:"tags,omitempty"`
}

type ecsDescribeServiceArgs struct {
	Service string `json:"service"`
	Cluster string `json:"cluster,omitempty"`
}

type ecsDeleteServiceArgs struct {
	Service string `json:"service"`
	Cluster string `json:"cluster,omitempty"`
	Force   *bool  `json:"force,omitempty"`
}

// ---------- helpers ----------

func buildECSTags(tags []ecsTagArg) []ecstypes.Tag {
	if len(tags) == 0 {
		return nil
	}
	out := make([]ecstypes.Tag, 0, len(tags))
	for _, t := range tags {
		out = append(out, ecstypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	return out
}

func nonEmptyJSONArray(raw json.RawMessage, label string) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return fmt.Errorf("%w: %s is required", ErrInvalidArguments, label)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return fmt.Errorf("%w: %s must be a JSON array", ErrInvalidArguments, label)
	}
	if len(items) == 0 {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalidArguments, label)
	}
	return nil
}

// ---------- handlers ----------

func (s *ECSService) listClusters(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsListClustersArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ecs.ListClustersInput{}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.MaxResults != nil {
		input.MaxResults = in.MaxResults
	}
	out, err := s.proxy.ECS().ListClusters(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"ClusterArns": []string{}}
	if out != nil {
		if out.ClusterArns != nil {
			result["ClusterArns"] = out.ClusterArns
		}
		if out.NextToken != nil {
			result["NextToken"] = *out.NextToken
		}
	}
	return result, nil
}

func (s *ECSService) createCluster(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsCreateClusterArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ecs.CreateClusterInput{}
	if in.ClusterName != "" {
		input.ClusterName = aws.String(in.ClusterName)
	}
	if len(in.Tags) > 0 {
		input.Tags = buildECSTags(in.Tags)
	}
	out, err := s.proxy.ECS().CreateCluster(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.Cluster != nil {
		result["Cluster"] = out.Cluster
	}
	return result, nil
}

func (s *ECSService) describeCluster(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsClusterArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("clusterName", in.ClusterName); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().DescribeClusters(ctx, &ecs.DescribeClustersInput{
		Clusters: []string{in.ClusterName},
	})
	if err != nil {
		return nil, err
	}
	result := map[string]any{"Clusters": []any{}, "Failures": []any{}}
	if out != nil {
		if out.Clusters != nil {
			result["Clusters"] = out.Clusters
		}
		if out.Failures != nil {
			result["Failures"] = out.Failures
		}
	}
	return result, nil
}

func (s *ECSService) deleteCluster(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsClusterArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("clusterName", in.ClusterName); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().DeleteCluster(ctx, &ecs.DeleteClusterInput{
		Cluster: aws.String(in.ClusterName),
	})
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.Cluster != nil {
		result["Cluster"] = out.Cluster
	}
	return result, nil
}

func (s *ECSService) listTaskDefinitions(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsListTaskDefinitionsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ecs.ListTaskDefinitionsInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().ListTaskDefinitions(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"TaskDefinitionArns": []string{}}
	if out != nil {
		if out.TaskDefinitionArns != nil {
			result["TaskDefinitionArns"] = out.TaskDefinitionArns
		}
		if out.NextToken != nil {
			result["NextToken"] = *out.NextToken
		}
	}
	return result, nil
}

func (s *ECSService) registerTaskDefinition(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsRegisterTaskDefinitionArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("family", in.Family); err != nil {
		return nil, err
	}
	if err := nonEmptyJSONArray(in.ContainerDefinitions, "containerDefinitions"); err != nil {
		return nil, err
	}
	input := &ecs.RegisterTaskDefinitionInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().RegisterTaskDefinition(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil {
		if out.TaskDefinition != nil {
			result["TaskDefinition"] = out.TaskDefinition
		}
		if len(out.Tags) > 0 {
			result["Tags"] = out.Tags
		}
	}
	return result, nil
}

func (s *ECSService) describeTaskDefinition(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsTaskDefinitionArnArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("taskDefinitionArn", in.TaskDefinitionArn); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().DescribeTaskDefinition(ctx, &ecs.DescribeTaskDefinitionInput{
		TaskDefinition: aws.String(in.TaskDefinitionArn),
	})
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil {
		if out.TaskDefinition != nil {
			result["TaskDefinition"] = out.TaskDefinition
		}
		if len(out.Tags) > 0 {
			result["Tags"] = out.Tags
		}
	}
	return result, nil
}

func (s *ECSService) deregisterTaskDefinition(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsTaskDefinitionArnArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("taskDefinitionArn", in.TaskDefinitionArn); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().DeregisterTaskDefinition(ctx, &ecs.DeregisterTaskDefinitionInput{
		TaskDefinition: aws.String(in.TaskDefinitionArn),
	})
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.TaskDefinition != nil {
		result["TaskDefinition"] = out.TaskDefinition
	}
	return result, nil
}

func (s *ECSService) listTaskDefinitionFamilies(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsListTaskDefinitionFamiliesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ecs.ListTaskDefinitionFamiliesInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().ListTaskDefinitionFamilies(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"Families": []string{}}
	if out != nil {
		if out.Families != nil {
			result["Families"] = out.Families
		}
		if out.NextToken != nil {
			result["NextToken"] = *out.NextToken
		}
	}
	return result, nil
}

func (s *ECSService) listTasks(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsListTasksArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ecs.ListTasksInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().ListTasks(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"TaskArns": []string{}}
	if out != nil {
		if out.TaskArns != nil {
			result["TaskArns"] = out.TaskArns
		}
		if out.NextToken != nil {
			result["NextToken"] = *out.NextToken
		}
	}
	return result, nil
}

func (s *ECSService) runTask(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsRunTaskArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("taskDefinition", in.TaskDefinition); err != nil {
		return nil, err
	}
	input := &ecs.RunTaskInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().RunTask(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"Tasks": []any{}, "Failures": []any{}}
	if out != nil {
		if out.Tasks != nil {
			result["Tasks"] = out.Tasks
		}
		if out.Failures != nil {
			result["Failures"] = out.Failures
		}
	}
	return result, nil
}

func (s *ECSService) stopTask(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsStopTaskArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("task", in.Task); err != nil {
		return nil, err
	}
	input := &ecs.StopTaskInput{Task: aws.String(in.Task)}
	if in.Cluster != "" {
		input.Cluster = aws.String(in.Cluster)
	}
	if in.Reason != "" {
		input.Reason = aws.String(in.Reason)
	}
	out, err := s.proxy.ECS().StopTask(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.Task != nil {
		result["Task"] = out.Task
	}
	return result, nil
}

func (s *ECSService) describeTask(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsDescribeTaskArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("taskArn", in.TaskArn); err != nil {
		return nil, err
	}
	input := &ecs.DescribeTasksInput{Tasks: []string{in.TaskArn}}
	if in.Cluster != "" {
		input.Cluster = aws.String(in.Cluster)
	}
	out, err := s.proxy.ECS().DescribeTasks(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"Tasks": []any{}, "Failures": []any{}}
	if out != nil {
		if out.Tasks != nil {
			result["Tasks"] = out.Tasks
		}
		if out.Failures != nil {
			result["Failures"] = out.Failures
		}
	}
	return result, nil
}

func (s *ECSService) listServices(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsListServicesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &ecs.ListServicesInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().ListServices(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"ServiceArns": []string{}}
	if out != nil {
		if out.ServiceArns != nil {
			result["ServiceArns"] = out.ServiceArns
		}
		if out.NextToken != nil {
			result["NextToken"] = *out.NextToken
		}
	}
	return result, nil
}

func (s *ECSService) createService(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsCreateServiceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("serviceName", in.ServiceName); err != nil {
		return nil, err
	}
	input := &ecs.CreateServiceInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.ECS().CreateService(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil {
		if out.Service != nil {
			result["Service"] = out.Service
		}
	}
	return result, nil
}

func (s *ECSService) describeService(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsDescribeServiceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("service", in.Service); err != nil {
		return nil, err
	}
	input := &ecs.DescribeServicesInput{Services: []string{in.Service}}
	if in.Cluster != "" {
		input.Cluster = aws.String(in.Cluster)
	}
	out, err := s.proxy.ECS().DescribeServices(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"Services": []any{}, "Failures": []any{}}
	if out != nil {
		if out.Services != nil {
			result["Services"] = out.Services
		}
		if out.Failures != nil {
			result["Failures"] = out.Failures
		}
	}
	return result, nil
}

func (s *ECSService) deleteService(ctx context.Context, args json.RawMessage) (any, error) {
	var in ecsDeleteServiceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("service", in.Service); err != nil {
		return nil, err
	}
	input := &ecs.DeleteServiceInput{Service: aws.String(in.Service)}
	if in.Cluster != "" {
		input.Cluster = aws.String(in.Cluster)
	}
	if in.Force != nil {
		input.Force = in.Force
	}
	out, err := s.proxy.ECS().DeleteService(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.Service != nil {
		result["Service"] = out.Service
	}
	return result, nil
}
