package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	"sort"
)

const cognitoServicePrefix = "cognito"

// CognitoService exposes cognito operations as MCP tools. It depends only on ports.ProxyService.
type CognitoService struct {
	proxy ports.ProxyService
}

// NewCognitoService creates the cognito MCP service.
func NewCognitoService(proxy ports.ProxyService) *CognitoService {
	return &CognitoService{proxy: proxy}
}

// RegisterCognito registers all cognito operation tools into reg.
func RegisterCognito(reg *Registry, proxy ports.ProxyService) error {
	return NewCognitoService(proxy).Register(reg)
}

// Register adds the 34 cognito tools to reg.
func (s *CognitoService) Register(reg *Registry) error {
	for _, def := range cognitoOpDefs {
		spec := ToolSpec{
			Name:        NamespacedToolName(cognitoServicePrefix, def.operationID),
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

type cognitoOpDef struct {
	operationID string
	readOnly    bool
	destructive bool
	description string
	handler     func(*CognitoService) ToolHandler
}

var cognitoOpDefs = []cognitoOpDef{
	{operationID: "listUserPools", readOnly: true, destructive: false, description: "List user pools", handler: cognitoHandler(ports.CognitoPort.ListUserPools, []string{})},
	{operationID: "createUserPool", readOnly: false, destructive: false, description: "Create user pool", handler: cognitoHandler(ports.CognitoPort.CreateUserPool, []string{"poolName"})},
	{operationID: "describeUserPool", readOnly: true, destructive: false, description: "Describe user pool", handler: cognitoHandler(ports.CognitoPort.DescribeUserPool, []string{"userPoolId"})},
	{operationID: "deleteUserPool", readOnly: false, destructive: true, description: "Delete user pool", handler: cognitoHandler(ports.CognitoPort.DeleteUserPool, []string{"userPoolId"})},
	{operationID: "updateUserPool", readOnly: false, destructive: false, description: "Update user pool", handler: cognitoHandler(ports.CognitoPort.UpdateUserPool, []string{"userPoolId"})},
	{operationID: "cognitoListUsers", readOnly: true, destructive: false, description: "List users", handler: cognitoHandler(ports.CognitoPort.ListUsers, []string{"userPoolId"})},
	{operationID: "adminCreateUser", readOnly: false, destructive: false, description: "Admin create user", handler: cognitoHandler(ports.CognitoPort.AdminCreateUser, []string{"userPoolId", "username"})},
	{operationID: "adminGetUser", readOnly: true, destructive: false, description: "Admin get user", handler: cognitoHandler(ports.CognitoPort.AdminGetUser, []string{"userPoolId", "username"})},
	{operationID: "adminUpdateUserAttributes", readOnly: false, destructive: false, description: "Admin update user attributes", handler: cognitoHandler(ports.CognitoPort.AdminUpdateUserAttributes, []string{"userPoolId", "username", "userAttributes"})},
	{operationID: "adminDeleteUser", readOnly: false, destructive: true, description: "Admin delete user", handler: cognitoHandler(ports.CognitoPort.AdminDeleteUser, []string{"userPoolId", "username"})},
	{operationID: "cognitoListGroups", readOnly: true, destructive: false, description: "List groups", handler: cognitoHandler(ports.CognitoPort.ListGroups, []string{"userPoolId"})},
	{operationID: "cognitoCreateGroup", readOnly: false, destructive: false, description: "Create group", handler: cognitoHandler(ports.CognitoPort.CreateGroup, []string{"userPoolId", "groupName"})},
	{operationID: "cognitoGetGroup", readOnly: true, destructive: false, description: "Get group", handler: cognitoHandler(ports.CognitoPort.GetGroup, []string{"userPoolId", "groupName"})},
	{operationID: "updateGroup", readOnly: false, destructive: false, description: "Update group", handler: cognitoHandler(ports.CognitoPort.UpdateGroup, []string{"userPoolId", "groupName"})},
	{operationID: "cognitoDeleteGroup", readOnly: false, destructive: true, description: "Delete group", handler: cognitoHandler(ports.CognitoPort.DeleteGroup, []string{"userPoolId", "groupName"})},
	{operationID: "listUserPoolClients", readOnly: true, destructive: false, description: "List user pool clients", handler: cognitoHandler(ports.CognitoPort.ListUserPoolClients, []string{"userPoolId"})},
	{operationID: "createUserPoolClient", readOnly: false, destructive: false, description: "Create user pool client", handler: cognitoHandler(ports.CognitoPort.CreateUserPoolClient, []string{"userPoolId", "clientName"})},
	{operationID: "describeUserPoolClient", readOnly: true, destructive: false, description: "Describe user pool client", handler: cognitoHandler(ports.CognitoPort.DescribeUserPoolClient, []string{"userPoolId", "clientId"})},
	{operationID: "updateUserPoolClient", readOnly: false, destructive: false, description: "Update user pool client", handler: cognitoHandler(ports.CognitoPort.UpdateUserPoolClient, []string{"userPoolId", "clientId"})},
	{operationID: "deleteUserPoolClient", readOnly: false, destructive: true, description: "Delete user pool client", handler: cognitoHandler(ports.CognitoPort.DeleteUserPoolClient, []string{"userPoolId", "clientId"})},
	{operationID: "adminAddUserToGroup", readOnly: false, destructive: false, description: "Add user to group", handler: cognitoHandler(ports.CognitoPort.AdminAddUserToGroup, []string{"userPoolId", "username", "groupName"})},
	{operationID: "adminListGroupsForUser", readOnly: true, destructive: false, description: "List groups for user", handler: cognitoHandler(ports.CognitoPort.AdminListGroupsForUser, []string{"userPoolId", "username"})},
	{operationID: "adminRemoveUserFromGroup", readOnly: false, destructive: true, description: "Remove user from group", handler: cognitoHandler(ports.CognitoPort.AdminRemoveUserFromGroup, []string{"userPoolId", "username", "groupName"})},
	{operationID: "cognitoListUsersInGroup", readOnly: true, destructive: false, description: "List users in group", handler: cognitoHandler(ports.CognitoPort.ListUsersInGroup, []string{"userPoolId", "groupName"})},
	{operationID: "adminSetUserPassword", readOnly: false, destructive: false, description: "Set user password", handler: cognitoHandler(ports.CognitoPort.AdminSetUserPassword, []string{"userPoolId", "username", "password"})},
	{operationID: "listResourceServers", readOnly: true, destructive: false, description: "List resource servers", handler: cognitoHandler(ports.CognitoPort.ListResourceServers, []string{"userPoolId"})},
	{operationID: "createResourceServer", readOnly: false, destructive: false, description: "Create resource server", handler: cognitoHandler(ports.CognitoPort.CreateResourceServer, []string{"userPoolId", "identifier", "name"})},
	{operationID: "describeResourceServer", readOnly: true, destructive: false, description: "Describe resource server", handler: cognitoHandler(ports.CognitoPort.DescribeResourceServer, []string{"userPoolId", "identifier"})},
	{operationID: "deleteResourceServer", readOnly: false, destructive: true, description: "Delete resource server", handler: cognitoHandler(ports.CognitoPort.DeleteResourceServer, []string{"userPoolId", "identifier"})},
	{operationID: "cognitoListTagsForResource", readOnly: true, destructive: false, description: "List tags for resource", handler: func(s *CognitoService) ToolHandler { return s.listTagsForResourceTool() }},
	{operationID: "cognitoUpdateTags", readOnly: false, destructive: false, description: "Update tags", handler: func(s *CognitoService) ToolHandler { return s.updateTagsTool() }},
	{operationID: "initiateAuth", readOnly: false, destructive: false, description: "Initiate auth", handler: cognitoHandler(ports.CognitoPort.InitiateAuth, []string{"clientId", "authFlow"})},
	{operationID: "adminInitiateAuth", readOnly: false, destructive: false, description: "Admin initiate auth", handler: cognitoHandler(ports.CognitoPort.AdminInitiateAuth, []string{"userPoolId", "clientId", "authFlow"})},
	{operationID: "respondToAuthChallenge", readOnly: false, destructive: false, description: "Respond to auth challenge", handler: cognitoHandler(ports.CognitoPort.RespondToAuthChallenge, []string{"clientId", "challengeName"})},
}

func cognitoHandler[I any, O any](call func(ports.CognitoPort, context.Context, *I) (*O, error), required []string) func(*CognitoService) ToolHandler {
	return func(s *CognitoService) ToolHandler {
		return func(ctx context.Context, args json.RawMessage) (any, error) {
			var in I
			if err := DecodeArguments(args, &in); err != nil {
				return nil, err
			}
			if err := cognitoRequire(args, required); err != nil {
				return nil, err
			}
			if err := cognitoValidatePagination(&in); err != nil {
				return nil, err
			}
			out, err := call(s.proxy.Cognito(), ctx, &in)
			if err != nil {
				return nil, err
			}
			return cognitoGuardOutput(out), nil
		}
	}
}

func cognitoRequire(args json.RawMessage, required []string) error {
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
		if !found || cognitoEmptyArgument(raw) {
			return fmt.Errorf("%w: %s is required", ErrInvalidArguments, name)
		}
	}
	return nil
}

func cognitoEmptyArgument(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	return value == "" || value == "null" || value == `"`+`"` || value == "[]"
}

func cognitoValidatePagination(in any) error {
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

func cognitoGuardOutput(out any) any {
	if out == nil {
		return map[string]any{}
	}
	v := reflect.ValueOf(out)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return map[string]any{}
	}
	return out
}

func (s *CognitoService) listTagsForResourceTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			UserPoolID string `json:"userPoolId"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := cognitoRequire(args, []string{"userPoolId"}); err != nil {
			return nil, err
		}
		arn := fmt.Sprintf("arn:aws:cognito-idp:%s:000000000000:userpool/%s", s.proxy.Region(), in.UserPoolID)
		out, err := s.proxy.Cognito().ListTagsForResource(ctx, &cognitoidentityprovider.ListTagsForResourceInput{ResourceArn: aws.String(arn)})
		if err != nil {
			return nil, err
		}
		return cognitoGuardOutput(out), nil
	}
}

func (s *CognitoService) updateTagsTool() ToolHandler {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var in struct {
			UserPoolID  string            `json:"userPoolId"`
			Tags        map[string]string `json:"tags,omitempty"`
			RemovedKeys []string          `json:"removedKeys,omitempty"`
		}
		if err := DecodeArguments(args, &in); err != nil {
			return nil, err
		}
		if err := cognitoRequire(args, []string{"userPoolId"}); err != nil {
			return nil, err
		}
		arn := fmt.Sprintf("arn:aws:cognito-idp:%s:000000000000:userpool/%s", s.proxy.Region(), in.UserPoolID)
		keys := make([]string, 0, len(in.Tags))
		for key := range in.Tags {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if _, err := s.proxy.Cognito().TagResource(ctx, &cognitoidentityprovider.TagResourceInput{
				ResourceArn: aws.String(arn),
				Tags:        map[string]string{key: in.Tags[key]},
			}); err != nil {
				return nil, err
			}
		}
		for _, key := range in.RemovedKeys {
			if _, err := s.proxy.Cognito().UntagResource(ctx, &cognitoidentityprovider.UntagResourceInput{
				ResourceArn: aws.String(arn),
				TagKeys:     []string{key},
			}); err != nil {
				return nil, err
			}
		}
		return map[string]string{"message": "Tags updated successfully"}, nil
	}
}
