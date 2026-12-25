package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	kinesistypes "github.com/aws/aws-sdk-go-v2/service/kinesis/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	"time"
)

const kinesisServicePrefix = "kinesis"

// KinesisService exposes kinesis operations as MCP tools. It depends only on ports.ProxyService.
type KinesisService struct {
	proxy ports.ProxyService
}

// NewKinesisService creates the kinesis MCP service.
func NewKinesisService(proxy ports.ProxyService) *KinesisService {
	return &KinesisService{proxy: proxy}
}

// RegisterKinesis registers all kinesis operation tools into reg.
func RegisterKinesis(reg *Registry, proxy ports.ProxyService) error {
	return NewKinesisService(proxy).Register(reg)
}

// Register adds the 15 kinesis tools to reg.
func (s *KinesisService) Register(reg *Registry) error {
	for _, def := range kinesisOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(kinesisServicePrefix, def.operationID),
			OperationID: def.operationID,
			ReadOnly:    def.readOnly,
			Destructive: def.destructive,
			Description: def.description,
			Handler:     def.handler(s),
		}
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type kinesisOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*KinesisService) ToolHandler
}

var kinesisOpDefs = []kinesisOpDef{
	{operationID: "listStreams", readOnly: true, destructive: false, description: "List streams", handler: kinesisHandler(ports.KinesisPort.ListStreams, []string{})},
	{operationID: "createStream", readOnly: false, destructive: false, description: "Create stream", handler: kinesisHandler(ports.KinesisPort.CreateStream, []string{"streamName"})},
	{operationID: "deleteStream", readOnly: false, destructive: true, description: "Delete stream", handler: kinesisHandler(ports.KinesisPort.DeleteStream, []string{"streamName"})},
	{operationID: "describeStream", readOnly: true, destructive: false, description: "Describe stream", handler: kinesisHandler(ports.KinesisPort.DescribeStream, []string{"streamName"})},
	{operationID: "describeStreamSummary", readOnly: true, destructive: false, description: "Describe stream summary", handler: kinesisHandler(ports.KinesisPort.DescribeStreamSummary, []string{"streamName"})},
	{operationID: "listShards", readOnly: true, destructive: false, description: "List shards", handler: kinesisHandler(ports.KinesisPort.ListShards, []string{"streamName"})},
	{operationID: "getShardIterator", readOnly: true, destructive: false, description: "Get shard iterator", handler: func(s *KinesisService) ToolHandler { return s.getShardIteratorTool() }},
	{operationID: "getRecords", readOnly: true, destructive: false, description: "Get records", handler: kinesisHandler(ports.KinesisPort.GetRecords, []string{"shardIterator"})},
	{operationID: "putRecord", readOnly: false, destructive: false, description: "Put record", handler: kinesisHandler(ports.KinesisPort.PutRecord, []string{"streamName", "data", "partitionKey"})},
	{operationID: "putRecords", readOnly: false, destructive: false, description: "Put records (batch)", handler: kinesisHandler(ports.KinesisPort.PutRecords, []string{"streamName", "records"})},
	{operationID: "mergeShards", readOnly: false, destructive: false, description: "Merge shards", handler: kinesisHandler(ports.KinesisPort.MergeShards, []string{"streamName", "shardToMerge", "adjacentShardToMerge"})},
	{operationID: "splitShard", readOnly: false, destructive: false, description: "Split shard", handler: kinesisHandler(ports.KinesisPort.SplitShard, []string{"streamName", "shardToSplit", "newStartingHashKey"})},
	{operationID: "updateShardCount", readOnly: false, destructive: false, description: "Update shard count", handler: kinesisHandler(ports.KinesisPort.UpdateShardCount, []string{"streamName", "targetShardCount", "scalingType"})},
	{operationID: "enableEnhancedMonitoring", readOnly: false, destructive: false, description: "Enable enhanced monitoring", handler: kinesisHandler(ports.KinesisPort.EnableEnhancedMonitoring, []string{"streamName", "shardLevelMetrics"})},
	{operationID: "disableEnhancedMonitoring", readOnly: false, destructive: false, description: "Disable enhanced monitoring", handler: kinesisHandler(ports.KinesisPort.DisableEnhancedMonitoring, []string{"streamName", "shardLevelMetrics"})},
}

func kinesisHandler[I any, O any](call func(ports.KinesisPort, context.Context, *I) (*O, error), required []string) func(*KinesisService) ToolHandler {
	return func(s *KinesisService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := kinesisRequire(args, required); err != nil {
				return nil, err
			}
			if err := kinesisValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.Kinesis(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return kinesisGuardOutput(out), nil
		}
	}
}

func kinesisRequire(args json.RawMessage, required []string) error {
	if len(required) == 0 {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(args, &fields); err != nil {
		return fmt.Errorf("%w: arguments must be a JSON object", ErrInvalidArguments)
	}
	for _, name := range required {
		var raw json.RawMessage
		found := false
		for key, value := range fields {
			if strings.EqualFold(key, name) {
				raw = value
				found = true
				break
			}
		}
		if !found || kinesisEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func kinesisEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func kinesisValidatePagination(in any) error {
	v := reflect.ValueOf(in)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil
	}
	v = v.Elem()
	checks := []struct{ field, arg string }{
		{"MaxResults", "maxResults"}, {"MaxItems", "maxItems"}, {"Limit", "limit"},
		{"MaxKeys", "maxKeys"}, {"MaxRecords", "maxRecords"}, {"PageSize", "pageSize"},
	}
	for _, c := range checks {
		f := v.FieldByName(c.field)
		if !f.IsValid() {
			continue
		}
		for f.Kind() == reflect.Pointer && !f.IsNil() {
			f = f.Elem()
		}
		switch f.Kind() {
		case reflect.Int, reflect.Int32, reflect.Int64:
			if f.Int() < 0 {
				return fmt.Errorf("%w: %s must be positive", ErrInvalidArguments, c.arg)
			}
		}
	}
	return nil
}

func kinesisGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}

func (s *KinesisService) getShardIteratorTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			StreamName             string `json:"streamName"`
			ShardID                string `json:"shardId"`
			ShardIteratorType      string `json:"shardIteratorType"`
			StartingSequenceNumber string `json:"startingSequenceNumber,omitempty"`
			StartingTimestamp      string `json:"startingTimestamp,omitempty"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := kinesisRequire(args, []string{"streamName", "shardId", "shardIteratorType"}); err != nil {
			return nil, err
		}
		input := &kinesis.GetShardIteratorInput{
			StreamName:        aws.String(in.StreamName),
			ShardId:           aws.String(in.ShardID),
			ShardIteratorType: kinesistypes.ShardIteratorType(in.ShardIteratorType),
		}
		if in.StartingSequenceNumber != "" {
			input.StartingSequenceNumber = aws.String(in.StartingSequenceNumber)
		}
		if in.StartingTimestamp != "" {
			ts, err := time.Parse(time.RFC3339, in.StartingTimestamp)
			if err != nil {
				return nil, fmt.Errorf("%w: startingTimestamp must be RFC3339: %v", ErrInvalidArguments, err)
			}
			input.Timestamp = aws.Time(ts)
		}
		out, err := s.proxy.Kinesis().GetShardIterator(ctx, input)
		if err != nil {
			return nil, err
		}
		return kinesisGuardOutput(out), nil
	}
}
