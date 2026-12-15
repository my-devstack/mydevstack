package aws

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	ecsmocks "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestNewECSAdapter(t *testing.T) {
	adapter := NewECSAdapter(aws.Config{Region: "us-east-1"}, "http://localhost:4566")
	assert.NotNil(t, adapter)
	assert.IsType(t, &ECSAdapter{}, adapter)
}

func TestECSAdapter_Delegates(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		setup func(m *ecsmocks.ECSClientPort)
		call  func(a *ECSAdapter) error
	}{
		{
			name: "CreateCluster",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().CreateCluster(ctx, &ecs.CreateClusterInput{ClusterName: aws.String("c")}).
					Return(&ecs.CreateClusterOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.CreateCluster(ctx, &ecs.CreateClusterInput{ClusterName: aws.String("c")})
				return err
			},
		},
		{
			name: "DescribeClusters",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DescribeClusters(ctx, &ecs.DescribeClustersInput{}).
					Return(&ecs.DescribeClustersOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DescribeClusters(ctx, &ecs.DescribeClustersInput{})
				return err
			},
		},
		{
			name: "ListClusters",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().ListClusters(ctx, &ecs.ListClustersInput{}).
					Return(&ecs.ListClustersOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.ListClusters(ctx, &ecs.ListClustersInput{})
				return err
			},
		},
		{
			name: "DeleteCluster",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DeleteCluster(ctx, &ecs.DeleteClusterInput{Cluster: aws.String("c")}).
					Return(&ecs.DeleteClusterOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DeleteCluster(ctx, &ecs.DeleteClusterInput{Cluster: aws.String("c")})
				return err
			},
		},
		{
			name: "RegisterTaskDefinition",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().RegisterTaskDefinition(ctx, &ecs.RegisterTaskDefinitionInput{Family: aws.String("f")}).
					Return(&ecs.RegisterTaskDefinitionOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.RegisterTaskDefinition(ctx, &ecs.RegisterTaskDefinitionInput{Family: aws.String("f")})
				return err
			},
		},
		{
			name: "DescribeTaskDefinition",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DescribeTaskDefinition(ctx, &ecs.DescribeTaskDefinitionInput{TaskDefinition: aws.String("f")}).
					Return(&ecs.DescribeTaskDefinitionOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DescribeTaskDefinition(ctx, &ecs.DescribeTaskDefinitionInput{TaskDefinition: aws.String("f")})
				return err
			},
		},
		{
			name: "ListTaskDefinitions",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().ListTaskDefinitions(ctx, &ecs.ListTaskDefinitionsInput{}).
					Return(&ecs.ListTaskDefinitionsOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.ListTaskDefinitions(ctx, &ecs.ListTaskDefinitionsInput{})
				return err
			},
		},
		{
			name: "ListTaskDefinitionFamilies",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().ListTaskDefinitionFamilies(ctx, &ecs.ListTaskDefinitionFamiliesInput{}).
					Return(&ecs.ListTaskDefinitionFamiliesOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.ListTaskDefinitionFamilies(ctx, &ecs.ListTaskDefinitionFamiliesInput{})
				return err
			},
		},
		{
			name: "DeregisterTaskDefinition",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DeregisterTaskDefinition(ctx, &ecs.DeregisterTaskDefinitionInput{TaskDefinition: aws.String("f")}).
					Return(&ecs.DeregisterTaskDefinitionOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DeregisterTaskDefinition(ctx, &ecs.DeregisterTaskDefinitionInput{TaskDefinition: aws.String("f")})
				return err
			},
		},
		{
			name: "RunTask",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().RunTask(ctx, &ecs.RunTaskInput{TaskDefinition: aws.String("f")}).
					Return(&ecs.RunTaskOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.RunTask(ctx, &ecs.RunTaskInput{TaskDefinition: aws.String("f")})
				return err
			},
		},
		{
			name: "StopTask",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().StopTask(ctx, &ecs.StopTaskInput{Task: aws.String("t")}).
					Return(&ecs.StopTaskOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.StopTask(ctx, &ecs.StopTaskInput{Task: aws.String("t")})
				return err
			},
		},
		{
			name: "DescribeTasks",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DescribeTasks(ctx, &ecs.DescribeTasksInput{Cluster: aws.String("c")}).
					Return(&ecs.DescribeTasksOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DescribeTasks(ctx, &ecs.DescribeTasksInput{Cluster: aws.String("c")})
				return err
			},
		},
		{
			name: "ListTasks",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().ListTasks(ctx, &ecs.ListTasksInput{Cluster: aws.String("c")}).
					Return(&ecs.ListTasksOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.ListTasks(ctx, &ecs.ListTasksInput{Cluster: aws.String("c")})
				return err
			},
		},
		{
			name: "CreateService",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().CreateService(ctx, &ecs.CreateServiceInput{ServiceName: aws.String("s")}).
					Return(&ecs.CreateServiceOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.CreateService(ctx, &ecs.CreateServiceInput{ServiceName: aws.String("s")})
				return err
			},
		},
		{
			name: "DescribeServices",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DescribeServices(ctx, &ecs.DescribeServicesInput{Cluster: aws.String("c")}).
					Return(&ecs.DescribeServicesOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DescribeServices(ctx, &ecs.DescribeServicesInput{Cluster: aws.String("c")})
				return err
			},
		},
		{
			name: "ListServices",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().ListServices(ctx, &ecs.ListServicesInput{Cluster: aws.String("c")}).
					Return(&ecs.ListServicesOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.ListServices(ctx, &ecs.ListServicesInput{Cluster: aws.String("c")})
				return err
			},
		},
		{
			name: "DeleteService",
			setup: func(m *ecsmocks.ECSClientPort) {
				m.EXPECT().DeleteService(ctx, &ecs.DeleteServiceInput{Service: aws.String("s")}).
					Return(&ecs.DeleteServiceOutput{}, nil)
			},
			call: func(a *ECSAdapter) error {
				_, err := a.DeleteService(ctx, &ecs.DeleteServiceInput{Service: aws.String("s")})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := ecsmocks.NewECSClientPort(t)
			tt.setup(mockClient)
			adapter := &ECSAdapter{client: mockClient}
			assert.NoError(t, tt.call(adapter))
		})
	}
}

func TestECSAdapter_PropagatesError(t *testing.T) {
	ctx := context.Background()
	wantErr := assert.AnError
	mockClient := ecsmocks.NewECSClientPort(t)
	mockClient.EXPECT().ListClusters(ctx, mock.Anything).Return(nil, wantErr)

	adapter := &ECSAdapter{client: mockClient}
	out, err := adapter.ListClusters(ctx, &ecs.ListClustersInput{})

	assert.Nil(t, out)
	assert.ErrorIs(t, err, wantErr)
}
