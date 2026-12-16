package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// apiDirPath resolves pkg/proxy/api regardless of the test's working directory.
func apiDirPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file location")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "api")
}

// TestServiceFilesListed verifies every services/*.yaml file is listed in
// openapi.definitions.yaml#services and every listed file exists.
func TestServiceFilesListed(t *testing.T) {
	dir := apiDirPath(t)
	def, err := loadYAMLFile(filepath.Join(dir, "openapi.definitions.yaml"))
	if err != nil {
		t.Fatalf("load definitions: %v", err)
	}
	raw, ok := def["services"].([]any)
	if !ok {
		t.Fatal("openapi.definitions.yaml has no services list")
	}
	listed := map[string]bool{}
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			t.Errorf("services entry is not a string: %v", v)
			continue
		}
		listed[s] = true
	}
	discovered, err := discoverServiceFiles(dir)
	if err != nil {
		t.Fatalf("discover service files: %v", err)
	}
	discoveredSet := map[string]bool{}
	var unlisted []string
	for _, rel := range discovered {
		discoveredSet[rel] = true
		if !listed[rel] {
			unlisted = append(unlisted, rel)
		}
	}
	var missing, extra []string
	for rel := range listed {
		if !discoveredSet[rel] {
			if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
				missing = append(missing, rel)
			} else {
				extra = append(extra, rel)
			}
		}
	}
	sort.Strings(unlisted)
	sort.Strings(missing)
	sort.Strings(extra)
	if len(unlisted) > 0 {
		t.Errorf("service files exist but are not listed in openapi.definitions.yaml#services: %v", unlisted)
	}
	if len(missing) > 0 {
		t.Errorf("listed service files missing on disk: %v", missing)
	}
	if len(extra) > 0 {
		t.Errorf("listed service files not under services/: %v", extra)
	}
}

// TestNoDuplicatePathKeysAcrossServiceFiles verifies no path key is declared in
// more than one service file (the bundler used to silently keep the first).
func TestNoDuplicatePathKeysAcrossServiceFiles(t *testing.T) {
	dir := apiDirPath(t)
	files, err := discoverServiceFiles(dir)
	if err != nil {
		t.Fatalf("discover service files: %v", err)
	}
	owner := map[string]string{}
	var dups []string
	for _, rel := range files {
		doc, err := loadYAMLFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatalf("load %s: %v", rel, err)
		}
		paths := getMap(doc, "paths")
		keys := make([]string, 0, len(paths))
		for k := range paths {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if prev, exists := owner[k]; exists {
				dups = append(dups, k+" in "+prev+" and "+rel)
				continue
			}
			owner[k] = rel
		}
	}
	if len(dups) > 0 {
		sort.Strings(dups)
		t.Errorf("duplicate path keys across service files:\n  %s", strings.Join(dups, "\n  "))
	}
}

