package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const ssmServicePrefix = "ssm"

// SSMService exposes SSM Parameter Store proxy operations as MCP tools. It
// depends only on ports.ProxyService.
type SSMService struct {
	proxy ports.ProxyService
}

// NewSSMService creates the SSM MCP service.
func NewSSMService(proxy ports.ProxyService) *SSMService {
	return &SSMService{proxy: proxy}
}

// RegisterSSM registers all SSM operation tools into reg.
func RegisterSSM(reg *Registry, proxy ports.ProxyService) error {
	return NewSSMService(proxy).Register(reg)
}

// Register adds the 9 SSM tools to reg.
func (s *SSMService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "describeParametersOrBatchGet", ReadOnly: true, Description: "List SSM parameters, or batch-get parameters when names are supplied.", Handler: s.describeParametersOrBatchGet},
		{OperationID: "putParameter", Description: "Create or update an SSM parameter.", Handler: s.putParameter},
		{OperationID: "getParameter", ReadOnly: true, Description: "Get an SSM parameter by name.", Handler: s.getParameter},
		{OperationID: "deleteParameter", Destructive: true, Description: "Delete an SSM parameter by name.", Handler: s.deleteParameter},
		{OperationID: "getParameterHistory", ReadOnly: true, Description: "Get version history for an SSM parameter.", Handler: s.getParameterHistory},
		{OperationID: "getParametersByPath", ReadOnly: true, Description: "Get SSM parameters under a path hierarchy.", Handler: s.getParametersByPath},
		{OperationID: "listTagsForResourceGET", ReadOnly: true, Description: "List tags for an SSM resource.", Handler: s.listTagsForResource},
		{OperationID: "addTagsToResource", Description: "Add tags to an SSM resource.", Handler: s.addTagsToResource},
		{OperationID: "removeTagsFromResource", Destructive: true, Description: "Remove tags from an SSM resource by tag key.", Handler: s.removeTagsFromResource},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(ssmServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

// ---------- argument models ----------

// ssmStringListArg accepts either a JSON string (comma-separated) or a string
// array for the names query parameter.
type ssmStringListArg []string

func (a *ssmStringListArg) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		*a = nil
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		var out []string
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
		*a = out
		return nil
	}
	var arr []string
	if err := json.Unmarshal(trimmed, &arr); err != nil {
		return err
	}
	*a = arr
	return nil
}

type ssmFilterArg struct {
	Key    string   `json:"key"`
	Option string   `json:"option,omitempty"`
	Values []string `json:"values,omitempty"`
}

type ssmTagArg struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ssmDescribeOrBatchArgs struct {
	Names            ssmStringListArg `json:"names,omitempty"`
	WithDecryption   *bool            `json:"withDecryption,omitempty"`
	ParameterFilters []ssmFilterArg   `json:"parameterFilters,omitempty"`
	MaxResults       *int32           `json:"maxResults,omitempty"`
	NextToken        string           `json:"nextToken,omitempty"`
}

type ssmPutParameterArgs struct {
	Name           string        `json:"name"`
	Value          string        `json:"value"`
	Type           string        `json:"type"`
	Description    string        `json:"description,omitempty"`
	KeyId          string        `json:"keyId,omitempty"`
	Overwrite      *bool         `json:"overwrite,omitempty"`
	AllowedPattern string        `json:"allowedPattern,omitempty"`
	Tags           []ssmTagArg   `json:"tags,omitempty"`
	Tier           string        `json:"tier,omitempty"`
	Policy         string        `json:"policy,omitempty"`
	DataType       string        `json:"dataType,omitempty"`
}

type ssmParameterNameArgs struct {
	ParameterName string `json:"parameterName"`
}

type ssmGetParameterHistoryArgs struct {
	ParameterName  string `json:"parameterName"`
	WithDecryption *bool  `json:"withDecryption,omitempty"`
	MaxResults     *int32 `json:"maxResults,omitempty"`
	NextToken      string `json:"nextToken,omitempty"`
}

