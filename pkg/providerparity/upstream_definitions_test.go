//go:build !codegen
// +build !codegen

package providerparity

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
)

// argSummary renders args as "path" with a "!" suffix for a required one, so
// a table row states the whole expected surface in one line.
func argSummary(args []Arg) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		s := a.Path
		if a.Required {
			s += "!"
		}
		out = append(out, s)
	}
	return out
}

// crdWithSpec wraps a spec schema (YAML, indented for the spec's position)
// in a one-version CustomResourceDefinition with metadata and status
// siblings, which must never be walked.
func crdWithSpec(spec string) string {
	return `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.example.com
spec:
  group: example.com
  names:
    kind: Widget
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            apiVersion:
              type: string
            metadata:
              type: object
              properties:
                name:
                  type: string
            status:
              type: object
              properties:
                phase:
                  type: string
            spec:
` + spec
}

func TestCRDBlockMapping(t *testing.T) {
	tests := []struct {
		name string
		spec string // indented 14 spaces: the spec schema's own keys
		want []string
		// wantType checks one leaf's stored type, "path=type".
		wantType map[string]string
		// wantMode checks one nested block's nesting mode, "name=mode".
		wantMode map[string]string
	}{
		{
			name: "scalars and required",
			spec: `              type: object
              required: [image]
              properties:
                image: {type: string}
                replicas: {type: integer}
                ratio: {type: number}
                paused: {type: boolean}
`,
			want:     []string{"image!", "paused", "ratio", "replicas"},
			wantType: map[string]string{"image": "string", "replicas": "integer", "ratio": "number", "paused": "boolean"},
		},
		{
			name: "nested objects",
			spec: `              type: object
              properties:
                storage:
                  type: object
                  required: [size]
                  properties:
                    size: {type: string}
                    class:
                      type: object
                      properties:
                        name: {type: string}
`,
			want:     []string{"storage.class.name", "storage.size!"},
			wantMode: map[string]string{"storage": "single"},
		},
		{
			name: "arrays of objects and of scalars",
			spec: `              type: object
              properties:
                groups:
                  type: array
                  items:
                    type: object
                    properties:
                      name: {type: string}
                      rules:
                        type: array
                        items:
                          type: object
                          required: [expr]
                          properties:
                            alert: {type: string}
                            expr: {type: string}
                args:
                  type: array
                  items: {type: string}
`,
			want:     []string{"args", "groups.name", "groups.rules.alert", "groups.rules.expr!"},
			wantType: map[string]string{"args": "array"},
			wantMode: map[string]string{"groups": "list"},
		},
		{
			name: "maps of objects and of scalars",
			spec: `              type: object
              properties:
                pools:
                  type: object
                  additionalProperties:
                    type: object
                    properties:
                      size: {type: integer}
                labels:
                  type: object
                  additionalProperties: {type: string}
                anything:
                  type: object
                  additionalProperties: true
`,
			want:     []string{"anything", "labels", "pools.size"},
			wantType: map[string]string{"labels": "object", "anything": "object"},
			wantMode: map[string]string{"pools": "map"},
		},
		{
			name: "int-or-string",
			spec: `              type: object
              properties:
                port:
                  x-kubernetes-int-or-string: true
                  anyOf:
                    - type: integer
                    - type: string
`,
			want:     []string{"port"},
			wantType: map[string]string{"port": "int-or-string"},
		},
		{
			name: "preserve-unknown without and with properties, and a bare object",
			spec: `              type: object
              properties:
                config:
                  type: object
                  x-kubernetes-preserve-unknown-fields: true
                tuned:
                  type: object
                  x-kubernetes-preserve-unknown-fields: true
                  properties:
                    level: {type: string}
                extra:
                  type: object
`,
			want:     []string{"config", "extra", "tuned.level"},
			wantType: map[string]string{"config": "object", "extra": "object"},
		},
		{
			name: "required object is a nested block",
			spec: `              type: object
              required: [backup]
              properties:
                backup:
                  type: object
                  properties:
                    enabled: {type: boolean}
`,
			want: []string{"backup.enabled"},
		},
		{
			name: "camelCase kept as written",
			spec: `              type: object
              properties:
                podDisruptionBudget:
                  type: object
                  properties:
                    maxUnavailable:
                      x-kubernetes-int-or-string: true
`,
			want: []string{"podDisruptionBudget.maxUnavailable"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block, version, err := CRDBlock([]byte(crdWithSpec(tt.spec)))
			if err != nil {
				t.Fatalf("CRDBlock: %v", err)
			}
			if version != "v1" {
				t.Errorf("version = %q, want v1", version)
			}
			got := argSummary(block.ConfigurableArgs(""))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("args = %v, want %v", got, tt.want)
			}
			for _, p := range got {
				if strings.HasPrefix(p, "metadata") || strings.HasPrefix(p, "status") || strings.HasPrefix(p, "apiVersion") {
					t.Errorf("walked outside spec: %s", p)
				}
			}
			for path, want := range tt.wantType {
				if got := leafType(t, block, path); got != want {
					t.Errorf("type of %s = %q, want %q", path, got, want)
				}
			}
			for name, want := range tt.wantMode {
				nb := block.Blocks[name]
				if nb == nil {
					t.Fatalf("no nested block %s", name)
				}
				if nb.NestingMode != want {
					t.Errorf("nesting of %s = %q, want %q", name, nb.NestingMode, want)
				}
			}
		})
	}
}

