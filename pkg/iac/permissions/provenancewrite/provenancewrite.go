// Package provenancewrite sets a permission manifest's groups' provenance,
// in place. It changes exactly the provenance lines of the named groups and
// leaves every other byte alone (comments, notes, wrapping, order), because
// iac/permissions.yaml is authored by people and a machine rewrite of the
// whole document would bury the change in reformatting.
//
// The prover (tools/e2eprove) calls it beside writing the kind's proof
// record, so a group reads proven exactly when a passing run held it, as
// the proof-record gate in pkg/e2e/profile requires.
package provenancewrite

import (
	"bytes"
	"strings"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"

	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// Set returns the manifest with each named group's provenance set to the
// given value ("proven" or "derived"), groups named by key as
// permissions.Groups names them. A named key the manifest lacks is an error:
// the prover never records a group the manifest does not hold.
func Set(manifest []byte, provenance map[string]string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(manifest, &doc); err != nil {
		return nil, errors.Wrap(err, "parsing the permission manifest")
	}
	lines := bytes.Split(manifest, []byte("\n"))
	found := map[string]bool{}
	for _, entry := range groupEntries(&doc) {
		key := entryKey(entry.section, entry.node)
		want, named := provenance[key]
		if !named {
			continue
		}
		found[key] = true
		value := mappingValue(entry.node, "provenance")
		if value == nil {
			return nil, errors.Errorf("group %s has no provenance line to mark", key)
		}
		line := value.Line - 1
		if line < 0 || line >= len(lines) {
			return nil, errors.Errorf("group %s: provenance on line %d is outside the document", key, value.Line)
		}
		lines[line] = bytes.Replace(lines[line], []byte("provenance: "+value.Value), []byte("provenance: "+want), 1)
	}
	for key := range provenance {
		if !found[key] {
			return nil, errors.Errorf("the manifest holds no group %s", key)
		}
	}
	return bytes.Join(lines, []byte("\n")), nil
}

type groupEntry struct {
	section string
	node    *yaml.Node
}

// groupEntries walks spec.<provider>.<list> for every list that holds groups.
func groupEntries(doc *yaml.Node) []groupEntry {
	root := doc
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		root = root.Content[0]
	}
	spec := mappingValue(root, "spec")
	if spec == nil {
		return nil
	}
	var entries []groupEntry
	for i := 0; i+1 < len(spec.Content); i += 2 {
		providerNode := spec.Content[i+1]
		for _, list := range []string{"statements", "groups", "rules", "spaces_grants"} {
			items := mappingValue(providerNode, list)
			if items == nil {
				continue
			}
			for _, item := range items.Content {
				entries = append(entries, groupEntry{section: list, node: item})
			}
		}
	}
	return entries
}

// entryKey names a group as permissions.Groups does.
func entryKey(section string, node *yaml.Node) string {
	switch section {
	case "statements":
		return scalar(node, "sid")
	case "rules":
		return permissions.KubernetesRuleKeyOf(sequence(node, "api_groups"), sequence(node, "resources"), sequence(node, "verbs"))
	default:
		return scalar(node, "purpose")
	}
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func scalar(node *yaml.Node, key string) string {
	if v := mappingValue(node, key); v != nil {
		return v.Value
	}
	return ""
}

func sequence(node *yaml.Node, key string) []string {
	v := mappingValue(node, key)
	if v == nil {
		return nil
	}
	var out []string
	for _, item := range v.Content {
		out = append(out, strings.TrimSpace(item.Value))
	}
	return out
}
