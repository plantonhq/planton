package catalogbundle

import (
	"reflect"
	"testing"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	e2eprofilev1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
	"github.com/plantonhq/planton/shared"
)

func verdictManifest() *permissionsv1.CatalogKindPermissions {
	return &permissionsv1.CatalogKindPermissions{Spec: &permissionsv1.CatalogKindPermissionsSpec{
		Gcp: &permissionsv1.GcpPermissions{Groups: []*permissionsv1.GcpPermissionGroup{
			{Purpose: "ManageInstance", Permissions: []string{"sql.instances.create", "sql.instances.delete"}},
			{Purpose: "UseKey", Permissions: []string{"cloudkms.cryptoKeys.get"},
				Condition: &permissionsv1.PermissionCondition{SpecFieldSet: "kms_key"}},
		}},
	}}
}

func tofuProof(digest string, granted []string, perms []string) *proofv1.CatalogKindProofRecord {
	var groups []*proofv1.GrantedGroup
	for _, key := range granted {
		groups = append(groups, &proofv1.GrantedGroup{Key: key, Reach: permissionsv1.PermissionReach_target})
	}
	return &proofv1.CatalogKindProofRecord{Spec: &proofv1.CatalogKindProofRecordSpec{Engines: []*proofv1.EngineProof{{
		Engine:             shared.IacProvisioner_tofu,
		ModuleDigest:       digest,
		ProvenOn:           "2026-11-23",
		Granted:            groups,
		GrantedPermissions: perms,
		Import:             &proofv1.ImportProof{Result: proofv1.ImportResult_round_tripped, RecipeDigest: "r1", AttributesSupplied: []string{"instance_name"}},
	}}}}
}

func greenProfile() *e2eprofilev1.CatalogKindE2EProfile {
	return &e2eprofilev1.CatalogKindE2EProfile{Spec: &e2eprofilev1.CatalogKindE2EProfileSpec{Status: e2eprofilev1.CatalogKindE2EProfileSpec_green}}
}

func TestVerdicts(t *testing.T) {
	allPerms := []string{"sql.instances.create", "sql.instances.delete", "cloudkms.cryptoKeys.get"}
	basePerms := []string{"sql.instances.create", "sql.instances.delete"}
	cases := []struct {
		name       string
		in         verdictInputs
		wantTofu   string
		wantPulumi string
		wantImport string
		reason     string
	}{
		{
			name:       "every group held at today's digest",
			in:         verdictInputs{proof: tofuProof("d1", []string{"ManageInstance", "UseKey"}, allPerms), terraformDigest: "d1", hasImportRecipe: true, importRecipeDigest: "r1"},
			wantTofu:   VerdictVerified,
			wantPulumi: VerdictNotVerified,
			wantImport: ImportVerified,
		},
		{
			name:       "a conditional group never held",
			in:         verdictInputs{proof: tofuProof("d1", []string{"ManageInstance"}, basePerms), terraformDigest: "d1", hasImportRecipe: true, importRecipeDigest: "r1"},
			wantTofu:   VerdictVerifiedDefaultShape,
			wantPulumi: VerdictNotVerified,
			wantImport: ImportVerified,
		},
		{
			name:       "the module moved since the proof",
			in:         verdictInputs{proof: tofuProof("d1", []string{"ManageInstance", "UseKey"}, allPerms), terraformDigest: "d2", hasImportRecipe: true, importRecipeDigest: "r1"},
			wantTofu:   VerdictVerifiedStale,
			wantPulumi: VerdictNotVerified,
			wantImport: ImportVerifiedStale,
		},
		{
			name: "a held permission left the manifest",
			in: verdictInputs{proof: tofuProof("d1", []string{"ManageInstance", "UseKey"}, append(allPerms, "sql.instances.update")),
				terraformDigest: "d1", hasImportRecipe: true, importRecipeDigest: "r1"},
			wantTofu:   VerdictVerifiedStale,
			wantPulumi: VerdictNotVerified,
			wantImport: ImportVerified,
		},
		{
			name:       "no run yet",
			in:         verdictInputs{profile: greenProfile(), terraformDigest: "d1"},
			wantTofu:   VerdictNotVerified,
			wantPulumi: VerdictNotVerified,
			wantImport: ImportNoRecipe,
		},
		{
			name: "deferred with its reason",
			in: verdictInputs{profile: &e2eprofilev1.CatalogKindE2EProfile{Spec: &e2eprofilev1.CatalogKindE2EProfileSpec{
				Status: e2eprofilev1.CatalogKindE2EProfileSpec_deferred, DeferredReason: "quota: needs 8 GPUs"}},
				terraformDigest: "d1", hasImportRecipe: true, importRecipeDigest: "r1"},
			wantTofu:   VerdictNotVerified,
			wantPulumi: VerdictNotVerified,
			wantImport: ImportRecipeUnproven,
			reason:     "Not run live: quota: needs 8 GPUs",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.manifest = verdictManifest()
			tc.in.engines = []string{engineTofu, enginePulumi}
			perms, imp := computeVerdicts(tc.in)
			if got := perms[engineTofu].State; got != tc.wantTofu {
				t.Errorf("tofu: got %s, want %s (%s)", got, tc.wantTofu, perms[engineTofu].Reason)
			}
			if got := perms[enginePulumi].State; got != tc.wantPulumi {
				t.Errorf("pulumi: got %s, want %s", got, tc.wantPulumi)
			}
			if imp.State != tc.wantImport {
				t.Errorf("import: got %s, want %s (%s)", imp.State, tc.wantImport, imp.Reason)
			}
			if tc.reason != "" && perms[engineTofu].Reason != tc.reason {
				t.Errorf("reason: got %q, want %q", perms[engineTofu].Reason, tc.reason)
			}
		})
	}
}

