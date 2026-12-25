package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type LambdaTestProxy struct {
	ports.ProxyService
	port ports.LambdaPort
}

func (p *LambdaTestProxy) Lambda() ports.LambdaPort { return p.port }
func (p *LambdaTestProxy) Region() string           { return "us-east-1" }

func newLambdaTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.LambdaPort) {
	t.Helper()
	port := mockports.NewLambdaPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterLambda(reg, &LambdaTestProxy{port: port}))
	return reg, port
}

func TestLambda_Registration(t *testing.T) {
	reg, _ := newLambdaTestRegistry(t, false)
	want := []string{
		"lambda_list_functions",
		"lambda_create_function",
		"lambda_get_function",
		"lambda_delete_function",
		"lambda_invoke_function",
		"lambda_update_function_configuration",
		"lambda_update_function_code",
		"lambda_get_function_configuration",
		"lambda_list_event_source_mappings",
		"lambda_create_event_source_mapping",
		"lambda_get_event_source_mapping",
		"lambda_delete_event_source_mapping",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"lambda_list_functions": true, "lambda_create_function": false, "lambda_get_function": true, "lambda_delete_function": false, "lambda_invoke_function": false, "lambda_update_function_configuration": false, "lambda_update_function_code": false, "lambda_get_function_configuration": true, "lambda_list_event_source_mappings": true, "lambda_create_event_source_mapping": false, "lambda_get_event_source_mapping": true, "lambda_delete_event_source_mapping": false}
	wantDestructive := map[string]bool{"lambda_list_functions": false, "lambda_create_function": false, "lambda_get_function": false, "lambda_delete_function": true, "lambda_invoke_function": false, "lambda_update_function_configuration": false, "lambda_update_function_code": false, "lambda_get_function_configuration": false, "lambda_list_event_source_mappings": false, "lambda_create_event_source_mapping": false, "lambda_get_event_source_mapping": false, "lambda_delete_event_source_mapping": true}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestLambda_Validation(t *testing.T) {
	reg, _ := newLambdaTestRegistry(t, false)
	_, err := callTool(t, reg, "lambda_list_functions", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "lambda_get_function", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "functionName is required")
	_, err = callTool(t, reg, "lambda_list_functions", `{"maxItems":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "maxItems must be positive")
}

func TestLambda_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newLambdaTestRegistry(t, false)
	port.Mock.On("ListFunctions", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "lambda_list_functions", `{"marker":"m","maxItems":5}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListFunctions", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "lambda_list_functions", `{"marker":"m","maxItems":5}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestLambda_ReadOnlyMode(t *testing.T) {
	reg, port := newLambdaTestRegistry(t, true)
	for _, def := range lambdaOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("lambda", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListFunctions", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "lambda_list_functions", `{"marker":"m","maxItems":5}`)
	require.NoError(t, err)
}

func TestLambda_ReadWriteDestructive(t *testing.T) {
	reg, port := newLambdaTestRegistry(t, false)
	port.EXPECT().ListFunctions(mock.Anything, mock.MatchedBy(func(in *lambda.ListFunctionsInput) bool {
		return aws.ToString(in.Marker) == "m" && aws.ToInt32(in.MaxItems) == 5
	})).Return(&lambda.ListFunctionsOutput{NextMarker: aws.String("next")}, nil).Once()
	res, err := callTool(t, reg, "lambda_list_functions", `{"marker":"m","maxItems":5}`)
	require.NoError(t, err)
	require.Equal(t, "next", asJSONMap(t, res)["NextMarker"])

	port.EXPECT().CreateFunction(mock.Anything, mock.MatchedBy(func(in *lambda.CreateFunctionInput) bool {
		return aws.ToString(in.FunctionName) == "fn" && in.Runtime == "python3.12" && aws.ToString(in.Role) == "arn" && in.Code != nil
	})).Return(&lambda.CreateFunctionOutput{}, nil).Once()
	_, err = callTool(t, reg, "lambda_create_function", `{"functionName":"fn","runtime":"python3.12","role":"arn","handler":"index.handler","code":{"zipFile":"aGVsbG8="}}`)
	require.NoError(t, err)

	port.EXPECT().DeleteFunction(mock.Anything, mock.MatchedBy(func(in *lambda.DeleteFunctionInput) bool {
		return aws.ToString(in.FunctionName) == "fn"
	})).Return(&lambda.DeleteFunctionOutput{}, nil).Once()
	_, err = callTool(t, reg, "lambda_delete_function", `{"functionName":"fn"}`)
	require.NoError(t, err)
}

func TestLambda_InvokeQuirk(t *testing.T) {
	reg, port := newLambdaTestRegistry(t, false)
	port.EXPECT().Invoke(mock.Anything, mock.MatchedBy(func(in *lambda.InvokeInput) bool {
		return aws.ToString(in.FunctionName) == "fn" && string(in.Payload) == "hello"
	})).Return(&lambda.InvokeOutput{StatusCode: 200, Payload: []byte("world"), FunctionError: aws.String("Unhandled")}, nil).Once()
	res, err := callTool(t, reg, "lambda_invoke_function", `{"functionName":"fn","payload":"aGVsbG8="}`)
	require.NoError(t, err)
	payload := asJSONMap(t, res)
	require.Equal(t, "d29ybGQ=", payload["Payload"])
	require.Equal(t, float64(200), payload["StatusCode"])
	require.Equal(t, "Unhandled", payload["FunctionError"])
}
