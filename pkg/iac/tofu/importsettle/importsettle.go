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
// is sent to the cloud. An entry has one of four shapes, and each holds only
// while it is true for the provider release the catalog locks:
//
//  1. A provider's default (providerDefaults). The attribute has a schema
//     default, the provider never reads it back, and either its update can't
//     record it or a change to it replaces the resource. Delete the entry once
//     the provider's importer sets the default itself.
//  2. A value the cloud implies through an attribute it does return
//     (impliedValues). Delete the entry once the provider's Read sets the
//     value itself.
//  3. A configured value the cloud confirms (confirmedValues). The cloud never
//     returns the value but returns a fingerprint of it, or the certificate a
//     private key belongs to, so the value is taken from the configuration
//     being imported, and recorded only when it matches. A configuration that holds something else keeps
//     the null, and the plan honestly shows the change.
//  4. A configured value in place of the importer's stand-in (standIns). Some
//     importers fill what they can't read with stand-ins: a setting that has
//     no cloud side gets its schema default, and the desired document gets
//     the live object. The settings are taken from the configuration, the
//     only truth they have; the document is taken from it only when the live
//     object holds everything the configured document sets, and otherwise
//     the live object stays and the plan honestly shows the difference.
//     Delete the entry once the provider's importer stops writing stand-ins.
//
// Shapes 1 to 3 fill only an attribute that is still null and never change a
// value. Shape 4 replaces values, but only the importer's own: each entry
// recognises the document the importer wrote by a mark a configured one never
// carries, so a resource Planton applied, imported again, is left exactly as
// it was. Shapes 3 and 4 need the planned configuration: PlannedAddresses
// names the addresses a caller must plan for them.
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
	StandInReplaced Shape = "a configured value in place of the importer's stand-in"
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
	// Google never returns a certificate's private key, and the provider
	// replaces the certificate when it changes (google 8.7.0, compute). It
	// does return the certificate, so a key whose public half is the
	// certificate's is the one Google holds.
	"google_compute_ssl_certificate": {
		attributes: []string{"private_key"},
		confirm:    keyMatchesCertificate("private_key", "certificate"),
	},
	"google_compute_region_ssl_certificate": {
		attributes: []string{"private_key"},
		confirm:    keyMatchesCertificate("private_key", "certificate"),
	},
	// Cloudflare never returns an origin-pull certificate's private key, on
	// either scope (cloudflare 5.30.0, origin_tls_client_auth), but returns
	// the certificate: the same confirmation holds.
	"cloudflare_authenticated_origin_pulls_certificate": {
		attributes: []string{"private_key"},
		confirm:    keyMatchesCertificate("private_key", "certificate"),
	},
	"cloudflare_authenticated_origin_pulls_hostname_certificate": {
		attributes: []string{"private_key"},
		confirm:    keyMatchesCertificate("private_key", "certificate"),
	},
}

// standIn is an importer that writes stand-ins (shape 4). Its settings are
// recorded from the planned configuration whenever the importer's mark is on
// the imported attributes; its document attributes (the desired document
// first, then those the provider derives from it) only when liveHolds says
// the imported live object holds everything the planned document sets. An
// importer that stands in only for settings declares no document and no
// liveHolds.
type standIn struct {
	importerWrote func(imported map[string]any) bool
	settings      []string
	document      []string
	liveHolds     func(planned, imported map[string]any) bool
}

var standIns = map[string]standIn{
	// alekc/kubectl's importer (provider 3.0.3, internal/framework,
	// ImportState and fillNullDefaults) stores the live object, status and
	// managed fields included, as yaml_body, and every apply option at its
	// schema default. The option that matters most is apply_only: the
	// provider's Delete reads it from the state, so an imported waiter that
	// applies a module's workload a second time (a rollout wait) would, on
	// its first replacement, delete the workload itself. And the live object
	// as yaml_body differs from any configured manifest, so the first plan
	// always updates it, which replace_triggered_by turns into a replacement
	// of every waiter on it, and force_new into a replacement of the object.
	"kubectl_manifest": {
		importerWrote: kubectlImporterWrote,
		settings:      kubectlManifestSettings,
		document:      []string{"yaml_body", "yaml_body_parsed"},
		liveHolds:     kubectlLiveHoldsManifest,
	},
	// Google's importer records a Firestore database's deletion_policy, a
	// setting with no cloud side, as its schema default ABANDON (google
	// 8.7.0, services/firestore). The provider's Delete reads it from the
	// state: with ABANDON it removes the database from the state and deletes
	// nothing, so a destroy of an imported database would report it gone
	// while Google keeps it, and bills it. A database Planton applied, or
	// one whose configuration chose ABANDON, already holds its configured
	// value and is left as it is.
	"google_firestore_database": {
		importerWrote: func(imported map[string]any) bool { return imported["deletion_policy"] == "ABANDON" },
		settings:      []string{"deletion_policy"},
	},
}

// StandInSettings returns the settings shape 4 records for a resource type,
// the ones its importer fills with stand-ins; nil when the type has no such
// entry. The provider import catalog declares the same attributes as
// config_only_attributes, and its conformance test holds the two together.
func StandInSettings(resourceType string) []string {
	return append([]string(nil), standIns[resourceType].settings...)
}

// PlannedAddresses returns the addresses, of those given, whose resource type
// has a shape-3 or shape-4 entry: the ones a caller plans before Settle, so
// their planned values can be confirmed or recorded. Nil when none has one,
// and no plan is needed.
func PlannedAddresses(addresses []string) []string {
	var planned []string
	for _, address := range addresses {
		kind := resourceType(address)
		_, confirms := confirmedValues[kind]
		_, standsIn := standIns[kind]
		if confirms || standsIn {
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
			if entry, ok := standIns[kind]; ok && planned[address] != nil && entry.importerWrote(attributes) {
				settleStandIns(entry, planned[address], attributes, record)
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

// settleStandIns records a shape-4 entry: every setting whose planned value is
// known and differs from the importer's, and the document attributes together
// when every one is known and the live object holds the planned document. A
// value the plan leaves unknown (null in the plan) is never recorded.
func settleStandIns(entry standIn, planned, imported map[string]any, record func(string, any, Shape)) {
	for _, name := range entry.settings {
		if value := planned[name]; value != nil && !sameValue(value, imported[name]) {
			record(name, value, StandInReplaced)
		}
	}
	if len(entry.document) == 0 {
		return
	}
	for _, name := range entry.document {
		if planned[name] == nil {
			return
		}
	}
	if !entry.liveHolds(planned, imported) {
		return
	}
	for _, name := range entry.document {
		if !sameValue(planned[name], imported[name]) {
			record(name, planned[name], StandInReplaced)
		}
	}
}

// sameValue compares a planned value with one decoded from the state by their
// JSON: the state's numbers are json.Number, a plan's may be float64, and the
// two must not read as different when they spell the same number.
func sameValue(a, b any) bool {
	left, errLeft := json.Marshal(a)
	right, errRight := json.Marshal(b)
	return errLeft == nil && errRight == nil && bytes.Equal(left, right)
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
