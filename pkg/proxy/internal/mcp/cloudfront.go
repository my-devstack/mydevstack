package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	cftypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/google/uuid"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const cloudFrontServicePrefix = "cloudfront"

// CloudFrontService exposes CloudFront operations as MCP tools. It depends
// only on ports.ProxyService.
type CloudFrontService struct {
	proxy ports.ProxyService
}

// NewCloudFrontService creates the CloudFront MCP service.
func NewCloudFrontService(proxy ports.ProxyService) *CloudFrontService {
	return &CloudFrontService{proxy: proxy}
}

// RegisterCloudFront registers all CloudFront operation tools into reg.
func RegisterCloudFront(reg *Registry, proxy ports.ProxyService) error {
	return NewCloudFrontService(proxy).Register(reg)
}

// Register adds the 10 CloudFront tools to reg.
func (s *CloudFrontService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "listDistributions", ReadOnly: true, Description: "List CloudFront distributions.", Handler: s.listDistributions},
		{OperationID: "createDistribution", Description: "Create a CloudFront distribution from a simplified DTO.", Handler: s.createDistribution},
		{OperationID: "getDistribution", ReadOnly: true, Description: "Get a CloudFront distribution by ID.", Handler: s.getDistribution},
		{OperationID: "updateDistribution", Description: "Update a CloudFront distribution by ID.", Handler: s.updateDistribution},
		{OperationID: "deleteDistribution", Destructive: true, Description: "Disable and delete a CloudFront distribution by ID.", Handler: s.deleteDistribution},
		{OperationID: "listInvalidations", ReadOnly: true, Description: "List invalidations for a CloudFront distribution.", Handler: s.listInvalidations},
		{OperationID: "createInvalidation", Description: "Create an invalidation for paths on a CloudFront distribution.", Handler: s.createInvalidation},
		{OperationID: "listOriginAccessControls", ReadOnly: true, Description: "List CloudFront origin access controls.", Handler: s.listOriginAccessControls},
		{OperationID: "createOriginAccessControl", Description: "Create a CloudFront origin access control.", Handler: s.createOriginAccessControl},
		{OperationID: "deleteOriginAccessControl", Destructive: true, Description: "Delete a CloudFront origin access control by ID.", Handler: s.deleteOriginAccessControl},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(cloudFrontServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

type cfOriginArg struct {
	Id                    string `json:"id,omitempty"`
	DomainName            string `json:"domainName"`
	OriginPath            string `json:"originPath,omitempty"`
	OriginAccessControlId string `json:"originAccessControlId,omitempty"`
	S3OriginConfig        *struct {
		OriginAccessIdentity string `json:"originAccessIdentity,omitempty"`
	} `json:"s3OriginConfig,omitempty"`
	CustomOriginConfig *struct {
		HTTPPort             int32  `json:"httpPort,omitempty"`
		HTTPSPort            int32  `json:"httpsPort,omitempty"`
		OriginProtocolPolicy string `json:"originProtocolPolicy,omitempty"`
	} `json:"customOriginConfig,omitempty"`
}

type cfDefaultCacheBehaviorArg struct {
	TargetOriginId       string   `json:"targetOriginId,omitempty"`
	ViewerProtocolPolicy string   `json:"viewerProtocolPolicy,omitempty"`
	CachePolicyId        string   `json:"cachePolicyId,omitempty"`
	AllowedMethods       []string `json:"allowedMethods,omitempty"`
	Compress             *bool    `json:"compress,omitempty"`
}

type cfDistributionArgs struct {
	DistributionId       string                     `json:"distributionId"`
	Comment              string                     `json:"comment,omitempty"`
	Enabled              *bool                      `json:"enabled,omitempty"`
	DefaultRootObject    string                     `json:"defaultRootObject,omitempty"`
	Origins              []cfOriginArg              `json:"origins,omitempty"`
	DefaultCacheBehavior *cfDefaultCacheBehaviorArg `json:"defaultCacheBehavior,omitempty"`
	PriceClass           string                     `json:"priceClass,omitempty"`
	Aliases              []string                   `json:"aliases,omitempty"`
	Marker               string                     `json:"marker,omitempty"`
	MaxItems             *int32                     `json:"maxItems,omitempty"`
}

type cfDistributionIdArgs struct {
	DistributionId string `json:"distributionId"`
}

type cfListInvalidationsArgs struct {
	DistributionId string `json:"distributionId"`
	Marker         string `json:"marker,omitempty"`
	MaxItems       *int32 `json:"maxItems,omitempty"`
}

type cfCreateInvalidationArgs struct {
	DistributionId  string   `json:"distributionId"`
	Paths           []string `json:"paths"`
	CallerReference string   `json:"callerReference,omitempty"`
}

type cfListOriginAccessControlsArgs struct {
	Marker   string `json:"marker,omitempty"`
	MaxItems *int32 `json:"maxItems,omitempty"`
}

type cfOriginAccessControlConfigArg struct {
	Name                          string `json:"name"`
	Description                   string `json:"description,omitempty"`
	SigningBehavior               string `json:"signingBehavior"`
	SigningProtocol               string `json:"signingProtocol"`
	OriginAccessControlOriginType string `json:"originAccessControlOriginType,omitempty"`
}

type cfCreateOriginAccessControlArgs struct {
	OriginAccessControlConfig *cfOriginAccessControlConfigArg `json:"originAccessControlConfig"`
}

type cfDeleteOriginAccessControlArgs struct {
	OriginAccessControlId string `json:"originAccessControlId"`
}

func buildCFOrigins(origins []cfOriginArg) (*cftypes.Origins, error) {
	if len(origins) == 0 {
		return nil, fmt.Errorf("%w: origins is required", ErrInvalidArguments)
	}
	items := make([]cftypes.Origin, 0, len(origins))
	for i, o := range origins {
		if strings.TrimSpace(o.DomainName) == "" {
			return nil, fmt.Errorf("%w: origins[%d].domainName is required", ErrInvalidArguments, i)
		}
		origin := cftypes.Origin{DomainName: aws.String(o.DomainName)}
		if o.Id != "" {
			origin.Id = aws.String(o.Id)
		} else {
			origin.Id = aws.String(fmt.Sprintf("origin-%d", i))
		}
		if o.OriginPath != "" {
			origin.OriginPath = aws.String(o.OriginPath)
		}
		if o.OriginAccessControlId != "" {
			origin.OriginAccessControlId = aws.String(o.OriginAccessControlId)
		}
		if o.S3OriginConfig != nil {
			origin.S3OriginConfig = &cftypes.S3OriginConfig{OriginAccessIdentity: aws.String(o.S3OriginConfig.OriginAccessIdentity)}
		} else if o.CustomOriginConfig != nil {
			origin.CustomOriginConfig = &cftypes.CustomOriginConfig{
				HTTPPort:             aws.Int32(o.CustomOriginConfig.HTTPPort),
				HTTPSPort:            aws.Int32(o.CustomOriginConfig.HTTPSPort),
				OriginProtocolPolicy: cftypes.OriginProtocolPolicy(o.CustomOriginConfig.OriginProtocolPolicy),
			}
		} else {
			origin.S3OriginConfig = &cftypes.S3OriginConfig{OriginAccessIdentity: aws.String("")}
		}
		items = append(items, origin)
	}
	return &cftypes.Origins{Quantity: aws.Int32(int32(len(items))), Items: items}, nil
}

func buildCFDefaultCacheBehavior(dto *cfDefaultCacheBehaviorArg, origins []cfOriginArg) (*cftypes.DefaultCacheBehavior, error) {
	if dto == nil {
		dto = &cfDefaultCacheBehaviorArg{}
	}
	target := dto.TargetOriginId
	if target == "" && len(origins) > 0 {
		if origins[0].Id != "" {
			target = origins[0].Id
		} else {
			target = "origin-0"
		}
	}
	if target == "" {
		return nil, fmt.Errorf("%w: defaultCacheBehavior.targetOriginId is required", ErrInvalidArguments)
	}
	policy := cftypes.ViewerProtocolPolicyRedirectToHttps
	if dto.ViewerProtocolPolicy != "" {
		policy = cftypes.ViewerProtocolPolicy(dto.ViewerProtocolPolicy)
	}
	cachePolicy := "658327ea-f89d-4fab-a63d-7e88639e58f6"
	if dto.CachePolicyId != "" {
		cachePolicy = dto.CachePolicyId
	}
	allowed := []cftypes.Method{cftypes.MethodGet, cftypes.MethodHead}
	if len(dto.AllowedMethods) > 0 {
		allowed = make([]cftypes.Method, 0, len(dto.AllowedMethods))
		for _, method := range dto.AllowedMethods {
			allowed = append(allowed, cftypes.Method(method))
		}
	}
	compress := true
	if dto.Compress != nil {
		compress = *dto.Compress
	}
	return &cftypes.DefaultCacheBehavior{
		TargetOriginId:       aws.String(target),
		ViewerProtocolPolicy: policy,
		CachePolicyId:        aws.String(cachePolicy),
		Compress:             aws.Bool(compress),
		AllowedMethods: &cftypes.AllowedMethods{
			Quantity: aws.Int32(int32(len(allowed))),
			Items:    allowed,
			CachedMethods: &cftypes.CachedMethods{
				Quantity: aws.Int32(2),
				Items:    []cftypes.Method{cftypes.MethodGet, cftypes.MethodHead},
			},
		},
	}, nil
}

func buildCFDistributionConfig(in *cfDistributionArgs) (*cftypes.DistributionConfig, error) {
	origins, err := buildCFOrigins(in.Origins)
	if err != nil {
		return nil, err
	}
	dcb, err := buildCFDefaultCacheBehavior(in.DefaultCacheBehavior, in.Origins)
	if err != nil {
		return nil, err
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	priceClass := cftypes.PriceClassPriceClass100
	if in.PriceClass != "" {
		priceClass = cftypes.PriceClass(in.PriceClass)
	}
	config := &cftypes.DistributionConfig{
		CallerReference:      aws.String(uuid.New().String()),
		Comment:              aws.String(in.Comment),
		Enabled:              aws.Bool(enabled),
		Origins:              origins,
		DefaultCacheBehavior: dcb,
		PriceClass:           priceClass,
	}
	if in.DefaultRootObject != "" {
		config.DefaultRootObject = aws.String(in.DefaultRootObject)
	}
	if len(in.Aliases) > 0 {
		config.Aliases = &cftypes.Aliases{Quantity: aws.Int32(int32(len(in.Aliases))), Items: in.Aliases}
	}
	return config, nil
}

func (s *CloudFrontService) listDistributions(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfDistributionArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &cloudfront.ListDistributionsInput{}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	if in.MaxItems != nil {
		input.MaxItems = in.MaxItems
	}
	return s.proxy.CloudFront().ListDistributions(ctx, input)
}

func (s *CloudFrontService) createDistribution(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfDistributionArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	config, err := buildCFDistributionConfig(&in)
	if err != nil {
		return nil, err
	}
	return s.proxy.CloudFront().CreateDistribution(ctx, &cloudfront.CreateDistributionInput{DistributionConfig: config})
}

func (s *CloudFrontService) getDistribution(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfDistributionIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.DistributionId) == "" {
		return nil, fmt.Errorf("%w: distributionId is required", ErrInvalidArguments)
	}
	return s.proxy.CloudFront().GetDistribution(ctx, &cloudfront.GetDistributionInput{Id: aws.String(in.DistributionId)})
}

func (s *CloudFrontService) updateDistribution(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfDistributionArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.DistributionId) == "" {
		return nil, fmt.Errorf("%w: distributionId is required", ErrInvalidArguments)
	}
	current, err := s.proxy.CloudFront().GetDistributionConfig(ctx, &cloudfront.GetDistributionConfigInput{Id: aws.String(in.DistributionId)})
	if err != nil {
		return nil, err
	}
	if current == nil || current.DistributionConfig == nil {
		return nil, fmt.Errorf("distribution %q config not found", in.DistributionId)
	}
	config := current.DistributionConfig
	if in.Comment != "" {
		config.Comment = aws.String(in.Comment)
	}
	if in.Enabled != nil {
		config.Enabled = in.Enabled
	}
	if in.DefaultRootObject != "" {
		config.DefaultRootObject = aws.String(in.DefaultRootObject)
	}
	if len(in.Origins) > 0 {
		origins, err := buildCFOrigins(in.Origins)
		if err != nil {
			return nil, err
		}
		config.Origins = origins
	}
	if in.DefaultCacheBehavior != nil {
		dcb, err := buildCFDefaultCacheBehavior(in.DefaultCacheBehavior, in.Origins)
		if err != nil {
			return nil, err
		}
		config.DefaultCacheBehavior = dcb
	}
	if in.PriceClass != "" {
		config.PriceClass = cftypes.PriceClass(in.PriceClass)
	}
	if len(in.Aliases) > 0 {
		config.Aliases = &cftypes.Aliases{Quantity: aws.Int32(int32(len(in.Aliases))), Items: in.Aliases}
	}
	return s.proxy.CloudFront().UpdateDistribution(ctx, &cloudfront.UpdateDistributionInput{
		Id:                 aws.String(in.DistributionId),
		IfMatch:            current.ETag,
		DistributionConfig: config,
	})
}

