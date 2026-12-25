package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	cwltypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const cloudWatchLogsServicePrefix = "cloudwatchlogs"

// CloudWatchLogsService exposes CloudWatch Logs operations as MCP tools. It
// depends only on ports.ProxyService.
type CloudWatchLogsService struct {
	proxy ports.ProxyService
}

// NewCloudWatchLogsService creates the CloudWatch Logs MCP service.
func NewCloudWatchLogsService(proxy ports.ProxyService) *CloudWatchLogsService {
	return &CloudWatchLogsService{proxy: proxy}
}

// RegisterCloudWatchLogs registers all CloudWatch Logs operation tools into reg.
func RegisterCloudWatchLogs(reg *Registry, proxy ports.ProxyService) error {
	return NewCloudWatchLogsService(proxy).Register(reg)
}

// Register adds the 10 CloudWatch Logs tools to reg.
func (s *CloudWatchLogsService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "describeLogGroups", ReadOnly: true, Description: "List CloudWatch log groups with optional name prefix and pagination.", Handler: s.describeLogGroups},
		{OperationID: "createLogGroup", Description: "Create a CloudWatch log group.", Handler: s.createLogGroup},
		{OperationID: "deleteLogGroup", Destructive: true, Description: "Delete a CloudWatch log group and its streams.", Handler: s.deleteLogGroup},
		{OperationID: "putRetentionPolicy", Description: "Set the retention period for a CloudWatch log group.", Handler: s.putRetentionPolicy},
		{OperationID: "describeLogStreams", ReadOnly: true, Description: "List log streams in a CloudWatch log group.", Handler: s.describeLogStreams},
		{OperationID: "createLogStream", Description: "Create a log stream in a CloudWatch log group.", Handler: s.createLogStream},
		{OperationID: "putLogEvents", Description: "Write a batch of events to a CloudWatch log stream.", Handler: s.putLogEvents},
		{OperationID: "getLogEvents", ReadOnly: true, Description: "Read events from a CloudWatch log stream.", Handler: s.getLogEvents},
		{OperationID: "putMetricFilter", Description: "Create or replace a metric filter on a CloudWatch log group.", Handler: s.putMetricFilter},
		{OperationID: "describeMetricFilters", ReadOnly: true, Description: "List metric filters for a CloudWatch log group.", Handler: s.describeMetricFilters},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(cloudWatchLogsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type cwlDescribeLogGroupsArgs struct {
	LogGroupNamePrefix string `json:"logGroupNamePrefix,omitempty"`
	Limit              *int32 `json:"limit,omitempty"`
	NextToken          string `json:"nextToken,omitempty"`
}

type cwlCreateLogGroupArgs struct {
	LogGroupName  string            `json:"logGroupName"`
	KmsKeyId      string            `json:"kmsKeyId,omitempty"`
	Tags          map[string]string `json:"tags,omitempty"`
	LogGroupClass string            `json:"logGroupClass,omitempty"`
}

type cwlLogGroupArgs struct {
	LogGroupName string `json:"logGroupName"`
}

type cwlPutRetentionPolicyArgs struct {
	LogGroupName    string `json:"logGroupName"`
	RetentionInDays *int32 `json:"retentionInDays"`
}

type cwlDescribeLogStreamsArgs struct {
	LogGroupName        string `json:"logGroupName"`
	LogStreamNamePrefix string `json:"logStreamNamePrefix,omitempty"`
	OrderBy             string `json:"orderBy,omitempty"`
	Descending          *bool  `json:"descending,omitempty"`
	Limit               *int32 `json:"limit,omitempty"`
	NextToken           string `json:"nextToken,omitempty"`
}

type cwlCreateLogStreamArgs struct {
	LogGroupName  string `json:"logGroupName"`
	LogStreamName string `json:"logStreamName"`
}

type cwlLogEventArg struct {
	Timestamp int64  `json:"timestamp"`
	Message   string `json:"message"`
}

type cwlPutLogEventsArgs struct {
	LogGroupName  string           `json:"logGroupName"`
	LogStreamName string           `json:"logStreamName"`
	LogEvents     []cwlLogEventArg `json:"logEvents"`
	SequenceToken string           `json:"sequenceToken,omitempty"`
}

type cwlGetLogEventsArgs struct {
	LogGroupName  string `json:"logGroupName"`
	LogStreamName string `json:"logStreamName"`
	StartTime     *int64 `json:"startTime,omitempty"`
	EndTime       *int64 `json:"endTime,omitempty"`
	Limit         *int32 `json:"limit,omitempty"`
	NextToken     string `json:"nextToken,omitempty"`
	StartFromHead *bool  `json:"startFromHead,omitempty"`
}

type cwlMetricTransformationArg struct {
	MetricName      string   `json:"metricName"`
	MetricNamespace string   `json:"metricNamespace"`
	MetricValue     string   `json:"metricValue"`
	DefaultValue    *float64 `json:"defaultValue,omitempty"`
	Unit            string   `json:"unit,omitempty"`
}

type cwlPutMetricFilterArgs struct {
	LogGroupName          string                       `json:"logGroupName"`
	FilterName            string                       `json:"filterName"`
	FilterPattern         string                       `json:"filterPattern"`
	MetricTransformations []cwlMetricTransformationArg `json:"metricTransformations"`
}

type cwlDescribeMetricFiltersArgs struct {
	LogGroupName     string `json:"logGroupName"`
	FilterNamePrefix string `json:"filterNamePrefix,omitempty"`
	Limit            *int32 `json:"limit,omitempty"`
	NextToken        string `json:"nextToken,omitempty"`
	MetricName       string `json:"metricName,omitempty"`
	MetricNamespace  string `json:"metricNamespace,omitempty"`
}

func (s *CloudWatchLogsService) describeLogGroups(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlDescribeLogGroupsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &cloudwatchlogs.DescribeLogGroupsInput{}
	if in.LogGroupNamePrefix != "" {
		input.LogGroupNamePrefix = aws.String(in.LogGroupNamePrefix)
	}
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > 50 {
			return nil, fmt.Errorf("%w: limit must be between 1 and 50", ErrInvalidArguments)
		}
		input.Limit = in.Limit
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.CloudWatchLogs().DescribeLogGroups(ctx, input)
}

func (s *CloudWatchLogsService) createLogGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlCreateLogGroupArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	input := &cloudwatchlogs.CreateLogGroupInput{LogGroupName: aws.String(in.LogGroupName)}
	if in.KmsKeyId != "" {
		input.KmsKeyId = aws.String(in.KmsKeyId)
	}
	if len(in.Tags) > 0 {
		input.Tags = in.Tags
	}
	if in.LogGroupClass != "" {
		input.LogGroupClass = cwltypes.LogGroupClass(in.LogGroupClass)
	}
	return s.proxy.CloudWatchLogs().CreateLogGroup(ctx, input)
}

