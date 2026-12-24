package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
)

const rdsServicePrefix = "rds"

// RDSService exposes RDS proxy operations as MCP tools. It depends only on
// ports.ProxyService.
type RDSService struct {
	proxy ports.ProxyService
}

// NewRDSService creates the RDS MCP service.
func NewRDSService(proxy ports.ProxyService) *RDSService {
	return &RDSService{proxy: proxy}
}

// RegisterRDS registers all RDS operation tools into reg.
func RegisterRDS(reg *Registry, proxy ports.ProxyService) error {
	return NewRDSService(proxy).Register(reg)
}

// Register adds the 7 RDS tools to reg.
func (s *RDSService) Register(reg *Registry) error {
	specs := []ToolSpec{
		{OperationID: "describeDBInstances", ReadOnly: true, Description: "List RDS DB instances with optional filters and pagination.", Handler: s.describeDBInstances},
		{OperationID: "createDBInstance", Description: "Create an RDS DB instance.", Handler: s.createDBInstance},
		{OperationID: "deleteDBInstance", Destructive: true, Description: "Delete an RDS DB instance.", Handler: s.deleteDBInstance},
		{OperationID: "modifyDBInstance", Description: "Modify an RDS DB instance.", Handler: s.modifyDBInstance},
		{OperationID: "rebootDBInstance", Description: "Reboot an RDS DB instance.", Handler: s.rebootDBInstance},
		{OperationID: "describeDBSubnetGroups", ReadOnly: true, Description: "List RDS DB subnet groups with optional pagination.", Handler: s.describeDBSubnetGroups},
		{OperationID: "describeDBEngineVersions", ReadOnly: true, Description: "List RDS DB engine versions with optional filters and pagination.", Handler: s.describeDBEngineVersions},
	}
	for i := range specs {
		spec := specs[i]
		spec.Name = NamespacedToolName(rdsServicePrefix, spec.OperationID)
		if err := reg.Register(spec); err != nil {
			return err
		}
	}
	return nil
}

// ---------- argument models ----------

type rdsFilterArg struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

type rdsDescribeDBInstancesArgs struct {
	DBInstanceIdentifier string         `json:"dbInstanceIdentifier,omitempty"`
	Filters              []rdsFilterArg `json:"filters,omitempty"`
	Marker               string         `json:"marker,omitempty"`
	MaxRecords           *int32         `json:"maxRecords,omitempty"`
}

type rdsCreateDBInstanceArgs struct {
	DBInstanceIdentifier           string   `json:"dbInstanceIdentifier"`
	DBInstanceClass                string   `json:"dbInstanceClass"`
	Engine                         string   `json:"engine"`
	EngineVersion                  string   `json:"engineVersion,omitempty"`
	MasterUsername                 string   `json:"masterUsername,omitempty"`
	MasterUserPassword             string   `json:"masterUserPassword,omitempty"`
	AllocatedStorage               *int32   `json:"allocatedStorage,omitempty"`
	DBName                         string   `json:"dbName,omitempty"`
	Port                           *int32   `json:"port,omitempty"`
	VpcSecurityGroupIds            []string `json:"vpcSecurityGroupIds,omitempty"`
	PubliclyAccessible             *bool    `json:"publiclyAccessible,omitempty"`
	MultiAZ                        *bool    `json:"multiAZ,omitempty"`
	StorageType                    string   `json:"storageType,omitempty"`
	BackupRetentionPeriod          *int32   `json:"backupRetentionPeriod,omitempty"`
	PreferredBackupWindow          string   `json:"preferredBackupWindow,omitempty"`
	PreferredMaintenanceWindow     string   `json:"preferredMaintenanceWindow,omitempty"`
	DeletionProtection             *bool    `json:"deletionProtection,omitempty"`
	EnableIAMDatabaseAuthentication *bool   `json:"enableIamDatabaseAuthentication,omitempty"`
	KmsKeyId                       string   `json:"kmsKeyId,omitempty"`
	AvailabilityZone               string   `json:"availabilityZone,omitempty"`
	DBSubnetGroupName              string   `json:"dbSubnetGroupName,omitempty"`
	OptionGroupName                string   `json:"optionGroupName,omitempty"`
	LicenseModel                   string   `json:"licenseModel,omitempty"`
	StorageEncrypted               *bool    `json:"storageEncrypted,omitempty"`
	Tags                           []rdsTag `json:"tags,omitempty"`
}

