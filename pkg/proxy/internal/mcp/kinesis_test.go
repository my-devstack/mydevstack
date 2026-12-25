package mcp

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	kinesistypes "github.com/aws/aws-sdk-go-v2/service/kinesis/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
)

type KinesisTestProxy struct {
	ports.ProxyService
	port ports.KinesisPort
}

func (p *KinesisTestProxy) Kinesis() ports.KinesisPort { return p.port }
func (p *KinesisTestProxy) Region() string             { return "us-east-1" }

func newKinesisTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.KinesisPort) {
	t.Helper()
	port := mockports.NewKinesisPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterKinesis(reg, &KinesisTestProxy{port: port}))
	return reg, port
}

func TestKinesis_Registration(t *testing.T) {
	reg, _ := newKinesisTestRegistry(t, false)
	want := []string{
		"kinesis_list_streams",
		"kinesis_create_stream",
		"kinesis_delete_stream",
		"kinesis_describe_stream",
		"kinesis_describe_stream_summary",
		"kinesis_list_shards",
		"kinesis_get_shard_iterator",
		"kinesis_get_records",
		"kinesis_put_record",
		"kinesis_put_records",
		"kinesis_merge_shards",
		"kinesis_split_shard",
		"kinesis_update_shard_count",
		"kinesis_enable_enhanced_monitoring",
		"kinesis_disable_enhanced_monitoring",
	}
	got := reg.Tools()
	require.Len(t, got, len(want))
	byName := make(map[string]ToolSpec, len(got))
	for _, tool := range got {
		byName[tool.Name] = tool
	}
	wantReadOnly := map[string]bool{"kinesis_list_streams": true, "kinesis_create_stream": false, "kinesis_delete_stream": false, "kinesis_describe_stream": true, "kinesis_describe_stream_summary": true, "kinesis_list_shards": true, "kinesis_get_shard_iterator": true, "kinesis_get_records": true, "kinesis_put_record": false, "kinesis_put_records": false, "kinesis_merge_shards": false, "kinesis_split_shard": false, "kinesis_update_shard_count": false, "kinesis_enable_enhanced_monitoring": false, "kinesis_disable_enhanced_monitoring": false}
	wantDestructive := map[string]bool{"kinesis_list_streams": false, "kinesis_create_stream": false, "kinesis_delete_stream": true, "kinesis_describe_stream": false, "kinesis_describe_stream_summary": false, "kinesis_list_shards": false, "kinesis_get_shard_iterator": false, "kinesis_get_records": false, "kinesis_put_record": false, "kinesis_put_records": false, "kinesis_merge_shards": false, "kinesis_split_shard": false, "kinesis_update_shard_count": false, "kinesis_enable_enhanced_monitoring": false, "kinesis_disable_enhanced_monitoring": false}
	for _, name := range want {
		tool, ok := byName[name]
		require.True(t, ok, "missing tool %q", name)
		require.NotEmpty(t, tool.Description, "tool %s missing description", name)
		require.False(t, tool.ReadOnly && tool.Destructive, "tool %s must not be read-only and destructive", name)
		require.Equal(t, wantReadOnly[name], tool.ReadOnly, "tool %s ReadOnly", name)
		require.Equal(t, wantDestructive[name], tool.Destructive, "tool %s Destructive", name)
	}
}

func TestKinesis_Validation(t *testing.T) {
	reg, _ := newKinesisTestRegistry(t, false)
	_, err := callTool(t, reg, "kinesis_list_streams", `{"bogus":true}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "unknown field")
	_, err = callTool(t, reg, "kinesis_put_record", `{}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "streamName is required")
	_, err = callTool(t, reg, "kinesis_list_streams", `{"limit":-1}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "limit must be positive")
}

func TestKinesis_UpstreamAndNilGuard(t *testing.T) {
	reg, port := newKinesisTestRegistry(t, false)
	port.Mock.On("ListStreams", mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "AccessDeniedException", message: "denied"}).Once()
	_, err := callTool(t, reg, "kinesis_list_streams", `{"limit":5,"exclusiveStartStreamName":"s"}`)
	var toolErr *ToolError
	require.ErrorAs(t, err, &toolErr)
	require.Equal(t, KindUpstream, toolErr.Kind)
	require.Contains(t, ErrorText(err), "AccessDeniedException")

	port.Mock.On("ListStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
	res, err := callTool(t, reg, "kinesis_list_streams", `{"limit":5,"exclusiveStartStreamName":"s"}`)
	require.NoError(t, err)
	require.Empty(t, asJSONMap(t, res))
}

func TestKinesis_ReadOnlyMode(t *testing.T) {
	reg, port := newKinesisTestRegistry(t, true)
	for _, def := range kinesisOpDefs {
		if def.readOnly {
			continue
		}
		_, err := callTool(t, reg, NamespacedToolName("kinesis", def.operationID), `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", def.operationID)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", def.operationID)
	}
	port.Mock.On("ListStreams", mock.Anything, mock.Anything).Return(nil, nil).Once()
	_, err := callTool(t, reg, "kinesis_list_streams", `{"limit":5,"exclusiveStartStreamName":"s"}`)
	require.NoError(t, err)
}

