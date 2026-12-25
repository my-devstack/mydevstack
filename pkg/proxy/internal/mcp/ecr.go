package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	ecrtypes "github.com/aws/aws-sdk-go-v2/service/ecr/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	"sort"
)

const ecrServicePrefix = "ecr"

// ECRService exposes ecr operations as MCP tools. It depends only on ports.ProxyService.
type ECRService struct {
	proxy ports.ProxyService
}

// NewECRService creates the ecr MCP service.
func NewECRService(proxy ports.ProxyService) *ECRService {
	return &ECRService{proxy: proxy}
}

// RegisterECR registers all ecr operation tools into reg.
func RegisterECR(reg *Registry, proxy ports.ProxyService) error {
	return NewECRService(proxy).Register(reg)
}

// Register adds the 11 ecr tools to reg.
func (s *ECRService) Register(reg *Registry) error {
	for _, def := range ecrOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(ecrServicePrefix, def.operationID),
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

type ecrOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*ECRService) ToolHandler
}

var ecrOpDefs = []ecrOpDef{
	{operationID: "describeRepositories", readOnly: true, destructive: false, description: "Describe repositories", handler: ecrHandler(ports.ECRPort.DescribeRepositories, []string{})},
	{operationID: "createRepository", readOnly: false, destructive: false, description: "Create repository", handler: ecrHandler(ports.ECRPort.CreateRepository, []string{"repositoryName"})},
	{operationID: "describeRepository", readOnly: true, destructive: false, description: "Describe repository", handler: func(s *ECRService) ToolHandler { return s.describeRepositoryTool() }},
	{operationID: "deleteRepository", readOnly: false, destructive: true, description: "Delete repository", handler: ecrHandler(ports.ECRPort.DeleteRepository, []string{"repositoryName"})},
	{operationID: "getAuthorizationToken", readOnly: true, destructive: false, description: "Get authorization token", handler: ecrHandler(ports.ECRPort.GetAuthorizationToken, []string{})},
	{operationID: "listImages", readOnly: true, destructive: false, description: "List images", handler: ecrHandler(ports.ECRPort.ListImages, []string{"repositoryName"})},
	{operationID: "describeImages", readOnly: true, destructive: false, description: "Describe images", handler: ecrHandler(ports.ECRPort.DescribeImages, []string{"repositoryName"})},
	{operationID: "batchGetImage", readOnly: true, destructive: false, description: "Batch get images", handler: ecrHandler(ports.ECRPort.BatchGetImage, []string{"repositoryName"})},
	{operationID: "batchDeleteImage", readOnly: false, destructive: true, description: "Batch delete images", handler: ecrHandler(ports.ECRPort.BatchDeleteImage, []string{"repositoryName", "imageIds"})},
	{operationID: "listTagsForResource", readOnly: true, destructive: false, description: "List tags for resource", handler: func(s *ECRService) ToolHandler { return s.listTagsForResourceTool() }},
	{operationID: "updateTags", readOnly: false, destructive: false, description: "Update tags", handler: func(s *ECRService) ToolHandler { return s.updateTagsTool() }},
}

func ecrHandler[I any, O any](call func(ports.ECRPort, context.Context, *I) (*O, error), required []string) func(*ECRService) ToolHandler {
	return func(s *ECRService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := ecrRequire(args, required); err != nil {
				return nil, err
			}
			if err := ecrValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.ECR(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return ecrGuardOutput(out), nil
		}
	}
}

func ecrRequire(args json.RawMessage, required []string) error {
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
		if !found || ecrEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func ecrEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func ecrValidatePagination(in any) error {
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

func ecrGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}

func (s *ECRService) repositoryARN(repositoryName string) string {
	return fmt.Sprintf("arn:aws:ecr:%s:000000000000:repository/%s", s.proxy.Region(), repositoryName)
}

func (s *ECRService) describeRepositoryTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			RepositoryName string `json:"repositoryName"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := ecrRequire(args, []string{"repositoryName"}); err != nil {
			return nil, err
		}
		out, err := s.proxy.ECR().DescribeRepositories(ctx, &ecr.DescribeRepositoriesInput{RepositoryNames: []string{in.RepositoryName}})
		if err != nil {
			return nil, err
		}
		return ecrGuardOutput(out), nil
	}
}

func (s *ECRService) listTagsForResourceTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			RepositoryName string `json:"repositoryName"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := ecrRequire(args, []string{"repositoryName"}); err != nil {
			return nil, err
		}
		out, err := s.proxy.ECR().ListTagsForResource(ctx, &ecr.ListTagsForResourceInput{ResourceArn: aws.String(s.repositoryARN(in.RepositoryName))})
		if err != nil {
			return nil, err
		}
		return ecrGuardOutput(out), nil
	}
}

func (s *ECRService) updateTagsTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			RepositoryName string            `json:"repositoryName"`
			Tags           map[string]string `json:"tags,omitempty"`
			RemovedKeys    []string          `json:"removedKeys,omitempty"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := ecrRequire(args, []string{"repositoryName"}); err != nil {
			return nil, err
		}
		arn := s.repositoryARN(in.RepositoryName)
		keys := make([]string, 0, len(in.Tags))
		for key := range in.Tags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if _, err := s.proxy.ECR().TagResource(ctx, &ecr.TagResourceInput{
				ResourceArn: aws.String(arn),
				Tags:        []ecrtypes.Tag{{Key: aws.String(key), Value: aws.String(in.Tags[key])}},
			}); err != nil {
				return nil, err
			}
		}
		for _, key := range in.RemovedKeys {
			if _, err := s.proxy.ECR().UntagResource(ctx, &ecr.UntagResourceInput{
				ResourceArn: aws.String(arn),
				TagKeys:     []string{key},
			}); err != nil {
				return nil, err
			}
		}
		return map[string]string{"message": "Tags updated successfully"}, nil
	}
}
