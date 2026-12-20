package module

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	v1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodb/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

// TestEnginesRenderTheSameCluster is the cross-engine parity proof: for each
// manifest, the PerconaServerMongoDB the Terraform module plans (a real
// `tofu plan` of iac/tf) must equal the object Object renders, key by key,
// the readiness wait must be planned exactly when AwaitsReady says, and the
// planned outputs must equal Connection's. kubectl_manifest plans with no
// cluster (the provider gets an unreachable host), so it needs only `tofu`
// on PATH and the provider from the registry: MONGODB_TF_PARITY=1.
func TestEnginesRenderTheSameCluster(t *testing.T) {
	if os.Getenv("MONGODB_TF_PARITY") != "1" {
		t.Skip("set MONGODB_TF_PARITY=1 (with tofu on PATH) to compare the engines' clusters")
	}
	pluginCache := t.TempDir()
	e2e := filepath.Join("..", "..", "..", "e2e")
	cases := map[string]*v1.KubernetesMongodb{
		"full surface (e2e/manifest.yaml)": manifestFile(t, filepath.Join(e2e, "manifest.yaml")),
		"minimal":                          manifestFile(t, filepath.Join(e2e, "scenarios", "minimal.yaml")),
		"sharded":                          manifestFile(t, filepath.Join(e2e, "scenarios", "sharded.yaml")),
		"keyless gcs (preset 03)":          manifestFile(t, filepath.Join("..", "..", "..", "presets", "03-gke-replica-set-keyless-gcs-backups.yaml")),
		"paused":                           paused(t, manifestFile(t, filepath.Join(e2e, "scenarios", "minimal.yaml"))),
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		manifest := resolved(cases[name])
		t.Run(name, func(t *testing.T) {
			plan := terraformPlan(t, manifest, pluginCache)
			obj, err := Object(manifest)
			if err != nil {
				t.Fatal(err)
			}
			annotations := map[string]string{}
			for k, v := range obj.Annotations {
				if !strings.HasPrefix(k, "pulumi.com/") {
					annotations[k] = v
				}
			}
			metadata := map[string]interface{}{
				"name":       obj.Name,
				"namespace":  obj.Namespace,
				"labels":     obj.Labels,
				"finalizers": obj.Finalizers,
			}
			if len(annotations) > 0 {
				metadata["annotations"] = annotations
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
			_, pulumiAwaits := obj.Annotations["pulumi.com/waitFor"]
			if plan.awaits != pulumiAwaits || plan.awaits != AwaitsReady(manifest.GetSpec()) {
				t.Errorf("readiness wait: terraform %v, pulumi %v, AwaitsReady %v", plan.awaits, pulumiAwaits, AwaitsReady(manifest.GetSpec()))
			}
			c := Connection(manifest)
			exports := map[string]interface{}{
				OpNamespace:           c.Namespace,
				OpClusterName:         c.ClusterName,
				OpService:             c.Service,
				OpKubeEndpoint:        c.KubeEndpoint,
				OpReplicaSet:          c.ReplicaSet,
				OpPortForwardCommand:  c.PortForwardCommand,
				OpConnectionURI:       c.ConnectionURI,
				OpAdminPasswordSecret: map[string]interface{}{"name": c.UsersSecretName, "key": AdminPasswordKey},
			}
			for output, value := range exports {
				if normalized(t, plan.outputs[output]) != normalized(t, value) {
					t.Errorf("output %s: terraform %v, pulumi %v", output, plan.outputs[output], value)
				}
			}
			t.Logf("compared the object and %d outputs", len(exports))
		})
	}
}

type plannedCluster struct {
	object  map[string]interface{}
	awaits  bool
	outputs map[string]interface{}
}

// terraformPlan plans iac/tf for the manifest and returns the object its
// kubectl_manifest applies, whether it waits, and the planned outputs.
func terraformPlan(t *testing.T, manifest *v1.KubernetesMongodb, pluginCache string) plannedCluster {
	t.Helper()
	dir := t.TempDir()
	sources, err := filepath.Glob(filepath.Join("..", "..", "tf", "*.tf"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("the Terraform module's files: %v", err)
	}
	for _, source := range sources {
		if filepath.Base(source) == "backend.tf" {
			// A workstation's local backend; the plan needs none.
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
	out := plannedCluster{outputs: map[string]interface{}{}}
	for _, r := range plan.PlannedValues.RootModule.Resources {
		if r.Type != "kubectl_manifest" {
			continue
		}
		if err := yaml.Unmarshal([]byte(r.Values["yaml_body"].(string)), &out.object); err != nil {
			t.Fatal(err)
		}
		waits, _ := r.Values["wait_for"].([]interface{})
		out.awaits = len(waits) > 0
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
func manifestFile(t *testing.T, path string) *v1.KubernetesMongodb {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jsonBytes, err := yaml.YAMLToJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	manifest := &v1.KubernetesMongodb{}
	if err := protojson.Unmarshal(jsonBytes, manifest); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return manifest
}

// paused is a manifest with the cluster paused, which neither engine waits on.
func paused(t *testing.T, manifest *v1.KubernetesMongodb) *v1.KubernetesMongodb {
	t.Helper()
	manifest.Spec.Pause = true
	return manifest
}

// resolved stands in for the platform's reference resolution: every
// valueFrom in a scenario becomes a literal, as the module receives it.
func resolved(manifest *v1.KubernetesMongodb) *v1.KubernetesMongodb {
	raw, _ := protojson.Marshal(manifest)
	var doc map[string]interface{}
	_ = json.Unmarshal(raw, &doc)
	literalize(doc)
	raw, _ = json.Marshal(doc)
	out := &v1.KubernetesMongodb{}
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
