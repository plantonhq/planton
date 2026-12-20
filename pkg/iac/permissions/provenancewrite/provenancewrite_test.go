package provenancewrite

import (
	"strings"
	"testing"
)

const manifest = `apiVersion: iac.planton.dev/v1
kind: CatalogKindPermissions
metadata:
  name: gcpcloudsql
spec:
  gcp:
    groups:
      # The instance itself.
      - purpose: ManageInstance
        permissions:
          - cloudsql.instances.create
        provenance: derived
        reach: target
        notes: Covers the instance -- a long note that a YAML encoder would happily fold across lines if it rewrote this document.
      - purpose: UseKey
        permissions:
          - cloudkms.cryptoKeys.get
        provenance: derived # stays derived
        condition:
          spec_field_set: kms_key
  kubernetes:
    rules:
      - api_groups: [""]
        resources: [pods]
        verbs: [get, list]
        provenance: derived
`

func TestOnlyTheProvenGroupsLinesChange(t *testing.T) {
	out, err := Set([]byte(manifest), map[string]string{"ManageInstance": "proven", "/pods:get,list": "proven"})
	if err != nil {
		t.Fatal(err)
	}
	before, after := strings.Split(manifest, "\n"), strings.Split(string(out), "\n")
	if len(before) != len(after) {
		t.Fatalf("line count moved: %d -> %d", len(before), len(after))
	}
	var changed []int
	for i := range before {
		if before[i] != after[i] {
			changed = append(changed, i+1)
		}
	}
	if len(changed) != 2 || after[changed[0]-1] != "        provenance: proven" || after[changed[1]-1] != "        provenance: proven" {
		t.Fatalf("changed lines %v:\n%s", changed, out)
	}
	if !strings.Contains(string(out), "provenance: derived # stays derived") {
		t.Fatal("a group not named must keep its line, comment included")
	}
}

func TestAGroupTheManifestLacksIsRefused(t *testing.T) {
	if _, err := Set([]byte(manifest), map[string]string{"Nope": "proven"}); err == nil {
		t.Fatal("a key the manifest lacks must be refused")
	}
}
