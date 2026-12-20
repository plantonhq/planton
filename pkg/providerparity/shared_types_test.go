//go:build !codegen
// +build !codegen

package providerparity

import (
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"google.golang.org/protobuf/types/descriptorpb"
)

// fixtureKubernetesAPI is a trimmed Kubernetes OpenAPI document: an Affinity
// that names its NodeAffinity through an allOf (as Kubernetes documents a
// field of a named type), a Toleration, and ResourceRequirements whose limits
// are a free-keyed map of quantities and whose claims are a list of a named
// type.
const fixtureKubernetesAPI = `{"openapi": "3.0.0", "components": {"schemas": {
  "io.k8s.api.core.v1.Affinity": {"type": "object", "properties": {
    "nodeAffinity": {"allOf": [{"$ref": "#/components/schemas/io.k8s.api.core.v1.NodeAffinity"}]}}},
  "io.k8s.api.core.v1.NodeAffinity": {"type": "object", "properties": {
    "required": {"type": "string"}, "weight": {"type": "integer"}}},
  "io.k8s.api.core.v1.Toleration": {"type": "object", "properties": {
    "key": {"type": "string"}, "operator": {"type": "string"}, "tolerationSeconds": {"type": "integer"}}},
  "io.k8s.api.core.v1.ResourceRequirements": {"type": "object", "properties": {
    "limits": {"type": "object", "additionalProperties": {"$ref": "#/components/schemas/io.k8s.apimachinery.pkg.api.resource.Quantity"}},
    "claims": {"type": "array", "items": {"$ref": "#/components/schemas/io.k8s.api.core.v1.ResourceClaim"}}}},
  "io.k8s.api.core.v1.ResourceClaim": {"type": "object", "properties": {"name": {"type": "string"}}},
  "io.k8s.apimachinery.pkg.api.resource.Quantity": {"oneOf": [{"type": "string"}, {"type": "number"}]}
}}}
`

const fixtureAPISource = "bundle:https://example.com/{{version}}/api__v1_openapi.json"

func fixtureSharedTypes(t *testing.T, types map[string]*SharedTypeManifest) *sharedTypes {
	t.Helper()
	api, err := ReadOpenAPI([]byte(fixtureKubernetesAPI))
	if err != nil {
		t.Fatal(err)
	}
	return &sharedTypes{
		pkg:      "fixture",
		manifest: &SharedTypesManifest{KubernetesAPI: "v1.0.0", Types: types},
		api:      api,
		pin:      mustPin(t, fixtureAPISource+"@v1.0.0"),
		docPath:  "openapi.yaml",
		schemas:  map[string]*typeSchema{},
	}
}

// A chart kind modeling Kubernetes' own types: the exact library's Affinity
// and ResourceRequirements (declared by their names), a curated Tol that
// stands for a Toleration (lacking tolerationSeconds unless complete), and
// Thing, a shared message nobody declared.
func delegationSpec(t *testing.T, complete bool) KubernetesSpecCensus {
	tol := []fixtureField{str("key", "key"), str("operator", "operator")}
	if complete {
		tol = append(tol, fixtureField{name: "toleration_seconds", jsonName: "tolerationSeconds", typ: descriptorpb.FieldDescriptorProto_TYPE_INT64})
	}
	md := fixtureSpec(t, map[string][]fixtureField{
		"Spec": {
			str("replica_count", "replicaCount"),
			msgField("affinity", "affinity", "KubernetesCoreV1ApiAffinity"),
			{name: "tolerations", jsonName: "tolerations", typ: descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, message: "Tol", repeated: true},
			msgField("resources", "resources", "KubernetesCoreV1ApiResourceRequirements"),
			msgField("extra", "extra", "Thing"),
		},
		"KubernetesCoreV1ApiAffinity":     {msgField("node_affinity", "nodeAffinity", "KubernetesCoreV1ApiNodeAffinity")},
		"KubernetesCoreV1ApiNodeAffinity": {str("required", "required"), {name: "weight", jsonName: "weight", typ: descriptorpb.FieldDescriptorProto_TYPE_INT32}},
		"Tol":                             tol,
		"KubernetesCoreV1ApiResourceRequirements": {
			{name: "claims", jsonName: "claims", typ: descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, message: "KubernetesCoreV1ApiResourceClaim", repeated: true},
		},
		"KubernetesCoreV1ApiResourceClaim": {str("name", "name")},
		"Thing":                            {str("color", "color")},
	}, map[string][2]fixtureField{
		"KubernetesCoreV1ApiResourceRequirements": {{name: "limits", jsonName: "limits"}, str("value", "value")},
	})
	return CollectKubernetesSpecCensus(md, false)
}

