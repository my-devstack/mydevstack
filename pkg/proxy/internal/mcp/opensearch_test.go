package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/opensearch"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type OpenSearchTestProxy struct {
	ports.ProxyService
	port ports.OpenSearchPort
}

func (p *OpenSearchTestProxy) OpenSearch() ports.OpenSearchPort { return p.port }
func (p *OpenSearchTestProxy) Region() string                   { return "us-east-1" }

func newOpenSearchTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.OpenSearchPort) {
	t.Helper()
	port := mockports.NewOpenSearchPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterOpenSearch(reg, &OpenSearchTestProxy{port: port}))
	return reg, port
}

func TestOpenSearch_Registration(t *testing.T) {
	reg, _ := newOpenSearchTestRegistry(t, false)
	want := []string{
		"opensearch_list_domain_names",
		"opensearch_create_domain",
		"opensearch_describe_domain",
		"opensearch_delete_domain",
		"opensearch_update_domain_config",
		"opensearch_describe_domain_config",
		"opensearch_list_tags",
		"opensearch_add_tags",
		"opensearch_remove_tags",
		"opensearch_get_compatible_versions",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"opensearch_list_domain_names": true, "opensearch_create_domain": false, "opensearch_describe_domain": true, "opensearch_delete_domain": false, "opensearch_update_domain_config": false, "opensearch_describe_domain_config": true, "opensearch_list_tags": true, "opensearch_add_tags": false, "opensearch_remove_tags": false, "opensearch_get_compatible_versions": true}
	wantDestructive := map[string]bool{"opensearch_list_domain_names": false, "opensearch_create_domain": false, "opensearch_describe_domain": false, "opensearch_delete_domain": true, "opensearch_update_domain_config": false, "opensearch_describe_domain_config": false, "opensearch_list_tags": false, "opensearch_add_tags": false, "opensearch_remove_tags": true, "opensearch_get_compatible_versions": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestOpenSearch_Validation(t *testing.T) {
	reg, _ := newOpenSearchTestRegistry(t, false)
	_, err := callTool(t, reg, "opensearch_list_domain_names", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "opensearch_add_tags", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "arn is required")

}

func TestOpenSearch_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newOpenSearchTestRegistry(t, false)
	port.Mock.On("ListDomainNames", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "opensearch_list_domain_names", `{}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListDomainNames", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "opensearch_list_domain_names", `{}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestOpenSearch_ReadOnlyMode(t *testing.T) {
	reg, port := newOpenSearchTestRegistry(t, true)
	for _, def := range opensearchOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("opensearch", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListDomainNames", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "opensearch_list_domain_names", `{}`)
	require.NoError(t, err)
}

func TestOpenSearch_ReadWriteDestructive(t *testing.T) {
	reg, port := newOpenSearchTestRegistry(t, false)
	port.EXPECT().ListDomainNames(mock.Anything, mock.Anything).Return(&opensearch.ListDomainNamesOutput{}, nil).Once()
	_, err := callTool(t, reg, "opensearch_list_domain_names", `{}`)
	require.NoError(t, err)

	port.EXPECT().CreateDomain(mock.Anything, mock.MatchedBy(func(in *opensearch.CreateDomainInput) bool {
		return aws.ToString(in.DomainName) == "dom"
	})).Return(&opensearch.CreateDomainOutput{}, nil).Once()
	_, err = callTool(t, reg, "opensearch_create_domain", `{"domainName":"dom"}`)
	require.NoError(t, err)

	port.EXPECT().DeleteDomain(mock.Anything, mock.MatchedBy(func(in *opensearch.DeleteDomainInput) bool {
		return aws.ToString(in.DomainName) == "dom"
	})).Return(&opensearch.DeleteDomainOutput{}, nil).Once()
	_, err = callTool(t, reg, "opensearch_delete_domain", `{"domainName":"dom"}`)
	require.NoError(t, err)
}

func TestOpenSearch_TagQuirks(t *testing.T) {
	reg, port := newOpenSearchTestRegistry(t, false)
	port.EXPECT().AddTags(mock.Anything, mock.MatchedBy(func(in *opensearch.AddTagsInput) bool {
		return aws.ToString(in.ARN) == "arn:aws:es:us-east-1:000000000000:domain/dom" && len(in.TagList) == 1
	})).Return(&opensearch.AddTagsOutput{}, nil).Once()
	_, err := callTool(t, reg, "opensearch_add_tags", `{"arn":"arn:aws:es:us-east-1:000000000000:domain/dom","tagList":[{"key":"k","value":"v"}]}`)
	require.NoError(t, err)

	port.EXPECT().RemoveTags(mock.Anything, mock.MatchedBy(func(in *opensearch.RemoveTagsInput) bool {
		return aws.ToString(in.ARN) == "arn:aws:es:us-east-1:000000000000:domain/dom" && len(in.TagKeys) == 1 && in.TagKeys[0] == "k"
	})).Return(&opensearch.RemoveTagsOutput{}, nil).Once()
	_, err = callTool(t, reg, "opensearch_remove_tags", `{"arn":"arn:aws:es:us-east-1:000000000000:domain/dom","tagKeys":["k"]}`)
	require.NoError(t, err)
}
