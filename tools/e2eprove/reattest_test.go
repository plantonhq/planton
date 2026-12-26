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
	diff, err := moduleDifference(module(map[string]string{"locals.tf": provenTags}), module(map[string]string{"locals.tf": renamedTags}), rename, dir)
	if err != nil || diff != "" {
		t.Fatalf("a rename-only module, a dropped marker, re-aligned = and a reworded comment must re-attest; got %q, %v", diff, err)
	}
}

func TestAGoogleLabelBlockIsReattested(t *testing.T) {
	rename := testRename(t).forProvider("gcp")
	proven := "labels = {\n  \"planton-ai_resource\" = \"true\"\n  \"planton-ai_organization\" = var.metadata.org\n  \"planton-ai_kind\" = \"gcpthing\"\n}\n"
	today := "labels = {\n  \"planton_dev_org\"  = var.metadata.org\n  \"planton_dev_kind\" = \"gcpthing\"\n}\n"
	diff, err := moduleDifference(module(map[string]string{"main.tf": proven}), module(map[string]string{"main.tf": today}), rename, dir)
	if err != nil || diff != "" {
		t.Fatalf("got %q, %v", diff, err)
	}
}

func TestAnyChangeBeyondTheRenameGoesLive(t *testing.T) {
	rename := testRename(t).forProvider("aws")
	changed := strings.Replace(renamedTags, `"AwsThing"`, `"AwsOtherThing"`, 1)
	diff, _ := moduleDifference(module(map[string]string{"locals.tf": provenTags}), module(map[string]string{"locals.tf": changed}), rename, dir)
	if diff == "" {
		t.Fatal("a changed value must send the kind live")
	}
	extra := module(map[string]string{"locals.tf": renamedTags, "extra.tf": "resource \"aws_thing\" \"x\" {}\n"})
	if diff, _ := moduleDifference(module(map[string]string{"locals.tf": provenTags}), extra, rename, dir); !strings.Contains(diff, "extra.tf") {
		t.Fatalf("a new file must send the kind live; got %q", diff)
	}
}

func TestOnlyADroppedMarkerSetToTrueIsForgiven(t *testing.T) {
	rename := testRename(t).forProvider("aws")
	proven := strings.Replace(provenTags, `"planton.ai/resource"      = "true"`, `"planton.ai/resource"      = var.flag`, 1)
	if diff, _ := moduleDifference(module(map[string]string{"locals.tf": proven}), module(map[string]string{"locals.tf": renamedTags}), rename, dir); diff == "" {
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
