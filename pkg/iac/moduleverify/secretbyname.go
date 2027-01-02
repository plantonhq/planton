//go:build !codegen
// +build !codegen

package moduleverify

import (
	"fmt"
	"sort"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// grantRuntimeAccessField is the field of a Google Secret Manager by-name
// sibling that asks the module to grant the runtime identity read access.
const grantRuntimeAccessField = "grant_runtime_access"

// secretByName is one secret field a platform may deliver by name: the
// marked field, and the field the module must read for the delivery to
// work. What that field is follows the store's contract:
//   - Google Secret Manager: the sibling's grant_runtime_access. A platform
//     that delivers a secret by name sets it, so a module that never reads it
//     deploys a workload whose identity cannot read its secret.
//   - Azure Key Vault: the sibling's key_vault_secret_id. A platform puts the
//     secret's URI there, so a module that never reads it deploys a workload
//     without the variable's value.
//   - AWS Secrets Manager: the sibling's secret and json_key. A platform puts
//     the secret's ARN in the first and, for one key of a key-value secret,
//     the key in the second, so a module that drops the ARN deploys a workload
//     without the variable's value, and one that drops the key hands it the
//     whole JSON document.
type secretByName struct {
	// Marked is the marked field's path from the spec root, e.g.
	// "containers.env.secret_value".
	Marked string
	// ReadPath is the path from the spec root of the field the module must
	// read, e.g. "containers.env.value_from_secret.grant_runtime_access".
	ReadPath string
	// ReadField is ReadPath's last segment, the proto field name a module's
	// source is searched for.
	ReadField string
	// Why says what goes wrong when the module never reads it.
	Why string
}

// byNameRead is one sibling field a module must read for a store's
// delivery to work, and why.
type byNameRead struct{ field, why string }

// byNameReads is each store's contract with a module: the sibling's fields
// the module must read, and why. A store missing here fails
// declaredSecretByNames' callers' tests, never passes them silently.
var byNameReads = map[options.SecretByNameStore][]byNameRead{
	options.SecretByNameStore_google_secret_manager: {{
		field: grantRuntimeAccessField,
		why:   "sets it so the workload's identity can read the secret, and without the grant the workload cannot start",
	}},
	options.SecretByNameStore_azure_key_vault: {{
		field: "key_vault_secret_id",
		why:   "puts the secret's Key Vault URI there, and a module that drops it deploys the workload without that variable's value",
	}},
	options.SecretByNameStore_aws_secrets_manager: {{
		field: "secret",
		why:   "puts the secret's ARN there, and a module that drops it deploys the workload without that variable's value",
	}, {
		// Only where the sibling carries it: a workload that reads a
		// secret whole (a Lambda function) has no json_key.
		field: "json_key",
		why:   "puts one key of a key-value secret there, and a module that drops it hands the workload the whole JSON document",
	}},
}

// declaredSecretByNames walks the kind's spec and returns every by-name
// delivery it declares, sorted by the path the module must read. A mark
// naming a store with no contract in byNameReads is returned with an empty
// ReadField, which every check reports instead of skipping.
func declaredSecretByNames(kind catalogkind.CatalogKind) []secretByName {
	instance, err := catalogkindreflect.NewInstance(kind)
	if err != nil {
		return nil
	}
	spec := instance.ProtoReflect().Descriptor().Fields().ByName("spec")
	if spec == nil || spec.Message() == nil {
		return nil
	}
	var found []secretByName
	visited := map[protoreflect.FullName]bool{}
	var walk func(message protoreflect.MessageDescriptor, prefix string)
	walk = func(message protoreflect.MessageDescriptor, prefix string) {
		if visited[message.FullName()] {
			return
		}
		visited[message.FullName()] = true
		fields := message.Fields()
		for i := 0; i < fields.Len(); i++ {
			field := fields.Get(i)
			path := prefix + string(field.Name())
			if byName := secretByNameOf(field); byName != nil {
				reads := byNameReads[byName.GetStore()]
				if len(reads) == 0 {
					// A store with no contract: every check reports it instead of skipping.
					found = append(found, secretByName{Marked: path})
				}
				for _, read := range reads {
					// A sibling field the kind's cloud doesn't name (a
					// Lambda function reads a secret whole, so its
					// Secrets Manager sibling has no json_key) is never
					// filled, so there is nothing for a module to read.
					if !siblingHas(message, byName.GetSibling(), read.field) {
						continue
					}
					found = append(found, secretByName{
						Marked:    path,
						ReadPath:  prefix + byName.GetSibling() + "." + read.field,
						ReadField: read.field,
						Why:       read.why,
					})
				}
			}
			if field.IsMap() {
				if value := field.MapValue().Message(); value != nil {
					walk(value, path+".")
				}
			} else if next := field.Message(); next != nil {
				walk(next, path+".")
			}
		}
	}
	walk(spec.Message(), "")
	sort.Slice(found, func(i, j int) bool { return found[i].ReadPath < found[j].ReadPath })
	return found
}

// siblingHas reports whether the by-name sibling in message carries field.
func siblingHas(message protoreflect.MessageDescriptor, sibling, field string) bool {
	fd := message.Fields().ByName(protoreflect.Name(sibling))
	if fd == nil || fd.Message() == nil {
		return true
	}
	return fd.Message().Fields().ByName(protoreflect.Name(field)) != nil
}

func secretByNameOf(field protoreflect.FieldDescriptor) *options.SecretByName {
	opts, ok := field.Options().(proto.Message)
	if !ok || opts == nil || !proto.HasExtension(opts, options.E_SecretByName) {
		return nil
	}
	return proto.GetExtension(opts, options.E_SecretByName).(*options.SecretByName)
}

// secretByNameUnread is the finding for a by-name field the module never reads.
func secretByNameUnread(byName secretByName, engine string) string {
	return fmt.Sprintf(
		"the %s module ignores spec.%s -- a platform delivering spec.%s by name %s; read it the way the "+
			"platform module does (eject it to see how)", engine, byName.ReadPath, byName.Marked, byName.Why)
}

// secretByNameUnknownStore is the finding for a mark whose store has no
// contract with modules yet: the check cannot say what the module must read.
func secretByNameUnknownStore(byName secretByName) string {
	return fmt.Sprintf("spec.%s is delivered by name through a store with no module contract in moduleverify's "+
		"byNameReads -- add the store's contract there", byName.Marked)
}

// checkSecretByNamesTofu proves the module's configuration reads the field
// every by-name delivery the schema declares depends on.
func checkSecretByNamesTofu(byNames []secretByName, moduleDir string, result *Result) {
	if len(byNames) == 0 {
		return
	}
	read, err := tofuReferencedNames(moduleDir)
	if err != nil {
		result.addNotice(fmt.Sprintf("secret-by-name check skipped: %v", err))
		return
	}
	for _, byName := range byNames {
		if byName.ReadField == "" {
			result.addWarning("", secretByNameUnknownStore(byName))
			continue
		}
		if !read[byName.ReadField] {
			result.addWarning("", secretByNameUnread(byName, "OpenTofu"))
		}
	}
}

// checkSecretByNamesPulumi proves the module's Go source reads the field
// every by-name delivery the schema declares depends on, following its
// helpers the way the secret-home check does.
func checkSecretByNamesPulumi(byNames []secretByName, moduleDir string, result *Result) {
	if len(byNames) == 0 {
		return
	}
	read, unreadable, err := goSelectorNames(moduleDir)
	if err != nil {
		result.addNotice(fmt.Sprintf("secret-by-name check skipped: %v", err))
		return
	}
	for _, byName := range byNames {
		if byName.ReadField == "" {
			result.addWarning("", secretByNameUnknownStore(byName))
			continue
		}
		field := goFieldName(byName.ReadField)
		if read[field] || read["Get"+field] {
			continue
		}
		if len(unreadable) > 0 {
			result.addNotice(fmt.Sprintf("secret-by-name check could not confirm spec.%s is read: the module reaches "+
				"its spec through code outside this module's own Go module", byName.ReadPath))
			continue
		}
		result.addWarning("", secretByNameUnread(byName, "Pulumi"))
	}
}
