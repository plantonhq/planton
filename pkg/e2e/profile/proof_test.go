package profile

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// Every proof record parses, names only groups its kind's manifest holds,
// and agrees with the manifest's flags: a group reads proven exactly when
// some engine's proof held it. The prover writes both together; this keeps a
// hand edit of either from leaving the other behind.
func TestEveryProofRecordAgreesWithItsManifest(t *testing.T) {
	root := proofRepoRoot(t)
	matches, err := filepath.Glob(filepath.Join(root, "catalog", "*", "*", "e2e", "proof.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var problems []string
	for _, path := range matches {
		rel, _ := filepath.Rel(root, path)
		parts := strings.Split(rel, string(filepath.Separator))
		provider, kindDir := parts[1], parts[2]
		proof, err := LoadKindProof(root, provider, kindDir)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		manifest, err := permissions.Load(root, provider, kindDir)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		held := map[string]bool{}
		for _, engine := range proof.GetSpec().GetEngines() {
			for _, g := range engine.GetGranted() {
				held[g.GetKey()] = true
			}
		}
		groups := map[string]bool{}
		for _, g := range permissions.Groups(manifest) {
			groups[g.Key] = true
			if proven := g.Provenance == permissionsv1.Provenance_proven; proven != held[g.Key] {
				problems = append(problems, rel+": group "+g.Key+" reads "+g.Provenance.String()+
					" in iac/permissions.yaml, but the proof record says otherwise")
			}
		}
		for key := range held {
			if !groups[key] {
				problems = append(problems, rel+": names group "+key+", which iac/permissions.yaml does not hold")
			}
		}
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		t.Fatalf("%d proof record finding(s):\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
}

func proofRepoRoot(t *testing.T) string {
	t.Helper()
	if os.Getenv("TEST_WORKSPACE") != "" {
		t.Skip("repo-reading test; skipped under Bazel")
	}
	_, thisFile, _, _ := runtime.Caller(0)
	dir := filepath.Dir(thisFile)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from the test file")
		}
		dir = parent
	}
}