// leafType finds the leaf attribute at a dotted path and returns its stored
// type string.
func leafType(t *testing.T, b *Block, path string) string {
	t.Helper()
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		nb := b.Blocks[p]
		if nb == nil {
			t.Fatalf("no nested block %s on the way to %s", p, path)
		}
		b = nb.Block
	}
	a := b.Attributes[parts[len(parts)-1]]
	if a == nil {
		t.Fatalf("no leaf %s", path)
	}
	if len(a.Type) == 0 {
		return ""
	}
	return strings.Trim(string(a.Type), `"`)
}

func TestCRDBlockStorageVersion(t *testing.T) {
	versioned := func(v1Storage, v2Storage bool) string {
		flag := func(b bool) string {
			if b {
				return "true"
			}
			return "false"
		}
		return `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  group: example.com
  names: {kind: Widget}
  versions:
    - name: v1alpha1
      served: true
      storage: ` + flag(v1Storage) + `
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                oldField: {type: string}
    - name: v1
      served: true
      storage: ` + flag(v2Storage) + `
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                newField: {type: string}
`
	}

	block, version, err := CRDBlock([]byte(versioned(false, true)))
	if err != nil {
		t.Fatalf("CRDBlock: %v", err)
	}
	if version != "v1" {
		t.Errorf("version = %q, want v1 (the storage version)", version)
	}
	if got := argSummary(block.ConfigurableArgs("")); !reflect.DeepEqual(got, []string{"newField"}) {
		t.Errorf("args = %v, want [newField]", got)
	}

	block, version, err = CRDBlock([]byte(versioned(true, false)))
	if err != nil {
		t.Fatalf("CRDBlock: %v", err)
	}
	if version != "v1alpha1" {
		t.Errorf("version = %q, want v1alpha1 (the storage version)", version)
	}
	if got := argSummary(block.ConfigurableArgs("")); !reflect.DeepEqual(got, []string{"oldField"}) {
		t.Errorf("args = %v, want [oldField]", got)
	}

	if _, _, err := CRDBlock([]byte(versioned(false, false))); err == nil {
		t.Error("no storage version: want an error")
	}

	// A projection is measured at the version it applies, whichever one is
	// stored.
	applied, err := CRDVersionBlock([]byte(versioned(false, true)), "v1alpha1")
	if err != nil {
		t.Fatalf("CRDVersionBlock: %v", err)
	}
	if got := argSummary(applied.ConfigurableArgs("")); !reflect.DeepEqual(got, []string{"oldField"}) {
		t.Errorf("applied-version args = %v, want [oldField]", got)
	}
	if _, err := CRDVersionBlock([]byte(versioned(false, true)), "v2"); err == nil {
		t.Error("a version the definition does not serve: want an error")
	}
}

func TestCRDBlockRejects(t *testing.T) {
	if _, _, err := CRDBlock([]byte("kind: ConfigMap\n")); err == nil {
		t.Error("not a CustomResourceDefinition: want an error")
	}
	noSpec := `kind: CustomResourceDefinition
spec:
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            status: {type: object}
`
	if _, _, err := CRDBlock([]byte(noSpec)); err == nil {
		t.Error("storage schema with no spec: want an error")
	}
}

