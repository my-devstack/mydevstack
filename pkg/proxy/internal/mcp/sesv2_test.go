package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type SESv2TestProxy struct {
	ports.ProxyService
	port ports.SESv2Port
}

func (p *SESv2TestProxy) SESv2() ports.SESv2Port { return p.port }
func (p *SESv2TestProxy) Region() string         { return "us-east-1" }

func newSESv2TestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.SESv2Port) {
	t.Helper()
	port := mockports.NewSESv2Port(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterSESv2(reg, &SESv2TestProxy{port: port}))
	return reg, port
}

func TestSESv2_Registration(t *testing.T) {
	reg, _ := newSESv2TestRegistry(t, false)
	want := []string{
		"sesv2_list_email_identities",
		"sesv2_create_email_identity",
		"sesv2_get_email_identity",
		"sesv2_delete_email_identity",
		"sesv2_send_email",
		"sesv2_send_bulk_email",
		"sesv2_list_email_templates",
		"sesv2_create_email_template",
		"sesv2_get_email_template",
		"sesv2_update_email_template",
		"sesv2_delete_email_template",
		"sesv2_list_custom_verification_email_templates",
		"sesv2_get_custom_verification_email_template",
		"sesv2_list_dedicated_ip_pools",
		"sesv2_get_dedicated_ip_pool",
		"sesv2_get_dedicated_ip_pool_warmup_attributes",
		"sesv2_list_suppressed_destinations",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"sesv2_list_email_identities": true, "sesv2_create_email_identity": false, "sesv2_get_email_identity": true, "sesv2_delete_email_identity": false, "sesv2_send_email": false, "sesv2_send_bulk_email": false, "sesv2_list_email_templates": true, "sesv2_create_email_template": false, "sesv2_get_email_template": true, "sesv2_update_email_template": false, "sesv2_delete_email_template": false, "sesv2_list_custom_verification_email_templates": true, "sesv2_get_custom_verification_email_template": true, "sesv2_list_dedicated_ip_pools": true, "sesv2_get_dedicated_ip_pool": true, "sesv2_get_dedicated_ip_pool_warmup_attributes": true, "sesv2_list_suppressed_destinations": true}
	wantDestructive := map[string]bool{"sesv2_list_email_identities": false, "sesv2_create_email_identity": false, "sesv2_get_email_identity": false, "sesv2_delete_email_identity": true, "sesv2_send_email": false, "sesv2_send_bulk_email": false, "sesv2_list_email_templates": false, "sesv2_create_email_template": false, "sesv2_get_email_template": false, "sesv2_update_email_template": false, "sesv2_delete_email_template": true, "sesv2_list_custom_verification_email_templates": false, "sesv2_get_custom_verification_email_template": false, "sesv2_list_dedicated_ip_pools": false, "sesv2_get_dedicated_ip_pool": false, "sesv2_get_dedicated_ip_pool_warmup_attributes": false, "sesv2_list_suppressed_destinations": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestSESv2_Validation(t *testing.T) {
	reg, _ := newSESv2TestRegistry(t, false)
	_, err := callTool(t, reg, "sesv2_list_email_identities", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "sesv2_get_email_template", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "templateName is required")
	_, err = callTool(t, reg, "sesv2_list_email_identities", `{"pageSize":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "pageSize must be positive")
}

func TestSESv2_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newSESv2TestRegistry(t, false)
	port.Mock.On("ListEmailIdentities", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "sesv2_list_email_identities", `{"pageSize":5,"nextToken":"t"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListEmailIdentities", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "sesv2_list_email_identities", `{"pageSize":5,"nextToken":"t"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestSESv2_ReadOnlyMode(t *testing.T) {
	reg, port := newSESv2TestRegistry(t, true)
	for _, def := range sesv2OpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("sesv2", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListEmailIdentities", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "sesv2_list_email_identities", `{"pageSize":5,"nextToken":"t"}`)
	require.NoError(t, err)
}

func TestSESv2_ReadWriteDestructive(t *testing.T) {
	reg, port := newSESv2TestRegistry(t, false)
	port.EXPECT().ListEmailIdentities(mock.Anything, mock.MatchedBy(func(in *sesv2.ListEmailIdentitiesInput) bool {
		return aws.ToInt32(in.PageSize) == 5 && aws.ToString(in.NextToken) == "t"
	})).Return(&sesv2.ListEmailIdentitiesOutput{NextToken: aws.String("next")}, nil).Once()
	res, err := callTool(t, reg, "sesv2_list_email_identities", `{"pageSize":5,"nextToken":"t"}`)
	require.NoError(t, err)
	require.Equal(t, "next", asJSONMap(t, res)["NextToken"])

	port.EXPECT().CreateEmailTemplate(mock.Anything, mock.MatchedBy(func(in *sesv2.CreateEmailTemplateInput) bool {
		return aws.ToString(in.TemplateName) == "tpl" && in.TemplateContent != nil
	})).Return(&sesv2.CreateEmailTemplateOutput{}, nil).Once()
	_, err = callTool(t, reg, "sesv2_create_email_template", `{"templateName":"tpl","templateContent":{"subject":"Hi","html":"<p>x</p>"}}`)
	require.NoError(t, err)

	port.EXPECT().DeleteEmailTemplate(mock.Anything, mock.MatchedBy(func(in *sesv2.DeleteEmailTemplateInput) bool {
		return aws.ToString(in.TemplateName) == "tpl"
	})).Return(&sesv2.DeleteEmailTemplateOutput{}, nil).Once()
	_, err = callTool(t, reg, "sesv2_delete_email_template", `{"templateName":"tpl"}`)
	require.NoError(t, err)
}

func TestSESv2_SendAndStubQuirks(t *testing.T) {
	reg, port := newSESv2TestRegistry(t, false)
	port.EXPECT().SendEmail(mock.Anything, mock.MatchedBy(func(in *sesv2.SendEmailInput) bool {
		return in.Destination != nil && len(in.Destination.ToAddresses) == 1 && in.Destination.ToAddresses[0] == "a@b.c" && in.Content != nil
	})).Return(&sesv2.SendEmailOutput{MessageId: aws.String("msg-1")}, nil).Once()
	res, err := callTool(t, reg, "sesv2_send_email", `{"destination":{"toAddresses":["a@b.c"]},"content":{"simple":{"subject":{"data":"Hi"},"body":{"text":{"data":"Body"}}}}}`)
	require.NoError(t, err)
	require.Equal(t, "msg-1", asJSONMap(t, res)["MessageId"])

	res, err = callTool(t, reg, "sesv2_list_dedicated_ip_pools", `{}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res)["pools"])
	res, err = callTool(t, reg, "sesv2_get_dedicated_ip_pool", `{"poolName":"p"}`)
	require.NoError(t, err)
	require.Equal(t, "getDedicatedIpPool not yet implemented", asJSONMap(t, res)["message"])
	res, err = callTool(t, reg, "sesv2_get_dedicated_ip_pool_warmup_attributes", `{"poolName":"p"}`)
	require.NoError(t, err)
	require.Equal(t, "getDedicatedIpWarmupAttributes not yet implemented", asJSONMap(t, res)["message"])
	res, err = callTool(t, reg, "sesv2_get_custom_verification_email_template", `{"templateName":"tpl"}`)
	require.NoError(t, err)
	require.Equal(t, "getCustomVerificationEmailTemplate not yet implemented", asJSONMap(t, res)["message"])
}