func (s *CloudFrontService) deleteDistribution(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfDistributionIdArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.DistributionId) == "" {
		return nil, fmt.Errorf("%w: distributionId is required", ErrInvalidArguments)
	}
	current, err := s.proxy.CloudFront().GetDistributionConfig(ctx, &cloudfront.GetDistributionConfigInput{Id: aws.String(in.DistributionId)})
	if err != nil {
		return nil, err
	}
	if current == nil || current.DistributionConfig == nil {
		return nil, fmt.Errorf("distribution %q config not found", in.DistributionId)
	}
	config := current.DistributionConfig
	if config.Enabled != nil && *config.Enabled {
		config.Enabled = aws.Bool(false)
		if _, err := s.proxy.CloudFront().UpdateDistribution(ctx, &cloudfront.UpdateDistributionInput{
			Id:                 aws.String(in.DistributionId),
			IfMatch:            current.ETag,
			DistributionConfig: config,
		}); err != nil {
			return nil, err
		}
		current, err = s.proxy.CloudFront().GetDistributionConfig(ctx, &cloudfront.GetDistributionConfigInput{Id: aws.String(in.DistributionId)})
		if err != nil {
			return nil, err
		}
	}
	if err := s.proxy.CloudFront().DeleteDistribution(ctx, &cloudfront.DeleteDistributionInput{
		Id:      aws.String(in.DistributionId),
		IfMatch: current.ETag,
	}); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "distributionId": in.DistributionId}, nil
}

