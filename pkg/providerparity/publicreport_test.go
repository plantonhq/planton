//go:build !codegen
// +build !codegen

package providerparity

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRenderPublicReport_Hermetic proves the renderer over the shared
// fixture: deterministic bytes, the honest claim language, the embedded
// generation parameters, both accounting directions surfaced, and proof
// status rendered only from the joined map.
func TestRenderPublicReport_Hermetic(t *testing.T) {
	spec, modules, schemas, manifests, ledger := accountingFixture()
	// Drop the fixture's deliberately-stale ledger rows: the render fixture
	// wants a clean breadth story.
	ledger = ledger[:1]
	acc := buildAccounting("gcp", spec, modules, schemas, "google", manifests, ledger, nil)
	rep := buildReport("gcp", spec, modules, schemas, nil)
	proofs := map[string]E2EProof{
		"TestWidget": {Green: true, Engines: []string{"pulumi", "terraform"}},
		"TestPlain":  {Green: true, Engines: []string{"pulumi"}},
	}

	page := RenderPublicReport(rep, acc, proofs)
	if page != RenderPublicReport(rep, acc, proofs) {
		t.Fatal("render is not deterministic")
	}

	params, err := ParseReportParams(page)
	if want := (ReportParams{Provider: "gcp", Lane: LaneTerraform, GASchema: "google"}); err != nil || params != want {
		t.Errorf("embedded parameters = %+v (%v), want %+v", params, err, want)
	}
	// The Terraform lane's line is unchanged byte for byte: every committed
	// page carries it.
	if !strings.Contains(page, "\n     parameters: provider=gcp ga-schema=google\n") {
		t.Error("the Terraform lane's parameters line changed shape")
	}

	for _, want := range []string{
		"GENERATED FILE -- DO NOT EDIT",
		"built for 100% Terraform parity",
		"`google@6.50.0`",
		// Green with both engines is proven; green with one is partial.
		"| TestWidget | 12 | 5 | 3 | 4 | 1 | ❌ | ✅ pulumi, terraform |",
		"| TestPlain | 1 | 0 | 0 | 0 | 2 | ❌ | partial: pulumi |",
		"### Composed (1)",
		"| `google_composed_thing` | covered by TestWidget's composed_thing field |",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("rendered page misses %q", want)
		}
	}
	if strings.Contains(page, "UNDISPOSITIONED") == (acc.DispositionTotals[""] == 0) {
		t.Errorf("undispositioned row rendered inconsistently with totals %v", acc.DispositionTotals)
	}
}

// TestRenderPublicReport_BaselineListsOnlyOwnSchemas proves the measurement
// baseline table is scoped to the page's own provider: the GA baseline and
// any schema this catalog's modules pin appear; schema artifacts committed
// for OTHER providers' catalogs never leak onto the page.
func TestRenderPublicReport_BaselineListsOnlyOwnSchemas(t *testing.T) {
	spec, modules, schemas, manifests, ledger := accountingFixture()
	ledger = ledger[:1]
	// A sibling catalog's artifact (loaded because schemas are loaded as a
	// set) and an unpinned secondary channel for our own provider: neither
	// is a yardstick for this page.
	schemas["aws"] = &Schema{Provider: "aws", Source: "hashicorp/aws", Version: "6.58.0"}
	schemas["google-beta"] = &Schema{Provider: "google-beta", Source: "hashicorp/google-beta", Version: "6.50.0"}
	acc := buildAccounting("gcp", spec, modules, schemas, "google", manifests, ledger, nil)
	rep := buildReport("gcp", spec, modules, schemas, nil)

	page := RenderPublicReport(rep, acc, nil)
	if !strings.Contains(page, "`google@6.50.0`") {
		t.Error("GA baseline schema missing from the measurement baseline table")
	}
	for _, leaked := range []string{"aws@6.58.0", "google-beta@6.50.0"} {
		if strings.Contains(page, leaked) {
			t.Errorf("unpinned schema %q leaked onto the page", leaked)
		}
	}

	// A pin admits the schema back: the beta channel returns to the table
	// the moment a module pins it.
	if modules[0].Pins == nil {
		modules[0].Pins = map[string]string{}
	}
	modules[0].Pins["google-beta"] = "~> 6.0"
	rep = buildReport("gcp", spec, modules, schemas, nil)
	if page := RenderPublicReport(rep, acc, nil); !strings.Contains(page, "`google-beta@6.50.0`") {
		t.Error("pinned secondary-channel schema missing from the measurement baseline table")
	}
}