type rdsTag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type rdsDeleteDBInstanceArgs struct {
	ID                         string `json:"id,omitempty"`
	DBInstanceIdentifier       string `json:"dbInstanceIdentifier,omitempty"`
	SkipFinalSnapshot          *bool  `json:"skipFinalSnapshot,omitempty"`
	FinalDBSnapshotIdentifier  string `json:"finalDbSnapshotIdentifier,omitempty"`
	DeleteAutomatedBackups     *bool  `json:"deleteAutomatedBackups,omitempty"`
}

type rdsModifyDBInstanceArgs struct {
	ID                          string   `json:"id,omitempty"`
	DBInstanceIdentifier        string   `json:"dbInstanceIdentifier,omitempty"`
	DBInstanceClass             string   `json:"dbInstanceClass,omitempty"`
	AllocatedStorage            *int32   `json:"allocatedStorage,omitempty"`
	MasterUserPassword          string   `json:"masterUserPassword,omitempty"`
	NewDBInstanceIdentifier     string   `json:"newDbInstanceIdentifier,omitempty"`
	BackupRetentionPeriod       *int32   `json:"backupRetentionPeriod,omitempty"`
	PreferredBackupWindow       string   `json:"preferredBackupWindow,omitempty"`
	MultiAZ                     *bool    `json:"multiAZ,omitempty"`
	StorageType                 string   `json:"storageType,omitempty"`
	PubliclyAccessible          *bool    `json:"publiclyAccessible,omitempty"`
	DeletionProtection          *bool    `json:"deletionProtection,omitempty"`
	VpcSecurityGroupIds         []string `json:"vpcSecurityGroupIds,omitempty"`
	EngineVersion               string   `json:"engineVersion,omitempty"`
	ApplyImmediately            *bool    `json:"applyImmediately,omitempty"`
	DBPortNumber                *int32   `json:"dbPortNumber,omitempty"`
}

type rdsRebootDBInstanceArgs struct {
	ID                   string `json:"id,omitempty"`
	DBInstanceIdentifier string `json:"dbInstanceIdentifier,omitempty"`
	ForceFailover        *bool  `json:"forceFailover,omitempty"`
}

type rdsDescribeDBSubnetGroupsArgs struct {
	DBSubnetGroupName string         `json:"dbSubnetGroupName,omitempty"`
	Filters           []rdsFilterArg `json:"filters,omitempty"`
	Marker            string         `json:"marker,omitempty"`
	MaxRecords        *int32         `json:"maxRecords,omitempty"`
}

type rdsDescribeDBEngineVersionsArgs struct {
	Engine                     string         `json:"engine,omitempty"`
	EngineVersion              string         `json:"engineVersion,omitempty"`
	DBParameterGroupFamily     string         `json:"dbParameterGroupFamily,omitempty"`
	DefaultOnly                *bool          `json:"defaultOnly,omitempty"`
	Filters                    []rdsFilterArg `json:"filters,omitempty"`
	Marker                     string         `json:"marker,omitempty"`
	MaxRecords                 *int32         `json:"maxRecords,omitempty"`
	ListSupportedCharacterSets *bool          `json:"listSupportedCharacterSets,omitempty"`
	ListSupportedTimezones     *bool          `json:"listSupportedTimezones,omitempty"`
	IncludeAll                 *bool          `json:"includeAll,omitempty"`
}

// ---------- output shaping ----------

