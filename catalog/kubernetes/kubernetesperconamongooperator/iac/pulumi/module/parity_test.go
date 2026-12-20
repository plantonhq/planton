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

	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	v1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesperconamongooperator/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/tofu/generators"
	"github.com/plantonhq/planton/shared"
	foreignkeyv1 "github.com/plantonhq/planton/shared/foreignkey/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"sigs.k8s.io/yaml"
)

// TestEnginesRenderTheSameRelease is the cross-engine parity proof: for each
// manifest, the chart values the Terraform module's helm_release plans (a
// real `tofu plan` of iac/tf, its values documents merged in order) must
// equal the values buildHelmValues renders, key by key, and the planned
// outputs must equal the exports. The two engines assemble the release with
// separate code (locals.tf and values.go); the Kubernetes-typed values reach
// both already in Kubernetes' spelling (specprojection), and this is the
// guard that they install the same operator.
//
// The manifests are the kind's own e2e files plus two built here: every
// optional block present but empty (the try()/null trap), and the AKS
// identity arm with its pod label.
//
// It plans against a cluster (helm_crds.tf reads the CRDs already there for
// the ownership and never-downgrade checks), so it runs when asked:
// PSMDB_OPERATOR_TF_PARITY=1, with KUBE_CONFIG_PATH naming a cluster that
// holds no psmdb.percona.com CRDs from another owner, and `tofu` on PATH.
func TestEnginesRenderTheSameRelease(t *testing.T) {
	if os.Getenv("PSMDB_OPERATOR_TF_PARITY") != "1" {
		t.Skip("set PSMDB_OPERATOR_TF_PARITY=1 (with KUBE_CONFIG_PATH and tofu on PATH) to compare the engines' releases")
	}
	if os.Getenv("KUBE_CONFIG_PATH") == "" {
		t.Fatal("KUBE_CONFIG_PATH must name the cluster the plan reads")
	}
	pluginCache := t.TempDir()
	cases := map[string]*v1.KubernetesPerconaMongoOperator{
		"full surface (e2e/manifest.yaml)": manifestFile(t, filepath.Join("..", "..", "..", "e2e", "manifest.yaml")),
		"tuned-full":                       manifestFile(t, filepath.Join("..", "..", "..", "e2e", "scenarios", "tuned-full.yaml")),
		"minimal":                          manifestFile(t, filepath.Join("..", "..", "..", "e2e", "scenarios", "minimal.yaml")),
		"every block present, empty":       emptyBlocks(),
		"aks identity":                     aksIdentity(),
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		manifest := cases[name]
		t.Run(name, func(t *testing.T) {
			plan := terraformPlan(t, manifest, pluginCache)
			locals := initializeLocals(nil, &v1.KubernetesPerconaMongoOperatorIacInput{Target: manifest})
			want, err := buildHelmValues(locals)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("compared %d top-level chart values and %d outputs", len(want), len(plan.outputs))
			if got, want := normalized(t, plan.chartValues), normalized(t, want); got != want {
				t.Errorf("chart values differ:\nterraform: %s\npulumi:    %s", got, want)
			}
			exports := map[string]string{
				OpNamespace:          locals.Namespace,
				OpReleaseName:        locals.ReleaseName,
				OpServiceAccountName: locals.ServiceAccountName,
			}
			for output, value := range exports {
				if fmt.Sprint(plan.outputs[output]) != value {
					t.Errorf("output %s: terraform %q, pulumi %q", output, plan.outputs[output], value)
				}
			}
		})
	}
}

// TestServiceAccountNameFollowsTheChartsFullname pins the chart's fullname
// rule (_helpers.tpl "psmdb-operator.fullname") that names the operator's
// ServiceAccount; locals.tf computes the same name for the Terraform output.
func TestServiceAccountNameFollowsTheChartsFullname(t *testing.T) {
	long := strings.Repeat("a", 60)
	for release, want := range map[string]string{
		"mongo":                        "mongo-psmdb-operator",
		"psmdb-operator":               "psmdb-operator",
		"team-a-psmdb-operator":        "team-a-psmdb-operator",
		long:                           (long + "-psmdb-operator")[:63],
		strings.Repeat("b", 62):        strings.Repeat("b", 62),
		strings.Repeat("c", 48):        strings.Repeat("c", 48) + "-psmdb-operator",
		strings.Repeat("d", 49):        strings.Repeat("d", 49) + "-psmdb-operato",
		strings.Repeat("e", 62) + "-x": strings.Repeat("e", 62),
	} {
		if got := serviceAccountName(release); got != want {
			t.Errorf("release %q: got %q, want %q", release, got, want)
		}
	}
}

type plannedModule struct {
	chartValues map[string]interface{}
	outputs     map[string]interface{}
}

