package mcp

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type rdsTestProxy struct {
	ports.ProxyService
	rds ports.RDSPort
}

func (p *rdsTestProxy) RDS() ports.RDSPort { return p.rds }

func newRDSTestRegistry(t *testing.T, readOnly bool) (*Registry, *mockports.RDSPort) {
	t.Helper()
	rdsPort := mockports.NewRDSPort(t)
	reg := NewRegistry(readOnly)
	require.NoError(t, RegisterRDS(reg, &rdsTestProxy{rds: rdsPort}))
	return reg, rdsPort
}

func TestRDS_Registration(t *testing.T) {
	reg, _ := newRDSTestRegistry(t, false)
	tools := reg.Tools()
	require.Len(t, tools, 7)
	got := make(map[string]ToolSpec, len(tools))
	for _, tool := range tools {
		got[tool.Name] = tool
	}
	for _, name := range []string{
		"rds_describe_db_instances",
		"rds_create_db_instance",
		"rds_delete_db_instance",
		"rds_modify_db_instance",
		"rds_reboot_db_instance",
		"rds_describe_db_subnet_groups",
		"rds_describe_db_engine_versions",
	} {
		_, ok := got[name]
		require.True(t, ok, "missing tool %q", name)
	}
	require.True(t, got["rds_describe_db_instances"].ReadOnly)
	require.True(t, got["rds_describe_db_subnet_groups"].ReadOnly)
	require.True(t, got["rds_describe_db_engine_versions"].ReadOnly)
	require.True(t, got["rds_delete_db_instance"].Destructive)
}