func shapeRDSFilters(filters []rdsFilterArg) []rdstypes.Filter {
	if len(filters) == 0 {
		return nil
	}
	out := make([]rdstypes.Filter, 0, len(filters))
	for _, f := range filters {
		if strings.TrimSpace(f.Name) == "" {
			continue
		}
		out = append(out, rdstypes.Filter{Name: aws.String(f.Name), Values: f.Values})
	}
	return out
}

func shapeDBInstanceInstanceEndpoint(endpoint *rdstypes.Endpoint) map[string]any {
	if endpoint == nil {
		return nil
	}
	return map[string]any{
		"Address": strVal(endpoint.Address),
		"Port":    int32Val(endpoint.Port),
	}
}

func shapeDBInstance(in *rdstypes.DBInstance) map[string]any {
	if in == nil {
		return nil
	}
	out := map[string]any{
		"DBInstanceIdentifier": strVal(in.DBInstanceIdentifier),
		"DBInstanceStatus":     strVal(in.DBInstanceStatus),
		"Engine":               strVal(in.Engine),
		"EngineVersion":        strVal(in.EngineVersion),
		"DBInstanceClass":      strVal(in.DBInstanceClass),
		"MasterUsername":       strVal(in.MasterUsername),
		"AllocatedStorage":     int32Val(in.AllocatedStorage),
		"DBName":               strVal(in.DBName),
		"MultiAZ":              boolVal(in.MultiAZ),
		"PubliclyAccessible":   boolVal(in.PubliclyAccessible),
		"StorageType":          strVal(in.StorageType),
		"BackupRetentionPeriod": int32Val(in.BackupRetentionPeriod),
		"DeletionProtection":   boolVal(in.DeletionProtection),
		"IAMDatabaseAuthenticationEnabled": boolVal(in.IAMDatabaseAuthenticationEnabled),
	}
	if endpoint := shapeDBInstanceInstanceEndpoint(in.Endpoint); endpoint != nil {
		out["Endpoint"] = endpoint
	}
	if len(in.VpcSecurityGroups) > 0 {
		groups := make([]map[string]any, 0, len(in.VpcSecurityGroups))
		for _, g := range in.VpcSecurityGroups {
			groups = append(groups, map[string]any{
				"VpcSecurityGroupId": strVal(g.VpcSecurityGroupId),
				"Status":             strVal(g.Status),
			})
		}
		out["VpcSecurityGroups"] = groups
	}
	return out
}

func shapeDBSubnetGroup(in *rdstypes.DBSubnetGroup) map[string]any {
	if in == nil {
		return nil
	}
	out := map[string]any{
		"DBSubnetGroupName":        strVal(in.DBSubnetGroupName),
		"DBSubnetGroupDescription": strVal(in.DBSubnetGroupDescription),
		"VpcId":                    strVal(in.VpcId),
		"SubnetGroupStatus":        strVal(in.SubnetGroupStatus),
	}
	if len(in.Subnets) > 0 {
		subnets := make([]map[string]any, 0, len(in.Subnets))
		for _, sn := range in.Subnets {
			az := ""
			if sn.SubnetAvailabilityZone != nil {
				az = strVal(sn.SubnetAvailabilityZone.Name)
			}
			subnets = append(subnets, map[string]any{
				"SubnetIdentifier":       strVal(sn.SubnetIdentifier),
				"SubnetAvailabilityZone": az,
				"SubnetStatus":           strVal(sn.SubnetStatus),
			})
		}
		out["Subnets"] = subnets
	}
	return out
}

func shapeDBEngineVersion(in *rdstypes.DBEngineVersion) map[string]any {
	if in == nil {
		return nil
	}
	return map[string]any{
		"Engine":                     strVal(in.Engine),
		"EngineVersion":              strVal(in.EngineVersion),
		"DBEngineVersionDescription": strVal(in.DBEngineVersionDescription),
		"DBParameterGroupFamily":     strVal(in.DBParameterGroupFamily),
	}
}

func rdsIdentifier(pathID, bodyID string) string {
	if strings.TrimSpace(pathID) != "" {
		return pathID
	}
	return bodyID
}

