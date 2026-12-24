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

func TestSSM_RegisterDuplicateFails(t *testing.T) {
	ssmPort := mockports.NewSSMPort(t)
	proxy := &ssmTestProxy{ssm: ssmPort}
	reg := NewRegistry(false)
	require.NoError(t, RegisterSSM(reg, proxy))
	err := RegisterSSM(reg, proxy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate tool name")
}

func TestSSM_DecodeErrors(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args string
	}{
		{"describe parameters", "ssm_describe_parameters_or_batch_get", `{"bogus":1}`},
		{"put parameter", "ssm_put_parameter", `{"bogus":1}`},
		{"get parameter", "ssm_get_parameter", `{"bogus":1}`},
		{"delete parameter", "ssm_delete_parameter", `{"bogus":1}`},
		{"get parameter history", "ssm_get_parameter_history", `{"bogus":1}`},
		{"get parameters by path", "ssm_get_parameters_by_path", `{"bogus":1}`},
		{"list tags for resource", "ssm_list_tags_for_resource_get", `{"bogus":1}`},
		{"add tags to resource", "ssm_add_tags_to_resource", `{"bogus":1}`},
		{"remove tags from resource", "ssm_remove_tags_from_resource", `{"bogus":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg, _ := newSSMTestRegistry(t, false)
			_, err := callTool(t, reg, tc.tool, tc.args)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindInvalidArguments, toolErr.Kind)
		})
	}
}

func TestSSM_StringListArgUnmarshal(t *testing.T) {
	cases := []struct {
		name    string
		args    string
		wantErr bool
	}{
		{"array form", `{"names":["/a","/b"]}`, false},
		{"empty string form", `{"names":""}`, false},
		{"null form", `{"names":null}`, false},
		{"bad string", `{"names":"unterminated`, true},
		{"bad array", `{"names":42}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg, ssmPort := newSSMTestRegistry(t, false)
			if tc.wantErr {
				_, err := callTool(t, reg, "ssm_describe_parameters_or_batch_get", tc.args)
				require.Error(t, err)
				return
			}
			if tc.name == "array form" {
				ssmPort.EXPECT().GetParameters(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersInput) bool {
					return len(in.Names) == 2 && in.Names[0] == "/a" && in.Names[1] == "/b"
				})).Return(&ssm.GetParametersOutput{}, nil)
			} else {
				ssmPort.EXPECT().DescribeParameters(mock.Anything, mock.Anything).Return(&ssm.DescribeParametersOutput{}, nil)
			}
			_, err := callTool(t, reg, "ssm_describe_parameters_or_batch_get", tc.args)
			require.NoError(t, err)
		})
	}
}

func TestSSM_StringListArgUnmarshalDirect(t *testing.T) {
	var a ssmStringListArg
	require.Error(t, a.UnmarshalJSON([]byte(`"unterminated`)))
	require.NoError(t, a.UnmarshalJSON([]byte(`null`)))
	require.Nil(t, a)
	require.NoError(t, a.UnmarshalJSON([]byte(`" /a , /b "`)))
	require.Equal(t, []string{"/a", "/b"}, []string(a))
}

func TestSSM_DescribeValidation(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	_, err := callTool(t, reg, "ssm_describe_parameters_or_batch_get", `{"maxResults":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "maxResults must be positive")

	ssmPort := mockports.NewSSMPort(t)
	reg2 := NewRegistry(false)
	require.NoError(t, RegisterSSM(reg2, &ssmTestProxy{ssm: ssmPort}))
	ssmPort.EXPECT().DescribeParameters(mock.Anything, mock.MatchedBy(func(in *ssm.DescribeParametersInput) bool {
		return len(in.ParameterFilters) == 0
	})).Return(&ssm.DescribeParametersOutput{}, nil)
	_, err = callTool(t, reg2, "ssm_describe_parameters_or_batch_get", `{"parameterFilters":[{"key":"  ","option":"Equals","values":["x"]}]}`)
	require.NoError(t, err)
}

func TestSSM_PutParameterFull(t *testing.T) {
	reg, ssmPort := newSSMTestRegistry(t, false)
	ssmPort.EXPECT().PutParameter(mock.Anything, mock.MatchedBy(func(in *ssm.PutParameterInput) bool {
		return aws.ToString(in.KeyId) == "key-1" &&
			aws.ToString(in.AllowedPattern) == "^a.*$" &&
			in.Tier == ssmtypes.ParameterTierAdvanced &&
			aws.ToString(in.Policies) == "{}" &&
			aws.ToString(in.DataType) == "text" &&
			len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
	})).Return(&ssm.PutParameterOutput{Version: 3}, nil)
	result, err := callTool(t, reg, "ssm_put_parameter", `{"name":"/a","value":"v","type":"String","keyId":"key-1","allowedPattern":"^a.*$","tier":"Advanced","policy":"{}","dataType":"text","tags":[{"key":"env","value":"dev"}]}`)
	require.NoError(t, err)
	require.Equal(t, float64(3), asJSONMap(t, result)["Version"])
}

func TestSSM_PutParameterValidation(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	_, err := callTool(t, reg, "ssm_put_parameter", `{"value":"v","type":"String"}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "name is required")

	_, err = callTool(t, reg, "ssm_put_parameter", `{"name":"/a","value":"v","type":"String","tags":[{"value":"dev"}]}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "tags[0].key is required")
}

func TestSSM_GetParameterHistory(t *testing.T) {
	t.Run("requires name", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_get_parameter_history", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "parameterName is required")
	})

	t.Run("negative maxResults", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_get_parameter_history", `{"parameterName":"/a","maxResults":-2}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "maxResults must be positive")
	})

	t.Run("minimal", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParameterHistory(mock.Anything, mock.MatchedBy(func(in *ssm.GetParameterHistoryInput) bool {
			return aws.ToString(in.Name) == "/a" && in.WithDecryption == nil && in.MaxResults == nil && in.NextToken == nil
		})).Return(&ssm.GetParameterHistoryOutput{Parameters: []ssmtypes.ParameterHistory{{Name: aws.String("/a")}}}, nil)
		result, err := callTool(t, reg, "ssm_get_parameter_history", `{"parameterName":"/a"}`)
		require.NoError(t, err)
		require.Len(t, asJSONMap(t, result)["Parameters"].([]any), 1)
	})

	t.Run("full args", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParameterHistory(mock.Anything, mock.MatchedBy(func(in *ssm.GetParameterHistoryInput) bool {
			return aws.ToBool(in.WithDecryption) && aws.ToInt32(in.MaxResults) == 7 && aws.ToString(in.NextToken) == "tok"
		})).Return(&ssm.GetParameterHistoryOutput{NextToken: aws.String("next")}, nil)
		result, err := callTool(t, reg, "ssm_get_parameter_history", `{"parameterName":"/a","withDecryption":true,"maxResults":7,"nextToken":"tok"}`)
		require.NoError(t, err)
		require.Equal(t, "next", asJSONMap(t, result)["NextToken"])
	})

	t.Run("upstream error", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParameterHistory(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "ParameterNotFound", message: "missing"})
		_, err := callTool(t, reg, "ssm_get_parameter_history", `{"parameterName":"/a"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})
}

func TestSSM_GetParametersByPathMore(t *testing.T) {
	t.Run("negative maxResults", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_get_parameters_by_path", `{"path":"/app","maxResults":-1}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "maxResults must be positive")
	})

	t.Run("with decryption and filters", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().GetParametersByPath(mock.Anything, mock.MatchedBy(func(in *ssm.GetParametersByPathInput) bool {
			return aws.ToString(in.Path) == "/app" && in.Recursive == nil && aws.ToBool(in.WithDecryption) &&
				len(in.ParameterFilters) == 1 && aws.ToString(in.ParameterFilters[0].Option) == "Equals"
		})).Return(&ssm.GetParametersByPathOutput{}, nil)
		_, err := callTool(t, reg, "ssm_get_parameters_by_path", `{"path":"/app","withDecryption":true,"parameterFilters":[{"key":"Type","option":"Equals","values":["String"]}]}`)
		require.NoError(t, err)
	})
}

