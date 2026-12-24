package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type ssmTestProxy struct {
	ports.ProxyService
	ssm ports.SSMPort
}

func (p *ssmTestProxy) SSM() ports.SSMPort { return p.ssm }

func newSSMTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.SSMPort) {
	t.Helper()
	ssmPort := mockports.NewSSMPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterSSM(reg, &ssmTestProxy{ssm: ssmPort}))
	return reg, ssmPort
}

func TestSSM_Registration(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 9)
	names := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		names[tool.Name] = tool
	}
	want := []string{
		"ssm_describe_parameters_or_batch_get",
		"ssm_put_parameter",
		"ssm_get_parameter",
		"ssm_delete_parameter",
		"ssm_get_parameter_history",
		"ssm_get_parameters_by_path",
		"ssm_list_tags_for_resource_get",
		"ssm_add_tags_to_resource",
		"ssm_remove_tags_from_resource",
	}
	for _, name := range want {
		_, ok := names[name]
		require.True(t, ok, "missing tool %q", name)
	}
}

func TestSSM_ReadTools(t *testing.T) {
	t.Run("describe parameters pagination passthrough", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().DescribeParameters(mock.Anything, mock.MatchedBy(func(in *ssm.DescribeParametersInput) bool {
			return aws.ToInt32(in.MaxResults) == 10 && aws.ToString(in.NextToken) == "tok" &&
				len(in.ParameterFilters) == 1 && aws.ToString(in.ParameterFilters[0].Key) == "Name"
		})).Return(&ssm.DescribeParametersOutput{
			Parameters: []ssmtypes.ParameterMetadata{{Name: aws.String("/app/a")}},
			NextToken:  aws.String("next"),
		}, nil)
		result, err := callTool(t, reg, "ssm_describe_parameters_or_batch_get", `{"maxResults":10,"nextToken":"tok","parameterFilters":[{"key":"Name","values":["/app"]}]}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])
	})

	t.Run("batch get when names supplied", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParameters(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersInput) bool {
			return len(in.Names) == 2 && in.Names[0] == "/a" && in.Names[1] == "/b" && aws.ToBool(in.WithDecryption)
		})).Return(&ssm.GetParametersOutput{
			Parameters: []ssmtypes.Parameter{{Name: aws.String("/a"), Value: aws.String("1")}},
		}, nil)
		result, err := callTool(t, reg, "ssm_describe_parameters_or_batch_get", `{"names":"/a, /b","withDecryption":true}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Parameters"].([]any), 1)
	})

	t.Run("get parameter requires name", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_get_parameter", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "parameterName is required")
	})

	t.Run("get parameter success", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParameter(mock.Anything, mock.MatchedBy(func(in *ssm.GetParameterInput) bool {
			return aws.ToString(in.Name) == "/app/key"
		})).Return(&ssm.GetParameterOutput{Parameter: &ssmtypes.Parameter{Value: aws.String("v")}}, nil)
		result, err := callTool(t, reg, "ssm_get_parameter", `{"parameterName":"/app/key"}`)
		require.NoError(t, err)
		require.Equal(t, "v", asJSONMap(t, result)["Parameter"].(map[string]any)["Value"])
	})

	t.Run("get parameters by path pagination", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParametersByPath(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersByPathInput) bool {
			return aws.ToString(in.Path) == "/app" && aws.ToBool(in.Recursive) &&
				aws.ToInt32(in.MaxResults) == 5 && aws.ToString(in.NextToken) == "tok"
		})).Return(&ssm.GetParametersByPathOutput{NextToken: aws.String("next")}, nil)
		result, err := callTool(t, reg, "ssm_get_parameters_by_path", `{"path":"/app","recursive":true,"maxResults":5,"nextToken":"tok"}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])
	})

	t.Run("list tags requires fields", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_list_tags_for_resource_get", `{"resourceId":"p"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "resourceType is required")
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParameter(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "ParameterNotFound", message: "missing"})
		_, err := callTool(t, reg, "ssm_get_parameter", `{"parameterName":"/nope"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ParameterNotFound")
	})
}

func TestSSM_WriteTools(t *testing.T) {
	t.Run("put parameter validation", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_put_parameter", `{"name":"/a","type":"String"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "value is required")
		_, err = callTool(t, reg, "ssm_put_parameter", `{"name":"/a","value":"v"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "type is required")
	})

	t.Run("put parameter success", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().PutParameter(mock.Anything, mock.MatchedBy(func(in *ssm.PutParameterInput) bool {
			return aws.ToString(in.Name) == "/a" && aws.ToString(in.Value) == "v" &&
				in.Type == ssmtypes.ParameterTypeString && aws.ToBool(in.Overwrite) &&
				aws.ToString(in.Description) == "desc"
		})).Return(&ssm.PutParameterOutput{Version: 2}, nil)
		result, err := callTool(t, reg, "ssm_put_parameter", `{"name":"/a","value":"v","type":"String","overwrite":true,"description":"desc"}`)
		require.NoError(t, err)
		require.Equal(t, float64(2), asJSONMap(t, result)["Version"])
	})

	t.Run("add tags validates and passes tags", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_add_tags_to_resource", `{"resourceId":"p","resourceType":"Parameter"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tags is required")
		ssmPort.EXPECT().AddTagsToResource(mock.Anything, mock.MatchedBy(func(in *ssm.AddTagsToResourceInput) bool {
			return aws.ToString(in.ResourceId) == "p" && in.ResourceType == ssmtypes.ResourceTypeForTaggingParameter &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
		})).Return(&ssm.AddTagsToResourceOutput{}, nil)
		_, err = callTool(t, reg, "ssm_add_tags_to_resource", `{"resourceId":"p","resourceType":"Parameter","tags":[{"key":"env","value":"dev"}]}`)
		require.NoError(t, err)
	})

	t.Run("remove tags requires tagKeys", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_remove_tags_from_resource", `{"resourceId":"p","resourceType":"Parameter"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tagKeys is required")
	})

	t.Run("delete parameter", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().DeleteParameter(mock.Anything, mock.MatchedBy(func(in *ssm.DeleteParameterInput) bool {
			return aws.ToString(in.Name) == "/a"
		})).Return(&ssm.DeleteParameterOutput{}, nil)
		_, err := callTool(t, reg, "ssm_delete_parameter", `{"parameterName":"/a"}`)
		require.NoError(t, err)
	})
}

func TestSSM_ReadOnlyMode(t *testing.T) {
	reg, ssmPort := newSSMTestRegistry(t, true)
	for _, tool := range []string{"ssm_put_parameter", "ssm_delete_parameter", "ssm_add_tags_to_resource", "ssm_remove_tags_from_resource"} {
		_, err := callTool(t, reg, tool, `{"name":"/a","value":"v","type":"String"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", tool)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", tool)
	}
	ssmPort.EXPECT().GetParameter(mock.Anything, mock.Anything).Return(&ssm.GetParameterOutput{}, nil)
	_, err := callTool(t, reg, "ssm_get_parameter", `{"parameterName":"/a"}`)
	require.NoError(t, err)
}
