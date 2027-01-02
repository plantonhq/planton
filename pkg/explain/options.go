package explain

import (
	"strings"

	"github.com/plantonhq/planton/pkg/refannotations"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/plantonhq/planton/shared/options"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// OptionInterpreter reads one custom-option family off a field descriptor
// into the report field. The engine runs every registered interpreter on
// every field; each option family (this repo's dev.planton.shared options, a
// host platform's own commons) ships its own interpreter instead of forking
// the walker. Interpreters must only ADD to the field, never reset what an
// earlier interpreter wrote.
type OptionInterpreter func(protoreflect.FieldDescriptor, *Field)

// SharedOptions interprets this repo's dev.planton.shared option family:
// sensitivity, secret homes, by-name delivery, the essential mark, recommended
// defaults, and foreign-key reference targets.
func SharedOptions(fd protoreflect.FieldDescriptor, f *Field) {
	opts, ok := fd.Options().(proto.Message)
	if !ok || opts == nil {
		return
	}
	if proto.HasExtension(opts, options.E_Sensitive) {
		f.Sensitive = proto.GetExtension(opts, options.E_Sensitive).(bool)
	}
	if proto.HasExtension(opts, options.E_SecretHome) {
		if home := proto.GetExtension(opts, options.E_SecretHome).(string); home != "" {
			// Rendered in the spelling the report's paths use (the JSON name),
			// so an author can type what the page names.
			f.SecretHome = home
			if sibling := fd.ContainingMessage().Fields().ByName(protoreflect.Name(home)); sibling != nil {
				f.SecretHome = sibling.JSONName()
			}
		}
	}
	if proto.HasExtension(opts, options.E_SecretByName) {
		if byName := proto.GetExtension(opts, options.E_SecretByName).(*options.SecretByName); byName.GetSibling() != "" {
			f.SecretByName = byName.GetSibling()
			f.SecretByNameStore = byName.GetStore().String()
			if sibling := fd.ContainingMessage().Fields().ByName(protoreflect.Name(byName.GetSibling())); sibling != nil {
				f.SecretByName = sibling.JSONName()
				if message := sibling.Message(); message != nil {
					f.SecretByNameSiblingNamesIdentity = message.Fields().ByName("identity") != nil
					f.SecretByNameSiblingNamesKey = message.Fields().ByName("json_key") != nil
				}
			}
			f.SecretByNameReader = jsonPathOf(byName.GetReaderField())
			f.SecretByNameReaderSystemIdentityOf = jsonPathOf(byName.GetReaderSystemIdentityOf())
		}
	}
	if proto.HasExtension(opts, options.E_Essential) {
		f.Essential = proto.GetExtension(opts, options.E_Essential).(bool)
	}
	if proto.HasExtension(opts, options.E_RecommendedDefault) {
		f.RecommendedDefault = proto.GetExtension(opts, options.E_RecommendedDefault).(string)
	}
	if f.RecommendedDefault == "" && proto.HasExtension(opts, options.E_Default) {
		f.RecommendedDefault = proto.GetExtension(opts, options.E_Default).(string)
	}
	annotations := refannotations.Of(fd)
	if annotations.DefaultKind != catalogkind.CatalogKind_unspecified {
		f.RefKind = annotations.DefaultKind.String()
	}
	f.RefFieldPath = annotations.DefaultKindFieldPath
	if len(annotations.Candidates) > 0 {
		for _, key := range annotations.Keys() {
			f.RefTargets = append(f.RefTargets, RefTarget{Kind: key.Kind.String(), FieldPath: key.FieldPath})
		}
	}
}

// jsonPathOf spells a dotted proto field path in the JSON names a manifest
// author writes ("key_vault_reference_identity_id" becomes
// "keyVaultReferenceIdentityId"), the way every other path explain prints
// reads.
func jsonPathOf(path string) string {
	if path == "" {
		return ""
	}
	segments := strings.Split(path, ".")
	for i, segment := range segments {
		words := strings.Split(segment, "_")
		for j := 1; j < len(words); j++ {
			if words[j] != "" {
				words[j] = strings.ToUpper(words[j][:1]) + words[j][1:]
			}
		}
		segments[i] = strings.Join(words, "")
	}
	return strings.Join(segments, ".")
}
