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
// marked field and the sibling it fills instead. A platform that delivers a
// secret by name sets the sibling's grant_runtime_access, so a module that
// never reads it deploys a workload whose identity cannot read its secret.
type secretByName struct {
	// Marked is the marked field's path from the spec root, e.g.
	// "containers.env.secret_value".
	Marked string
	// GrantPath is the grant field's path from the spec root, e.g.
	// "containers.env.value_from_secret.grant_runtime_access".
	GrantPath string
}

// declaredSecretByNames walks the kind's spec and returns every Google Secret
// Manager by-name delivery it declares, sorted by the grant's path.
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
			if byName := secretByNameOf(field); byName != nil && byName.GetStore() == options.SecretByNameStore_google_secret_manager {
				found = append(found, secretByName{
					Marked:    path,
					GrantPath: prefix + byName.GetSibling() + "." + grantRuntimeAccessField,
				})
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
	sort.Slice(found, func(i, j int) bool { return found[i].GrantPath < found[j].GrantPath })
	return found
}

func secretByNameOf(field protoreflect.FieldDescriptor) *options.SecretByName {
	opts, ok := field.Options().(proto.Message)
	if !ok || opts == nil || !proto.HasExtension(opts, options.E_SecretByName) {
		return nil
	}
	return proto.GetExtension(opts, options.E_SecretByName).(*options.SecretByName)
}

// secretByNameGrantUnread is the finding for a grant the module never reads.
func secretByNameGrantUnread(byName secretByName, engine string) string {
	return fmt.Sprintf(
		"the %s module ignores spec.%s -- a platform delivering spec.%s by name sets it so the workload's "+
			"identity can read the secret, and without the grant the workload cannot start; read it the way the "+
			"platform module does (eject it to see how)", engine, byName.GrantPath, byName.Marked)
}

// checkSecretByNamesTofu proves the module's configuration reads the grant
// of every by-name delivery the schema declares.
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
		if !read[grantRuntimeAccessField] {
			result.addWarning("", secretByNameGrantUnread(byName, "OpenTofu"))
		}
	}
}

// checkSecretByNamesPulumi proves the module's Go source reads the grant of
// every by-name delivery the schema declares, following its helpers the way
// the secret-home check does.
func checkSecretByNamesPulumi(byNames []secretByName, moduleDir string, result *Result) {
	if len(byNames) == 0 {
		return
	}
	read, unreadable, err := goSelectorNames(moduleDir)
	if err != nil {
		result.addNotice(fmt.Sprintf("secret-by-name check skipped: %v", err))
		return
	}
	field := goFieldName(grantRuntimeAccessField)
	for _, byName := range byNames {
		if read[field] || read["Get"+field] {
			continue
		}
		if len(unreadable) > 0 {
			result.addNotice(fmt.Sprintf("secret-by-name check could not confirm spec.%s is read: the module reaches "+
				"its spec through code outside this module's own Go module", byName.GrantPath))
			continue
		}
		result.addWarning("", secretByNameGrantUnread(byName, "Pulumi"))
	}
}
