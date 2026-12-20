//go:build !codegen
// +build !codegen

package providerparity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	testcatalogkindgenericv1alpha1 "github.com/plantonhq/planton/catalog/_test/testcatalogkindgeneric/v1alpha1"
	"github.com/zclconf/go-cty/cty"
)

// specOf is var.spec as specInputValue builds it: every field present, null
// unless the spec's proto default sets it.
func specOf(fields map[string]string, unset ...string) cty.Value {
	attrs := map[string]cty.Value{}
	for _, name := range unset {
		attrs[name] = cty.NullVal(cty.DynamicPseudoType)
	}
	for name, v := range fields {
		attrs[name] = cty.StringVal(v)
	}
	if len(attrs) == 0 {
		return cty.EmptyObjectVal
	}
	return cty.ObjectVal(attrs)
}

type wantSource struct {
	label string
	pin   string // the complete pin's text form; "" when unresolved
	// unresolved is a substring the Unresolved reason must contain; "" when
	// the source must resolve.
	unresolved string
}

// TestKubernetesSourceModules drives the reader against fixture modules,
// one per shape the catalog's modules use.
func TestKubernetesSourceModules(t *testing.T) {
	cases := []struct {
		dir      string
		spec     cty.Value
		releases []wantSource
		crds     []wantSource
	}{
		{
			dir:  "standard",
			spec: specOf(nil, "namespace", "chart_version"),
			releases: []wantSource{{label: "operator",
				pin: "chart:https://open-telemetry.github.io/opentelemetry-helm-charts/opentelemetry-operator@0.120.0"}},
		},
		{
			dir:  "spec_defaults",
			spec: specOf(map[string]string{"chart_version": "1.4.0"}, "app_version"),
			releases: []wantSource{
				{label: "from_proto_default", pin: "chart:https://charts.example.com/proto-default@1.4.0"},
				{label: "from_variable_default", pin: "chart:https://charts.example.com/variable-default@2.0.0"},
			},
		},
		{
			dir:  "oci",
			spec: specOf(nil),
			releases: []wantSource{
				{label: "controller", pin: "chart:oci://ghcr.io/actions/actions-runner-controller-charts/gha-runner-scale-set-controller@v0.14.2"},
				{label: "full_reference", pin: "chart:oci://registry.example.com/charts/thing@2.0.1"},
			},
		},
		{
			dir:  "interpolated_repo",
			spec: specOf(nil),
			releases: []wantSource{{label: "flink_operator",
				pin: "chart:https://downloads.apache.org/flink/flink-kubernetes-operator-1.15.0/flink-kubernetes-operator@1.15.0"}},
		},
		{
			dir:      "generic_helm",
			spec:     specOf(nil, "repo", "chart", "version"),
			releases: []wantSource{{label: "helm_release", unresolved: "the chart is the user's choice: `var.spec.chart` has no default"}},
			crds:     []wantSource{{unresolved: "the user's choice: `var.spec.repo` has no default"}},
		},
		{
			dir:  "multiple_releases",
			spec: specOf(nil, "version"),
			releases: []wantSource{
				{label: "base", pin: "chart:https://blob.istio.io/istio-release/charts/base@1.30.3"},
				{label: "istiod", pin: "chart:https://blob.istio.io/istio-release/charts/istiod@1.30.3"},
			},
		},
		{
			dir:      "crds_chart",
			spec:     specOf(nil, "chart_version", "crds"),
			releases: []wantSource{{label: "solr_operator", pin: "chart:https://solr.apache.org/charts/solr-operator@0.9.1"}},
			crds:     []wantSource{{pin: "chart:https://solr.apache.org/charts/solr-operator@0.9.1"}},
		},
		{
			dir:  "crds_bundle",
			spec: specOf(nil, "version"),
			crds: []wantSource{
				{pin: "bundle:https://raw.githubusercontent.com/example/substrate/{{version}}/crds/workerpools.yaml@v1.0.1"},
				{pin: "bundle:https://raw.githubusercontent.com/example/substrate/{{version}}/crds/sandboxconfigs.yaml@v1.0.1"},
				{unresolved: `bundle URL "https://example.com/static/crds.yaml" does not name {{version}}`},
			},
		},
		{
			dir:  "unevaluable",
			spec: specOf(nil),
			releases: []wantSource{
				{label: "from_data_source", unresolved: "`local.chart_version` is not known: `data.http.index.response_body` is known only when Terraform applies the module"},
				{label: "from_unknown_function", unresolved: "`local.pinned` is not known: `local.pinned` does not evaluate (Call to unknown function"},
				{label: "unpinned", unresolved: "the release pins no version"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.dir, func(t *testing.T) {
			module, err := loadTFModule(filepath.Join("testdata", "kubernetes_sources", tc.dir))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			eval := newModuleEval(module, tc.spec)
			releases := eval.releases()
			if len(releases) != len(tc.releases) {
				t.Fatalf("got %d releases %+v, want %d", len(releases), releases, len(tc.releases))
			}
			for i, want := range tc.releases {
				got := releases[i]
				if got.Label != want.label {
					t.Errorf("release %d: label %q, want %q", i, got.Label, want.label)
				}
				checkSource(t, got.Label, got.Chart.String(), got.Unresolved, want)
			}
			crds := eval.crdInstalls()
			if len(crds) != len(tc.crds) {
				t.Fatalf("got %d CRD installs %+v, want %d", len(crds), crds, len(tc.crds))
			}
			for i, want := range tc.crds {
				checkSource(t, "helm_crds_args", crds[i].Pin.String(), crds[i].Unresolved, want)
			}
		})
	}
}

func checkSource(t *testing.T, label, pin, unresolved string, want wantSource) {
	t.Helper()
	if want.unresolved == "" {
		if unresolved != "" || pin != want.pin {
			t.Errorf("%s: got pin %q (unresolved %q), want %q", label, pin, unresolved, want.pin)
		}
		return
	}
	if !strings.Contains(unresolved, want.unresolved) {
		t.Errorf("%s: unresolved %q, want it to contain %q", label, unresolved, want.unresolved)
	}
}

// TestKubernetesSourceFetches reads every `data "http"` URL: once per
// for_each or count instance, deduplicated and sorted, an empty count
// fetching nothing, and an unevaluable URL named with its reason.
func TestKubernetesSourceFetches(t *testing.T) {
	module, err := loadTFModule(filepath.Join("testdata", "kubernetes_sources", "fetches"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	fetches, unresolved := newModuleEval(module, specOf(nil, "version")).fetches()
	want := []string{
		"https://charts.example.com/0/index.yaml",
		"https://github.com/example/project/releases/download/v1.4.0/crds/a.yaml",
		"https://github.com/example/project/releases/download/v1.4.0/crds/b.yaml",
		"https://github.com/example/project/releases/download/v1.4.0/standard-install.yaml",
		"https://registry.example.com/token",
	}
	if strings.Join(fetches, "\n") != strings.Join(want, "\n") {
		t.Errorf("fetches:\n%s\nwant:\n%s", strings.Join(fetches, "\n"), strings.Join(want, "\n"))
	}
	if len(unresolved) != 1 || !strings.Contains(unresolved[0], "data.http.from_body: ") ||
		!strings.Contains(unresolved[0], "`data.http.token.response_body` is known only when Terraform applies the module") {
		t.Errorf("unresolved = %q, want one reason for data.http.from_body", unresolved)
	}
}

// TestKubernetesSourceObjects reads the built-in workload objects a module
// applies through typed resources, in file order; a Service is no workload
// object.
func TestKubernetesSourceObjects(t *testing.T) {
	module, err := loadTFModule(filepath.Join("testdata", "kubernetes_sources", "objects"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	var got []string
	for _, o := range module.objects {
		got = append(got, o.Resource+"."+o.Label+" "+o.APIVersion+" "+o.Kind)
	}
	want := []string{
		"kubernetes_deployment_v1.this apps/v1 Deployment",
		"kubernetes_job_v1.migrate batch/v1 Job",
		"kubernetes_job_v1.seed batch/v1 Job",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("objects:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestKubernetesSourceNotMeasuredReason words why a module with no upstream
// source is not measured.
func TestKubernetesSourceNotMeasuredReason(t *testing.T) {
	for dir, want := range map[string]string{
		"core_only":        kubernetesCoreReason,
		"custom_resources": "renders custom resources (kafka.strimzi.io/v1)",
	} {
		module, err := loadTFModule(filepath.Join("testdata", "kubernetes_sources", dir))
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if got := module.notMeasuredReason(nil); !strings.Contains(got, want) {
			t.Errorf("%s: reason %q, want it to contain %q", dir, got, want)
		}
	}
}

// TestKubernetesSourceSpecInput proves var.spec is the spec as defaulted for
// a manifest that sets nothing: scalar proto defaults set, typed; every other
// field, a nested message included, null.
func TestKubernetesSourceSpecInput(t *testing.T) {
	spec := &testcatalogkindgenericv1alpha1.TestCatalogKindGenericSpec{}
	v, err := specInputValue(spec.ProtoReflect())
	if err != nil {
		t.Fatal(err)
	}
	if got := v.GetAttr("string_field"); !got.RawEquals(cty.StringVal("default-string")) {
		t.Errorf("string_field = %#v, want the proto default", got)
	}
	if got := v.GetAttr("int32_field"); !got.RawEquals(cty.NumberIntVal(42)) {
		t.Errorf("int32_field = %#v, want 42", got)
	}
	if got := v.GetAttr("bool_field"); !got.RawEquals(cty.True) {
		t.Errorf("bool_field = %#v, want true", got)
	}
	for _, name := range []string{"string_no_default", "nested", "required_ref", "labels", "commands"} {
		if got := v.GetAttr(name); !got.IsNull() {
			t.Errorf("%s = %#v, want null", name, got)
		}
	}
}

// TestKubernetesSourceCensusLive runs the census over the real catalog and
// logs what it reads. It fails only on a Go error: what the census finds is
// the measurement, reported, not asserted here.
func TestKubernetesSourceCensusLive(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, catalogRoot)); err != nil {
		t.Skip("catalog source tree not present (bazel sandbox); runs under go test")
	}
	census, err := KubernetesSourceCensus(root)
	if err != nil {
		t.Fatalf("census: %v", err)
	}
	var releases, resolved, crds, crdsResolved, projections, notMeasured, fetches int
	var unresolved []string
	for _, ks := range census {
		for _, r := range ks.Releases {
			releases++
			if r.Unresolved == "" {
				resolved++
				t.Logf("release   %s/%s: %s", ks.Kind, r.Label, r.Chart)
			} else {
				unresolved = append(unresolved, ks.Kind+"/"+r.Label+": "+r.Unresolved)
			}
		}
		for _, c := range ks.CRDInstalls {
			crds++
			if c.Unresolved == "" {
				crdsResolved++
				t.Logf("crds      %s: %s", ks.Kind, c.Pin)
			} else {
				unresolved = append(unresolved, ks.Kind+" (helm_crds_args): "+c.Unresolved)
			}
		}
		if p := ks.Projection; p != nil {
			projections++
			t.Logf("projected %s: %s/%s %s, installed by %q", ks.Kind, p.Group, p.Version, p.Kind, p.Installer)
		}
		for _, url := range ks.Fetches {
			fetches++
			t.Logf("fetch     %s: %s", ks.Kind, url)
		}
		for _, u := range ks.FetchesUnresolved {
			unresolved = append(unresolved, ks.Kind+" (fetch): "+u)
		}
		if ks.NotMeasured != "" {
			notMeasured++
			t.Logf("not measured %s: %s", ks.Kind, ks.NotMeasured)
		}
	}
	for _, u := range unresolved {
		t.Logf("UNRESOLVED %s", u)
	}
	t.Logf("kinds %d; releases %d (%d resolved, %d unresolved); CRD installs %d (%d resolved); fetches %d; projections %d; not measured %d",
		len(census), releases, resolved, releases-resolved, crds, crdsResolved, fetches, projections, notMeasured)
}
