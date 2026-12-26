package driftsettings

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/plantonhq/planton/pkg/iac/tofu/providerschema"
)

func TestSameSetting_UnsetFormsReadTheSame(t *testing.T) {
	cases := []struct {
		a, b interface{}
		same bool
	}{
		{nil, map[string]interface{}{}, true},
		{[]interface{}{}, nil, true},
		{map[string]interface{}{"x": nil}, nil, true},
		{[]interface{}{map[string]interface{}{}}, []interface{}{}, false},
		{"a", "a", true},
		{"a", "b", false},
		{map[string]interface{}{"x": "1"}, map[string]interface{}{"x": "1", "y": nil}, true},
	}
	for i, c := range cases {
		if got := SameSetting(c.a, c.b); got != c.same {
			t.Errorf("case %d: SameSetting(%v, %v) = %v, want %v", i, c.a, c.b, got, c.same)
		}
	}
}

func workerSchemas(t *testing.T) *providerschema.Provider {
	t.Helper()
	data, err := os.ReadFile("testdata/cloudflare_worker_schema.json")
	if err != nil {
		t.Fatal(err)
	}
	schemas, err := providerschema.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	provider := schemas.Provider("registry.opentofu.org/cloudflare/cloudflare")
	if provider == nil {
		t.Fatal("no cloudflare provider in the fixture")
	}
	return provider
}

func block(t *testing.T, resourceType string) *providerschema.Block {
	t.Helper()
	b, err := workerSchemas(t).Resource(resourceType)
	if err != nil || b == nil {
		t.Fatalf("no block for %s: %v", resourceType, err)
	}
	return b
}

// The four values Cloudflare fills in after a Worker's deploy (the bug that read "Drifted · 4
// changes" after every deploy) are computed only, so once pruned the two sides read the same.
func TestPruneComputed_WorkerDeployValuesAreNotSettings(t *testing.T) {
	deployment := block(t, "cloudflare_workers_deployment")
	before := map[string]interface{}{
		"account_id": "a", "script_name": "s", "strategy": "percentage",
		"versions":    []interface{}{map[string]interface{}{"version_id": "v1", "percentage": json.Number("100")}},
		"annotations": nil, "created_on": nil, "source": nil, "id": "d1",
	}
	after := map[string]interface{}{
		"account_id": "a", "script_name": "s", "strategy": "percentage",
		"versions":    []interface{}{map[string]interface{}{"version_id": "v1", "percentage": json.Number("100")}},
		"annotations": map[string]interface{}{"workers_message": nil, "workers_triggered_by": "deployment"},
		"created_on":  "2026-12-26T11:00:00Z", "source": "terraform", "id": "d1",
	}
	if SameSetting(before, after) {
		t.Fatal("the fixture should differ before pruning")
	}
	if !SameSetting(PruneComputed(before, deployment), PruneComputed(after, deployment)) {
		t.Errorf("pruned values still differ: %v vs %v", PruneComputed(before, deployment), PruneComputed(after, deployment))
	}

	worker := block(t, "cloudflare_worker")
	if !SameSetting(
		PruneComputed(map[string]interface{}{"name": "s", "deployed_on": "2026-12-26T10:00:00Z"}, worker),
		PruneComputed(map[string]interface{}{"name": "s", "deployed_on": "2026-12-26T11:00:00Z"}, worker)) {
		t.Error("deployed_on is computed only and must not read as a change")
	}
}

// A value a person can set (optional, even when also computed) stays a setting, at any depth.
func TestPruneComputed_SettableValuesStayWatched(t *testing.T) {
	worker := block(t, "cloudflare_worker")
	before := map[string]interface{}{"logpush": false, "observability": map[string]interface{}{"enabled": true, "head_sampling_rate": json.Number("1")}}
	after := map[string]interface{}{"logpush": true, "observability": map[string]interface{}{"enabled": true, "head_sampling_rate": json.Number("0.5")}}
	if SameSetting(PruneComputed(before, worker), PruneComputed(after, worker)) {
		t.Error("logpush and the sampling rate are settings; a change to them is drift")
	}

	deployment := block(t, "cloudflare_workers_deployment")
	messageBefore := map[string]interface{}{"annotations": map[string]interface{}{"workers_message": "Run #1", "workers_triggered_by": "deployment"}}
	messageAfter := map[string]interface{}{"annotations": map[string]interface{}{"workers_message": "Run #2", "workers_triggered_by": "deployment"}}
	if SameSetting(PruneComputed(messageBefore, deployment), PruneComputed(messageAfter, deployment)) {
		t.Error("a deployment's message is a setting inside a computed-and-optional block")
	}
}