// ---------- handlers ----------

func (s *RDSService) describeDBInstances(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsDescribeDBInstancesArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &rds.DescribeDBInstancesInput{Filters: shapeRDSFilters(in.Filters)}
	if in.DBInstanceIdentifier != "" {
		input.DBInstanceIdentifier = aws.String(in.DBInstanceIdentifier)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	if in.MaxRecords != nil {
		if *in.MaxRecords < 0 {
			return nil, fmt.Errorf("%w: maxRecords must be positive", ErrInvalidArguments)
		}
		input.MaxRecords = in.MaxRecords
	}
	out, err := s.proxy.RDS().DescribeDBInstances(ctx, input)
	if err != nil {
		return nil, err
	}
	instances := []map[string]any{}
	result := map[string]any{"DBInstances": instances}
	if out != nil {
		for i := range out.DBInstances {
			instances = append(instances, shapeDBInstance(&out.DBInstances[i]))
		}
		result["DBInstances"] = instances
		if out.Marker != nil {
			result["Marker"] = *out.Marker
		}
	}
	return result, nil
}

func (s *RDSService) createDBInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsCreateDBInstanceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	if err := requireStringField("dbInstanceIdentifier", in.DBInstanceIdentifier); err != nil {
		return nil, err
	}
	if err := requireStringField("dbInstanceClass", in.DBInstanceClass); err != nil {
		return nil, err
	}
	if err := requireStringField("engine", in.Engine); err != nil {
		return nil, err
	}
	input := &rds.CreateDBInstanceInput{
		DBInstanceIdentifier: aws.String(in.DBInstanceIdentifier),
		DBInstanceClass:      aws.String(in.DBInstanceClass),
		Engine:               aws.String(in.Engine),
	}
	if in.EngineVersion != "" {
		input.EngineVersion = aws.String(in.EngineVersion)
	}
	if in.MasterUsername != "" {
		input.MasterUsername = aws.String(in.MasterUsername)
	}
	if in.MasterUserPassword != "" {
		input.MasterUserPassword = aws.String(in.MasterUserPassword)
	}
	if in.AllocatedStorage != nil {
		input.AllocatedStorage = in.AllocatedStorage
	}
	if in.DBName != "" {
		input.DBName = aws.String(in.DBName)
	}
	if in.Port != nil {
		input.Port = in.Port
	}
	if len(in.VpcSecurityGroupIds) > 0 {
		input.VpcSecurityGroupIds = in.VpcSecurityGroupIds
	}
	if in.PubliclyAccessible != nil {
		input.PubliclyAccessible = in.PubliclyAccessible
	}
	if in.MultiAZ != nil {
		input.MultiAZ = in.MultiAZ
	}
	if in.StorageType != "" {
		input.StorageType = aws.String(in.StorageType)
	}
	if in.BackupRetentionPeriod != nil {
		input.BackupRetentionPeriod = in.BackupRetentionPeriod
	}
	if in.PreferredBackupWindow != "" {
		input.PreferredBackupWindow = aws.String(in.PreferredBackupWindow)
	}
	if in.PreferredMaintenanceWindow != "" {
		input.PreferredMaintenanceWindow = aws.String(in.PreferredMaintenanceWindow)
	}
	if in.DeletionProtection != nil {
		input.DeletionProtection = in.DeletionProtection
	}
	if in.EnableIAMDatabaseAuthentication != nil {
		input.EnableIAMDatabaseAuthentication = in.EnableIAMDatabaseAuthentication
	}
	if in.KmsKeyId != "" {
		input.KmsKeyId = aws.String(in.KmsKeyId)
	}
	if in.AvailabilityZone != "" {
		input.AvailabilityZone = aws.String(in.AvailabilityZone)
	}
	if in.DBSubnetGroupName != "" {
		input.DBSubnetGroupName = aws.String(in.DBSubnetGroupName)
	}
	if in.OptionGroupName != "" {
		input.OptionGroupName = aws.String(in.OptionGroupName)
	}
	if in.LicenseModel != "" {
		input.LicenseModel = aws.String(in.LicenseModel)
	}
	if in.StorageEncrypted != nil {
		input.StorageEncrypted = in.StorageEncrypted
	}
	if len(in.Tags) > 0 {
		for _, t := range in.Tags {
			input.Tags = append(input.Tags, rdstypes.Tag{Key: aws.String(t.Key), Value: aws.String(t.Value)})
		}
	}
	out, err := s.proxy.RDS().CreateDBInstance(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.DBInstance != nil {
		result["DBInstance"] = shapeDBInstance(out.DBInstance)
	}
	return result, nil
}

func (s *RDSService) deleteDBInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsDeleteDBInstanceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	identifier := rdsIdentifier(in.ID, in.DBInstanceIdentifier)
	if err := requireStringField("dbInstanceIdentifier", identifier); err != nil {
		return nil, err
	}
	input := &rds.DeleteDBInstanceInput{DBInstanceIdentifier: aws.String(identifier)}
	if in.SkipFinalSnapshot != nil {
		input.SkipFinalSnapshot = in.SkipFinalSnapshot
	}
	if in.FinalDBSnapshotIdentifier != "" {
		input.FinalDBSnapshotIdentifier = aws.String(in.FinalDBSnapshotIdentifier)
	}
	if in.DeleteAutomatedBackups != nil {
		input.DeleteAutomatedBackups = in.DeleteAutomatedBackups
	}
	out, err := s.proxy.RDS().DeleteDBInstance(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"DBInstance": map[string]any{"DBInstanceIdentifier": identifier, "status": "deleted"}}
	if out != nil && out.DBInstance != nil {
		result["DBInstance"] = shapeDBInstance(out.DBInstance)
	}
	return result, nil
}

