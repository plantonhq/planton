package catalogbundle

import (
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"sigs.k8s.io/yaml"

	costestimatev1 "github.com/plantonhq/planton/finops/catalogkindcostestimate/v1"
	costprofilev1 "github.com/plantonhq/planton/finops/catalogkindcostprofile/v1"
	assignablerolesv1 "github.com/plantonhq/planton/iac/assignableroles/v1"
	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/iac/actioninventory"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// The fact-sheet cargo end to end over the REAL tree: a covered exemplar's
// five documents ride the bundle byte-identical to their tree sources, the
// assignable roles ride with their contents joined from the inventory
// snapshot, the central documents ride beside them, and the exemplar's entry summaries
// agree with an INDEPENDENT read of the tree -- computed here from the
// estimate document itself, so a price refresh can never rot this test and
// a projection bug can never hide behind its own arithmetic.
func TestFactSheetCargoRoundTrip(t *testing.T) {
	dir := t.TempDir()
	descriptorsPath := filepath.Join(dir, "descriptors.binpb")
	writeLinkedDescriptorSet(t, descriptorsPath)

	bundlePath := filepath.Join(dir, "catalog-bundle.zip")
	if _, err := Build(BuildInput{
		DescriptorSetPath: descriptorsPath,
		CatalogDir:        catalogDir(t),
		OutputPath:        bundlePath,
	}); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	bundle, err := Load(bundlePath)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	// The exemplar's cargo is aboard, byte-identical to the tree.
	for entryName, treePath := range map[string]string{
		"costs/aws/awsalb.yaml":       filepath.Join(catalogDir(t), "aws", "awsalb", "cost.yaml"),
		"controls/aws/awsalb.yaml":    filepath.Join(catalogDir(t), "aws", "awsalb", "controls.yaml"),
		"permissions/aws/awsalb.yaml": filepath.Join(catalogDir(t), "aws", "awsalb", "iac", "permissions.yaml"),
		"estimates/aws/awsalb.yaml":   filepath.Join(catalogDir(t), "_pricing", "estimates", "awsalb.yaml"),
		"derivations/aws/awsalb.yaml": filepath.Join(catalogDir(t), "_pricing", "derivations", "awsalb.yaml"),
	} {
		want, err := os.ReadFile(treePath)
		if err != nil {
			t.Fatalf("reading %s: %v", treePath, err)
		}
		got, aboardOK := bundle.entries[entryName]
		if !aboardOK {
			t.Errorf("%s is missing from the bundle", entryName)
			continue
		}
		if string(got) != string(want) {
			t.Errorf("%s is not byte-identical to its tree source %s", entryName, treePath)
		}
	}

	// The assignable roles ride as the authored list with every role's
	// contents joined from the inventory snapshot -- exactly what the proof
	// read, for every role on every cloud.
	shipped := &assignablerolesv1.AssignableRoles{}
	if err := protobufyaml.LoadYamlBytes(bundle.AssignableRoles(), shipped); err != nil {
		t.Fatalf("%s does not parse: %v", assignableRolesEntryName, err)
	}
	repoRoot := filepath.Dir(catalogDir(t))
	authored, err := actioninventory.LoadAssignableRoles(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	snapshots := map[string]func(string) (*actioninventory.Inventory, error){
		"aws": actioninventory.LoadAws, "azure": actioninventory.LoadAzure, "gcp": actioninventory.LoadGcp,
	}
	shippedByCloud := actioninventory.AssignableRolesByProvider(shipped)
	for cloud, roles := range actioninventory.AssignableRolesByProvider(authored) {
		inv, err := snapshots[cloud](actioninventory.InventoryDir(repoRoot))
		if err != nil {
			t.Fatal(err)
		}
		if len(shippedByCloud[cloud]) != len(roles) {
			t.Errorf("%s: %d roles shipped, %d authored", cloud, len(shippedByCloud[cloud]), len(roles))
			continue
		}
		for i, role := range roles {
			got := shippedByCloud[cloud][i]
			if got.GetName() != role.GetName() || got.GetId() != role.GetId() || got.GetSentence() != role.GetSentence() {
				t.Errorf("%s role %d ships as %q/%q, authored %q/%q", cloud, i, got.GetName(), got.GetId(), role.GetName(), role.GetId())
			}
			want := inv.AssignableRole(role.GetId())
			if want == nil {
				t.Errorf("%s role %s has no snapshot", cloud, role.GetId())
				continue
			}
			if !slices.Equal(got.GetContents().GetActions(), want.Actions) || !slices.Equal(got.GetContents().GetNotActions(), want.NotActions) ||
				!slices.Equal(got.GetContents().GetDataActions(), want.DataActions) || !slices.Equal(got.GetContents().GetNotDataActions(), want.NotDataActions) {
				t.Errorf("%s role %s ships contents that differ from the snapshot the proof read", cloud, role.GetName())
			}
			if got.GetContents().GetRetrievedOn() != want.RetrievedOn || got.GetContents().GetVersion() != want.Version {
				t.Errorf("%s role %s ships provenance that differs from the snapshot", cloud, role.GetName())
			}
		}
	}

	// AWS's lines of power ride beside the roles, exactly as privileged.yaml
	// draws them: the platform refuses a customer's own policy by them.
	privileged, err := actioninventory.LoadPrivileged(actioninventory.InventoryDir(repoRoot))
	if err != nil {
		t.Fatal(err)
	}
	drawn := privileged.For("aws")
	lines := shipped.GetSpec().GetAwsPrivileged()
	if !slices.Equal(lines.GetUsesIdentity(), drawn.UsesIdentity) || !slices.Equal(lines.GetGrantsAccess(), drawn.GrantsAccess) {
		t.Errorf("%s ships aws_privileged lines that differ from %s", assignableRolesEntryName, actioninventory.PrivilegedFileName)
	}

	// The central documents ride with the kind cargo.
	if _, aboardOK := bundle.Compliance()[controlsCatalogEntryName]; !aboardOK {
		t.Error("the control catalog is missing from the bundle")
	}
	if len(bundle.PriceBooks()) == 0 {
		t.Error("no price book is aboard")
	}
	crosswalks := 0
	for name := range bundle.Compliance() {
		if strings.HasPrefix(name, frameworksEntryPrefix) {
			crosswalks++
		}
	}
	if crosswalks == 0 {
		t.Error("no framework crosswalk is aboard")
	}

	// The exemplar's entry summaries agree with an independent read of the
	// tree's own estimate document.
	var exemplar *CatalogEntry
	for _, entry := range bundle.CatalogEntries() {
		if entry.Kind == "AwsAlb" {
			e := entry
			exemplar = &e
			break
		}
	}
	if exemplar == nil {
		t.Fatal("AwsAlb has no catalog entry")
	}
	if exemplar.CostSummary == nil || exemplar.ControlSummary == nil || exemplar.PermissionsProvenance == "" {
		t.Fatalf("AwsAlb is covered but its entry carries incomplete summaries: %+v", exemplar)
	}

	estimateRaw, err := os.ReadFile(filepath.Join(catalogDir(t), "_pricing", "estimates", "awsalb.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	estimate := &costestimatev1.CatalogKindCostEstimate{}
	if err := protobufyaml.LoadYamlBytes(estimateRaw, estimate); err != nil {
		t.Fatal(err)
	}
	// The summary is the first preset that states dollars, read independently
	// of the projection: never a span across presets.
	var want CatalogEntryPresetPrice
	for _, preset := range estimate.GetSpec().GetPresets() {
		total := preset.GetTotalPublishedCost()
		if total == "" {
			total = preset.GetTotalListCost()
		}
		if total == "" {
			continue
		}
		if _, ratOK := new(big.Rat).SetString(total); !ratOK {
			t.Fatalf("preset %s total %q is not a decimal", preset.GetPreset(), total)
		}
		want = CatalogEntryPresetPrice{
			Preset:           preset.GetPreset(),
			RegionAssumption: preset.GetRegionAssumption(),
			Currency:         preset.GetCurrency(),
			PublishedMonthly: total,
		}
		break
	}
	if exemplar.CostSummary.FirstPreset != want {
		t.Errorf("AwsAlb first preset = %+v, independent read of its estimate says %+v",
			exemplar.CostSummary.FirstPreset, want)
	}
	if want.Preset != "01-internet-facing" || want.Currency != "USD" {
		t.Errorf("AwsAlb's first priced preset = %+v, want 01-internet-facing in USD", want)
	}
	if exemplar.CostSummary.BillingModel != "hybrid" {
		t.Errorf("AwsAlb billing model = %q, want hybrid", exemplar.CostSummary.BillingModel)
	}
	if got := exemplar.ControlSummary.EnforcedByDefault + exemplar.ControlSummary.Configurable +
		exemplar.ControlSummary.NotApplicable; got == 0 {
		t.Error("AwsAlb control summary counts nothing -- the profile examines every catalog control")
	}
	// Proving a kind moves its provenance from derived to proven (or mixed),
	// so the summary is checked for being there, never for one value.
	if exemplar.PermissionsProvenance == "" {
		t.Error("AwsAlb has no permissions provenance")
	}

	// The token-scoped providers' arms fold into the provenance summary
	// like every IAM arm: a kind whose manifest declares only a
	// cloudflare, digital_ocean, or auth0 section still summarizes (derived,
	// proven or mixed, as its proofs stand) -- an empty summary here would
	// mean the fold silently skips the section.
	for _, tokenExemplar := range []string{"CloudflareDnsRecord", "DigitalOceanDatabaseUser", "Auth0Connection"} {
		found := false
		for _, entry := range bundle.CatalogEntries() {
			if entry.Kind != tokenExemplar {
				continue
			}
			found = true
			if entry.PermissionsProvenance == "" {
				t.Errorf("%s has no permissions provenance (the token-provider arms must fold into the summary)", tokenExemplar)
			}
		}
		if !found {
			t.Errorf("%s has no catalog entry", tokenExemplar)
		}
	}

	// An uncovered kind's entry document carries no summary keys at
	// all (omitempty holds) -- absence is the honest state. The exemplar is
	// chosen DYNAMICALLY (the first entry document, in name order, whose
	// kind ships no cost cargo) so growing coverage can never rot this
	// test; when every kind is covered, there is nothing left to
	// assert and the honest-absence property holds vacuously.
	uncoveredName := ""
	for name := range bundle.entries {
		if !strings.HasPrefix(name, "entries/") {
			continue
		}
		costName := "costs/" + strings.TrimPrefix(name, "entries/")
		if _, covered := bundle.entries[costName]; covered {
			continue
		}
		if uncoveredName == "" || name < uncoveredName {
			uncoveredName = name
		}
	}
	if uncoveredName == "" {
		t.Log("every kind ships fact-sheets -- no uncovered entry left to assert honest absence on")
		return
	}
	var uncovered map[string]any
	if err := yaml.Unmarshal(bundle.entries[uncoveredName], &uncovered); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"costSummary", "controlSummary", "permissionsProvenance"} {
		if _, present := uncovered[key]; present {
			t.Errorf("%s ships no fact-sheets but its entry document carries %q", uncoveredName, key)
		}
	}
}

// The provenance summary folds every kind of entry the permissions schema
// can hold, read from the schema's own descriptor rather than a list kept
// here. computePermissionsProvenance names each section's entries by hand
// for readability, and a section added to the schema without a matching
// fold would summarize a manifest that declares only that section as "no
// claim" -- silently, since nothing else reads the summary's inputs. This
// walks every section and every repeated entry field whose elements carry
// provenance, builds a spec holding exactly one derived entry there, and
// demands the summary see it; a new section fails here until it is folded.
func TestPermissionsProvenanceFoldsEverySection(t *testing.T) {
	sections := (&permissionsv1.CatalogKindPermissionsSpec{}).ProtoReflect().Descriptor().Fields()
	lists := 0
	for i := 0; i < sections.Len(); i++ {
		section := sections.Get(i)
		if section.Message() == nil {
			t.Errorf("spec field %s is not a section message -- the permissions spec holds only per-provider sections", section.Name())
			continue
		}
		entryFields := section.Message().Fields()
		for j := 0; j < entryFields.Len(); j++ {
			field := entryFields.Get(j)
			if !field.IsList() || field.Message() == nil {
				continue
			}
			provenanceField := field.Message().Fields().ByName("provenance")
			if provenanceField == nil {
				continue
			}
			lists++
			name := string(section.Name()) + "." + string(field.Name())
			t.Run(name, func(t *testing.T) {
				spec := &permissionsv1.CatalogKindPermissionsSpec{}
				entries := spec.ProtoReflect().Mutable(section).Message().Mutable(field).List()
				entry := entries.NewElement()
				entry.Message().Set(provenanceField, protoreflect.ValueOfEnum(permissionsv1.Provenance_derived.Number()))
				entries.Append(entry)
				got := computePermissionsProvenance(&permissionsv1.CatalogKindPermissions{Spec: spec})
				if got != "derived" {
					t.Errorf("a manifest whose only entry is one derived %s summarizes as %q, want derived -- computePermissionsProvenance does not fold %s", name, got, name)
				}
			})
		}
	}
	if lists == 0 {
		t.Fatal("found no entry lists carrying provenance in the permissions spec -- the walk no longer matches the schema's shape")
	}
}

// Fact-sheet cargo violations are conformance findings with the offenders
// named: a document keyed by no user-facing kind, partial coverage, an
// entry claiming summaries it has no cargo for, and a malformed document.
func TestConformanceRefusesIncoherentCargo(t *testing.T) {
	descriptors := linkedDescriptorSetBytes(t)
	controlsDoc := []byte("apiVersion: compliance.planton.dev/v1\nkind: CatalogKindControlProfile\n")

	cases := []struct {
		name        string
		contents    map[string][]byte
		wantFinding string
	}{
		{
			name: "cargo keyed by no user-facing kind",
			contents: map[string][]byte{
				"costs/aws/awsimaginarything.yaml": []byte("apiVersion: finops.planton.dev/v1\nkind: CatalogKindCostProfile\n"),
			},
			wantFinding: "not keyed by a user-facing registry kind",
		},
		{
			name: "partial coverage",
			contents: map[string][]byte{
				"controls/aws/awsvpc.yaml": controlsDoc,
			},
			wantFinding: "whole-or-not-at-all",
		},
		{
			name: "entry claims summaries without cargo",
			contents: map[string][]byte{
				"entries/aws/awsvpc.yaml": mustMarshalEntry(t, CatalogEntry{
					Kind: "AwsVpc", Title: "AWS VPC", Description: "d", Slug: "aws-vpc",
					IacModules:            CatalogEntryIacModules{TerraformModuleDir: "catalog/aws/awsvpc/iac/tf"},
					PermissionsProvenance: "derived",
				}),
			},
			wantFinding: "no complete cargo",
		},
		{
			name: "malformed cargo document",
			contents: map[string][]byte{
				"costs/aws/awsvpc.yaml": []byte("kind: CatalogKindCostProfile\nnot_a_field: true\n"),
			},
			wantFinding: "does not parse against its schema",
		},
		{
			name: "malformed derivation document",
			contents: map[string][]byte{
				"derivations/aws/awsvpc.yaml": []byte("kind: CatalogKindCostDerivation\nnot_a_field: true\n"),
			},
			wantFinding: "does not parse against its schema",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.contents["descriptors.binpb"] = descriptors
			bundle, err := Load(writeRawBundle(t, c.contents))
			if err != nil {
				t.Fatalf("structurally sound bundles must load: %v", err)
			}
			err = CheckConformance(bundle)
			if err == nil {
				t.Fatal("incoherent cargo must fail conformance")
			}
			if !strings.Contains(err.Error(), c.wantFinding) {
				t.Fatalf("the refusal must contain %q, got: %v", c.wantFinding, err)
			}
		})
	}
}

// A tree whose fact-sheet coverage is partial fails the BUILD with the
// kind named -- the whole-or-not-at-all standard holds at packing
// time, not just at conformance time.
func TestCollectCargoRefusesPartialCoverage(t *testing.T) {
	dir := t.TempDir()
	kindPath := filepath.Join(dir, "aws", "awswidget")
	if err := os.MkdirAll(kindPath, 0o755); err != nil {
		t.Fatal(err)
	}
	costDoc := "apiVersion: finops.planton.dev/v1\nkind: CatalogKindCostProfile\nmetadata:\n  name: awswidget\nspec:\n  billingModel: usage_based\n"
	if err := os.WriteFile(filepath.Join(kindPath, "cost.yaml"), []byte(costDoc), 0o644); err != nil {
		t.Fatal(err)
	}

	entries := map[string][]byte{}
	if _, err := collectCargo(dir, entries); err == nil {
		t.Fatal("a cost profile without controls and permissions must fail cargo collection")
	} else if !strings.Contains(err.Error(), "whole-or-not-at-all") {
		t.Fatalf("the refusal must name the standard, got: %v", err)
	}
}

// A derivation whose kind ships no cost profile fails the BUILD with
// the file named -- derivations price covered kinds only.
func TestCollectCargoRefusesOrphanDerivation(t *testing.T) {
	dir := t.TempDir()
	derivationsDir := filepath.Join(dir, "_pricing", "derivations")
	if err := os.MkdirAll(derivationsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	derivationDoc := "apiVersion: finops.planton.dev/v1\nkind: CatalogKindCostDerivation\nmetadata:\n  name: awswidget\nspec:\n  currency: USD\n"
	if err := os.WriteFile(filepath.Join(derivationsDir, "awswidget.yaml"), []byte(derivationDoc), 0o644); err != nil {
		t.Fatal(err)
	}

	entries := map[string][]byte{}
	if _, err := collectCargo(dir, entries); err == nil {
		t.Fatal("a derivation without a covered kind must fail cargo collection")
	} else if !strings.Contains(err.Error(), "derivations price covered kinds only") {
		t.Fatalf("the refusal must name the rule, got: %v", err)
	}
}

// A kind priced only by use states how it bills and what the bill is counted
// on, and no preset figure: an absent key, never an empty one or $0.
func TestCostSummaryOfAKindWithNoPricedPresetCarriesNoFigure(t *testing.T) {
	profile := &costprofilev1.CatalogKindCostProfile{Spec: &costprofilev1.CatalogKindCostProfileSpec{
		BillingModel: costprofilev1.BillingModel_usage_based,
		BilledOn:     "the requests it serves",
	}}
	summary, err := computeCostSummary(profile, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := yaml.Marshal(summary)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	if strings.Contains(got, "firstPreset") || !strings.Contains(got, "billedOn: the requests it serves") {
		t.Errorf("summary of a use-billed kind = %q, want its billing words and no firstPreset key", got)
	}
}
