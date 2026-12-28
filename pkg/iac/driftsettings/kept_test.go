package driftsettings

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/plantonhq/planton/pkg/iac/tofu/providerschema"
)

// A plan's one resource change, as `tofu show -json` writes it.
type planChange struct {
	Address string `json:"address"`
	Change  struct {
		Before       interface{} `json:"before"`
		After        interface{} `json:"after"`
		AfterUnknown interface{} `json:"after_unknown"`
	} `json:"change"`
}

func readPlan(t *testing.T, path string) (drift, changes []planChange) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var plan struct {
		ResourceDrift   []planChange `json:"resource_drift"`
		ResourceChanges []planChange `json:"resource_changes"`
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	return plan.ResourceDrift, plan.ResourceChanges
}

func computeInstanceBlock(t *testing.T) *providerschema.Block {
	t.Helper()
	data, err := os.ReadFile("testdata/google_compute_instance_schema.json")
	if err != nil {
		t.Fatal(err)
	}
	schemas, err := providerschema.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	block, err := schemas.ForSource("hashicorp/google").Resource("google_compute_instance")
	if err != nil {
		t.Fatal(err)
	}
	return block
}

// A VM stopped from Google's side, read live (google 8.7.0, OpenTofu): Google released its
// ephemeral external address, so the refresh reads nat_ip empty. The module leaves nat_ip to
// Google, and the ordinary plan of the same input keeps it empty: a deploy would never put the
// old address back, so the stopped VM is in sync.
func TestPruneKeptByDeploy_AStoppedVMsReleasedAddressIsNotDrift(t *testing.T) {
	block := computeInstanceBlock(t)
	drift, _ := readPlan(t, "testdata/gce_stopped_refresh_only_plan.json")
	_, changes := readPlan(t, "testdata/gce_stopped_ordinary_plan.json")
	if len(drift) != 1 || len(changes) != 1 {
		t.Fatalf("fixtures hold one VM each, got %d and %d", len(drift), len(changes))
	}
	before := PruneComputed(drift[0].Change.Before, block)
	after := PruneComputed(drift[0].Change.After, block)
	if SameSetting(before, after) {
		t.Fatal("the released address must differ before the rule applies")
	}
	if !TouchesLeftToTheCloud(before, after, block) {
		t.Fatal("nat_ip is optional and computed, so the change touches what the module leaves to Google")
	}
	planned := Planned{Before: changes[0].Change.Before, After: changes[0].Change.After, AfterUnknown: changes[0].Change.AfterUnknown}
	before, after = PruneKeptByDeploy(before, after, planned, block)
	if !SameSetting(before, after) {
		t.Errorf("a deploy keeps the released address, so nothing is left to report; still differ: %v", diffKeys(before, after))
	}
}

// A setting a deploy would put back stays drift, even when the attribute is optional and
// computed: here the module declares the address, so the ordinary plan sets it again.
func TestPruneKeptByDeploy_AValueADeployPutsBackStaysDrift(t *testing.T) {
	block := computeInstanceBlock(t)
	ni := func(ip string) map[string]interface{} {
		return map[string]interface{}{"network_interface": []interface{}{map[string]interface{}{
			"access_config": []interface{}{map[string]interface{}{"nat_ip": ip, "network_tier": "PREMIUM"}},
		}}}
	}
	planned := Planned{Before: ni(""), After: ni("203.0.113.10"), AfterUnknown: map[string]interface{}{}}
	before, after := PruneKeptByDeploy(ni("203.0.113.10"), ni(""), planned, block)
	if SameSetting(before, after) {
		t.Error("a declared address a deploy would put back is drift")
	}
	unknown := Planned{Before: ni(""), After: ni(""), AfterUnknown: map[string]interface{}{"network_interface": []interface{}{
		map[string]interface{}{"access_config": []interface{}{map[string]interface{}{"nat_ip": true}}},
	}}}
	before, after = PruneKeptByDeploy(ni("203.0.113.10"), ni(""), unknown, block)
	if SameSetting(before, after) {
		t.Error("a value the plan only learns when it applies counts as changed")
	}
	before, after = PruneKeptByDeploy(ni("203.0.113.10"), ni(""), Planned{}, block)
	if SameSetting(before, after) {
		t.Error("with no plan to ask, every change is kept")
	}
}

// Everything that isn't optional and computed is compared as before: labels are a setting the
// module declares.
func TestTouchesLeftToTheCloud_ASettingTheModuleDeclaresDoesNotTouch(t *testing.T) {
	block := computeInstanceBlock(t)
	before := map[string]interface{}{"labels": map[string]interface{}{"team": "a"}}
	after := map[string]interface{}{"labels": map[string]interface{}{"team": "b"}}
	if TouchesLeftToTheCloud(before, after, block) {
		t.Error("labels are optional and not computed")
	}
}

func diffKeys(a, b interface{}) []string {
	am, _ := a.(map[string]interface{})
	bm, _ := b.(map[string]interface{})
	var keys []string
	for _, k := range unionKeys(am, bm) {
		if !SameSetting(am[k], bm[k]) {
			keys = append(keys, k)
		}
	}
	return keys
}
