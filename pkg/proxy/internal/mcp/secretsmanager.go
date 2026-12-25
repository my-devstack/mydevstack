package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	smtypes "github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const secretsManagerServicePrefix = "secretsmanager"

// SecretsManagerService exposes Secrets Manager operations as MCP tools. It
// depends only on ports.ProxyService.
type SecretsManagerService struct {
	proxy ports.ProxyService
}

// NewSecretsManagerService creates the Secrets Manager MCP service.
func NewSecretsManagerService(proxy ports.ProxyService) *SecretsManagerService {
	return &SecretsManagerService{proxy: proxy}
}

// RegisterSecretsManager registers all Secrets Manager operation tools into reg.
func RegisterSecretsManager(reg *Registry, proxy ports.ProxyService) error {
	return NewSecretsManagerService(proxy).Register(reg)
}

// Register adds the 10 Secrets Manager tools to reg.
func (s *SecretsManagerService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listSecrets", ReadOnly: true, Description: "List Secrets Manager secrets with optional filters and pagination.", Handler: s.listSecrets},
		{OperationID: "createSecret", Description: "Create a Secrets Manager secret with an optional string or binary value.", Handler: s.createSecret},
		{OperationID: "describeSecret", ReadOnly: true, Description: "Describe metadata and versions for a Secrets Manager secret.", Handler: s.describeSecret},
		{OperationID: "updateSecret", Description: "Update a Secrets Manager secret description or value.", Handler: s.updateSecret},
		{OperationID: "deleteSecret", Destructive: true, Description: "Delete or schedule deletion of a Secrets Manager secret.", Handler: s.deleteSecret},
		{OperationID: "restoreSecret", Description: "Restore a Secrets Manager secret scheduled for deletion.", Handler: s.restoreSecret},
		{OperationID: "rotateSecret", Description: "Configure or trigger rotation for a Secrets Manager secret.", Handler: s.rotateSecret},
		{OperationID: "putSecretValue", Description: "Store a new value version for a Secrets Manager secret.", Handler: s.putSecretValue},
		{OperationID: "getSecretValue", ReadOnly: true, Description: "Get the decrypted value of a Secrets Manager secret.", Handler: s.getSecretValue},
		{OperationID: "getRandomPasswordGET", ReadOnly: true, Description: "Generate a random password with optional complexity rules.", Handler: s.getRandomPassword},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(secretsManagerServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type smTagArg struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type smFilterArg struct {
	Key    string   `json:"key"`
	Values []string `json:"values,omitempty"`
}

type smListSecretsArgs struct {
	IncludePlannedDeletion *bool         `json:"includePlannedDeletion,omitempty"`
	MaxResults             *int32        `json:"maxResults,omitempty"`
	NextToken              string        `json:"nextToken,omitempty"`
	Filters                []smFilterArg `json:"filters,omitempty"`
	SortOrder              string        `json:"sortOrder,omitempty"`
}

type smCreateSecretArgs struct {
	Name               string     `json:"name"`
	ClientRequestToken string     `json:"clientRequestToken,omitempty"`
	Description        string     `json:"description,omitempty"`
	KmsKeyId           string     `json:"kmsKeyId,omitempty"`
	SecretBinary       string     `json:"secretBinary,omitempty"`
	SecretString       string     `json:"secretString,omitempty"`
	Tags               []smTagArg `json:"tags,omitempty"`
}

type smSecretIdArgs struct {
	SecretId string `json:"secretId"`
}

type smUpdateSecretArgs struct {
	SecretId           string `json:"secretId"`
	ClientRequestToken string `json:"clientRequestToken,omitempty"`
	Description        string `json:"description,omitempty"`
	KmsKeyId           string `json:"kmsKeyId,omitempty"`
	SecretBinary       string `json:"secretBinary,omitempty"`
	SecretString       string `json:"secretString,omitempty"`
}

type smDeleteSecretArgs struct {
	SecretId                   string `json:"secretId"`
	RecoveryWindowInDays       *int64 `json:"recoveryWindowInDays,omitempty"`
	ForceDeleteWithoutRecovery *bool  `json:"forceDeleteWithoutRecovery,omitempty"`
}

type smRotationRulesArg struct {
	AutomaticallyAfterDays *int64 `json:"automaticallyAfterDays,omitempty"`
	Duration               string `json:"duration,omitempty"`
	ScheduleExpression     string `json:"scheduleExpression,omitempty"`
}

type smRotateSecretArgs struct {
	SecretId           string              `json:"secretId"`
	ClientRequestToken string              `json:"clientRequestToken,omitempty"`
	RotationLambdaARN  string              `json:"rotationLambdaArn,omitempty"`
	RotationRules      *smRotationRulesArg `json:"rotationRules,omitempty"`
	RotateImmediately  *bool               `json:"rotateImmediately,omitempty"`
}

type smPutSecretValueArgs struct {
	SecretId           string   `json:"secretId"`
	ClientRequestToken string   `json:"clientRequestToken,omitempty"`
	SecretBinary       string   `json:"secretBinary,omitempty"`
	SecretString       string   `json:"secretString,omitempty"`
	VersionStages      []string `json:"versionStages,omitempty"`
}

type smGetSecretValueArgs struct {
	SecretId     string `json:"secretId"`
	VersionId    string `json:"versionId,omitempty"`
	VersionStage string `json:"versionStage,omitempty"`
}

type smGetRandomPasswordArgs struct {
	PasswordLength          *int64 `json:"passwordLength,omitempty"`
	ExcludeCharacters       string `json:"excludeCharacters,omitempty"`
	ExcludeNumbers          *bool  `json:"excludeNumbers,omitempty"`
	ExcludePunctuation      *bool  `json:"excludePunctuation,omitempty"`
	ExcludeUppercase        *bool  `json:"excludeUppercase,omitempty"`
	ExcludeLowercase        *bool  `json:"excludeLowercase,omitempty"`
	IncludeSpace            *bool  `json:"includeSpace,omitempty"`
	RequireEachIncludedType *bool  `json:"requireEachIncludedType,omitempty"`
}

func decodeBase64Secret(value, field string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("%w: %s must be base64: %v", ErrInvalidArguments, field, err)
	}
	return decoded, nil
}

func (s *SecretsManagerService) listSecrets(ctx context.Context, args json.RawMessage) (any, error) {
	var in smListSecretsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &secretsmanager.ListSecretsInput{}
	if in.IncludePlannedDeletion != nil {
		input.IncludePlannedDeletion = in.IncludePlannedDeletion
	}
	if in.MaxResults != nil {
		if *in.MaxResults < 1 || *in.MaxResults > 100 {
			return nil, fmt.Errorf("%w: maxResults must be between 1 and 100", ErrInvalidArguments)
		}
		input.MaxResults = in.MaxResults
	}
	if in.NextToken != "" {
		input.NextToken = aws.String(in.NextToken)
	}
	if in.SortOrder != "" {
		input.SortOrder = smtypes.SortOrderType(in.SortOrder)
	}
	for _, f := range in.Filters {
		input.Filters = append(input.Filters, smtypes.Filter{Key: smtypes.FilterNameStringType(f.Key), Values: f.Values})
	}
	return s.proxy.SecretsManager().ListSecrets(ctx, input)
}

func (s *SecretsManagerService) createSecret(ctx context.Context, args json.RawMessage) (any, error) {
	var in smCreateSecretArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidArguments)
	}
	input := &secretsmanager.CreateSecretInput{Name: aws.String(in.Name)}
	if in.ClientRequestToken != "" {
		input.ClientRequestToken = aws.String(in.ClientRequestToken)
	}
	if in.Description != "" {
		input.Description = aws.String(in.Description)
	}
	if in.KmsKeyId != "" {
		input.KmsKeyId = aws.String(in.KmsKeyId)
	}
	if in.SecretString != "" {
		input.SecretString = aws.String(in.SecretString)
	}
	if in.SecretBinary != "" {
		decoded, err := decodeBase64Secret(in.SecretBinary, "secretBinary")
		if err != nil {
			return nil, err
		}
		input.SecretBinary = decoded
	}
	for i, t := range in.Tags {
		if strings.TrimSpace(t.Key) == "" {
			return nil, fmt.Errorf("%w: tags[%d].key is required", ErrInvalidArguments, i)
		}
		input.Tags = append(input.Tags, smtypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
	}
	return s.proxy.SecretsManager().CreateSecret(ctx, input)
}

