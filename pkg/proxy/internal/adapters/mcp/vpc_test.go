package mcp

import (
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestVPCAdapter(t *testing.T) {
	port := mockports.NewVpcPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{vpc: port}, mcpservice.RegisterVPC, RegisterVPCTools)
	if len(srv.ToolNames()) != 32 {
		t.Fatalf("registered tools = %d, want 32", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	for _, name := range []string{"vpc_vpc_describe_vpcs", "vpc_vpc_create_vpc", "vpc_vpc_release_elastic_ip"} {
		if _, ok := byName[name]; !ok {
			t.Fatalf("missing %s", name)
		}
	}
	assertRequired(t, byName["vpc_vpc_create_vpc"], "cidrBlock")
	assertRequired(t, byName["vpc_vpc_delete_vpc"], "vpcId")
	if !*byName["vpc_vpc_delete_vpc"].Annotations.DestructiveHint {
		t.Error("delete vpc should be destructive")
	}
	if !*byName["vpc_vpc_detach_internet_gateway"].Annotations.DestructiveHint {
		t.Error("detach internet gateway should be destructive")
	}
	for _, prop := range []string{"nextToken", "maxResults"} {
		if hasProperty(byName["vpc_vpc_describe_elastic_ips"], prop) {
			t.Errorf("vpc_vpc_describe_elastic_ips schema must not advertise unsupported property %q", prop)
		}
	}

	port.EXPECT().DescribeVpcs(mock.Anything, mock.MatchedBy(func(in *ec2.DescribeVpcsInput) bool {
		return aws.ToString(in.NextToken) == "tok" && aws.ToInt32(in.MaxResults) == 5
	})).Return(&ec2.DescribeVpcsOutput{Vpcs: []ec2types.Vpc{{VpcId: aws.String("vpc-1")}}, NextToken: aws.String("next")}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "vpc_vpc_describe_vpcs", map[string]any{"nextToken": "tok", "maxResults": 5}))
	if payload["NextToken"] != "next" {
		t.Errorf("NextToken = %v", payload["NextToken"])
	}

	port.EXPECT().CreateVpc(mock.Anything, mock.MatchedBy(func(in *ec2.CreateVpcInput) bool {
		return aws.ToString(in.CidrBlock) == "10.0.0.0/16"
	})).Return(&ec2.CreateVpcOutput{Vpc: &ec2types.Vpc{VpcId: aws.String("vpc-1")}}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "vpc_vpc_create_vpc", map[string]any{"cidrBlock": "10.0.0.0/16"}))
	if payload["Vpc"].(map[string]any)["VpcId"] != "vpc-1" {
		t.Errorf("Vpc = %v", payload["Vpc"])
	}

	res := srv.Invoke(t.Context(), "vpc_vpc_create_vpc", map[string]any{})
	if !res.IsError || resultText(res) != `tool "vpc_vpc_create_vpc": invalid arguments: cidrBlock is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	port.EXPECT().DescribeVpcs(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "vpc_vpc_describe_vpcs", map[string]any{})
	if !res.IsError || resultText(res) != `tool "vpc_vpc_describe_vpcs": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	res = srv.Invoke(t.Context(), "vpc_vpc_describe_elastic_ips", map[string]any{"nextToken": "tok"})
	if !res.IsError || !strings.Contains(resultText(res), "invalid arguments") {
		t.Errorf("unsupported pagination error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{vpc: port}, mcpservice.RegisterVPC, RegisterVPCTools)
	res = roSrv.Invoke(t.Context(), "vpc_vpc_delete_vpc", map[string]any{"vpcId": "vpc-1"})
	if !res.IsError || resultText(res) != `tool "vpc_vpc_delete_vpc": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
