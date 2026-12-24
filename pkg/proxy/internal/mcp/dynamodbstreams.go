package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams"
	dstypes "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const dynamoDBStreamsServicePrefix = "dynamodbstreams"

// DynamoDBStreamsService exposes DynamoDB Streams operations as MCP tools. It
// depends only on ports.ProxyService.
type DynamoDBStreamsService struct {
	proxy ports.ProxyService
}

// NewDynamoDBStreamsService creates the DynamoDB Streams MCP service.
func NewDynamoDBStreamsService(proxy ports.ProxyService) *DynamoDBStreamsService {
	return &DynamoDBStreamsService{proxy: proxy}
}

// RegisterDynamoDBStreams registers all DynamoDB Streams tools into reg.
func RegisterDynamoDBStreams(reg *Registry, proxy ports.ProxyService) error {
	return NewDynamoDBStreamsService(proxy).Register(reg)
}

// Register adds the 4 DynamoDB Streams tools to reg.
func (s *DynamoDBStreamsService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "dynamodbStreamsListStreams", ReadOnly: true, Description: "List DynamoDB Streams streams with optional table filter and pagination.", Handler: s.listStreams},
		{OperationID: "dynamodbStreamsDescribeStream", ReadOnly: true, Description: "Describe a DynamoDB stream and its shards.", Handler: s.describeStream},
		{OperationID: "dynamodbStreamsGetShardIterator", ReadOnly: true, Description: "Get a DynamoDB stream shard iterator for a shard.", Handler: s.getShardIterator},
		{OperationID: "dynamodbStreamsGetRecords", ReadOnly: true, Description: "Get records from a DynamoDB stream shard iterator.", Handler: s.getRecords},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(dynamoDBStreamsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type ddbStreamsListStreamsInput struct {
	TableName               string `json:"tableName,omitempty"`
	Limit                   int32  `json:"limit,omitempty"`
	ExclusiveStartStreamArn string `json:"exclusiveStartStreamArn,omitempty"`
}

type ddbStreamsStreamArnInput struct {
	StreamArn string `json:"streamArn"`
}

type ddbStreamsGetShardIteratorInput struct {
	StreamArn               string `json:"streamArn"`
	ShardID                 string `json:"shardId"`
	ShardIteratorType       string `json:"shardIteratorType"`
	StartingSequenceNumber  string `json:"startingSequenceNumber,omitempty"`
	StartingTimestamp       string `json:"startingTimestamp,omitempty"`
}

type ddbStreamsGetRecordsInput struct {
	ShardIterator string `json:"shardIterator"`
	Limit         int32  `json:"limit,omitempty"`
}

func (s *DynamoDBStreamsService) listStreams(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbStreamsListStreamsInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if in.Limit < 0 {
		return nil, fmt.Errorf("%w: limit must be positive", ErrInvalidArguments)
	}
	input := &dynamodbstreams.ListStreamsInput{}
	if in.TableName != "" {
		input.TableName = aws.String(in.TableName)
	}
	if in.Limit > 0 {
		input.Limit = aws.Int32(in.Limit)
	}
	if in.ExclusiveStartStreamArn != "" {
		input.ExclusiveStartStreamArn = aws.String(in.ExclusiveStartStreamArn)
	}
	return s.proxy.DynamoDBStreams().ListStreams(ctx, input)
}

func (s *DynamoDBStreamsService) describeStream(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbStreamsStreamArnInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StreamArn) == "" {
		return nil, fmt.Errorf("%w: streamArn is required", ErrInvalidArguments)
	}
	return s.proxy.DynamoDBStreams().DescribeStream(ctx, &dynamodbstreams.DescribeStreamInput{
		StreamArn: aws.String(in.StreamArn),
	})
}

func (s *DynamoDBStreamsService) getShardIterator(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbStreamsGetShardIteratorInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.StreamArn) == "" {
		return nil, fmt.Errorf("%w: streamArn is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.ShardID) == "" {
		return nil, fmt.Errorf("%w: shardId is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.ShardIteratorType) == "" {
		return nil, fmt.Errorf("%w: shardIteratorType is required", ErrInvalidArguments)
	}
	input := &dynamodbstreams.GetShardIteratorInput{
		StreamArn:         aws.String(in.StreamArn),
		ShardId:           aws.String(in.ShardID),
		ShardIteratorType: dstypes.ShardIteratorType(in.ShardIteratorType),
	}
	if in.StartingSequenceNumber != "" {
		input.SequenceNumber = aws.String(in.StartingSequenceNumber)
	}
	if in.StartingTimestamp != "" {
		ts, err := parseStreamTimestamp(in.StartingTimestamp)
		if err != nil {
			return nil, fmt.Errorf("%w: startingTimestamp: %v", ErrInvalidArguments, err)
		}
		input.Timestamp = aws.Time(ts)
	}
	return s.proxy.DynamoDBStreams().GetShardIterator(ctx, input)
}

func (s *DynamoDBStreamsService) getRecords(ctx context.Context, args json.RawMessage) (any, error) {
	var in ddbStreamsGetRecordsInput
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ShardIterator) == "" {
		return nil, fmt.Errorf("%w: shardIterator is required", ErrInvalidArguments)
	}
	if in.Limit < 0 {
		return nil, fmt.Errorf("%w: limit must be positive", ErrInvalidArguments)
	}
	input := &dynamodbstreams.GetRecordsInput{ShardIterator: aws.String(in.ShardIterator)}
	if in.Limit > 0 {
		input.Limit = aws.Int32(in.Limit)
	}
	out, err := s.proxy.DynamoDBStreams().GetRecords(ctx, input)
	if err != nil {
		return nil, err
	}
	return shapeDDBStreamsRecords(out), nil
}

