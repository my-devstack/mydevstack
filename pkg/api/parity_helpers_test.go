package api

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// Canonical route shape
// ---------------------------------------------------------------------------

// canonicalRoute is one HTTP operation extracted from either the chi router or
// the OpenAPI spec.
type canonicalRoute struct {
	Method     string   // lowercase
	Path       string   // canonical path shape, path params replaced by "{}"
	ParamNames []string // sorted path param names ([] for no params; "" for bare "*")
	RawPath    string   // original pattern, for diagnostics
}

var (
	wholeParamRe   = regexp.MustCompile(`^\{([^{}:]*)(?::.*)?\}$`)
	partialParamRe = regexp.MustCompile(`\{([^{}:]*)(?::[^{}]*)?\}`)
	httpMethods    = map[string]bool{
		"get": true, "put": true, "post": true, "delete": true,
		"options": true, "head": true, "patch": true, "trace": true,
	}
)

// canonicalizePath normalizes a router pattern or spec path template:
//   - strips query/fragment
//   - trims trailing slash (except root "/")
//   - collapses {name}, {name:*}, {name:regex} and bare "*" segments to "{}"
//   - returns sorted path parameter names (bare "*" contributes "")
//
// Parameter names remain visible so a name mismatch can be reported instead of
// silently normalized away.
func canonicalizePath(raw string) (string, []string) {
	p := raw
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	for len(p) > 1 && strings.HasSuffix(p, "/") {
		p = strings.TrimRight(p, "/")
	}
	if p == "" {
		p = "/"
	}

	segs := strings.Split(p, "/")
	var names []string
	for i := 1; i < len(segs); i++ {
		seg := segs[i]
		if seg == "*" {
			segs[i] = "{}"
			names = append(names, "")
			continue
		}
		if m := wholeParamRe.FindStringSubmatch(seg); m != nil {
			segs[i] = "{}"
			names = append(names, m[1])
			continue
		}
		if strings.ContainsAny(seg, "{}") {
			seg = partialParamRe.ReplaceAllStringFunc(seg, func(s string) string {
				m := partialParamRe.FindStringSubmatch(s)
				if len(m) > 1 {
					names = append(names, m[1])
				} else {
					names = append(names, "")
				}
				return "{}"
			})
			segs[i] = seg
		}
	}
	sort.Strings(names)
	return strings.Join(segs, "/"), names
}

// ---------------------------------------------------------------------------
// Router extraction (from checked-in route snapshot)
// ---------------------------------------------------------------------------

// routeSnapshotPath returns the checked-in route snapshot produced by
// pkg/proxy/internal/application/TestBuildRouterSnapshot. The snapshot is the
// durable bridge between the generated chi router and this contract package,
// so pkg/api does not import backend application/config packages.
func routeSnapshotPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file location")
	}
	return filepath.Join(filepath.Dir(file), "..", "proxy", "internal", "application", "testdata", "route_snapshot.txt")
}

// routerRoutes extracts every registered method+route from the checked-in
// route snapshot. Each non-empty line is "METHOD rawpath" (uppercase method).
func routerRoutes(t *testing.T) []canonicalRoute {
	t.Helper()
	b, err := os.ReadFile(routeSnapshotPath(t))
	if err != nil {
		t.Fatalf("read route snapshot: %v", err)
	}
	var out []canonicalRoute
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		method, rawPath, ok := strings.Cut(line, " ")
		if !ok || method == "" || rawPath == "" {
			t.Fatalf("route snapshot line %d malformed (want \"METHOD rawpath\"): %q", i+1, line)
		}
		canon, names := canonicalizePath(rawPath)
		out = append(out, canonicalRoute{
			Method:     strings.ToLower(method),
			Path:       canon,
			ParamNames: names,
			RawPath:    rawPath,
		})
	}
	if len(out) == 0 {
		t.Fatal("route snapshot has no routes")
	}
	return out
}

// ---------------------------------------------------------------------------
// Spec extraction
// ---------------------------------------------------------------------------

type paritySpecTag struct {
	Name string `yaml:"name"`
}

type paritySpecMediaType struct {
	Schema yaml.Node `yaml:"schema"`
}

