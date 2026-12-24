package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
)

type rdsAdapterProxy struct {
	ports.ProxyService
	rds ports.RDSPort
}

func (p *rdsAdapterProxy) RDS() ports.RDSPort { return p.rds }

func newRDSAdapterServer(t *testing.T, readOnly bool) (*Server, *mockports.RDSPort) {
	t.Helper()
	rdsPort := mockports.NewRDSPort(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterRDS(reg, &rdsAdapterProxy{rds: rdsPort}); err != nil {
		t.Fatalf("RegisterRDS() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterRDSTools(srv); err != nil {
		t.Fatalf("RegisterRDSTools() error = %v", err)
	}
	return srv, rdsPort
}

func rdsInvoke(t *testing.T, srv *Server, name string, args map[string]any) *mcplib.CallToolResult {
	t.Helper()
	return srv.Invoke(context.Background(), name, args)
}

func decodeRDSPayload(t *testing.T, res *mcplib.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", resultText(res))
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return payload
}

func rdsNestedItemSchema(t *testing.T, tool mcplib.Tool, prop string) map[string]any {
	t.Helper()
	propSchema, ok := tool.InputSchema.Properties[prop].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q schema = %T, want map", tool.Name, prop, tool.InputSchema.Properties[prop])
	}
	items, ok := propSchema["items"].(map[string]any)
	if !ok {
		t.Fatalf("%s property %q items = %T, want map", tool.Name, prop, propSchema["items"])
	}
	return items
}

func rdsAssertNestedRequired(t *testing.T, tool mcplib.Tool, prop string, want ...string) {
	t.Helper()
	items := rdsNestedItemSchema(t, tool, prop)
	req, _ := items["required"].([]string)
	reqSet := make(map[string]bool, len(req))
	for _, r := range req {
		reqSet[r] = true
	}
	for _, w := range want {
		if !reqSet[w] {
			t.Errorf("%s property %q item required = %v, want %q", tool.Name, prop, req, w)
		}
	}
	props, ok := items["properties"].(map[string]any)
	if !ok {
		t.Errorf("%s property %q item properties = %T, want map", tool.Name, prop, items["properties"])
		return
	}
	for _, w := range want {
		if _, ok := props[w]; !ok {
			t.Errorf("%s property %q item missing property %q", tool.Name, prop, w)
		}
	}
}

func TestRegisterRDSTools_Coverage(t *testing.T) {
	srv, _ := newRDSAdapterServer(t, false)

	want := []string{
		"rds_create_db_instance",
		"rds_delete_db_instance",
		"rds_describe_db_engine_versions",
		"rds_describe_db_instances",
		"rds_describe_db_subnet_groups",
		"rds_modify_db_instance",
		"rds_reboot_db_instance",
	}
	got := srv.ToolNames()
	if len(got) != len(want) {
		t.Fatalf("registered tools = %d (%v), want %d", len(got), got, len(want))
	}
	seen := make(map[string]bool, len(got))
	for _, name := range got {
		if seen[name] {
			t.Errorf("duplicate tool name %q", name)
		}
		seen[name] = true
	}
	for _, name := range want {
		if !seen[name] {
			t.Errorf("missing tool %q", name)
		}
	}

	readOnly := map[string]bool{
		"rds_describe_db_instances":       true,
		"rds_describe_db_subnet_groups":   true,
		"rds_describe_db_engine_versions": true,
		"rds_create_db_instance":          false,
		"rds_delete_db_instance":          false,
		"rds_modify_db_instance":          false,
		"rds_reboot_db_instance":          false,
	}
	destructive := map[string]bool{
		"rds_delete_db_instance": true,
	}

	byName := make(map[string]mcplib.Tool, len(got))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
		if tool.Description == "" {
			t.Errorf("tool %s missing description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("tool %s input schema type = %q, want object", tool.Name, tool.InputSchema.Type)
		}
		wantRO := readOnly[tool.Name]
		if tool.Annotations.ReadOnlyHint == nil || *tool.Annotations.ReadOnlyHint != wantRO {
			t.Errorf("tool %s ReadOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, wantRO)
		}
		wantDest := destructive[tool.Name]
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != wantDest {
			t.Errorf("tool %s DestructiveHint = %v, want %v", tool.Name, tool.Annotations.DestructiveHint, wantDest)
		}
	}

	assertRequired(t, byName["rds_create_db_instance"], "dbInstanceIdentifier", "dbInstanceClass", "engine")
	for _, name := range []string{
		"rds_describe_db_instances",
		"rds_delete_db_instance",
		"rds_modify_db_instance",
		"rds_reboot_db_instance",
		"rds_describe_db_subnet_groups",
		"rds_describe_db_engine_versions",
	} {
		if len(byName[name].InputSchema.Required) != 0 {
			t.Errorf("%s required = %v, want none", name, byName[name].InputSchema.Required)
		}
	}

	for _, p := range []string{"dbInstanceIdentifier", "filters", "marker", "maxRecords"} {
		if !hasProperty(byName["rds_describe_db_instances"], p) {
			t.Errorf("rds_describe_db_instances missing property %q", p)
		}
	}
	for _, p := range []string{"id", "dbInstanceIdentifier", "skipFinalSnapshot", "finalDbSnapshotIdentifier", "deleteAutomatedBackups"} {
		if !hasProperty(byName["rds_delete_db_instance"], p) {
			t.Errorf("rds_delete_db_instance missing property %q", p)
		}
	}
	for _, p := range []string{
		"engineVersion", "masterUsername", "masterUserPassword", "allocatedStorage",
		"dbName", "port", "vpcSecurityGroupIds", "publiclyAccessible", "multiAZ",
		"storageType", "backupRetentionPeriod", "preferredBackupWindow",
		"preferredMaintenanceWindow", "deletionProtection", "enableIamDatabaseAuthentication",
		"kmsKeyId", "availabilityZone", "dbSubnetGroupName", "optionGroupName",
		"licenseModel", "storageEncrypted", "tags",
	} {
		if !hasProperty(byName["rds_create_db_instance"], p) {
			t.Errorf("rds_create_db_instance missing property %q", p)
		}
	}

	rdsAssertNestedRequired(t, byName["rds_describe_db_instances"], "filters", "name")
	rdsAssertNestedRequired(t, byName["rds_describe_db_subnet_groups"], "filters", "name")
	rdsAssertNestedRequired(t, byName["rds_describe_db_engine_versions"], "filters", "name")
	rdsAssertNestedRequired(t, byName["rds_create_db_instance"], "tags", "key", "value")

	create := byName["rds_create_db_instance"]
	if schema, ok := create.InputSchema.Properties["publiclyAccessible"].(map[string]any); !ok || schema["type"] != "boolean" {
		t.Errorf("publiclyAccessible schema = %v, want boolean", create.InputSchema.Properties["publiclyAccessible"])
	}
	if schema, ok := create.InputSchema.Properties["allocatedStorage"].(map[string]any); !ok || schema["type"] != "number" {
		t.Errorf("allocatedStorage schema = %v, want number", create.InputSchema.Properties["allocatedStorage"])
	}
}

func TestServer_InvokeRDS(t *testing.T) {
	t.Run("describe db instances delegates filters and shapes output", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
		rdsPort.EXPECT().DescribeDBInstances(mock.Anything, mock.MatchedBy(func(in *rds.DescribeDBInstancesInput) bool {
			if aws.ToString(in.Marker) != "m-1" || aws.ToInt32(in.MaxRecords) != 10 {
				return false
			}
			if len(in.Filters) != 1 || aws.ToString(in.Filters[0].Name) != "db-instance-id" {
				return false
			}
			return len(in.Filters[0].Values) == 1 && in.Filters[0].Values[0] == "my-db"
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
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_describe_db_instances", map[string]any{
			"marker":     "m-1",
			"maxRecords": 10,
			"filters":    []any{map[string]any{"name": "db-instance-id", "values": []string{"my-db"}}},
		}))
		if payload["Marker"] != "m-2" {
			t.Errorf("Marker = %v", payload["Marker"])
		}
		instances, ok := payload["DBInstances"].([]any)
		if !ok || len(instances) != 1 {
			t.Fatalf("DBInstances = %v", payload["DBInstances"])
		}
		inst := instances[0].(map[string]any)
		if inst["DBInstanceIdentifier"] != "my-db" || inst["DBInstanceStatus"] != "available" {
			t.Errorf("instance = %v", inst)
		}
		if inst["MultiAZ"] != true {
			t.Errorf("MultiAZ = %v", inst["MultiAZ"])
		}
		if endpoint, ok := inst["Endpoint"].(map[string]any); !ok || endpoint["Address"] != "host" {
			t.Errorf("Endpoint = %v", inst["Endpoint"])
		}
		if groups, ok := inst["VpcSecurityGroups"].([]any); !ok || len(groups) != 1 {
			t.Errorf("VpcSecurityGroups = %v", inst["VpcSecurityGroups"])
		}
	})

	t.Run("create db instance delegates fields and shapes output", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
		rdsPort.EXPECT().CreateDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.CreateDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" &&
				aws.ToString(in.DBInstanceClass) == "db.t3.micro" &&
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
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_create_db_instance", map[string]any{
			"dbInstanceIdentifier": "my-db",
			"dbInstanceClass":      "db.t3.micro",
			"engine":               "postgres",
			"allocatedStorage":     20,
			"masterUsername":       "admin",
			"publiclyAccessible":   true,
			"tags":                 []any{map[string]any{"key": "env", "value": "dev"}},
		}))
		inst, ok := payload["DBInstance"].(map[string]any)
		if !ok || inst["DBInstanceIdentifier"] != "my-db" || inst["DBInstanceStatus"] != "creating" {
			t.Errorf("DBInstance = %v", payload["DBInstance"])
		}
	})

	t.Run("delete db instance accepts id alias", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
		rdsPort.EXPECT().DeleteDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.DeleteDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" && aws.ToBool(in.SkipFinalSnapshot)
		})).Return(&rds.DeleteDBInstanceOutput{}, nil)
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_delete_db_instance", map[string]any{
			"id": "my-db", "skipFinalSnapshot": true,
		}))
		inst, ok := payload["DBInstance"].(map[string]any)
		if !ok || inst["status"] != "deleted" || inst["DBInstanceIdentifier"] != "my-db" {
			t.Errorf("DBInstance = %v", payload["DBInstance"])
		}
	})

	t.Run("modify db instance delegates fields", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
		rdsPort.EXPECT().ModifyDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.ModifyDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" &&
				aws.ToString(in.DBInstanceClass) == "db.t3.small" &&
				aws.ToBool(in.ApplyImmediately)
		})).Return(&rds.ModifyDBInstanceOutput{
			DBInstance: &rdstypes.DBInstance{
				DBInstanceIdentifier: aws.String("my-db"),
				DBInstanceClass:      aws.String("db.t3.small"),
			},
		}, nil)
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_modify_db_instance", map[string]any{
			"dbInstanceIdentifier": "my-db",
			"dbInstanceClass":      "db.t3.small",
			"applyImmediately":     true,
		}))
		inst, ok := payload["DBInstance"].(map[string]any)
		if !ok || inst["DBInstanceClass"] != "db.t3.small" {
			t.Errorf("DBInstance = %v", payload["DBInstance"])
		}
	})

	t.Run("reboot db instance delegates fields", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
		rdsPort.EXPECT().RebootDBInstance(mock.Anything, mock.MatchedBy(func(in *rds.RebootDBInstanceInput) bool {
			return aws.ToString(in.DBInstanceIdentifier) == "my-db" && aws.ToBool(in.ForceFailover)
		})).Return(&rds.RebootDBInstanceOutput{}, nil)
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_reboot_db_instance", map[string]any{
			"dbInstanceIdentifier": "my-db", "forceFailover": true,
		}))
		inst, ok := payload["DBInstance"].(map[string]any)
		if !ok || inst["status"] != "rebooting" {
			t.Errorf("DBInstance = %v", payload["DBInstance"])
		}
	})

	t.Run("describe db subnet groups shapes output", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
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
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_describe_db_subnet_groups", map[string]any{
			"marker": "m-1", "maxRecords": 5, "dbSubnetGroupName": "default",
		}))
		if payload["Marker"] != "m-2" {
			t.Errorf("Marker = %v", payload["Marker"])
		}
		groups, ok := payload["DBSubnetGroups"].([]any)
		if !ok || len(groups) != 1 {
			t.Fatalf("DBSubnetGroups = %v", payload["DBSubnetGroups"])
		}
		group := groups[0].(map[string]any)
		if group["DBSubnetGroupName"] != "default" {
			t.Errorf("DBSubnetGroupName = %v", group["DBSubnetGroupName"])
		}
		subnets, ok := group["Subnets"].([]any)
		if !ok || len(subnets) != 1 {
			t.Fatalf("Subnets = %v", group["Subnets"])
		}
		if subnets[0].(map[string]any)["SubnetAvailabilityZone"] != "us-east-1a" {
			t.Errorf("SubnetAvailabilityZone = %v", subnets[0].(map[string]any)["SubnetAvailabilityZone"])
		}
	})

	t.Run("describe db engine versions shapes output", func(t *testing.T) {
		srv, rdsPort := newRDSAdapterServer(t, false)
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
		payload := decodeRDSPayload(t, rdsInvoke(t, srv, "rds_describe_db_engine_versions", map[string]any{
			"marker": "m-1", "maxRecords": 3, "engine": "postgres", "defaultOnly": true,
		}))
		if payload["Marker"] != "m-2" {
			t.Errorf("Marker = %v", payload["Marker"])
		}
		versions, ok := payload["EngineVersions"].([]any)
		if !ok || len(versions) != 1 {
			t.Fatalf("EngineVersions = %v", payload["EngineVersions"])
		}
		version := versions[0].(map[string]any)
		if version["Engine"] != "postgres" || version["EngineVersion"] != "16.1" {
			t.Errorf("version = %v", version)
		}
	})
}

