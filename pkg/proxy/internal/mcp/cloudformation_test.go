package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	cftypes "github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type cfTestProxy struct {
	ports.ProxyService
	cf ports.CloudFormationPort
}

func (p *cfTestProxy) CloudFormation() ports.CloudFormationPort { return p.cf }

func newCFTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.CloudFormationPort) {
	t.Helper()
	cfPort := mockports.NewCloudFormationPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterCloudFormation(reg, &cfTestProxy{cf: cfPort}))
	return reg, cfPort
}

func TestCloudFormation_Registration(t *testing.T) {
	reg, _ := newCFTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 6)
	got := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		got[tool.Name] = tool
	}
	for _, name := range []string{
		"cloudformation_list_stacks",
		"cloudformation_create_stack",
		"cloudformation_describe_stacks",
		"cloudformation_delete_stack",
		"cloudformation_get_template",
		"cloudformation_list_stack_resources",
	} {
		_, ok := got[name]
		require.True(t, ok, "missing tool %q", name)
	}
	require.True(t, got["cloudformation_list_stacks"].ReadOnly)
	require.True(t, got["cloudformation_describe_stacks"].ReadOnly)
	require.True(t, got["cloudformation_get_template"].ReadOnly)
	require.True(t, got["cloudformation_list_stack_resources"].ReadOnly)
	require.True(t, got["cloudformation_delete_stack"].Destructive)
}

func TestCloudFormation_ReadTools(t *testing.T) {
	t.Run("list stacks pagination and status filter passthrough", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		cfPort.EXPECT().ListStacks(mock.Anything, mock.MatchedBy(func(in *cloudformation.ListStacksInput) bool {
			if aws.ToString(in.NextToken) != "tok-1" {
				return false
			}
			if len(in.StackStatusFilter) != 2 {
				return false
			}
			return in.StackStatusFilter[0] == cftypes.StackStatusCreateComplete &&
				in.StackStatusFilter[1] == cftypes.StackStatusRollbackComplete
		})).Return(&cloudformation.ListStacksOutput{
			StackSummaries: []cftypes.StackSummary{
				{StackName: aws.String("alpha"), StackStatus: cftypes.StackStatusCreateComplete},
			},
			NextToken: aws.String("next"),
		}, nil)

		result, err := callTool(t, reg, "cloudformation_list_stacks",
			`{"nextToken":"tok-1","stackStatusFilter":["CREATE_COMPLETE","ROLLBACK_COMPLETE"]}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "next", m["NextToken"])
		require.Len(t, m["StackSummaries"].([]any), 1)
	})

	t.Run("describe stacks requires stackName", func(t *testing.T) {
		reg, _ := newCFTestRegistry(t, false)
		_, err := callTool(t, reg, "cloudformation_describe_stacks", `{}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "stackName is required")
	})

	t.Run("describe stacks success", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		cfPort.EXPECT().DescribeStacks(mock.Anything, mock.MatchedBy(func(in *cloudformation.DescribeStacksInput) bool {
			return aws.ToString(in.StackName) == "alpha"
		})).Return(&cloudformation.DescribeStacksOutput{
			Stacks: []cftypes.Stack{{StackName: aws.String("alpha"), StackStatus: cftypes.StackStatusCreateComplete}},
		}, nil)
		result, err := callTool(t, reg, "cloudformation_describe_stacks", `{"stackName":"alpha"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Stacks"].([]any), 1)
	})

	t.Run("get template requires stackName and succeeds", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		_, err := callTool(t, reg, "cloudformation_get_template", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stackName is required")

		cfPort.EXPECT().GetTemplate(mock.Anything, mock.MatchedBy(func(in *cloudformation.GetTemplateInput) bool {
			return aws.ToString(in.StackName) == "alpha"
		})).Return(&cloudformation.GetTemplateOutput{TemplateBody: aws.String("{}")}, nil)
		result, err := callTool(t, reg, "cloudformation_get_template", `{"stackName":"alpha"}`)
		require.NoError(t, err)
		require.Equal(t, "{}", asJSONMap(t, result)["TemplateBody"])
	})

	t.Run("list stack resources requires stackName and passes nextToken", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		_, err := callTool(t, reg, "cloudformation_list_stack_resources", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stackName is required")

		cfPort.EXPECT().ListStackResources(mock.Anything, mock.MatchedBy(func(in *cloudformation.ListStackResourcesInput) bool {
			return aws.ToString(in.StackName) == "alpha" && aws.ToString(in.NextToken) == "tok"
		})).Return(&cloudformation.ListStackResourcesOutput{
			StackResourceSummaries: []cftypes.StackResourceSummary{
				{LogicalResourceId: aws.String("Bucket"), ResourceType: aws.String("AWS::S3::Bucket")},
			},
			NextToken: aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "cloudformation_list_stack_resources", `{"stackName":"alpha","nextToken":"tok"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "next", m["NextToken"])
		require.Len(t, m["StackResourceSummaries"].([]any), 1)
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		cfPort.EXPECT().ListStacks(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "ValidationError", message: "bad request"})
		_, err := callTool(t, reg, "cloudformation_list_stacks", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ValidationError")
	})
}