type paritySpecResponse struct {
	Description string                            `yaml:"description"`
	Content     map[string]paritySpecMediaType    `yaml:"content"`
}

type paritySpecOp struct {
	OperationID string                        `yaml:"operationId"`
	Tags        []string                      `yaml:"tags"`
	Summary     string                        `yaml:"summary"`
	Deprecated  bool                          `yaml:"deprecated"`
	Parameters  []specParam                   `yaml:"parameters"`
	Responses   map[string]paritySpecResponse `yaml:"responses"`
}

type timeNow func() time.Time

func timeParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

type paritySpecDoc struct {
	Paths map[string]map[string]yaml.Node `yaml:"paths"`
	Tags  []paritySpecTag                 `yaml:"tags"`
}

func apiDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file location")
	}
	return filepath.Dir(file)
}

func loadParitySpec(t *testing.T) paritySpecDoc {
	t.Helper()
	p := filepath.Join(apiDir(t), "openapi.yaml")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	var doc paritySpecDoc
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatalf("parse openapi.yaml: %v", err)
	}
	if len(doc.Paths) == 0 {
		t.Fatal("openapi.yaml has no paths")
	}
	return doc
}

// specOperations decodes every HTTP-method operation in the spec.
func specOperations(t *testing.T, doc paritySpecDoc) map[string]map[string]paritySpecOp {
	t.Helper()
	out := make(map[string]map[string]paritySpecOp, len(doc.Paths))
	for path, item := range doc.Paths {
		ops := map[string]paritySpecOp{}
		for key, node := range item {
			lk := strings.ToLower(key)
			if !httpMethods[lk] {
				continue
			}
			var op paritySpecOp
			if err := node.Decode(&op); err != nil {
				t.Fatalf("decode %s %s: %v", key, path, err)
			}
			ops[lk] = op
		}
		out[path] = ops
	}
	return out
}