func TestServer_InvokeRDSValidation(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{
			name: "create requires dbInstanceIdentifier",
			tool: "rds_create_db_instance",
			args: map[string]any{},
			want: `tool "rds_create_db_instance": invalid arguments: dbInstanceIdentifier is required`,
		},
		{
			name: "create requires dbInstanceClass",
			tool: "rds_create_db_instance",
			args: map[string]any{"dbInstanceIdentifier": "my-db"},
			want: `tool "rds_create_db_instance": invalid arguments: dbInstanceClass is required`,
		},
		{
			name: "create requires engine",
			tool: "rds_create_db_instance",
			args: map[string]any{"dbInstanceIdentifier": "my-db", "dbInstanceClass": "db.t3.micro"},
			want: `tool "rds_create_db_instance": invalid arguments: engine is required`,
		},
		{
			name: "delete requires identifier",
			tool: "rds_delete_db_instance",
			args: map[string]any{},
			want: `tool "rds_delete_db_instance": invalid arguments: dbInstanceIdentifier is required`,
		},
		{
			name: "modify requires identifier",
			tool: "rds_modify_db_instance",
			args: map[string]any{},
			want: `tool "rds_modify_db_instance": invalid arguments: dbInstanceIdentifier is required`,
		},
		{
			name: "reboot requires identifier",
			tool: "rds_reboot_db_instance",
			args: map[string]any{},
			want: `tool "rds_reboot_db_instance": invalid arguments: dbInstanceIdentifier is required`,
		},
		{
			name: "describe instances rejects negative maxRecords",
			tool: "rds_describe_db_instances",
			args: map[string]any{"maxRecords": -1},
			want: `tool "rds_describe_db_instances": invalid arguments: maxRecords must be positive`,
		},
		{
			name: "describe subnet groups rejects negative maxRecords",
			tool: "rds_describe_db_subnet_groups",
			args: map[string]any{"maxRecords": -2},
			want: `tool "rds_describe_db_subnet_groups": invalid arguments: maxRecords must be positive`,
		},
		{
			name: "describe engine versions rejects negative maxRecords",
			tool: "rds_describe_db_engine_versions",
			args: map[string]any{"maxRecords": -3},
			want: `tool "rds_describe_db_engine_versions": invalid arguments: maxRecords must be positive`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := newRDSAdapterServer(t, false)
			res := rdsInvoke(t, srv, tc.tool, tc.args)
			if !res.IsError {
				t.Fatal("expected tool error")
			}
			if got := resultText(res); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServer_InvokeRDSReadOnly(t *testing.T) {
	srv, rdsPort := newRDSAdapterServer(t, true)

	for _, name := range []string{
		"rds_create_db_instance",
		"rds_delete_db_instance",
		"rds_modify_db_instance",
		"rds_reboot_db_instance",
	} {
		res := rdsInvoke(t, srv, name, map[string]any{"dbInstanceIdentifier": "my-db"})
		if !res.IsError {
			t.Fatalf("%s expected read-only error", name)
		}
		want := `tool "` + name + `": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
		if got := resultText(res); got != want {
			t.Errorf("%s error text = %q, want %q", name, got, want)
		}
	}

	rdsPort.EXPECT().DescribeDBInstances(mock.Anything, mock.Anything).Return(&rds.DescribeDBInstancesOutput{}, nil)
	if res := rdsInvoke(t, srv, "rds_describe_db_instances", map[string]any{}); res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}