func TestValuesBlock(t *testing.T) {
	tests := []struct {
		name     string
		values   string
		schema   string
		want     []string
		wantType map[string]string
		wantMode map[string]string
	}{
		{
			name: "values: nested maps, scalars, null, {} and []",
			values: `# a comment upstream wrote
replicaCount: 1
image:
  repository: nginx   # trailing comment
  tag: ""
  pullPolicy: IfNotPresent
resources: {}
tolerations: []
nodeSelector:
podAnnotations: ~
ratio: 0.5
enabled: true
`,
			want: []string{"enabled", "image.pullPolicy", "image.repository", "image.tag", "nodeSelector", "podAnnotations", "ratio", "replicaCount", "resources", "tolerations"},
			wantType: map[string]string{
				"replicaCount": "integer", "image.tag": "string", "resources": "object",
				"tolerations": "array", "nodeSelector": "", "ratio": "number", "enabled": "boolean",
			},
			wantMode: map[string]string{"image": "single"},
		},
		{
			name: "values: list of maps is the union of its elements' keys; list of scalars is a leaf",
			values: `extraVolumes:
  - name: data
    emptyDir: {}
  - name: config
    configMap:
      name: cm
args: [--verbose, --debug]
`,
			want:     []string{"args", "extraVolumes.configMap.name", "extraVolumes.emptyDir", "extraVolumes.name"},
			wantType: map[string]string{"args": "array", "extraVolumes.emptyDir": "object"},
			wantMode: map[string]string{"extraVolumes": "list"},
		},
		{
			name: "values: keys keep their spelling",
			values: `on: true
Some_Key-x: 1
"1": one
`,
			want: []string{"1", "Some_Key-x", "on"},
		},
		{
			name: "values: merge keys",
			values: `defaults: &defaults
  a: 1
  b: 2
custom:
  <<: *defaults
  c: 3
`,
			want: []string{"custom.a", "custom.b", "custom.c", "defaults.a", "defaults.b"},
		},
		{
			name:   "values: empty file",
			values: "# nothing but a comment\n",
			want:   []string{},
		},
		{
			name: "schema wins over values and walks like a CRD",
			values: `ignored: true
`,
			schema: `{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "required": ["image"],
  "properties": {
    "image": {
      "type": "object",
      "required": ["repository"],
      "properties": {
        "repository": {"type": "string"},
        "tag": {"type": ["string", "null"]}
      }
    },
    "ingress": {
      "type": "object",
      "properties": {
        "hosts": {
          "type": "array",
          "items": {"type": "object", "properties": {"host": {"type": "string"}}}
        }
      }
    },
    "podLabels": {"type": "object", "additionalProperties": {"type": "string"}},
    "port": {"$ref": "#/definitions/port"},
    "limits": {"type": "object"}
  },
  "definitions": {
    "port": {"type": "integer"}
  }
}`,
			want:     []string{"image.repository!", "image.tag", "ingress.hosts.host", "limits", "podLabels", "port"},
			wantType: map[string]string{"image.tag": "string", "port": "integer", "limits": "object"},
			wantMode: map[string]string{"image": "single", "ingress": "single"},
		},
		{
			name: "schema: recursive $ref is a leaf where it recurs",
			schema: `{
  "type": "object",
  "properties": {"tree": {"$ref": "#/definitions/node"}},
  "definitions": {
    "node": {
      "type": "object",
      "properties": {"name": {"type": "string"}, "child": {"$ref": "#/definitions/node"}}
    }
  }
}`,
			want: []string{"tree.child", "tree.name"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block, err := ValuesBlock([]byte(tt.values), []byte(tt.schema))
			if err != nil {
				t.Fatalf("ValuesBlock: %v", err)
			}
			got := argSummary(block.ConfigurableArgs(""))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("args = %v, want %v", got, tt.want)
			}
			for path, want := range tt.wantType {
				if got := leafType(t, block, path); got != want {
					t.Errorf("type of %s = %q, want %q", path, got, want)
				}
			}
			for name, want := range tt.wantMode {
				nb := block.Blocks[name]
				if nb == nil {
					t.Fatalf("no nested block %s", name)
				}
				if nb.NestingMode != want {
					t.Errorf("nesting of %s = %q, want %q", name, nb.NestingMode, want)
				}
			}
			// Deterministic: a second read yields the same surface.
			again, _ := ValuesBlock([]byte(tt.values), []byte(tt.schema))
			if g2 := argSummary(again.ConfigurableArgs("")); !reflect.DeepEqual(g2, got) {
				t.Errorf("second read = %v, first = %v", g2, got)
			}
		})
	}
}

func TestValuesBlockRejectsNonMap(t *testing.T) {
	if _, err := ValuesBlock([]byte("- a\n- b\n"), nil); err == nil {
		t.Error("values that are a list: want an error")
	}
}

// TestUpstreamDefinitionsStoredCRDs reads every stored CustomResourceDefinition
// through the store's own parser and requires a non-empty configurable spec:
// a definition the parity check cannot walk would measure nothing.
func TestUpstreamDefinitionsStoredCRDs(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "kubernetes", "upstreamschemas", "definitions", "crds", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Skip("no stored CustomResourceDefinitions yet")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := upstreamschemas.ParseDocument(path, raw)
			if err != nil {
				t.Fatalf("ParseDocument: %v", err)
			}
			block, version, err := CRDBlock(doc.Body)
			if err != nil {
				t.Fatalf("CRDBlock: %v", err)
			}
			if n := len(block.ConfigurableArgs("")); n == 0 {
				t.Errorf("%s %s (version %s) yields no configurable args", doc.Group, doc.Kind, version)
			}
		})
	}
}

// A map of lists of objects and a map of maps of objects are walked to the
// innermost object's properties, with no key or index in the path: the
// shapes a projection writes for a list-valued or map-valued map.
func TestCRDBlockWalksNestedContainers(t *testing.T) {
	body := []byte(`apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  group: example.com
  names:
    kind: Thing
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                proxyConnectHeader:
                  type: object
                  additionalProperties:
                    type: array
                    items:
                      type: object
                      properties:
                        key: {type: string}
                        name: {type: string}
                assets:
                  type: object
                  additionalProperties:
                    type: object
                    additionalProperties:
                      type: object
                      properties:
                        url: {type: string}
`)
	block, _, err := CRDBlock(body)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range block.ConfigurableArgs("") {
		got = append(got, a.Path)
	}
	want := []string{"assets.url", "proxyConnectHeader.key", "proxyConnectHeader.name"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("args %v, want %v", got, want)
	}
}
