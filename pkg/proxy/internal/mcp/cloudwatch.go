package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const cloudWatchServicePrefix = "cloudwatch"

// CloudWatchService exposes CloudWatch operations as MCP tools. It depends
// only on ports.ProxyService.
type CloudWatchService struct {
	proxy ports.ProxyService
}

// NewCloudWatchService creates the CloudWatch MCP service.
func NewCloudWatchService(proxy ports.ProxyService) *CloudWatchService {
	return &CloudWatchService{proxy: proxy}
}

// RegisterCloudWatch registers all CloudWatch operation tools into reg.
func RegisterCloudWatch(reg *Registry, proxy ports.ProxyService) error {
	return NewCloudWatchService(proxy).Register(reg)
}

// Register adds the 10 CloudWatch tools to reg.
func (s *CloudWatchService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "describeAlarms", ReadOnly: true, Description: "List CloudWatch alarms with optional filtering and pagination.", Handler: s.describeAlarms},
		{OperationID: "putMetricAlarm", Description: "Create or update a CloudWatch metric alarm.", Handler: s.putMetricAlarm},
		{OperationID: "deleteAlarms", Destructive: true, Description: "Delete one or more CloudWatch alarms by name.", Handler: s.deleteAlarms},
		{OperationID: "setAlarmState", Description: "Set the state of a CloudWatch alarm for testing.", Handler: s.setAlarmState},
		{OperationID: "describeAlarmHistory", ReadOnly: true, Description: "Get history for a CloudWatch alarm.", Handler: s.describeAlarmHistory},
		{OperationID: "listMetrics", ReadOnly: true, Description: "List CloudWatch metrics with optional filtering.", Handler: s.listMetrics},
		{OperationID: "putMetricData", Description: "Publish metric data points to CloudWatch.", Handler: s.putMetricData},
		{OperationID: "getMetricStatistics", ReadOnly: true, Description: "Get statistics for a CloudWatch metric over a time range.", Handler: s.getMetricStatistics},
		{OperationID: "getMetricData", ReadOnly: true, Description: "Get CloudWatch metric data for metric data queries.", Handler: s.getMetricData},
		{OperationID: "getMetricDataLegacy", ReadOnly: true, Description: "Get CloudWatch metric data using a POST-style request body.", Handler: s.getMetricData},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(cloudWatchServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type cwDimensionArg struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type cwDescribeAlarmsArgs struct {
	AlarmNames      []string `json:"alarmNames,omitempty"`
	AlarmNamePrefix string   `json:"alarmNamePrefix,omitempty"`
	StateValue      string   `json:"stateValue,omitempty"`
	ActionPrefix    string   `json:"actionPrefix,omitempty"`
	MaxRecords      *int32   `json:"maxRecords,omitempty"`
	NextToken       string   `json:"nextToken,omitempty"`
}

type cwPutMetricAlarmArgs struct {
	AlarmName               string           `json:"alarmName"`
	AlarmDescription        string           `json:"alarmDescription,omitempty"`
	ActionsEnabled          *bool            `json:"actionsEnabled,omitempty"`
	OKActions               []string         `json:"okActions,omitempty"`
	AlarmActions            []string         `json:"alarmActions,omitempty"`
	InsufficientDataActions []string         `json:"insufficientDataActions,omitempty"`
	MetricName              string           `json:"metricName,omitempty"`
	Namespace               string           `json:"namespace,omitempty"`
	Statistic               string           `json:"statistic,omitempty"`
	ExtendedStatistic       string           `json:"extendedStatistic,omitempty"`
	Dimensions              []cwDimensionArg `json:"dimensions,omitempty"`
	Period                  *int32           `json:"period,omitempty"`
	Unit                    string           `json:"unit,omitempty"`
	EvaluationPeriods       *int32           `json:"evaluationPeriods"`
	Threshold               *float64         `json:"threshold,omitempty"`
	ComparisonOperator      string           `json:"comparisonOperator,omitempty"`
	TreatMissingData        string           `json:"treatMissingData,omitempty"`
	DatapointsToAlarm       *int32           `json:"datapointsToAlarm,omitempty"`
}

type cwDeleteAlarmsArgs struct {
	AlarmNames []string `json:"alarmNames"`
}

type cwSetAlarmStateArgs struct {
	AlarmName       string `json:"alarmName"`
	StateValue      string `json:"stateValue"`
	StateReason     string `json:"stateReason"`
	StateReasonData string `json:"stateReasonData,omitempty"`
}

type cwDescribeAlarmHistoryArgs struct {
	AlarmName       string `json:"alarmName"`
	HistoryItemType string `json:"historyItemType,omitempty"`
	StartDate       string `json:"startDate,omitempty"`
	EndDate         string `json:"endDate,omitempty"`
	MaxRecords      *int32 `json:"maxRecords,omitempty"`
	NextToken       string `json:"nextToken,omitempty"`
	ScanBy          string `json:"scanBy,omitempty"`
}

type cwListMetricsArgs struct {
	Namespace  string           `json:"namespace,omitempty"`
	MetricName string           `json:"metricName,omitempty"`
	Dimensions []cwDimensionArg `json:"dimensions,omitempty"`
	NextToken  string           `json:"nextToken,omitempty"`
}

type cwMetricDatumArg struct {
	MetricName        string           `json:"metricName"`
	Dimensions        []cwDimensionArg `json:"dimensions,omitempty"`
	Timestamp         string           `json:"timestamp,omitempty"`
	Value             *float64         `json:"value,omitempty"`
	Unit              string           `json:"unit,omitempty"`
	StorageResolution *int32           `json:"storageResolution,omitempty"`
}

type cwPutMetricDataArgs struct {
	Namespace  string             `json:"namespace"`
	MetricData []cwMetricDatumArg `json:"metricData"`
}

type cwGetMetricStatisticsArgs struct {
	Namespace  string           `json:"namespace"`
	MetricName string           `json:"metricName"`
	StartTime  string           `json:"startTime"`
	EndTime    string           `json:"endTime"`
	Period     *int32           `json:"period"`
	Statistics []string         `json:"statistics,omitempty"`
	Dimensions []cwDimensionArg `json:"dimensions,omitempty"`
	Unit       string           `json:"unit,omitempty"`
}

type cwMetricStatArg struct {
	MetricName string           `json:"metricName"`
	Namespace  string           `json:"namespace"`
	Dimensions []cwDimensionArg `json:"dimensions,omitempty"`
	Period     *int32           `json:"period"`
	Stat       string           `json:"stat"`
	Unit       string           `json:"unit,omitempty"`
}

type cwMetricDataQueryArg struct {
	Id         string           `json:"id"`
	MetricStat *cwMetricStatArg `json:"metricStat,omitempty"`
	Expression string           `json:"expression,omitempty"`
	Label      string           `json:"label,omitempty"`
	ReturnData *bool            `json:"returnData,omitempty"`
}

type cwGetMetricDataArgs struct {
	MetricDataQueries []cwMetricDataQueryArg `json:"metricDataQueries"`
	StartTime         string                 `json:"startTime,omitempty"`
	EndTime           string                 `json:"endTime,omitempty"`
	NextToken         string                 `json:"nextToken,omitempty"`
	ScanBy            string                 `json:"scanBy,omitempty"`
	MaxDatapoints     *int32                 `json:"maxDatapoints,omitempty"`
	LabelOptions      *struct {
		Timezone string `json:"timezone,omitempty"`
	} `json:"labelOptions,omitempty"`
}

func buildCWQueryArgs(in *cwGetMetricDataArgs) (*cloudwatch.GetMetricDataInput, error) {
	input := &cloudwatch.GetMetricDataInput{}
	for i, q := range in.MetricDataQueries {
		if strings.TrimSpace(q.Id) == "" {
			return nil, fmt.Errorf("%w: metricDataQueries[%d].id is required", ErrInvalidArguments, i)
		}
		item := cwtypes.MetricDataQuery{Id: aws.String(q.Id)}
		if q.Expression != "" {
			item.Expression = aws.String(q.Expression)
		}
		if q.Label != "" {
			item.Label = aws.String(q.Label)
		}
		if q.ReturnData != nil {
			item.ReturnData = q.ReturnData
		}
		if q.MetricStat != nil {
			if strings.TrimSpace(q.MetricStat.MetricName) == "" || strings.TrimSpace(q.MetricStat.Namespace) == "" || q.MetricStat.Period == nil || strings.TrimSpace(q.MetricStat.Stat) == "" {
				return nil, fmt.Errorf("%w: metricDataQueries[%d].metricStat requires metricName, namespace, period and stat", ErrInvalidArguments, i)
			}
			metric := &cwtypes.Metric{
				MetricName: aws.String(q.MetricStat.MetricName),
				Namespace:  aws.String(q.MetricStat.Namespace),
			}
			for _, d := range q.MetricStat.Dimensions {
				if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Value) == "" {
					return nil, fmt.Errorf("%w: metricDataQueries[%d].metricStat.dimensions requires name and value", ErrInvalidArguments, i)
				}
				metric.Dimensions = append(metric.Dimensions, cwtypes.Dimension{Name: aws.String(d.Name), Value: aws.String(d.Value)})
			}
			stat := &cwtypes.MetricStat{
				Metric: metric,
				Period: q.MetricStat.Period,
				Stat:   aws.String(q.MetricStat.Stat),
			}
			if q.MetricStat.Unit != "" {
				stat.Unit = cwtypes.StandardUnit(q.MetricStat.Unit)
			}
			item.MetricStat = stat
		}
		if item.MetricStat == nil && item.Expression == nil {
			return nil, fmt.Errorf("%w: metricDataQueries[%d] requires metricStat or expression", ErrInvalidArguments, i)
		}
		input.MetricDataQueries = append(input.MetricDataQueries, item)
	}
	if in.StartTime != "" {
		t, err := parseStreamTimestamp(in.StartTime)
		if err != nil {
			return nil, fmt.Errorf("%w: startTime: %v", ErrInvalidArguments, err)
		}
		input.StartTime = aws.Time(t)
	}
	if in.EndTime != "" {
		t, err := parseStreamTimestamp(in.EndTime)
		if err != nil {
			return nil, fmt.Errorf("%w: endTime: %v", ErrInvalidArguments, err)
		}
		input.EndTime = aws.Time(t)
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.ScanBy != "" {
		input.ScanBy = cwtypes.ScanBy(in.ScanBy)
	}
	if in.MaxDatapoints != nil {
		input.MaxDatapoints = in.MaxDatapoints
	}
	if in.LabelOptions != nil && in.LabelOptions.Timezone != "" {
		input.LabelOptions = &cwtypes.LabelOptions{Timezone: aws.String(in.LabelOptions.Timezone)}
	}
	return input, nil
}

func (s *CloudWatchService) describeAlarms(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwDescribeAlarmsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &cloudwatch.DescribeAlarmsInput{}
	if len(in.AlarmNames) > 0 {
		input.AlarmNames = in.AlarmNames
	}
	if in.AlarmNamePrefix != "" {
		input.AlarmNamePrefix = aws.String(in.AlarmNamePrefix)
	}
	if in.StateValue != "" {
		input.StateValue = cwtypes.StateValue(in.StateValue)
	}
	if in.ActionPrefix != "" {
		input.ActionPrefix = aws.String(in.ActionPrefix)
	}
	if in.MaxRecords != nil {
		if *in.MaxRecords < 1 {
			return nil, fmt.Errorf("%w: maxRecords must be positive", ErrInvalidArguments)
		}
		input.MaxRecords = in.MaxRecords
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.CloudWatch().DescribeAlarms(ctx, input)
}

func (s *CloudWatchService) putMetricAlarm(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwPutMetricAlarmArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AlarmName) == "" {
		return nil, fmt.Errorf("%w: alarmName is required", ErrInvalidArguments)
	}
	if in.EvaluationPeriods == nil || *in.EvaluationPeriods < 1 {
		return nil, fmt.Errorf("%w: evaluationPeriods is required and must be positive", ErrInvalidArguments)
	}
	input := &cloudwatch.PutMetricAlarmInput{
		AlarmName:         aws.String(in.AlarmName),
		EvaluationPeriods: in.EvaluationPeriods,
	}
	if in.AlarmDescription != "" {
		input.AlarmDescription = aws.String(in.AlarmDescription)
	}
	if in.ActionsEnabled != nil {
		input.ActionsEnabled = in.ActionsEnabled
	}
	if len(in.OKActions) > 0 {
		input.OKActions = in.OKActions
	}
	if len(in.AlarmActions) > 0 {
		input.AlarmActions = in.AlarmActions
	}
	if len(in.InsufficientDataActions) > 0 {
		input.InsufficientDataActions = in.InsufficientDataActions
	}
	if in.MetricName != "" {
		input.MetricName = aws.String(in.MetricName)
	}
	if in.Namespace != "" {
		input.Namespace = aws.String(in.Namespace)
	}
	if in.Statistic != "" {
		input.Statistic = cwtypes.Statistic(in.Statistic)
	}
	if in.ExtendedStatistic != "" {
		input.ExtendedStatistic = aws.String(in.ExtendedStatistic)
	}
	for _, d := range in.Dimensions {
		if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Value) == "" {
			return nil, fmt.Errorf("%w: dimensions require name and value", ErrInvalidArguments)
		}
		input.Dimensions = append(input.Dimensions, cwtypes.Dimension{Name: aws.String(d.Name), Value: aws.String(d.Value)})
	}
	if in.Period != nil {
		input.Period = in.Period
	}
	if in.Unit != "" {
		input.Unit = cwtypes.StandardUnit(in.Unit)
	}
	if in.Threshold != nil {
		input.Threshold = in.Threshold
	}
	if in.ComparisonOperator != "" {
		input.ComparisonOperator = cwtypes.ComparisonOperator(in.ComparisonOperator)
	}
	if in.TreatMissingData != "" {
		input.TreatMissingData = aws.String(in.TreatMissingData)
	}
	if in.DatapointsToAlarm != nil {
		input.DatapointsToAlarm = in.DatapointsToAlarm
	}
	return s.proxy.CloudWatch().PutMetricAlarm(ctx, input)
}