func (s *SecretsManagerService) describeSecret(ctx context.Context, args json.RawMessage) (any, error) {
	var in smSecretIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	return s.proxy.SecretsManager().DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{SecretId: aws.String(in.SecretId)})
}

func (s *SecretsManagerService) updateSecret(ctx context.Context, args json.RawMessage) (any, error) {
	var in smUpdateSecretArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	input := &secretsmanager.UpdateSecretInput{SecretId: aws.String(in.SecretId)}
	if in.ClientRequestToken != "" {
		input.ClientRequestToken = aws.String(in.ClientRequestToken)
	}
	if in.Description != "" {
		input.Description = aws.String(in.Description)
	}
	if in.KmsKeyId != "" {
		input.KmsKeyId = aws.String(in.KmsKeyId)
	}
	if in.SecretString != "" {
		input.SecretString = aws.String(in.SecretString)
	}
	if in.SecretBinary != "" {
		decoded, err := decodeBase64Secret(in.SecretBinary, "secretBinary")
		if err != nil {
			return nil, err
		}
		input.SecretBinary = decoded
	}
	return s.proxy.SecretsManager().UpdateSecret(ctx, input)
}

func (s *SecretsManagerService) deleteSecret(ctx context.Context, args json.RawMessage) (any, error) {
	var in smDeleteSecretArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	input := &secretsmanager.DeleteSecretInput{SecretId: aws.String(in.SecretId)}
	if in.RecoveryWindowInDays != nil {
		if *in.RecoveryWindowInDays < 1 {
			return nil, fmt.Errorf("%w: recoveryWindowInDays must be positive", ErrInvalidArguments)
		}
		input.RecoveryWindowInDays = in.RecoveryWindowInDays
	}
	if in.ForceDeleteWithoutRecovery != nil {
		input.ForceDeleteWithoutRecovery = in.ForceDeleteWithoutRecovery
	}
	return s.proxy.SecretsManager().DeleteSecret(ctx, input)
}

