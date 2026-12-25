package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const iamServicePrefix = "iam"

// IAMService exposes IAM operations as MCP tools. It depends only on
// ports.ProxyService.
type IAMService struct {
	proxy ports.ProxyService
}

// NewIAMService creates the IAM MCP service.
func NewIAMService(proxy ports.ProxyService) *IAMService {
	return &IAMService{proxy: proxy}
}

// RegisterIAM registers all IAM operation tools into reg.
func RegisterIAM(reg *Registry, proxy ports.ProxyService) error {
	return NewIAMService(proxy).Register(reg)
}

// Register adds the 29 IAM tools to reg.
func (s *IAMService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listUsers", ReadOnly: true, Description: "List IAM users with optional path prefix and pagination.", Handler: s.listUsers},
		{OperationID: "createUser", Description: "Create an IAM user.", Handler: s.createUser},
		{OperationID: "getUser", ReadOnly: true, Description: "Get an IAM user by name.", Handler: s.getUser},
		{OperationID: "deleteUser", Destructive: true, Description: "Delete an IAM user by name.", Handler: s.deleteUser},
		{OperationID: "createAccessKey", Description: "Create an access key for an IAM user.", Handler: s.createAccessKey},
		{OperationID: "listAccessKeys", ReadOnly: true, Description: "List access keys for an IAM user.", Handler: s.listAccessKeys},
		{OperationID: "deleteAccessKey", Destructive: true, Description: "Delete an IAM access key.", Handler: s.deleteAccessKey},
		{OperationID: "updateAccessKeyStatus", Description: "Activate or deactivate an IAM access key.", Handler: s.updateAccessKeyStatus},
		{OperationID: "listRoles", ReadOnly: true, Description: "List IAM roles with optional path prefix and pagination.", Handler: s.listRoles},
		{OperationID: "createRole", Description: "Create an IAM role with a trust policy.", Handler: s.createRole},
		{OperationID: "getRole", ReadOnly: true, Description: "Get an IAM role by name.", Handler: s.getRole},
		{OperationID: "deleteRole", Destructive: true, Description: "Delete an IAM role by name.", Handler: s.deleteRole},
		{OperationID: "attachRolePolicy", Description: "Attach a managed policy to an IAM role.", Handler: s.attachRolePolicy},
		{OperationID: "listAttachedRolePolicies", ReadOnly: true, Description: "List managed policies attached to an IAM role.", Handler: s.listAttachedRolePolicies},
		{OperationID: "detachRolePolicy", Destructive: true, Description: "Detach a managed policy from an IAM role.", Handler: s.detachRolePolicy},
		{OperationID: "getRolePolicy", ReadOnly: true, Description: "Get an inline policy embedded in an IAM role.", Handler: s.getRolePolicy},
		{OperationID: "listRolePolicies", ReadOnly: true, Description: "List inline policy names for an IAM role.", Handler: s.listRolePolicies},
		{OperationID: "listPoliciesOrGetByArn", ReadOnly: true, Description: "List IAM managed policies, or get one policy when policyArn is supplied.", Handler: s.listPoliciesOrGetByArn},
		{OperationID: "createPolicy", Description: "Create a managed IAM policy.", Handler: s.createPolicy},
		{OperationID: "deletePolicy", Destructive: true, Description: "Delete a managed IAM policy by ARN.", Handler: s.deletePolicy},
		{OperationID: "createGroup", Description: "Create an IAM group.", Handler: s.createGroup},
		{OperationID: "listGroups", ReadOnly: true, Description: "List IAM groups with optional path prefix and pagination.", Handler: s.listGroups},
		{OperationID: "getGroup", ReadOnly: true, Description: "Get an IAM group by name.", Handler: s.getGroup},
		{OperationID: "deleteGroup", Destructive: true, Description: "Delete an IAM group by name.", Handler: s.deleteGroup},
		{OperationID: "addUserToGroup", Description: "Add an IAM user to a group.", Handler: s.addUserToGroup},
		{OperationID: "listUsersForGroup", ReadOnly: true, Description: "List IAM users that belong to a group.", Handler: s.listUsersForGroup},
		{OperationID: "removeUserFromGroup", Destructive: true, Description: "Remove an IAM user from a group.", Handler: s.removeUserFromGroup},
		{OperationID: "listGroupsForUser", ReadOnly: true, Description: "List IAM groups that a user belongs to.", Handler: s.listGroupsForUser},
		{OperationID: "listUserPolicies", ReadOnly: true, Description: "List inline policy names for an IAM user.", Handler: s.listUserPolicies},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(iamServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type iamListUsersArgs struct {
	PathPrefix string `json:"pathPrefix,omitempty"`
	Marker     string `json:"marker,omitempty"`
	MaxItems   *int32 `json:"maxItems,omitempty"`
}

type iamCreateUserArgs struct {
	UserName string `json:"userName"`
	Path     string `json:"path,omitempty"`
}

type iamUserNameArgs struct {
	UserName string `json:"userName"`
}

type iamCreateAccessKeyArgs struct {
	UserName string `json:"userName,omitempty"`
}

type iamListAccessKeysArgs struct {
	UserName string `json:"userName,omitempty"`
	Marker   string `json:"marker,omitempty"`
	MaxItems *int32 `json:"maxItems,omitempty"`
}

type iamAccessKeyArgs struct {
	UserName    string `json:"userName,omitempty"`
	AccessKeyId string `json:"accessKeyId"`
}

type iamUpdateAccessKeyStatusArgs struct {
	UserName    string `json:"userName,omitempty"`
	AccessKeyId string `json:"accessKeyId"`
	Status      string `json:"status"`
}

type iamCreateRoleArgs struct {
	RoleName                 string `json:"roleName"`
	AssumeRolePolicyDocument string `json:"assumeRolePolicyDocument"`
	Path                     string `json:"path,omitempty"`
	Description              string `json:"description,omitempty"`
	MaxSessionDuration       *int32 `json:"maxSessionDuration,omitempty"`
}

type iamRoleNameArgs struct {
	RoleName string `json:"roleName"`
}

type iamRolePolicyArgs struct {
	RoleName  string `json:"roleName"`
	PolicyArn string `json:"policyArn"`
}

type iamListAttachedRolePoliciesArgs struct {
	RoleName   string `json:"roleName"`
	PathPrefix string `json:"pathPrefix,omitempty"`
	Marker     string `json:"marker,omitempty"`
	MaxItems   *int32 `json:"maxItems,omitempty"`
}

type iamRolePolicyNameArgs struct {
	RoleName   string `json:"roleName"`
	PolicyName string `json:"policyName"`
}

type iamListRolePoliciesArgs struct {
	RoleName string `json:"roleName"`
	Marker   string `json:"marker,omitempty"`
	MaxItems *int32 `json:"maxItems,omitempty"`
}

type iamListPoliciesArgs struct {
	PolicyArn  string `json:"policyArn,omitempty"`
	PathPrefix string `json:"pathPrefix,omitempty"`
	Scope      string `json:"scope,omitempty"`
	Marker     string `json:"marker,omitempty"`
	MaxItems   *int32 `json:"maxItems,omitempty"`
}

type iamCreatePolicyArgs struct {
	PolicyName     string `json:"policyName"`
	PolicyDocument string `json:"policyDocument"`
	Path           string `json:"path,omitempty"`
	Description    string `json:"description,omitempty"`
}

type iamPolicyArnArgs struct {
	PolicyArn string `json:"policyArn"`
}

type iamCreateGroupArgs struct {
	GroupName string `json:"groupName"`
	Path      string `json:"path,omitempty"`
}

type iamListGroupsArgs struct {
	PathPrefix string `json:"pathPrefix,omitempty"`
	Marker     string `json:"marker,omitempty"`
	MaxItems   *int32 `json:"maxItems,omitempty"`
}

type iamGroupNameArgs struct {
	GroupName string `json:"groupName"`
	Marker    string `json:"marker,omitempty"`
	MaxItems  *int32 `json:"maxItems,omitempty"`
}

type iamGroupUserArgs struct {
	GroupName string `json:"groupName"`
	UserName  string `json:"userName"`
}

type iamListGroupsForUserArgs struct {
	UserName string `json:"userName"`
	Marker   string `json:"marker,omitempty"`
	MaxItems *int32 `json:"maxItems,omitempty"`
}

type iamListUserPoliciesArgs struct {
	UserName string `json:"userName"`
	Marker   string `json:"marker,omitempty"`
	MaxItems *int32 `json:"maxItems,omitempty"`
}

func (s *IAMService) listUsers(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListUsersArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &iam.ListUsersInput{MaxItems: in.MaxItems}
	if in.PathPrefix != "" {
		input.PathPrefix = aws.String(in.PathPrefix)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListUsers(ctx, input)
}

func (s *IAMService) createUser(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamCreateUserArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: userName is required", ErrInvalidArguments)
	}
	input := &iam.CreateUserInput{UserName: aws.String(in.UserName)}
	if in.Path != "" {
		input.Path = aws.String(in.Path)
	}
	return s.proxy.IAM().CreateUser(ctx, input)
}

func (s *IAMService) getUser(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamUserNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: userName is required", ErrInvalidArguments)
	}
	return s.proxy.IAM().GetUser(ctx, &iam.GetUserInput{UserName: aws.String(in.UserName)})
}

func (s *IAMService) deleteUser(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamUserNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: userName is required", ErrInvalidArguments)
	}
	return s.proxy.IAM().DeleteUser(ctx, &iam.DeleteUserInput{UserName: aws.String(in.UserName)})
}

