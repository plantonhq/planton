package envsecrets

import (
	"reflect"
	"testing"
)

func TestReadsOneGrantPerSecretWhateverItsSpelling(t *testing.T) {
	placement := Placement{Kind: KindService, Project: "acme-staging"}
	got := Reads(placement, []string{
		"projects/acme-shared/secrets/stripe-key",
		"session-key",
		"projects/acme-shared/secrets/stripe-key",
		"session-key",
	})
	want := []Read{
		{Project: "acme-shared", SecretID: "stripe-key"},
		{Project: "acme-staging", SecretID: "session-key"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Reads = %+v, want %+v", got, want)
	}
}

func TestReadsShortNameUsesProviderDefaultWhenPlacementHasNoProject(t *testing.T) {
	got := Reads(Placement{Kind: KindJob}, []string{"session-key"})
	want := []Read{{SecretID: "session-key"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Reads = %+v, want %+v", got, want)
	}
	if name := ReadResourceName(Placement{Kind: KindJob}, got[0]); name != "runjob-read-session-key" {
		t.Fatalf("ReadResourceName = %q", name)
	}
}

func TestReadResourceNameCarriesTheProjectWhenKnown(t *testing.T) {
	name := ReadResourceName(Placement{Kind: KindWorkerPool}, Read{Project: "acme-shared", SecretID: "stripe-key"})
	if name != "runpool-read-acme-shared-stripe-key" {
		t.Fatalf("ReadResourceName = %q", name)
	}
}
