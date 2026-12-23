package providerparity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleNullDefaultFindings(t *testing.T) {
	const variables = `
variable "spec" {
  type = object({
    size   = optional(string)
    count  = optional(number)
    on     = optional(bool)
    zeroed = optional(string, "")
    parent = optional(object({ name = optional(string) }))
  })
}
`
	for _, tc := range []struct {
		name, expr string
		lost       bool
	}{
		{"try never replaces a null", `try(var.spec.size, "a")`, true},
		{"try over a nested read", `try(var.spec.parent.name, "a")`, true},
		{"an empty test lets null through", `var.spec.size != "" ? var.spec.size : "a"`, true},
		{"the same, with try", `try(var.spec.size, "") != "" ? var.spec.size : "a"`, true},
		{"a null lands in a map", `try(var.spec.size, "") != "" ? { s = var.spec.size } : {}`, true},
		{"the arms the other way round", `var.spec.size == "" ? "a" : var.spec.size`, true},
		{"a sentinel test lets null through", `var.spec.size != "OFF" ? var.spec.size : "a"`, true},
		{"a null in text", `"x:${var.spec.size}"`, true},
		{"a null condition", `var.spec.on ? 1 : 2`, true},
		{"a null comparison", `try(var.spec.count, 1) > 1`, true},
		{"a null operand", `var.spec.on && true`, true},
		{"a null argument", `contains(["a"], var.spec.size)`, true},
		{"a null through a local", `"x:${local.alias.name}"`, true},
		{"an unset marker, then a condition", `try(var.spec.on, false) ? 1 : 2`, true},
		{"the default compared with itself", `try(var.spec.size, "a") == "a"`, true},

		{"coalesce", `coalesce(var.spec.size, "a")`, false},
		{"coalesce over try", `coalesce(try(var.spec.parent.name, null), "a")`, false},
		{"try over coalesce", `try(coalesce(var.spec.parent.name, "a"), "a")`, false},
		{"a guard spelled with coalesce", `try(coalesce(var.spec.size), null) != null ? "x:${var.spec.size}" : "a"`, false},
		{"the same guard against empty", `try(coalesce(var.spec.size, ""), "") != "" ? "x:${var.spec.size}" : "a"`, false},
		{"a sentinel test over coalesce", `coalesce(var.spec.size, "a") != "OFF" ? coalesce(var.spec.size, "a") : "a"`, false},
		{"an unset marker", `try(var.spec.size, "")`, false},
		{"unset stays null", `var.spec.size != "" ? var.spec.size : null`, false},
		{"try to null", `try(var.spec.parent.name, null)`, false},
		{"a null check", `var.spec.size != null ? "x:${var.spec.size}" : "a"`, false},
		{"a null check, then a comparison", `var.spec.count != null && var.spec.count > 1`, false},
		{"an equality with another value", `try(var.spec.size, "") == "large"`, false},
		{"an input with a default", `var.spec.zeroed != "" ? var.spec.zeroed : "a"`, false},
		{"handed on as it is", `var.spec.size`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			body := variables + "locals {\n  alias = try(var.spec.parent, null)\n  out   = " + tc.expr + "\n}\n"
			if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			findings, err := moduleNullDefaultFindings(dir)
			if err != nil {
				t.Fatal(err)
			}
			if lost := len(findings) > 0; lost != tc.lost {
				t.Fatalf("%s: got findings %v, want lost = %v", tc.expr, findings, tc.lost)
			}
		})
	}
}

func TestModuleNullDefaultFindingsReadsCountAndForEachGuards(t *testing.T) {
	const module = `
variable "spec" {
  type = object({ on = optional(bool) })
}
resource "x" "guarded" {
  count = var.spec.on != null ? 1 : 0
  value = var.spec.on ? "on" : "off"
}
resource "x" "block" {
  dynamic "y" {
    for_each = var.spec.on != null ? [1] : []
    content {
      value = var.spec.on ? "on" : "off"
    }
  }
}
resource "x" "open" {
  value = var.spec.on ? "on" : "off"
}
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := moduleNullDefaultFindings(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || !strings.HasPrefix(findings[0], "main.tf:18:") {
		t.Fatalf("want only the unguarded read on line 18, got %v", findings)
	}
}

// TestEveryCatalogModuleAppliesItsDefaults holds the real catalog to the rule:
// an input left out gets the module's default, or stays null on purpose.
func TestEveryCatalogModuleAppliesItsDefaults(t *testing.T) {
	findings, err := ModuleNullDefaultFindings(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) > 0 {
		t.Fatalf("%d reads lose a default when the input is left out:\n%s", len(findings), strings.Join(findings, "\n"))
	}
}