func (s *CloudWatchLogsService) deleteLogGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlLogGroupArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	return s.proxy.CloudWatchLogs().DeleteLogGroup(ctx, &cloudwatchlogs.DeleteLogGroupInput{LogGroupName: aws.String(in.LogGroupName)})
}

func (s *CloudWatchLogsService) putRetentionPolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlPutRetentionPolicyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	if in.RetentionInDays == nil || *in.RetentionInDays < 1 {
		return nil, fmt.Errorf("%w: retentionInDays is required and must be positive", ErrInvalidArguments)
	}
	return s.proxy.CloudWatchLogs().PutRetentionPolicy(ctx, &cloudwatchlogs.PutRetentionPolicyInput{
		LogGroupName:    aws.String(in.LogGroupName),
		RetentionInDays: in.RetentionInDays,
	})
}

func (s *CloudWatchLogsService) describeLogStreams(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlDescribeLogStreamsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	input := &cloudwatchlogs.DescribeLogStreamsInput{LogGroupName: aws.String(in.LogGroupName)}
	if in.LogStreamNamePrefix != "" {
		input.LogStreamNamePrefix = aws.String(in.LogStreamNamePrefix)
	}
	if in.OrderBy != "" {
		input.OrderBy = cwltypes.OrderBy(in.OrderBy)
	}
	if in.Descending != nil {
		input.Descending = in.Descending
	}
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > 50 {
			return nil, fmt.Errorf("%w: limit must be between 1 and 50", ErrInvalidArguments)
		}
		input.Limit = in.Limit
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.CloudWatchLogs().DescribeLogStreams(ctx, input)
}

func (s *CloudWatchLogsService) createLogStream(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlCreateLogStreamArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.LogStreamName) == "" {
		return nil, fmt.Errorf("%w: logStreamName is required", ErrInvalidArguments)
	}
	return s.proxy.CloudWatchLogs().CreateLogStream(ctx, &cloudwatchlogs.CreateLogStreamInput{
		LogGroupName:  aws.String(in.LogGroupName),
		LogStreamName: aws.String(in.LogStreamName),
	})
}