func (s *CloudFrontService) listInvalidations(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfListInvalidationsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.DistributionId) == "" {
		return nil, fmt.Errorf("%w: distributionId is required", ErrInvalidArguments)
	}
	input := &cloudfront.ListInvalidationsInput{DistributionId: aws.String(in.DistributionId)}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	if in.MaxItems != nil {
		input.MaxItems = in.MaxItems
	}
	return s.proxy.CloudFront().ListInvalidations(ctx, input)
}

func (s *CloudFrontService) createInvalidation(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfCreateInvalidationArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.DistributionId) == "" {
		return nil, fmt.Errorf("%w: distributionId is required", ErrInvalidArguments)
	}
	if len(in.Paths) == 0 {
		return nil, fmt.Errorf("%w: paths is required", ErrInvalidArguments)
	}
	for i, p := range in.Paths {
		if strings.TrimSpace(p) == "" {
			return nil, fmt.Errorf("%w: paths[%d] must not be empty", ErrInvalidArguments, i)
		}
	}
	callerRef := in.CallerReference
	if callerRef == "" {
		callerRef = uuid.New().String()
	}
	return s.proxy.CloudFront().CreateInvalidation(ctx, &cloudfront.CreateInvalidationInput{
		DistributionId: aws.String(in.DistributionId),
		InvalidationBatch: &cftypes.InvalidationBatch{
			Paths:           &cftypes.Paths{Quantity: aws.Int32(int32(len(in.Paths))), Items: in.Paths},
			CallerReference: aws.String(callerRef),
		},
	})
}

