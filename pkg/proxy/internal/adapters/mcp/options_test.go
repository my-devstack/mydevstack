package mcp

import (
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
)

func assertOptShape(t *testing.T, opt mcplib.ToolOption, name string, required bool) {
	t.Helper()
	tool := buildTool(mcpservice.ToolSpec{Name: "test_tool", Description: "desc"}, []mcplib.ToolOption{opt})
	if !hasProperty(tool, name) {
		t.Fatalf("option %q did not add property", name)
	}
	if required {
		assertRequired(t, tool, name)
	} else {
		for _, r := range tool.InputSchema.Required {
			if r == name {
				t.Fatalf("option %q unexpectedly required", name)
			}
		}
	}
}

func TestOptionHelpers_RequiredAndOptional(t *testing.T) {
	assertOptShape(t, mcpBoolOpt("mb", "bool", true), "mb", true)
	assertOptShape(t, mcpBoolOpt("mb", "bool", false), "mb", false)
	assertOptShape(t, mcpStringMapOpt("ms", "map", true), "ms", true)
	assertOptShape(t, mcpMapOpt("mm", "map", true, nil), "mm", true)
	assertOptShape(t, mcpMapOpt("mm", "map", false, map[string]any{"type": "string"}), "mm", false)
	assertOptShape(t, mcpObjectOpt("mo", "obj", true, map[string]any{"x": map[string]any{"type": "string"}}), "mo", true)
	assertOptShape(t, mcpObjectOpt("mo", "obj", false, nil), "mo", false)
	assertOptShape(t, mcpStringArrayOpt("ma", "arr", true), "ma", true)

	assertOptShape(t, ddbBoolOpt("db", "bool", true), "db", true)
	assertOptShape(t, ddbBoolOpt("db", "bool", false), "db", false)
	assertOptShape(t, ddbObjectOpt("do", "obj", true, map[string]any{"a": map[string]any{"type": "string"}}, []string{"a"}), "do", true)
	assertOptShape(t, ddbObjectOpt("do", "obj", false, nil, nil), "do", false)
	assertOptShape(t, ddbObjectOpt("do", "obj", true, nil, []string{"do"}), "do", true)
	assertOptShape(t, ddbMapOpt("dm", "map", true, nil), "dm", true)
	assertOptShape(t, ddbMapOpt("dm", "map", false, map[string]any{"type": "string"}), "dm", false)

	assertOptShape(t, mskObjectOpt("mo2", "obj", true), "mo2", true)
	assertOptShape(t, mskObjectOpt("mo2", "obj", false), "mo2", false)
	assertOptShape(t, mskMapOpt("mm2", "map", true, nil), "mm2", true)
	assertOptShape(t, mskMapOpt("mm2", "map", false, map[string]any{"type": "string"}), "mm2", false)

	assertOptShape(t, apigwBoolOpt("ab", "bool", true), "ab", true)
	assertOptShape(t, apigwBoolOpt("ab", "bool", false), "ab", false)
	assertOptShape(t, apigwMapOpt("am", "map", true, nil), "am", true)
	assertOptShape(t, apigwMapOpt("am", "map", false, map[string]any{"type": "string"}), "am", false)

	assertOptShape(t, snsBoolOpt("sb", "bool", true), "sb", true)
	assertOptShape(t, snsBoolOpt("sb", "bool", false), "sb", false)
	assertOptShape(t, snsStringMapOpt("sm", "map", true), "sm", true)
	assertOptShape(t, snsMapOpt("sm2", "map", true, nil), "sm2", true)
	assertOptShape(t, snsMapOpt("sm2", "map", false, map[string]any{"type": "string"}), "sm2", false)

	assertOptShape(t, ecsBoolOpt("eb", "bool", true), "eb", true)
	assertOptShape(t, ecsBoolOpt("eb", "bool", false), "eb", false)
	assertOptShape(t, ecsObjectOpt("eo", "obj", true), "eo", true)
	assertOptShape(t, ecsObjectOpt("eo", "obj", false), "eo", false)

	assertOptShape(t, ssmBoolOpt("ssmb", "bool", true), "ssmb", true)
	assertOptShape(t, ssmBoolOpt("ssmb", "bool", false), "ssmb", false)
	assertOptShape(t, cfBoolOpt("cfb", "bool", true), "cfb", true)
	assertOptShape(t, cfBoolOpt("cfb", "bool", false), "cfb", false)
	assertOptShape(t, rdsBoolOpt("rdsb", "bool", true), "rdsb", true)
	assertOptShape(t, rdsBoolOpt("rdsb", "bool", false), "rdsb", false)

	assertOptShape(t, stringOpt("so", "str", true), "so", true)
	assertOptShape(t, stringOpt("so", "str", false), "so", false)
	assertOptShape(t, numberOpt("no", "num", true), "no", true)
	assertOptShape(t, numberOpt("no", "num", false), "no", false)
	assertOptShape(t, arrayOpt("ao", "arr", true, map[string]any{"type": "string"}), "ao", true)
	assertOptShape(t, arrayOpt("ao", "arr", false, map[string]any{"type": "string"}), "ao", false)
	assertOptShape(t, configurationOpt("config"), "configuration", true)
}