func TestADefaultShapeNamesItsUnprovenFields(t *testing.T) {
	perms, _ := computeVerdicts(verdictInputs{
		manifest: verdictManifest(), engines: []string{engineTofu},
		proof: tofuProof("d1", []string{"ManageInstance"}, nil), terraformDigest: "d1",
	})
	if got := perms[engineTofu].UnprovenConditions; !reflect.DeepEqual(got, []string{"kms_key"}) {
		t.Fatalf("unproven conditions %v, want [kms_key]", got)
	}
}

func TestPulumiIsNamedWhenOnlyOpenTofuWasProven(t *testing.T) {
	perms, _ := computeVerdicts(verdictInputs{
		manifest: verdictManifest(), engines: []string{engineTofu, enginePulumi},
		proof: tofuProof("d1", []string{"ManageInstance", "UseKey"}, nil), terraformDigest: "d1",
	})
	if want := "Proven on OpenTofu only; deploying it with Pulumi relies on permissions no Pulumi run has proven."; perms[enginePulumi].Reason != want {
		t.Fatalf("pulumi reason %q", perms[enginePulumi].Reason)
	}
}

func TestProvenStopsAtAStaleProof(t *testing.T) {
	manifest := verdictManifest()
	for _, g := range manifest.GetSpec().GetGcp().GetGroups() {
		g.Provenance = permissionsv1.Provenance_proven
	}
	stale := map[string]CatalogEntryEngineVerdict{engineTofu: {State: VerdictVerifiedStale}}
	if got := provenanceWithVerdict(manifest, stale); got != "mixed" {
		t.Fatalf("a proven manifest with a stale proof reads %q, want mixed", got)
	}
	current := map[string]CatalogEntryEngineVerdict{engineTofu: {State: VerdictVerified}}
	if got := provenanceWithVerdict(manifest, current); got != "proven" {
		t.Fatalf("a proven manifest with a current proof reads %q, want proven", got)
	}
}

func TestAScopelessManifestStillGetsAVerdict(t *testing.T) {
	scopeless := &permissionsv1.CatalogKindPermissions{Spec: &permissionsv1.CatalogKindPermissionsSpec{}}
	perms, _ := computeVerdicts(verdictInputs{manifest: scopeless, engines: []string{engineTofu}, profile: greenProfile()})
	if perms[engineTofu].State != VerdictNotVerified || perms[engineTofu].Reason == "" {
		t.Fatalf("an unproven scopeless kind must say why: %+v", perms)
	}
	perms, _ = computeVerdicts(verdictInputs{manifest: scopeless, engines: []string{engineTofu}, proof: tofuProof("d1", nil, nil), terraformDigest: "d1"})
	if perms[engineTofu].State != VerdictVerified {
		t.Fatalf("a scopeless kind proven under its credential is verified: %+v", perms)
	}
	if perms, _ := computeVerdicts(verdictInputs{engines: []string{engineTofu}}); perms != nil {
		t.Fatalf("a kind with no manifest gets no permission verdict: %+v", perms)
	}
}

func TestADeferredKindsImportVerdictGivesItsReason(t *testing.T) {
	deferred := &e2eprofilev1.CatalogKindE2EProfile{Spec: &e2eprofilev1.CatalogKindE2EProfileSpec{
		Status: e2eprofilev1.CatalogKindE2EProfileSpec_deferred, DeferredReason: "needs a paid droplet pool"}}
	_, imp := computeVerdicts(verdictInputs{profile: deferred, hasImportRecipe: true, importRecipeDigest: "r1"})
	if imp.State != ImportRecipeUnproven || imp.Reason != "Not run live: needs a paid droplet pool" {
		t.Fatalf("got %+v", imp)
	}
}