func (s *CloudWatchLogsService) putLogEvents(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlPutLogEventsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.LogStreamName) == "" {
		return nil, fmt.Errorf("%w: logStreamName is required", ErrInvalidArguments)
	}
	if len(in.LogEvents) == 0 {
		return nil, fmt.Errorf("%w: logEvents is required", ErrInvalidArguments)
	}
	input := &cloudwatchlogs.PutLogEventsInput{
		LogGroupName:  aws.String(in.LogGroupName),
		LogStreamName: aws.String(in.LogStreamName),
	}
	if in.SequenceToken != "" {
		input.SequenceToken = aws.String(in.SequenceToken)
	}
	for i, event := range in.LogEvents {
		if strings.TrimSpace(event.Message) == "" {
			return nil, fmt.Errorf("%w: logEvents[%d].message is required", ErrInvalidArguments, i)
		}
		if event.Timestamp <= 0 {
			return nil, fmt.Errorf("%w: logEvents[%d].timestamp is required", ErrInvalidArguments, i)
		}
		ts := event.Timestamp
		input.LogEvents = append(input.LogEvents, cwltypes.InputLogEvent{
			Message:   aws.String(event.Message),
			Timestamp: aws.Int64(ts),
		})
	}
	return s.proxy.CloudWatchLogs().PutLogEvents(ctx, input)
}

func (s *CloudWatchLogsService) getLogEvents(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlGetLogEventsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.LogStreamName) == "" {
		return nil, fmt.Errorf("%w: logStreamName is required", ErrInvalidArguments)
	}
	input := &cloudwatchlogs.GetLogEventsInput{
		LogGroupName:  aws.String(in.LogGroupName),
		LogStreamName: aws.String(in.LogStreamName),
	}
	if in.StartTime != nil {
		input.StartTime = in.StartTime
	}
	if in.EndTime != nil {
		input.EndTime = in.EndTime
	}
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > 10000 {
			return nil, fmt.Errorf("%w: limit must be between 1 and 10000", ErrInvalidArguments)
		}
		input.Limit = in.Limit
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.StartFromHead != nil {
		input.StartFromHead = in.StartFromHead
	}
	return s.proxy.CloudWatchLogs().GetLogEvents(ctx, input)
}

func (s *CloudWatchLogsService) putMetricFilter(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlPutMetricFilterArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.FilterName) == "" {
		return nil, fmt.Errorf("%w: filterName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.FilterPattern) == "" {
		return nil, fmt.Errorf("%w: filterPattern is required", ErrInvalidArguments)
	}
	if len(in.MetricTransformations) == 0 {
		return nil, fmt.Errorf("%w: metricTransformations is required", ErrInvalidArguments)
	}
	input := &cloudwatchlogs.PutMetricFilterInput{
		LogGroupName:  aws.String(in.LogGroupName),
		FilterName:    aws.String(in.FilterName),
		FilterPattern: aws.String(in.FilterPattern),
	}
	for i, mt := range in.MetricTransformations {
		if strings.TrimSpace(mt.MetricName) == "" || strings.TrimSpace(mt.MetricNamespace) == "" || strings.TrimSpace(mt.MetricValue) == "" {
			return nil, fmt.Errorf("%w: metricTransformations[%d] requires metricName, metricNamespace and metricValue", ErrInvalidArguments, i)
		}
		item := cwltypes.MetricTransformation{
			MetricName:      aws.String(mt.MetricName),
			MetricNamespace: aws.String(mt.MetricNamespace),
			MetricValue:     aws.String(mt.MetricValue),
		}
		if mt.DefaultValue != nil {
			item.DefaultValue = mt.DefaultValue
		}
		if mt.Unit != "" {
			item.Unit = cwltypes.StandardUnit(mt.Unit)
		}
		input.MetricTransformations = append(input.MetricTransformations, item)
	}
	return s.proxy.CloudWatchLogs().PutMetricFilter(ctx, input)
}

func (s *CloudWatchLogsService) describeMetricFilters(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwlDescribeMetricFiltersArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.LogGroupName) == "" {
		return nil, fmt.Errorf("%w: logGroupName is required", ErrInvalidArguments)
	}
	input := &cloudwatchlogs.DescribeMetricFiltersInput{LogGroupName: aws.String(in.LogGroupName)}
	if in.FilterNamePrefix != "" {
		input.FilterNamePrefix = aws.String(in.FilterNamePrefix)
	}
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > 50 {
			return nil, fmt.Errorf("%w: limit must be between 1 and 50", ErrInvalidArguments)
		}
		input.Limit = in.Limit
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.MetricName != "" {
		input.MetricName = aws.String(in.MetricName)
	}
	if in.MetricNamespace != "" {
		input.MetricNamespace = aws.String(in.MetricNamespace)
	}
	return s.proxy.CloudWatchLogs().DescribeMetricFilters(ctx, input)
}