func delegationValues(t *testing.T) string {
	return upstreamschemas.Header(mustPin(t, operatorChart+"@1.0.0"), upstreamschemas.Values, nil) +
		"replicaCount: 1\naffinity: {}\ntolerations: []\nresources:\n  limits:\n    cpu: 100m\n  bogus: 1\nextra: {}\n"
}

// Red then green: the chart's opaque Kubernetes values are delegated to the
// shared types and measured once on each; the curated type's gap is the
// type's, and the kind waits on it until the type is complete.
func TestSharedTypes_DelegationRedThenGreen(t *testing.T) {
	spec := map[string]KubernetesSpecCensus{"KubernetesOperatorFixture": delegationSpec(t, false)}
	store := storeOf(t, delegationValues(t))

	// Without shared types, every opaque value is one setting and every
	// field under it reaches nothing.
	blind, err := buildSourcesAccounting("kubernetes", operatorCensus("1.0.0"), spec, nil, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !containsLine(findingDetails(blind), "unaccounted upstream setting values:operator: affinity") ||
		!containsLine(findingDetails(blind), "spec field spec.affinity.node_affinity.required reaches no upstream setting") {
		t.Fatalf("without shared types the opaque values stay blind:\n%s", strings.Join(findingDetails(blind), "\n"))
	}

	shared := fixtureSharedTypes(t, map[string]*SharedTypeManifest{
		"Tol":    {Upstream: "io.k8s.api.core.v1.Toleration"},
		"Unused": {Upstream: "io.k8s.api.core.v1.Toleration"},
	})
	red, err := buildSourcesAccounting("kubernetes", operatorCensus("1.0.0"), spec, nil, store, shared, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := findingDetails(red)
	for _, want := range [][]string{
		// The chart spells out a key ResourceRequirements does not have.
		{"kind:KubernetesOperatorFixture", "values:operator: resources.bogus spells out bogus under resources", "io.k8s.api.core.v1.ResourceRequirements has no setting named"},
		// An opaque value whose spec field holds an undeclared shared message.
		{"kind:KubernetesOperatorFixture", "extra is a value the chart declares no shape for", "holds the shared message Thing, which is not declared a shared type"},
		// The curated type's gap, once, on the type.
		{"type:Tol", "unaccounted upstream setting io.k8s.api.core.v1.Toleration: tolerationSeconds"},
		// Nothing is measured ahead of its user.
		{"type:Unused", "no measured kind places it under an upstream key"},
	} {
		if !containsLine(lines, want...) {
			t.Errorf("missing finding %v in:\n%s", want, strings.Join(lines, "\n"))
		}
	}
	for _, never := range []string{"resources.limits.cpu", "values:operator: affinity", "values:operator: tolerations", "spec.affinity", "spec.tolerations", "spec.resources"} {
		if containsLine(lines, never) {
			t.Errorf("%s is delegated and must not be a finding:\n%s", never, strings.Join(lines, "\n"))
		}
	}
	k := red.Kinds[0]
	// affinity, tolerations, and resources' two spelled-out keys.
	if k.DelegatedArgs != 4 || strings.Join(k.DelegatedTo, ",") != "KubernetesCoreV1ApiAffinity,KubernetesCoreV1ApiResourceRequirements,Tol" {
		t.Errorf("delegation: %d settings to %v", k.DelegatedArgs, k.DelegatedTo)
	}
	if strings.Join(k.WaitingOn, ",") != "Tol" || k.Accounted() {
		t.Errorf("the kind waits on its partial type: waiting on %v, accounted %v", k.WaitingOn, k.Accounted())
	}

	types := map[string]KindAccounting{}
	for _, ty := range red.SharedTypes {
		types[ty.Kind] = ty
	}
	// Affinity's nodeAffinity refers to NodeAffinity's own schema, so it is
	// delegated to that type, which answers for its own fields; claims to
	// ResourceClaim alike, through a list.
	if a := types["KubernetesCoreV1ApiAffinity"]; !a.Accounted() || strings.Join(a.DelegatedTo, ",") != "KubernetesCoreV1ApiNodeAffinity" {
		t.Errorf("Affinity: %+v", a)
	}
	if n := types["KubernetesCoreV1ApiNodeAffinity"]; !n.Accounted() || n.MatchedArgs != 2 || n.Upstream != "io.k8s.api.core.v1.NodeAffinity" {
		t.Errorf("NodeAffinity: %+v", n)
	}
	if r := types["KubernetesCoreV1ApiResourceRequirements"]; !r.Accounted() || strings.Join(r.DelegatedTo, ",") != "KubernetesCoreV1ApiResourceClaim" {
		t.Errorf("ResourceRequirements: %+v", r)
	}
	if _, ok := types["Unused"]; ok {
		t.Error("an unused declared type is not measured")
	}
	if len(red.Sources) != 2 || !strings.Contains(strings.Join(red.Sources, " "), "api__v1_openapi.json@v1.0.0") {
		t.Errorf("the Kubernetes API is a measured source: %v", red.Sources)
	}

	// Green: the curated type models what Kubernetes has, the chart's
	// spelled-out key is the module's own, the stray message is a field the
	// kind's judgment places, and the unused declaration is gone.
	spec["KubernetesOperatorFixture"] = delegationSpec(t, true)
	shared = fixtureSharedTypes(t, map[string]*SharedTypeManifest{"Tol": {Upstream: "io.k8s.api.core.v1.Toleration"}})
	manifests := map[string]*Manifest{"KubernetesOperatorFixture": {
		Resources: map[string]*ResourceManifest{"values:operator": {
			ModuleOwned: []ArgExclusion{{Arg: "resources.bogus", Reason: "fixture: set by the module"}, {Arg: "extra", Reason: "fixture: set by the module"}},
		}},
		SpecExclusions: []SpecExclusion{{Field: "spec.extra", Reason: "fixture: not a chart value"}},
	}}
	green, err := buildSourcesAccounting("kubernetes", operatorCensus("1.0.0"), spec, manifests, store, shared, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(green.Findings) != 0 {
		t.Fatalf("green still has findings:\n%s", strings.Join(findingDetails(green), "\n"))
	}
	if g := green.Kinds[0]; !g.Accounted() || len(g.WaitingOn) != 0 {
		t.Errorf("green kind: %+v", g)
	}
}

// A custom resource's definition inlines its own copy of a Kubernetes type:
// it is matched exactly, never delegated, so a field the copy lacks is the
// kind's own finding.
func TestSharedTypes_ACustomResourceIsNeverDelegated(t *testing.T) {
	md := fixtureSpec(t, map[string][]fixtureField{
		"Spec":                            {msgField("affinity", "affinity", "KubernetesCoreV1ApiAffinity")},
		"KubernetesCoreV1ApiAffinity":     {msgField("node_affinity", "nodeAffinity", "KubernetesCoreV1ApiNodeAffinity")},
		"KubernetesCoreV1ApiNodeAffinity": {str("required", "required"), {name: "weight", jsonName: "weight", typ: descriptorpb.FieldDescriptorProto_TYPE_INT32}},
	}, nil)
	census := CollectKubernetesSpecCensus(md, false)
	crd := `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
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
          properties:
            spec:
              properties:
                affinity:
                  properties:
                    nodeAffinity:
                      properties:
                        required:
                          type: string
`
	store := storeOf(t, upstreamschemas.Header(mustPin(t, "served:fixture@1"), upstreamschemas.CRD, nil)+crd)
	acc, err := buildSourcesAccounting("kubernetes", []KindSource{{
		Kind:       "KubernetesWidgetFixture",
		Projection: &ProjectionSource{Group: "example.com", Version: "v1", Kind: "Widget"},
	}}, map[string]KubernetesSpecCensus{"KubernetesWidgetFixture": census}, nil, store, fixtureSharedTypes(t, nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	k := acc.Kinds[0]
	if k.DelegatedArgs != 0 || len(acc.SharedTypes) != 0 || k.MatchedArgs != 1 {
		t.Errorf("a CRD is matched exactly: %+v, types %v", k, acc.SharedTypes)
	}
	if !containsLine(findingDetails(acc), "spec field spec.affinity.node_affinity.weight reaches no upstream setting") {
		t.Errorf("the CRD's copy lacks weight, which is the kind's finding:\n%s", strings.Join(findingDetails(acc), "\n"))
	}
}

// The Kubernetes version is written once, in the manifest: the store holding
// another version is a stale pin, and holding none is a missing definition.
func TestSharedTypes_ThePinIsReadFromTheManifest(t *testing.T) {
	doc := func(version string) string {
		return upstreamschemas.Header(KubernetesCoreAPIPin(version), upstreamschemas.OpenAPI, nil) + fixtureKubernetesAPI
	}
	manifest := &SharedTypesManifest{KubernetesAPI: "v1.38.0"}

	shared, findings, err := loadSharedTypes(manifest, storeOf(t, doc("v1.38.0")))
	if err != nil || shared == nil || len(findings) != 0 {
		t.Fatalf("in sync: %v %v", findings, err)
	}

	shared, findings, err = loadSharedTypes(manifest, storeOf(t, doc("v1.37.1")))
	if err != nil || shared == nil || shared.pin.Version != "v1.37.1" || len(findings) != 1 ||
		!strings.Contains(findings[0].Detail, "stale pin: shared-types-parity.yaml names Kubernetes v1.38.0") {
		t.Fatalf("stale: %v %v", findings, err)
	}

	shared, findings, err = loadSharedTypes(manifest, &upstreamschemas.Store{})
	if err != nil || shared != nil || len(findings) != 1 || !strings.Contains(findings[0].Detail, "not in the store") {
		t.Fatalf("missing: %v %v", findings, err)
	}

	if _, _, err := loadSharedTypes(&SharedTypesManifest{KubernetesAPI: "v1.38.0",
		Types: map[string]*SharedTypeManifest{"Tol": {Upstream: "io.k8s.api.core.v1.Nothing"}}}, storeOf(t, doc("v1.38.0"))); err == nil {
		t.Error("a declared type Kubernetes does not define is refused")
	}
}

func TestSharedTypesManifest_Validate(t *testing.T) {
	for name, m := range map[string]*SharedTypesManifest{
		"no version":         {Types: map[string]*SharedTypeManifest{}},
		"no upstream":        {KubernetesAPI: "v1", Types: map[string]*SharedTypeManifest{"Tol": {}}},
		"exact library":      {KubernetesAPI: "v1", Types: map[string]*SharedTypeManifest{"KubernetesCoreV1ApiAffinity": {Upstream: "io.k8s.api.core.v1.Affinity"}}},
		"half a mapping":     {KubernetesAPI: "v1", Types: map[string]*SharedTypeManifest{"Tol": {Upstream: "x", Mappings: []Mapping{{Arg: "key"}}}}},
		"unreasoned exclude": {KubernetesAPI: "v1", Types: map[string]*SharedTypeManifest{"Tol": {Upstream: "x", SpecExclusions: []SpecExclusion{{Field: "key"}}}}},
	} {
		if m.validate() == nil {
			t.Errorf("%s: validated", name)
		}
	}
}

func TestOpenAPIDefinitions_TypeBlockAndRefs(t *testing.T) {
	api, err := ReadOpenAPI([]byte(fixtureKubernetesAPI))
	if err != nil {
		t.Fatal(err)
	}
	block, refs, err := api.TypeBlock("io.k8s.api.core.v1.ResourceRequirements")
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, a := range block.ConfigurableArgs("") {
		paths = append(paths, a.Path)
	}
	// limits is a free-keyed map of quantities: one setting. claims is a
	// list of a named type, walked with no index in the path.
	if strings.Join(paths, ",") != "claims.name,limits" {
		t.Errorf("args: %v", paths)
	}
	if refs["claims"] != "io.k8s.api.core.v1.ResourceClaim" || refs["limits"] != "io.k8s.apimachinery.pkg.api.resource.Quantity" {
		t.Errorf("refs: %v", refs)
	}
	_, refs, _ = api.TypeBlock("io.k8s.api.core.v1.Affinity")
	if refs["nodeAffinity"] != "io.k8s.api.core.v1.NodeAffinity" {
		t.Errorf("a field documented as allOf one $ref refers to that schema: %v", refs)
	}
	if _, _, err := api.TypeBlock("io.k8s.api.core.v1.Nothing"); err == nil {
		t.Error("an unknown schema is refused")
	}
}