func (s *CloudFrontService) listOriginAccessControls(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfListOriginAccessControlsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &cloudfront.ListOriginAccessControlsInput{}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	if in.MaxItems != nil {
		input.MaxItems = in.MaxItems
	}
	return s.proxy.CloudFront().ListOriginAccessControls(ctx, input)
}

func (s *CloudFrontService) createOriginAccessControl(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfCreateOriginAccessControlArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if in.OriginAccessControlConfig == nil {
		return nil, fmt.Errorf("%w: originAccessControlConfig is required", ErrInvalidArguments)
	}
	cfg := in.OriginAccessControlConfig
	if strings.TrimSpace(cfg.Name) == "" || strings.TrimSpace(cfg.SigningBehavior) == "" || strings.TrimSpace(cfg.SigningProtocol) == "" {
		return nil, fmt.Errorf("%w: originAccessControlConfig requires name, signingBehavior and signingProtocol", ErrInvalidArguments)
	}
	originType := cfg.OriginAccessControlOriginType
	if originType == "" {
		originType = string(cftypes.OriginAccessControlOriginTypesS3)
	}
	return s.proxy.CloudFront().CreateOriginAccessControl(ctx, &cloudfront.CreateOriginAccessControlInput{
		OriginAccessControlConfig: &cftypes.OriginAccessControlConfig{
			Name:                          aws.String(cfg.Name),
			Description:                   aws.String(cfg.Description),
			SigningBehavior:               cftypes.OriginAccessControlSigningBehaviors(cfg.SigningBehavior),
			SigningProtocol:               cftypes.OriginAccessControlSigningProtocols(cfg.SigningProtocol),
			OriginAccessControlOriginType: cftypes.OriginAccessControlOriginTypes(originType),
		},
	})
}

func (s *CloudFrontService) deleteOriginAccessControl(ctx context.Context, args json.RawMessage) (any, error) {
	var in cfDeleteOriginAccessControlArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.OriginAccessControlId) == "" {
		return nil, fmt.Errorf("%w: originAccessControlId is required", ErrInvalidArguments)
	}
	current, err := s.proxy.CloudFront().GetOriginAccessControl(ctx, &cloudfront.GetOriginAccessControlInput{Id: aws.String(in.OriginAccessControlId)})
	if err != nil {
		return nil, err
	}
	var etag *string
	if current != nil {
		etag = current.ETag
	}
	if err := s.proxy.CloudFront().DeleteOriginAccessControl(ctx, &cloudfront.DeleteOriginAccessControlInput{
		Id:      aws.String(in.OriginAccessControlId),
		IfMatch: etag,
	}); err != nil {
		return nil, err
	}
	return map[string]any{"deleted": true, "originAccessControlId": in.OriginAccessControlId}, nil
}