func TestOptionGroupHelpers(t *testing.T) {
	tool := buildTool(mcpservice.ToolSpec{Name: "test_tool", Description: "desc"}, presignOptions())
	assertRequired(t, tool, "bucket", "key")
	if !hasProperty(tool, "expiresSeconds") {
		t.Error("presignOptions missing expiresSeconds")
	}
	iamTool := buildTool(mcpservice.ToolSpec{Name: "test_tool"}, iamPaginationOptions())
	if !hasProperty(iamTool, "maxItems") || !hasProperty(iamTool, "marker") {
		t.Error("iamPaginationOptions missing properties")
	}
	iamPathTool := buildTool(mcpservice.ToolSpec{Name: "test_tool"}, iamPathPaginationOptions())
	if !hasProperty(iamPathTool, "pathPrefix") {
		t.Error("iamPathPaginationOptions missing pathPrefix")
	}
	ddbTool := buildTool(mcpservice.ToolSpec{Name: "test_tool"}, ddbDeleteItemOptions())
	if !hasProperty(ddbTool, "key") {
		t.Error("ddbDeleteItemOptions missing key")
	}
	cwTool := buildTool(mcpservice.ToolSpec{Name: "test_tool"}, cwGetMetricDataOptions())
	if !hasProperty(cwTool, "metricDataQueries") {
		t.Error("cwGetMetricDataOptions missing metricDataQueries")
	}
	cfTool := buildTool(mcpservice.ToolSpec{Name: "test_tool"}, cfDistributionBodyOptions(true))
	assertRequired(t, cfTool, "distributionId")
	cfTool = buildTool(mcpservice.ToolSpec{Name: "test_tool"}, cfDistributionBodyOptions(false))
	for _, r := range cfTool.InputSchema.Required {
		if r == "distributionId" {
			t.Error("cfDistributionBodyOptions(false) unexpectedly required distributionId")
		}
	}
	vpcTool := buildTool(mcpservice.ToolSpec{Name: "test_tool"}, []mcplib.ToolOption{
		arrayOpt("filters", "filters", false, vpcFilterSchema()),
	})
	if !hasProperty(vpcTool, "filters") {
		t.Error("vpcFilterSchema option missing filters")
	}
	_ = ec2FilterSchema()
	_ = cwDimensionSchema()
	_ = cfOriginSchema()
	spec := mcpservice.ToolSpec{Name: "test_tool", Description: "desc", ReadOnly: true, Destructive: true}
	built := buildTool(spec, nil)
	if built.Annotations.ReadOnlyHint == nil || !*built.Annotations.ReadOnlyHint {
		t.Error("buildTool did not apply read-only annotation")
	}
	if built.Annotations.DestructiveHint == nil || !*built.Annotations.DestructiveHint {
		t.Error("buildTool did not apply destructive annotation")
	}
}
