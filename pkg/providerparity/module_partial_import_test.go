package providerparity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPartialImportFindings(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "catalog", "gcp", "gcpexample", "iac", "tf")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		t.Helper()
		resources := `
resource "x_child" "this" {
  for_each = toset(["a"])
}
resource "x_single" "this" {
  count = 1
}
`
		if err := os.WriteFile(filepath.Join(module, "main.tf"), []byte(resources+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(`
output "names" {
  value = [for c in var.spec.children : x_child.this[c.id].name]
}
output "other_key_checked" {
  value = [for c in var.spec.children : x_child.this[c.id].name if contains(keys(x_child.this), c.name)]
}
output "one" {
  value = x_child.this["a"].name
}
locals {
  by_name = { for c in var.spec.children : c.id => upper(x_child.this[c.id].name) }
}
`)
	findings, err := PartialImportFindings(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 4 {
		t.Fatalf("got %d findings, want 4:\n%s", len(findings), strings.Join(findings, "\n"))
	}

	write(`
output "names" {
  value = [for c in var.spec.children : x_child.this[c.id].name if contains(keys(x_child.this), c.id)]
}
output "one" {
  value = contains(keys(x_child.this), "a") ? x_child.this["a"].name : ""
}
output "tried" {
  value = { for c in var.spec.children : c.id => try(x_child.this[c.id].name, null) }
}
output "first" {
  value = contains(keys(x_child.this), try(var.spec.children[0].id, "")) ? x_child.this[var.spec.children[0].id].name : ""
}
output "all" {
  value = { for id, child in x_child.this : id => child.name }
}
output "single" {
  value = length(x_single.this) > 0 ? x_single.this[0].name : ""
}
resource "x_grandchild" "this" {
  for_each = x_child.this
  parent   = x_child.this[each.key].id
}
resource "tls_private_key" "ca" {
  for_each  = toset(["a"])
  algorithm = "RSA"
}
locals {
  key = { for name in ["a"] : name => tls_private_key.ca[name].private_key_pem }
}
`)
	if findings, err = PartialImportFindings(root); err != nil || len(findings) != 0 {
		t.Fatalf("got %v, %v; want no findings", findings, err)
	}
}

// TestEveryCatalogModuleSurvivesAPartialImport holds the real catalog to the
// rule: no output or local looks up a child an import has not reached yet.
func TestEveryCatalogModuleSurvivesAPartialImport(t *testing.T) {
	findings, err := PartialImportFindings(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) > 0 {
		t.Fatalf("%d lookups stop an import partway:\n%s", len(findings), strings.Join(findings, "\n"))
	}
}
