package importsettle

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// store is a state document holding one resource of the given type, with an
// optional index_key and the given value of force.
func store(resourceType, indexKey, force string) []byte {
	if indexKey != "" {
		indexKey = `"index_key":` + indexKey + `,`
	}
	return []byte(fmt.Sprintf(`{"version":4,"serial":12345678901234567890,"lineage":"l","resources":[
		{"mode":"managed","type":%q,"name":"main","instances":[{%s"attributes":{"id":"a<b","force":%s}}]}]}`,
		resourceType, indexKey, force))
}

func TestAnImportedStoreGetsTheProvidersDefault(t *testing.T) {
	for name, tc := range map[string]struct{ indexKey, address string }{
		"single":    {"", "cloudflare_secrets_store.main"},
		"by number": {"0", "cloudflare_secrets_store.main[0]"},
		"by key":    {`"a"`, `cloudflare_secrets_store.main["a"]`},
	} {
		t.Run(name, func(t *testing.T) {
			got, recorded, err := settleAll(store("cloudflare_secrets_store", tc.indexKey, "null"), []string{tc.address})
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{tc.address + ".force"}; !reflect.DeepEqual(recorded, want) {
				t.Fatalf("recorded %v, want %v", recorded, want)
			}
			// Everything else is kept, the large number and the unescaped text included.
			for _, want := range []string{`"force": false`, `12345678901234567890`, `"a<b"`} {
				if !strings.Contains(string(got), want) {
					t.Errorf("the state lost %s:\n%s", want, got)
				}
			}
			if again, recorded, err := settleAll(got, []string{tc.address}); err != nil || recorded != nil || string(again) != string(got) {
				t.Errorf("a second import of the same store must change nothing: %v %v", recorded, err)
			}
		})
	}
}

func TestEverythingElseIsLeftUntouched(t *testing.T) {
	const address = "cloudflare_secrets_store.main"
	for name, tc := range map[string]struct {
		document  []byte
		addresses []string
	}{
		"a value someone set":        {store("cloudflare_secrets_store", "", "true"), []string{address}},
		"a store not being imported": {store("cloudflare_secrets_store", "", "null"), []string{"cloudflare_secrets_store.other"}},
		"another resource type":      {store("cloudflare_queue", "", "null"), []string{"cloudflare_queue.main"}},
		"an empty state":             {[]byte(`{"version":4,"resources":[]}`), []string{address}},
	} {
		t.Run(name, func(t *testing.T) {
			got, recorded, err := settleAll(tc.document, tc.addresses)
			if err != nil {
				t.Fatal(err)
			}
			if recorded != nil || string(got) != string(tc.document) {
				t.Fatalf("recorded %v and returned:\n%s", recorded, got)
			}
		})
	}
}

func TestAStateThatIsNotJSONIsRefused(t *testing.T) {
	if _, _, err := settleAll([]byte("not a state"), nil); err == nil {
		t.Fatal("expected an error")
	}
}

// settleAll is Settle with no planned values, returning what it recorded as
// bare "address.attribute" words, as the provider-default tests read them.
func settleAll(document []byte, addresses []string) ([]byte, []string, error) {
	got, settled, err := Settle(document, addresses, nil)
	var words []string
	for _, s := range settled {
		words = append(words, s.Attribute)
	}
	return got, words, err
}