// TestBundleDeterministic verifies bundling the same inputs twice yields
// byte-identical output.
func TestBundleDeterministic(t *testing.T) {
	dir := apiDirPath(t)
	a, err := bundleBytes(dir)
	if err != nil {
		t.Fatalf("bundle #1: %v", err)
	}
	b, err := bundleBytes(dir)
	if err != nil {
		t.Fatalf("bundle #2: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("bundle output is not deterministic (%d vs %d bytes)", len(a), len(b))
	}
}

// TestBundleMatchesCommitted verifies pkg/proxy/api/openapi.yaml is up to date
// with the multi-file sources (run `make openapi` after editing service YAML).
func TestBundleMatchesCommitted(t *testing.T) {
	dir := apiDirPath(t)
	got, err := bundleBytes(dir)
	if err != nil {
		t.Fatalf("bundle: %v", err)
	}
	want, err := os.ReadFile(filepath.Join(dir, "openapi.yaml"))
	if err != nil {
		t.Fatalf("read committed openapi.yaml: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("pkg/proxy/api/openapi.yaml is stale: run `make openapi` (bundled %d bytes, committed %d bytes)", len(got), len(want))
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func tempAPIDir(t *testing.T, definitions string, services map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "openapi.definitions.yaml"), definitions)
	for name, content := range services {
		writeFile(t, filepath.Join(dir, "services", name), content)
	}
	return dir
}

func TestBundleRejectsUnlistedServiceFile(t *testing.T) {
	dir := tempAPIDir(t,
		"services:\n  - services/a.yaml\n",
		map[string]string{
			"a.yaml": "paths:\n  /a:\n    get:\n      responses: {}\n",
			"b.yaml": "paths:\n  /b:\n    get:\n      responses: {}\n",
		},
	)
	_, err := bundleBytes(dir)
	if err == nil || !strings.Contains(err.Error(), "not listed") {
		t.Fatalf("expected unlisted service file error, got: %v", err)
	}
}

func TestBundleRejectsDuplicatePathKey(t *testing.T) {
	dir := tempAPIDir(t,
		"services:\n  - services/a.yaml\n  - services/b.yaml\n",
		map[string]string{
			"a.yaml": "paths:\n  /dup:\n    get:\n      responses: {}\n",
			"b.yaml": "paths:\n  /dup:\n    post:\n      responses: {}\n",
		},
	)
	_, err := bundleBytes(dir)
	if err == nil || !strings.Contains(err.Error(), "duplicate path key") {
		t.Fatalf("expected duplicate path key error, got: %v", err)
	}
}

func TestBundleRejectsMissingListedFile(t *testing.T) {
	dir := tempAPIDir(t,
		"services:\n  - services/missing.yaml\n",
		map[string]string{},
	)
	_, err := bundleBytes(dir)
	if err == nil {
		t.Fatal("expected error for missing listed service file")
	}
}

// writeCommonFiles adds minimal common component and parameter files to a
// temporary api dir.
func writeCommonFiles(t *testing.T, dir string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "common", "_components.yaml"),
		"components:\n  schemas:\n    Foo:\n      type: object\n      properties:\n        name: { type: string }\n")
	writeFile(t, filepath.Join(dir, "common", "_parameters.yaml"),
		"components:\n  parameters:\n    FooId:\n      name: fooId\n      in: path\n      required: true\n      schema: { type: string }\n")
}

// TestBundleRewritesRelativeCommonRefs verifies service-file refs pointing at
// ../common/_*.yaml are rewritten to internal bundle pointers.
func TestBundleRewritesRelativeCommonRefs(t *testing.T) {
	dir := tempAPIDir(t,
		"services:\n  - services/a.yaml\n",
		map[string]string{
			"a.yaml": `paths:
  /a/{fooId}:
    get:
      parameters:
        - $ref: '../common/_parameters.yaml#/components/parameters/FooId'
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '../common/_components.yaml#/components/schemas/Foo'
`,
		},
	)
	writeCommonFiles(t, dir)
	out, err := bundleBytes(dir)
	if err != nil {
		t.Fatalf("bundle: %v", err)
	}
	got := string(out)
	if strings.Contains(got, "../common/") || strings.Contains(got, "common/_") {
		t.Fatalf("bundle still contains relative common refs:\n%s", got)
	}
	if !strings.Contains(got, "$ref: '#/components/schemas/Foo'") {
		t.Errorf("missing rewritten schema ref:\n%s", got)
	}
	if !strings.Contains(got, "$ref: '#/components/parameters/FooId'") {
		t.Errorf("missing rewritten parameter ref:\n%s", got)
	}
}

// TestBundleRejectsUnresolvedRef verifies an internal ref with no target fails.
func TestBundleRejectsUnresolvedRef(t *testing.T) {
	dir := tempAPIDir(t,
		"services:\n  - services/a.yaml\n",
		map[string]string{
			"a.yaml": `paths:
  /a:
    get:
      tags: [A]
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '../common/_components.yaml#/components/schemas/Missing'
`,
		},
	)
	writeCommonFiles(t, dir)
	_, err := bundleBytes(dir)
	if err == nil || !strings.Contains(err.Error(), "unresolved $ref") {
		t.Fatalf("expected unresolved $ref error, got: %v", err)
	}
}

