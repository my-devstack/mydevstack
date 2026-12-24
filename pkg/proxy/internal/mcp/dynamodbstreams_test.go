package mcp

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodbstreams"
	dstypes "github.com/aws/aws-sdk-go-v2/service/dynamodbstreams/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type ddbStreamsTestProxy struct {
	ports.ProxyService
	streams ports.DynamoDBStreamsPort
}

func (p *ddbStreamsTestProxy) DynamoDBStreams() ports.DynamoDBStreamsPort { return p.streams }

func newDDBStreamsTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.DynamoDBStreamsPort) {
	t.Helper()
	streamsPort := mockports.NewDynamoDBStreamsPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterDynamoDBStreams(reg, &ddbStreamsTestProxy{streams: streamsPort}))
	return reg, streamsPort
}

func TestDynamoDBStreams_Registration(t *testing.T) {
	reg, _ := newDDBStreamsTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 4)
	byName := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		byName[tool.Name] = tool
	}
	for _, name := range []string{
		"dynamodbstreams_dynamodb_streams_list_streams",
		"dynamodbstreams_dynamodb_streams_describe_stream",
		"dynamodbstreams_dynamodb_streams_get_shard_iterator",
		"dynamodbstreams_dynamodb_streams_get_records",
	} {
		spec, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.True(t, spec.ReadOnly, "%q must be read-only", name)
		require.False(t, spec.Destructive, "%q must not be destructive", name)
	}
}

