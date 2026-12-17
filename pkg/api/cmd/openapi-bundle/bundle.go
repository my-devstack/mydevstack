package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// commonRefRewrites maps relative external common-file ref prefixes to their
// internal bundle equivalents.
var commonRefRewrites = []struct{ from, to string }{
	{"../common/_components.yaml#/components/schemas/", "#/components/schemas/"},
	{"common/_components.yaml#/components/schemas/", "#/components/schemas/"},
	{"../common/_parameters.yaml#/components/parameters/", "#/components/parameters/"},
	{"common/_parameters.yaml#/components/parameters/", "#/components/parameters/"},
}

// httpMethodKeys are the OpenAPI path item operation keys inspected for tags.
var httpMethodKeys = map[string]bool{
	"get": true, "put": true, "post": true, "delete": true,
	"options": true, "head": true, "patch": true, "trace": true,
}

// bundleBytes loads the multi-file spec under apiDir and renders the bundled
// openapi.yaml bytes. It fails on:
//   - a listed service file that does not exist
//   - a services/*.yaml file that is not listed in openapi.definitions.yaml#services
//   - a duplicate path key declared in two service files
//   - an external or unresolved $ref in the bundled document
//   - an operation tag not declared in top-level tags
func bundleBytes(apiDir string) ([]byte, error) {
	entry := filepath.Join(apiDir, "openapi.definitions.yaml")
	spec, err := loadYAMLFile(entry)
	if err != nil {
		return nil, err
	}

	svcFilesRaw, ok := spec["services"]
	if !ok {
		return nil, errors.New("no 'services' list in spec")
	}
	svcFilesAny, ok := svcFilesRaw.([]any)
	if !ok {
		return nil, errors.New("'services' must be a list")
	}

	listed := map[string]bool{}
	var svcFiles []string
	for _, raw := range svcFilesAny {
		s, ok := raw.(string)
		if !ok {
			continue
		}
		if listed[s] {
			return nil, fmt.Errorf("service file listed twice: %s", s)
		}
		listed[s] = true
		svcFiles = append(svcFiles, s)
	}

	// Completeness guard: every services/*.yaml file must be listed.
	discovered, err := discoverServiceFiles(apiDir)
	if err != nil {
		return nil, err
	}
	for _, rel := range discovered {
		if !listed[rel] {
			return nil, fmt.Errorf("service file %s exists but is not listed in openapi.definitions.yaml#services", rel)
		}
	}
	for rel := range listed {
		if _, err := os.Stat(filepath.Join(apiDir, rel)); err != nil {
			return nil, fmt.Errorf("listed service file %s: %w", rel, err)
		}
	}

	allPaths := map[string]any{}
	pathOwner := map[string]string{}
	allSchemas := map[string]any{}
	allParams := map[string]any{}

	// Definitions may carry component schemas (e.g. aliases). Rewrite their refs
	// and merge them into the bundle like any other schema source.
	for k, v := range getMap(spec, "components", "schemas") {
		rewriteRefs(v)
		if _, exists := allSchemas[k]; !exists {
			allSchemas[k] = v
		}
	}

	for _, svcFile := range svcFiles {
		svc, err := loadYAMLFile(filepath.Join(apiDir, svcFile))
		if err != nil {
			return nil, err
		}
		rewriteRefs(svc)
		svcPaths := getMap(svc, "paths")
		for k, v := range svcPaths {
			if owner, exists := pathOwner[k]; exists {
				return nil, fmt.Errorf("duplicate path key %q declared in %s and %s", k, owner, svcFile)
			}
			pathOwner[k] = svcFile
			allPaths[k] = v
		}
		for k, v := range getMap(svc, "components", "schemas") {
			if _, exists := allSchemas[k]; !exists {
				allSchemas[k] = v
			}
		}
		for k, v := range getMap(svc, "components", "parameters") {
			if _, exists := allParams[k]; !exists {
				allParams[k] = v
			}
		}
	}

	commonPath := filepath.Join(apiDir, "common", "_components.yaml")
	if _, err := os.Stat(commonPath); err == nil {
		common, err := loadYAMLFile(commonPath)
		if err != nil {
			return nil, err
		}
		rewriteRefs(common)
		for k, v := range getMap(common, "components", "schemas") {
			if _, exists := allSchemas[k]; !exists {
				allSchemas[k] = v
			}
		}
	}

	paramsPath := filepath.Join(apiDir, "common", "_parameters.yaml")
	if _, err := os.Stat(paramsPath); err == nil {
		cp, err := loadYAMLFile(paramsPath)
		if err != nil {
			return nil, err
		}
		rewriteRefs(cp)
		for k, v := range getMap(cp, "components", "parameters") {
			if _, exists := allParams[k]; !exists {
				allParams[k] = v
			}
		}
	}

	bundled := map[string]any{
		"openapi": "3.0.0",
		"info":    spec["info"],
	}
	if v, ok := spec["servers"]; ok {
		bundled["servers"] = v
	}
	if v, ok := spec["tags"]; ok {
		bundled["tags"] = v
	}
	if v, ok := spec["security"]; ok {
		bundled["security"] = v
	}
	bundled["paths"] = allPaths

	components := map[string]any{}
	if len(allSchemas) > 0 {
		components["schemas"] = allSchemas
	}
	if len(allParams) > 0 {
		components["parameters"] = allParams
	}
	if sc, ok := getMap(spec, "components")["securitySchemes"]; ok {
		components["securitySchemes"] = sc
	}
	if len(components) > 0 {
		bundled["components"] = components
	}

	if err := validateBundle(bundled); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	buf.WriteString("# Code auto-generated by openapi-bundle; DO NOT EDIT.\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(bundled); err != nil {
		return nil, fmt.Errorf("encode bundle: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("close encoder: %w", err)
	}
	return buf.Bytes(), nil
}

// rewriteRefs rewrites common-file relative $ref values in place to internal
// bundle pointers ("#/components/..."). Non-common external refs are left
// untouched so validateBundle reports them.
func rewriteRefs(node any) {
	switch v := node.(type) {
	case map[string]any:
		if ref, ok := v["$ref"].(string); ok {
			for _, r := range commonRefRewrites {
				if strings.HasPrefix(ref, r.from) {
					v["$ref"] = r.to + strings.TrimPrefix(ref, r.from)
					break
				}
			}
		}
		for _, child := range v {
			rewriteRefs(child)
		}
	case []any:
		for _, child := range v {
			rewriteRefs(child)
		}
	}
}

// validateBundle verifies the bundled document is self-contained: every $ref
// must be an internal JSON pointer that resolves within the document, and
// every operation tag must be declared in top-level tags.
func validateBundle(bundled map[string]any) error {
	var errs []string

	declaredTags := map[string]bool{}
	if raw, ok := bundled["tags"].([]any); ok {
		for _, item := range raw {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if name, ok := m["name"].(string); ok {
				declaredTags[name] = true
			}
		}
	}

	// Collect all refs and operation tags.
	var walk func(node any)
	walk = func(node any) {
		switch v := node.(type) {
		case map[string]any:
			if ref, ok := v["$ref"].(string); ok {
				if !strings.HasPrefix(ref, "#/") {
					errs = append(errs, fmt.Sprintf("external $ref not allowed in bundle: %s", ref))
				} else if !pointerResolves(bundled, ref[2:]) {
					errs = append(errs, fmt.Sprintf("unresolved $ref: %s", ref))
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(bundled)

	if paths, ok := bundled["paths"].(map[string]any); ok {
		pathKeys := make([]string, 0, len(paths))
		for p := range paths {
			pathKeys = append(pathKeys, p)
		}
		sort.Strings(pathKeys)
		for _, p := range pathKeys {
			item, ok := paths[p].(map[string]any)
			if !ok {
				continue
			}
			for method, rawOp := range item {
				if !httpMethodKeys[method] {
					continue
				}
				op, ok := rawOp.(map[string]any)
				if !ok {
					continue
				}
				tags, _ := op["tags"].([]any)
				for _, rawTag := range tags {
					tag, ok := rawTag.(string)
					if !ok {
						continue
					}
					if !declaredTags[tag] {
						errs = append(errs, fmt.Sprintf("undeclared tag %q on %s %s", tag, strings.ToUpper(method), p))
					}
				}
			}
		}
	}

	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("bundled spec validation failed:\n  - %s", strings.Join(errs, "\n  - "))
	}
	return nil
}

// pointerResolves reports whether a JSON pointer (without leading "#/")
// resolves inside doc.
func pointerResolves(doc map[string]any, pointer string) bool {
	var current any = doc
	for _, rawTok := range strings.Split(pointer, "/") {
		tok := strings.ReplaceAll(strings.ReplaceAll(rawTok, "~1", "/"), "~0", "~")
		switch node := current.(type) {
		case map[string]any:
			next, ok := node[tok]
			if !ok {
				return false
			}
			current = next
		case []any:
			var idx int
			if _, err := fmt.Sscanf(tok, "%d", &idx); err != nil || idx < 0 || idx >= len(node) {
				return false
			}
			current = node[idx]
		default:
			return false
		}
	}
	return true
}

// discoverServiceFiles returns repo-relative paths ("services/foo.yaml") of all
// YAML files in apiDir/services, sorted.
func discoverServiceFiles(apiDir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(apiDir, "services"))
	if err != nil {
		return nil, fmt.Errorf("read services dir: %w", err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		out = append(out, "services/"+name)
	}
	sort.Strings(out)
	return out, nil
}

// loadYAMLFile reads and parses a YAML file.
func loadYAMLFile(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	result, err := parseYAMLBytes(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return result, nil
}

// parseYAMLBytes parses a YAML document into a generic map.
func parseYAMLBytes(data []byte) (map[string]any, error) {
	var result map[string]any
	if err := yaml.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// getMap navigates nested map keys safely.
func getMap(m map[string]any, keys ...string) map[string]any {
	current := m
	for i, k := range keys {
		v, ok := current[k]
		if !ok {
			return nil
		}
		if i == len(keys)-1 {
			if vm, ok := v.(map[string]any); ok {
				return vm
			}
			return nil
		}
		if vm, ok := v.(map[string]any); ok {
			current = vm
		} else {
			return nil
		}
	}
	return current
}