// specRoutes extracts canonical operations from the spec.
func specRoutes(t *testing.T, doc paritySpecDoc) []canonicalRoute {
	t.Helper()
	opsByPath := specOperations(t, doc)
	var out []canonicalRoute
	for path, ops := range opsByPath {
		canon, names := canonicalizePath(path)
		for method := range ops {
			out = append(out, canonicalRoute{
				Method:     method,
				Path:       canon,
				ParamNames: append([]string(nil), names...),
				RawPath:    path,
			})
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Diff
// ---------------------------------------------------------------------------

const (
	sideRouteOnly  = "route-only"
	sideSpecOnly   = "spec-only"
	sideParamNames = "param-name-mismatch"
)

type parityMismatch struct {
	Method string
	Path   string // canonical
	Side   string
	Detail string
}

func routeKey(method, path string) string {
	return strings.ToLower(method) + " " + path
}

func namesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// diffParity computes route-only, spec-only and path-param-name mismatches.
// Duplicate keys on either side are returned as errors too.
func diffParity(routes, specs []canonicalRoute) (mismatches []parityMismatch, duplicates []string) {
	routeByKey := map[string]canonicalRoute{}
	for _, r := range routes {
		k := routeKey(r.Method, r.Path)
		if _, dup := routeByKey[k]; dup {
			duplicates = append(duplicates, "router duplicate: "+k)
			continue
		}
		routeByKey[k] = r
	}
	specByKey := map[string]canonicalRoute{}
	for _, s := range specs {
		k := routeKey(s.Method, s.Path)
		if _, dup := specByKey[k]; dup {
			duplicates = append(duplicates, "spec duplicate: "+k)
			continue
		}
		specByKey[k] = s
	}

	for k, r := range routeByKey {
		s, ok := specByKey[k]
		if !ok {
			mismatches = append(mismatches, parityMismatch{
				Method: r.Method, Path: r.Path, Side: sideRouteOnly,
				Detail: "router route not in spec: " + r.RawPath,
			})
			continue
		}
		if !namesEqual(r.ParamNames, s.ParamNames) {
			mismatches = append(mismatches, parityMismatch{
				Method: r.Method, Path: r.Path, Side: sideParamNames,
				Detail: "router params " + formatNames(r.ParamNames) + " vs spec params " + formatNames(s.ParamNames),
			})
		}
	}
	for k, s := range specByKey {
		if _, ok := routeByKey[k]; !ok {
			mismatches = append(mismatches, parityMismatch{
				Method: s.Method, Path: s.Path, Side: sideSpecOnly,
				Detail: "spec operation not in router: " + s.RawPath,
			})
		}
	}

	sort.Slice(mismatches, func(i, j int) bool {
		if mismatches[i].Method != mismatches[j].Method {
			return mismatches[i].Method < mismatches[j].Method
		}
		if mismatches[i].Path != mismatches[j].Path {
			return mismatches[i].Path < mismatches[j].Path
		}
		return mismatches[i].Side < mismatches[j].Side
	})
	sort.Strings(duplicates)
	return mismatches, duplicates
}

func formatNames(names []string) string {
	if len(names) == 0 {
		return "[]"
	}
	out := make([]string, len(names))
	for i, n := range names {
		if n == "" {
			out[i] = "\"\"(wildcard)"
		} else {
			out[i] = n
		}
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// ---------------------------------------------------------------------------
// Allowlist
// ---------------------------------------------------------------------------

type parityAllowEntry struct {
	Method  string `yaml:"method"`
	Path    string `yaml:"path"`
	Side    string `yaml:"side"`
	Reason  string `yaml:"reason"`
	Issue   string `yaml:"issue"`
	Expires string `yaml:"expires"`
}

type parityAllowlist struct {
	Entries []parityAllowEntry `yaml:"entries"`
}

func loadParityAllowlist(t *testing.T) parityAllowlist {
	t.Helper()
	p := filepath.Join(apiDir(t), "parity_allowlist.yaml")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read parity_allowlist.yaml: %v", err)
	}
	var al parityAllowlist
	if err := yaml.Unmarshal(b, &al); err != nil {
		t.Fatalf("parse parity_allowlist.yaml: %v", err)
	}
	return al
}

// validateAllowlist checks allowlist entries against observed mismatches.
// Returns the mismatches that are NOT allowlisted, plus validation errors
// (stale entries, expired entries, malformed entries, duplicates).
func validateAllowlist(
	entries []parityAllowEntry,
	mismatches []parityMismatch,
	duplicates []string,
	now timeNow,
) (unallowed []parityMismatch, errs []string) {
	byKey := map[string]parityMismatch{}
	for _, m := range mismatches {
		byKey[routeKey(m.Method, m.Path)+" "+m.Side] = m
	}

	seen := map[string]bool{}
	allowed := map[string]bool{}
	for i, e := range entries {
		label := e.Method + " " + e.Path + " (" + e.Side + ")"
		if e.Method == "" || e.Path == "" || e.Side == "" || e.Reason == "" || e.Issue == "" || e.Expires == "" {
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": missing required field (method/path/side/reason/issue/expires)")
			continue
		}
		if e.Method != strings.ToLower(e.Method) {
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": method must be lowercase")
		}
		canon, _ := canonicalizePath(e.Path)
		if canon != e.Path {
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": path must be canonical (got "+e.Path+", canonical "+canon+")")
		}
		switch e.Side {
		case sideRouteOnly, sideSpecOnly, sideParamNames:
		default:
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": unknown side "+e.Side)
		}
		exp, err := timeParseDate(e.Expires)
		if err != nil {
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": invalid expires "+e.Expires+" (want YYYY-MM-DD)")
		} else {
			n := now()
			today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
			if exp.Before(today) {
				errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": expired on "+e.Expires)
			}
		}
		key := routeKey(e.Method, e.Path) + " " + e.Side
		if seen[key] {
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": duplicate entry")
			continue
		}
		seen[key] = true
		if _, ok := byKey[key]; !ok {
			errs = append(errs, "allowlist entry #"+itoa(i+1)+" "+label+": stale (no matching mismatch)")
			continue
		}
		allowed[key] = true
	}

	for _, d := range duplicates {
		errs = append(errs, "duplicate route key: "+d)
	}

	for _, m := range mismatches {
		if !allowed[routeKey(m.Method, m.Path)+" "+m.Side] {
			unallowed = append(unallowed, m)
		}
	}
	return unallowed, errs
}