func (s *CloudWatchService) deleteAlarms(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwDeleteAlarmsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if len(in.AlarmNames) == 0 {
		return nil, fmt.Errorf("%w: alarmNames is required", ErrInvalidArguments)
	}
	for i, name := range in.AlarmNames {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%w: alarmNames[%d] is required", ErrInvalidArguments, i)
		}
	}
	return s.proxy.CloudWatch().DeleteAlarms(ctx, &cloudwatch.DeleteAlarmsInput{AlarmNames: in.AlarmNames})
}

func (s *CloudWatchService) setAlarmState(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwSetAlarmStateArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AlarmName) == "" {
		return nil, fmt.Errorf("%w: alarmName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.StateValue) == "" {
		return nil, fmt.Errorf("%w: stateValue is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.StateReason) == "" {
		return nil, fmt.Errorf("%w: stateReason is required", ErrInvalidArguments)
	}
	input := &cloudwatch.SetAlarmStateInput{
		AlarmName:   aws.String(in.AlarmName),
		StateValue:  cwtypes.StateValue(in.StateValue),
		StateReason: aws.String(in.StateReason),
	}
	if in.StateReasonData != "" {
		input.StateReasonData = aws.String(in.StateReasonData)
	}
	return s.proxy.CloudWatch().SetAlarmState(ctx, input)
}

func (s *CloudWatchService) describeAlarmHistory(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwDescribeAlarmHistoryArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AlarmName) == "" {
		return nil, fmt.Errorf("%w: alarmName is required", ErrInvalidArguments)
	}
	input := &cloudwatch.DescribeAlarmHistoryInput{AlarmName: aws.String(in.AlarmName)}
	if in.HistoryItemType != "" {
		input.HistoryItemType = cwtypes.HistoryItemType(in.HistoryItemType)
	}
	if in.StartDate != "" {
		t, err := parseStreamTimestamp(in.StartDate)
		if err != nil {
			return nil, fmt.Errorf("%w: startDate: %v", ErrInvalidArguments, err)
		}
		input.StartDate = aws.Time(t)
	}
	if in.EndDate != "" {
		t, err := parseStreamTimestamp(in.EndDate)
		if err != nil {
			return nil, fmt.Errorf("%w: endDate: %v", ErrInvalidArguments, err)
		}
		input.EndDate = aws.Time(t)
	}
	if in.MaxRecords != nil {
		input.MaxRecords = in.MaxRecords
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.ScanBy != "" {
		input.ScanBy = cwtypes.ScanBy(in.ScanBy)
	}
	return s.proxy.CloudWatch().DescribeAlarmHistory(ctx, input)
}

func (s *CloudWatchService) listMetrics(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwListMetricsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &cloudwatch.ListMetricsInput{}
	if in.Namespace != "" {
		input.Namespace = aws.String(in.Namespace)
	}
	if in.MetricName != "" {
		input.MetricName = aws.String(in.MetricName)
	}
	for _, d := range in.Dimensions {
		if strings.TrimSpace(d.Name) == "" {
			return nil, fmt.Errorf("%w: dimensions require name", ErrInvalidArguments)
		}
		item := cwtypes.DimensionFilter{Name: aws.String(d.Name)}
		if d.Value != "" {
			item.Value = aws.String(d.Value)
		}
		input.Dimensions = append(input.Dimensions, item)
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.CloudWatch().ListMetrics(ctx, input)
}

func (s *CloudWatchService) putMetricData(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwPutMetricDataArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Namespace) == "" {
		return nil, fmt.Errorf("%w: namespace is required", ErrInvalidArguments)
	}
	if len(in.MetricData) == 0 {
		return nil, fmt.Errorf("%w: metricData is required", ErrInvalidArguments)
	}
	input := &cloudwatch.PutMetricDataInput{Namespace: aws.String(in.Namespace)}
	for i, m := range in.MetricData {
		if strings.TrimSpace(m.MetricName) == "" {
			return nil, fmt.Errorf("%w: metricData[%d].metricName is required", ErrInvalidArguments, i)
		}
		if m.Value == nil {
			return nil, fmt.Errorf("%w: metricData[%d].value is required", ErrInvalidArguments, i)
		}
		datum := cwtypes.MetricDatum{MetricName: aws.String(m.MetricName), Value: m.Value}
		for _, d := range m.Dimensions {
			if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Value) == "" {
				return nil, fmt.Errorf("%w: metricData[%d].dimensions require name and value", ErrInvalidArguments, i)
			}
			datum.Dimensions = append(datum.Dimensions, cwtypes.Dimension{Name: aws.String(d.Name), Value: aws.String(d.Value)})
		}
		if m.Timestamp != "" {
			t, err := parseStreamTimestamp(m.Timestamp)
			if err != nil {
				return nil, fmt.Errorf("%w: metricData[%d].timestamp: %v", ErrInvalidArguments, i, err)
			}
			datum.Timestamp = aws.Time(t)
		}
		if m.Unit != "" {
			datum.Unit = cwtypes.StandardUnit(m.Unit)
		}
		if m.StorageResolution != nil {
			datum.StorageResolution = m.StorageResolution
		}
		input.MetricData = append(input.MetricData, datum)
	}
	return s.proxy.CloudWatch().PutMetricData(ctx, input)
}

