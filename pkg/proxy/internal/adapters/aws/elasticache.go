package aws

import (
	"context"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

type ElastiCacheAdapter struct {
	client ports.ElastiCacheClientPort
}

func NewElastiCacheAdapter(awsCfg aws.Config, endpoint string) ports.ElastiCachePort {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	client := elasticache.NewFromConfig(awsCfg, func(o *elasticache.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.HTTPClient = httpClient
	})
	return &ElastiCacheAdapter{client: client}
}

func (a *ElastiCacheAdapter) DescribeReplicationGroups(ctx context.Context, input *elasticache.DescribeReplicationGroupsInput) (*elasticache.DescribeReplicationGroupsOutput, error) {
	return a.client.DescribeReplicationGroups(ctx, input)
}

func (a *ElastiCacheAdapter) CreateReplicationGroup(ctx context.Context, input *elasticache.CreateReplicationGroupInput) (*elasticache.CreateReplicationGroupOutput, error) {
	return a.client.CreateReplicationGroup(ctx, input)
}

func (a *ElastiCacheAdapter) DeleteReplicationGroup(ctx context.Context, input *elasticache.DeleteReplicationGroupInput) (*elasticache.DeleteReplicationGroupOutput, error) {
	return a.client.DeleteReplicationGroup(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeCacheClusters(ctx context.Context, input *elasticache.DescribeCacheClustersInput) (*elasticache.DescribeCacheClustersOutput, error) {
	return a.client.DescribeCacheClusters(ctx, input)
}

func (a *ElastiCacheAdapter) CreateCacheCluster(ctx context.Context, input *elasticache.CreateCacheClusterInput) (*elasticache.CreateCacheClusterOutput, error) {
	return a.client.CreateCacheCluster(ctx, input)
}

func (a *ElastiCacheAdapter) DeleteCacheCluster(ctx context.Context, input *elasticache.DeleteCacheClusterInput) (*elasticache.DeleteCacheClusterOutput, error) {
	return a.client.DeleteCacheCluster(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeCacheParameterGroups(ctx context.Context, input *elasticache.DescribeCacheParameterGroupsInput) (*elasticache.DescribeCacheParameterGroupsOutput, error) {
	return a.client.DescribeCacheParameterGroups(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeCacheParameters(ctx context.Context, input *elasticache.DescribeCacheParametersInput) (*elasticache.DescribeCacheParametersOutput, error) {
	return a.client.DescribeCacheParameters(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeCacheSubnetGroups(ctx context.Context, input *elasticache.DescribeCacheSubnetGroupsInput) (*elasticache.DescribeCacheSubnetGroupsOutput, error) {
	return a.client.DescribeCacheSubnetGroups(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeCacheSecurityGroups(ctx context.Context, input *elasticache.DescribeCacheSecurityGroupsInput) (*elasticache.DescribeCacheSecurityGroupsOutput, error) {
	return a.client.DescribeCacheSecurityGroups(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeSnapshots(ctx context.Context, input *elasticache.DescribeSnapshotsInput) (*elasticache.DescribeSnapshotsOutput, error) {
	return a.client.DescribeSnapshots(ctx, input)
}

func (a *ElastiCacheAdapter) DescribeUpdateActions(ctx context.Context, input *elasticache.DescribeUpdateActionsInput) (*elasticache.DescribeUpdateActionsOutput, error) {
	return a.client.DescribeUpdateActions(ctx, input)
}
