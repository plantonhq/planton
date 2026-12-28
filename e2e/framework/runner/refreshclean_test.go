package runner

import (
	"reflect"
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/iac/driftsettings"
	"github.com/plantonhq/planton/pkg/iac/tofu/providerschema"
)

const refreshSchema = `{"format_version":"1.0","provider_schemas":{"registry.opentofu.org/cloudflare/cloudflare":{"provider":{"block":{}},"resource_schemas":{
 "cloudflare_workers_deployment":{"block":{"attributes":{
  "script_name":{"type":"string","required":true},
  "created_on":{"type":"string","computed":true},
  "source":{"type":"string","computed":true},
  "annotations":{"optional":true,"computed":true,"nested_type":{"nesting_mode":"single","attributes":{
   "workers_message":{"type":"string","optional":true},
   "workers_triggered_by":{"type":"string","computed":true}}}}}}},
 "cloudflare_worker":{"block":{"attributes":{
  "name":{"type":"string","required":true},
  "deployed_on":{"type":"string","computed":true},
  "logpush":{"type":"bool","optional":true,"computed":true}}}}}}}}`

func schemasForTest(t *testing.T) *providerschema.Schemas {
	t.Helper()
	s, err := providerschema.Decode([]byte(refreshSchema))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The refresh a Cloudflare Worker reads right after its deploy: only values the provider fills in,
// and the code update strategy the module sends once and declares in ignore_changes (Cloudflare
// never returns it).
func TestJudgeTofuRefresh_ComputedValuesAreClean(t *testing.T) {
	plan := `{"resource_drift":[
	 {"address":"cloudflare_workers_deployment.main","mode":"managed","type":"cloudflare_workers_deployment","provider_name":"registry.opentofu.org/cloudflare/cloudflare",
	  "change":{"actions":["update"],"before":{"script_name":"s","created_on":null,"source":null,"annotations":null,"code_update_strategy":{"mode":"deferred","max_delay":60}},
	            "after":{"script_name":"s","created_on":"2026-12-26T10:00:00Z","source":"terraform","annotations":{"workers_message":null,"workers_triggered_by":"deployment"}}}},
	 {"address":"cloudflare_worker.main","mode":"managed","type":"cloudflare_worker","provider_name":"registry.opentofu.org/cloudflare/cloudflare",
	  "change":{"actions":["update"],"before":{"name":"s","deployed_on":"a"},"after":{"name":"s","deployed_on":"b"}}}]}`
	drifted, err := judgeTofuRefresh([]byte(plan), schemasForTest(t), map[string][]string{"cloudflare_workers_deployment.main": {"code_update_strategy"}}, neverAsked(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(drifted) != 0 {
		t.Errorf("drifted = %v, want none", drifted)
	}
}

func TestJudgeTofuRefresh_ASettingChangedOutsideIsReported(t *testing.T) {
	plan := `{"resource_drift":[
	 {"address":"cloudflare_worker.main","mode":"managed","type":"cloudflare_worker","provider_name":"registry.opentofu.org/cloudflare/cloudflare",
	  "change":{"actions":["update"],"before":{"name":"s","logpush":false,"deployed_on":"a"},"after":{"name":"s","logpush":true,"deployed_on":"b"}}},
	 {"address":"cloudflare_worker.gone","mode":"managed","type":"cloudflare_worker","provider_name":"registry.opentofu.org/cloudflare/cloudflare",
	  "change":{"actions":["delete"],"before":{"name":"g"},"after":null}}]}`
	// The module sends logpush (false unless the spec says otherwise), so a deploy puts it back.
	putsBack := func() (map[string]driftsettings.Planned, error) {
		return map[string]driftsettings.Planned{"cloudflare_worker.main": {
			Before: map[string]interface{}{"name": "s", "logpush": true}, After: map[string]interface{}{"name": "s", "logpush": false},
		}}, nil
	}
	drifted, err := judgeTofuRefresh([]byte(plan), schemasForTest(t), map[string][]string{"cloudflare_workers_deployment.main": {"code_update_strategy"}}, putsBack)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cloudflare_worker.gone (deleted)", "cloudflare_worker.main logpush"}
	if !reflect.DeepEqual(drifted, want) {
		t.Errorf("drifted = %v, want %v", drifted, want)
	}
	if !namesSetting(drifted, "logpush") {
		t.Error("namesSetting misses the changed setting")
	}
}

// A value the module leaves to the cloud, which a deploy would keep as the cloud holds it, is not
// drift: asked once, the ordinary plan leaves logpush as the refresh read it.
func TestJudgeTofuRefresh_AValueADeployKeepsIsClean(t *testing.T) {
	plan := `{"resource_drift":[
	 {"address":"cloudflare_worker.main","mode":"managed","type":"cloudflare_worker","provider_name":"registry.opentofu.org/cloudflare/cloudflare",
	  "change":{"actions":["update"],"before":{"name":"s","logpush":false},"after":{"name":"s","logpush":true}}}]}`
	asked := 0
	keeps := func() (map[string]driftsettings.Planned, error) {
		asked++
		return map[string]driftsettings.Planned{"cloudflare_worker.main": {
			Before: map[string]interface{}{"name": "s", "logpush": true}, After: map[string]interface{}{"name": "s", "logpush": true},
		}}, nil
	}
	drifted, err := judgeTofuRefresh([]byte(plan), schemasForTest(t), nil, keeps)
	if err != nil {
		t.Fatal(err)
	}
	if len(drifted) != 0 || asked != 1 {
		t.Errorf("drifted = %v after %d asks, want none after one", drifted, asked)
	}
}

func neverAsked(t *testing.T) func() (map[string]driftsettings.Planned, error) {
	return func() (map[string]driftsettings.Planned, error) {
		t.Error("no change touched a value left to the cloud, so the deploy plan must not run")
		return nil, nil
	}
}

func TestJudgePulumiRefresh_InputsDecideWhatIsASetting(t *testing.T) {
	events := `{"sequence":1,"resOutputsEvent":{"metadata":{"op":"update","urn":"urn:pulumi:dev::p::cloudflare:index/worker:Worker::worker","type":"cloudflare:index/worker:Worker",
	 "old":{"type":"cloudflare:index/worker:Worker","urn":"u","custom":true,"inputs":{"logpush":false,"name":"s"},"outputs":{"logpush":false,"name":"s","deployedOn":"a","tags":[]}},
	 "new":{"type":"cloudflare:index/worker:Worker","urn":"u","custom":true,"inputs":{"logpush":true,"name":"s"},"outputs":{"logpush":true,"name":"s","deployedOn":"b","tags":["handmade"]}},
	 "diffs":["deployedOn","logpush","tags"]}}}
{"sequence":2,"resOutputsEvent":{"metadata":{"op":"update","urn":"urn:pulumi:dev::p::pulumi:providers:cloudflare::cf","type":"pulumi:providers:cloudflare","old":{"custom":true},"new":{"custom":true},"diffs":["version"]}}}`
	// A stream is one event per line; the fixture is wrapped above for reading.
	drifted, err := judgePulumiRefresh(strings.ReplaceAll(strings.ReplaceAll(events, "\n\t ", ""), "\n{", "\n\n{"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"urn:pulumi:dev::p::cloudflare:index/worker:Worker::worker logpush"}
	if !reflect.DeepEqual(drifted, want) {
		t.Errorf("drifted = %v, want %v", drifted, want)
	}
}