// terraformPlan plans iac/tf for the manifest and returns the release's
// merged chart values and the planned outputs.
func terraformPlan(t *testing.T, manifest *v1.KubernetesPerconaMongoOperator, pluginCache string) plannedModule {
	t.Helper()
	dir := t.TempDir()
	sources, err := filepath.Glob(filepath.Join("..", "..", "tf", "*.tf"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("the Terraform module's files: %v", err)
	}
	for _, source := range append(sources, filepath.Join("..", "..", "tf", ".terraform.lock.hcl")) {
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
	tofu(t, dir, pluginCache, "init", "-input=false", "-backend=false", "-lockfile=readonly")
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
	out := plannedModule{chartValues: map[string]interface{}{}, outputs: map[string]interface{}{}}
	for _, r := range plan.PlannedValues.RootModule.Resources {
		if r.Type != "helm_release" {
			continue
		}
		// The provider merges the documents in order with Helm -f semantics,
		// the same merge mergeMaps performs.
		for _, document := range r.Values["values"].([]interface{}) {
			values := map[string]interface{}{}
			if err := yaml.Unmarshal([]byte(document.(string)), &values); err != nil {
				t.Fatal(err)
			}
			out.chartValues = mergeMaps(out.chartValues, values)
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
	cmd.Env = append(os.Environ(), "TF_PLUGIN_CACHE_DIR="+pluginCache)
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

// ---- the manifests the test renders ---------------------------------------

// manifestFile reads one of the kind's e2e manifests.
func manifestFile(t *testing.T, path string) *v1.KubernetesPerconaMongoOperator {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jsonBytes, err := yaml.YAMLToJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	manifest := &v1.KubernetesPerconaMongoOperator{}
	if err := protojson.Unmarshal(jsonBytes, manifest); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return manifest
}

func literal(value string) *foreignkeyv1.StringValueOrRef {
	return &foreignkeyv1.StringValueOrRef{LiteralOrRef: &foreignkeyv1.StringValueOrRef_Value{Value: value}}
}

func parityManifest(spec *v1.KubernetesPerconaMongoOperatorSpec) *v1.KubernetesPerconaMongoOperator {
	return &v1.KubernetesPerconaMongoOperator{
		ApiVersion: "kubernetes.planton.dev/v1alpha1",
		Kind:       "KubernetesPerconaMongoOperator",
		Metadata:   &shared.CatalogObjectMetadata{Name: "parity"},
		Spec:       spec,
	}
}

// emptyBlocks sets every optional block with none of its scalars, the shape
// where a Terraform module that dereferences an unset attribute fails and
// where the two engines most easily disagree on what an empty block renders.
func emptyBlocks() *v1.KubernetesPerconaMongoOperator {
	return parityManifest(&v1.KubernetesPerconaMongoOperatorSpec{
		Namespace:          literal("parity"),
		Watch:              &v1.KubernetesPerconaMongoOperatorWatch{},
		Log:                &v1.KubernetesPerconaMongoOperatorLog{},
		Resources:          &kubernetes.KubernetesCoreV1ApiResourceRequirements{},
		Image:              &v1.KubernetesPerconaMongoOperatorImage{},
		Crds:               &v1.KubernetesPerconaMongoOperatorCrds{},
		ServiceAccount:     &v1.KubernetesPerconaMongoOperatorServiceAccount{},
		Rbac:               &v1.KubernetesPerconaMongoOperatorRbac{},
		PodSecurityContext: &kubernetes.KubernetesCoreV1ApiPodSecurityContext{},
		SecurityContext: &kubernetes.KubernetesCoreV1ApiSecurityContext{
			Capabilities:   &kubernetes.KubernetesCoreV1ApiCapabilities{},
			SeLinuxOptions: &kubernetes.KubernetesCoreV1ApiSELinuxOptions{},
			SeccompProfile: &kubernetes.KubernetesCoreV1ApiSeccompProfile{},
		},
		Affinity: &kubernetes.KubernetesCoreV1ApiAffinity{
			NodeAffinity:    &kubernetes.KubernetesCoreV1ApiNodeAffinity{},
			PodAffinity:     &kubernetes.KubernetesCoreV1ApiPodAffinity{},
			PodAntiAffinity: &kubernetes.KubernetesCoreV1ApiPodAntiAffinity{},
		},
		LivenessProbe:       &v1.KubernetesPerconaMongoOperatorProbe{},
		ReadinessProbe:      &v1.KubernetesPerconaMongoOperatorProbe{},
		Env:                 &v1.KubernetesPerconaMongoOperatorEnv{},
		PodDisruptionBudget: &v1.KubernetesPerconaMongoOperatorPodDisruptionBudget{},
	})
}

// aksIdentity is the Azure arm: the client and tenant annotations on the
// ServiceAccount and the webhook's pod label beside the spec's own.
func aksIdentity() *v1.KubernetesPerconaMongoOperator {
	tenant := "00000000-0000-0000-0000-000000000001"
	return parityManifest(&v1.KubernetesPerconaMongoOperatorSpec{
		Namespace: literal("parity"),
		WorkloadIdentity: &kubernetes.KubernetesWorkloadIdentity{
			Provider: &kubernetes.KubernetesWorkloadIdentity_Aks{Aks: &kubernetes.KubernetesWorkloadIdentityAks{
				ClientId: literal("00000000-0000-0000-0000-000000000002"),
				TenantId: &tenant,
			}},
		},
		PodLabels: map[string]string{"team": "data"},
	})
}
