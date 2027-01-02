// Package pulumiimportsettle finishes a Pulumi import of a resource whose
// provider's importer fills a setting it can't read with a stand-in, the way
// pkg/iac/tofu/importsettle finishes an OpenTofu import.
//
// Pulumi's bridged providers run the same importers as their Terraform
// providers, so they write the same stand-ins: a setting with no cloud side
// gets its schema default, whatever the program configures. Some of those
// settings decide what a destroy does. Google's deletionPolicy is one: an
// imported Firestore database holds ABANDON, with which the provider's Delete
// removes it from the stack and deletes nothing, so a destroy would report the
// database gone while Google keeps it, and bills it.
//
// So the import records, in the imported resource's state, the value the
// program configures for each such setting, exactly as importsettle's shape 4
// does for OpenTofu. Nothing is sent to the cloud. An entry holds only while
// its importer writes the stand-in, and the import catalog's conformance test
// (pkg/iac/importmap) holds each entry to its OpenTofu twin through the
// catalog's pulumi_type, so the two engines settle the same settings.
package pulumiimportsettle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/pkg/errors"
)

// Settled is one setting an import recorded.
type Settled struct {
	// Attribute is "urn.setting".
	Attribute string
}

// standIn is an importer that fills settings with stand-ins. Its settings are
// recorded from the program's configuration whenever the importer's mark is on
// the imported outputs.
type standIn struct {
	importerWrote func(outputs map[string]any) bool
	settings      []string
}

var standIns = map[string]standIn{
	// The twin of importsettle's google_firestore_database entry: the bridged
	// importer records deletionPolicy as ABANDON (pulumi-gcp 9, on google
	// 8.x), and the Delete reads it from the state.
	"gcp:firestore/database:Database": {
		importerWrote: func(outputs map[string]any) bool { return outputs["deletionPolicy"] == "ABANDON" },
		settings:      []string{"deletionPolicy"},
	},
}

// Types lists the resource types with an entry, sorted.
func Types() []string {
	types := make([]string, 0, len(standIns))
	for t := range standIns {
		types = append(types, t)
	}
	sort.Strings(types)
	return types
}

// StandInSettings returns the settings an import records for a resource type,
// the ones its importer fills with stand-ins; nil when the type has no entry.
func StandInSettings(resourceType string) []string {
	return append([]string(nil), standIns[resourceType].settings...)
}

// Settle records the configured value of every stand-in setting into a stack's
// deployment (the "deployment" object `pulumi stack export` prints), for the
// resources at the given URNs. configured holds each URN's inputs as the
// program declares them (a preview's new inputs). Each setting is written to
// both the resource's inputs and its outputs: the next diff reads the inputs,
// and the provider's Delete reads the outputs. A value the program leaves
// unset is never recorded. It returns the deployment and what it recorded;
// when nothing was, the deployment comes back untouched and needs no write.
func Settle(deployment []byte, configured map[string]map[string]any) ([]byte, []Settled, error) {
	decoder := json.NewDecoder(bytes.NewReader(deployment))
	decoder.UseNumber()
	var doc map[string]any
	if err := decoder.Decode(&doc); err != nil {
		return nil, nil, errors.Wrap(err, "the deployment is not a JSON deployment document")
	}

	var settled []Settled
	resources, _ := doc["resources"].([]any)
	for _, r := range resources {
		resource, _ := r.(map[string]any)
		urn, _ := resource["urn"].(string)
		kind, _ := resource["type"].(string)
		entry, ok := standIns[kind]
		inputs, _ := configured[urn]
		if !ok || inputs == nil {
			continue
		}
		outputs, _ := resource["outputs"].(map[string]any)
		if outputs == nil || !entry.importerWrote(outputs) {
			continue
		}
		stateInputs, _ := resource["inputs"].(map[string]any)
		if stateInputs == nil {
			stateInputs = map[string]any{}
			resource["inputs"] = stateInputs
		}
		for _, name := range entry.settings {
			value, set := inputs[name]
			if !set || value == nil || fmt.Sprint(value) == fmt.Sprint(outputs[name]) {
				continue
			}
			stateInputs[name] = value
			outputs[name] = value
			settled = append(settled, Settled{Attribute: urn + "." + name})
		}
	}
	if len(settled) == 0 {
		return deployment, nil, nil
	}
	sort.Slice(settled, func(a, b int) bool { return settled[a].Attribute < settled[b].Attribute })

	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(doc); err != nil {
		return nil, nil, errors.Wrap(err, "failed to encode the deployment with the import's settled settings")
	}
	return bytes.TrimRight(out.Bytes(), "\n"), settled, nil
}

// Attributes lists what was recorded, as "urn.setting", for a log line. It
// never carries a value.
func Attributes(settled []Settled) []string {
	words := make([]string, 0, len(settled))
	for _, s := range settled {
		words = append(words, s.Attribute)
	}
	return words
}