type ssmGetParametersByPathArgs struct {
	Path             string         `json:"path"`
	Recursive        *bool          `json:"recursive,omitempty"`
	ParameterFilters []ssmFilterArg `json:"parameterFilters,omitempty"`
	MaxResults       *int32         `json:"maxResults,omitempty"`
	NextToken        string         `json:"nextToken,omitempty"`
	WithDecryption   *bool          `json:"withDecryption,omitempty"`
}

type ssmListTagsArgs struct {
	ResourceId   string `json:"resourceId"`
	ResourceType string `json:"resourceType"`
}

type ssmAddTagsArgs struct {
	ResourceId   string      `json:"resourceId"`
	ResourceType string      `json:"resourceType"`
	Tags         []ssmTagArg `json:"tags"`
}

type ssmRemoveTagsArgs struct {
	ResourceId   string   `json:"resourceId"`
	ResourceType string   `json:"resourceType"`
	TagKeys      []string `json:"tagKeys"`
}

func buildSSMFilterArgs(filters []ssmFilterArg) []ssmtypes.ParameterStringFilter {
	if len(filters) == 0 {
		return nil
	}
	out := make([]ssmtypes.ParameterStringFilter, 0, len(filters))
	for _, f := range filters {
		if strings.TrimSpace(f.Key) == "" {
			continue
		}
		item := ssmtypes.ParameterStringFilter{Key: aws.String(f.Key)}
		if f.Option != "" {
			item.Option = aws.String(f.Option)
		}
		if len(f.Values) > 0 {
			item.Values = f.Values
		}
		out = append(out, item)
	}
	return out
}

// ---------- handlers ----------

