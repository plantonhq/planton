package pulumiimportsettle

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

const databaseURN = "urn:pulumi:staging::gcpfirestoredatabase::gcp:firestore/database:Database::orders-restored"

// deployment is an exported stack holding one imported Firestore database, its
// deletionPolicy as the importer left it, beside a resource without an entry.
func deployment(deletionPolicy string) []byte {
	return []byte(`{"manifest":{"time":"2027-01-02T00:00:00Z"},"resources":[
		{"urn":"urn:pulumi:staging::gcpfirestoredatabase::pulumi:pulumi:Stack::gcpfirestoredatabase-staging","type":"pulumi:pulumi:Stack"},
		{"urn":"` + databaseURN + `","type":"gcp:firestore/database:Database","id":"projects/acme-prod/databases/orders-restored",
		 "inputs":{"name":"orders-restored","deletionPolicy":"` + deletionPolicy + `"},
		 "outputs":{"name":"orders-restored","deletionPolicy":"` + deletionPolicy + `","uid":"c0ffee","version":12345678901234567890}}]}`)
}

func policies(t *testing.T, doc []byte) (string, string) {
	t.Helper()
	var d struct {
		Resources []struct {
			Inputs  map[string]any `json:"inputs"`
			Outputs map[string]any `json:"outputs"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(doc, &d); err != nil {
		t.Fatal(err)
	}
	in, _ := d.Resources[1].Inputs["deletionPolicy"].(string)
	out, _ := d.Resources[1].Outputs["deletionPolicy"].(string)
	return in, out
}

// The importer's ABANDON gives way to the program's DELETE, in the inputs the
// next diff reads and the outputs the Delete reads; nothing else moves.
func TestAnImportedFirestoreDatabaseRecordsTheConfiguredDeletionPolicy(t *testing.T) {
	got, settled, err := Settle(deployment("ABANDON"), map[string]map[string]any{databaseURN: {"name": "orders-restored", "deletionPolicy": "DELETE"}})
	if err != nil {
		t.Fatal(err)
	}
	if in, out := policies(t, got); in != "DELETE" || out != "DELETE" {
		t.Fatalf("inputs hold %q and outputs %q, want DELETE in both", in, out)
	}
	if want := []string{databaseURN + ".deletionPolicy"}; !reflect.DeepEqual(Attributes(settled), want) {
		t.Fatalf("recorded %v, want %v", Attributes(settled), want)
	}
	for _, kept := range []string{`12345678901234567890`, `"uid":"c0ffee"`, `"manifest"`} {
		if !strings.Contains(string(got), kept) {
			t.Errorf("lost %s: %s", kept, got)
		}
	}
}

// A program that chose ABANDON keeps it, and a state the importer didn't write
// is left alone: the deployment comes back untouched.
func TestNothingIsRecordedWhenTheStateAlreadyHoldsWhatTheProgramWantsOrIsntTheImporters(t *testing.T) {
	for name, tc := range map[string]struct{ state, configured string }{
		"configured ABANDON":    {"ABANDON", "ABANDON"},
		"applied, not imported": {"DELETE", "ABANDON"},
	} {
		t.Run(name, func(t *testing.T) {
			doc := deployment(tc.state)
			got, settled, err := Settle(doc, map[string]map[string]any{databaseURN: {"deletionPolicy": tc.configured}})
			if err != nil {
				t.Fatal(err)
			}
			if len(settled) != 0 || string(got) != string(doc) {
				t.Fatalf("recorded %v", Attributes(settled))
			}
		})
	}
}

// A resource the import didn't name (no configured inputs given) is never touched.
func TestAResourceWithoutConfiguredInputsIsLeftAlone(t *testing.T) {
	doc := deployment("ABANDON")
	got, settled, err := Settle(doc, nil)
	if err != nil || len(settled) != 0 || string(got) != string(doc) {
		t.Fatalf("recorded %v, err %v", Attributes(settled), err)
	}
}
