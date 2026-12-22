// Package importdefaults finishes an OpenTofu import of a resource whose
// provider can't settle one of its own defaults.
//
// An import records only what the cloud returns. A setting the cloud never
// returns is null in the imported state, and when the provider's schema gives
// it a default, the next plan proposes an update from null to that default.
// Most providers apply that update and record the value. A provider whose
// update does nothing returns null again, OpenTofu refuses the apply
// ("Provider produced inconsistent result after apply"), and the adopted
// resource can never be deployed.
//
// No module can avoid it: ignore_changes acts on the configuration, before the
// provider fills its default in, and writing the default out makes these
// attributes replace the resource. So the import records the default itself,
// which is the value the provider would have recorded had it created the
// resource. Nothing is sent to the cloud.
//
// An entry belongs in the table below only when all three hold for the
// provider release the catalog locks: the attribute has a schema default, the
// provider never reads it back, and the provider's update can't record it.
// Delete an entry once the provider's update records the value.
package importdefaults

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/pkg/errors"
)

// unsettledDefaults maps a resource type to the attributes an import must
// record, each with the provider's own default.
var unsettledDefaults = map[string]map[string]any{
	// force is a query parameter of the delete, so Cloudflare never returns
	// it, and the resource's Update is an empty stub (provider 5.30.0,
	// internal/services/secrets_store). A delete treats null and false alike:
	// a store that still holds secrets is refused.
	"cloudflare_secrets_store": {"force": false},
}

// Record fills the unsettled defaults of the resources at the given addresses
// into a plaintext state document (what `tofu state pull` prints). It fills
// only a null value, so a value someone set is never changed. It returns the
// document and the attributes it recorded, as "address.attribute"; when there
// are none, the document comes back untouched and needs no write. The serial is
// left to the caller, whose write of the state decides whether it must rise.
func Record(document []byte, addresses []string) ([]byte, []string, error) {
	imported := make(map[string]bool, len(addresses))
	for _, address := range addresses {
		imported[address] = true
	}

	// UseNumber keeps every number in the state exactly as it was written.
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	var state map[string]any
	if err := decoder.Decode(&state); err != nil {
		return nil, nil, errors.Wrap(err, "the state is not a JSON state document")
	}

	var recorded []string
	resources, _ := state["resources"].([]any)
	for _, r := range resources {
		resource, _ := r.(map[string]any)
		resourceType, _ := resource["type"].(string)
		defaults, unsettled := unsettledDefaults[resourceType]
		if !unsettled || resource["mode"] != "managed" {
			continue
		}
		instances, _ := resource["instances"].([]any)
		for _, i := range instances {
			instance, _ := i.(map[string]any)
			address := instanceAddress(resource, instance)
			attributes, _ := instance["attributes"].(map[string]any)
			if !imported[address] || attributes == nil {
				continue
			}
			for name, value := range defaults {
				if attributes[name] == nil {
					attributes[name] = value
					recorded = append(recorded, address+"."+name)
				}
			}
		}
	}
	if len(recorded) == 0 {
		return document, nil, nil
	}
	sort.Strings(recorded)

	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(state); err != nil {
		return nil, nil, errors.Wrap(err, "failed to encode the state with the import's defaults recorded")
	}
	return out.Bytes(), recorded, nil
}

// instanceAddress is the address OpenTofu prints for one instance in a state
// document: the one an import names.
func instanceAddress(resource, instance map[string]any) string {
	address := fmt.Sprintf("%v.%v", resource["type"], resource["name"])
	if module, ok := resource["module"].(string); ok && module != "" {
		address = module + "." + address
	}
	switch key := instance["index_key"].(type) {
	case json.Number:
		return fmt.Sprintf("%s[%s]", address, key)
	case string:
		return fmt.Sprintf("%s[%q]", address, key)
	}
	return address
}
