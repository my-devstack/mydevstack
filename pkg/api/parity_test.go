package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestOpenAPIRouterParity enforces bidirectional parity between the BE chi
// router route snapshot (pkg/proxy/internal/application/testdata/route_snapshot.txt,
// asserted equal to BuildRouter output by TestBuildRouterSnapshot) and
// pkg/api/openapi.yaml.
//
// Every router route must map to a spec operation and vice versa:
//   - method lowercase
//   - canonical path shape ("{}" placeholders, no trailing slash)
//   - path parameter names must match (multiset)
//
// Pre-existing mismatches are recorded in parity_allowlist.yaml. Each entry
// must match a real mismatch (stale entries fail) and must not be expired.
func TestOpenAPIRouterParity(t *testing.T) {
	doc := loadParitySpec(t)
	routes := routerRoutes(t)
	specs := specRoutes(t, doc)

	mismatches, duplicates := diffParity(routes, specs)
	allowlist := loadParityAllowlist(t)

	unallowed, errs := validateAllowlist(allowlist.Entries, mismatches, duplicates, time.Now)

	// Baseline summary is always printed so CI logs show what is allowlisted.
	bySide := map[string]int{}
	for _, m := range mismatches {
		bySide[m.Side]++
	}
	t.Logf("spec-parity baseline: allowlist=%d entries; observed mismatches=%d (route-only=%d spec-only=%d param-name-mismatch=%d); unallowlisted=%d",
		len(allowlist.Entries), len(mismatches),
		bySide[sideRouteOnly], bySide[sideSpecOnly], bySide[sideParamNames], len(unallowed))

	for _, e := range errs {
		t.Errorf("allowlist/duplicate error: %s", e)
	}
	if len(unallowed) > 0 {
		var b strings.Builder
		for _, m := range unallowed {
			fmt.Fprintf(&b, "\n  - %s %s [%s]: %s", strings.ToUpper(m.Method), m.Path, m.Side, m.Detail)
		}
		t.Errorf("%d unallowlisted router/spec mismatches:%s", len(unallowed), b.String())
	}
}
