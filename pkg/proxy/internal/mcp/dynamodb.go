package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	ddbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const dynamoDBServicePrefix = "dynamodb"

// DynamoDBService exposes DynamoDB proxy operations as MCP tools. It depends
// only on ports.ProxyService.
type DynamoDBService struct {
	proxy ports.ProxyService
}

// NewDynamoDBService creates the DynamoDB MCP service.
func NewDynamoDBService(proxy ports.ProxyService) *DynamoDBService {
	return &DynamoDBService{proxy: proxy}
}

// RegisterDynamoDB registers all DynamoDB operation tools into reg.
func RegisterDynamoDB(reg *Registry, proxy ports.ProxyService) error {
	return NewDynamoDBService(proxy).Register(reg)
}

// Register adds the 16 DynamoDB tools to reg.
func (s *DynamoDBService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "createTable", Description: "Create a DynamoDB table with key schema and optional indexes.", Handler: s.createTable},
		{OperationID: "listTables", ReadOnly: true, Description: "List DynamoDB tables with optional pagination.", Handler: s.listTables},
		{OperationID: "describeTable", ReadOnly: true, Description: "Describe a DynamoDB table by name.", Handler: s.describeTable},
		{OperationID: "updateTable", Description: "Update a DynamoDB table's throughput, indexes or settings.", Handler: s.updateTable},
		{OperationID: "deleteTable", Destructive: true, Description: "Delete a DynamoDB table by name.", Handler: s.deleteTable},
		{OperationID: "putItem", Description: "Create or replace a DynamoDB item.", Handler: s.putItem},
		{OperationID: "deleteItemByBody", Destructive: true, Description: "Delete a DynamoDB item identified by the Key in the request body.", Handler: s.deleteItemByBody},
		{OperationID: "getItem", ReadOnly: true, Description: "Get a DynamoDB item by primary key.", Handler: s.getItem},
		{OperationID: "deleteItem", Destructive: true, Description: "Delete a DynamoDB item by key.", Handler: s.deleteItem},
		{OperationID: "updateItem", Description: "Update an existing DynamoDB item or create it if absent.", Handler: s.updateItem},
		{OperationID: "queryTable", ReadOnly: true, Description: "Query DynamoDB items by key condition.", Handler: s.queryTable},
		{OperationID: "scanTable", ReadOnly: true, Description: "Scan a DynamoDB table with optional filters.", Handler: s.scanTable},
		{OperationID: "batchWriteItem", Description: "Batch write or delete items across DynamoDB tables.", Handler: s.batchWriteItem},
		{OperationID: "batchGetItem", ReadOnly: true, Description: "Batch get items from one or more DynamoDB tables.", Handler: s.batchGetItem},
		{OperationID: "describeTimeToLive", ReadOnly: true, Description: "Describe TTL configuration for a DynamoDB table.", Handler: s.describeTimeToLive},
		{OperationID: "updateTimeToLive", Destructive: true, Description: "Enable or disable TTL on a DynamoDB table.", Handler: s.updateTimeToLive},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(dynamoDBServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

// ---------- argument models ----------

type ddbTagArg struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ddbCreateTableArgs struct {
	TableName                   string          `json:"tableName"`
	AttributeDefinitions        json.RawMessage `json:"attributeDefinitions"`
	KeySchema                   json.RawMessage `json:"keySchema"`
	LocalSecondaryIndexes       json.RawMessage `json:"localSecondaryIndexes,omitempty"`
	GlobalSecondaryIndexes      json.RawMessage `json:"globalSecondaryIndexes,omitempty"`
	BillingMode                 string          `json:"billingMode,omitempty"`
	ProvisionedThroughput       json.RawMessage `json:"provisionedThroughput,omitempty"`
	StreamSpecification         json.RawMessage `json:"streamSpecification,omitempty"`
	SSESpecification            json.RawMessage `json:"sseSpecification,omitempty"`
	Tags                        []ddbTagArg     `json:"tags,omitempty"`
	TableClass                  string          `json:"tableClass,omitempty"`
	DeletionProtectionEnabled   *bool           `json:"deletionProtectionEnabled,omitempty"`
	ResourcePolicy              json.RawMessage `json:"resourcePolicy,omitempty"`
}

type ddbListTablesArgs struct {
	ExclusiveStartTableName string `json:"exclusiveStartTableName,omitempty"`
	Limit                   *int32 `json:"limit,omitempty"`
}

type ddbTableArgs struct {
	TableName string `json:"tableName"`
}

type ddbUpdateTableArgs struct {
	TableName               string          `json:"tableName"`
	AttributeDefinitions    json.RawMessage `json:"attributeDefinitions,omitempty"`
	BillingMode             string          `json:"billingMode,omitempty"`
	GlobalSecondaryIndexes  json.RawMessage `json:"globalSecondaryIndexes,omitempty"`
	ProvisionedThroughput   json.RawMessage `json:"provisionedThroughput,omitempty"`
	StreamSpecification     json.RawMessage `json:"streamSpecification,omitempty"`
	SSESpecification        json.RawMessage `json:"sseSpecification,omitempty"`
	TableClass              string          `json:"tableClass,omitempty"`
	DeletionProtectionEnabled *bool         `json:"deletionProtectionEnabled,omitempty"`
}

type ddbPutItemArgs struct {
	TableName                string                     `json:"tableName"`
	Item                     map[string]json.RawMessage `json:"item"`
	ConditionExpression      string                     `json:"conditionExpression,omitempty"`
	ReturnValues             string                     `json:"returnValues,omitempty"`
	ExpressionAttributeNames map[string]string          `json:"expressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]json.RawMessage `json:"expressionAttributeValues,omitempty"`
}

type ddbGetItemArgs struct {
	TableName                string                     `json:"tableName"`
	Key                      map[string]json.RawMessage `json:"key"`
	ConsistentRead           *bool                      `json:"consistentRead,omitempty"`
	ProjectionExpression     string                     `json:"projectionExpression,omitempty"`
	ExpressionAttributeNames map[string]string          `json:"expressionAttributeNames,omitempty"`
}

type ddbDeleteItemArgs struct {
	TableName                 string                     `json:"tableName"`
	Key                       map[string]json.RawMessage `json:"key"`
	ConditionExpression       string                     `json:"conditionExpression,omitempty"`
	ReturnValues              string                     `json:"returnValues,omitempty"`
	ExpressionAttributeNames  map[string]string          `json:"expressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]json.RawMessage `json:"expressionAttributeValues,omitempty"`
}

type ddbUpdateItemArgs struct {
	TableName                 string                     `json:"tableName"`
	Key                       map[string]json.RawMessage `json:"key"`
	UpdateExpression          string                     `json:"updateExpression,omitempty"`
	ConditionExpression       string                     `json:"conditionExpression,omitempty"`
	ReturnValues              string                     `json:"returnValues,omitempty"`
	ExpressionAttributeNames  map[string]string          `json:"expressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]json.RawMessage `json:"expressionAttributeValues,omitempty"`
}

type ddbQueryArgs struct {
	TableName                 string                     `json:"tableName"`
	KeyConditionExpression    string                     `json:"keyConditionExpression,omitempty"`
	FilterExpression          string                     `json:"filterExpression,omitempty"`
	ProjectionExpression      string                     `json:"projectionExpression,omitempty"`
	Limit                     *int32                     `json:"limit,omitempty"`
	ScanIndexForward          *bool                      `json:"scanIndexForward,omitempty"`
	ExclusiveStartKey         map[string]json.RawMessage `json:"exclusiveStartKey,omitempty"`
	ExpressionAttributeNames  map[string]string          `json:"expressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]json.RawMessage `json:"expressionAttributeValues,omitempty"`
	IndexName                 string                     `json:"indexName,omitempty"`
	ConsistentRead            *bool                      `json:"consistentRead,omitempty"`
}

type ddbScanArgs struct {
	TableName                 string                     `json:"tableName"`
	FilterExpression          string                     `json:"filterExpression,omitempty"`
	ProjectionExpression      string                     `json:"projectionExpression,omitempty"`
	Limit                     *int32                     `json:"limit,omitempty"`
	ExclusiveStartKey         map[string]json.RawMessage `json:"exclusiveStartKey,omitempty"`
	ExpressionAttributeNames  map[string]string          `json:"expressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]json.RawMessage `json:"expressionAttributeValues,omitempty"`
	IndexName                 string                     `json:"indexName,omitempty"`
	ConsistentRead            *bool                      `json:"consistentRead,omitempty"`
	Segment                   *int32                     `json:"segment,omitempty"`
	TotalSegments             *int32                     `json:"totalSegments,omitempty"`
}

type ddbPutRequestArg struct {
	Item map[string]json.RawMessage `json:"item"`
}

type ddbDeleteRequestArg struct {
	Key map[string]json.RawMessage `json:"key"`
}

type ddbWriteRequestArg struct {
	PutRequest    *ddbPutRequestArg    `json:"putRequest,omitempty"`
	DeleteRequest *ddbDeleteRequestArg `json:"deleteRequest,omitempty"`
}

type ddbBatchWriteArgs struct {
	RequestItems              map[string][]ddbWriteRequestArg `json:"requestItems"`
	ReturnConsumedCapacity    string                          `json:"returnConsumedCapacity,omitempty"`
	ReturnItemCollectionMetrics string                        `json:"returnItemCollectionMetrics,omitempty"`
}

type ddbKeysAndAttributesArg struct {
	Keys                     []map[string]json.RawMessage `json:"keys"`
	AttributesToGet          []string                     `json:"attributesToGet,omitempty"`
	ConsistentRead           *bool                        `json:"consistentRead,omitempty"`
	ProjectionExpression     string                       `json:"projectionExpression,omitempty"`
	ExpressionAttributeNames map[string]string            `json:"expressionAttributeNames,omitempty"`
}

type ddbBatchGetArgs struct {
	RequestItems           map[string]ddbKeysAndAttributesArg `json:"requestItems"`
	ReturnConsumedCapacity string                            `json:"returnConsumedCapacity,omitempty"`
}

type ddbTTLSpecArg struct {
	AttributeName string `json:"attributeName"`
	Enabled       *bool  `json:"enabled"`
}

type ddbUpdateTTLArgs struct {
	TableName               string        `json:"tableName"`
	TimeToLiveSpecification ddbTTLSpecArg `json:"timeToLiveSpecification"`
}

// ---------- attribute value conversion ----------

func ddbRawToAttributeValue(raw json.RawMessage) (ddbtypes.AttributeValue, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("%w: attribute value: %v", ErrInvalidArguments, err)
	}
	return ddbAnyToAttributeValue(v)
}

func ddbAnyToAttributeValue(v any) (ddbtypes.AttributeValue, error) {
	switch val := v.(type) {
	case nil:
		return &ddbtypes.AttributeValueMemberNULL{Value: true}, nil
	case string:
		return &ddbtypes.AttributeValueMemberS{Value: val}, nil
	case bool:
		return &ddbtypes.AttributeValueMemberBOOL{Value: val}, nil
	case json.Number:
		return &ddbtypes.AttributeValueMemberN{Value: val.String()}, nil
	case []any:
		list := make([]ddbtypes.AttributeValue, 0, len(val))
		for _, elem := range val {
			av, err := ddbAnyToAttributeValue(elem)
			if err != nil {
				return nil, err
			}
			list = append(list, av)
		}
		return &ddbtypes.AttributeValueMemberL{Value: list}, nil
	case map[string]any:
		if av, ok, err := ddbTaggedAttributeValue(val); ok || err != nil {
			return av, err
		}
		m := make(map[string]ddbtypes.AttributeValue, len(val))
		for k, elem := range val {
			av, err := ddbAnyToAttributeValue(elem)
			if err != nil {
				return nil, err
			}
			m[k] = av
		}
		return &ddbtypes.AttributeValueMemberM{Value: m}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported attribute value type %T", ErrInvalidArguments, v)
	}
}

func ddbTaggedAttributeValue(m map[string]any) (ddbtypes.AttributeValue, bool, error) {
	if v, ok := m["S"].(string); ok && len(m) == 1 {
		return &ddbtypes.AttributeValueMemberS{Value: v}, true, nil
	}
	if v, ok := m["N"].(string); ok && len(m) == 1 {
		return &ddbtypes.AttributeValueMemberN{Value: v}, true, nil
	}
	if v, ok := m["B"].(string); ok && len(m) == 1 {
		data, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return nil, true, fmt.Errorf("%w: binary attribute must be base64", ErrInvalidArguments)
		}
		return &ddbtypes.AttributeValueMemberB{Value: data}, true, nil
	}
	if v, ok := m["BOOL"].(bool); ok && len(m) == 1 {
		return &ddbtypes.AttributeValueMemberBOOL{Value: v}, true, nil
	}
	if _, ok := m["NULL"]; ok && len(m) == 1 {
		return &ddbtypes.AttributeValueMemberNULL{Value: true}, true, nil
	}
	if v, ok := m["SS"].([]any); ok && len(m) == 1 {
		ss, err := ddbStringSlice(v)
		if err != nil {
			return nil, true, err
		}
		return &ddbtypes.AttributeValueMemberSS{Value: ss}, true, nil
	}
	if v, ok := m["NS"].([]any); ok && len(m) == 1 {
		ns, err := ddbStringSlice(v)
		if err != nil {
			return nil, true, err
		}
		return &ddbtypes.AttributeValueMemberNS{Value: ns}, true, nil
	}
	if v, ok := m["BS"].([]any); ok && len(m) == 1 {
		raw, err := ddbStringSlice(v)
		if err != nil {
			return nil, true, err
		}
		bs := make([][]byte, 0, len(raw))
		for _, s := range raw {
			data, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				return nil, true, fmt.Errorf("%w: binary set must be base64", ErrInvalidArguments)
			}
			bs = append(bs, data)
		}
		return &ddbtypes.AttributeValueMemberBS{Value: bs}, true, nil
	}
	if v, ok := m["L"].([]any); ok && len(m) == 1 {
		list := make([]ddbtypes.AttributeValue, 0, len(v))
		for _, elem := range v {
			av, err := ddbAnyToAttributeValue(elem)
			if err != nil {
				return nil, true, err
			}
			list = append(list, av)
		}
		return &ddbtypes.AttributeValueMemberL{Value: list}, true, nil
	}
	if v, ok := m["M"].(map[string]any); ok && len(m) == 1 {
		av, err := ddbAnyToAttributeValue(v)
		return av, true, err
	}
	return nil, false, nil
}

func ddbStringSlice(v []any) ([]string, error) {
	out := make([]string, 0, len(v))
	for _, elem := range v {
		s, ok := elem.(string)
		if !ok {
			return nil, fmt.Errorf("%w: set attribute entries must be strings", ErrInvalidArguments)
		}
		out = append(out, s)
	}
	return out, nil
}

func ddbDecodeAttributeMap(in map[string]json.RawMessage, label string) (map[string]ddbtypes.AttributeValue, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("%w: %s is required", ErrInvalidArguments, label)
	}
	out := make(map[string]ddbtypes.AttributeValue, len(in))
	for k, raw := range in {
		av, err := ddbRawToAttributeValue(raw)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", label, k, err)
		}
		out[k] = av
	}
	return out, nil
}

func ddbDecodeOptionalAttributeMap(in map[string]json.RawMessage, label string) (map[string]ddbtypes.AttributeValue, error) {
	if len(in) == 0 {
		return nil, nil
	}
	return ddbDecodeAttributeMap(in, label)
}

func ddbAttributeToJSON(v ddbtypes.AttributeValue) any {
	switch av := v.(type) {
	case *ddbtypes.AttributeValueMemberS:
		return av.Value
	case *ddbtypes.AttributeValueMemberN:
		return av.Value
	case *ddbtypes.AttributeValueMemberB:
		return base64.StdEncoding.EncodeToString(av.Value)
	case *ddbtypes.AttributeValueMemberBOOL:
		return av.Value
	case *ddbtypes.AttributeValueMemberNULL:
		return nil
	case *ddbtypes.AttributeValueMemberSS:
		return append([]string{}, av.Value...)
	case *ddbtypes.AttributeValueMemberNS:
		return append([]string{}, av.Value...)
	case *ddbtypes.AttributeValueMemberBS:
		out := make([]string, 0, len(av.Value))
		for _, b := range av.Value {
			out = append(out, base64.StdEncoding.EncodeToString(b))
		}
		return out
	case *ddbtypes.AttributeValueMemberL:
		out := make([]any, 0, len(av.Value))
		for _, elem := range av.Value {
			out = append(out, ddbAttributeToJSON(elem))
		}
		return out
	case *ddbtypes.AttributeValueMemberM:
		return ddbAttributeMapToJSON(av.Value)
	default:
		return nil
	}
}

// ddbAttributeMapToJSON converts DynamoDB AttributeValue maps into plain JSON
// values: S/B/N/B sets become strings/base64, BOOL bools, NULL nil, L arrays,
// M objects. Numbers stay strings to preserve precision.
func ddbAttributeMapToJSON(m map[string]ddbtypes.AttributeValue) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = ddbAttributeToJSON(v)
	}
	return out
}

func requireJSONField(label string, raw json.RawMessage) error {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return fmt.Errorf("%w: %s is required", ErrInvalidArguments, label)
	}
	return nil
}

// ---------- handlers ----------

func (s *DynamoDBService) createTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbCreateTableArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	if err := requireJSONField("attributeDefinitions", in.AttributeDefinitions); err != nil {
		return nil, err
	}
	if err := requireJSONField("keySchema", in.KeySchema); err != nil {
		return nil, err
	}
	input := &dynamodb.CreateTableInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.DynamoDB().CreateTable(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil {
		if out.TableDescription != nil {
			result["table"] = out.TableDescription
		}
	}
	return result, nil
}

func (s *DynamoDBService) listTables(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbListTablesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if in.Limit != nil && *in.Limit < 0 {
		return nil, fmt.Errorf("%w: limit must be positive", ErrInvalidArguments)
	}
	input := &dynamodb.ListTablesInput{}
	if in.ExclusiveStartTableName != "" {
		input.ExclusiveStartTableName = aws.String(in.ExclusiveStartTableName)
	}
	if in.Limit != nil {
		input.Limit = in.Limit
	}
	out, err := s.proxy.DynamoDB().ListTables(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableNames": []string{}}
	if out != nil {
		if out.TableNames != nil {
			result["tableNames"] = out.TableNames
		}
		if out.LastEvaluatedTableName != nil {
			result["lastEvaluatedTableName"] = *out.LastEvaluatedTableName
		}
	}
	return result, nil
}

func (s *DynamoDBService) describeTable(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeDDBTable(args)
	if err != nil {
		return nil, err
	}
	out, err := s.proxy.DynamoDB().DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(in.TableName)})
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.Table != nil {
		result["table"] = out.Table
	}
	return result, nil
}

func (s *DynamoDBService) updateTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbUpdateTableArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	input := &dynamodb.UpdateTableInput{}
	if err := decodeArgsIntoAWSStruct(in, input); err != nil {
		return nil, err
	}
	out, err := s.proxy.DynamoDB().UpdateTable(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.TableDescription != nil {
		result["table"] = out.TableDescription
	}
	return result, nil
}

func (s *DynamoDBService) deleteTable(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeDDBTable(args)
	if err != nil {
		return nil, err
	}
	out, err := s.proxy.DynamoDB().DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(in.TableName)})
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName}
	if out != nil && out.TableDescription != nil {
		result["table"] = out.TableDescription
	}
	return result, nil
}

func (s *DynamoDBService) putItem(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbPutItemArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	item, err := ddbDecodeAttributeMap(in.Item, "item")
	if err != nil {
		return nil, err
	}
	values, err := ddbDecodeOptionalAttributeMap(in.ExpressionAttributeValues, "expressionAttributeValues")
	if err != nil {
		return nil, err
	}
	input := &dynamodb.PutItemInput{
		TableName:              aws.String(in.TableName),
		Item:                   item,
		ExpressionAttributeNames: in.ExpressionAttributeNames,
		ExpressionAttributeValues: values,
	}
	if in.ConditionExpression != "" {
		input.ConditionExpression = aws.String(in.ConditionExpression)
	}
	if in.ReturnValues != "" {
		input.ReturnValues = ddbtypes.ReturnValue(in.ReturnValues)
	}
	out, err := s.proxy.DynamoDB().PutItem(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName}
	if out != nil {
		if out.Attributes != nil {
			result["attributes"] = ddbAttributeMapToJSON(out.Attributes)
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) deleteItemByBody(ctx context.Context, args json.RawMessage) (any, error) {
	return s.deleteItemWithInput(ctx, args)
}

func (s *DynamoDBService) deleteItem(ctx context.Context, args json.RawMessage) (any, error) {
	return s.deleteItemWithInput(ctx, args)
}

func (s *DynamoDBService) deleteItemWithInput(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbDeleteItemArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	key, err := ddbDecodeAttributeMap(in.Key, "key")
	if err != nil {
		return nil, err
	}
	values, err := ddbDecodeOptionalAttributeMap(in.ExpressionAttributeValues, "expressionAttributeValues")
	if err != nil {
		return nil, err
	}
	input := &dynamodb.DeleteItemInput{
		TableName:                 aws.String(in.TableName),
		Key:                       key,
		ExpressionAttributeNames:  in.ExpressionAttributeNames,
		ExpressionAttributeValues: values,
	}
	if in.ConditionExpression != "" {
		input.ConditionExpression = aws.String(in.ConditionExpression)
	}
	if in.ReturnValues != "" {
		input.ReturnValues = ddbtypes.ReturnValue(in.ReturnValues)
	}
	out, err := s.proxy.DynamoDB().DeleteItem(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName, "deleted": true}
	if out != nil {
		if out.Attributes != nil {
			result["attributes"] = ddbAttributeMapToJSON(out.Attributes)
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) getItem(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbGetItemArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	key, err := ddbDecodeAttributeMap(in.Key, "key")
	if err != nil {
		return nil, err
	}
	input := &dynamodb.GetItemInput{
		TableName:                aws.String(in.TableName),
		Key:                      key,
		ExpressionAttributeNames: in.ExpressionAttributeNames,
	}
	if in.ConsistentRead != nil {
		input.ConsistentRead = in.ConsistentRead
	}
	if in.ProjectionExpression != "" {
		input.ProjectionExpression = aws.String(in.ProjectionExpression)
	}
	out, err := s.proxy.DynamoDB().GetItem(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName, "item": nil}
	if out != nil {
		if out.Item != nil {
			result["item"] = ddbAttributeMapToJSON(out.Item)
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) updateItem(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbUpdateItemArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	key, err := ddbDecodeAttributeMap(in.Key, "key")
	if err != nil {
		return nil, err
	}
	values, err := ddbDecodeOptionalAttributeMap(in.ExpressionAttributeValues, "expressionAttributeValues")
	if err != nil {
		return nil, err
	}
	input := &dynamodb.UpdateItemInput{
		TableName:                 aws.String(in.TableName),
		Key:                       key,
		ExpressionAttributeNames:  in.ExpressionAttributeNames,
		ExpressionAttributeValues: values,
	}
	if in.UpdateExpression != "" {
		input.UpdateExpression = aws.String(in.UpdateExpression)
	}
	if in.ConditionExpression != "" {
		input.ConditionExpression = aws.String(in.ConditionExpression)
	}
	if in.ReturnValues != "" {
		input.ReturnValues = ddbtypes.ReturnValue(in.ReturnValues)
	}
	out, err := s.proxy.DynamoDB().UpdateItem(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName}
	if out != nil {
		if out.Attributes != nil {
			result["attributes"] = ddbAttributeMapToJSON(out.Attributes)
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) queryTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbQueryArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	startKey, err := ddbDecodeOptionalAttributeMap(in.ExclusiveStartKey, "exclusiveStartKey")
	if err != nil {
		return nil, err
	}
	values, err := ddbDecodeOptionalAttributeMap(in.ExpressionAttributeValues, "expressionAttributeValues")
	if err != nil {
		return nil, err
	}
	input := &dynamodb.QueryInput{
		TableName:                 aws.String(in.TableName),
		ExpressionAttributeNames:  in.ExpressionAttributeNames,
		ExpressionAttributeValues: values,
		ExclusiveStartKey:         startKey,
	}
	if in.KeyConditionExpression != "" {
		input.KeyConditionExpression = aws.String(in.KeyConditionExpression)
	}
	if in.FilterExpression != "" {
		input.FilterExpression = aws.String(in.FilterExpression)
	}
	if in.ProjectionExpression != "" {
		input.ProjectionExpression = aws.String(in.ProjectionExpression)
	}
	if in.Limit != nil {
		input.Limit = in.Limit
	}
	if in.ScanIndexForward != nil {
		input.ScanIndexForward = in.ScanIndexForward
	}
	if in.IndexName != "" {
		input.IndexName = aws.String(in.IndexName)
	}
	if in.ConsistentRead != nil {
		input.ConsistentRead = in.ConsistentRead
	}
	out, err := s.proxy.DynamoDB().Query(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName, "items": []any{}}
	if out != nil {
		items := make([]any, 0, len(out.Items))
		for _, item := range out.Items {
			items = append(items, ddbAttributeMapToJSON(item))
		}
		result["items"] = items
		result["count"] = out.Count
		result["scannedCount"] = out.ScannedCount
		if out.LastEvaluatedKey != nil {
			result["lastEvaluatedKey"] = ddbAttributeMapToJSON(out.LastEvaluatedKey)
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) scanTable(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbScanArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	startKey, err := ddbDecodeOptionalAttributeMap(in.ExclusiveStartKey, "exclusiveStartKey")
	if err != nil {
		return nil, err
	}
	values, err := ddbDecodeOptionalAttributeMap(in.ExpressionAttributeValues, "expressionAttributeValues")
	if err != nil {
		return nil, err
	}
	input := &dynamodb.ScanInput{
		TableName:                 aws.String(in.TableName),
		ExpressionAttributeNames:  in.ExpressionAttributeNames,
		ExpressionAttributeValues: values,
		ExclusiveStartKey:         startKey,
	}
	if in.FilterExpression != "" {
		input.FilterExpression = aws.String(in.FilterExpression)
	}
	if in.ProjectionExpression != "" {
		input.ProjectionExpression = aws.String(in.ProjectionExpression)
	}
	if in.Limit != nil {
		input.Limit = in.Limit
	}
	if in.IndexName != "" {
		input.IndexName = aws.String(in.IndexName)
	}
	if in.ConsistentRead != nil {
		input.ConsistentRead = in.ConsistentRead
	}
	if in.Segment != nil {
		input.Segment = in.Segment
	}
	if in.TotalSegments != nil {
		input.TotalSegments = in.TotalSegments
	}
	out, err := s.proxy.DynamoDB().Scan(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName, "items": []any{}}
	if out != nil {
		items := make([]any, 0, len(out.Items))
		for _, item := range out.Items {
			items = append(items, ddbAttributeMapToJSON(item))
		}
		result["items"] = items
		result["count"] = out.Count
		result["scannedCount"] = out.ScannedCount
		if out.LastEvaluatedKey != nil {
			result["lastEvaluatedKey"] = ddbAttributeMapToJSON(out.LastEvaluatedKey)
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) batchWriteItem(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbBatchWriteArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if len(in.RequestItems) == 0 {
		return nil, fmt.Errorf("%w: requestItems is required", ErrInvalidArguments)
	}
	reqItems := make(map[string][]ddbtypes.WriteRequest, len(in.RequestItems))
	for table, writes := range in.RequestItems {
		if table == "" || len(writes) == 0 {
			return nil, fmt.Errorf("%w: requestItems.%s must contain at least one write", ErrInvalidArguments, table)
		}
		outWrites := make([]ddbtypes.WriteRequest, 0, len(writes))
		for i, w := range writes {
			if w.PutRequest != nil && w.DeleteRequest != nil {
				return nil, fmt.Errorf("%w: requestItems.%s[%d] must have only one of putRequest or deleteRequest", ErrInvalidArguments, table, i)
			}
			if w.PutRequest == nil && w.DeleteRequest == nil {
				return nil, fmt.Errorf("%w: requestItems.%s[%d] requires putRequest or deleteRequest", ErrInvalidArguments, table, i)
			}
			if w.PutRequest != nil {
				item, err := ddbDecodeAttributeMap(w.PutRequest.Item, "item")
				if err != nil {
					return nil, err
				}
				outWrites = append(outWrites, ddbtypes.WriteRequest{PutRequest: &ddbtypes.PutRequest{Item: item}})
			}
			if w.DeleteRequest != nil {
				key, err := ddbDecodeAttributeMap(w.DeleteRequest.Key, "key")
				if err != nil {
					return nil, err
				}
				outWrites = append(outWrites, ddbtypes.WriteRequest{DeleteRequest: &ddbtypes.DeleteRequest{Key: key}})
			}
		}
		reqItems[table] = outWrites
	}
	input := &dynamodb.BatchWriteItemInput{RequestItems: reqItems}
	if in.ReturnConsumedCapacity != "" {
		input.ReturnConsumedCapacity = ddbtypes.ReturnConsumedCapacity(in.ReturnConsumedCapacity)
	}
	if in.ReturnItemCollectionMetrics != "" {
		input.ReturnItemCollectionMetrics = ddbtypes.ReturnItemCollectionMetrics(in.ReturnItemCollectionMetrics)
	}
	out, err := s.proxy.DynamoDB().BatchWriteItem(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"unprocessedItems": map[string]any{}}
	if out != nil {
		if out.UnprocessedItems != nil {
			unprocessed := make(map[string]any, len(out.UnprocessedItems))
			for table, writes := range out.UnprocessedItems {
				shapedWrites := make([]any, 0, len(writes))
				for _, w := range writes {
					entry := map[string]any{}
					if w.PutRequest != nil {
						entry["putRequest"] = map[string]any{"item": ddbAttributeMapToJSON(w.PutRequest.Item)}
					}
					if w.DeleteRequest != nil {
						entry["deleteRequest"] = map[string]any{"key": ddbAttributeMapToJSON(w.DeleteRequest.Key)}
					}
					shapedWrites = append(shapedWrites, entry)
				}
				unprocessed[table] = shapedWrites
			}
			result["unprocessedItems"] = unprocessed
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
		if out.ItemCollectionMetrics != nil {
			result["itemCollectionMetrics"] = out.ItemCollectionMetrics
		}
	}
	return result, nil
}

func (s *DynamoDBService) batchGetItem(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbBatchGetArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if len(in.RequestItems) == 0 {
		return nil, fmt.Errorf("%w: requestItems is required", ErrInvalidArguments)
	}
	reqItems := make(map[string]ddbtypes.KeysAndAttributes, len(in.RequestItems))
	for table, ka := range in.RequestItems {
		if table == "" || len(ka.Keys) == 0 {
			return nil, fmt.Errorf("%w: requestItems.%s.keys is required", ErrInvalidArguments, table)
		}
		keys := make([]map[string]ddbtypes.AttributeValue, 0, len(ka.Keys))
		for i, rawKey := range ka.Keys {
			key, err := ddbDecodeAttributeMap(rawKey, fmt.Sprintf("requestItems.%s.keys[%d]", table, i))
			if err != nil {
				return nil, err
			}
			keys = append(keys, key)
		}
		entry := ddbtypes.KeysAndAttributes{
			Keys:                     keys,
			AttributesToGet:          ka.AttributesToGet,
			ConsistentRead:           ka.ConsistentRead,
			ExpressionAttributeNames: ka.ExpressionAttributeNames,
		}
		if ka.ProjectionExpression != "" {
			entry.ProjectionExpression = aws.String(ka.ProjectionExpression)
		}
		reqItems[table] = entry
	}
	input := &dynamodb.BatchGetItemInput{RequestItems: reqItems}
	if in.ReturnConsumedCapacity != "" {
		input.ReturnConsumedCapacity = ddbtypes.ReturnConsumedCapacity(in.ReturnConsumedCapacity)
	}
	out, err := s.proxy.DynamoDB().BatchGetItem(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"responses": map[string]any{}}
	if out != nil {
		if out.Responses != nil {
			responses := make(map[string]any, len(out.Responses))
			for table, items := range out.Responses {
				shaped := make([]any, 0, len(items))
				for _, item := range items {
					shaped = append(shaped, ddbAttributeMapToJSON(item))
				}
				responses[table] = shaped
			}
			result["responses"] = responses
		}
		if out.UnprocessedKeys != nil {
			unprocessed := make(map[string]any, len(out.UnprocessedKeys))
			for table, ka := range out.UnprocessedKeys {
				keys := make([]any, 0, len(ka.Keys))
				for _, key := range ka.Keys {
					keys = append(keys, ddbAttributeMapToJSON(key))
				}
				unprocessed[table] = map[string]any{"keys": keys}
			}
			result["unprocessedKeys"] = unprocessed
		}
		if out.ConsumedCapacity != nil {
			result["consumedCapacity"] = out.ConsumedCapacity
		}
	}
	return result, nil
}

func (s *DynamoDBService) describeTimeToLive(ctx context.Context, args json.RawMessage) (any, error) {
	in, err := decodeDDBTable(args)
	if err != nil {
		return nil, err
	}
	out, err := s.proxy.DynamoDB().DescribeTimeToLive(ctx, &dynamodb.DescribeTimeToLiveInput{TableName: aws.String(in.TableName)})
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName}
	if out != nil && out.TimeToLiveDescription != nil {
		result["timeToLiveDescription"] = out.TimeToLiveDescription
	}
	return result, nil
}

func (s *DynamoDBService) updateTimeToLive(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbUpdateTTLArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("tableName", in.TableName); err != nil {
		return nil, err
	}
	if err := requireStringField("timeToLiveSpecification.attributeName", in.TimeToLiveSpecification.AttributeName); err != nil {
		return nil, err
	}
	if in.TimeToLiveSpecification.Enabled == nil {
		return nil, fmt.Errorf("%w: timeToLiveSpecification.enabled is required", ErrInvalidArguments)
	}
	input := &dynamodb.UpdateTimeToLiveInput{
		TableName: aws.String(in.TableName),
		TimeToLiveSpecification: &ddbtypes.TimeToLiveSpecification{
			AttributeName: aws.String(in.TimeToLiveSpecification.AttributeName),
			Enabled:       in.TimeToLiveSpecification.Enabled,
		},
	}
	out, err := s.proxy.DynamoDB().UpdateTimeToLive(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"tableName": in.TableName}
	if out != nil && out.TimeToLiveSpecification != nil {
		result["timeToLiveSpecification"] = out.TimeToLiveSpecification
	}
	return result, nil
}

func decodeDDBTable(args json.RawMessage) (ddbTableArgs, error) {
	var in ddbTableArgs
	if err := DecodeArguments(args, &in); err != nil {
		return in, err
	}
	if strings.TrimSpace(in.TableName) == "" {
		return in, fmt.Errorf("%w: tableName is required", ErrInvalidArguments)
	}
	return in, nil
}