func (s *IAMService) createAccessKey(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamCreateAccessKeyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &iam.CreateAccessKeyInput{}
	if in.UserName != "" {
		input.UserName = aws.String(in.UserName)
	}
	return s.proxy.IAM().CreateAccessKey(ctx, input)
}

func (s *IAMService) listAccessKeys(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListAccessKeysArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &iam.ListAccessKeysInput{MaxItems: in.MaxItems}
	if in.UserName != "" {
		input.UserName = aws.String(in.UserName)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListAccessKeys(ctx, input)
}

func (s *IAMService) deleteAccessKey(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamAccessKeyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AccessKeyId) == "" {
		return nil, fmt.Errorf("%w: accessKeyId is required", ErrInvalidArguments)
	}
	input := &iam.DeleteAccessKeyInput{AccessKeyId: aws.String(in.AccessKeyId)}
	if in.UserName != "" {
		input.UserName = aws.String(in.UserName)
	}
	return s.proxy.IAM().DeleteAccessKey(ctx, input)
}

func (s *IAMService) updateAccessKeyStatus(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamUpdateAccessKeyStatusArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.AccessKeyId) == "" {
		return nil, fmt.Errorf("%w: accessKeyId is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.Status) == "" {
		return nil, fmt.Errorf("%w: status is required", ErrInvalidArguments)
	}
	input := &iam.UpdateAccessKeyInput{
		AccessKeyId: aws.String(in.AccessKeyId),
		Status:      iamtypes.StatusType(in.Status),
	}
	if in.UserName != "" {
		input.UserName = aws.String(in.UserName)
	}
	return s.proxy.IAM().UpdateAccessKeyStatus(ctx, input)
}

