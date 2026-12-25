package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const elasticacheServicePrefix = "elasticache"

// ElastiCacheService exposes elasticache operations as MCP tools. It depends only on ports.ProxyService.
type ElastiCacheService struct {
	proxy ports.ProxyService
}

// NewElastiCacheService creates the elasticache MCP service.
func NewElastiCacheService(proxy ports.ProxyService) *ElastiCacheService {
	return &ElastiCacheService{proxy: proxy}
}

// RegisterElastiCache registers all elasticache operation tools into reg.
func RegisterElastiCache(reg *Registry, proxy ports.ProxyService) error {
	return NewElastiCacheService(proxy).Register(reg)
}

// Register adds the 12 elasticache tools to reg.
func (s *ElastiCacheService) Register(reg *Registry) error {
	for _, def := range elasticacheOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(elasticacheServicePrefix, def.operationID),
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

type elasticacheOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*ElastiCacheService) ToolHandler
}

var elasticacheOpDefs = []elasticacheOpDef{
	{operationID: "describeCacheClusters", readOnly: true, destructive: false, description: "Describe cache clusters", handler: elasticacheHandler(ports.ElastiCachePort.DescribeCacheClusters, []string{})},
	{operationID: "createCacheCluster", readOnly: false, destructive: false, description: "Create cache cluster", handler: elasticacheHandler(ports.ElastiCachePort.CreateCacheCluster, []string{"cacheClusterId"})},
	{operationID: "deleteCacheCluster", readOnly: false, destructive: true, description: "Delete cache cluster", handler: func(s *ElastiCacheService) ToolHandler { return s.deleteCacheClusterTool() }},
	{operationID: "describeReplicationGroups", readOnly: true, destructive: false, description: "Describe replication groups", handler: elasticacheHandler(ports.ElastiCachePort.DescribeReplicationGroups, []string{})},
	{operationID: "createReplicationGroup", readOnly: false, destructive: false, description: "Create replication group", handler: elasticacheHandler(ports.ElastiCachePort.CreateReplicationGroup, []string{"replicationGroupId", "replicationGroupDescription"})},
	{operationID: "deleteReplicationGroup", readOnly: false, destructive: true, description: "Delete replication group", handler: func(s *ElastiCacheService) ToolHandler { return s.deleteReplicationGroupTool() }},
	{operationID: "describeCacheParameterGroups", readOnly: true, destructive: false, description: "Describe cache parameter groups", handler: elasticacheHandler(ports.ElastiCachePort.DescribeCacheParameterGroups, []string{})},
	{operationID: "describeCacheParameters", readOnly: true, destructive: false, description: "Describe cache parameters", handler: elasticacheHandler(ports.ElastiCachePort.DescribeCacheParameters, []string{"cacheParameterGroupName"})},
	{operationID: "describeCacheSubnetGroups", readOnly: true, destructive: false, description: "Describe cache subnet groups", handler: elasticacheHandler(ports.ElastiCachePort.DescribeCacheSubnetGroups, []string{})},
	{operationID: "describeCacheSecurityGroups", readOnly: true, destructive: false, description: "Describe cache security groups", handler: elasticacheHandler(ports.ElastiCachePort.DescribeCacheSecurityGroups, []string{})},
	{operationID: "describeSnapshots", readOnly: true, destructive: false, description: "Describe snapshots", handler: elasticacheHandler(ports.ElastiCachePort.DescribeSnapshots, []string{})},
	{operationID: "describeUpdateActions", readOnly: true, destructive: false, description: "Describe update actions", handler: elasticacheHandler(ports.ElastiCachePort.DescribeUpdateActions, []string{})},
}

func elasticacheHandler[I any, O any](call func(ports.ElastiCachePort, context.Context, *I) (*O, error), required []string) func(*ElastiCacheService) ToolHandler {
	return func(s *ElastiCacheService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := elasticacheRequire(args, required); err != nil {
				return nil, err
			}
			if err := elasticacheValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.ElastiCache(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return elasticacheGuardOutput(out), nil
		}
	}
}

func elasticacheRequire(args json.RawMessage, required []string) error {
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
		if !found || elasticacheEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func elasticacheEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func elasticacheValidatePagination(in any) error {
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

func elasticacheGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}

func (s *ElastiCacheService) deleteReplicationGroupTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			ID                      string `json:"id,omitempty"`
			ReplicationGroupID      string `json:"replicationGroupId,omitempty"`
			FinalSnapshotIdentifier string `json:"finalSnapshotIdentifier,omitempty"`
			RetainPrimaryCluster    bool   `json:"retainPrimaryCluster,omitempty"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		groupID := in.ReplicationGroupID
		if groupID == "" {
			groupID = in.ID
		}
		if strings.TrimSpace(groupID) == "" {
			return nil, fmt.Errorf("%w: replicationGroupId is required", ErrInvalidArguments)
		}
		input := &elasticache.DeleteReplicationGroupInput{ReplicationGroupId: aws.String(groupID)}
		if in.FinalSnapshotIdentifier != "" {
			input.FinalSnapshotIdentifier = aws.String(in.FinalSnapshotIdentifier)
		}
		if in.RetainPrimaryCluster {
			input.RetainPrimaryCluster = aws.Bool(true)
		}
		out, err := s.proxy.ElastiCache().DeleteReplicationGroup(ctx, input)
		if err != nil {
			return nil, err
		}
		return elasticacheGuardOutput(out), nil
	}
}

func (s *ElastiCacheService) deleteCacheClusterTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			ID                      string `json:"id,omitempty"`
			CacheClusterID          string `json:"cacheClusterId,omitempty"`
			FinalSnapshotIdentifier string `json:"finalSnapshotIdentifier,omitempty"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		clusterID := in.CacheClusterID
		if clusterID == "" {
			clusterID = in.ID
		}
		if strings.TrimSpace(clusterID) == "" {
			return nil, fmt.Errorf("%w: cacheClusterId is required", ErrInvalidArguments)
		}
		input := &elasticache.DeleteCacheClusterInput{CacheClusterId: aws.String(clusterID)}
		if in.FinalSnapshotIdentifier != "" {
			input.FinalSnapshotIdentifier = aws.String(in.FinalSnapshotIdentifier)
		}
		out, err := s.proxy.ElastiCache().DeleteCacheCluster(ctx, input)
		if err != nil {
			return nil, err
		}
		return elasticacheGuardOutput(out), nil
	}
}
