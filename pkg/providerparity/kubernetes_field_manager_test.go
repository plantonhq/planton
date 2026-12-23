package providerparity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKubectlManifestFieldManagerFindings(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "catalog", "kubernetes", "kubernetesexample", "iac", "tf")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(module, "main.tf"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(`
resource "kubectl_manifest" "default_manager" {
  yaml_body         = "x"
  server_side_apply = true
}
resource "kubectl_manifest" "client_side" {
  yaml_body       = "x"
  field_manager   = "planton"
  force_conflicts = true
}
resource "kubectl_manifest" "foreign" {
  yaml_body         = "x"
  server_side_apply = true
  field_manager     = "terraform"
}
resource "kubectl_manifest" "refuses" {
  yaml_body         = "x"
  server_side_apply = true
  field_manager     = "planton"
}
`)
	findings, err := KubectlManifestFieldManagerFindings(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 4 {
		t.Fatalf("got %d findings, want 4:\n%s", len(findings), strings.Join(findings, "\n"))
	}
	for _, want := range []string{"kubectl_manifest.default_manager) applies as kubectl's default", "kubectl_manifest.client_side) applies client-side", `kubectl_manifest.foreign) applies as "terraform"`, "kubectl_manifest.refuses) refuses a field another manager wrote"} {
		if !strings.Contains(strings.Join(findings, "\n"), want) {
			t.Errorf("no finding says %q:\n%s", want, strings.Join(findings, "\n"))
		}
	}

	write(`
resource "kubectl_manifest" "this" {
  yaml_body         = "x"
  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
}
resource "kubectl_manifest" "replicas" {
  yaml_body         = "x"
  server_side_apply = true
  field_manager     = "planton-replicas"
}
`)
	if findings, err = KubectlManifestFieldManagerFindings(root); err != nil || len(findings) != 0 {
		t.Fatalf("got %v, %v; want no findings", findings, err)
	}
}

// TestEveryCatalogKubectlManifestAppliesAsPlanton holds the real catalog to
// the rule: every kubectl_manifest applies server-side under the catalog's
// field manager.
func TestEveryCatalogKubectlManifestAppliesAsPlanton(t *testing.T) {
	findings, err := KubectlManifestFieldManagerFindings(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) > 0 {
		t.Fatalf("%d kubectl_manifest resources do not apply as %q:\n%s", len(findings), KubectlManifestFieldManager, strings.Join(findings, "\n"))
	}
}