func TestRDS_ReadTools(t *testing.T) {
	t.Run("describe db instances pagination filters and shaping", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		rdsPort.EXPECT().DescribeDBInstances(mock.Anything, mock.MatchedBy(func(in *rds.DescribeDBInstancesInput) bool {
			if aws.ToString(in.Marker) != "m-1" || aws.ToInt32(in.MaxRecords) != 10 {
				return false
			}
			if len(in.Filters) != 1 || aws.ToString(in.Filters[0].Name) != "db-instance-id" {
				return false
			}
			return in.Filters[0].Values[0] == "my-db"
		})).Return(&rds.DescribeDBInstancesOutput{
			DBInstances: []rdstypes.DBInstance{{
				DBInstanceIdentifier: aws.String("my-db"),
				DBInstanceStatus:     aws.String("available"),
				Engine:               aws.String("postgres"),
				DBInstanceClass:      aws.String("db.t3.micro"),
				AllocatedStorage:     aws.Int32(20),
				MultiAZ:              aws.Bool(true),
				Endpoint:             &rdstypes.Endpoint{Address: aws.String("host"), Port: aws.Int32(5432)},
				VpcSecurityGroups:    []rdstypes.VpcSecurityGroupMembership{{VpcSecurityGroupId: aws.String("sg-1"), Status: aws.String("active")}},
			}},
			Marker: aws.String("m-2"),
		}, nil)

		result, err := callTool(t, reg, "rds_describe_db_instances",
			`{"marker":"m-1","maxRecords":10,"filters":[{"name":"db-instance-id","values":["my-db"]}]}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "m-2", m["Marker"])
		instances := m["DBInstances"].([]any)
		require.Len(t, instances, 1)
		inst := instances[0].(map[string]any)
		require.Equal(t, "my-db", inst["DBInstanceIdentifier"])
		require.Equal(t, "available", inst["DBInstanceStatus"])
		require.True(t, inst["MultiAZ"].(bool))
		require.Equal(t, "host", inst["Endpoint"].(map[string]any)["Address"])
		require.Len(t, inst["VpcSecurityGroups"].([]any), 1)
	})

	t.Run("describe db instances rejects negative maxRecords", func(t *testing.T) {
		reg, _ := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_describe_db_instances", `{"maxRecords":-1}`)
		require.Error(t, err)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindInvalidArguments, toolErr.Kind)
		require.Contains(t, ErrorText(err), "maxRecords must be positive")
	})

	t.Run("describe db subnet groups pagination and shaping", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		rdsPort.EXPECT().DescribeDBSubnetGroups(mock.Anything, mock.MatchedBy(func(in *rds.DescribeDBSubnetGroupsInput) bool {
			return aws.ToString(in.Marker) == "m-1" && aws.ToInt32(in.MaxRecords) == 5 &&
				aws.ToString(in.DBSubnetGroupName) == "default"
		})).Return(&rds.DescribeDBSubnetGroupsOutput{
			DBSubnetGroups: []rdstypes.DBSubnetGroup{{
				DBSubnetGroupName:        aws.String("default"),
				DBSubnetGroupDescription: aws.String("desc"),
				VpcId:                    aws.String("vpc-1"),
				Subnets: []rdstypes.Subnet{{
					SubnetIdentifier:       aws.String("subnet-1"),
					SubnetAvailabilityZone: &rdstypes.AvailabilityZone{Name: aws.String("us-east-1a")},
				}},
			}},
			Marker: aws.String("m-2"),
		}, nil)

		result, err := callTool(t, reg, "rds_describe_db_subnet_groups",
			`{"marker":"m-1","maxRecords":5,"dbSubnetGroupName":"default"}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "m-2", m["Marker"])
		groups := m["DBSubnetGroups"].([]any)
		require.Len(t, groups, 1)
		g := groups[0].(map[string]any)
		require.Equal(t, "default", g["DBSubnetGroupName"])
		subnets := g["Subnets"].([]any)
		require.Len(t, subnets, 1)
		require.Equal(t, "us-east-1a", subnets[0].(map[string]any)["SubnetAvailabilityZone"])
	})

	t.Run("describe db subnet groups rejects negative maxRecords", func(t *testing.T) {
		reg, _ := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_describe_db_subnet_groups", `{"maxRecords":-2}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "maxRecords must be positive")
	})

	t.Run("describe db engine versions pagination and shaping", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		rdsPort.EXPECT().DescribeDBEngineVersions(mock.Anything, mock.MatchedBy(func(in *rds.DescribeDBEngineVersionsInput) bool {
			return aws.ToString(in.Marker) == "m-1" && aws.ToInt32(in.MaxRecords) == 3 &&
				aws.ToString(in.Engine) == "postgres" && aws.ToBool(in.DefaultOnly)
		})).Return(&rds.DescribeDBEngineVersionsOutput{
			DBEngineVersions: []rdstypes.DBEngineVersion{{
				Engine:                     aws.String("postgres"),
				EngineVersion:              aws.String("16.1"),
				DBParameterGroupFamily:     aws.String("postgres16"),
				DBEngineVersionDescription: aws.String("PostgreSQL 16.1"),
			}},
			Marker: aws.String("m-2"),
		}, nil)

		result, err := callTool(t, reg, "rds_describe_db_engine_versions",
			`{"marker":"m-1","maxRecords":3,"engine":"postgres","defaultOnly":true}`)
		require.NoError(t, err)
		m := asJSONMap(t, result)
		require.Equal(t, "m-2", m["Marker"])
		versions := m["EngineVersions"].([]any)
		require.Len(t, versions, 1)
		v := versions[0].(map[string]any)
		require.Equal(t, "postgres", v["Engine"])
		require.Equal(t, "16.1", v["EngineVersion"])
	})

	t.Run("describe db engine versions rejects negative maxRecords", func(t *testing.T) {
		reg, _ := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_describe_db_engine_versions", `{"maxRecords":-3}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "maxRecords must be positive")
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		rdsPort.EXPECT().DescribeDBInstances(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "DBInstanceNotFound", message: "missing"})
		_, err := callTool(t, reg, "rds_describe_db_instances", `{}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "DBInstanceNotFound")
	})
}

func TestRDS_WriteTools(t *testing.T) {
	t.Run("create db instance validation", func(t *testing.T) {
		reg, _ := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_create_db_instance", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "dbInstanceIdentifier is required")

		_, err = callTool(t, reg, "rds_create_db_instance", `{"dbInstanceIdentifier":"my-db"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "dbInstanceClass is required")

		_, err = callTool(t, reg, "rds_create_db_instance", `{"dbInstanceIdentifier":"my-db","dbInstanceClass":"db.t3.micro"}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "engine is required")
	})

	t.Run("create db instance passes fields and shapes output", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		rdsPort.EXPECT().CreateDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.CreateDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" &&
				aws.ToString(in.Engine) == "postgres" &&
				aws.ToInt32(in.AllocatedStorage) == 20 &&
				aws.ToString(in.MasterUsername) == "admin" &&
				aws.ToBool(in.PubliclyAccessible) &&
				len(in.Tags) == 1 && aws.ToString(in.Tags[0].Key) == "env"
		})).Return(&rds.CreateDBInstanceOutput{
			DBInstance: &rdstypes.DBInstance{
				DBInstanceIdentifier: aws.String("my-db"),
				DBInstanceStatus:     aws.String("creating"),
			},
		}, nil)

		result, err := callTool(t, reg, "rds_create_db_instance",
			`{"dbInstanceIdentifier":"my-db","dbInstanceClass":"db.t3.micro","engine":"postgres","allocatedStorage":20,"masterUsername":"admin","publiclyAccessible":true,"tags":[{"key":"env","value":"dev"}]}`)
		require.NoError(t, err)
		inst := asJSONMap(t, result)["DBInstance"].(map[string]any)
		require.Equal(t, "my-db", inst["DBInstanceIdentifier"])
		require.Equal(t, "creating", inst["DBInstanceStatus"])
	})

	t.Run("delete db instance validates identifier and accepts id alias", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_delete_db_instance", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "dbInstanceIdentifier is required")

		rdsPort.EXPECT().DeleteDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.DeleteDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" && aws.ToBool(in.SkipFinalSnapshot)
		})).Return(&rds.DeleteDBInstanceOutput{}, nil)
		result, err := callTool(t, reg, "rds_delete_db_instance", `{"id":"my-db","skipFinalSnapshot":true}`)
		require.NoError(t, err)
		inst := asJSONMap(t, result)["DBInstance"].(map[string]any)
		require.Equal(t, "deleted", inst["status"])
	})

	t.Run("modify db instance validates identifier and passes fields", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_modify_db_instance", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "dbInstanceIdentifier is required")

		rdsPort.EXPECT().ModifyDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.ModifyDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" &&
				aws.ToString(in.DBInstanceClass) == "db.t3.small" &&
				aws.ToBool(in.ApplyImmediately)
		})).Return(&rds.ModifyDBInstanceOutput{
			DBInstance: &rdstypes.DBInstance{DBInstanceIdentifier: aws.String("my-db"), DBInstanceClass: aws.String("db.t3.small")},
		}, nil)
		result, err := callTool(t, reg, "rds_modify_db_instance",
			`{"dbInstanceIdentifier":"my-db","dbInstanceClass":"db.t3.small","applyImmediately":true}`)
		require.NoError(t, err)
		inst := asJSONMap(t, result)["DBInstance"].(map[string]any)
		require.Equal(t, "db.t3.small", inst["DBInstanceClass"])
	})

	t.Run("reboot db instance validates identifier and succeeds", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		_, err := callTool(t, reg, "rds_reboot_db_instance", `{}`)
		require.Error(t, err)
		require.Contains(t, ErrorText(err), "dbInstanceIdentifier is required")

		rdsPort.EXPECT().RebootDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.RebootDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" && aws.ToBool(in.ForceFailover)
		})).Return(&rds.RebootDBInstanceOutput{}, nil)
		result, err := callTool(t, reg, "rds_reboot_db_instance", `{"dbInstanceIdentifier":"my-db","forceFailover":true}`)
		require.NoError(t, err)
		inst := asJSONMap(t, result)["DBInstance"].(map[string]any)
		require.Equal(t, "rebooting", inst["status"])
	})

	t.Run("upstream error mapped", func(t *testing.T) {
		reg, rdsPort := newRDSTestRegistry(t, false)
		rdsPort.EXPECT().CreateDBInstance(mock.Anything, mock.Anything).Return(nil, fakeAPIError{code: "InvalidParameterValue", message: "bad class"})
		_, err := callTool(t, reg, "rds_create_db_instance",
			`{"dbInstanceIdentifier":"my-db","dbInstanceClass":"db.t3.micro","engine":"postgres"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr)
		require.Equal(t, KindUpstream, toolErr.Kind)
		require.Contains(t, ErrorText(err), "InvalidParameterValue")
	})
}

func TestRDS_ReadOnlyMode(t *testing.T) {
	reg, rdsPort := newRDSTestRegistry(t, true)
	for _, name := range []string{"rds_create_db_instance", "rds_delete_db_instance", "rds_modify_db_instance", "rds_reboot_db_instance"} {
		_, err := callTool(t, reg, name, `{"dbInstanceIdentifier":"my-db"}`)
		var toolErr *ToolError
		require.ErrorAs(t, err, &toolErr, "tool %s", name)
		require.Equal(t, KindReadOnly, toolErr.Kind, "tool %s", name)
	}

	rdsPort.EXPECT().DescribeDBInstances(mock.Anything, mock.Anything).Return(&rds.DescribeDBInstancesOutput{}, nil)
	_, err := callTool(t, reg, "rds_describe_db_instances", `{}`)
	require.NoError(t, err)
}