// TestBundleRejectsExternalRef verifies non-common external refs are rejected.
func TestBundleRejectsExternalRef(t *testing.T) {
	dir := tempAPIDir(t,
		"services:\n  - services/a.yaml\n",
		map[string]string{
			"a.yaml": `paths:
  /a:
    get:
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: 'other.yaml#/components/schemas/Foo'
`,
		},
	)
	_, err := bundleBytes(dir)
	if err == nil || !strings.Contains(err.Error(), "external $ref") {
		t.Fatalf("expected external $ref error, got: %v", err)
	}
}

// TestBundleRejectsUndeclaredTag verifies operations must use declared tags.
func TestBundleRejectsUndeclaredTag(t *testing.T) {
	dir := tempAPIDir(t,
		"tags:\n  - name: A\nservices:\n  - services/a.yaml\n",
		map[string]string{
			"a.yaml": `paths:
  /a:
    get:
      tags: [B]
      responses:
        "200":
          description: ok
`,
		},
	)
	_, err := bundleBytes(dir)
	if err == nil || !strings.Contains(err.Error(), "undeclared tag \"B\"") {
		t.Fatalf("expected undeclared tag error, got: %v", err)
	}
}

// TestBundleMergesDefinitionsSchemas verifies definitions component schemas
// are merged into the bundle and their common refs rewritten.
func TestBundleMergesDefinitionsSchemas(t *testing.T) {
	dir := tempAPIDir(t,
		`tags:
  - name: A
services:
  - services/a.yaml
components:
  schemas:
    Alias:
      $ref: common/_components.yaml#/components/schemas/Foo
`,
		map[string]string{
			"a.yaml": `paths:
  /a:
    get:
      tags: [A]
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Alias'
`,
		},
	)
	writeCommonFiles(t, dir)
	out, err := bundleBytes(dir)
	if err != nil {
		t.Fatalf("bundle: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, "Alias:") {
		t.Errorf("definitions schema Alias not merged:\n%s", got)
	}
	if strings.Contains(got, "common/_components.yaml") {
		t.Errorf("definitions schema ref not rewritten:\n%s", got)
	}
}

// TestDefinitionsHasNoDeadCommonAliases verifies openapi.definitions.yaml no
// longer carries dead alias schemas pointing at common/*.yaml (bundler would
// merge them; aliases colliding with common names would self-reference).
func TestDefinitionsHasNoDeadCommonAliases(t *testing.T) {
	dir := apiDirPath(t)
	def, err := loadYAMLFile(filepath.Join(dir, "openapi.definitions.yaml"))
	if err != nil {
		t.Fatalf("load definitions: %v", err)
	}
	for name, schema := range getMap(def, "components", "schemas") {
		m, _ := schema.(map[string]any)
		if ref, ok := m["$ref"].(string); ok && strings.Contains(ref, "common/") {
			t.Errorf("definitions schema %q still uses dead common alias ref %q", name, ref)
		}
	}
}

// TestCommittedBundleHasNoExternalRefs verifies the committed openapi.yaml is
// self-contained (no relative common refs) and every operation tag is declared.
func TestCommittedBundleHasNoExternalRefs(t *testing.T) {
	dir := apiDirPath(t)
	b, err := os.ReadFile(filepath.Join(dir, "openapi.yaml"))
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	doc, err := parseYAMLBytes(b)
	if err != nil {
		t.Fatalf("parse openapi.yaml: %v", err)
	}
	if err := validateBundle(doc); err != nil {
		t.Fatalf("committed openapi.yaml invalid: %v", err)
	}
	if strings.Contains(string(b), "../common/") || strings.Contains(string(b), "common/_") {
		t.Fatal("committed openapi.yaml still contains relative common refs")
	}
}
