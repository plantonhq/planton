// The secret_by_name option's catalog-wide law: every secret field that says
// "this secret can also be delivered by name" sits on a sensitive string and
// names a sibling, in the same message, of the shape its store's by-name
// contract defines. Platforms fill that sibling from the mark alone, so a
// typo'd sibling or a drifted shape would send a store's name into a field
// that is not there, or one the module reads differently.
// What this pins: the walk reaches every kind's spec (a floor on the marked
// fields found), and each mark's sibling has its store's shape: on Google
// Secret Manager a message holding the secret's name, version and grant; on
// Azure Key Vault a message holding the secret's URI -- and the identity that
// reads it where the cloud names one per secret -- and a reader_field naming
// the workload's identity; on AWS Secrets Manager a message holding the
// secret's ARN -- and the JSON key to read where the workload can read one
// key of a key-value secret (an ECS task can; a Lambda function reads a
// secret whole) -- and a reader_field naming, from the spec's root, the role
// field whose role reads it. An Azure Key Vault mark may instead name the
// workload's own system-assigned identity (reader_system_identity_of), by the
// output holding the workload's resource id; a mark names exactly one reader.
// A store with no contract here fails the law.
package explain

import (
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// byNameFieldsFloor is the number of secret_by_name fields the catalog
// carries (the secret_value of a Cloud Run service, worker pool and job, of a
// Container App's variables, of an ECS Express service's variables, of a
// Linux Web App's and a Flex Consumption Function App's app settings, and of
// a Lambda function's secret variables); the walk must find at least that
// many.
const byNameFieldsFloor = 8

// byNameShapes is each store's sibling contract: the fields the sibling
// message must carry, and their kinds. A message-kind field is a typed
// reference (StringValueOrRef) the platform copies as the author wrote it.
var byNameShapes = map[options.SecretByNameStore]map[protoreflect.Name]protoreflect.Kind{
	options.SecretByNameStore_google_secret_manager: {
		"secret":               protoreflect.StringKind,
		"version":              protoreflect.StringKind,
		"grant_runtime_access": protoreflect.BoolKind,
	},
	options.SecretByNameStore_azure_key_vault: {
		"key_vault_secret_id": protoreflect.StringKind,
	},
	options.SecretByNameStore_aws_secrets_manager: {
		"secret": protoreflect.MessageKind,
	},
}

// byNameOptional is each store's sibling fields that a kind carries only
// where its cloud names them: an Azure Key Vault reference names the identity
// that reads it per secret on Container Apps, and not on App Service, where
// one identity of the app reads every reference; an AWS Secrets Manager
// reference names one JSON key where the workload selects it (an ECS task's
// valueFrom), and not on a Lambda function, whose code reads the secret
// whole. When present, a field must have the kind given here.
var byNameOptional = map[options.SecretByNameStore]map[protoreflect.Name]protoreflect.Kind{
	options.SecretByNameStore_azure_key_vault: {
		"identity": protoreflect.MessageKind,
	},
	options.SecretByNameStore_aws_secrets_manager: {
		"json_key": protoreflect.StringKind,
	},
}

// readerFieldStores are the stores read by an identity named elsewhere in the
// spec (an AWS role, an Azure managed identity), whose mark must say where
// (reader_field); every other store's mark must leave it empty.
var readerFieldStores = map[options.SecretByNameStore]bool{
	options.SecretByNameStore_aws_secrets_manager: true,
	options.SecretByNameStore_azure_key_vault:     true,
}

func TestEverySecretByNameNamesASiblingOfItsStoresShape(t *testing.T) {
	visited := map[protoreflect.FullName]bool{}
	marked := 0
	var spec, outputs protoreflect.MessageDescriptor
	var walk func(protoreflect.MessageDescriptor)
	walk = func(message protoreflect.MessageDescriptor) {
		if visited[message.FullName()] {
			return
		}
		visited[message.FullName()] = true
		fields := message.Fields()
		for i := 0; i < fields.Len(); i++ {
			field := fields.Get(i)
			if byName := secretByNameOf(field); byName != nil {
				marked++
				checkSecretByName(t, message, field, byName)
				checkReaderField(t, spec, outputs, field, byName)
			}
			if next := field.Message(); next != nil {
				walk(next)
			}
			if field.IsMap() {
				if value := field.MapValue().Message(); value != nil {
					walk(value)
				}
			}
		}
	}
	for _, message := range catalogkindreflect.ToMessageMap {
		specField := message.ProtoReflect().Descriptor().Fields().ByName("spec")
		if specField == nil || specField.Message() == nil {
			continue
		}
		spec = specField.Message()
		outputs = outputsOf(message.ProtoReflect().Descriptor())
		walk(spec)
	}
	if marked < byNameFieldsFloor {
		t.Fatalf("found %d secret_by_name fields across every kind, fewer than the %d the catalog carries -- the walk is not reaching the specs", marked, byNameFieldsFloor)
	}
}

func checkSecretByName(t *testing.T, message protoreflect.MessageDescriptor, field protoreflect.FieldDescriptor, byName *options.SecretByName) {
	t.Helper()
	if field.Kind() != protoreflect.StringKind || field.IsList() || field.IsMap() || !isSensitive(field) {
		t.Errorf("%s carries secret_by_name but is not a sensitive singular string", field.FullName())
	}
	shape, known := byNameShapes[byName.GetStore()]
	if !known {
		t.Errorf("%s names store %s, which has no by-name contract", field.FullName(), byName.GetStore())
		return
	}
	sibling := message.Fields().ByName(protoreflect.Name(byName.GetSibling()))
	if sibling == nil {
		t.Errorf("%s names sibling %q, which %s does not have", field.FullName(), byName.GetSibling(), message.FullName())
		return
	}
	if sibling.Message() == nil || sibling.IsList() || sibling.IsMap() {
		t.Errorf("%s names sibling %q, which is not a singular message", field.FullName(), byName.GetSibling())
		return
	}
	for name, kind := range shape {
		got := sibling.Message().Fields().ByName(name)
		if got == nil || got.Kind() != kind || got.IsList() {
			t.Errorf("%s's by-name sibling %s needs a singular %s field %q for store %s", field.FullName(), sibling.Message().FullName(), kind, name, byName.GetStore())
		}
	}
	for name, kind := range byNameOptional[byName.GetStore()] {
		got := sibling.Message().Fields().ByName(name)
		if got != nil && (got.Kind() != kind || got.IsList()) {
			t.Errorf("%s's by-name sibling %s carries %q, which store %s takes only as a singular %s", field.FullName(), sibling.Message().FullName(), name, byName.GetStore(), kind)
		}
	}
}

// systemIdentityStores are the stores a workload's own system-assigned
// identity can read (Azure Key Vault, for an app whose provider can't name
// another reading identity); only their marks may name
// reader_system_identity_of.
var systemIdentityStores = map[options.SecretByNameStore]bool{
	options.SecretByNameStore_azure_key_vault: true,
}

// checkReaderField holds a mark's reader to its store: for a store read by an
// identity named elsewhere, exactly one of reader_field (resolving from the
// spec's root through singular messages to the reader's field) and, where the
// store allows it, reader_system_identity_of (naming a singular string field
// of the kind's status.outputs, the workload's resource id); neither for
// every other store. The reader's field is singular, or a list read as its
// one element (a Container App attaches its user-assigned identities as a
// list, and a secret is delivered by name only when it attaches exactly one).
func checkReaderField(t *testing.T, spec, outputs protoreflect.MessageDescriptor, field protoreflect.FieldDescriptor, byName *options.SecretByName) {
	t.Helper()
	path := byName.GetReaderField()
	own := byName.GetReaderSystemIdentityOf()
	if own != "" {
		switch {
		case !systemIdentityStores[byName.GetStore()]:
			t.Errorf("%s names reader_system_identity_of %q, which store %s does not take", field.FullName(), own, byName.GetStore())
		case path != "":
			t.Errorf("%s names both reader_field %q and reader_system_identity_of %q; a mark names exactly one reader", field.FullName(), path, own)
		case outputs == nil:
			t.Errorf("%s names reader_system_identity_of %q, but its kind has no status.outputs", field.FullName(), own)
		default:
			output := outputs.Fields().ByName(protoreflect.Name(own))
			if output == nil || output.Kind() != protoreflect.StringKind || output.IsList() || output.IsMap() {
				t.Errorf("%s names reader_system_identity_of %q, which is not a singular string field of %s", field.FullName(), own, outputs.FullName())
			}
		}
		return
	}
	if !readerFieldStores[byName.GetStore()] {
		if path != "" {
			t.Errorf("%s names reader_field %q, which store %s does not take", field.FullName(), path, byName.GetStore())
		}
		return
	}
	if path == "" {
		t.Errorf("%s's store %s is read by an identity named in the spec, so its mark must name that identity's field (reader_field) or, for the workload's own identity, the output holding its resource id (reader_system_identity_of)", field.FullName(), byName.GetStore())
		return
	}
	message := spec
	var reader protoreflect.FieldDescriptor
	segments := strings.Split(path, ".")
	for i, name := range segments {
		if message == nil {
			reader = nil
			break
		}
		reader = message.Fields().ByName(protoreflect.Name(name))
		if reader == nil || (i < len(segments)-1 && (reader.IsList() || reader.IsMap())) {
			reader = nil
			break
		}
		message = reader.Message()
	}
	if reader == nil || reader.IsMap() {
		t.Errorf("%s names reader_field %q, which does not reach a singular or list field of %s through singular messages", field.FullName(), path, spec.FullName())
	}
}

// outputsOf is a kind's status.outputs message, or nil when it has none.
func outputsOf(kind protoreflect.MessageDescriptor) protoreflect.MessageDescriptor {
	status := kind.Fields().ByName("status")
	if status == nil || status.Message() == nil {
		return nil
	}
	outputs := status.Message().Fields().ByName("outputs")
	if outputs == nil {
		return nil
	}
	return outputs.Message()
}

func secretByNameOf(field protoreflect.FieldDescriptor) *options.SecretByName {
	opts, ok := field.Options().(proto.Message)
	if !ok || opts == nil || !proto.HasExtension(opts, options.E_SecretByName) {
		return nil
	}
	return proto.GetExtension(opts, options.E_SecretByName).(*options.SecretByName)
}

func isSensitive(field protoreflect.FieldDescriptor) bool {
	opts, ok := field.Options().(proto.Message)
	return ok && opts != nil && proto.HasExtension(opts, options.E_Sensitive) &&
		proto.GetExtension(opts, options.E_Sensitive).(bool)
}