func TestSSM_ListTagsForResourceSuccess(t *testing.T) {
	reg, ssmPort := newSSMTestRegistry(t, false)
	ssmPort.EXPECT().ListTagsForResource(mock.Anything, mock.MatchedBy(func(in *ssm.ListTagsForResourceInput) bool {
		return aws.ToString(in.ResourceId) == "/a" && in.ResourceType == ssmtypes.ResourceTypeForTaggingParameter
	})).Return(&ssm.ListTagsForResourceOutput{
		TagList: []ssmtypes.Tag{{Key: aws.String("env"), Value: aws.String("dev")}},
	}, nil)
	result, err := callTool(t, reg, "ssm_list_tags_for_resource_get", `{"resourceId":"/a","resourceType":"Parameter"}`)
	require.NoError(t, err)
	require.Len(t, asJSONMap(t, result)["TagList"].([]any), 1)
}

func TestSSM_ListTagsForResourceValidation(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	_, err := callTool(t, reg, "ssm_list_tags_for_resource_get", `{"resourceType":"Parameter"}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "resourceId is required")
}

func TestSSM_DeleteParameterValidation(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	_, err := callTool(t, reg, "ssm_delete_parameter", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "parameterName is required")
}

func TestSSM_GetParametersByPathValidation(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	_, err := callTool(t, reg, "ssm_get_parameters_by_path", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "path is required")
}

func TestSSM_AddTagsValidation(t *testing.T) {
	reg, _ := newSSMTestRegistry(t, false)
	_, err := callTool(t, reg, "ssm_add_tags_to_resource", `{"resourceId":"/a","resourceType":"Parameter","tags":[]}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "tags is required")

	_, err = callTool(t, reg, "ssm_add_tags_to_resource", `{"resourceId":"/a","tags":[{"key":"env"}]}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "resourceType is required")

	reg, _ = newSSMTestRegistry(t, false)
	_, err = callTool(t, reg, "ssm_add_tags_to_resource", `{"resourceType":"Parameter","tags":[{"key":"env"}]}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "resourceId is required")

	_, err = callTool(t, reg, "ssm_add_tags_to_resource", `{"resourceId":"/a","resourceType":"Parameter","tags":[{"value":"dev"}]}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "tags[0].key is required")
}

func TestSSM_RemoveTagsFromResource(t *testing.T) {
	t.Run("silent resourceId", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_remove_tags_from_resource", `{"resourceType":"Parameter","tagKeys":["k"]}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "resourceId is required")
	})

	t.Run("silent resourceType", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_remove_tags_from_resource", `{"resourceId":"/a","tagKeys":["k"]}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "resourceType is required")
	})

	t.Run("blank tag key", func(t *testing.T) {
		reg, _ := newSSMTestRegistry(t, false)
		_, err := callTool(t, reg, "ssm_remove_tags_from_resource", `{"resourceId":"/a","resourceType":"Parameter","tagKeys":["k","  "]}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tagKeys[1] is required")
	})

	t.Run("removes tags", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().RemoveTagsFromResource(mock.Anything, mock.MatchedBy(func(in *ssm.RemoveTagsFromResourceInput) bool {
			return aws.ToString(in.ResourceId) == "/a" &&
				in.ResourceType == ssmtypes.ResourceTypeForTaggingParameter &&
				len(in.TagKeys) == 2 && in.TagKeys[0] == "env" && in.TagKeys[1] == "owner"
		})).Return(&ssm.RemoveTagsFromResourceOutput{}, nil)
		_, err := callTool(t, reg, "ssm_remove_tags_from_resource", `{"resourceId":"/a","resourceType":"Parameter","tagKeys":["env","owner"]}`)
		require.NoError(t, err)
	})

	t.Run("upstream error", func(t *testing.T) {
		reg, ssmPort := newSSMTestRegistry(t, false)
		ssmPort.EXPECT().RemoveTagsFromResource(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDenied", message: "denied"})
		_, err := callTool(t, reg, "ssm_remove_tags_from_resource", `{"resourceId":"/a","resourceType":"Parameter","tagKeys":["env"]}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
	})
}
