package mcp

import (
	"encoding/base64"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type ddbTestProxy struct {
	ports.ProxyService
	ddb ports.DynamoDBPort
}

func (p *ddbTestProxy) DynamoDB() ports.DynamoDBPort { return p.ddb }

func newDDBTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.DynamoDBPort) {
	t.Helper()
	ddbPort := mockports.NewDynamoDBPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterDynamoDB(reg, &ddbTestProxy{ddb: ddbPort}))
	return reg, ddbPort
}

func TestDynamoDB_Registration(t *testing.T) {
	reg, _ := newDDBTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 16)
	byName := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	wantReadOnly := []string{
		"dynamodb_list_tables",
		"dynamodb_describe_table",
		"dynamodb_get_item",
		"dynamodb_query_table",
		"dynamodb_scan_table",
		"dynamodb_batch_get_item",
		"dynamodb_describe_time_to_live",
	}
	wantWrite := []string{
		"dynamodb_create_table",
		"dynamodb_update_table",
		"dynamodb_put_item",
		"dynamodb_update_item",
		"dynamodb_batch_write_item",
	}
	wantDestructive := []string{
		"dynamodb_delete_table",
		"dynamodb_delete_item",
		"dynamodb_delete_item_by_body",
		"dynamodb_update_time_to_live",
	}
	for _, name := range wantReadOnly {
		spec, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.True(t, spec.ReadOnly, "%q must be read-only", name)
	}
	for _, name := range wantWrite {
		spec, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.False(t, spec.ReadOnly, "%q must not be read-only", name)
		require.False(t, spec.Destructive, "%q must not be destructive", name)
	}
	for _, name := range wantDestructive {
		spec, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.False(t, spec.ReadOnly, "%q must not be read-only", name)
		require.True(t, spec.Destructive, "%q must be destructive", name)
	}
}

