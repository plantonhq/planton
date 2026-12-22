package module

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"

	v1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodbbackup/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

// TestEnginesRenderTheSameBackup is the cross-engine parity proof: for each
// manifest, the PerconaServerMongoDBBackup the Terraform module plans (a real
// `tofu plan` of iac/tf) must equal the object the Pulumi module applies
// (render), key by key, with the finalizers written only
// when the manifest lists one; the spec tracker that replaces the backup on
// a spec change must hold the hash of exactly the object's spec (so a
// finalizer change never replaces it); and the planned outputs must equal the
// Pulumi exports, and both must delete it in the background. kubectl_manifest plans with no cluster (the provider gets
// an unreachable host): MONGODB_TF_PARITY=1 with tofu on PATH.
func TestEnginesRenderTheSameBackup(t *testing.T) {
	if os.Getenv("MONGODB_TF_PARITY") != "1" {
		t.Skip("set MONGODB_TF_PARITY=1 (with tofu on PATH) to compare the engines' backups")
	}
	pluginCache := t.TempDir()
	root := filepath.Join("..", "..", "..")
	cases := map[string]string{
		"full surface (e2e/manifest.yaml)":        filepath.Join(root, "e2e", "manifest.yaml"),
		"minimal, no finalizer":                   filepath.Join(root, "e2e", "scenarios", "minimal.yaml"),
		"delete from storage (preset 02)":         filepath.Join(root, "presets", "02-physical-delete-from-storage.yaml"),
		"before a change, references (preset 01)": filepath.Join(root, "presets", "01-before-a-change.yaml"),
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		manifest := resolved(manifestFile(t, cases[name]))
		t.Run(name, func(t *testing.T) {
			plan := terraformPlan(t, manifest, pluginCache)
			obj, err := render(manifest)
			if err != nil {
				t.Fatal(err)
			}
			metadata := map[string]interface{}{
				"name":      obj.Name,
				"namespace": obj.Namespace,
				"labels":    obj.Labels,
			}
			if len(obj.Finalizers) > 0 {
				metadata["finalizers"] = obj.Finalizers
			}
			want := map[string]interface{}{
				"apiVersion": obj.APIVersion,
				"kind":       obj.Kind,
				"metadata":   metadata,
				"spec":       obj.Spec,
			}
			if got, want := normalized(t, plan.object), normalized(t, want); got != want {
				t.Errorf("objects differ:\nterraform: %s\npulumi:    %s", got, want)
			}
			if obj.Name != manifest.GetMetadata().GetName() {
				t.Errorf("the backup is named %q, want the resource's name %q", obj.Name, manifest.GetMetadata().GetName())
			}
			spec, _ := plan.object["spec"].(map[string]interface{})
			if _, ok := spec["finalizers"]; ok {
				t.Error("the finalizers landed in the custom resource's spec")
			}
			if pulumiPolicy := obj.Annotations[deletionPolicyAnnotation]; plan.deleteCascade != "Background" || pulumiPolicy != "background" {
				t.Errorf("the delete is terraform %q, pulumi %q; a foreground delete leaves the operator's delete finalizer stuck", plan.deleteCascade, pulumiPolicy)
			}
			if plan.specRevision == "" {
				t.Error("the spec tracker is not planned")
			}
			exports := map[string]interface{}{
				OpBackupName: obj.Name,
				OpNamespace:  obj.Namespace,
			}
			for output, value := range exports {
				if normalized(t, plan.outputs[output]) != normalized(t, value) {
					t.Errorf("output %s: terraform %v, pulumi %v", output, plan.outputs[output], value)
				}
			}
		})
	}

	t.Run("a finalizer change keeps the spec tracker", func(t *testing.T) {
		without := resolved(manifestFile(t, cases["minimal, no finalizer"]))
		with := resolved(manifestFile(t, cases["minimal, no finalizer"]))
		with.Spec.Finalizers = []string{"percona.com/delete-backup"}
		if a, b := terraformPlan(t, without, pluginCache).specRevision, terraformPlan(t, with, pluginCache).specRevision; a != b {
			t.Errorf("adding the delete finalizer changed the spec tracker (%s -> %s): it would replace the backup", a, b)
		}
	})
	t.Run("a spec change moves the spec tracker", func(t *testing.T) {
		before := resolved(manifestFile(t, cases["minimal, no finalizer"]))
		after := resolved(manifestFile(t, cases["minimal, no finalizer"]))
		after.Spec.CompressionType = "zstd"
		if a, b := terraformPlan(t, before, pluginCache).specRevision, terraformPlan(t, after, pluginCache).specRevision; a == b {
			t.Error("changing compressionType left the spec tracker unchanged: the backup would not be retaken")
		}
	})
}

