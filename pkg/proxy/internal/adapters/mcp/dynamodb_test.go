package mcp

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type ddbAdapterProxy struct {
	ports.ProxyService
	ddb ports.DynamoDBPort
}

func (p *ddbAdapterProxy) DynamoDB() ports.DynamoDBPort { return p.ddb }

func newDDBAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.DynamoDBPort) {
	t.Helper()
	ddbPort := mockports.NewDynamoDBPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterDynamoDB(reg, &ddbAdapterProxy{ddb: ddbPort}); err != nil {
		t.Fatalf("RegisterDynamoDB() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterDynamoDBTools(srv); err != nil {
		t.Fatalf("RegisterDynamoDBTools() error = %v", err)
	}
	return srv, ddbPort
}

func ddbInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterDynamoDBTools_Coverage(t *testing.T) {
	srv, _ := newDDBAdapterServer(t, false)

	want := []string{
		"dynamodb_batch_get_item",
		"dynamodb_batch_write_item",
		"dynamodb_create_table",
		"dynamodb_delete_item",
		"dynamodb_delete_item_by_body",
		"dynamodb_delete_table",
		"dynamodb_describe_table",
		"dynamodb_describe_time_to_live",
		"dynamodb_get_item",
		"dynamodb_list_tables",
		"dynamodb_put_item",
		"dynamodb_query_table",
		"dynamodb_scan_table",
		"dynamodb_update_item",
		"dynamodb_update_table",
		"dynamodb_update_time_to_live",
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
		"dynamodb_list_tables":           true,
		"dynamodb_describe_table":        true,
		"dynamodb_get_item":              true,
		"dynamodb_query_table":           true,
		"dynamodb_scan_table":            true,
		"dynamodb_batch_get_item":        true,
		"dynamodb_describe_time_to_live": true,
	}
	destructive := map[string]bool{
		"dynamodb_delete_table":        true,
		"dynamodb_delete_item":         true,
		"dynamodb_delete_item_by_body": true,
		"dynamodb_update_time_to_live": true,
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

	assertRequired(t, byName["dynamodb_create_table"], "tableName", "attributeDefinitions", "keySchema")
	assertRequired(t, byName["dynamodb_describe_table"], "tableName")
	assertRequired(t, byName["dynamodb_put_item"], "tableName", "item")
	assertRequired(t, byName["dynamodb_get_item"], "tableName", "key")
	assertRequired(t, byName["dynamodb_delete_item"], "tableName", "key")
	assertRequired(t, byName["dynamodb_delete_item_by_body"], "tableName", "key")
	assertRequired(t, byName["dynamodb_update_item"], "tableName", "key")
	assertRequired(t, byName["dynamodb_query_table"], "tableName")
	assertRequired(t, byName["dynamodb_scan_table"], "tableName")
	assertRequired(t, byName["dynamodb_batch_write_item"], "requestItems")
	assertRequired(t, byName["dynamodb_batch_get_item"], "requestItems")
	assertRequired(t, byName["dynamodb_describe_time_to_live"], "tableName")
	assertRequired(t, byName["dynamodb_update_time_to_live"], "tableName", "timeToLiveSpecification")
	if len(byName["dynamodb_list_tables"].InputSchema.Required) != 0 {
		t.Errorf("dynamodb_list_tables required = %v, want none", byName["dynamodb_list_tables"].InputSchema.Required)
	}

	ttlSchema, ok := byName["dynamodb_update_time_to_live"].InputSchema.Properties["timeToLiveSpecification"].(map[string]any)
	if !ok {
		t.Fatalf("timeToLiveSpecification schema = %T, want map", byName["dynamodb_update_time_to_live"].InputSchema.Properties["timeToLiveSpecification"])
	}
	req, _ := ttlSchema["required"].([]string)
	reqSet := map[string]bool{}
	for _, r := range req {
		reqSet[r] = true
	}
	for _, want := range []string{"attributeName", "enabled"} {
		if !reqSet[want] {
			t.Errorf("timeToLiveSpecification required = %v, want %q", req, want)
		}
	}
}

func TestServer_InvokeDynamoDB(t *testing.T) {
	t.Run("list tables delegates pagination", func(t *testing.T) {
		srv, ddb := newDDBAdapterServer(t, false)
		ddb.EXPECT().ListTables(mock.Anything, mock.MatchedBy(func(in *dynamodb.ListTablesInput) bool {
			return aws.ToString(in.ExclusiveStartTableName) == "orders" && aws.ToInt32(in.Limit) == 5
		})).Return(&dynamodb.ListTablesOutput{
			TableNames:             []string{"users"},
			LastEvaluatedTableName: aws.String("users"),
		}, nil)
		res := ddbInvoke(t, srv, "dynamodb_list_tables", map[string]any{"exclusiveStartTableName": "orders", "limit": 5})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if payload["lastEvaluatedTableName"] != "users" {
			t.Errorf("lastEvaluatedTableName = %v", payload["lastEvaluatedTableName"])
		}
		names, ok := payload["tableNames"].([]any)
		if !ok || len(names) != 1 || names[0] != "users" {
			t.Errorf("tableNames = %v", payload["tableNames"])
		}
	})

	t.Run("put item converts attribute values", func(t *testing.T) {
		srv, ddb := newDDBAdapterServer(t, false)
		ddb.EXPECT().PutItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
			s, ok := in.Item["id"].(*ddbtypes.AttributeValueMemberS)
			return aws.ToString(in.TableName) == "orders" && ok && s.Value == "1"
		})).Return(&dynamodb.PutItemOutput{
			Attributes: map[string]ddbtypes.AttributeValue{
				"id":    &ddbtypes.AttributeValueMemberS{Value: "1"},
				"count": &ddbtypes.AttributeValueMemberN{Value: "7"},
			},
		}, nil)
		res := ddbInvoke(t, srv, "dynamodb_put_item", map[string]any{
			"tableName": "orders",
			"item":      map[string]any{"id": "1"},
		})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		attrs, ok := payload["attributes"].(map[string]any)
		if !ok || attrs["id"] != "1" || attrs["count"] != "7" {
			t.Errorf("attributes = %v", payload["attributes"])
		}
	})

	t.Run("delete item delegates key", func(t *testing.T) {
		srv, ddb := newDDBAdapterServer(t, false)
		ddb.EXPECT().DeleteItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.DeleteItemInput) bool {
			s, ok := in.Key["id"].(*ddbtypes.AttributeValueMemberS)
			return aws.ToString(in.TableName) == "orders" && ok && s.Value == "1"
		})).Return(&dynamodb.DeleteItemOutput{}, nil)
		res := ddbInvoke(t, srv, "dynamodb_delete_item", map[string]any{
			"tableName": "orders",
			"key":       map[string]any{"id": "1"},
		})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if payload["deleted"] != true || payload["tableName"] != "orders" {
			t.Errorf("payload = %v", payload)
		}
	})

	t.Run("get item shapes item", func(t *testing.T) {
		srv, ddb := newDDBAdapterServer(t, false)
		ddb.EXPECT().GetItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
			s, ok := in.Key["id"].(*ddbtypes.AttributeValueMemberS)
			return aws.ToString(in.TableName) == "orders" && ok && s.Value == "1"
		})).Return(&dynamodb.GetItemOutput{
			Item: map[string]ddbtypes.AttributeValue{"id": &ddbtypes.AttributeValueMemberS{Value: "1"}},
		}, nil)
		res := ddbInvoke(t, srv, "dynamodb_get_item", map[string]any{
			"tableName": "orders",
			"key":       map[string]any{"id": "1"},
		})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		item, ok := payload["item"].(map[string]any)
		if !ok || item["id"] != "1" {
			t.Errorf("item = %v", payload["item"])
		}
	})
}