func (s *SecretsManagerService) restoreSecret(ctx context.Context, args json.RawMessage) (any, error) {
	var in smSecretIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	return s.proxy.SecretsManager().RestoreSecret(ctx, &secretsmanager.RestoreSecretInput{SecretId: aws.String(in.SecretId)})
}

func (s *SecretsManagerService) rotateSecret(ctx context.Context, args json.RawMessage) (any, error) {
	var in smRotateSecretArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	input := &secretsmanager.RotateSecretInput{SecretId: aws.String(in.SecretId)}
	if in.ClientRequestToken != "" {
		input.ClientRequestToken = aws.String(in.ClientRequestToken)
	}
	if in.RotationLambdaARN != "" {
		input.RotationLambdaARN = aws.String(in.RotationLambdaARN)
	}
	if in.RotateImmediately != nil {
		input.RotateImmediately = in.RotateImmediately
	}
	if in.RotationRules != nil {
		rules := &smtypes.RotationRulesType{}
		if in.RotationRules.AutomaticallyAfterDays != nil {
			rules.AutomaticallyAfterDays = in.RotationRules.AutomaticallyAfterDays
		}
		if in.RotationRules.Duration != "" {
			rules.Duration = aws.String(in.RotationRules.Duration)
		}
		if in.RotationRules.ScheduleExpression != "" {
			rules.ScheduleExpression = aws.String(in.RotationRules.ScheduleExpression)
		}
		input.RotationRules = rules
	}
	return s.proxy.SecretsManager().RotateSecret(ctx, input)
}

func (s *SecretsManagerService) putSecretValue(ctx context.Context, args json.RawMessage) (any, error) {
	var in smPutSecretValueArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	if in.SecretString == "" && in.SecretBinary == "" {
		return nil, fmt.Errorf("%w: secretString or secretBinary is required", ErrInvalidArguments)
	}
	input := &secretsmanager.PutSecretValueInput{SecretId: aws.String(in.SecretId)}
	if in.ClientRequestToken != "" {
		input.ClientRequestToken = aws.String(in.ClientRequestToken)
	}
	if in.SecretString != "" {
		input.SecretString = aws.String(in.SecretString)
	}
	if in.SecretBinary != "" {
		decoded, err := decodeBase64Secret(in.SecretBinary, "secretBinary")
		if err != nil {
			return nil, err
		}
		input.SecretBinary = decoded
	}
	if len(in.VersionStages) > 0 {
		input.VersionStages = in.VersionStages
	}
	return s.proxy.SecretsManager().PutSecretValue(ctx, input)
}

func (s *SecretsManagerService) getSecretValue(ctx context.Context, args json.RawMessage) (any, error) {
	var in smGetSecretValueArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.SecretId) == "" {
		return nil, fmt.Errorf("%w: secretId is required", ErrInvalidArguments)
	}
	input := &secretsmanager.GetSecretValueInput{SecretId: aws.String(in.SecretId)}
	if in.VersionId != "" {
		input.VersionId = aws.String(in.VersionId)
	}
	if in.VersionStage != "" {
		input.VersionStage = aws.String(in.VersionStage)
	}
	return s.proxy.SecretsManager().GetSecretValue(ctx, input)
}

func (s *SecretsManagerService) getRandomPassword(ctx context.Context, args json.RawMessage) (any, error) {
	var in smGetRandomPasswordArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &secretsmanager.GetRandomPasswordInput{}
	if in.PasswordLength != nil {
		if *in.PasswordLength < 1 || *in.PasswordLength > 4096 {
			return nil, fmt.Errorf("%w: passwordLength must be between 1 and 4096", ErrInvalidArguments)
		}
		input.PasswordLength = in.PasswordLength
	}
	if in.ExcludeCharacters != "" {
		input.ExcludeCharacters = aws.String(in.ExcludeCharacters)
	}
	if in.ExcludeNumbers != nil {
		input.ExcludeNumbers = in.ExcludeNumbers
	}
	if in.ExcludePunctuation != nil {
		input.ExcludePunctuation = in.ExcludePunctuation
	}
	if in.ExcludeUppercase != nil {
		input.ExcludeUppercase = in.ExcludeUppercase
	}
	if in.ExcludeLowercase != nil {
		input.ExcludeLowercase = in.ExcludeLowercase
	}
	if in.IncludeSpace != nil {
		input.IncludeSpace = in.IncludeSpace
	}
	if in.RequireEachIncludedType != nil {
		input.RequireEachIncludedType = in.RequireEachIncludedType
	}
	return s.proxy.SecretsManager().GetRandomPassword(ctx, input)
}