func (s *IAMService) listRoles(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListUsersArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &iam.ListRolesInput{MaxItems: in.MaxItems}
	if in.PathPrefix != "" {
		input.PathPrefix = aws.String(in.PathPrefix)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListRoles(ctx, input)
}

func (s *IAMService) createRole(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamCreateRoleArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" {
		return nil, fmt.Errorf("%w: roleName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.AssumeRolePolicyDocument) == "" {
		return nil, fmt.Errorf("%w: assumeRolePolicyDocument is required", ErrInvalidArguments)
	}
	input := &iam.CreateRoleInput{
		RoleName:                 aws.String(in.RoleName),
		AssumeRolePolicyDocument: aws.String(in.AssumeRolePolicyDocument),
	}
	if in.Path != "" {
		input.Path = aws.String(in.Path)
	}
	if in.Description != "" {
		input.Description = aws.String(in.Description)
	}
	if in.MaxSessionDuration != nil {
		input.MaxSessionDuration = in.MaxSessionDuration
	}
	return s.proxy.IAM().CreateRole(ctx, input)
}

func (s *IAMService) getRole(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamRoleNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" {
		return nil, fmt.Errorf("%w: roleName is required", ErrInvalidArguments)
	}
	return s.proxy.IAM().GetRole(ctx, &iam.GetRoleInput{RoleName: aws.String(in.RoleName)})
}

