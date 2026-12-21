//go:build !codegen
// +build !codegen

package providerparity

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// specFixture builds a spec message descriptor from field declarations, so
// the lane's tests drive the real census without a registered kind.
type fixtureField struct {
	name, jsonName string
	typ            descriptorpb.FieldDescriptorProto_Type
	message        string // for TYPE_MESSAGE: the nested message's name
	repeated       bool
	opts           *descriptorpb.FieldOptions
}

func fixtureSpec(t *testing.T, messages map[string][]fixtureField, mapEntries map[string][2]fixtureField) protoreflect.MessageDescriptor {
	t.Helper()
	file := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("fixture/" + strings.ReplaceAll(t.Name(), "/", "_") + ".proto"),
		Package:    proto.String("fixture"),
		Syntax:     proto.String("proto3"),
		Dependency: []string{"shared/options/options.proto"},
	}
	build := func(name string, fields []fixtureField) *descriptorpb.DescriptorProto {
		msg := &descriptorpb.DescriptorProto{Name: proto.String(name)}
		for i, f := range fields {
			fd := &descriptorpb.FieldDescriptorProto{
				Name:     proto.String(f.name),
				Number:   proto.Int32(int32(i + 1)),
				Type:     f.typ.Enum(),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				JsonName: proto.String(f.jsonName),
				Options:  f.opts,
			}
			if f.repeated {
				fd.Label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum()
			}
			if f.typ == descriptorpb.FieldDescriptorProto_TYPE_MESSAGE {
				fd.TypeName = proto.String(".fixture." + f.message)
			}
			msg.Field = append(msg.Field, fd)
		}
		return msg
	}
	for name, fields := range messages {
		msg := build(name, fields)
		if entry, ok := mapEntries[name]; ok {
			// name is a map field's owner; entry[0] is the map field,
			// entry[1] its value.
			e := build(strings.Title(entry[0].name)+"Entry", []fixtureField{
				{name: "key", jsonName: "key", typ: descriptorpb.FieldDescriptorProto_TYPE_STRING},
				entry[1],
			})
			e.Options = &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)}
			msg.NestedType = append(msg.NestedType, e)
			msg.Field = append(msg.Field, &descriptorpb.FieldDescriptorProto{
				Name:     proto.String(entry[0].name),
				Number:   proto.Int32(int32(len(msg.Field) + 1)),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum(),
				TypeName: proto.String(".fixture." + name + "." + e.GetName()),
				JsonName: proto.String(entry[0].jsonName),
				Options:  entry[0].opts,
			})
		}
		file.MessageType = append(file.MessageType, msg)
	}
	fd, err := protodesc.NewFile(file, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatalf("fixture descriptor: %v", err)
	}
	return fd.Messages().ByName("Spec")
}

func str(name, jsonName string) fixtureField {
	return fixtureField{name: name, jsonName: jsonName, typ: descriptorpb.FieldDescriptorProto_TYPE_STRING}
}

func msgField(name, jsonName, message string) fixtureField {
	return fixtureField{name: name, jsonName: jsonName, typ: descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, message: message}
}