func (s *RDSService) modifyDBInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsModifyDBInstanceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	identifier := rdsIdentifier(in.ID, in.DBInstanceIdentifier)
	if err := requireStringField("dbInstanceIdentifier", identifier); err != nil {
		return nil, err
	}
	input := &rds.ModifyDBInstanceInput{DBInstanceIdentifier: aws.String(identifier)}
	if in.DBInstanceClass != "" {
		input.DBInstanceClass = aws.String(in.DBInstanceClass)
	}
	if in.AllocatedStorage != nil {
		input.AllocatedStorage = in.AllocatedStorage
	}
	if in.MasterUserPassword != "" {
		input.MasterUserPassword = aws.String(in.MasterUserPassword)
	}
	if in.NewDBInstanceIdentifier != "" {
		input.NewDBInstanceIdentifier = aws.String(in.NewDBInstanceIdentifier)
	}
	if in.BackupRetentionPeriod != nil {
		input.BackupRetentionPeriod = in.BackupRetentionPeriod
	}
	if in.PreferredBackupWindow != "" {
		input.PreferredBackupWindow = aws.String(in.PreferredBackupWindow)
	}
	if in.MultiAZ != nil {
		input.MultiAZ = in.MultiAZ
	}
	if in.StorageType != "" {
		input.StorageType = aws.String(in.StorageType)
	}
	if in.PubliclyAccessible != nil {
		input.PubliclyAccessible = in.PubliclyAccessible
	}
	if in.DeletionProtection != nil {
		input.DeletionProtection = in.DeletionProtection
	}
	if len(in.VpcSecurityGroupIds) > 0 {
		input.VpcSecurityGroupIds = in.VpcSecurityGroupIds
	}
	if in.EngineVersion != "" {
		input.EngineVersion = aws.String(in.EngineVersion)
	}
	if in.ApplyImmediately != nil {
		input.ApplyImmediately = in.ApplyImmediately
	}
	if in.DBPortNumber != nil {
		input.DBPortNumber = in.DBPortNumber
	}
	out, err := s.proxy.RDS().ModifyDBInstance(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if out != nil && out.DBInstance != nil {
		result["DBInstance"] = shapeDBInstance(out.DBInstance)
	}
	return result, nil
}

