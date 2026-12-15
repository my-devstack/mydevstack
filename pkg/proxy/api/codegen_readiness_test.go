package api

import (
	"sort"
	"strings"
	"testing"
)

// TestCodegenReadinessWarnings reports codegen-readiness gaps as warnings so the
// baseline stays visible without failing parity yet. Promote to errors once the
// baseline is clean (see .opencode/plans/2026-11-04-openapi-chi-parity.md step 8).
//
// Checks:
//   - operationId present and unique across the bundle
//   - tags declare only values from the top-level declared tag set
//   - every operation has a 2xx response with a schema
func TestCodegenReadinessWarnings(t *testing.T) {
	doc := loadParitySpec(t)
	opsByPath := specOperations(t, doc)

	declaredTags := map[string]bool{}
	for _, tag := range doc.Tags {
		declaredTags[tag.Name] = true
	}

	var (
		missingOpID     []string
		duplicateOpID   []string
		unknownTags     []string
		missing2xx      []string
		missing2xxCount int
		totalOps        int
	)
	seenOpID := map[string]string{}

	paths := make([]string, 0, len(opsByPath))
	for p := range opsByPath {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, path := range paths {
		ops := opsByPath[path]
		methods := make([]string, 0, len(ops))
		for m := range ops {
			methods = append(methods, m)
		}
		sort.Strings(methods)
		for _, method := range methods {
			op := ops[method]
			label := strings.ToUpper(method) + " " + path
			totalOps++

			if op.OperationID == "" {
				missingOpID = append(missingOpID, label)
			} else if prev, dup := seenOpID[op.OperationID]; dup {
				duplicateOpID = append(duplicateOpID, op.OperationID+" ("+prev+" vs "+label+")")
			} else {
				seenOpID[op.OperationID] = label
			}

			if len(op.Tags) == 0 {
				unknownTags = append(unknownTags, label+" (no tags)")
			}
			for _, tag := range op.Tags {
				if !declaredTags[tag] {
					unknownTags = append(unknownTags, label+" (tag "+tag+")")
				}
			}

			if !has2xxSchema(op) {
				missing2xxCount++
				missing2xx = append(missing2xx, label)
			}
		}
	}

	t.Logf("codegen-readiness warnings: operations=%d missing-operationId=%d duplicate-operationId=%d tag-issues=%d missing-2xx-schema=%d",
		totalOps, len(missingOpID), len(duplicateOpID), len(unknownTags), missing2xxCount)

	logSample := func(name string, items []string) {
		if len(items) == 0 {
			return
		}
		const sample = 10
		shown := items
		if len(shown) > sample {
			shown = shown[:sample]
		}
		t.Logf("codegen-readiness warning [%s] (%d total, first %d): %s",
			name, len(items), len(shown), strings.Join(shown, "; "))
	}
	logSample("missing operationId", missingOpID)
	logSample("duplicate operationId", duplicateOpID)
	logSample("unknown/missing tag", unknownTags)
	logSample("missing 2xx response schema", missing2xx)
}

// has2xxSchema reports whether the operation declares at least one 2xx response
// with a schema in at least one media type.
func has2xxSchema(op paritySpecOp) bool {
	for code, resp := range op.Responses {
		if !strings.HasPrefix(code, "2") {
			continue
		}
		for _, media := range resp.Content {
			if media.Schema.Kind != 0 || len(media.Schema.Content) > 0 {
				return true
			}
		}
	}
	return false
}
