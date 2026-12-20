package module

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	v1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodbrestore/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

// TestEnginesNameTheSameRun proves both engines name a restore run the same
// way: the Terraform module's planned object (a real `tofu plan` of iac/tf)
// carries the name and spec Object renders. The name hashes the spec, so a
// difference in how either engine encodes it would make one engine start a
// new run on every apply. kubectl_manifest plans with no cluster:
// MONGODB_TF_PARITY=1 with tofu on PATH.
func TestEnginesNameTheSameRun(t *testing.T) {
	if os.Getenv("MONGODB_TF_PARITY") != "1" {
		t.Skip("set MONGODB_TF_PARITY=1 (with tofu on PATH) to compare the engines' runs")
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "e2e", "manifest.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	jsonBytes, err := yaml.YAMLToJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	manifest := &v1.KubernetesMongodbRestore{}
	if err := protojson.Unmarshal(jsonBytes, manifest); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	sources, _ := filepath.Glob(filepath.Join("..", "..", "tf", "*.tf"))
	for _, source := range sources {
		if filepath.Base(source) == "backend.tf" {
			continue
		}
		body, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(source)), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := generators.WriteVarFile(manifest, filepath.Join(dir, "terraform.tfvars")); err != nil {
		t.Fatal(err)
	}
	tofu(t, dir, "init", "-input=false", "-backend=false")
	tofu(t, dir, "plan", "-input=false", "-out=plan.bin")
	var plan struct {
		PlannedValues struct {
			RootModule struct {
				Resources []struct {
					Values map[string]interface{} `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"planned_values"`
	}
	if err := json.Unmarshal(tofu(t, dir, "show", "-json", "plan.bin"), &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.PlannedValues.RootModule.Resources) != 1 {
		t.Fatalf("planned %d resources, want the one run", len(plan.PlannedValues.RootModule.Resources))
	}
	var object struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(plan.PlannedValues.RootModule.Resources[0].Values["yaml_body"].(string)), &object); err != nil {
		t.Fatal(err)
	}
	obj, err := Object(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if object.Metadata.Name != obj.Name {
		t.Errorf("run name: terraform %q, pulumi %q", object.Metadata.Name, obj.Name)
	}
	t.Logf("both engines name the run %q", obj.Name)
}

func tofu(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("tofu", append(args, "-no-color")...)
	cmd.Dir = dir
	// The provider wants a configuration even to plan; an unreachable host
	// satisfies it.
	cmd.Env = append(os.Environ(), "KUBE_HOST=https://127.0.0.1:1", "KUBE_TOKEN=parity", "KUBE_INSECURE=true")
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