func TestServer_InvokeDynamoDBValidation(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "dynamodb_create_table", args: map[string]any{}, want: `tool "dynamodb_create_table": invalid arguments: tableName is required`},
		{name: "dynamodb_create_table", args: map[string]any{"tableName": "orders"}, want: `tool "dynamodb_create_table": invalid arguments: attributeDefinitions is required`},
		{name: "dynamodb_get_item", args: map[string]any{"tableName": "orders"}, want: `tool "dynamodb_get_item": invalid arguments: key is required`},
		{name: "dynamodb_delete_item", args: map[string]any{"tableName": "orders"}, want: `tool "dynamodb_delete_item": invalid arguments: key is required`},
		{name: "dynamodb_update_time_to_live", args: map[string]any{"tableName": "orders"}, want: `tool "dynamodb_update_time_to_live": invalid arguments: timeToLiveSpecification.attributeName is required`},
		{name: "dynamodb_batch_write_item", args: map[string]any{}, want: `tool "dynamodb_batch_write_item": invalid arguments: requestItems is required`},
		{name: "dynamodb_batch_get_item", args: map[string]any{}, want: `tool "dynamodb_batch_get_item": invalid arguments: requestItems is required`},
	}
	for i, tc := range cases {
		t.Run(tc.name+"/"+strconv.Itoa(i), func(t *testing.T) {
			srv, _ := newDDBAdapterServer(t, false)
			res := ddbInvoke(t, srv, tc.name, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeDynamoDBReadOnly(t *testing.T) {
	srv, ddb := newDDBAdapterServer(t, true)

	res := ddbInvoke(t, srv, "dynamodb_create_table", map[string]any{"tableName": "blocked"})
	if !res.IsError {
		t.Fatal("expected read-only tool error")
	}
	want := `tool "dynamodb_create_table": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
	if got := resultText(res); got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}

	ddb.EXPECT().ListTables(mock.Anything, mock.Anything).Return(&dynamodb.ListTablesOutput{}, nil)
	res = ddbInvoke(t, srv, "dynamodb_list_tables", map[string]any{})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