func TestKinesis_ReadWriteDestructive(t *testing.T) {
	reg, port := newKinesisTestRegistry(t, false)
	port.EXPECT().ListStreams(mock.Anything, mock.MatchedBy(func(in *kinesis.ListStreamsInput) bool {
		return aws.ToInt32(in.Limit) == 5 && aws.ToString(in.ExclusiveStartStreamName) == "s"
	})).Return(&kinesis.ListStreamsOutput{StreamNames: []string{"s"}, HasMoreStreams: aws.Bool(true)}, nil).Once()
	res, err := callTool(t, reg, "kinesis_list_streams", `{"limit":5,"exclusiveStartStreamName":"s"}`)
	require.NoError(t, err)
	require.Equal(t, "s", asJSONMap(t, res)["StreamNames"].([]any)[0])

	port.EXPECT().CreateStream(mock.Anything, mock.MatchedBy(func(in *kinesis.CreateStreamInput) bool {
		return aws.ToString(in.StreamName) == "s" && aws.ToInt32(in.ShardCount) == 1
	})).Return(&kinesis.CreateStreamOutput{}, nil).Once()
	_, err = callTool(t, reg, "kinesis_create_stream", `{"streamName":"s","shardCount":1}`)
	require.NoError(t, err)

	_, err = callTool(t, reg, "kinesis_update_shard_count", `{"streamName":"s","targetShardCount":2}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "invalid arguments: scalingType is required")

	port.EXPECT().DeleteStream(mock.Anything, mock.MatchedBy(func(in *kinesis.DeleteStreamInput) bool {
		return aws.ToString(in.StreamName) == "s"
	})).Return(&kinesis.DeleteStreamOutput{}, nil).Once()
	_, err = callTool(t, reg, "kinesis_delete_stream", `{"streamName":"s"}`)
	require.NoError(t, err)
}

func TestKinesis_DataAndShardIteratorQuirks(t *testing.T) {
	reg, port := newKinesisTestRegistry(t, false)
	port.EXPECT().GetShardIterator(mock.Anything, mock.MatchedBy(func(in *kinesis.GetShardIteratorInput) bool {
		return aws.ToString(in.StreamName) == "s" && aws.ToString(in.ShardId) == "shardId-0" &&
			in.ShardIteratorType == kinesistypes.ShardIteratorTypeTrimHorizon && in.Timestamp != nil
	})).Return(&kinesis.GetShardIteratorOutput{ShardIterator: aws.String("iter")}, nil).Once()
	res, err := callTool(t, reg, "kinesis_get_shard_iterator", `{"streamName":"s","shardId":"shardId-0","shardIteratorType":"TRIM_HORIZON","startingTimestamp":"2026-01-02T03:04:05Z"}`)
	require.NoError(t, err)
	require.Equal(t, "iter", asJSONMap(t, res)["ShardIterator"])
	_, err = callTool(t, reg, "kinesis_get_shard_iterator", `{"streamName":"s","shardId":"shardId-0","shardIteratorType":"TRIM_HORIZON","startingTimestamp":"bad"}`)
	require.Error(t, err)
	require.Contains(t, ErrorText(err), "startingTimestamp must be RFC3339")

	port.EXPECT().PutRecord(mock.Anything, mock.MatchedBy(func(in *kinesis.PutRecordInput) bool {
		return string(in.Data) == "hello" && aws.ToString(in.PartitionKey) == "pk"
	})).Return(&kinesis.PutRecordOutput{ShardId: aws.String("shardId-0")}, nil).Once()
	_, err = callTool(t, reg, "kinesis_put_record", `{"streamName":"s","data":"aGVsbG8=","partitionKey":"pk"}`)
	require.NoError(t, err)

	port.EXPECT().GetRecords(mock.Anything, mock.MatchedBy(func(in *kinesis.GetRecordsInput) bool {
		return aws.ToString(in.ShardIterator) == "iter" && aws.ToInt32(in.Limit) == 10
	})).Return(&kinesis.GetRecordsOutput{Records: []kinesistypes.Record{{Data: []byte("hello")}}}, nil).Once()
	res, err = callTool(t, reg, "kinesis_get_records", `{"shardIterator":"iter","limit":10}`)
	require.NoError(t, err)
	records := asJSONMap(t, res)["Records"].([]any)
	require.Equal(t, "aGVsbG8=", records[0].(map[string]any)["Data"])
}
