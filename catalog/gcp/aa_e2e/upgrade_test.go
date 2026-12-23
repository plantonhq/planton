package aa_e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/plantonhq/planton/e2e/framework/provider"
)

// The rule reads only Google's own record: a name the first act created and
// the upgrade deleted or created again is a replacement; every other write is
// a change in place, whatever the method is called.
func TestUpgradeVerdictReadsTheAuditLog(t *testing.T) {
	t0 := time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)
	firstActDone, upgradeDone := t0.Add(5*time.Minute), t0.Add(10*time.Minute)
	network := "projects/p/global/networks/n"
	policy := "projects/p/global/securityPolicies/sp"
	entries := []auditEntry{
		{t0.Add(time.Minute), "v1.compute.securityPolicies.insert", policy, false},
		{t0.Add(2 * time.Minute), "v1.compute.securityPolicies.addRule", policy, false},
		{t0.Add(6 * time.Minute), "v1.compute.securityPolicies.patch", policy, false},
		{t0.Add(7 * time.Minute), "v1.compute.networks.updatePeering", network, false},
		{t0.Add(11 * time.Minute), "v1.compute.securityPolicies.delete", policy, false}, // the destroy, after the upgrade
	}
	created, upgrade := splitAuditWindows(entries, firstActDone, time.Time{}, upgradeDone)
	if !created[policy] || len(created) != 1 || len(upgrade) != 2 {
		t.Fatalf("created %v, upgrade %v", created, upgrade)
	}
	if verdict, evidence := upgradeVerdict(created, upgrade); verdict != provider.UpgradeInPlace || !strings.Contains(evidence, "patch") {
		t.Fatalf("a patch and a peering update: verdict %q (%s), want in place", verdict, evidence)
	}

	replacedEntries := append(entries[:2:2],
		auditEntry{t0.Add(6 * time.Minute), "v1.compute.securityPolicies.delete", policy, false},
		auditEntry{t0.Add(7 * time.Minute), "v1.compute.securityPolicies.insert", policy, false},
	)
	created, upgrade = splitAuditWindows(replacedEntries, firstActDone, time.Time{}, upgradeDone)
	if verdict, evidence := upgradeVerdict(created, upgrade); verdict != provider.UpgradeReplaced || !strings.Contains(evidence, "delete") {
		t.Fatalf("a delete and an insert of the created policy: verdict %q (%s), want replaced", verdict, evidence)
	}

	discovery := []auditEntry{
		{t0.Add(time.Minute), "google.cloud.discoveryengine.v1.EngineService.CreateEngine", "projects/1/locations/global/collections/default_collection/engines/e", false},
		{t0.Add(6 * time.Minute), "google.cloud.discoveryengine.v1.EngineService.UpdateEngine", "projects/1/locations/global/collections/default_collection/engines/e", false},
	}
	created, upgrade = splitAuditWindows(discovery, firstActDone, time.Time{}, upgradeDone)
	if verdict, _ := upgradeVerdict(created, upgrade); verdict != provider.UpgradeInPlace {
		t.Fatalf("an UpdateEngine: verdict %q, want in place", verdict)
	}
}