func (s *CloudWatchService) getMetricStatistics(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwGetMetricStatisticsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Namespace) == "" || strings.TrimSpace(in.MetricName) == "" {
		return nil, fmt.Errorf("%w: namespace and metricName are required", ErrInvalidArguments)
	}
	if in.StartTime == "" || in.EndTime == "" || in.Period == nil {
		return nil, fmt.Errorf("%w: startTime, endTime and period are required", ErrInvalidArguments)
	}
	start, err := parseStreamTimestamp(in.StartTime)
	if err != nil {
		return nil, fmt.Errorf("%w: startTime: %v", ErrInvalidArguments, err)
	}
	end, err := parseStreamTimestamp(in.EndTime)
	if err != nil {
		return nil, fmt.Errorf("%w: endTime: %v", ErrInvalidArguments, err)
	}
	if *in.Period < 1 {
		return nil, fmt.Errorf("%w: period must be positive", ErrInvalidArguments)
	}
	input := &cloudwatch.GetMetricStatisticsInput{
		Namespace:  aws.String(in.Namespace),
		MetricName: aws.String(in.MetricName),
		StartTime:  aws.Time(start),
		EndTime:    aws.Time(end),
		Period:     in.Period,
	}
	for _, stat := range in.Statistics {
		input.Statistics = append(input.Statistics, cwtypes.Statistic(stat))
	}
	for _, d := range in.Dimensions {
		if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Value) == "" {
			return nil, fmt.Errorf("%w: dimensions require name and value", ErrInvalidArguments)
		}
		input.Dimensions = append(input.Dimensions, cwtypes.Dimension{Name: aws.String(d.Name), Value: aws.String(d.Value)})
	}
	if in.Unit != "" {
		input.Unit = cwtypes.StandardUnit(in.Unit)
	}
	return s.proxy.CloudWatch().GetMetricStatistics(ctx, input)
}

func (s *CloudWatchService) getMetricData(ctx context.Context, args json.RawMessage) (any, error) {
	var in cwGetMetricDataArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if len(in.MetricDataQueries) == 0 {
		return nil, fmt.Errorf("%w: metricDataQueries is required", ErrInvalidArguments)
	}
	input, err := buildCWQueryArgs(&in)
	if err != nil {
		return nil, err
	}
	return s.proxy.CloudWatch().GetMetricData(ctx, input)
}