// sourcesFixture is a small fabricated sources-lane accounting: one kind
// at total accounting and proven, one in debt with more gaps than the page
// lists, one not measured.
func sourcesFixture() (Accounting, map[string]E2EProof) {
	const chart = "chart:https://charts.example.com/widget-operator@1.2.3"
	const bundle = "bundle:https://example.com/releases/download/{{version}}/gadget.yaml@v0.4.0"
	var unaccounted []string
	for i := 0; i < sourcesGapListCap+5; i++ {
		unaccounted = append(unaccounted, fmt.Sprintf("values:widget-operator: setting%03d", i))
	}
	acc := Accounting{
		CloudProvider: "kubernetes",
		Lane:          LaneSources,
		Sources:       []string{bundle, chart, KubernetesCoreAPIPin("v1.37.1").String()},
		Kinds: []KindAccounting{
			{Kind: "KubernetesGadget", HasManifest: true, Sources: []string{bundle},
				TotalArgs: 10, MatchedArgs: 6, MappedArgs: 2, ModuleOwnedArgs: 1, ExcludedArgs: 1},
			{Kind: "KubernetesPlain", NotMeasured: "core kinds wait for the Kubernetes API their objects belong to | soon"},
			{Kind: "KubernetesSprocket", HasManifest: true, Sources: []string{chart},
				TotalArgs: 5, MatchedArgs: 3, DelegatedArgs: 2,
				DelegatedTo: []string{"KubernetesCoreV1ApiToleration", "PartialResources"}, WaitingOn: []string{"PartialResources"}},
			{Kind: "KubernetesWidget", HasManifest: true, Sources: []string{chart},
				TotalArgs: 80, MatchedArgs: 20, UnaccountedArgs: unaccounted,
				UncoveredSpecFields: []string{"spec.replicas"},
				SourceGaps:          []string{"stale pin: helm_release.widget installs widget-operator@1.2.4"}},
		},
		SharedTypes: []KindAccounting{
			{Kind: "KubernetesCoreV1ApiToleration", Upstream: "io.k8s.api.core.v1.Toleration", TotalArgs: 5, MatchedArgs: 5,
				Sources: []string{KubernetesCoreAPIPin("v1.37.1").String()}},
			{Kind: "PartialResources", Upstream: "io.k8s.api.core.v1.ResourceRequirements", TotalArgs: 4, MatchedArgs: 2,
				Sources:         []string{KubernetesCoreAPIPin("v1.37.1").String()},
				UnaccountedArgs: []string{"io.k8s.api.core.v1.ResourceRequirements: claims.name"}},
		},
	}
	proofs := map[string]E2EProof{
		"KubernetesGadget": {Green: true, Engines: []string{"pulumi", "terraform"}},
	}
	return acc, proofs
}

