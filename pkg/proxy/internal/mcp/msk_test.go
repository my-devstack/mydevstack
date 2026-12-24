package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	kafkatypes "github.com/aws/aws-sdk-go-v2/service/kafka/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mskTestProxy struct {
	ports.ProxyService
	msk ports.MSKPort
}

func (p *mskTestProxy) MSK() ports.MSKPort { return p.msk }

func newMSKTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.MSKPort) {
	t.Helper()
	mskPort := mockports.NewMSKPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterMSK(reg, &mskTestProxy{msk: mskPort}))
	return reg, mskPort
}

func TestMSK_Registration(t *testing.T) {
	reg, _ := newMSKTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 5)
	names := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		names[tool.Name] = tool
	}
	for _, name := range []string{
		"msk_list_clusters_v2",
		"msk_create_cluster_v2",
		"msk_describe_cluster_v2",
		"msk_delete_msk_cluster",
		"msk_get_bootstrap_brokers",
	} {
		_, ok := names[name]
		require.True(t, ok, "missing tool %q", name)
	}
	require.True(t, names["msk_list_clusters_v2"].ReadOnly)
	require.True(t, names["msk_delete_msk_cluster"].Destructive)
}

func TestMSK_ReadTools(t *testing.T) {
	t.Run("list clusters v2 pagination passthrough", func(t *testing.T) {
		reg, mskPort := newMSKTestRegistry(t, false)
		mskPort.EXPECT().ListClustersV2(mock.Anything, mock.MatchedBy(func(in *kafka.ListClustersV2Input) bool {
			return aws.ToInt32(in.MaxResults) == 20 && aws.ToString(in.NextToken) == "tok" &&
				aws.ToString(in.ClusterNameFilter) == "alpha"
		})).Return(&kafka.ListClustersV2Output{
			ClusterInfoList: []kafkatypes.Cluster{{ClusterName: aws.String("alpha")}},
			NextToken:       aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "msk_list_clusters_v2", `{"maxResults":20,"nextToken":"tok","clusterNameFilter":"alpha"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "next", m["NextToken"])
		require.Len(t, m["ClusterInfoList"].([]any), 1)
	})

	t.Run("list clusters v2 rejects negative maxResults", func(t *testing.T) {
		reg, _ := newMSKTestRegistry(t, false)
		_, err := callTool(t, reg, "msk_list_clusters_v2", `{"maxResults":-1}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "maxResults must be positive")
	})

	t.Run("describe cluster v2 requires arn", func(t *testing.T) {
		reg, _ := newMSKTestRegistry(t, false)
		_, err := callTool(t, reg, "msk_describe_cluster_v2", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "clusterArn is required")
	})

	t.Run("describe cluster v2 success", func(t *testing.T) {
		reg, mskPort := newMSKTestRegistry(t, false)
		mskPort.EXPECT().DescribeClusterV2(mock.Anything, mock.MatchedBy(func(in *kafka.DescribeClusterV2Input) bool {
			return aws.ToString(in.ClusterArn) == "arn:cluster"
		})).Return(&kafka.DescribeClusterV2Output{
			ClusterInfo: &kafkatypes.Cluster{ClusterName: aws.String("alpha")},
		}, nil)
		result, err := callTool(t, reg, "msk_describe_cluster_v2", `{"clusterArn":"arn:cluster"}`)
		require.NoError(t, err)
		require.Equal(t, "alpha", asJSONMap(t, result)["ClusterInfo"].(map[string]any)["ClusterName"])
	})

	t.Run("get bootstrap brokers", func(t *testing.T) {
		reg, mskPort := newMSKTestRegistry(t, false)
		mskPort.EXPECT().GetBootstrapBrokers(mock.Anything, mock.MatchedBy(func(in *kafka.GetBootstrapBrokersInput) bool {
			return aws.ToString(in.ClusterArn) == "arn:cluster"
		})).Return(&kafka.GetBootstrapBrokersOutput{BootstrapBrokerString: aws.String("b-1:9092")}, nil)
		result, err := callTool(t, reg, "msk_get_bootstrap_brokers", `{"clusterArn":"arn:cluster"}`)
		require.NoError(t, err)
		require.Equal(t, "b-1:9092", asJSONMap(t, result)["BootstrapBrokerString"])
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, mskPort := newMSKTestRegistry(t, false)
		mskPort.EXPECT().DescribeClusterV2(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "NotFoundException", message: "missing"})
		_, err := callTool(t, reg, "msk_describe_cluster_v2", `{"clusterArn":"arn:cluster"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "NotFoundException")
	})
}

func TestMSK_WriteTools(t *testing.T) {
	t.Run("create cluster validation", func(t *testing.T) {
		reg, _ := newMSKTestRegistry(t, false)
		_, err := callTool(t, reg, "msk_create_cluster_v2", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "clusterName is required")
		_, err = callTool(t, reg, "msk_create_cluster_v2", `{"clusterName":"alpha"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "provisioned or serverless configuration is required")
	})

	t.Run("create cluster with serverless config", func(t *testing.T) {
		reg, mskPort := newMSKTestRegistry(t, false)
		mskPort.EXPECT().CreateClusterV2(mock.Anything, mock.MatchedBy(func(in *kafka.CreateClusterV2Input) bool {
			return aws.ToString(in.ClusterName) == "alpha" && in.Serverless != nil && in.Tags["env"] == "dev"
		})).Return(&kafka.CreateClusterV2Output{ClusterArn: aws.String("arn:cluster")}, nil)
		result, err := callTool(t, reg, "msk_create_cluster_v2", `{"clusterName":"alpha","tags":{"env":"dev"},"serverless":{"vpcConfigs":[],"clientAuthentication":{}}}`)
		require.NoError(t, err)
		require.Equal(t, "arn:cluster", asJSONMap(t, result)["ClusterArn"])
	})

	t.Run("delete cluster", func(t *testing.T) {
		reg, mskPort := newMSKTestRegistry(t, false)
		mskPort.EXPECT().DeleteCluster(mock.Anything, mock.MatchedBy(func(in *kafka.DeleteClusterInput) bool {
			return aws.ToString(in.ClusterArn) == "arn:cluster"
		})).Return(&kafka.DeleteClusterOutput{ClusterArn: aws.String("arn:cluster"), State: kafkatypes.ClusterStateDeleting}, nil)
		result, err := callTool(t, reg, "msk_delete_msk_cluster", `{"clusterArn":"arn:cluster"}`)
		require.NoError(t, err)
		require.Equal(t, "arn:cluster", asJSONMap(t, result)["ClusterArn"])
	})
}

func TestMSK_ReadOnlyMode(t *testing.T) {
	reg, mskPort := newMSKTestRegistry(t, true)
	for _, name := range []string{"msk_create_cluster_v2", "msk_delete_msk_cluster"} {
		_, err := callTool(t, reg, name, `{"clusterArn":"arn:cluster"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", name)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", name)
	}
	mskPort.EXPECT().ListClustersV2(mock.Anything, mock.Anything).Return(&kafka.ListClustersV2Output{}, nil)
	_, err := callTool(t, reg, "msk_list_clusters_v2", `{}`)
	require.NoError(t, err)
}
