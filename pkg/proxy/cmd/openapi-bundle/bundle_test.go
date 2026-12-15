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