func storeOf(t *testing.T, docs ...string) *upstreamschemas.Store {
	t.Helper()
	s := &upstreamschemas.Store{}
	for i, raw := range docs {
		d, err := upstreamschemas.ParseDocument("doc"+string(rune('a'+i))+".yaml", []byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		s.Documents = append(s.Documents, d)
	}
	return s
}

func mustPin(t *testing.T, text string) upstreamschemas.Pin {
	t.Helper()
	p, err := upstreamschemas.ParsePin(text)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const operatorChart = "chart:https://charts.example.com/operator"

func operatorValues(t *testing.T, version string) string {
	return upstreamschemas.Header(mustPin(t, operatorChart+"@"+version), upstreamschemas.Values, nil) +
		"replicaCount: 1\nfullnameOverride: \"\"\nlogStructured: false\nenv:\n  resyncPeriod: 5s\n"
}

// The operator fixture: a chart kind whose spec models replicas under its
// JSON key, a renamed log switch, and nothing for env.resyncPeriod.
func operatorSpec(t *testing.T) KubernetesSpecCensus {
	md := fixtureSpec(t, map[string][]fixtureField{
		"Spec": {str("replica_count", "replicaCount"), msgField("log", "log", "Log")},
		"Log":  {fixtureField{name: "structured", jsonName: "structured", typ: descriptorpb.FieldDescriptorProto_TYPE_BOOL}},
	}, nil)
	return CollectKubernetesSpecCensus(md, false)
}

func operatorCensus(version string) []KindSource {
	pin, _ := upstreamschemas.ParsePin(operatorChart + "@" + version)
	return []KindSource{{Kind: "KubernetesOperatorFixture", Releases: []ReleaseSource{{Label: "operator", Chart: pin}}}}
}

func findingDetails(acc Accounting) []string {
	var out []string
	for _, f := range acc.Findings {
		out = append(out, f.BaselineKey+" | "+f.Detail)
	}
	return out
}

func containsLine(lines []string, parts ...string) bool {
	for _, l := range lines {
		all := true
		for _, p := range parts {
			if !strings.Contains(l, p) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

// Red first: an upstream setting the spec lacks, and a renamed one, fail by
// name; recording the rename, the module-owned value and the real gap's
// absence turns the kind green.
func TestSourcesAccounting_RedThenGreen(t *testing.T) {
	spec := map[string]KubernetesSpecCensus{"KubernetesOperatorFixture": operatorSpec(t)}
	store := storeOf(t, operatorValues(t, "1.0.0"))

	red, err := buildSourcesAccounting("kubernetes", operatorCensus("1.0.0"), spec, nil, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := findingDetails(red)
	for _, want := range [][]string{
		{"kind:KubernetesOperatorFixture", "unaccounted upstream setting values:operator: env.resyncPeriod"},
		{"kind:KubernetesOperatorFixture", "unaccounted upstream setting values:operator: fullnameOverride"},
		{"kind:KubernetesOperatorFixture", "unaccounted upstream setting values:operator: logStructured"},
		{"kind:KubernetesOperatorFixture", "spec field spec.log.structured reaches no upstream setting"},
	} {
		if !containsLine(lines, want...) {
			t.Errorf("missing finding %v in:\n%s", want, strings.Join(lines, "\n"))
		}
	}
	if containsLine(lines, "replicaCount") {
		t.Errorf("replicaCount matches by JSON key and must not be a finding:\n%s", strings.Join(lines, "\n"))
	}
	if red.Kinds[0].MatchedArgs != 1 || red.Kinds[0].Accounted() {
		t.Errorf("red kind: %+v", red.Kinds[0])
	}

	manifests := map[string]*Manifest{"KubernetesOperatorFixture": {Resources: map[string]*ResourceManifest{
		"values:operator": {
			Mappings:    []Mapping{{Spec: "spec.log.structured", Arg: "logStructured"}},
			ModuleOwned: []ArgExclusion{{Arg: "fullnameOverride", Reason: "the module names the release after the component"}},
			Exclusions:  []ArgExclusion{{Arg: "env", Reason: "fixture: superseded"}},
		},
	}}}
	green, err := buildSourcesAccounting("kubernetes", operatorCensus("1.0.0"), spec, manifests, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(green.Findings) != 0 {
		t.Fatalf("green fixture still has findings:\n%s", strings.Join(findingDetails(green), "\n"))
	}
	k := green.Kinds[0]
	if !k.Accounted() || k.MatchedArgs != 1 || k.MappedArgs != 1 || k.ModuleOwnedArgs != 1 || k.ExcludedArgs != 1 {
		t.Errorf("green kind: %+v", k)
	}
	if len(green.Sources) != 1 || green.Sources[0] != operatorChart+"@1.0.0" || green.Lane != LaneSources {
		t.Errorf("sources %v lane %q", green.Sources, green.Lane)
	}
}

func TestSourcesAccounting_StalePinAndMissingDefinition(t *testing.T) {
	spec := map[string]KubernetesSpecCensus{"KubernetesOperatorFixture": operatorSpec(t)}

	stale, err := buildSourcesAccounting("kubernetes", operatorCensus("1.1.0"), spec, nil, storeOf(t, operatorValues(t, "1.0.0")), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !containsLine(findingDetails(stale), "stale pin: helm_release.operator installs "+operatorChart+"@1.1.0, but the store holds "+operatorChart+"@1.0.0", "make generate-kubernetes-schemas") {
		t.Errorf("no stale-pin finding:\n%s", strings.Join(findingDetails(stale), "\n"))
	}

	missing, err := buildSourcesAccounting("kubernetes", operatorCensus("1.0.0"), spec, nil, &upstreamschemas.Store{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !containsLine(findingDetails(missing), "whose values are not in the store") {
		t.Errorf("no missing-definition finding:\n%s", strings.Join(findingDetails(missing), "\n"))
	}
}

func TestSourcesAccounting_NotMeasuredAndUnusedDefinitions(t *testing.T) {
	census := []KindSource{{Kind: "KubernetesCoreFixture", NotMeasured: kubernetesCoreReason}}
	acc, err := buildSourcesAccounting("kubernetes", census, map[string]KubernetesSpecCensus{}, nil, storeOf(t, operatorValues(t, "1.0.0")), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := findingDetails(acc)
	if !containsLine(lines, "kind:KubernetesCoreFixture", "not measured: "+kubernetesCoreReason) {
		t.Errorf("no not-measured finding:\n%s", strings.Join(lines, "\n"))
	}
	if acc.Kinds[0].Accounted() || acc.Kinds[0].NotMeasured == "" {
		t.Errorf("a kind that is not measured is never at total accounting: %+v", acc.Kinds[0])
	}
	if !containsLine(lines, "definition:"+operatorChart+"@1.0.0", "no kind is measured against it") {
		t.Errorf("an unused stored definition must be a finding:\n%s", strings.Join(lines, "\n"))
	}
}

func TestSourcesAccounting_UnresolvedReleaseNeedsAnExternalJudgment(t *testing.T) {
	census := []KindSource{{Kind: "KubernetesHelmFixture", Releases: []ReleaseSource{{Label: "this", Unresolved: "the chart is the user's choice"}}}}
	spec := map[string]KubernetesSpecCensus{"KubernetesHelmFixture": CollectKubernetesSpecCensus(fixtureSpec(t, map[string][]fixtureField{"Spec": {str("chart", "chart")}}, nil), false)}

	acc, err := buildSourcesAccounting("kubernetes", census, spec, nil, &upstreamschemas.Store{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !containsLine(findingDetails(acc), "helm_release.this is not measured: the chart is the user's choice", `"release:this"`) {
		t.Errorf("no unresolved-release finding:\n%s", strings.Join(findingDetails(acc), "\n"))
	}

	manifests := map[string]*Manifest{"KubernetesHelmFixture": {Resources: map[string]*ResourceManifest{
		"release:this": {External: "installs whatever chart its user names; no upstream is fixed"},
	}}}
	judged, err := buildSourcesAccounting("kubernetes", census, spec, manifests, &upstreamschemas.Store{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(judged.Findings) != 0 {
		t.Errorf("an external judgment is the whole judgment:\n%s", strings.Join(findingDetails(judged), "\n"))
	}
}

const ruleCRD = `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  group: monitoring.example.com
  names:
    kind: Rule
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
                for:
                  type: string
                keep_firing_for:
                  type: string
                labels:
                  type: object
                  additionalProperties:
                    type: array
                    items:
                      type: string
            status:
              type: object
              properties:
                ready:
                  type: boolean
`

// A projection kind matches on JSON keys exactly: a CEL-reserved name held
// by json_name, a snake_case upstream key, a list-valued map whose wrapper
// is no segment upstream, and an envelope field (the object's name) with no
// counterpart in the custom resource's spec.
func TestSourcesAccounting_ProjectionMatchesOnJSONKeys(t *testing.T) {
	listValued := &descriptorpb.FieldOptions{}
	proto.SetExtension(listValued, options.E_KubernetesListValuedMap, true)
	objectName := &descriptorpb.FieldOptions{}
	proto.SetExtension(objectName, options.E_KubernetesObjectMetadata, options.KubernetesObjectMetadataField_object_name)

	md := fixtureSpec(t, map[string][]fixtureField{
		"Spec": {
			str("for_duration", "for"),
			str("keep_firing_for", "keep_firing_for"),
			{name: "name", jsonName: "name", typ: descriptorpb.FieldDescriptorProto_TYPE_STRING, opts: objectName},
		},
		"Values": {{name: "values", jsonName: "values", typ: descriptorpb.FieldDescriptorProto_TYPE_STRING, repeated: true}},
	}, map[string][2]fixtureField{
		"Spec": {
			{name: "labels", jsonName: "labels", opts: listValued},
			{name: "value", jsonName: "value", typ: descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, message: "Values"},
		},
	})
	census := CollectKubernetesSpecCensus(md, true)
	if census.Leaves["spec.labels.values"] != "spec.labels" || census.Leaves["spec.for_duration"] != "spec.for" {
		t.Fatalf("census: %v", census.Leaves)
	}
	if len(census.WithoutCounterpart) != 1 || census.WithoutCounterpart[0] != "spec.name" {
		t.Fatalf("the envelope's name field has no upstream counterpart: %v", census.WithoutCounterpart)
	}

	pin := mustPin(t, "served:fixture@1")
	store := storeOf(t, upstreamschemas.Header(pin, upstreamschemas.CRD, nil)+ruleCRD)
	acc, err := buildSourcesAccounting("kubernetes", []KindSource{{
		Kind:       "KubernetesRuleFixture",
		Projection: &ProjectionSource{Group: "monitoring.example.com", Version: "v1", Kind: "Rule"},
	}}, map[string]KubernetesSpecCensus{"KubernetesRuleFixture": census}, nil, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(acc.Findings) != 0 {
		t.Fatalf("projection should be at total accounting:\n%s", strings.Join(findingDetails(acc), "\n"))
	}
	if k := acc.Kinds[0]; k.TotalArgs != 3 || k.MatchedArgs != 3 {
		t.Errorf("kind: %+v", k)
	}
}

// A projection kind whose spec misses a field its stored definition serves is
// red, keyed projection:<Kind>, and the gate never accepts that key from the
// baseline: coverage of a mirrored definition is closed in the change that
// stores it (the mirror test holds only types and presence).
func TestSourcesAccounting_ProjectionGapIsNeverBaselined(t *testing.T) {
	md := fixtureSpec(t, map[string][]fixtureField{
		"Spec": {str("for_duration", "for")},
	}, nil)
	census := CollectKubernetesSpecCensus(md, true)
	pin := mustPin(t, "served:fixture@1")
	store := storeOf(t, upstreamschemas.Header(pin, upstreamschemas.CRD, nil)+ruleCRD)
	acc, err := buildSourcesAccounting("kubernetes", []KindSource{{
		Kind:       "KubernetesRuleFixture",
		Projection: &ProjectionSource{Group: "monitoring.example.com", Version: "v1", Kind: "Rule"},
	}}, map[string]KubernetesSpecCensus{"KubernetesRuleFixture": census}, nil, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(acc.Findings) == 0 {
		t.Fatal("a served field the spec does not model must be a finding")
	}
	for _, f := range acc.Findings {
		if f.BaselineKey != ProjectionKeyPrefix+"KubernetesRuleFixture" {
			t.Errorf("finding keyed %q, want the projection key: %s", f.BaselineKey, f.Detail)
		}
	}
	res := Gate(acc.Findings, map[string]bool{ProjectionKeyPrefix + "KubernetesRuleFixture": true})
	if len(res.NewFindings) != len(acc.Findings) {
		t.Errorf("a listed projection key must not hide its findings: %+v", res)
	}
	path := filepath.Join(t.TempDir(), "baseline.yaml")
	if err := WriteBaseline(path, acc.Findings); err != nil {
		t.Fatal(err)
	}
	if set, err := LoadBaseline(path); err != nil || len(set) != 0 {
		t.Errorf("a projection key must never be written to the baseline: %v %v", set, err)
	}
}

func TestSourcesAccounting_ProjectionPinFollowsItsInstaller(t *testing.T) {
	md := fixtureSpec(t, map[string][]fixtureField{"Spec": {str("for_duration", "for"), str("keep_firing_for", "keep_firing_for"), str("labels", "labels")}}, nil)
	census := map[string]KubernetesSpecCensus{"KubernetesRuleFixture": CollectKubernetesSpecCensus(md, true)}
	template := "https://example.com/releases/download/{{version}}/crds.yaml"
	stored := mustPin(t, "bundle:"+template+"@v1.0.0")
	store := storeOf(t, upstreamschemas.Header(stored, upstreamschemas.CRD, nil)+ruleCRD)

	kinds := func(installerFetches string) []KindSource {
		return []KindSource{
			{Kind: "KubernetesRuleFixture", Projection: &ProjectionSource{Group: "monitoring.example.com", Version: "v1", Kind: "Rule", Installer: "KubernetesRuleCrds"}},
			{Kind: "KubernetesRuleCrds", NotMeasured: "fixture installer", Fetches: []string{installerFetches}},
		}
	}
	inSync, err := buildSourcesAccounting("kubernetes", kinds("https://example.com/releases/download/v1.0.0/crds.yaml"), census, nil, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if containsLine(findingDetails(inSync), "stale pin") {
		t.Errorf("in-sync installer reported stale:\n%s", strings.Join(findingDetails(inSync), "\n"))
	}
	moved, err := buildSourcesAccounting("kubernetes", kinds("https://example.com/releases/download/v1.1.0/crds.yaml"), census, nil, store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !containsLine(findingDetails(moved), "projection:KubernetesRuleFixture", "stale pin: KubernetesRuleCrds fetches bundle:"+template+"@v1.1.0", "@v1.0.0") {
		t.Errorf("moved installer not reported:\n%s", strings.Join(findingDetails(moved), "\n"))
	}
}

func TestTemplateVersion(t *testing.T) {
	v, ok := templateVersion("https://x/{{version}}/a.yaml", "https://x/1.30.3/a.yaml")
	if !ok || v != "1.30.3" {
		t.Errorf("got %q %v", v, ok)
	}
	if _, ok := templateVersion("https://x/{{version}}/a.yaml", "https://y/1.30.3/a.yaml"); ok {
		t.Error("matched another URL")
	}
}

// budgetCRD serves an IntOrString (maxUnavailable) and a Quantity a CRD
// spells as an int-or-string carrying the Quantity grammar (sizeLimit).
const budgetCRD = `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  group: policy.example.com
  names:
    kind: Budget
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
                maxUnavailable:
                  anyOf:
                    - type: integer
                    - type: string
                  x-kubernetes-int-or-string: true
                sizeLimit:
                  anyOf:
                    - type: integer
                    - type: string
                  pattern: ^(\+|-)?(([0-9]+(\.[0-9]*)?)|(\.[0-9]+))(([KMGTPE]i)|[numkMGTPE]|([eE](\+|-)?(([0-9]+(\.[0-9]*)?)|(\.[0-9]+))))?$
                  x-kubernetes-int-or-string: true
`

// A string field an upstream IntOrString reaches must carry the
// kubernetes_int_or_string marker, or a manifest refuses the number
// Kubernetes takes there: red without it, green with it. A Quantity, which a
// CRD spells as an int-or-string with the Quantity grammar, is not one.
func TestSourcesAccounting_AnIntOrStringFieldCarriesTheMarker(t *testing.T) {
	marked := &descriptorpb.FieldOptions{}
	proto.SetExtension(marked, options.E_KubernetesIntOrString, true)
	accountWith := func(opts *descriptorpb.FieldOptions) Accounting {
		md := fixtureSpec(t, map[string][]fixtureField{"Spec": {
			{name: "max_unavailable", jsonName: "maxUnavailable", typ: descriptorpb.FieldDescriptorProto_TYPE_STRING, opts: opts},
			str("size_limit", "sizeLimit"),
		}}, nil)
		pin := mustPin(t, "served:fixture@1")
		store := storeOf(t, upstreamschemas.Header(pin, upstreamschemas.CRD, nil)+budgetCRD)
		acc, err := buildSourcesAccounting("kubernetes", []KindSource{{
			Kind:       "KubernetesBudgetFixture",
			Projection: &ProjectionSource{Group: "policy.example.com", Version: "v1", Kind: "Budget"},
		}}, map[string]KubernetesSpecCensus{"KubernetesBudgetFixture": CollectKubernetesSpecCensus(md, true)}, nil, store, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		return acc
	}

	red := accountWith(nil)
	if k := red.Kinds[0]; k.Accounted() || strings.Join(k.UnmarkedIntOrString, ",") != "spec.max_unavailable" {
		t.Fatalf("an unmarked IntOrString field is a gap: %+v", k)
	}
	if !containsLine(findingDetails(red), "spec.max_unavailable takes a Kubernetes IntOrString but is a plain string") {
		t.Errorf("findings:\n%s", strings.Join(findingDetails(red), "\n"))
	}

	green := accountWith(marked)
	if len(green.Findings) != 0 || !green.Kinds[0].Accounted() {
		t.Errorf("a marked field is at total accounting:\n%s", strings.Join(findingDetails(green), "\n"))
	}
}