// A block removed for real still reads removed: pruning keeps its settable children, so it never
// empties to {} and passes as unset.
func TestPruneComputed_ARemovedBlockStillReadsRemoved(t *testing.T) {
	deployment := block(t, "cloudflare_workers_deployment")
	before := map[string]interface{}{"annotations": map[string]interface{}{"workers_message": "Run #1", "workers_triggered_by": "deployment"}}
	after := map[string]interface{}{"annotations": nil}
	if SameSetting(PruneComputed(before, deployment), PruneComputed(after, deployment)) {
		t.Error("an annotation removed outside Planton must still read as a change")
	}
}

// A key the schema doesn't name is kept, so an out-of-step schema never hides drift; no schema
// keeps everything.
func TestPruneComputed_UnknownKeysAndNoSchemaKeepEverything(t *testing.T) {
	worker := block(t, "cloudflare_worker")
	value := map[string]interface{}{"a_new_attribute": "x", "deployed_on": "t"}
	pruned := PruneComputed(value, worker).(map[string]interface{})
	if pruned["a_new_attribute"] != "x" {
		t.Error("an attribute the schema doesn't know was dropped")
	}
	if _, ok := pruned["deployed_on"]; ok {
		t.Error("deployed_on should be pruned")
	}
	if got := PruneComputed(value, nil).(map[string]interface{}); len(got) != 2 {
		t.Errorf("a nil block must keep everything, got %v", got)
	}
}

type recordedStep struct {
	Diffs []string `json:"diffs"`
	Old   struct {
		Inputs  map[string]interface{} `json:"inputs"`
		Outputs map[string]interface{} `json:"outputs"`
	} `json:"old"`
	New struct {
		Inputs  map[string]interface{} `json:"inputs"`
		Outputs map[string]interface{} `json:"outputs"`
	} `json:"new"`
}

// Recorded from a real refresh preview (the project's probe, 2026-12-26): a Worker whose sampling
// rate (set by the program) and tags (never set by it) were changed through Cloudflare's API. The
// step names seven top-level keys; the sampling rate is the one setting among them. The tags,
// which the program never set, read only in the outputs: the accepted gap of the Pulumi rule.
func TestPulumiSettingPaths_RecordedWorkerRefresh(t *testing.T) {
	data, err := os.ReadFile("testdata/pulumi_worker_refresh_changed.json")
	if err != nil {
		t.Fatal(err)
	}
	var step recordedStep
	if err := json.Unmarshal(data, &step); err != nil {
		t.Fatal(err)
	}
	recorded := PulumiState{Inputs: step.Old.Inputs, Outputs: step.Old.Outputs}
	refreshed := PulumiState{Inputs: step.New.Inputs, Outputs: step.New.Outputs}
	var changed []string
	for _, path := range PulumiSettingPaths(PulumiDiffPaths(nil, step.Diffs), recorded, refreshed) {
		applied, inCloud := PulumiValues(path, recorded, refreshed)
		if !SameSetting(applied, inCloud) {
			changed = append(changed, path)
		}
	}
	if len(changed) != 1 || changed[0] != "observability" {
		t.Errorf("changed settings = %v, want [observability]", changed)
	}
}

func TestPulumiSettingPaths_NestedPathsAndSecrets(t *testing.T) {
	secret := map[string]interface{}{"4dabf18193072939515e22adb298388d": "1b47061264138c4ac30d75fd1eb44270", "value": "[secret]"}
	recorded := PulumiState{
		Inputs:  map[string]interface{}{"metadata": map[string]interface{}{"labels": map[string]interface{}{"app.kubernetes.io/name": "a"}}, "env": []interface{}{"x"}, "creds": secret},
		Outputs: map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": "1"}},
	}
	refreshed := PulumiState{
		Inputs:  map[string]interface{}{"metadata": map[string]interface{}{"labels": map[string]interface{}{"app.kubernetes.io/name": "b"}}, "env": []interface{}{"x", "y"}, "creds": secret},
		Outputs: map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": "2"}},
	}
	got := PulumiSettingPaths([]string{`metadata.labels["app.kubernetes.io/name"]`, "metadata.resourceVersion", "env[1]", "creds.password"}, recorded, refreshed)
	want := []string{`metadata.labels["app.kubernetes.io/name"]`, "env[1]", "creds.password"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	applied, inCloud := PulumiValues("creds.password", recorded, refreshed)
	if !IsPulumiSecret(applied) || !IsPulumiSecret(inCloud) {
		t.Error("a path under a secret marker reads as the marker, so it is reported hidden")
	}
	if applied, inCloud := PulumiValues("env[1]", recorded, refreshed); applied != nil || inCloud != "y" {
		t.Errorf("an appended list element reads nil then its value, got %v, %v", applied, inCloud)
	}
}
