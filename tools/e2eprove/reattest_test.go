package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// memorySource is a module tree held in memory, with the license files every
// module archive carries.
type memorySource map[string]string

func (m memorySource) Tracked(path string) ([]string, error) {
	var out []string
	for name := range m {
		if strings.HasPrefix(name, path+"/") {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (m memorySource) Read(path string) ([]byte, error) {
	if content, ok := m[path]; ok {
		return []byte(content), nil
	}
	return nil, os.ErrNotExist
}

func module(files map[string]string) memorySource {
	src := memorySource{"LICENSE": "license", "NOTICE": "notice"}
	for name, content := range files {
		src["catalog/aws/awsthing/iac/tf/"+name] = content
	}
	return src
}

func testRename(t *testing.T) *labelKeyRename {
	t.Helper()
	rename, err := loadLabelKeyRename(filepath.Join("testdata", "label-key-rename.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return rename
}

const dir = "catalog/aws/awsthing/iac/tf"

const provenTags = `locals {
  # Resource-identity tags.
  aws_tags = {
    "Name"                     = local.name
    "planton.ai/resource"      = "true"
    "planton.ai/organization"  = var.metadata.org
    "planton.ai/environment"   = var.metadata.env
    "planton.ai/resource-kind" = "AwsThing"
    "planton.ai/resource-id"   = var.metadata.id
  }
}
`

const renamedTags = `locals {
  # Identity tags, under planton.dev.
  aws_tags = {
    "Name"             = local.name
    "planton.dev/org"  = var.metadata.org
    "planton.dev/env"  = var.metadata.env
    "planton.dev/kind" = "AwsThing"
    "planton.dev/id"   = var.metadata.id
  }
}
`

func TestARenameOnlyModuleIsReattested(t *testing.T) {
	rename := testRename(t).forProvider("aws")
	diff, err := moduleDifference(module(map[string]string{"locals.tf": provenTags}), module(map[string]string{"locals.tf": renamedTags}), labelRenameChange{rename}, dir)
	if err != nil || diff != "" {
		t.Fatalf("a rename-only module, a dropped marker, re-aligned = and a reworded comment must re-attest; got %q, %v", diff, err)
	}
}

func TestAGoogleLabelBlockIsReattested(t *testing.T) {
	rename := testRename(t).forProvider("gcp")
	proven := "labels = {\n  \"planton-ai_resource\" = \"true\"\n  \"planton-ai_organization\" = var.metadata.org\n  \"planton-ai_kind\" = \"gcpthing\"\n}\n"
	today := "labels = {\n  \"planton_dev_org\"  = var.metadata.org\n  \"planton_dev_kind\" = \"gcpthing\"\n}\n"
	diff, err := moduleDifference(module(map[string]string{"main.tf": proven}), module(map[string]string{"main.tf": today}), labelRenameChange{rename}, dir)
	if err != nil || diff != "" {
		t.Fatalf("got %q, %v", diff, err)
	}
}

func TestAnyChangeBeyondTheRenameGoesLive(t *testing.T) {
	rename := testRename(t).forProvider("aws")
	changed := strings.Replace(renamedTags, `"AwsThing"`, `"AwsOtherThing"`, 1)
	diff, _ := moduleDifference(module(map[string]string{"locals.tf": provenTags}), module(map[string]string{"locals.tf": changed}), labelRenameChange{rename}, dir)
	if diff == "" {
		t.Fatal("a changed value must send the kind live")
	}
	extra := module(map[string]string{"locals.tf": renamedTags, "extra.tf": "resource \"aws_thing\" \"x\" {}\n"})
	if diff, _ := moduleDifference(module(map[string]string{"locals.tf": provenTags}), extra, labelRenameChange{rename}, dir); !strings.Contains(diff, "extra.tf") {
		t.Fatalf("a new file must send the kind live; got %q", diff)
	}
}

func TestOnlyADroppedMarkerSetToTrueIsForgiven(t *testing.T) {
	rename := testRename(t).forProvider("aws")
	proven := strings.Replace(provenTags, `"planton.ai/resource"      = "true"`, `"planton.ai/resource"      = var.flag`, 1)
	if diff, _ := moduleDifference(module(map[string]string{"locals.tf": proven}), module(map[string]string{"locals.tf": renamedTags}), labelRenameChange{rename}, dir); diff == "" {
		t.Fatal("a dropped key that carried a value other than \"true\" must send the kind live")
	}
}

func TestAnApiVersionIsNeverRewritten(t *testing.T) {
	rename := testRename(t).forProvider("kubernetes")
	if got := rename.apply(`api_version = "planton.ai/v1"`); got != `api_version = "planton.ai/v1"` {
		t.Fatalf("planton.ai/v1 is a CRD group's version, not a label key; got %q", got)
	}
	if got := rename.apply(`"planton.ai/crd-source" = "x"`); got != `"planton.dev/crd-source" = "x"` {
		t.Fatalf("got %q", got)
	}
}

func TestAzurePairsApplyOnlyToAzure(t *testing.T) {
	all := testRename(t)
	if got := all.forProvider("aws").apply(`"organization" = var.org`); got != `"organization" = var.org` {
		t.Fatalf("an Azure-only pair rewrote an AWS module: %q", got)
	}
	if got := all.forProvider("azure").apply(`"organization" = var.org`); got != `"planton_dev_org" = var.org` {
		t.Fatalf("got %q", got)
	}
	if got := all.forProvider("azure").apply(`output "resource_id" {`); got != `output "resource_id" {` {
		t.Fatalf("an Azure tag pair renamed an output: %q", got)
	}
}

func TestAnExactKeyNeverMatchesALongerKey(t *testing.T) {
	rename := &labelKeyRename{Keys: []renamePair{{From: "planton.ai/name", To: "planton.dev/name"}}}
	if got := rename.apply(`"planton.ai/namespace"`); got != `"planton.ai/namespace"` {
		t.Fatalf("planton.ai/name matched inside planton.ai/namespace: %q", got)
	}
}

const provenNamespace = `resource "kubernetes_namespace_v1" "this" {
  count = var.create_namespace ? 1 : 0
  metadata {
    name = var.namespace
  }
}
`

const waitingNamespace = `resource "kubernetes_namespace_v1" "this" {
  count = var.create_namespace ? 1 : 0
  metadata {
    name = var.namespace
  }

  # A namespace is gone only once every finalizer in it is released.
  timeouts {
    delete = "45m"
  }
}
`

func TestADeleteWaitOnlyModuleIsReattested(t *testing.T) {
	diff, err := moduleDifference(module(map[string]string{"main.tf": provenNamespace}), module(map[string]string{"main.tf": waitingNamespace}), deleteWaitChange{}, dir)
	if err != nil || diff != "" {
		t.Fatalf("a module that only gained a timeouts block must re-attest; got %q, %v", diff, err)
	}
	retuned := strings.Replace(waitingNamespace, `"45m"`, `"20m"`, 1)
	if diff, _ := moduleDifference(module(map[string]string{"main.tf": waitingNamespace}), module(map[string]string{"main.tf": retuned}), deleteWaitChange{}, dir); diff != "" {
		t.Fatalf("a retuned wait must re-attest; got %q", diff)
	}
	oneLine := strings.Replace(provenNamespace, "  count", "  timeouts { delete = \"45m\" }\n  count", 1)
	if diff, _ := moduleDifference(module(map[string]string{"main.tf": provenNamespace}), module(map[string]string{"main.tf": oneLine}), deleteWaitChange{}, dir); diff != "" {
		t.Fatalf("a one-line timeouts block must re-attest; got %q", diff)
	}
}

func TestAnyChangeBeyondTheDeleteWaitGoesLive(t *testing.T) {
	proven := module(map[string]string{"main.tf": provenNamespace})
	argument := strings.Replace(waitingNamespace, "name = var.namespace", "name = var.namespace\n    labels = var.labels", 1)
	if diff, _ := moduleDifference(proven, module(map[string]string{"main.tf": argument}), deleteWaitChange{}, dir); !strings.Contains(diff, "labels") {
		t.Fatalf("a new argument must send the kind live, naming it; got %q", diff)
	}
	resource := waitingNamespace + "resource \"kubernetes_role_v1\" \"x\" {\n  timeouts {\n    delete = \"5m\"\n  }\n}\n"
	if diff, _ := moduleDifference(proven, module(map[string]string{"main.tf": resource}), deleteWaitChange{}, dir); diff == "" {
		t.Fatal("a new resource carrying a timeouts block must still send the kind live")
	}
	variable := module(map[string]string{"main.tf": waitingNamespace, "variables.tf": "variable \"labels\" {}\n"})
	if diff, _ := moduleDifference(proven, variable, deleteWaitChange{}, dir); !strings.Contains(diff, "variables.tf") {
		t.Fatalf("a new file must send the kind live; got %q", diff)
	}
}

func TestACommentOnlyModuleIsReattested(t *testing.T) {
	reworded := strings.Replace(provenNamespace, "count = var.create_namespace ? 1 : 0", "# The namespace is made only when the spec asks for it.\n  count = var.create_namespace ? 1 : 0", 1)
	if diff, err := moduleDifference(module(map[string]string{"main.tf": provenNamespace}), module(map[string]string{"main.tf": reworded}), commentChange{}, dir); err != nil || diff != "" {
		t.Fatalf("a module changed only in a comment should re-attest, got %q (%v)", diff, err)
	}
	if diff, _ := moduleDifference(module(map[string]string{"main.tf": provenNamespace}), module(map[string]string{"main.tf": waitingNamespace}), commentChange{}, dir); !strings.Contains(diff, "timeouts") {
		t.Fatalf("a module that gained a timeouts block differs by more than a comment, got %q", diff)
	}
}

func TestTheImportCatalogLosesOnlyItsTimeoutsEntry(t *testing.T) {
	change := deleteWaitChange{}
	const path = "catalog/kubernetes/aa_import/catalog.yaml"
	cases := map[string]string{
		"      config_only_attributes: [timeouts]\n":                                      "      config_only_attributes: []\n",
		"      config_only_attributes: [wait_for_completion, timeouts]\n":                 "      config_only_attributes: [wait_for_completion]\n",
		"      config_only_attributes:\n        - wait_for_rollout\n        - timeouts\n": "      config_only_attributes:\n        - wait_for_rollout\n",
		"      config_only_attributes: [wait_until_bound]\n":                              "      config_only_attributes: [wait_until_bound]\n",
	}
	for in, want := range cases {
		if got := change.proven(path, in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if got := change.today("catalog/kubernetes/kubernetesthing/iac/import-map.yaml", "timeouts: x\n"); got != "timeouts: x\n" {
		t.Fatalf("only .tf files and the import catalog are rewritten; got %q", got)
	}
}

func TestAnUnknownRuleOrAMissingMapIsRefused(t *testing.T) {
	if _, err := inertChangeNamed("anything", "", "aws"); err == nil {
		t.Fatal("an unknown rule must be refused")
	}
	if _, err := inertChangeNamed("label-rename", "", "aws"); err == nil {
		t.Fatal("label-rename without its map must be refused")
	}
}