func (s *IAMService) deleteRole(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamRoleNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" {
		return nil, fmt.Errorf("%w: roleName is required", ErrInvalidArguments)
	}
	return s.proxy.IAM().DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String(in.RoleName)})
}

func (s *IAMService) attachRolePolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamRolePolicyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" || strings.TrimSpace(in.PolicyArn) == "" {
		return nil, fmt.Errorf("%w: roleName and policyArn are required", ErrInvalidArguments)
	}
	return s.proxy.IAM().AttachRolePolicy(ctx, &iam.AttachRolePolicyInput{
		RoleName:  aws.String(in.RoleName),
		PolicyArn: aws.String(in.PolicyArn),
	})
}

func (s *IAMService) listAttachedRolePolicies(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListAttachedRolePoliciesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" {
		return nil, fmt.Errorf("%w: roleName is required", ErrInvalidArguments)
	}
	input := &iam.ListAttachedRolePoliciesInput{RoleName: aws.String(in.RoleName), MaxItems: in.MaxItems}
	if in.PathPrefix != "" {
		input.PathPrefix = aws.String(in.PathPrefix)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListAttachedRolePolicies(ctx, input)
}

func (s *IAMService) detachRolePolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamRolePolicyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" || strings.TrimSpace(in.PolicyArn) == "" {
		return nil, fmt.Errorf("%w: roleName and policyArn are required", ErrInvalidArguments)
	}
	return s.proxy.IAM().DetachRolePolicy(ctx, &iam.DetachRolePolicyInput{
		RoleName:  aws.String(in.RoleName),
		PolicyArn: aws.String(in.PolicyArn),
	})
}

func (s *IAMService) getRolePolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamRolePolicyNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" || strings.TrimSpace(in.PolicyName) == "" {
		return nil, fmt.Errorf("%w: roleName and policyName are required", ErrInvalidArguments)
	}
	return s.proxy.IAM().GetRolePolicy(ctx, &iam.GetRolePolicyInput{
		RoleName:   aws.String(in.RoleName),
		PolicyName: aws.String(in.PolicyName),
	})
}

func (s *IAMService) listRolePolicies(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListRolePoliciesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.RoleName) == "" {
		return nil, fmt.Errorf("%w: roleName is required", ErrInvalidArguments)
	}
	input := &iam.ListRolePoliciesInput{RoleName: aws.String(in.RoleName), MaxItems: in.MaxItems}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListRolePolicies(ctx, input)
}

func (s *IAMService) listPoliciesOrGetByArn(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListPoliciesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.PolicyArn) != "" {
		return s.proxy.IAM().GetPolicy(ctx, &iam.GetPolicyInput{PolicyArn: aws.String(in.PolicyArn)})
	}
	input := &iam.ListPoliciesInput{MaxItems: in.MaxItems}
	if in.PathPrefix != "" {
		input.PathPrefix = aws.String(in.PathPrefix)
	}
	if in.Scope != "" {
		input.Scope = iamtypes.PolicyScopeType(in.Scope)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListPolicies(ctx, input)
}

func (s *IAMService) createPolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamCreatePolicyArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.PolicyName) == "" {
		return nil, fmt.Errorf("%w: policyName is required", ErrInvalidArguments)
	}
	if strings.TrimSpace(in.PolicyDocument) == "" {
		return nil, fmt.Errorf("%w: policyDocument is required", ErrInvalidArguments)
	}
	input := &iam.CreatePolicyInput{
		PolicyName:     aws.String(in.PolicyName),
		PolicyDocument: aws.String(in.PolicyDocument),
	}
	if in.Path != "" {
		input.Path = aws.String(in.Path)
	}
	if in.Description != "" {
		input.Description = aws.String(in.Description)
	}
	return s.proxy.IAM().CreatePolicy(ctx, input)
}

