// Package importsettle finishes an OpenTofu import of a resource whose
// provider can't read back everything the next plan compares.
//
// An import records only what the provider's Read returns. A setting it never
// returns is null in the imported state, and the next plan proposes to "set"
// it. Most providers apply that update and record the value. Some can't: the
// update does nothing and OpenTofu refuses its result, the cloud refuses an
// update that asks for nothing new, or the attribute forces a replacement, so
// adopting the resource would delete it. No module can avoid every one of
// these: ignore_changes acts on the configuration, before the provider fills
// in its default, and declaring the value outright is exactly what makes the
// plan propose the change.
//
// So the import settles these attributes itself, writing into the state the
// value the provider would have recorded had it created the resource. Nothing
// is sent to the cloud, and an attribute that already holds a value is never
// changed. An entry has one of three shapes, and each holds only while it is
// true for the provider release the catalog locks:
//
//  1. A provider's default (providerDefaults). The attribute has a schema
//     default, the provider never reads it back, and either its update can't
//     record it or a change to it replaces the resource. Delete the entry once
//     the provider's importer sets the default itself.
//  2. A value the cloud implies through an attribute it does return
//     (impliedValues). Delete the entry once the provider's Read sets the
//     value itself.
//  3. A configured value the cloud confirms (confirmedValues). The cloud never
//     returns the value but returns a fingerprint of it, so the value is taken
//     from the configuration being imported, and recorded only when the
//     fingerprint matches. A configuration that holds something else keeps
//     the null, and the plan honestly shows the change. Only this shape needs
//     the planned configuration: PlannedAddresses names the addresses a caller
//     must plan for it.
package importsettle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/pkg/errors"
)

// Shape names which of the three kinds of entry recorded an attribute.
type Shape string

const (
	ProviderDefault Shape = "the provider's default"
	ImpliedValue    Shape = "a value the cloud implies"
	ConfirmedValue  Shape = "a configured value the cloud confirms"
)

// Settled is one attribute an import recorded.
type Settled struct {
	// Attribute is "address.attribute", the address as an import names it.
	Attribute string
	Shape     Shape
}

// providerDefaults maps a resource type to the attributes an import records,
// each with the provider's own default (shape 1).
var providerDefaults = map[string]map[string]any{
	// force is a query parameter of the delete, so Cloudflare never returns
	// it, and the resource's Update is an empty stub (provider 5.30.0,
	// internal/services/secrets_store). A delete treats null and false alike:
	// a store that still holds secrets is refused.
	"cloudflare_secrets_store": {"force": false},
	// create_without_validation is a query parameter Google never returns;
	// the schema defaults it to false and a change forces a replacement, and
	// the importer sets no default (provider 8.7.0, services/datastream). The
	// modules ignore later changes to it, so the value recorded here is the
	// one every later plan compares against.
	"google_datastream_private_connection": {"create_without_validation": false},
	"google_datastream_stream":             {"create_without_validation": false},
}

// implied is one attribute the cloud states through another (shape 2): value
// is recorded when the attribute named by when holds a non-empty string.
type implied struct {
	attribute string
	value     any
	when      string
}

var impliedValues = map[string][]implied{
	// Redshift manages the admin password in Secrets Manager exactly when the
	// cluster reports the secret's ARN. The provider reads the ARN but never
	// sets manage_master_password (provider 6.69.1, internal/service/redshift
	// cluster.go), so the first plan after an import sends a change Redshift
	// refuses: "No modifications were requested".
	"aws_redshift_cluster": {{attribute: "manage_master_password", value: true, when: "master_password_secret_arn"}},
}

// confirmed is a set of attributes recorded from the planned configuration
// when confirm, given the planned and the imported attributes, says the cloud
// holds the same thing (shape 3). An empty string counts as unset here, since
// some providers write one for a value they never read.
type confirmed struct {
	attributes []string
	confirm    func(planned, imported map[string]any) bool
}

var confirmedValues = map[string]confirmed{
	// Azure never returns an uploaded certificate's file or password, and the
	// provider replaces the certificate when either changes (azurerm 5.10.0,
	// containerapps). It does return the certificate's thumbprint, so a file
	// whose certificate has that thumbprint is the one Azure holds.
	"azurerm_container_app_environment_certificate": {
		attributes: []string{"certificate_blob_base64", "certificate_password"},
		confirm:    pfxMatchesThumbprint("certificate_blob_base64", "certificate_password", "thumbprint"),
	},
}

