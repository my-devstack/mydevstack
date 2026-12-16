// Command openapi-codegen-postprocess prepares the bundled OpenAPI spec for
// oapi-codegen and applies deterministic post-processing to the generated
// chi-server code.
//
// Subcommands:
//
//	prepare <input.yaml> <output.yaml>
//	    Writes a codegen-safe copy of the spec: bare YAML `null` property keys
//	    are quoted so kin-openapi can parse them, and deep property $refs
//	    (#/components/schemas/X/properties/Y) are hoisted into named component
//	    schemas so oapi-codegen's ref resolver accepts them. The committed spec
//	    is never modified.
//
//	rewrite <generated.go>
//	    Rewrites only generated chi route patterns so wildcard operations keep
//	    greedy matching: /{repositoryName} -> /{repositoryName:*},
//	    /{taskArn} -> /{taskArn:*}, /{path} -> /{path:*}. chi.URLParam names,
//	    parameter types and the embedded spec are left untouched.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 2 {
		fail("usage: openapi-codegen-postprocess <prepare|rewrite> <args...>")
	}
	switch os.Args[1] {
	case "prepare":
		if len(os.Args) != 4 {
			fail("usage: openapi-codegen-postprocess prepare <input.yaml> <output.yaml>")
		}
		if err := prepare(os.Args[2], os.Args[3]); err != nil {
			fail("%v", err)
		}
	case "rewrite":
		if len(os.Args) != 3 {
			fail("usage: openapi-codegen-postprocess rewrite <generated.go>")
		}
		if err := rewrite(os.Args[2]); err != nil {
			fail("%v", err)
		}
	default:
		fail("unknown subcommand %q", os.Args[1])
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "openapi-codegen-postprocess: "+format+"\n", args...)
	os.Exit(1)
}

var deepPropertyRefRe = regexp.MustCompile(`^#/components/schemas/([^/]+)/properties/([^/]+)$`)

func prepare(inPath, outPath string) error {
	data, err := os.ReadFile(inPath)
	if err != nil {
		return fmt.Errorf("read spec: %w", err)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("parse spec: %w", err)
	}
	if len(doc.Content) == 0 {
		return fmt.Errorf("spec has no content")
	}
	root := doc.Content[0]

	quoteNullKeys(root)

	schemas := componentSchemas(root)
	if schemas == nil {
		return fmt.Errorf("spec missing components.schemas")
	}

	hoisted := map[string]string{} // deep ref path -> new component schema name
	if err := hoistDeepRefs(root, schemas, hoisted); err != nil {
		return err
	}

	var buf strings.Builder
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return fmt.Errorf("encode spec: %w", err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("close encoder: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("mkdir output: %w", err)
	}
	if err := os.WriteFile(outPath, []byte(buf.String()), 0o644); err != nil {
		return fmt.Errorf("write spec: %w", err)
	}
	fmt.Fprintf(os.Stderr, "openapi-codegen-postprocess: prepared %d hoisted schema(s)\n", len(hoisted))
	return nil
}

// quoteNullKeys finds mapping keys parsed as YAML null (e.g. `null:`) and turns
// them into quoted string keys ("null") while preserving key order.
func quoteNullKeys(node *yaml.Node) {
	if node == nil {
		return
	}
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			k, v := node.Content[i], node.Content[i+1]
			if k.Kind == yaml.ScalarNode && k.Tag == "!!null" {
				k.Value = "null"
				k.Tag = "!!str"
				k.Style = yaml.DoubleQuotedStyle
			}
			quoteNullKeys(v)
		}
		return
	}
	for _, child := range node.Content {
		quoteNullKeys(child)
	}
}

func componentSchemas(root *yaml.Node) *yaml.Node {
	components := mapValue(root, "components")
	if components == nil {
		return nil
	}
	return mapValue(components, "schemas")
}

func mapValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func hoistDeepRefs(node, schemas *yaml.Node, hoisted map[string]string) error {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.ScalarNode && node.Value != "" {
		m := deepPropertyRefRe.FindStringSubmatch(node.Value)
		if m == nil {
			return nil
		}
		schemaName, propName := m[1], m[2]
		newName, ok := hoisted[node.Value]
		if !ok {
			newName = schemaName + propName
			if mapValue(schemas, newName) != nil {
				return fmt.Errorf("hoisted schema name %q for ref %s collides with an existing component schema", newName, node.Value)
			}
			schema := mapValue(schemas, schemaName)
			props := mapValue(schema, "properties")
			prop := mapValue(props, propName)
			if prop == nil {
				return fmt.Errorf("ref %s: property %s not found in schema %s", node.Value, propName, schemaName)
			}
			schemas.Content = append(schemas.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: newName},
				cloneNode(prop),
			)
			hoisted[node.Value] = newName
		}
		node.Value = "#/components/schemas/" + newName
		return nil
	}
	for _, child := range node.Content {
		if err := hoistDeepRefs(child, schemas, hoisted); err != nil {
			return err
		}
	}
	return nil
}

func cloneNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	c := *n
	if len(n.Content) > 0 {
		c.Content = make([]*yaml.Node, len(n.Content))
		for i, child := range n.Content {
			c.Content[i] = cloneNode(child)
		}
	}
	return &c
}

var chiRouteLineRe = regexp.MustCompile(`^(\s*r\.(?:Get|Post|Put|Delete|Patch|Head|Options|Connect|Trace)\(options\.BaseURL\+")([^"]+)(".*)$`)

func rewrite(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read generated file: %w", err)
	}
	lines := strings.Split(string(data), "\n")

	replacements := map[string]int{
		"{repositoryName}": 0,
		"{taskArn}":        0,
		"{path}":           0,
	}
	for i, line := range lines {
		m := chiRouteLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		route := m[2]
		changed := false
		for placeholder := range replacements {
			wildcard := placeholder[:len(placeholder)-1] + ":*}"
			if strings.Contains(route, placeholder) {
				route = strings.ReplaceAll(route, placeholder, wildcard)
				replacements[placeholder]++
				changed = true
			}
		}
		if changed {
			lines[i] = m[1] + route + m[3]
		}
	}
	for placeholder, count := range replacements {
		if count == 0 {
			return fmt.Errorf("no generated route patterns found for %s", placeholder)
		}
		fmt.Fprintf(os.Stderr, "openapi-codegen-postprocess: rewrote %d route pattern(s): %s -> %s\n",
			count, placeholder, placeholder[:len(placeholder)-1]+":*}")
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return fmt.Errorf("write generated file: %w", err)
	}
	return nil
}
