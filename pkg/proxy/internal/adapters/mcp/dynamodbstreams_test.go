package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams"
	dstypes "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type ddbStreamsAdapterProxy struct {
	ports.ProxyService
	streams ports.DynamoDBStreamsPort
}

func (p *ddbStreamsAdapterProxy) DynamoDBStreams() ports.DynamoDBStreamsPort { return p.streams }

func newDDBStreamsAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.DynamoDBStreamsPort) {
	t.Helper()
	streamsPort := mockports.NewDynamoDBStreamsPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterDynamoDBStreams(reg, &ddbStreamsAdapterProxy{streams: streamsPort}); err != nil {
		t.Fatalf("RegisterDynamoDBStreams() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterDynamoDBStreamsTools(srv); err != nil {
		t.Fatalf("RegisterDynamoDBStreamsTools() error = %v", err)
	}
	return srv, streamsPort
}

func ddbStreamsInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func TestRegisterDynamoDBStreamsTools_Coverage(t *testing.T) {
	srv, _ := newDDBStreamsAdapterServer(t, false)

	want := []string{
		"dynamodbstreams_dynamodb_streams_describe_stream",
		"dynamodbstreams_dynamodb_streams_get_records",
		"dynamodbstreams_dynamodb_streams_get_shard_iterator",
		"dynamodbstreams_dynamodb_streams_list_streams",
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

	byName := make(map[string]mcplib.Tool, len(got))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
		if tool.Description == "" {
			t.Errorf("tool %s missing description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("tool %s input schema type = %q, want object", tool.Name, tool.InputSchema.Type)
		}
		if tool.Annotations.ReadOnlyHint == nil || !*tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s ReadOnlyHint should be true", tool.Name)
		}
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
			t.Errorf("tool %s DestructiveHint should be false", tool.Name)
		}
	}

	assertRequired(t, byName["dynamodbstreams_dynamodb_streams_describe_stream"], "streamArn")
	assertRequired(t, byName["dynamodbstreams_dynamodb_streams_get_shard_iterator"], "streamArn", "shardId", "shardIteratorType")
	assertRequired(t, byName["dynamodbstreams_dynamodb_streams_get_records"], "shardIterator")
	if len(byName["dynamodbstreams_dynamodb_streams_list_streams"].InputSchema.Required) != 0 {
		t.Errorf("list_streams required = %v, want none", byName["dynamodbstreams_dynamodb_streams_list_streams"].InputSchema.Required)
	}
	for _, p := range []string{"tableName", "limit", "exclusiveStartStreamArn"} {
		if !hasProperty(byName["dynamodbstreams_dynamodb_streams_list_streams"], p) {
			t.Errorf("list_streams missing property %q", p)
		}
	}
}

func TestServer_InvokeDynamoDBStreams(t *testing.T) {
	t.Run("list streams delegates filters", func(t *testing.T) {
		srv, streamsPort := newDDBStreamsAdapterServer(t, false)
		streamsPort.EXPECT().ListStreams(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.ListStreamsInput) bool {
			return aws.ToString(in.TableName) == "orders" &&
				aws.ToInt32(in.Limit) == 5 &&
				aws.ToString(in.ExclusiveStartStreamArn) == "arn:next"
		})).Return(&dynamodbstreams.ListStreamsOutput{}, nil)
		res := ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_list_streams", map[string]any{
			"tableName": "orders", "limit": 5, "exclusiveStartStreamArn": "arn:next",
		})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("describe stream delegates streamArn", func(t *testing.T) {
		srv, streamsPort := newDDBStreamsAdapterServer(t, false)
		streamsPort.EXPECT().DescribeStream(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.DescribeStreamInput) bool {
			return aws.ToString(in.StreamArn) == "arn:stream"
		})).Return(&dynamodbstreams.DescribeStreamOutput{}, nil)
		res := ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_describe_stream", map[string]any{"streamArn": "arn:stream"})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("get shard iterator delegates fields", func(t *testing.T) {
		srv, streamsPort := newDDBStreamsAdapterServer(t, false)
		streamsPort.EXPECT().GetShardIterator(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.GetShardIteratorInput) bool {
			return aws.ToString(in.StreamArn) == "arn:stream" &&
				aws.ToString(in.ShardId) == "shard-1" &&
				in.ShardIteratorType == dstypes.ShardIteratorTypeLatest
		})).Return(&dynamodbstreams.GetShardIteratorOutput{ShardIterator: aws.String("iter-1")}, nil)
		res := ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_get_shard_iterator", map[string]any{
			"streamArn": "arn:stream", "shardId": "shard-1", "shardIteratorType": "LATEST",
		})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
	})

	t.Run("get records shapes records and iterator", func(t *testing.T) {
		srv, streamsPort := newDDBStreamsAdapterServer(t, false)
		streamsPort.EXPECT().GetRecords(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.GetRecordsInput) bool {
			return aws.ToString(in.ShardIterator) == "iter-1" && aws.ToInt32(in.Limit) == 10
		})).Return(&dynamodbstreams.GetRecordsOutput{
			NextShardIterator: aws.String("iter-2"),
			Records: []dstypes.Record{{
				EventID:   aws.String("evt-1"),
				EventName: dstypes.OperationTypeInsert,
				Dynamodb: &dstypes.StreamRecord{
					NewImage: map[string]dstypes.AttributeValue{"id": &dstypes.AttributeValueMemberS{Value: "1"}},
				},
			}},
		}, nil)
		res := ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_get_records", map[string]any{
			"shardIterator": "iter-1", "limit": 10,
		})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if payload["nextShardIterator"] != "iter-2" {
			t.Errorf("nextShardIterator = %v", payload["nextShardIterator"])
		}
		records, ok := payload["records"].([]any)
		if !ok || len(records) != 1 {
			t.Fatalf("records = %v", payload["records"])
		}
		rec := records[0].(map[string]any)
		if rec["eventID"] != "evt-1" || rec["eventName"] != "INSERT" {
			t.Errorf("record = %v", rec)
		}
	})
}