func (s *RDSService) rebootDBInstance(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsRebootDBInstanceArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	identifier := rdsIdentifier(in.ID, in.DBInstanceIdentifier)
	if err := requireStringField("dbInstanceIdentifier", identifier); err != nil {
		return nil, err
	}
	input := &rds.RebootDBInstanceInput{DBInstanceIdentifier: aws.String(identifier)}
	if in.ForceFailover != nil {
		input.ForceFailover = in.ForceFailover
	}
	out, err := s.proxy.RDS().RebootDBInstance(ctx, input)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"DBInstance": map[string]any{"DBInstanceIdentifier": identifier, "status": "rebooting"}}
	if out != nil && out.DBInstance != nil {
		result["DBInstance"] = shapeDBInstance(out.DBInstance)
	}
	return result, nil
}

func (s *RDSService) describeDBSubnetGroups(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsDescribeDBSubnetGroupsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &rds.DescribeDBSubnetGroupsInput{Filters: shapeRDSFilters(in.Filters)}
	if in.DBSubnetGroupName != "" {
		input.DBSubnetGroupName = aws.String(in.DBSubnetGroupName)
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	if in.MaxRecords != nil {
		if *in.MaxRecords < 0 {
			return nil, fmt.Errorf("%w: maxRecords must be positive", ErrInvalidArguments)
		}
		input.MaxRecords = in.MaxRecords
	}
	out, err := s.proxy.RDS().DescribeDBSubnetGroups(ctx, input)
	if err != nil {
		return nil, err
	}
	groups := []map[string]any{}
	result := map[string]any{"DBSubnetGroups": groups}
	if out != nil {
		for i := range out.DBSubnetGroups {
			groups = append(groups, shapeDBSubnetGroup(&out.DBSubnetGroups[i]))
		}
		result["DBSubnetGroups"] = groups
		if out.Marker != nil {
			result["Marker"] = *out.Marker
		}
	}
	return result, nil
}

func (s *RDSService) describeDBEngineVersions(ctx context.Context, args json.RawMessage) (any, error) {
	var in rdsDescribeDBEngineVersionsArgs
	if err := DecodeArguments(args, &in); err != nil {
		return nil, err
	}
	input := &rds.DescribeDBEngineVersionsInput{Filters: shapeRDSFilters(in.Filters)}
	if in.Engine != "" {
		input.Engine = aws.String(in.Engine)
	}
	if in.EngineVersion != "" {
		input.EngineVersion = aws.String(in.EngineVersion)
	}
	if in.DBParameterGroupFamily != "" {
		input.DBParameterGroupFamily = aws.String(in.DBParameterGroupFamily)
	}
	if in.DefaultOnly != nil {
		input.DefaultOnly = in.DefaultOnly
	}
	if in.Marker != "" {
		input.Marker = aws.String(in.Marker)
	}
	if in.MaxRecords != nil {
		if *in.MaxRecords < 0 {
			return nil, fmt.Errorf("%w: maxRecords must be positive", ErrInvalidArguments)
		}
		input.MaxRecords = in.MaxRecords
	}
	if in.ListSupportedCharacterSets != nil {
		input.ListSupportedCharacterSets = in.ListSupportedCharacterSets
	}
	if in.ListSupportedTimezones != nil {
		input.ListSupportedTimezones = in.ListSupportedTimezones
	}
	if in.IncludeAll != nil {
		input.IncludeAll = in.IncludeAll
	}
	out, err := s.proxy.RDS().DescribeDBEngineVersions(ctx, input)
	if err != nil {
		return nil, err
	}
	versions := []map[string]any{}
	result := map[string]any{"EngineVersions": versions}
	if out != nil {
		for i := range out.DBEngineVersions {
			versions = append(versions, shapeDBEngineVersion(&out.DBEngineVersions[i]))
		}
		result["EngineVersions"] = versions
		if out.Marker != nil {
			result["Marker"] = *out.Marker
		}
	}
	return result, nil
}