func TestDynamoDBStreams_ReadTools(t *testing.T) {
	t.Run("list streams pagination passthrough", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().ListStreams(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.ListStreamsInput) bool {
			return aws.ToString(in.TableName) == "orders" &&
				aws.ToInt32(in.Limit) == 5 &&
				aws.ToString(in.ExclusiveStartStreamArn) == "arn:aws:dynamodb:us-east-1:000000000000:table/orders/stream/1"
		})).Return(&dynamodbstreams.ListStreamsOutput{
			Streams: []dstypes.Stream{{
				StreamArn:   aws.String("arn:aws:dynamodb:us-east-1:000000000000:table/orders/stream/2"),
				TableName:   aws.String("orders"),
				StreamLabel: aws.String("2026-01-01T00:00:00.000"),
			}},
			LastEvaluatedStreamArn: aws.String("arn:aws:dynamodb:us-east-1:000000000000:table/orders/stream/2"),
		}, nil)
		result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_list_streams",
			`{"tableName":"orders","limit":5,"exclusiveStartStreamArn":"arn:aws:dynamodb:us-east-1:000000000000:table/orders/stream/1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Len(t, m["Streams"].([]any), 1)
		require.Equal(t, "arn:aws:dynamodb:us-east-1:000000000000:table/orders/stream/2", m["LastEvaluatedStreamArn"])
	})

	t.Run("list streams rejects negative limit", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_list_streams", `{"limit":-1}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "limit must be positive")
	})

	t.Run("list streams rejects unknown argument", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_list_streams", `{"bogus":true}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
	})

	t.Run("describe stream requires streamArn", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_describe_stream", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "streamArn is required")

		_, err = callTool(t, reg, "dynamodbstreams_dynamodb_streams_describe_stream", `{"streamArn":"   "}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "streamArn is required")
	})

	t.Run("describe stream passes streamArn", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().DescribeStream(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.DescribeStreamInput) bool {
			return aws.ToString(in.StreamArn) == "arn:stream"
		})).Return(&dynamodbstreams.DescribeStreamOutput{
			StreamDescription: &dstypes.StreamDescription{
				StreamArn:    aws.String("arn:stream"),
				StreamStatus: dstypes.StreamStatusEnabled,
			},
		}, nil)
		result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_describe_stream", `{"streamArn":"arn:stream"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "arn:stream", m["StreamDescription"].(map[string]any)["StreamArn"])
	})

	t.Run("describe stream upstream error mapped", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().DescribeStream(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "ResourceNotFoundException", message: "stream gone"})
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_describe_stream", `{"streamArn":"arn:missing"}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ResourceNotFoundException")
		require.Contains(t, ErrorText(err), "stream gone")
	})

	t.Run("get shard iterator requires fields", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator", `{"shardId":"shard-1","shardIteratorType":"TRIM_HORIZON"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "streamArn is required")

		_, err = callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator", `{"streamArn":"arn:stream","shardIteratorType":"TRIM_HORIZON"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "shardId is required")

		_, err = callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator", `{"streamArn":"arn:stream","shardId":"shard-1"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "shardIteratorType is required")
	})

	t.Run("get shard iterator passes sequence number and type", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().GetShardIterator(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.GetShardIteratorInput) bool {
			return aws.ToString(in.StreamArn) == "arn:stream" &&
				aws.ToString(in.ShardId) == "shard-1" &&
				in.ShardIteratorType == dstypes.ShardIteratorTypeAtSequenceNumber &&
				aws.ToString(in.SequenceNumber) == "100" &&
				in.Timestamp == nil
		})).Return(&dynamodbstreams.GetShardIteratorOutput{ShardIterator: aws.String("iter-1")}, nil)
		result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator",
			`{"streamArn":"arn:stream","shardId":"shard-1","shardIteratorType":"AT_SEQUENCE_NUMBER","startingSequenceNumber":"100"}`)
		require.NoError(t, err)
		require.Equal(t, "iter-1", asJSONMap(t, result)["ShardIterator"])
	})

	t.Run("get shard iterator parses unix millis timestamp", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		const ms = "1700000000000"
		streamsPort.EXPECT().GetShardIterator(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.GetShardIteratorInput) bool {
			return in.Timestamp != nil && in.Timestamp.UnixMilli() == 1700000000000
		})).Return(&dynamodbstreams.GetShardIteratorOutput{ShardIterator: aws.String("iter-2")}, nil)
		result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator",
			`{"streamArn":"arn:stream","shardId":"shard-1","shardIteratorType":"AT_TIMESTAMP","startingTimestamp":"`+ms+`"}`)
		require.NoError(t, err)
		require.Equal(t, "iter-2", asJSONMap(t, result)["ShardIterator"])
	})

	t.Run("get shard iterator parses rfc3339 timestamp", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		streamsPort.EXPECT().GetShardIterator(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.GetShardIteratorInput) bool {
			return in.Timestamp != nil && in.Timestamp.Equal(want)
		})).Return(&dynamodbstreams.GetShardIteratorOutput{ShardIterator: aws.String("iter-3")}, nil)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator",
			`{"streamArn":"arn:stream","shardId":"shard-1","shardIteratorType":"AT_TIMESTAMP","startingTimestamp":"2026-01-02T03:04:05Z"}`)
		require.NoError(t, err)
	})

	t.Run("get shard iterator rejects bad timestamp", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator",
			`{"streamArn":"arn:stream","shardId":"shard-1","shardIteratorType":"AT_TIMESTAMP","startingTimestamp":"not-a-time"}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "startingTimestamp")
	})

	t.Run("get records requires shardIterator", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_records", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "shardIterator is required")
	})

	t.Run("get records rejects negative limit", func(t *testing.T) {
		reg, _ := newDDBStreamsTestRegistry(t, false)
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_records", `{"shardIterator":"iter","limit":-2}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "limit must be positive")
	})

	t.Run("get records shapes attributes and passthrough limit", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		created := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
		streamsPort.EXPECT().GetRecords(mock.Anything, mock.MatchedBy(func(in *dynamodbstreams.GetRecordsInput) bool {
			return aws.ToString(in.ShardIterator) == "iter-1" && aws.ToInt32(in.Limit) == 10
		})).Return(&dynamodbstreams.GetRecordsOutput{
			NextShardIterator: aws.String("iter-2"),
			Records: []dstypes.Record{{
				EventID:      aws.String("evt-1"),
				EventName:    dstypes.OperationTypeInsert,
				EventVersion: aws.String("1.1"),
				EventSource:  aws.String("aws:dynamodb"),
				AwsRegion:    aws.String("us-east-1"),
				Dynamodb: &dstypes.StreamRecord{
					SequenceNumber:              aws.String("200"),
					SizeBytes:                   aws.Int64(42),
					StreamViewType:              dstypes.StreamViewTypeNewAndOldImages,
					ApproximateCreationDateTime: aws.Time(created),
					Keys:                        map[string]dstypes.AttributeValue{"id": &dstypes.AttributeValueMemberS{Value: "k1"}},
					OldImage:                    map[string]dstypes.AttributeValue{"name": &dstypes.AttributeValueMemberS{Value: "old"}},
					NewImage: map[string]dstypes.AttributeValue{
						"id":     &dstypes.AttributeValueMemberS{Value: "k1"},
						"count":  &dstypes.AttributeValueMemberN{Value: "7"},
						"blob":   &dstypes.AttributeValueMemberB{Value: []byte("hi")},
						"active": &dstypes.AttributeValueMemberBOOL{Value: true},
						"empty":  &dstypes.AttributeValueMemberNULL{Value: true},
						"tags":   &dstypes.AttributeValueMemberSS{Value: []string{"a", "b"}},
						"nums":   &dstypes.AttributeValueMemberNS{Value: []string{"1", "2"}},
						"blobs":  &dstypes.AttributeValueMemberBS{Value: [][]byte{[]byte("x")}},
						"list":   &dstypes.AttributeValueMemberL{Value: []dstypes.AttributeValue{&dstypes.AttributeValueMemberS{Value: "e"}}},
						"nested": &dstypes.AttributeValueMemberM{Value: map[string]dstypes.AttributeValue{"n": &dstypes.AttributeValueMemberN{Value: "1"}}},
					},
				},
				UserIdentity: &dstypes.Identity{
					PrincipalId: aws.String("user-1"),
					Type:        aws.String("Service"),
				},
			}},
		}, nil)
		result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_records", `{"shardIterator":"iter-1","limit":10}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "iter-2", m["nextShardIterator"])
		records := m["records"].([]any)
		require.Len(t, records, 1)
		rec := records[0].(map[string]any)
		require.Equal(t, "evt-1", rec["eventID"])
		require.Equal(t, "INSERT", rec["eventName"])
		require.Equal(t, "aws:dynamodb", rec["eventSource"])
		require.Equal(t, "us-east-1", rec["awsRegion"])
		require.Equal(t, map[string]any{"principalId": "user-1", "type": "Service"}, rec["userIdentity"])

		d := rec["dynamodb"].(map[string]any)
		require.Equal(t, "200", d["sequenceNumber"])
		require.Equal(t, float64(42), d["sizeBytes"])
		require.Equal(t, "NEW_AND_OLD_IMAGES", d["streamViewType"])
		require.Equal(t, "2026-02-03T04:05:06Z", d["approximateCreationDateTime"])
		require.Equal(t, map[string]any{"id": "k1"}, d["keys"])
		require.Equal(t, map[string]any{"name": "old"}, d["oldImage"])

		newImg := d["newImage"].(map[string]any)
		require.Equal(t, "k1", newImg["id"])
		require.Equal(t, "7", newImg["count"])
		require.Equal(t, "aGk=", newImg["blob"])
		require.Equal(t, true, newImg["active"])
		require.Nil(t, newImg["empty"])
		require.Equal(t, []any{"a", "b"}, newImg["tags"])
		require.Equal(t, []any{"1", "2"}, newImg["nums"])
		require.Equal(t, []any{"eA=="}, newImg["blobs"])
		require.Equal(t, []any{"e"}, newImg["list"])
		require.Equal(t, map[string]any{"n": "1"}, newImg["nested"])
	})

	t.Run("get records shapes empty output", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().GetRecords(mock.Anything, mock.Anything).
			Return(&dynamodbstreams.GetRecordsOutput{}, nil)
		result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_records", `{"shardIterator":"iter-1"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, []any{}, m["records"])
		require.Equal(t, "", m["nextShardIterator"])
	})

	t.Run("get records upstream error mapped", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().GetRecords(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "ExpiredIteratorException", message: "iterator expired"})
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_records", `{"shardIterator":"iter-old"}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "ExpiredIteratorException")
	})

	t.Run("list streams upstream error mapped", func(t *testing.T) {
		reg, streamsPort := newDDBStreamsTestRegistry(t, false)
		streamsPort.EXPECT().ListStreams(mock.Anything, mock.Anything).
			Return(nil, fakeAPIError{code: "AccessDeniedException", message: "nope"})
		_, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_list_streams", `{}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "AccessDeniedException")
	})
}

