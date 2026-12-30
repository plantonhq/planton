package verify

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSameInstantReadsMillisecondsAndSecondsAlike(t *testing.T) {
	same, err := sameInstant("2026-12-29T22:45:39.000Z", "2026-12-29T22:45:39Z")
	if err != nil || !same {
		t.Fatalf("want the same instant, got %t (%v)", same, err)
	}
	same, err = sameInstant("2026-12-29T22:44:12.930Z", "2026-12-29T22:45:39.612Z")
	if err != nil || same {
		t.Fatalf("a recreated bucket's date must differ, got %t (%v)", same, err)
	}
}

func TestDeclaredR2SettingsReadsPublicAccessAndLockRules(t *testing.T) {
	cases := map[string]r2SettingsWant{
		"spec:\n  publicAccess: true\n  lock:\n    rules:\n      - id: a\n      - id: b\n": {publicAccess: true, lockRules: 2},
		"spec:\n  bucketName: b\n": {},
	}
	for manifest, want := range cases {
		path := filepath.Join(t.TempDir(), "m.yaml")
		if err := os.WriteFile(path, []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := declaredR2Settings(path)
		if err != nil || got != want {
			t.Fatalf("%q: got %+v (%v), want %+v", manifest, got, err, want)
		}
	}
}
