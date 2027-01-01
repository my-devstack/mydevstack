package api

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"gopkg.in/yaml.v3"
)

type firehoseOp struct {
	OperationID string                        `yaml:"operationId"`
	Tags        []string                      `yaml:"tags"`
	XRead       interface{}                   `yaml:"x-read-operation"`
	Responses   map[string]firehoseOpResponse `yaml:"responses"`
	Parameters  []specParam                   `yaml:"parameters"`
}

type firehoseOpResponse struct {
	Content map[string]struct {
		Schema yaml.Node `yaml:"schema"`
	} `yaml:"content"`
}

type firehoseDoc struct {
	Tags []struct {
		Name string `yaml:"name"`
	} `yaml:"tags"`
	Paths map[string]map[string]firehoseOp `yaml:"paths"`
}

func loadFirehoseYAML(t *testing.T, relPath string) firehoseDoc {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file location")
	}
	p := filepath.Join(filepath.Dir(file), relPath)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", relPath, err)
	}
	var doc firehoseDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", relPath, err)
	}
	return doc
}

// firehoseExpectedOps is the contract surface of B-34: operationId -> path+method.
var firehoseExpectedOps = map[string]struct {
	method string
	path   string
	read   bool
}{
	"listDeliveryStreams":           {method: "get", path: "/firehose/streams", read: true},
	"createDeliveryStream":          {method: "post", path: "/firehose/streams"},
	"describeDeliveryStream":        {method: "get", path: "/firehose/streams/{streamName}", read: true},
	"deleteDeliveryStream":          {method: "delete", path: "/firehose/streams/{streamName}"},
	"updateDestination":             {method: "put", path: "/firehose/streams/{streamName}/destination"},
	"startDeliveryStreamEncryption": {method: "post", path: "/firehose/streams/{streamName}/encryption"},
	"stopDeliveryStreamEncryption":  {method: "delete", path: "/firehose/streams/{streamName}/encryption"},
	"listTagsForDeliveryStream":     {method: "get", path: "/firehose/streams/{streamName}/tags", read: true},
	"tagDeliveryStream":             {method: "post", path: "/firehose/streams/{streamName}/tags"},
	"untagDeliveryStream":           {method: "delete", path: "/firehose/streams/{streamName}/tags"},
	"putDeliveryStreamRecord":       {method: "post", path: "/firehose/streams/{streamName}/records"},
}

// TestFirehoseSpecBundled verifies the Firehose service spec is registered in
// openapi.definitions.yaml and bundled into openapi.yaml with every expected
// operation present under its expected path and method.
func TestFirehoseSpecBundled(t *testing.T) {
	bundled := loadFirehoseYAML(t, "openapi.yaml")

	hasTag := false
	for _, tag := range bundled.Tags {
		if tag.Name == "Firehose" {
			hasTag = true
		}
	}
	if !hasTag {
		t.Error("bundled openapi.yaml: top-level tag Firehose not declared")
	}

	got := map[string]string{}
	for path, methods := range bundled.Paths {
		if len(path) < len("/firehose") || path[:len("/firehose")] != "/firehose" {
			continue
		}
		for method, op := range methods {
			if op.OperationID != "" {
				got[op.OperationID] = method + " " + path
			}
		}
	}

	for opID, want := range firehoseExpectedOps {
		label := want.method + " " + want.path
		actual, ok := got[opID]
		if !ok {
			t.Errorf("bundled openapi.yaml: missing operation %q (%s)", opID, label)
			continue
		}
		if actual != label {
			t.Errorf("operation %q: got %s, want %s", opID, actual, label)
		}
		op := bundled.Paths[want.path][want.method]
		if len(op.Tags) != 1 || op.Tags[0] != "Firehose" {
			t.Errorf("operation %q: tags = %v, want [Firehose]", opID, op.Tags)
		}
		if !firehoseHas2xx(op) {
			t.Errorf("operation %q: missing 2xx response with schema", opID)
		}
		for _, code := range []string{"400", "500"} {
			if _, ok := op.Responses[code]; !ok {
				t.Errorf("operation %q: missing %s ErrorResponse", opID, code)
			}
		}
		if want.read {
			if xr, ok := op.XRead.(bool); !ok || !xr {
				t.Errorf("operation %q: expected x-read-operation=true, got %v", opID, op.XRead)
			}
		} else if op.XRead != nil {
			t.Errorf("operation %q: unexpected x-read-operation=%v on mutating operation", opID, op.XRead)
		}
	}
}

// TestFirehoseOperationIDsUnique verifies Firehose operationIds are unique in
// both the service spec and the bundled spec (no reuse of Kinesis putRecord etc.).
func TestFirehoseOperationIDsUnique(t *testing.T) {
	service := loadFirehoseYAML(t, filepath.Join("services", "firehose.yaml"))
	bundled := loadFirehoseYAML(t, "openapi.yaml")

	checkUnique := func(label string, doc firehoseDoc) {
		t.Helper()
		seen := map[string]string{}
		var dups []string
		for path, methods := range doc.Paths {
			for method, op := range methods {
				if op.OperationID == "" {
					continue
				}
				key := method + " " + path
				if prev, dup := seen[op.OperationID]; dup {
					dups = append(dups, op.OperationID+" ("+prev+" vs "+key+")")
					continue
				}
				seen[op.OperationID] = key
			}
		}
		sort.Strings(dups)
		for _, d := range dups {
			t.Errorf("%s: duplicate operationId: %s", label, d)
		}
		if label == "services/firehose.yaml" {
			for opID := range firehoseExpectedOps {
				if _, ok := seen[opID]; !ok {
					t.Errorf("%s: expected operationId %q not found", label, opID)
				}
			}
		}
	}

	checkUnique("services/firehose.yaml", service)
	checkUnique("openapi.yaml", bundled)

	// putRecord belongs to Kinesis; Firehose must not reuse it.
	kinesisOp := false
	for path, methods := range bundled.Paths {
		if path == "/kinesis/streams/{streamName}/records" {
			if op, ok := methods["post"]; ok && op.OperationID == "putRecord" {
				kinesisOp = true
			}
		}
	}
	if !kinesisOp {
		t.Error("expected Kinesis putRecord operation to remain intact")
	}
}

func firehoseHas2xx(op firehoseOp) bool {
	for code, resp := range op.Responses {
		if len(code) > 0 && code[0] == '2' {
			for _, media := range resp.Content {
				if media.Schema.Kind != 0 {
					return true
				}
			}
		}
	}
	return false
}