func TestADatastreamImportGetsTheProvidersDefault(t *testing.T) {
	for _, kind := range []string{"google_datastream_private_connection", "google_datastream_stream"} {
		document := []byte(`{"version":4,"resources":[{"mode":"managed","type":"` + kind +
			`","name":"this","instances":[{"attributes":{"id":"x","create_without_validation":null}}]}]}`)
		got, settled, err := Settle(document, []string{kind + ".this"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(settled) != 1 || settled[0].Shape != ProviderDefault || !strings.Contains(string(got), `"create_without_validation": false`) {
			t.Errorf("%s: settled %v:\n%s", kind, settled, got)
		}
	}
}

func redshift(secretArn, manage string) []byte {
	return []byte(`{"version":4,"resources":[{"mode":"managed","type":"aws_redshift_cluster","name":"this","instances":[{"attributes":` +
		`{"id":"c","master_password_secret_arn":` + secretArn + `,"manage_master_password":` + manage + `}}]}]}`)
}

func TestARedshiftClusterWhosePasswordAWSManagesSaysSo(t *testing.T) {
	got, settled, err := Settle(redshift(`"arn:aws:secretsmanager:us-west-2:1:secret:rs"`, "null"), []string{"aws_redshift_cluster.this"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Settled{{Attribute: "aws_redshift_cluster.this.manage_master_password", Shape: ImpliedValue}}
	if !reflect.DeepEqual(settled, want) || !strings.Contains(string(got), `"manage_master_password": true`) {
		t.Fatalf("settled %v:\n%s", settled, got)
	}
}

func TestARedshiftClusterWithItsOwnPasswordIsLeftAlone(t *testing.T) {
	for name, document := range map[string][]byte{
		"no secret":           redshift("null", "null"),
		"an empty secret ARN": redshift(`""`, "null"),
		"a value already set": redshift(`"arn:aws:secretsmanager:us-west-2:1:secret:rs"`, "false"),
	} {
		t.Run(name, func(t *testing.T) {
			got, settled, err := Settle(document, []string{"aws_redshift_cluster.this"}, nil)
			if err != nil || settled != nil || string(got) != string(document) {
				t.Fatalf("settled %v (%v):\n%s", settled, err, got)
			}
		})
	}
}

func TestOnlyACertificateAndAKubectlManifestNeedAPlan(t *testing.T) {
	got := PlannedAddresses([]string{
		"azurerm_container_app_environment_certificate.main",
		`module.env["a.b"].azurerm_container_app_environment_certificate.main["x.y"]`,
		"aws_redshift_cluster.this",
		"cloudflare_secrets_store.main[0]",
		`kubectl_manifest.documents["apps/v1/Deployment//web"]`,
	})
	want := []string{
		"azurerm_container_app_environment_certificate.main",
		`module.env["a.b"].azurerm_container_app_environment_certificate.main["x.y"]`,
		`kubectl_manifest.documents["apps/v1/Deployment//web"]`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if PlannedAddresses([]string{"aws_redshift_cluster.this"}) != nil {
		t.Fatal("no address needs a plan, so none must be named")
	}
}

// adoption is one kubectl_manifest as a prove run logged it, right after its
// import: the attributes the importer wrote and the module's planned values.
type adoption struct {
	Imported map[string]any `json:"imported"`
	Planned  map[string]any `json:"planned"`
}

func loadAdoption(t *testing.T, name string) adoption {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var a adoption
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// settleManifest settles the adoption as kubectl_manifest.this and returns the
// attributes the state then holds, with the attribute names it recorded.
func settleManifest(t *testing.T, a adoption) (map[string]any, []string) {
	t.Helper()
	const address = "kubectl_manifest.this"
	document, err := json.Marshal(map[string]any{"version": 4, "resources": []any{map[string]any{
		"mode": "managed", "type": "kubectl_manifest", "name": "this",
		"instances": []any{map[string]any{"attributes": a.Imported}}}}})
	if err != nil {
		t.Fatal(err)
	}
	got, settled, err := Settle(document, []string{address}, map[string]map[string]any{address: a.Planned})
	if err != nil {
		t.Fatal(err)
	}
	var state struct {
		Resources []struct {
			Instances []struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"instances"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(got, &state); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range settled {
		if s.Shape != StandInReplaced {
			t.Errorf("%s recorded as %q", s.Attribute, s.Shape)
		}
		names = append(names, strings.TrimPrefix(s.Attribute, address+"."))
	}
	return state.Resources[0].Instances[0].Attributes, names
}

// The importer's stand-ins every logged adoption carried: every apply option
// at its default, and the live object as yaml_body.
func TestAnAdoptedManifestHeldByTheClusterRecordsTheConfiguration(t *testing.T) {
	for _, name := range []string{
		"deployment-workload",       // status, server defaults and managed fields on the live side
		"deployment-rollout-waiter", // the waiter's identity-only manifest, on the same Deployment
		"job-read-write-mount",      // readOnly: false configured, dropped by the API server
		"statefulset-claim",         // the same, in a claim's mount
	} {
		t.Run(name, func(t *testing.T) {
			a := loadAdoption(t, name)
			attributes, recorded := settleManifest(t, a)
			for _, attribute := range append(StandInSettings("kubectl_manifest"), "yaml_body", "yaml_body_parsed") {
				if a.Planned[attribute] == nil {
					continue
				}
				if !sameValue(attributes[attribute], a.Planned[attribute]) {
					t.Errorf("%s holds %v, want the configured %v", attribute, attributes[attribute], a.Planned[attribute])
				}
			}
			if !contains(recorded, "yaml_body") || !contains(recorded, "field_manager") {
				t.Errorf("recorded %v", recorded)
			}
			if attributes["id"] != a.Imported["id"] {
				t.Errorf("the id moved: %v", attributes["id"])
			}
		})
	}
}

func TestTheRolloutWaitersDeleteSendsNothingOnceSettled(t *testing.T) {
	a := loadAdoption(t, "deployment-rollout-waiter")
	if a.Imported["apply_only"] != false {
		t.Fatalf("the fixture no longer shows the importer's default: %v", a.Imported["apply_only"])
	}
	if attributes, _ := settleManifest(t, a); attributes["apply_only"] != true {
		t.Fatalf("apply_only is %v: a replacement of the waiter would delete the workload", attributes["apply_only"])
	}
}

func TestALiveObjectThatDiffersKeepsItsManifestButTakesTheSettings(t *testing.T) {
	for name, edit := range map[string]func(planned string) string{
		"another image": func(p string) string {
			return strings.Replace(p, `"image": "nginx:1.27-alpine"`, `"image": "nginx:1.28-alpine"`, 1)
		},
		"a field the cluster lacks": func(p string) string {
			return strings.Replace(p, `"restartPolicy": "Always"`, `"restartPolicy": "Always"`+"\n"+`      "hostNetwork": true`, 1)
		},
		"an integer against a float": func(p string) string { return strings.Replace(p, `"containerPort": 80`, `"containerPort": 80.0`, 1) },
	} {
		t.Run(name, func(t *testing.T) {
			a := loadAdoption(t, "deployment-workload")
			planned := a.Planned["yaml_body"].(string)
			changed := edit(planned)
			if changed == planned {
				t.Fatal("the edit found nothing to change in the fixture")
			}
			a.Planned["yaml_body"] = changed
			attributes, recorded := settleManifest(t, a)
			if attributes["yaml_body"] != a.Imported["yaml_body"] || contains(recorded, "yaml_body") || contains(recorded, "yaml_body_parsed") {
				t.Errorf("the configured manifest was recorded over a live object that differs: %v", recorded)
			}
			if attributes["field_manager"] != "planton" || attributes["server_side_apply"] != true {
				t.Errorf("the settings must be recorded whatever the manifest: %v", recorded)
			}
		})
	}
}

func TestAHandSetReadOnlyMountIsADifference(t *testing.T) {
	a := loadAdoption(t, "statefulset-claim")
	live := a.Imported["yaml_body"].(string)
	marked := strings.Replace(live, "mountPath: /data\n", "mountPath: /data\n          readOnly: true\n", 1)
	if marked == live {
		t.Fatal("the fixture has no /data mount to mark")
	}
	a.Imported["yaml_body"] = marked
	if attributes, _ := settleManifest(t, a); attributes["yaml_body"] != marked {
		t.Fatal("a live read-only mount must not read as the configured read-write one")
	}
}

func TestAManifestPlantonAppliedIsLeftAsItWas(t *testing.T) {
	a := loadAdoption(t, "deployment-workload")
	applied := map[string]any{}
	for k, v := range a.Planned {
		applied[k] = v
	}
	applied["id"] = a.Imported["id"]
	applied["field_manager"] = "planton-old"
	a.Imported = applied
	a.Planned["yaml_body"] = strings.Replace(a.Planned["yaml_body"].(string), `"image": "nginx:1.27-alpine"`, `"image": "nginx:1.28-alpine"`, 1)
	if _, recorded := settleManifest(t, a); recorded != nil {
		t.Fatalf("a state without the importer's mark is Planton's own and must not change: %v", recorded)
	}
}

func TestAnUnknownPlannedManifestIsNeverRecorded(t *testing.T) {
	a := loadAdoption(t, "deployment-workload")
	a.Planned["yaml_body"] = nil
	attributes, recorded := settleManifest(t, a)
	if attributes["yaml_body"] != a.Imported["yaml_body"] || contains(recorded, "yaml_body_parsed") {
		t.Fatalf("recorded %v", recorded)
	}
}

func TestWhatALiveObjectHolds(t *testing.T) {
	for name, tc := range map[string]struct {
		desired, live string
		want          bool
	}{
		"a null the cluster omits":            {"a: null\nb: 1", "b: 1", true},
		"a null the cluster sets":             {"a: null", "a: 1", false},
		"an empty map and list":               {"a: {}\nb: []\nc: 1", "c: 1", true},
		"a list of another length":            {"a: [1, 2]", "a: [1, 2, 3]", false},
		"a field only the cluster has":        {"a: 1", "a: 1\nb: 2", true},
		"space around a string":               {"a: \"x\"", "a: \" x \"", true},
		"a false the API server drops":        {"containers: [{volumeMounts: [{name: v, readOnly: false}]}]", "containers: [{volumeMounts: [{name: v}]}]", true},
		"a false in an init container":        {"initContainers: [{volumeMounts: [{readOnly: false}]}]", "initContainers: [{volumeMounts: [{}]}]", true},
		"a false in a claim":                  {"volumes: [{persistentVolumeClaim: {claimName: c, readOnly: false}}]", "volumes: [{persistentVolumeClaim: {claimName: c}}]", true},
		"a false anywhere else":               {"automountServiceAccountToken: false", "{}", false},
		"a false read-only mount set to true": {"containers: [{volumeMounts: [{readOnly: false}]}]", "containers: [{volumeMounts: [{readOnly: true}]}]", false},
	} {
		t.Run(name, func(t *testing.T) {
			planned := map[string]any{"yaml_body": tc.desired}
			imported := map[string]any{"yaml_body": tc.live}
			if got := kubectlLiveHoldsManifest(planned, imported); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTheOverrideNamespaceIsPartOfTheManifest(t *testing.T) {
	live := map[string]any{"yaml_body": "metadata: {name: a, namespace: team}"}
	if !kubectlLiveHoldsManifest(map[string]any{"yaml_body": "metadata: {name: a}", "override_namespace": "team"}, live) {
		t.Error("the override names the live namespace")
	}
	if kubectlLiveHoldsManifest(map[string]any{"yaml_body": "metadata: {name: a}", "override_namespace": "other"}, live) {
		t.Error("an override naming another namespace is a difference")
	}
}

func TestOnlyTheImportersDocumentCarriesItsMark(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want bool
	}{
		"managed fields":       {"metadata: {name: a, managedFields: [{manager: kubectl}]}", true},
		"a status":             {"metadata: {name: a}\nstatus: {}", true},
		"a configured one":     {"metadata: {name: a}\nspec: {}", false},
		"empty managed fields": {"metadata: {name: a, managedFields: []}", false},
		"not YAML":             {"[", false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := kubectlImporterWrote(map[string]any{"yaml_body": tc.body}); got != tc.want {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func contains(words []string, word string) bool {
	for _, w := range words {
		if w == word {
			return true
		}
	}
	return false
}