// TestRenderSourcesReport_Hermetic proves the sources lane's page over a
// fabricated accounting: deterministic bytes, parameters that round-trip
// through ParseReportParams, the honest claim language, the pins and depth
// tables, the capped gap list, and the not-measured table.
func TestRenderSourcesReport_Hermetic(t *testing.T) {
	acc, proofs := sourcesFixture()
	page := RenderSourcesReport(acc, proofs)
	if page != RenderSourcesReport(acc, proofs) {
		t.Fatal("render is not deterministic")
	}

	params, err := ParseReportParams(page)
	if want := (ReportParams{Provider: "kubernetes", Lane: LaneSources}); err != nil || params != want {
		t.Errorf("embedded parameters = %+v (%v), want %+v", params, err, want)
	}

	for _, want := range []string{
		"GENERATED FILE -- DO NOT EDIT",
		"\n     parameters: provider=kubernetes lane=sources\n",
		"Regenerate: make generate-provider-parity-report",
		"built for 100% parity",
		"**3 of 4 kinds measured; 1 at total accounting; 1 proven live.**",
		"| Helm chart | `https://charts.example.com/widget-operator` | `1.2.3` | 2 |",
		"| Release manifests | `https://example.com/releases/download/{{version}}/gadget.yaml` | `v0.4.0` | 1 |",
		"| Kubernetes API | `https://raw.githubusercontent.com/kubernetes/kubernetes/{{version}}/api/openapi-spec/v3/api__v1_openapi.json` | `v1.37.1` | 1 |",
		"The Kubernetes API release is the newest one every stored custom resource that embeds Kubernetes' own types is generated from.",
		"| KubernetesGadget | `gadget.yaml@v0.4.0` | 10 | 6 | 2 | 1 | 1 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |",
		"| KubernetesWidget | `widget-operator@1.2.3` | 80 | 20 | 0 | 0 | 0 | 0 | 55 | 1 | ❌ | — |",
		"| KubernetesSprocket | `widget-operator@1.2.3` | 5 | 3 | 0 | 0 | 0 | 2 | 0 | 0 | ❌ | — |",
		"**1 of 2 shared types at total accounting.**",
		"| KubernetesCoreV1ApiToleration | `io.k8s.api.core.v1.Toleration` | 5 | 5 | 0 | 0 | 0 | 0 | ✅ |",
		"<details><summary>PartialResources — 1 gap</summary>",
		"- waiting on the shared type PartialResources, which is not at total accounting (see Shared types)",
		"<details><summary>KubernetesWidget — 57 gaps</summary>",
		"- stale pin: helm_release.widget installs widget-operator@1.2.4",
		"- unaccounted upstream setting `values:widget-operator: setting000`",
		"and 7 more — run `planton provider-parity --provider kubernetes --kind KubernetesWidget`",
		"| KubernetesPlain | core kinds wait for the Kubernetes API their objects belong to \\| soon |",
		"Breadth is demand-driven for Kubernetes",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("rendered page misses %q", want)
		}
	}
	// The gap list stops at the cap; the rest are named by count.
	if !strings.Contains(page, "setting048`") || strings.Contains(page, "setting049") {
		t.Error("gap list does not stop at its cap")
	}
	// A kind at total accounting has no gap block; a kind not measured is
	// never in the depth table.
	for _, absent := range []string{"<summary>KubernetesGadget", "| KubernetesPlain | —"} {
		if strings.Contains(page, absent) {
			t.Errorf("rendered page carries %q", absent)
		}
	}
}

// TestPublicReportDrift freezes the committed parity report pages: every
// enrolled provider's page (terraform-parity.md, or the sources lane's
// <provider>-parity.md) must be byte-identical to a fresh render from the
// tree, so the page can never be hand-edited or go stale. Each page embeds
// its own generation parameters, so enrollment is file presence -- no
// per-provider configuration here. Regenerate with
// PLANTON_REGEN_PROVIDERPARITY_REPORT=1 (the Makefile's
// generate-provider-parity-report target).
func TestPublicReportDrift(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, catalogRoot)); err != nil {
		t.Skip("catalog source tree not present (bazel sandbox); runs under go test")
	}
	enrollments, err := DiscoverEnrollments(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(enrollments) == 0 {
		t.Skip("no committed parity report pages yet")
	}
	schemas, err := LoadSchemas("schemas")
	if err != nil {
		t.Fatalf("committed schemas: %v", err)
	}
	for _, e := range enrollments {
		page := filepath.Join(root, PublicReportPath(e.Provider))
		committed, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := GeneratePublicReport(root, e.Provider, schemas, e.GASchema, "", "")
		if err != nil {
			t.Errorf("%s: regenerating: %v", page, err)
			continue
		}
		if os.Getenv("PLANTON_REGEN_PROVIDERPARITY_REPORT") == "1" {
			if err := os.WriteFile(page, []byte(fresh), 0o644); err != nil {
				t.Fatalf("regenerating %s: %v", page, err)
			}
			t.Logf("%s regenerated -- review the diff before committing", page)
			continue
		}
		if string(committed) != fresh {
			t.Errorf("%s is stale or hand-edited -- regenerate with the Makefile's generate-provider-parity-report target (never edit by hand)", page)
		}
	}
}