func TestCloudFormation_WriteTools(t *testing.T) {
	t.Run("create stack validation", func(t *testing.T) {
		reg, _ := newCFTestRegistry(t, false)
		_, err := callTool(t, reg, "cloudformation_create_stack", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stackName is required")

		_, err = callTool(t, reg, "cloudformation_create_stack", `{"stackName":"alpha"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "templateBody or templateUrl is required")
	})

	t.Run("create stack passes fields", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		cfPort.EXPECT().CreateStack(mock.Anything, mock.MatchedBy(func(in *cloudformation.CreateStackInput) bool {
			return aws.ToString(in.StackName) == "alpha" &&
				aws.ToString(in.TemplateBody) == "{}" &&
				len(in.Parameters) == 1 &&
				aws.ToString(in.Parameters[0].ParameterKey) == "Key" &&
				aws.ToString(in.Parameters[0].ParameterValue) == "Val" &&
				len(in.Capabilities) == 1 &&
				in.Capabilities[0] == cftypes.CapabilityCapabilityIam &&
				len(in.Tags) == 1 &&
				aws.ToString(in.Tags[0].Key) == "env" &&
				in.OnFailure == cftypes.OnFailureRollback &&
				aws.ToBool(in.EnableTerminationProtection) &&
				aws.ToInt32(in.TimeoutInMinutes) == 15
		})).Return(&cloudformation.CreateStackOutput{StackId: aws.String("arn:stack:alpha")}, nil)

		result, err := callTool(t, reg, "cloudformation_create_stack",
			`{"stackName":"alpha","templateBody":"{}","parameters":[{"parameterKey":"Key","parameterValue":"Val"}],"capabilities":["CAPABILITY_IAM"],"tags":[{"key":"env","value":"dev"}],"onFailure":"ROLLBACK","enableTerminationProtection":true,"timeoutInMinutes":15}`)
		require.NoError(t, err)
		require.Equal(t, "arn:stack:alpha", asJSONMap(t, result)["StackId"])
	})

	t.Run("delete stack requires stackName and succeeds", func(t *testing.T) {
		reg, cfPort := newCFTestRegistry(t, false)
		_, err := callTool(t, reg, "cloudformation_delete_stack", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "stackName is required")

		cfPort.EXPECT().DeleteStack(mock.Anything, mock.MatchedBy(func(in *cloudformation.DeleteStackInput) bool {
			return aws.ToString(in.StackName) == "alpha"
		})).Return(&cloudformation.DeleteStackOutput{}, nil)
		_, err = callTool(t, reg, "cloudformation_delete_stack", `{"stackName":"alpha"}`)
		require.NoError(t, err)
	})
}

func TestCloudFormation_ReadOnlyMode(t *testing.T) {
	reg, cfPort := newCFTestRegistry(t, true)
	for _, name := range []string{"cloudformation_create_stack", "cloudformation_delete_stack"} {
		_, err := callTool(t, reg, name, `{"stackName":"alpha","templateBody":"{}"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", name)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", name)
	}

	cfPort.EXPECT().ListStacks(mock.Anything, mock.Anything).Return(&cloudformation.ListStacksOutput{}, nil)
	_, err := callTool(t, reg, "cloudformation_list_stacks", `{}`)
	require.NoError(t, err)
}