// PlannedAddresses returns the addresses, of those given, whose resource type
// has a shape-3 entry: the ones a caller plans before Settle, so their planned
// values can be confirmed. Nil when none has one, and no plan is needed.
func PlannedAddresses(addresses []string) []string {
	var planned []string
	for _, address := range addresses {
		if _, ok := confirmedValues[resourceType(address)]; ok {
			planned = append(planned, address)
		}
	}
	return planned
}

// Settle records what the entries above call for into a plaintext state
// document (what `tofu state pull` prints), for the resources at the given
// addresses. planned holds the planned values of the addresses PlannedAddresses
// named, keyed by address (a plan's resource_changes[].change.after); it may be
// nil when there are none. It returns the document and what it recorded; when
// nothing was, the document comes back untouched and needs no write. The
// serial is left to the caller, whose write of the state decides whether it
// must rise.
func Settle(document []byte, addresses []string, planned map[string]map[string]any) ([]byte, []Settled, error) {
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

	var settled []Settled
	resources, _ := state["resources"].([]any)
	for _, r := range resources {
		resource, _ := r.(map[string]any)
		if resource["mode"] != "managed" {
			continue
		}
		kind, _ := resource["type"].(string)
		instances, _ := resource["instances"].([]any)
		for _, i := range instances {
			instance, _ := i.(map[string]any)
			address := instanceAddress(resource, instance)
			attributes, _ := instance["attributes"].(map[string]any)
			if !imported[address] || attributes == nil {
				continue
			}
			record := func(name string, value any, shape Shape) {
				attributes[name] = value
				settled = append(settled, Settled{Attribute: address + "." + name, Shape: shape})
			}
			for name, value := range providerDefaults[kind] {
				if attributes[name] == nil {
					record(name, value, ProviderDefault)
				}
			}
			for _, entry := range impliedValues[kind] {
				if attributes[entry.attribute] == nil && nonEmptyString(attributes[entry.when]) {
					record(entry.attribute, entry.value, ImpliedValue)
				}
			}
			// A confirmed entry's attributes travel together: they are
			// recorded only when every one is still unset, so a file is never
			// paired with a password it wasn't confirmed with.
			if entry, ok := confirmedValues[kind]; ok && planned[address] != nil &&
				allUnset(attributes, entry.attributes) && entry.confirm(planned[address], attributes) {
				for _, name := range entry.attributes {
					if planned[address][name] != nil {
						record(name, planned[address][name], ConfirmedValue)
					}
				}
			}
		}
	}
	if len(settled) == 0 {
		return document, nil, nil
	}
	sort.Slice(settled, func(a, b int) bool { return settled[a].Attribute < settled[b].Attribute })

	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(state); err != nil {
		return nil, nil, errors.Wrap(err, "failed to encode the state with the import's settled attributes")
	}
	return out.Bytes(), settled, nil
}

// Attributes lists what was recorded, as "address.attribute (shape)", for a
// log line. It never carries a value.
func Attributes(settled []Settled) []string {
	words := make([]string, 0, len(settled))
	for _, s := range settled {
		words = append(words, fmt.Sprintf("%s (%s)", s.Attribute, s.Shape))
	}
	return words
}

func nonEmptyString(value any) bool {
	text, ok := value.(string)
	return ok && text != ""
}

func allUnset(attributes map[string]any, names []string) bool {
	for _, name := range names {
		if value := attributes[name]; value != nil && value != "" {
			return false
		}
	}
	return true
}

// resourceType reads the resource type from an address as an import names it:
// "type.name", "type.name[key]", or either behind "module.<name>." prefixes.
// Neither a type nor a name holds a dot, so once the instance's key is cut off
// the type is the second segment from the end.
func resourceType(address string) string {
	if strings.HasSuffix(address, "]") {
		if bracket := strings.LastIndex(address, "["); bracket >= 0 {
			address = address[:bracket]
		}
	}
	segments := strings.Split(address, ".")
	if len(segments) < 2 {
		return ""
	}
	return segments[len(segments)-2]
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