func (s *SSMService) describeParametersOrBatchGet(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmDescribeOrBatchArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if len(in.Names) > 0 {
		input := &ssm.GetParametersInput{Names: in.Names}
		if in.WithDecryption != nil {
			input.WithDecryption = in.WithDecryption
		}
		return s.proxy.SSM().GetParameters(ctx, input)
	}
	input := &ssm.DescribeParametersInput{
		ParameterFilters: buildSSMFilterArgs(in.ParameterFilters),
	}
	if in.MaxResults != nil {
		if *in.MaxResults < 0 {
			return nil, fmt.Errorf("%w: maxResults must be positive", ErrInvalidArguments)
		}
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.SSM().DescribeParameters(ctx, input)
}

func (s *SSMService) putParameter(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmPutParameterArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("name", in.Name); err != nil {
		return nil, err
	}
	if in.Value == "" {
		return nil, fmt.Errorf("%w: value is required", ErrInvalidArguments)
	}
	if err := requireStringField("type", in.Type); err != nil {
		return nil, err
	}
	input := &ssm.PutParameterInput{
		Name:  aws.String(in.Name),
		Value: aws.String(in.Value),
		Type:  ssmtypes.ParameterType(in.Type),
	}
	if in.Description != "" {
		input.Description = aws.String(in.Description)
	}
	if in.KeyId != "" {
		input.KeyId = aws.String(in.KeyId)
	}
	if in.Overwrite != nil {
		input.Overwrite = in.Overwrite
	}
	if in.AllowedPattern != "" {
		input.AllowedPattern = aws.String(in.AllowedPattern)
	}
	if in.Tier != "" {
		input.Tier = ssmtypes.ParameterTier(in.Tier)
	}
	if in.Policy != "" {
		input.Policies = aws.String(in.Policy)
	}
	if in.DataType != "" {
		input.DataType = aws.String(in.DataType)
	}
	for i, t := range in.Tags {
		if strings.TrimSpace(t.Key) == "" {
			return nil, fmt.Errorf("%w: tags[%d].key is required", ErrInvalidArguments, i)
		}
		input.Tags = append(input.Tags, ssmtypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	return s.proxy.SSM().PutParameter(ctx, input)
}

func (s *SSMService) getParameter(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmParameterNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("parameterName", in.ParameterName); err != nil {
		return nil, err
	}
	return s.proxy.SSM().GetParameter(ctx, &ssm.GetParameterInput{Name: aws.String(in.ParameterName)})
}

func (s *SSMService) deleteParameter(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmParameterNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("parameterName", in.ParameterName); err != nil {
		return nil, err
	}
	return s.proxy.SSM().DeleteParameter(ctx, &ssm.DeleteParameterInput{Name: aws.String(in.ParameterName)})
}

func (s *SSMService) getParameterHistory(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmGetParameterHistoryArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("parameterName", in.ParameterName); err != nil {
		return nil, err
	}
	input := &ssm.GetParameterHistoryInput{Name: aws.String(in.ParameterName)}
	if in.WithDecryption != nil {
		input.WithDecryption = in.WithDecryption
	}
	if in.MaxResults != nil {
		if *in.MaxResults < 0 {
			return nil, fmt.Errorf("%w: maxResults must be positive", ErrInvalidArguments)
		}
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	return s.proxy.SSM().GetParameterHistory(ctx, input)
}

func (s *SSMService) getParametersByPath(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmGetParametersByPathArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("path", in.Path); err != nil {
		return nil, err
	}
	input := &ssm.GetParametersByPathInput{
		Path:             aws.String(in.Path),
		ParameterFilters: buildSSMFilterArgs(in.ParameterFilters),
	}
	if in.Recursive != nil {
		input.Recursive = in.Recursive
	}
	if in.MaxResults != nil {
		if *in.MaxResults < 0 {
			return nil, fmt.Errorf("%w: maxResults must be positive", ErrInvalidArguments)
		}
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.WithDecryption != nil {
		input.WithDecryption = in.WithDecryption
	}
	return s.proxy.SSM().GetParametersByPath(ctx, input)
}

func (s *SSMService) listTagsForResource(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmListTagsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceId); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceType", in.ResourceType); err != nil {
		return nil, err
	}
	return s.proxy.SSM().ListTagsForResource(ctx, &ssm.ListTagsForResourceInput{
		ResourceId:   aws.String(in.ResourceId),
		ResourceType: ssmtypes.ResourceTypeForTagging(in.ResourceType),
	})
}

func (s *SSMService) addTagsToResource(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmAddTagsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceId); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceType", in.ResourceType); err != nil {
		return nil, err
	}
	if len(in.Tags) == 0 {
		return nil, fmt.Errorf("%w: tags is required", ErrInvalidArguments)
	}
	input := &ssm.AddTagsToResourceInput{
		ResourceId:   aws.String(in.ResourceId),
		ResourceType: ssmtypes.ResourceTypeForTagging(in.ResourceType),
	}
	for i, t := range in.Tags {
		if strings.TrimSpace(t.Key) == "" {
			return nil, fmt.Errorf("%w: tags[%d].key is required", ErrInvalidArguments, i)
		}
		input.Tags = append(input.Tags, ssmtypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	return s.proxy.SSM().AddTagsToResource(ctx, input)
}

func (s *SSMService) removeTagsFromResource(ctx context.Context, args json.RawMessage) (any, error) {
	var in ssmRemoveTagsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceId", in.ResourceId); err != nil {
		return nil, err
	}
	if err := requireStringField("resourceType", in.ResourceType); err != nil {
		return nil, err
	}
	if len(in.TagKeys) == 0 {
		return nil, fmt.Errorf("%w: tagKeys is required", ErrInvalidArguments)
	}
	for i, key := range in.TagKeys {
		if strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("%w: tagKeys[%d] is required", ErrInvalidArguments, i)
		}
	}
	return s.proxy.SSM().RemoveTagsFromResource(ctx, &ssm.RemoveTagsFromResourceInput{
		ResourceId:   aws.String(in.ResourceId),
		ResourceType: ssmtypes.ResourceTypeForTagging(in.ResourceType),
		TagKeys:      in.TagKeys,
	})
}
