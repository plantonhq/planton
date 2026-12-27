package providerparity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeModuleFile writes one file of a synthetic catalog module.
func writeModuleFile(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, "catalog", "azure", "azureexample", "iac", rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestIdentityTagOrderFindings(t *testing.T) {
	root := t.TempDir()
	writeModuleFile(t, root, "tf/locals.tf", `
locals {
  base_tags = {
    "planton_dev_kind" = "azureexample"
    "planton_dev_name" = var.metadata.name
  }
  id_tag = var.metadata.id != "" ? { "planton_dev_id" = var.metadata.id } : {}

  user_last = merge(local.base_tags, local.id_tag, var.spec.tags)
  pool_last = merge(var.spec.tags, local.base_tags, var.spec.pool.tags)

  planton_tags = ["planton_dev_name:${var.metadata.name}"]
  list_unfiltered = distinct(concat(coalesce(var.spec.list_tags, []), local.planton_tags))

  # A fixed key whose value comes from the spec is no person's key.
  fixed_after = merge(local.base_tags, var.spec.flag ? { "example.com/flag" = "on" } : {})
}
`)
	writeModuleFile(t, root, "tf/main.tf", `
resource "azurerm_example" "this" {
  for_each = { for v in var.spec.versions : v.name => v }
  tags     = merge(local.base_tags, each.value.tags)
}
`)
	writeModuleFile(t, root, "pulumi/module/locals.go", `package module

func initializeLocals(target *Example) *Locals {
	locals := &Locals{}
	locals.AzureTags = map[string]string{
		azuretagkeys.ResourceName: target.Metadata.Name,
	}
	if target.Metadata.Id != "" {
		locals.AzureTags[azuretagkeys.ResourceId] = target.Metadata.Id
	}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	return locals
}

func poolTags(locals *Locals, pool *Pool) map[string]string {
	tags := map[string]string{}
	for k, v := range locals.AzureTags {
		tags[k] = v
	}
	for k, v := range pool.Tags {
		tags[k] = v
	}
	return tags
}

func listTags(locals *Locals, spec *Spec) []string {
	var out []string
	for _, t := range spec.Tags {
		out = append(out, t)
	}
	for k, v := range locals.AzureTags {
		out = append(out, k+":"+v)
	}
	return out
}
`)

	findings, err := IdentityTagOrderFindings(root)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(findings, "\n")
	for _, want := range []string{
		"tf/locals.tf:9: merge() puts var.spec.tags after Planton's identity keys",
		"tf/locals.tf:10: merge() puts var.spec.pool.tags after Planton's identity keys",
		"tf/locals.tf:13: concat() joins the argument",
		"tf/main.tf:4: merge() puts each.value.tags after Planton's identity keys",
		"locals.go:12: copying target.Spec.Tags into locals.AzureTags after Planton's identity keys",
		"locals.go:23: copying pool.Tags into tags after Planton's identity keys",
		"locals.go:31: out joins spec.Tags to Planton's identity tags unfiltered",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("no finding says %q:\n%s", want, joined)
		}
	}
	if len(findings) != 7 {
		t.Fatalf("got %d findings, want 7:\n%s", len(findings), joined)
	}

	// The same module with the manifest's entries first and the identity keys
	// last, and the list filtered, has nothing to say.
	writeModuleFile(t, root, "tf/locals.tf", `
locals {
  base_tags = {
    "planton_dev_kind" = "azureexample"
    "planton_dev_name" = var.metadata.name
  }
  id_tag = var.metadata.id != "" ? { "planton_dev_id" = var.metadata.id } : {}

  user_first = merge(var.spec.tags, local.base_tags, local.id_tag)
  pool_first = merge(var.spec.tags, var.spec.pool.tags, local.base_tags, local.id_tag)

  planton_tags = ["planton_dev_name:${var.metadata.name}"]
  user_tags    = [for t in coalesce(var.spec.list_tags, []) : t if !startswith(t, "planton_dev_")]
  list_tags    = distinct(concat(local.user_tags, local.planton_tags))

  fixed_after = merge(local.base_tags, var.spec.flag ? { "example.com/flag" = "on" } : {})
}
`)
	writeModuleFile(t, root, "tf/main.tf", `
resource "azurerm_example" "this" {
  for_each = { for v in var.spec.versions : v.name => v }
  tags     = merge(each.value.tags, local.base_tags)
}
`)
	writeModuleFile(t, root, "pulumi/module/locals.go", `package module

func initializeLocals(target *Example) *Locals {
	locals := &Locals{}
	locals.AzureTags = map[string]string{}
	for k, v := range target.Spec.Tags {
		locals.AzureTags[k] = v
	}
	locals.AzureTags[azuretagkeys.ResourceName] = target.Metadata.Name
	if target.Metadata.Id != "" {
		locals.AzureTags[azuretagkeys.ResourceId] = target.Metadata.Id
	}
	return locals
}

func poolTags(locals *Locals, pool *Pool) map[string]string {
	tags := map[string]string{}
	for k, v := range pool.Tags {
		tags[k] = v
	}
	for k, v := range locals.AzureTags {
		tags[k] = v
	}
	return tags
}

func guardedLabels(labels map[string]string, spec *Spec) {
	labels[kuberneteslabelkeys.ResourceName] = "x"
	for k, v := range spec.Labels {
		if _, isIdentityKey := labels[k]; !isIdentityKey {
			labels[k] = v
		}
	}
}

func listTags(locals *Locals, spec *Spec) []string {
	var out []string
	for _, t := range spec.Tags {
		if strings.HasPrefix(t, "planton_dev_") {
			continue
		}
		out = append(out, t)
	}
	for k, v := range locals.AzureTags {
		out = append(out, k+":"+v)
	}
	return out
}
`)
	if findings, err = IdentityTagOrderFindings(root); err != nil || len(findings) != 0 {
		t.Fatalf("got %v, %v; want no findings", findings, err)
	}
}

// TestEveryCatalogModuleLetsIdentityKeysWin holds the real catalog to the
// rule: on both engines, a person's tag or label never replaces one of
// Planton's identity keys.
func TestEveryCatalogModuleLetsIdentityKeysWin(t *testing.T) {
	findings, err := IdentityTagOrderFindings(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) > 0 {
		t.Fatalf("%d places let a person's tag or label replace a Planton identity key:\n%s", len(findings), strings.Join(findings, "\n"))
	}
}