func (s *IAMService) deletePolicy(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamPolicyArnArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.PolicyArn) == "" {
		return nil, fmt.Errorf("%w: policyArn is required", ErrInvalidArguments)
	}
	return s.proxy.IAM().DeletePolicy(ctx, &iam.DeletePolicyInput{PolicyArn: aws.String(in.PolicyArn)})
}

func (s *IAMService) createGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamCreateGroupArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" {
		return nil, fmt.Errorf("%w: groupName is required", ErrInvalidArguments)
	}
	input := &iam.CreateGroupInput{GroupName: aws.String(in.GroupName)}
	if in.Path != "" {
		input.Path = aws.String(in.Path)
	}
	return s.proxy.IAM().CreateGroup(ctx, input)
}

func (s *IAMService) listGroups(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListGroupsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &iam.ListGroupsInput{MaxItems: in.MaxItems}
	if in.PathPrefix != "" {
		input.PathPrefix = aws.String(in.PathPrefix)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListGroups(ctx, input)
}

func (s *IAMService) getGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamGroupNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" {
		return nil, fmt.Errorf("%w: groupName is required", ErrInvalidArguments)
	}
	input := &iam.GetGroupInput{GroupName: aws.String(in.GroupName), MaxItems: in.MaxItems}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().GetGroup(ctx, input)
}

func (s *IAMService) deleteGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamGroupNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" {
		return nil, fmt.Errorf("%w: groupName is required", ErrInvalidArguments)
	}
	return s.proxy.IAM().DeleteGroup(ctx, &iam.DeleteGroupInput{GroupName: aws.String(in.GroupName)})
}

func (s *IAMService) addUserToGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamGroupUserArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" || strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: groupName and userName are required", ErrInvalidArguments)
	}
	return s.proxy.IAM().AddUserToGroup(ctx, &iam.AddUserToGroupInput{
		GroupName: aws.String(in.GroupName),
		UserName:  aws.String(in.UserName),
	})
}

func (s *IAMService) listUsersForGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamGroupNameArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" {
		return nil, fmt.Errorf("%w: groupName is required", ErrInvalidArguments)
	}
	input := &iam.GetGroupInput{GroupName: aws.String(in.GroupName), MaxItems: in.MaxItems}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	out, err := s.proxy.IAM().GetGroup(ctx, input)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{
			"Users":       []iamtypes.User{},
			"IsTruncated": false,
			"Marker":      "",
		}, nil
	}
	return map[string]any{
		"Users":       out.Users,
		"IsTruncated": out.IsTruncated,
		"Marker":      out.Marker,
	}, nil
}

func (s *IAMService) removeUserFromGroup(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamGroupUserArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.GroupName) == "" || strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: groupName and userName are required", ErrInvalidArguments)
	}
	return s.proxy.IAM().RemoveUserFromGroup(ctx, &iam.RemoveUserFromGroupInput{
		GroupName: aws.String(in.GroupName),
		UserName:  aws.String(in.UserName),
	})
}

func (s *IAMService) listGroupsForUser(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListGroupsForUserArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: userName is required", ErrInvalidArguments)
	}
	input := &iam.ListGroupsForUserInput{UserName: aws.String(in.UserName), MaxItems: in.MaxItems}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListGroupsForUser(ctx, input)
}

func (s *IAMService) listUserPolicies(ctx context.Context, args json.RawMessage) (any, error) {
	var in iamListUserPoliciesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.UserName) == "" {
		return nil, fmt.Errorf("%w: userName is required", ErrInvalidArguments)
	}
	input := &iam.ListUserPoliciesInput{UserName: aws.String(in.UserName), MaxItems: in.MaxItems}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	return s.proxy.IAM().ListUserPolicies(ctx, input)
}