func parseStreamTimestamp(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		sec := int64(f)
		if sec > 1e12 {
			return time.UnixMilli(sec), nil
		}
		return time.Unix(sec, int64((f-float64(sec))*1e9)), nil
	}
	return time.Time{}, fmt.Errorf("expected RFC3339 timestamp or unix seconds/milliseconds")
}

func shapeDDBStreamsRecords(out *dynamodbstreams.GetRecordsOutput) any {
	if out == nil {
		return map[string]any{"records": []any{}, "nextShardIterator": ""}
	}
	records := make([]map[string]any, 0, len(out.Records))
	for i := range out.Records {
		records = append(records, shapeDDBStreamsRecord(&out.Records[i]))
	}
	return map[string]any{
		"records":           records,
		"nextShardIterator": strVal(out.NextShardIterator),
	}
}

func ddbStreamsAttributeMapToJSON(m map[string]dstypes.AttributeValue) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = ddbStreamsAttributeToJSON(v)
	}
	return out
}

func ddbStreamsAttributeToJSON(v dstypes.AttributeValue) any {
	switch av := v.(type) {
	case *dstypes.AttributeValueMemberS:
		return av.Value
	case *dstypes.AttributeValueMemberN:
		return av.Value
	case *dstypes.AttributeValueMemberB:
		return base64.StdEncoding.EncodeToString(av.Value)
	case *dstypes.AttributeValueMemberBOOL:
		return av.Value
	case *dstypes.AttributeValueMemberNULL:
		return nil
	case *dstypes.AttributeValueMemberSS:
		return append([]string{}, av.Value...)
	case *dstypes.AttributeValueMemberNS:
		return append([]string{}, av.Value...)
	case *dstypes.AttributeValueMemberBS:
		out := make([]string, 0, len(av.Value))
		for _, b := range av.Value {
			out = append(out, base64.StdEncoding.EncodeToString(b))
		}
		return out
	case *dstypes.AttributeValueMemberL:
		out := make([]any, 0, len(av.Value))
		for _, elem := range av.Value {
			out = append(out, ddbStreamsAttributeToJSON(elem))
		}
		return out
	case *dstypes.AttributeValueMemberM:
		return ddbStreamsAttributeMapToJSON(av.Value)
	default:
		return nil
	}
}

func shapeDDBStreamsRecord(r *dstypes.Record) map[string]any {
	if r == nil {
		return map[string]any{}
	}
	result := map[string]any{
		"eventID":      strVal(r.EventID),
		"eventName":    string(r.EventName),
		"eventVersion": strVal(r.EventVersion),
		"eventSource":  strVal(r.EventSource),
		"awsRegion":    strVal(r.AwsRegion),
	}
	if r.Dynamodb != nil {
		d := r.Dynamodb
		rec := map[string]any{
			"sequenceNumber": strVal(d.SequenceNumber),
			"sizeBytes":      int64Val(d.SizeBytes),
			"streamViewType": string(d.StreamViewType),
		}
		if d.ApproximateCreationDateTime != nil {
			rec["approximateCreationDateTime"] = d.ApproximateCreationDateTime.UTC().Format(time.RFC3339)
		}
		if d.Keys != nil {
			rec["keys"] = ddbStreamsAttributeMapToJSON(d.Keys)
		}
		if d.OldImage != nil {
			rec["oldImage"] = ddbStreamsAttributeMapToJSON(d.OldImage)
		}
		if d.NewImage != nil {
			rec["newImage"] = ddbStreamsAttributeMapToJSON(d.NewImage)
		}
		result["dynamodb"] = rec
	}
	if r.UserIdentity != nil {
		result["userIdentity"] = map[string]any{
			"principalId": strVal(r.UserIdentity.PrincipalId),
			"type":        strVal(r.UserIdentity.Type),
		}
	}
	return result
}