// A declared lane's second act must say what the upgrade does; the harness
// refuses it before minting anything otherwise.
func TestUpgradeExpectationIsRequired(t *testing.T) {
	write := func(annotation string) string {
		body := "apiVersion: gcp.planton.dev/v1alpha1\nkind: GcpTagKey\nmetadata:\n  name: x\n"
		if annotation != "" {
			body += "  annotations:\n    " + provider.ExpectUpgradeAnnotation + ": " + annotation + "\n"
		}
		path := filepath.Join(t.TempDir(), "second.yaml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if err := requireUpgradeExpectation(write(provider.UpgradeInPlace)); err != nil {
		t.Fatalf("in-place: %v", err)
	}
	if err := requireUpgradeExpectation(write("")); err == nil {
		t.Fatal("a second act with no expectation must be refused")
	}
	if err := requireUpgradeExpectation(write("sideways")); err == nil {
		t.Fatal("an unknown expectation must be refused")
	}
}

// A deny policy is named by its url-encoded attachment point, as both
// engines export it; the judgment reads that resource's log, since the
// identity's only grant is on the organization.
func TestAuditResourcesReadAnIamPolicysAttachmentPoint(t *testing.T) {
	scopes := []string{"organizations/1"}
	cases := map[string]string{
		"cloudresourcemanager.googleapis.com%2Fprojects%2Fplanton-catalog-e2e-org/planton-oss-e2e-deny-min": "organizations/1,projects/planton-catalog-e2e-org",
		"cloudresourcemanager.googleapis.com%2fprojects%2f749324254197/planton-oss-e2e-deny-min":            "organizations/1,projects/749324254197",
		"cloudresourcemanager.googleapis.com%2Ffolders%2F345/planton-oss-e2e-deny-folder":                   "organizations/1,folders/345",
		"cloudresourcemanager.googleapis.com%2Forganizations%2F1/planton-oss-e2e-deny-org":                  "organizations/1",
	}
	for policyName, want := range cases {
		got := strings.Join(auditResources(scopes, map[string]string{"policy_name": policyName}), ",")
		if got != want {
			t.Errorf("%s\n got %s\nwant %s", policyName, got, want)
		}
	}
}

// The judgment reads every scope the identity was granted on, then each
// folder and project the kind's outputs name, once each.
func TestAuditResourcesFollowTheOutputs(t *testing.T) {
	scopes := []string{"projects/harness", "organizations/1", "billingAccounts/0A-0B-0C"}
	outputs := map[string]string{
		"folder_id":           "345",
		"parent":              "folders/678",
		"project_id":          "harness",
		"service_project_id":  "planton-e2e-second",
		"name":                "folders/345",
		"budget_id":           "abc",
		"service_account_key": "projects/harness/serviceAccounts/x",
	}
	got := strings.Join(auditResources(scopes, outputs), ",")
	want := "projects/harness,organizations/1,billingAccounts/0A-0B-0C,folders/345,folders/678,projects/planton-e2e-second"
	if got != want {
		t.Fatalf("audit resources\n got %s\nwant %s", got, want)
	}
}

// The import round-trip runs between the acts. Its refused re-create of a
// cluster (Google's 409) and anything else it sends before the second act
// starts are not the upgrade.
func TestTheUpgradeWindowOpensWhenTheSecondActStartsAndSkipsRefusedCalls(t *testing.T) {
	t0 := time.Date(2026, 12, 23, 4, 0, 0, 0, time.UTC)
	firstActDone, upgradeStart, upgradeDone := t0.Add(5*time.Minute), t0.Add(8*time.Minute), t0.Add(12*time.Minute)
	cluster := "projects/p/regions/r/clusters/c"
	entries := []auditEntry{
		{t0.Add(time.Minute), "google.cloud.dataproc.v1.ClusterController.CreateCluster", cluster, false},
		{t0.Add(6 * time.Minute), "google.cloud.dataproc.v1.ClusterController.CreateCluster", cluster, true},  // the import test's re-create, refused
		{t0.Add(7 * time.Minute), "google.cloud.dataproc.v1.ClusterController.UpdateCluster", cluster, false}, // the import test's apply
		{t0.Add(9 * time.Minute), "google.cloud.dataproc.v1.ClusterController.UpdateCluster", cluster, false}, // the upgrade
		{t0.Add(10 * time.Minute), "google.cloud.dataproc.v1.ClusterController.UpdateCluster", cluster, true}, // refused in the upgrade
	}
	created, upgrade := splitAuditWindows(entries, firstActDone, upgradeStart, upgradeDone)
	if !created[cluster] || len(upgrade) != 1 || !upgrade[0].at.Equal(t0.Add(9*time.Minute)) {
		t.Fatalf("created %v, upgrade %v", created, upgrade)
	}
	if verdict, _ := upgradeVerdict(created, upgrade); verdict != provider.UpgradeInPlace {
		t.Fatalf("verdict %s, want in place", verdict)
	}
}