func TestDynamoDB_ReadTools(t *testing.T) {
	t.Run("list tables pagination passthrough", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().ListTables(mock.Anything, mock.MatchedBy(func(in *dynamodb.ListTablesInput) bool {
			return aws.ToString(in.ExclusiveStartTableName) == "beta" && aws.ToInt32(in.Limit) == 10
		})).Return(&dynamodb.ListTablesOutput{
			TableNames:             []string{"gamma"},
			LastEvaluatedTableName: aws.String("gamma"),
		}, nil)
		result, err := callTool(t, reg, "dynamodb_list_tables", `{"exclusiveStartTableName":"beta","limit":10}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, []any{"gamma"}, m["tableNames"])
		require.Equal(t, "gamma", m["lastEvaluatedTableName"])
	})

	t.Run("list tables empty shape", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().ListTables(mock.Anything, mock.Anything).Return(&dynamodb.ListTablesOutput{}, nil)
		result, err := callTool(t, reg, "dynamodb_list_tables", "{}")
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, []any{}, m["tableNames"])
		_, hasKey := m["lastEvaluatedTableName"]
		require.False(t, hasKey)
	})

	t.Run("list tables rejects negative limit", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_list_tables", `{"limit":-1}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "limit must be positive")
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
	})

	t.Run("describe table requires tableName", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_describe_table", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")
	})

	t.Run("describe table returns table", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().DescribeTable(mock.Anything, mock.MatchedBy(func(in *dynamodb.DescribeTableInput) bool {
			return aws.ToString(in.TableName) == "orders"
		})).Return(&dynamodb.DescribeTableOutput{
			Table: &ddbtypes.TableDescription{
				TableName: aws.String("orders"),
				ItemCount: aws.Int64(3),
				KeySchema: []ddbtypes.KeySchemaElement{{AttributeName: aws.String("pk"), KeyType: ddbtypes.KeyTypeHash}},
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_describe_table", `{"tableName":"orders"}`)
		require.NoError(t, err)
		table := asJSONMap(t, result)["table"].(map[string]any)
		require.Equal(t, "orders", table["TableName"])
		require.Equal(t, float64(3), table["ItemCount"])
	})

	t.Run("get item converts attribute values", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().GetItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
			key, ok := in.Key["pk"].(*ddbtypes.AttributeValueMemberS)
			return aws.ToString(in.TableName) == "orders" && ok && key.Value == "o-1" &&
				aws.ToBool(in.ConsistentRead) && aws.ToString(in.ProjectionExpression) == "#n"
		})).Return(&dynamodb.GetItemOutput{
			Item: map[string]ddbtypes.AttributeValue{
				"pk":     &ddbtypes.AttributeValueMemberS{Value: "o-1"},
				"total":  &ddbtypes.AttributeValueMemberN{Value: "42"},
				"blob":   &ddbtypes.AttributeValueMemberB{Value: []byte("hi")},
				"active": &ddbtypes.AttributeValueMemberBOOL{Value: true},
				"empty":  &ddbtypes.AttributeValueMemberNULL{Value: true},
				"tags":   &ddbtypes.AttributeValueMemberSS{Value: []string{"a", "b"}},
				"nums":   &ddbtypes.AttributeValueMemberNS{Value: []string{"1", "2"}},
				"blobs":  &ddbtypes.AttributeValueMemberBS{Value: [][]byte{[]byte("x")}},
				"list":   &ddbtypes.AttributeValueMemberL{Value: []ddbtypes.AttributeValue{&ddbtypes.AttributeValueMemberS{Value: "e"}}},
				"nested": &ddbtypes.AttributeValueMemberM{Value: map[string]ddbtypes.AttributeValue{"n": &ddbtypes.AttributeValueMemberN{Value: "1"}}},
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_get_item",
			`{"tableName":"orders","key":{"pk":"o-1"},"consistentRead":true,"projectionExpression":"#n","expressionAttributeNames":{"#n":"name"}}`)
		require.NoError(t, err)
		item := asJSONMap(t, result)["item"].(map[string]any)
		require.Equal(t, "o-1", item["pk"])
		require.Equal(t, "42", item["total"])
		require.Equal(t, base64.StdEncoding.EncodeToString([]byte("hi")), item["blob"])
		require.Equal(t, true, item["active"])
		require.Nil(t, item["empty"])
		require.Equal(t, []any{"a", "b"}, item["tags"])
		require.Equal(t, []any{"1", "2"}, item["nums"])
		require.Equal(t, []any{base64.StdEncoding.EncodeToString([]byte("x"))}, item["blobs"])
		require.Equal(t, []any{"e"}, item["list"])
		require.Equal(t, map[string]any{"n": "1"}, item["nested"])
	})

	t.Run("get item missing item is nil", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().GetItem(mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{}, nil)
		result, err := callTool(t, reg, "dynamodb_get_item", `{"tableName":"orders","key":{"pk":"nope"}}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Nil(t, m["item"])
	})

	t.Run("get item requires key", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_get_item", `{"tableName":"orders"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "key is required")
	})

	t.Run("get item validates tagged binary attribute", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_get_item", `{"tableName":"orders","key":{"pk":{"B":"not-base64!!"}}}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "binary attribute must be base64")
	})

	t.Run("get item validates tagged string set", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_get_item", `{"tableName":"orders","key":{"pk":{"SS":[1]}}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "set attribute entries must be strings")
	})

	t.Run("query table pagination passthrough", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().Query(mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
			startPk, ok := in.ExclusiveStartKey["pk"].(*ddbtypes.AttributeValueMemberS)
			valN, okVal := in.ExpressionAttributeValues[":total"].(*ddbtypes.AttributeValueMemberN)
			return aws.ToString(in.TableName) == "orders" &&
				aws.ToString(in.IndexName) == "by-total" &&
				aws.ToInt32(in.Limit) == 25 &&
				aws.ToBool(in.ScanIndexForward) &&
				ok && startPk.Value == "a" &&
				okVal && valN.Value == "10" &&
				aws.ToString(in.KeyConditionExpression) == "pk = :pk"
		})).Return(&dynamodb.QueryOutput{
			Items: []map[string]ddbtypes.AttributeValue{
				{"pk": &ddbtypes.AttributeValueMemberS{Value: "a"}},
				{"pk": &ddbtypes.AttributeValueMemberS{Value: "b"}},
			},
			Count:            2,
			ScannedCount:     2,
			LastEvaluatedKey: map[string]ddbtypes.AttributeValue{"pk": &ddbtypes.AttributeValueMemberS{Value: "b"}},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_query_table",
			`{"tableName":"orders","indexName":"by-total","keyConditionExpression":"pk = :pk","limit":25,"scanIndexForward":true,`+
				`"exclusiveStartKey":{"pk":"a"},"expressionAttributeNames":{"#p":"pk"},"expressionAttributeValues":{":total":{"N":"10"},":pk":{"S":"a"}}}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["items"].([]any), 2)
		require.Equal(t, float64(2), m["count"])
		require.Equal(t, float64(2), m["scannedCount"])
		require.Equal(t, map[string]any{"pk": "b"}, m["lastEvaluatedKey"])
	})

	t.Run("query table requires tableName", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_query_table", `{"keyConditionExpression":"pk = :pk"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")
	})

	t.Run("scan table pagination passthrough", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().Scan(mock.Anything, mock.MatchedBy(func(in *dynamodb.ScanInput) bool {
			startPk, ok := in.ExclusiveStartKey["pk"].(*ddbtypes.AttributeValueMemberS)
			return aws.ToString(in.TableName) == "orders" &&
				aws.ToInt32(in.Limit) == 5 &&
				aws.ToInt32(in.Segment) == 1 &&
				aws.ToInt32(in.TotalSegments) == 4 &&
				ok && startPk.Value == "a" &&
				aws.ToString(in.FilterExpression) == "#s = :s"
		})).Return(&dynamodb.ScanOutput{
			Items:            []map[string]ddbtypes.AttributeValue{{"pk": &ddbtypes.AttributeValueMemberS{Value: "a"}}},
			Count:            1,
			ScannedCount:     3,
			LastEvaluatedKey: map[string]ddbtypes.AttributeValue{"pk": &ddbtypes.AttributeValueMemberS{Value: "a"}},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_scan_table",
			`{"tableName":"orders","limit":5,"segment":1,"totalSegments":4,"filterExpression":"#s = :s",`+
				`"exclusiveStartKey":{"pk":"a"},"expressionAttributeNames":{"#s":"status"},"expressionAttributeValues":{":s":{"S":"open"}}}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["items"].([]any), 1)
		require.Equal(t, float64(1), m["count"])
		require.Equal(t, float64(3), m["scannedCount"])
	})

	t.Run("batch get item requires requestItems", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_batch_get_item", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "requestItems is required")
	})

	t.Run("batch get item requires keys", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_batch_get_item", `{"requestItems":{"orders":{"keys":[]}}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "requestItems.orders.keys is required")
	})

	t.Run("batch get item shapes responses", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().BatchGetItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
			entry, ok := in.RequestItems["orders"]
			if !ok || len(entry.Keys) != 1 {
				return false
			}
			key, okKey := entry.Keys[0]["pk"].(*ddbtypes.AttributeValueMemberS)
			return okKey && key.Value == "a" && aws.ToBool(entry.ConsistentRead) &&
				len(entry.AttributesToGet) == 1 && entry.AttributesToGet[0] == "pk"
		})).Return(&dynamodb.BatchGetItemOutput{
			Responses: map[string][]map[string]ddbtypes.AttributeValue{
				"orders": {{"pk": &ddbtypes.AttributeValueMemberS{Value: "a"}}},
			},
			UnprocessedKeys: map[string]ddbtypes.KeysAndAttributes{
				"orders": {Keys: []map[string]ddbtypes.AttributeValue{{"pk": &ddbtypes.AttributeValueMemberS{Value: "b"}}}},
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_batch_get_item",
			`{"requestItems":{"orders":{"keys":[{"pk":"a"}],"consistentRead":true,"attributesToGet":["pk"]}}}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		responses := m["responses"].(map[string]any)
		require.Len(t, responses["orders"].([]any), 1)
		unprocessed := m["unprocessedKeys"].(map[string]any)
		require.Equal(t, map[string]any{"keys": []any{map[string]any{"pk": "b"}}}, unprocessed["orders"])
	})

	t.Run("describe ttl requires tableName", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_describe_time_to_live", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")
	})

	t.Run("describe ttl returns description", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().DescribeTimeToLive(mock.Anything, mock.MatchedBy(func(in *dynamodb.DescribeTimeToLiveInput) bool {
			return aws.ToString(in.TableName) == "orders"
		})).Return(&dynamodb.DescribeTimeToLiveOutput{
			TimeToLiveDescription: &ddbtypes.TimeToLiveDescription{
				AttributeName:    aws.String("expiresAt"),
				TimeToLiveStatus: ddbtypes.TimeToLiveStatusEnabled,
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_describe_time_to_live", `{"tableName":"orders"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "orders", m["tableName"])
		desc := m["timeToLiveDescription"].(map[string]any)
		require.Equal(t, "ENABLED", desc["TimeToLiveStatus"])
	})

	t.Run("upstream errors mapped on read", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().DescribeTable(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "ResourceNotFoundException", message: "table not found"})
		_, err := callTool(t, reg, "dynamodb_describe_table", `{"tableName":"missing"}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ResourceNotFoundException")
		require.Contains(t, ErrorText(err), "table not found")
	})
}

func TestDynamoDB_WriteTools(t *testing.T) {
	t.Run("create table validation", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_create_table", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")

		_, err = callTool(t, reg, "dynamodb_create_table", `{"tableName":"orders"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "attributeDefinitions is required")

		_, err = callTool(t, reg, "dynamodb_create_table",
			`{"tableName":"orders","attributeDefinitions":[{"attributeName":"pk","attributeType":"S"}]}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "keySchema is required")
	})

	t.Run("create table success", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().CreateTable(mock.Anything, mock.MatchedBy(func(in *dynamodb.CreateTableInput) bool {
			if aws.ToString(in.TableName) != "orders" || len(in.AttributeDefinitions) != 1 || len(in.KeySchema) != 1 {
				return false
			}
			def := in.AttributeDefinitions[0]
			ks := in.KeySchema[0]
			return aws.ToString(def.AttributeName) == "pk" && def.AttributeType == ddbtypes.ScalarAttributeTypeS &&
				aws.ToString(ks.AttributeName) == "pk" && ks.KeyType == ddbtypes.KeyTypeHash &&
				in.BillingMode == ddbtypes.BillingModePayPerRequest
		})).Return(&dynamodb.CreateTableOutput{
			TableDescription: &ddbtypes.TableDescription{TableName: aws.String("orders")},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_create_table",
			`{"tableName":"orders","attributeDefinitions":[{"attributeName":"pk","attributeType":"S"}],`+
				`"keySchema":[{"attributeName":"pk","keyType":"HASH"}],"billingMode":"PAY_PER_REQUEST"}`)
		require.NoError(t, err)
		table := asJSONMap(t, result)["table"].(map[string]any)
		require.Equal(t, "orders", table["TableName"])
	})

	t.Run("update table validation", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_update_table", `{"billingMode":"PAY_PER_REQUEST"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")
	})

	t.Run("update table success", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().UpdateTable(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateTableInput) bool {
			return aws.ToString(in.TableName) == "orders" && in.BillingMode == ddbtypes.BillingModePayPerRequest
		})).Return(&dynamodb.UpdateTableOutput{
			TableDescription: &ddbtypes.TableDescription{TableName: aws.String("orders")},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_update_table", `{"tableName":"orders","billingMode":"PAY_PER_REQUEST"}`)
		require.NoError(t, err)
		require.Equal(t, "orders", asJSONMap(t, result)["table"].(map[string]any)["TableName"])
	})

	t.Run("delete table validation and success", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_delete_table", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")

		ddbPort.EXPECT().DeleteTable(mock.Anything, mock.MatchedBy(func(in *dynamodb.DeleteTableInput) bool {
			return aws.ToString(in.TableName) == "orders"
		})).Return(&dynamodb.DeleteTableOutput{
			TableDescription: &ddbtypes.TableDescription{TableName: aws.String("orders")},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_delete_table", `{"tableName":"orders"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "orders", m["tableName"])
		require.Equal(t, "orders", m["table"].(map[string]any)["TableName"])
	})

	t.Run("put item validation", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_put_item", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")

		_, err = callTool(t, reg, "dynamodb_put_item", `{"tableName":"orders"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "item is required")
	})

	t.Run("put item success converts attributes", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().PutItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
			item := in.Item
			pk, okPK := item["pk"].(*ddbtypes.AttributeValueMemberS)
			total, okTotal := item["total"].(*ddbtypes.AttributeValueMemberN)
			return aws.ToString(in.TableName) == "orders" &&
				okPK && pk.Value == "o-1" &&
				okTotal && total.Value == "12.5" &&
				in.ReturnValues == ddbtypes.ReturnValueAllOld &&
				aws.ToString(in.ConditionExpression) == "attribute_not_exists(pk)"
		})).Return(&dynamodb.PutItemOutput{
			Attributes: map[string]ddbtypes.AttributeValue{"pk": &ddbtypes.AttributeValueMemberS{Value: "o-1"}},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_put_item",
			`{"tableName":"orders","item":{"pk":"o-1","total":12.5},"conditionExpression":"attribute_not_exists(pk)","returnValues":"ALL_OLD"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "orders", m["tableName"])
		require.Equal(t, map[string]any{"pk": "o-1"}, m["attributes"])
	})

	t.Run("put item rejects unsupported attribute shape", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_put_item", `{"tableName":"orders","item":{"pk":{"B":"@@@"}}}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "binary attribute must be base64")
	})

	t.Run("update item validation and success", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_update_item", `{"tableName":"orders"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "key is required")

		ddbPort.EXPECT().UpdateItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
			key, okKey := in.Key["pk"].(*ddbtypes.AttributeValueMemberS)
			val, okVal := in.ExpressionAttributeValues[":n"].(*ddbtypes.AttributeValueMemberN)
			return aws.ToString(in.TableName) == "orders" && okKey && key.Value == "o-1" &&
				okVal && val.Value == "5" &&
				aws.ToString(in.UpdateExpression) == "SET total = :n" &&
				in.ReturnValues == ddbtypes.ReturnValueUpdatedNew
		})).Return(&dynamodb.UpdateItemOutput{
			Attributes: map[string]ddbtypes.AttributeValue{"total": &ddbtypes.AttributeValueMemberN{Value: "5"}},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_update_item",
			`{"tableName":"orders","key":{"pk":"o-1"},"updateExpression":"SET total = :n","returnValues":"UPDATED_NEW",`+
				`"expressionAttributeValues":{":n":{"N":"5"}}}`)
		require.NoError(t, err)
		require.Equal(t, map[string]any{"total": "5"}, asJSONMap(t, result)["attributes"])
	})

	t.Run("delete item validation and success", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_delete_item", `{"key":{"pk":"o-1"}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")

		ddbPort.EXPECT().DeleteItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.DeleteItemInput) bool {
			key, okKey := in.Key["pk"].(*ddbtypes.AttributeValueMemberS)
			return aws.ToString(in.TableName) == "orders" && okKey && key.Value == "o-1" &&
				in.ReturnValues == ddbtypes.ReturnValueAllOld
		})).Return(&dynamodb.DeleteItemOutput{
			Attributes: map[string]ddbtypes.AttributeValue{"pk": &ddbtypes.AttributeValueMemberS{Value: "o-1"}},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_delete_item",
			`{"tableName":"orders","key":{"pk":"o-1"},"returnValues":"ALL_OLD"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "orders", m["tableName"])
		require.Equal(t, map[string]any{"pk": "o-1"}, m["attributes"])
	})

	t.Run("delete item by body behaves like delete item", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().DeleteItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.DeleteItemInput) bool {
			key, okKey := in.Key["pk"].(*ddbtypes.AttributeValueMemberS)
			return okKey && key.Value == "o-2"
		})).Return(&dynamodb.DeleteItemOutput{}, nil)
		result, err := callTool(t, reg, "dynamodb_delete_item_by_body", `{"tableName":"orders","key":{"pk":"o-2"}}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, true, m["deleted"])
		require.Equal(t, "orders", m["tableName"])
	})

	t.Run("batch write item validation", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_batch_write_item", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "requestItems is required")

		_, err = callTool(t, reg, "dynamodb_batch_write_item", `{"requestItems":{"orders":[]}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "must contain at least one write")

		_, err = callTool(t, reg, "dynamodb_batch_write_item", `{"requestItems":{"orders":[{}]}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "requires putRequest or deleteRequest")

		_, err = callTool(t, reg, "dynamodb_batch_write_item",
			`{"requestItems":{"orders":[{"putRequest":{"item":{"pk":"a"}},"deleteRequest":{"key":{"pk":"a"}}}]}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "must have only one of putRequest or deleteRequest")
	})

	t.Run("batch write item success shapes unprocessed", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().BatchWriteItem(mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchWriteItemInput) bool {
			writes, ok := in.RequestItems["orders"]
			if !ok || len(writes) != 2 {
				return false
			}
			put := writes[0].PutRequest
			del := writes[1].DeleteRequest
			if put == nil || del == nil {
				return false
			}
			item, okItem := put.Item["pk"].(*ddbtypes.AttributeValueMemberS)
			key, okKey := del.Key["pk"].(*ddbtypes.AttributeValueMemberS)
			return okItem && item.Value == "a" && okKey && key.Value == "b" &&
				in.ReturnConsumedCapacity == ddbtypes.ReturnConsumedCapacityTotal
		})).Return(&dynamodb.BatchWriteItemOutput{
			UnprocessedItems: map[string][]ddbtypes.WriteRequest{
				"orders": {{
					PutRequest: &ddbtypes.PutRequest{
						Item: map[string]ddbtypes.AttributeValue{"pk": &ddbtypes.AttributeValueMemberS{Value: "c"}},
					},
				}},
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_batch_write_item",
			`{"requestItems":{"orders":[{"putRequest":{"item":{"pk":"a"}}},{"deleteRequest":{"key":{"pk":"b"}}}]},`+
				`"returnConsumedCapacity":"TOTAL"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		unprocessed := m["unprocessedItems"].(map[string]any)
		writes := unprocessed["orders"].([]any)
		require.Len(t, writes, 1)
		entry := writes[0].(map[string]any)
		require.Equal(t, map[string]any{"item": map[string]any{"pk": "c"}}, entry["putRequest"])
	})

	t.Run("update ttl validation", func(t *testing.T) {
		reg, _ := newDDBTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodb_update_time_to_live", `{"timeToLiveSpecification":{"attributeName":"expiresAt","enabled":true}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "tableName is required")

		_, err = callTool(t, reg, "dynamodb_update_time_to_live",
			`{"tableName":"orders","timeToLiveSpecification":{"enabled":true}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "timeToLiveSpecification.attributeName is required")

		_, err = callTool(t, reg, "dynamodb_update_time_to_live",
			`{"tableName":"orders","timeToLiveSpecification":{"attributeName":"expiresAt"}}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "timeToLiveSpecification.enabled is required")
	})

	t.Run("update ttl success", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().UpdateTimeToLive(mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateTimeToLiveInput) bool {
			return aws.ToString(in.TableName) == "orders" &&
				in.TimeToLiveSpecification != nil &&
				aws.ToString(in.TimeToLiveSpecification.AttributeName) == "expiresAt" &&
				aws.ToBool(in.TimeToLiveSpecification.Enabled)
		})).Return(&dynamodb.UpdateTimeToLiveOutput{
			TimeToLiveSpecification: &ddbtypes.TimeToLiveSpecification{
				AttributeName: aws.String("expiresAt"),
				Enabled:       aws.Bool(true),
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodb_update_time_to_live",
			`{"tableName":"orders","timeToLiveSpecification":{"attributeName":"expiresAt","enabled":true}}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "orders", m["tableName"])
		spec := m["timeToLiveSpecification"].(map[string]any)
		require.Equal(t, "expiresAt", spec["AttributeName"])
		require.Equal(t, true, spec["Enabled"])
	})

	t.Run("upstream errors mapped on write", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().PutItem(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "ConditionalCheckFailedException", message: "exists"})
		_, err := callTool(t, reg, "dynamodb_put_item", `{"tableName":"orders","item":{"pk":"a"}}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ConditionalCheckFailedException")
	})

	t.Run("non-api execution error mapped", func(t *testing.T) {
		reg, ddbPort := newDDBTestRegistry(t, false)
		ddbPort.EXPECT().PutItem(mock.Anything, mock.Anything).Return(nil, errors.New("socket closed"))
		_, err := callTool(t, reg, "dynamodb_put_item", `{"tableName":"orders","item":{"pk":"a"}}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindExecution, toolErr.Kind)
		require.Contains(t, ErrorText(err), "socket closed")
	})
}

func TestDynamoDB_ReadOnlyMode(t *testing.T) {
	reg, ddbPort := newDDBTestRegistry(t, true)
	require.True(t, reg.ReadOnly())

	for _, tc := range []struct {
		tool string
		args string
	}{
		{"dynamodb_create_table", `{"tableName":"orders","attributeDefinitions":[{"attributeName":"pk","attributeType":"S"}],"keySchema":[{"attributeName":"pk","keyType":"HASH"}]}`},
		{"dynamodb_put_item", `{"tableName":"orders","item":{"pk":"a"}}`},
		{"dynamodb_update_item", `{"tableName":"orders","key":{"pk":"a"}}`},
		{"dynamodb_delete_item", `{"tableName":"orders","key":{"pk":"a"}}`},
		{"dynamodb_delete_item_by_body", `{"tableName":"orders","key":{"pk":"a"}}`},
		{"dynamodb_delete_table", `{"tableName":"orders"}`},
		{"dynamodb_update_table", `{"tableName":"orders"}`},
		{"dynamodb_batch_write_item", `{"requestItems":{"orders":[{"putRequest":{"item":{"pk":"a"}}}]}}`},
		{"dynamodb_update_time_to_live", `{"tableName":"orders","timeToLiveSpecification":{"attributeName":"expiresAt","enabled":true}}`},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			_, err := callTool(t, reg, tc.tool, tc.args)
			require.Error(t, err)
			var toolErr *ToolError
			require.ErrorAs(t, err, &toolErr)
			require.Equal(t, KindReadOnly, toolErr.Kind)
			require.True(t, errors.Is(err, ErrReadOnlyMode))
		})
	}

	ddbPort.EXPECT().ListTables(mock.Anything, mock.Anything).Return(&dynamodb.ListTablesOutput{}, nil)
	result, err := callTool(t, reg, "dynamodb_list_tables", "{}")
	require.NoError(t, err)
	require.NotNil(t, result)

	ddbPort.EXPECT().GetItem(mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{}, nil)
	result, err = callTool(t, reg, "dynamodb_get_item", `{"tableName":"orders","key":{"pk":"a"}}`)
	require.NoError(t, err)
	require.NotNil(t, result)
}