type plannedBackup struct {
	object        map[string]interface{}
	deleteCascade string
	specRevision  string
	outputs       map[string]interface{}
}

// terraformPlan plans iac/tf for the manifest and returns the object its
// kubectl_manifest applies, the spec tracker's input, and the planned
// outputs.
func terraformPlan(t *testing.T, manifest *v1.KubernetesMongodbBackup, pluginCache string) plannedBackup {
	t.Helper()
	dir := t.TempDir()
	sources, err := filepath.Glob(filepath.Join("..", "..", "tf", "*.tf"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("the Terraform module's files: %v", err)
	}
	for _, source := range sources {
		if filepath.Base(source) == "backend.tf" {
			continue
		}
		raw, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(source)), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := generators.WriteVarFile(manifest, filepath.Join(dir, "terraform.tfvars")); err != nil {
		t.Fatal(err)
	}
	tofu(t, dir, pluginCache, "init", "-input=false", "-backend=false")
	tofu(t, dir, pluginCache, "plan", "-input=false", "-out=plan.bin")
	var plan struct {
		PlannedValues struct {
			Outputs map[string]struct {
				Value interface{} `json:"value"`
			} `json:"outputs"`
			RootModule struct {
				Resources []struct {
					Type   string                 `json:"type"`
					Values map[string]interface{} `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"planned_values"`
	}
	if err := json.Unmarshal(tofu(t, dir, pluginCache, "show", "-json", "plan.bin"), &plan); err != nil {
		t.Fatal(err)
	}
	out := plannedBackup{outputs: map[string]interface{}{}}
	for _, r := range plan.PlannedValues.RootModule.Resources {
		switch r.Type {
		case "kubectl_manifest":
			if err := yaml.Unmarshal([]byte(r.Values["yaml_body"].(string)), &out.object); err != nil {
				t.Fatal(err)
			}
			out.deleteCascade, _ = r.Values["delete_cascade"].(string)
		case "terraform_data":
			out.specRevision = fmt.Sprintf("%v", r.Values["input"])
		}
	}
	for name, o := range plan.PlannedValues.Outputs {
		out.outputs[name] = o.Value
	}
	return out
}

func tofu(t *testing.T, dir, pluginCache string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("tofu", append(args, "-no-color")...)
	cmd.Dir = dir
	// kubectl_manifest plans with no cluster, but the provider still wants a
	// configuration; an unreachable host satisfies it.
	cmd.Env = append(os.Environ(), "TF_PLUGIN_CACHE_DIR="+pluginCache,
		"KUBE_HOST=https://127.0.0.1:1", "KUBE_TOKEN=parity", "KUBE_INSECURE=true")
	out, err := cmd.Output()
	if err != nil {
		stderr := ""
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr = string(exitErr.Stderr)
		}
		t.Fatalf("tofu %v: %v\n%s\n%s", args, err, out, stderr)
	}
	return out
}

// normalized is a value's canonical JSON, so integers and floats, and key
// order, never read as differences.
func normalized(t *testing.T, value interface{}) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var generic interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatal(err)
	}
	canonical, _ := json.Marshal(generic)
	return string(canonical)
}

// manifestFile reads one of the kind's manifests.
func manifestFile(t *testing.T, path string) *v1.KubernetesMongodbBackup {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jsonBytes, err := yaml.YAMLToJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	manifest := &v1.KubernetesMongodbBackup{}
	if err := protojson.Unmarshal(jsonBytes, manifest); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return manifest
}

// resolved stands in for the platform's reference resolution: every
// valueFrom in a manifest becomes a literal, as the module receives it.
func resolved(manifest *v1.KubernetesMongodbBackup) *v1.KubernetesMongodbBackup {
	raw, _ := protojson.Marshal(manifest)
	var doc map[string]interface{}
	_ = json.Unmarshal(raw, &doc)
	literalize(doc)
	raw, _ = json.Marshal(doc)
	out := &v1.KubernetesMongodbBackup{}
	_ = protojson.Unmarshal(raw, out)
	return out
}

func literalize(v interface{}) {
	switch node := v.(type) {
	case map[string]interface{}:
		for k, child := range node {
			if m, ok := child.(map[string]interface{}); ok {
				if ref, ok := m["valueFrom"].(map[string]interface{}); ok {
					node[k] = map[string]interface{}{"value": fmt.Sprintf("%v", ref["name"])}
					continue
				}
			}
			literalize(child)
		}
	case []interface{}:
		for _, child := range node {
			literalize(child)
		}
	}
}