func TestServer_InvokeDynamoDBStreamsValidation(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "dynamodbstreams_dynamodb_streams_describe_stream", args: map[string]any{}, want: `tool "dynamodbstreams_dynamodb_streams_describe_stream": invalid arguments: streamArn is required`},
		{name: "dynamodbstreams_dynamodb_streams_get_shard_iterator", args: map[string]any{"shardId": "shard-1", "shardIteratorType": "LATEST"}, want: `tool "dynamodbstreams_dynamodb_streams_get_shard_iterator": invalid arguments: streamArn is required`},
		{name: "dynamodbstreams_dynamodb_streams_get_shard_iterator", args: map[string]any{"streamArn": "arn:stream", "shardIteratorType": "LATEST"}, want: `tool "dynamodbstreams_dynamodb_streams_get_shard_iterator": invalid arguments: shardId is required`},
		{name: "dynamodbstreams_dynamodb_streams_get_shard_iterator", args: map[string]any{"streamArn": "arn:stream", "shardId": "shard-1"}, want: `tool "dynamodbstreams_dynamodb_streams_get_shard_iterator": invalid arguments: shardIteratorType is required`},
		{name: "dynamodbstreams_dynamodb_streams_get_records", args: map[string]any{}, want: `tool "dynamodbstreams_dynamodb_streams_get_records": invalid arguments: shardIterator is required`},
		{name: "dynamodbstreams_dynamodb_streams_list_streams", args: map[string]any{"limit": -1}, want: `tool "dynamodbstreams_dynamodb_streams_list_streams": invalid arguments: limit must be positive`},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/"+tc.want, func(t *testing.T) {
			srv, _ := newDDBStreamsAdapterServer(t, false)
			res := ddbStreamsInvoke(t, srv, tc.name, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeDynamoDBStreamsReadOnly(t *testing.T) {
	srv, streamsPort := newDDBStreamsAdapterServer(t, true)

	// Every DynamoDB Streams tool is read-only, so read-only mode never blocks.
	streamsPort.EXPECT().ListStreams(mock.Anything, mock.Anything).Return(&dynamodbstreams.ListStreamsOutput{}, nil)
	res := ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_list_streams", map[string]any{})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}

	streamsPort.EXPECT().DescribeStream(mock.Anything, mock.Anything).Return(&dynamodbstreams.DescribeStreamOutput{}, nil)
	res = ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_describe_stream", map[string]any{"streamArn": "arn:stream"})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}

	streamsPort.EXPECT().GetShardIterator(mock.Anything, mock.Anything).Return(&dynamodbstreams.GetShardIteratorOutput{ShardIterator: aws.String("iter")}, nil)
	res = ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_get_shard_iterator", map[string]any{
		"streamArn": "arn:stream", "shardId": "shard-1", "shardIteratorType": "LATEST",
	})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}

	streamsPort.EXPECT().GetRecords(mock.Anything, mock.Anything).Return(&dynamodbstreams.GetRecordsOutput{}, nil)
	res = ddbStreamsInvoke(t, srv, "dynamodbstreams_dynamodb_streams_get_records", map[string]any{"shardIterator": "iter"})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
