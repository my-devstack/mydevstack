package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	kafkatypes "github.com/aws/aws-sdk-go-v2/service/kafka/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type mskAdapterProxy struct {
	ports.ProxyService
	msk ports.MSKPort
}

func (p *mskAdapterProxy) MSK() ports.MSKPort { return p.msk }

func newMSKAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.MSKPort) {
	t.Helper()
	mskPort := mockports.NewMSKPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterMSK(reg, &mskAdapterProxy{msk: mskPort}); err != nil {
		t.Fatalf("RegisterMSK() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterMSKTools(srv); err != nil {
		t.Fatalf("RegisterMSKTools() error = %v", err)
	}
	return srv, mskPort
}

func mskInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func decodeMSKPayload(t *testing.T, res *mcplib.CallToolResult) map[string]any {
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

func TestRegisterMSKTools_Coverage(t *testing.T) {
	srv, _ := newMSKAdapterServer(t, false)

	want := []string{
		"msk_create_cluster_v2",
		"msk_delete_msk_cluster",
		"msk_describe_cluster_v2",
		"msk_get_bootstrap_brokers",
		"msk_list_clusters_v2",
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
		"msk_list_clusters_v2":      true,
		"msk_describe_cluster_v2":   true,
		"msk_get_bootstrap_brokers": true,
		"msk_create_cluster_v2":     false,
		"msk_delete_msk_cluster":    false,
	}
	destructive := map[string]bool{
		"msk_delete_msk_cluster": true,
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

	assertRequired(t, byName["msk_create_cluster_v2"], "clusterName")
	assertRequired(t, byName["msk_describe_cluster_v2"], "clusterArn")
	assertRequired(t, byName["msk_delete_msk_cluster"], "clusterArn")
	assertRequired(t, byName["msk_get_bootstrap_brokers"], "clusterArn")
	if len(byName["msk_list_clusters_v2"].InputSchema.Required) != 0 {
		t.Errorf("msk_list_clusters_v2 required = %v, want none", byName["msk_list_clusters_v2"].InputSchema.Required)
	}
	for _, p := range []string{"clusterNameFilter", "clusterTypeFilter", "maxResults", "nextToken"} {
		if !hasProperty(byName["msk_list_clusters_v2"], p) {
			t.Errorf("msk_list_clusters_v2 missing property %q", p)
		}
	}
	for _, p := range []string{"tags", "provisioned", "serverless"} {
		if !hasProperty(byName["msk_create_cluster_v2"], p) {
			t.Errorf("msk_create_cluster_v2 missing property %q", p)
		}
	}

	tagsSchema, ok := byName["msk_create_cluster_v2"].InputSchema.Properties["tags"].(map[string]any)
	if !ok {
		t.Fatalf("tags schema = %T, want map", byName["msk_create_cluster_v2"].InputSchema.Properties["tags"])
	}
	additional, ok := tagsSchema["additionalProperties"].(map[string]any)
	if !ok || additional["type"] != "string" {
		t.Errorf("tags additionalProperties = %v, want string schema", tagsSchema["additionalProperties"])
	}
	for _, p := range []string{"provisioned", "serverless"} {
		schema, ok := byName["msk_create_cluster_v2"].InputSchema.Properties[p].(map[string]any)
		if !ok || schema["type"] != "object" {
			t.Errorf("%s schema = %v, want object", p, byName["msk_create_cluster_v2"].InputSchema.Properties[p])
		}
	}
}

func TestServer_InvokeMSK(t *testing.T) {
	t.Run("list clusters v2 delegates filters", func(t *testing.T) {
		srv, mskPort := newMSKAdapterServer(t, false)
		mskPort.EXPECT().ListClustersV2(mock.Anything, mock.MatchedBy(func(in *kafka.ListClustersV2Input) bool {
			return aws.ToString(in.ClusterNameFilter) == "alpha" &&
				aws.ToString(in.ClusterTypeFilter) == "SERVERLESS" &&
				aws.ToInt32(in.MaxResults) == 20 &&
				aws.ToString(in.NextToken) == "tok"
		})).Return(&kafka.ListClustersV2Output{
			ClusterInfoList: []kafkatypes.Cluster{{ClusterName: aws.String("alpha")}},
			NextToken:       aws.String("next"),
		}, nil)
		payload := decodeMSKPayload(t, mskInvoke(t, srv, "msk_list_clusters_v2", map[string]any{
			"clusterNameFilter": "alpha", "clusterTypeFilter": "SERVERLESS", "maxResults": 20, "nextToken": "tok",
		}))
		if payload["NextToken"] != "next" {
			t.Errorf("NextToken = %v", payload["NextToken"])
		}
		clusters, ok := payload["ClusterInfoList"].([]any)
		if !ok || len(clusters) != 1 {
			t.Errorf("ClusterInfoList = %v", payload["ClusterInfoList"])
		}
	})

	t.Run("create cluster v2 delegates fields", func(t *testing.T) {
		srv, mskPort := newMSKAdapterServer(t, false)
		mskPort.EXPECT().CreateClusterV2(mock.Anything, mock.MatchedBy(func(in *kafka.CreateClusterV2Input) bool {
			return aws.ToString(in.ClusterName) == "alpha" &&
				in.Serverless != nil &&
				in.Tags["env"] == "dev"
		})).Return(&kafka.CreateClusterV2Output{ClusterArn: aws.String("arn:cluster")}, nil)
		payload := decodeMSKPayload(t, mskInvoke(t, srv, "msk_create_cluster_v2", map[string]any{
			"clusterName": "alpha",
			"tags":        map[string]any{"env": "dev"},
			"serverless":  map[string]any{},
		}))
		if payload["ClusterArn"] != "arn:cluster" {
			t.Errorf("ClusterArn = %v", payload["ClusterArn"])
		}
	})

	t.Run("describe cluster v2 delegates arn", func(t *testing.T) {
		srv, mskPort := newMSKAdapterServer(t, false)
		mskPort.EXPECT().DescribeClusterV2(mock.Anything, mock.MatchedBy(func(in *kafka.DescribeClusterV2Input) bool {
			return aws.ToString(in.ClusterArn) == "arn:cluster"
		})).Return(&kafka.DescribeClusterV2Output{
			ClusterInfo: &kafkatypes.Cluster{ClusterName: aws.String("alpha")},
		}, nil)
		payload := decodeMSKPayload(t, mskInvoke(t, srv, "msk_describe_cluster_v2", map[string]any{"clusterArn": "arn:cluster"}))
		info, ok := payload["ClusterInfo"].(map[string]any)
		if !ok || info["ClusterName"] != "alpha" {
			t.Errorf("ClusterInfo = %v", payload["ClusterInfo"])
		}
	})

	t.Run("delete cluster delegates arn", func(t *testing.T) {
		srv, mskPort := newMSKAdapterServer(t, false)
		mskPort.EXPECT().DeleteCluster(mock.Anything, mock.MatchedBy(func(in *kafka.DeleteClusterInput) bool {
			return aws.ToString(in.ClusterArn) == "arn:cluster"
		})).Return(&kafka.DeleteClusterOutput{
			ClusterArn: aws.String("arn:cluster"),
			State:      kafkatypes.ClusterStateDeleting,
		}, nil)
		payload := decodeMSKPayload(t, mskInvoke(t, srv, "msk_delete_msk_cluster", map[string]any{"clusterArn": "arn:cluster"}))
		if payload["ClusterArn"] != "arn:cluster" {
			t.Errorf("ClusterArn = %v", payload["ClusterArn"])
		}
	})

	t.Run("get bootstrap brokers delegates arn", func(t *testing.T) {
		srv, mskPort := newMSKAdapterServer(t, false)
		mskPort.EXPECT().GetBootstrapBrokers(mock.Anything, mock.MatchedBy(func(in *kafka.GetBootstrapBrokersInput) bool {
			return aws.ToString(in.ClusterArn) == "arn:cluster"
		})).Return(&kafka.GetBootstrapBrokersOutput{BootstrapBrokerString: aws.String("b-1:9092")}, nil)
		payload := decodeMSKPayload(t, mskInvoke(t, srv, "msk_get_bootstrap_brokers", map[string]any{"clusterArn": "arn:cluster"}))
		if payload["BootstrapBrokerString"] != "b-1:9092" {
			t.Errorf("BootstrapBrokerString = %v", payload["BootstrapBrokerString"])
		}
	})
}

func TestServer_InvokeMSKValidation(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{
			name: "list negative maxResults",
			tool: "msk_list_clusters_v2",
			args: map[string]any{"maxResults": -1},
			want: `tool "msk_list_clusters_v2": invalid arguments: maxResults must be positive`,
		},
		{
			name: "create requires clusterName",
			tool: "msk_create_cluster_v2",
			args: map[string]any{},
			want: `tool "msk_create_cluster_v2": invalid arguments: clusterName is required`,
		},
		{
			name: "create requires provisioned or serverless",
			tool: "msk_create_cluster_v2",
			args: map[string]any{"clusterName": "alpha"},
			want: `tool "msk_create_cluster_v2": invalid arguments: provisioned or serverless configuration is required`,
		},
		{
			name: "describe requires clusterArn",
			tool: "msk_describe_cluster_v2",
			args: map[string]any{},
			want: `tool "msk_describe_cluster_v2": invalid arguments: clusterArn is required`,
		},
		{
			name: "delete requires clusterArn",
			tool: "msk_delete_msk_cluster",
			args: map[string]any{},
			want: `tool "msk_delete_msk_cluster": invalid arguments: clusterArn is required`,
		},
		{
			name: "get bootstrap brokers requires clusterArn",
			tool: "msk_get_bootstrap_brokers",
			args: map[string]any{},
			want: `tool "msk_get_bootstrap_brokers": invalid arguments: clusterArn is required`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newMSKAdapterServer(t, false)
			res := mskInvoke(t, srv, tc.tool, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeMSKReadOnly(t *testing.T) {
	srv, mskPort := newMSKAdapterServer(t, true)

	for _, name := range []string{"msk_create_cluster_v2", "msk_delete_msk_cluster"} {
		res := mskInvoke(t, srv, name, map[string]any{"clusterArn": "arn:cluster", "clusterName": "alpha"})
		if !res.IsError {
			t.Fatalf("%s expected read-only error", name)
		}
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		if got := resultText(res); got != want {
			t.Errorf("%s error text = %q, want %q", name, got, want)
		}
	}

	mskPort.EXPECT().ListClustersV2(mock.Anything, mock.Anything).Return(&kafka.ListClustersV2Output{}, nil)
	if res := mskInvoke(t, srv, "msk_list_clusters_v2", map[string]any{}); res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
