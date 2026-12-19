package actioninventory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The authored list never carries AWS's privileged lines: the bundle joins
// them from privileged.yaml, the one place they are drawn, so a list that
// authors them would let two copies drift.
func TestLoadAssignableRolesRefusesAuthoredPrivilegedLines(t *testing.T) {
	root := t.TempDir()
	path := AssignableRolesPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	list := "apiVersion: iac.planton.dev/v1\nkind: AssignableRoles\nmetadata:\n  name: assignable-roles\nspec:\n  awsPrivileged:\n    usesIdentity:\n      - iam:PassRole\n"
	if err := os.WriteFile(path, []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadAssignableRoles(root)
	if err == nil || !strings.Contains(err.Error(), "aws_privileged, which is never authored") {
		t.Fatalf("an authored aws_privileged must be refused, got: %v", err)
	}
}
