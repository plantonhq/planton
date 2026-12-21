package catalogkindreflect

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"gopkg.in/yaml.v3"

	"github.com/plantonhq/planton/shared/catalogkind"
)

// run_outcome is read by runners after an apply, so a declaration that names
// an output the kind does not have, or a status path its custom resource does
// not serve, would make every run of the kind read as unreadable. These rules
// hold each declaration to the kind's own outputs and to the definition of the
// custom resource it projects (the store the parity check reads).

func runOutcomeKinds() []catalogkind.CatalogKind {
	var kinds []catalogkind.CatalogKind
	for _, kind := range KindsList() {
		if RunOutcome(kind) != nil {
			kinds = append(kinds, kind)
		}
	}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i].Number() < kinds[j].Number() })
	return kinds
}

func TestRunOutcomeKindsArePinned(t *testing.T) {
	want := []string{"KubernetesMongodbRestore", "KubernetesMongodbBackup"}
	var got []string
	for _, kind := range runOutcomeKinds() {
		got = append(got, kind.String())
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("run_outcome kinds changed:\n want %v\n got  %v\n(a new run kind is read by the platform's runner: update this list deliberately)", want, got)
	}
}

func TestRunOutcomeDeclarationsAreComplete(t *testing.T) {
	for _, kind := range runOutcomeKinds() {
		meta, _ := KindMeta(kind)
		ro := meta.GetRunOutcome()
		if meta.GetKubernetesManifestProjection().GetKind() == "" {
			t.Errorf("%s declares a run outcome but projects no custom resource: the runner reads the projected object", kind)
		}
		if ro.GetStatePath() == "" || ro.GetReasonPath() == "" || ro.GetObjectNameOutput() == "" || ro.GetNamespaceOutput() == "" {
			t.Errorf("%s: run_outcome must name state_path, reason_path, object_name_output and namespace_output", kind)
		}
		if len(ro.GetSucceededStates()) == 0 || len(ro.GetFailedStates()) == 0 {
			t.Errorf("%s: run_outcome must name its succeeded and failed states", kind)
		}
		if ro.GetTimeoutSeconds() == 0 {
			t.Errorf("%s: run_outcome must bound the wait with timeout_seconds", kind)
		}
		seen := map[string]bool{}
		for _, s := range append(append([]string{}, ro.GetSucceededStates()...), ro.GetFailedStates()...) {
			if s == "" || seen[s] {
				t.Errorf("%s: run_outcome state %q is empty or listed twice (an empty state is in progress)", kind, s)
			}
			seen[s] = true
		}
	}
}

func TestRunOutcomeOutputsExist(t *testing.T) {
	for _, kind := range runOutcomeKinds() {
		ro := RunOutcome(kind)
		msg, err := NewInstance(kind)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		outputs := outputsDescriptor(msg.ProtoReflect().Descriptor())
		if outputs == nil {
			t.Fatalf("%s: no status.outputs message", kind)
		}
		for _, name := range []string{ro.GetObjectNameOutput(), ro.GetNamespaceOutput()} {
			if outputs.Fields().ByName(protoreflect.Name(name)) == nil {
				t.Errorf("%s: run_outcome names output %q, which %s does not have", kind, name, outputs.FullName())
			}
		}
	}
}

func outputsDescriptor(kind protoreflect.MessageDescriptor) protoreflect.MessageDescriptor {
	status := kind.Fields().ByName("status")
	if status == nil || status.Message() == nil {
		return nil
	}
	outputs := status.Message().Fields().ByName("outputs")
	if outputs == nil {
		return nil
	}
	return outputs.Message()
}

// The definitions store holds each projected custom resource's served schema
// under pkg/kubernetes/upstreamschemas/definitions/crds/<group>_<plural>.yaml.
func TestRunOutcomePathsExistInTheCustomResource(t *testing.T) {
	for _, kind := range runOutcomeKinds() {
		meta, _ := KindMeta(kind)
		proj := meta.GetKubernetesManifestProjection()
		group, version, _ := strings.Cut(proj.GetApiVersion(), "/")
		schema := servedSchema(t, group, version, proj.GetKind())
		ro := meta.GetRunOutcome()
		for _, path := range []string{ro.GetStatePath(), ro.GetReasonPath(), ro.GetWaitingReasonPath()} {
			if path == "" {
				continue
			}
			if !schemaHasPath(schema, strings.Split(path, ".")) {
				t.Errorf("%s: run_outcome path %q is not served by %s %s", kind, path, proj.GetApiVersion(), proj.GetKind())
			}
		}
	}
}

type crdDoc struct {
	Spec struct {
		Group string `yaml:"group"`
		Names struct {
			Kind string `yaml:"kind"`
		} `yaml:"names"`
		Versions []struct {
			Name   string `yaml:"name"`
			Schema struct {
				OpenAPIV3Schema map[string]any `yaml:"openAPIV3Schema"`
			} `yaml:"schema"`
		} `yaml:"versions"`
	} `yaml:"spec"`
}

func servedSchema(t *testing.T, group, version, kind string) map[string]any {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "kubernetes", "upstreamschemas", "definitions", "crds", group+"_*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no definitions for group %s: %v", group, err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc crdDoc
		if err := yaml.Unmarshal(raw, &doc); err != nil || doc.Spec.Names.Kind != kind {
			continue
		}
		for _, v := range doc.Spec.Versions {
			if v.Name == version {
				return v.Schema.OpenAPIV3Schema
			}
		}
	}
	t.Fatalf("no served schema for %s/%s %s", group, version, kind)
	return nil
}

func schemaHasPath(schema map[string]any, path []string) bool {
	node := schema
	for _, part := range path {
		props, _ := node["properties"].(map[string]any)
		next, ok := props[part].(map[string]any)
		if !ok {
			return false
		}
		node = next
	}
	return true
}
