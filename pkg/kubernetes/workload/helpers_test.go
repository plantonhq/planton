package workload

import (
	"encoding/json"
	"testing"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
)

// normalize round-trips a value through JSON, so a rendered map (Go ints,
// float64s from the projection) compares with an expected JSON literal.
func normalize(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}

// assertJSON compares got with the expected JSON document.
func assertJSON(t *testing.T, what string, got any, want string) {
	t.Helper()
	var w any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("%s: bad expected JSON: %v", what, err)
	}
	g := normalize(t, got)
	gb, _ := json.MarshalIndent(g, "", "  ")
	wb, _ := json.MarshalIndent(w, "", "  ")
	if string(gb) != string(wb) {
		t.Errorf("%s:\n got: %s\nwant: %s", what, gb, wb)
	}
}

// at walks a rendered map by keys and list indexes.
func at(t *testing.T, v any, path ...any) any {
	t.Helper()
	for _, p := range path {
		switch key := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				t.Fatalf("at %v: %T is not a map", path, v)
			}
			v = m[key]
		case int:
			l, ok := v.([]any)
			if !ok || key >= len(l) {
				t.Fatalf("at %v: %T has no index %d", path, v, key)
			}
			v = l[key]
		}
	}
	return v
}

func lit(v string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: v}}
}

func meta(name string) *shared.CatalogObjectMetadata {
	return &shared.CatalogObjectMetadata{Name: name, Id: "k8sdpl-1", Org: "acme", Env: "prod"}
}

func appContainer() *kubernetesv1.WorkloadContainer {
	return &kubernetesv1.WorkloadContainer{Image: &kubernetesv1.WorkloadContainerImage{Repo: "nginx", Tag: "1.27"}}
}

func ptr[T any](v T) *T { return &v }

// identityEnv is the pod-identity pair every container starts its env with.
const identityEnv = `
  {"name": "HOSTNAME", "valueFrom": {"fieldRef": {"fieldPath": "status.podIP"}}},
  {"name": "K8S_POD_ID", "valueFrom": {"fieldRef": {"apiVersion": "v1", "fieldPath": "metadata.name"}}}`
