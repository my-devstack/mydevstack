package aws

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	"github.com/aws/aws-sdk-go-v2/service/elasticache/types"
	ecmocks "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/assert"
)

func TestNewElastiCacheAdapter(t *testing.T) {
	adapter := NewElastiCacheAdapter(aws.Config{Region: "us-east-1"}, "http://localhost:4566")
	assert.NotNil(t, adapter)
	assert.IsType(t, &ElastiCacheAdapter{}, adapter)
}

func TestElastiCacheAdapter_DescribeReplicationGroups(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeReplicationGroupsInput{}
	expectedOutput := &elasticache.DescribeReplicationGroupsOutput{ReplicationGroups: []types.ReplicationGroup{{ReplicationGroupId: aws.String("test-cluster"), Status: aws.String("available")}}}

	mockClient.EXPECT().DescribeReplicationGroups(ctx, input).Return(expectedOutput, nil)
	adapter := &ElastiCacheAdapter{client: mockClient}

	output, err := adapter.DescribeReplicationGroups(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestElastiCacheAdapter_CreateReplicationGroup(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.CreateReplicationGroupInput{ReplicationGroupId: aws.String("test-cluster"), ReplicationGroupDescription: aws.String("test cluster")}
	expectedOutput := &elasticache.CreateReplicationGroupOutput{ReplicationGroup: &types.ReplicationGroup{ReplicationGroupId: aws.String("test-cluster")}}

	mockClient.EXPECT().CreateReplicationGroup(ctx, input).Return(expectedOutput, nil)
	adapter := &ElastiCacheAdapter{client: mockClient}

	output, err := adapter.CreateReplicationGroup(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestElastiCacheAdapter_DeleteReplicationGroup(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DeleteReplicationGroupInput{ReplicationGroupId: aws.String("test-cluster")}
	expectedOutput := &elasticache.DeleteReplicationGroupOutput{ReplicationGroup: &types.ReplicationGroup{ReplicationGroupId: aws.String("test-cluster")}}

	mockClient.EXPECT().DeleteReplicationGroup(ctx, input).Return(expectedOutput, nil)
	adapter := &ElastiCacheAdapter{client: mockClient}

	output, err := adapter.DeleteReplicationGroup(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expectedOutput, output)
}

func TestElastiCacheAdapter_DescribeCacheClusters(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeCacheClustersInput{CacheClusterId: aws.String("cc1")}
	expected := &elasticache.DescribeCacheClustersOutput{CacheClusters: []types.CacheCluster{{CacheClusterId: aws.String("cc1")}}}
	mockClient.EXPECT().DescribeCacheClusters(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeCacheClusters(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_CreateCacheCluster(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.CreateCacheClusterInput{CacheClusterId: aws.String("cc1")}
	expected := &elasticache.CreateCacheClusterOutput{CacheCluster: &types.CacheCluster{CacheClusterId: aws.String("cc1")}}
	mockClient.EXPECT().CreateCacheCluster(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).CreateCacheCluster(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DeleteCacheCluster(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DeleteCacheClusterInput{CacheClusterId: aws.String("cc1")}
	expected := &elasticache.DeleteCacheClusterOutput{CacheCluster: &types.CacheCluster{CacheClusterId: aws.String("cc1")}}
	mockClient.EXPECT().DeleteCacheCluster(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DeleteCacheCluster(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DescribeCacheParameterGroups(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeCacheParameterGroupsInput{}
	expected := &elasticache.DescribeCacheParameterGroupsOutput{}
	mockClient.EXPECT().DescribeCacheParameterGroups(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeCacheParameterGroups(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DescribeCacheParameters(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeCacheParametersInput{CacheParameterGroupName: aws.String("pg1")}
	expected := &elasticache.DescribeCacheParametersOutput{}
	mockClient.EXPECT().DescribeCacheParameters(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeCacheParameters(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DescribeCacheSubnetGroups(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeCacheSubnetGroupsInput{}
	expected := &elasticache.DescribeCacheSubnetGroupsOutput{}
	mockClient.EXPECT().DescribeCacheSubnetGroups(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeCacheSubnetGroups(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DescribeCacheSecurityGroups(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeCacheSecurityGroupsInput{}
	expected := &elasticache.DescribeCacheSecurityGroupsOutput{}
	mockClient.EXPECT().DescribeCacheSecurityGroups(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeCacheSecurityGroups(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DescribeSnapshots(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeSnapshotsInput{}
	expected := &elasticache.DescribeSnapshotsOutput{}
	mockClient.EXPECT().DescribeSnapshots(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeSnapshots(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}

func TestElastiCacheAdapter_DescribeUpdateActions(t *testing.T) {
	mockClient := ecmocks.NewElastiCacheClientPort(t)
	ctx := context.Background()
	input := &elasticache.DescribeUpdateActionsInput{}
	expected := &elasticache.DescribeUpdateActionsOutput{}
	mockClient.EXPECT().DescribeUpdateActions(ctx, input).Return(expected, nil)
	out, err := (&ElastiCacheAdapter{client: mockClient}).DescribeUpdateActions(ctx, input)
	assert.NoError(t, err)
	assert.Equal(t, expected, out)
}
