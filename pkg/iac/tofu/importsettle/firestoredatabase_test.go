package importsettle

import (
	"encoding/json"
	"testing"
)

// firestoreState is a state document holding one imported Firestore database,
// its deletion_policy as the importer left it.
func firestoreState(t *testing.T, deletionPolicy any) []byte {
	t.Helper()
	document, err := json.Marshal(map[string]any{"version": 4, "resources": []any{map[string]any{
		"mode": "managed", "type": "google_firestore_database", "name": "this",
		"instances": []any{map[string]any{"attributes": map[string]any{
			"id":              "projects/acme-prod/databases/orders-restored",
			"name":            "orders-restored",
			"deletion_policy": deletionPolicy,
		}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return document
}

// settledFirestore settles the database at google_firestore_database.this with
// the given planned deletion_policy, and returns what the state then holds and
// what was recorded.
func settledFirestore(t *testing.T, imported, planned any) (any, []Settled) {
	t.Helper()
	const address = "google_firestore_database.this"
	got, settled, err := Settle(firestoreState(t, imported), []string{address},
		map[string]map[string]any{address: {"name": "orders-restored", "deletion_policy": planned}})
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
	return state.Resources[0].Instances[0].Attributes["deletion_policy"], settled
}

// An imported Firestore database holds the importer's ABANDON, with which a
// destroy leaves the database running in Google. The module configures DELETE,
// and the import records it, so a purge deletes what it says it deletes.
func TestAnImportedFirestoreDatabaseRecordsTheConfiguredDeletionPolicy(t *testing.T) {
	policy, settled := settledFirestore(t, "ABANDON", "DELETE")
	if policy != "DELETE" {
		t.Fatalf("deletion_policy holds %v, want the configured DELETE", policy)
	}
	if len(settled) != 1 || settled[0].Attribute != "google_firestore_database.this.deletion_policy" || settled[0].Shape != StandInReplaced {
		t.Fatalf("recorded %+v", settled)
	}
}

// A person who chose ABANDON keeps it: the configured value is what is recorded.
func TestAnImportedFirestoreDatabaseConfiguredToAbandonStaysAbandoned(t *testing.T) {
	policy, settled := settledFirestore(t, "ABANDON", "ABANDON")
	if policy != "ABANDON" || len(settled) != 0 {
		t.Fatalf("deletion_policy holds %v, recorded %+v", policy, settled)
	}
}

// A value the importer didn't write (a state Planton applied) is left alone.
func TestAFirestoreDatabaseNotHoldingTheImportersValueIsLeftAlone(t *testing.T) {
	policy, settled := settledFirestore(t, "DELETE", "ABANDON")
	if policy != "DELETE" || len(settled) != 0 {
		t.Fatalf("deletion_policy holds %v, recorded %+v", policy, settled)
	}
}