func TestDynamoDBStreams_ReadOnlyMode(t *testing.T) {
	reg, streamsPort := newDDBStreamsTestRegistry(t, true)
	require.True(t, reg.ReadOnly())

	// Every DynamoDB Streams tool is read-only, so all stay callable.
	streamsPort.EXPECT().ListStreams(mock.Anything, mock.Anything).
		Return(&dynamodbstreams.ListStreamsOutput{}, nil)
	result, err := callTool(t, reg, "dynamodbstreams_dynamodb_streams_list_streams", "{}")
	require.NoError(t, err)
	require.NotNil(t, result)

	streamsPort.EXPECT().DescribeStream(mock.Anything, mock.Anything).
		Return(&dynamodbstreams.DescribeStreamOutput{}, nil)
	result, err = callTool(t, reg, "dynamodbstreams_dynamodb_streams_describe_stream", `{"streamArn":"arn:stream"}`)
	require.NoError(t, err)
	require.NotNil(t, result)

	streamsPort.EXPECT().GetShardIterator(mock.Anything, mock.Anything).
		Return(&dynamodbstreams.GetShardIteratorOutput{ShardIterator: aws.String("iter")}, nil)
	result, err = callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_shard_iterator",
		`{"streamArn":"arn:stream","shardId":"shard-1","shardIteratorType":"LATEST"}`)
	require.NoError(t, err)
	require.NotNil(t, result)

	streamsPort.EXPECT().GetRecords(mock.Anything, mock.Anything).
		Return(&dynamodbstreams.GetRecordsOutput{}, nil)
	result, err = callTool(t, reg, "dynamodbstreams_dynamodb_streams_get_records", `{"shardIterator":"iter"}`)
	require.NoError(t, err)
	require.NotNil(t, result)
}
