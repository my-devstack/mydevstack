package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

func TestIAMAdapter(t *testing.T) {
	port := mockports.NewIAMPort(t)
	srv := newAdapterServerFor(t, false, &adapterAllTestProxy{iam: port}, mcpservice.RegisterIAM, RegisterIAMTools)
	if len(srv.ToolNames()) != 29 {
		t.Fatalf("registered tools = %d, want 29", len(srv.ToolNames()))
	}
	byName := map[string]mcplib.Tool{}
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	if _, ok := byName["iam_list_policies_or_get_by_arn"]; !ok {
		t.Fatal("missing iam_list_policies_or_get_by_arn")
	}
	assertRequired(t, byName["iam_list_policies_or_get_by_arn"])
	assertRequired(t, byName["iam_create_user"], "userName")
	if !*byName["iam_delete_user"].Annotations.DestructiveHint {
		t.Error("delete user should be destructive")
	}

	port.EXPECT().ListUsers(mock.Anything, mock.MatchedBy(func(in *iam.ListUsersInput) bool {
		return aws.ToString(in.Marker) == "tok" && aws.ToInt32(in.MaxItems) == 15
	})).Return(&iam.ListUsersOutput{Users: []iamtypes.User{{UserName: aws.String("test-user")}}, Marker: aws.String("next")}, nil)
	payload := adapterJSONMap(t, srv.Invoke(t.Context(), "iam_list_users", map[string]any{"marker": "tok", "maxItems": 15}))
	if payload["Marker"] != "next" {
		t.Errorf("Marker = %v", payload["Marker"])
	}

	port.EXPECT().GetPolicy(mock.Anything, mock.MatchedBy(func(in *iam.GetPolicyInput) bool {
		return aws.ToString(in.PolicyArn) == "arn:policy"
	})).Return(&iam.GetPolicyOutput{Policy: &iamtypes.Policy{PolicyName: aws.String("p")}}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "iam_list_policies_or_get_by_arn", map[string]any{"policyArn": "arn:policy"}))
	if payload["Policy"].(map[string]any)["PolicyName"] != "p" {
		t.Errorf("Policy = %v", payload["Policy"])
	}

	port.EXPECT().GetGroup(mock.Anything, mock.MatchedBy(func(in *iam.GetGroupInput) bool {
		return aws.ToString(in.GroupName) == "test-group"
	})).Return(&iam.GetGroupOutput{Users: []iamtypes.User{{UserName: aws.String("u1")}}}, nil)
	payload = adapterJSONMap(t, srv.Invoke(t.Context(), "iam_list_users_for_group", map[string]any{"groupName": "test-group"}))
	if len(payload["Users"].([]any)) != 1 {
		t.Errorf("Users = %v", payload["Users"])
	}

	res := srv.Invoke(t.Context(), "iam_create_user", map[string]any{})
	if !res.IsError || resultText(res) != `tool "iam_create_user": invalid arguments: userName is required` {
		t.Errorf("validation error = %q", resultText(res))
	}

	port.EXPECT().ListUsers(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
	res = srv.Invoke(t.Context(), "iam_list_users", map[string]any{})
	if !res.IsError || resultText(res) != `tool "iam_list_users": AccessDenied: denied` {
		t.Errorf("upstream error = %q", resultText(res))
	}

	roSrv := newAdapterServerFor(t, true, &adapterAllTestProxy{iam: port}, mcpservice.RegisterIAM, RegisterIAMTools)
	res = roSrv.Invoke(t.Context(), "iam_delete_user", map[string]any{"userName": "test-user"})
	if !res.IsError || resultText(res) != `tool "iam_delete_user": blocked: server is in read-only mode (READ_ONLY_MODE=true)` {
		t.Errorf("read-only error = %q", resultText(res))
	}
}
