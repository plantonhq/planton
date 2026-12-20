package v1

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// The generated definition this package's types render (make manifests).
const plantonPlatformCRD = "../../config/crd/bases/planton.ai_plantonplatforms.yaml"

// HiddenFields is exactly the set of password-marked paths in the generated
// definition: a field marked but not listed would reach every member of the
// organization in clear; a field listed but not marked would be masked by the
// console and by nothing else.
func TestHiddenFieldsEqualPasswordMarkedPaths(t *testing.T) {
	raw, err := os.ReadFile(plantonPlatformCRD)
	if err != nil {
		t.Fatalf("reading %s: %v (run make manifests)", plantonPlatformCRD, err)
	}
	var crd struct {
		Spec struct {
			Versions []struct {
				Schema struct {
					OpenAPIV3Schema map[string]any `json:"openAPIV3Schema"`
				} `json:"schema"`
			} `json:"versions"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &crd); err != nil {
		t.Fatalf("parsing %s: %v", plantonPlatformCRD, err)
	}
	if len(crd.Spec.Versions) == 0 {
		t.Fatalf("%s declares no version", plantonPlatformCRD)
	}

	var marked []string
	collectPasswordPaths(crd.Spec.Versions[0].Schema.OpenAPIV3Schema, "", &marked)
	sort.Strings(marked)

	listed := append([]string(nil), HiddenFields...)
	sort.Strings(listed)

	if !reflect.DeepEqual(marked, listed) {
		t.Fatalf("HiddenFields %v differs from the definition's password-marked paths %v: "+
			"mark the field with +kubebuilder:validation:Format=password and list its path in HiddenFields together, "+
			"then run make manifests", listed, marked)
	}
}

// collectPasswordPaths walks an OpenAPI schema, appending the dotted path of
// every property whose format is password. Array items and map values keep
// their parent's path: a credential inside a list is still that field.
func collectPasswordPaths(schema map[string]any, path string, out *[]string) {
	if schema == nil {
		return
	}
	if format, _ := schema["format"].(string); format == "password" {
		*out = append(*out, path)
	}
	if props, ok := schema["properties"].(map[string]any); ok {
		for name, child := range props {
			childSchema, _ := child.(map[string]any)
			collectPasswordPaths(childSchema, joinPath(path, name), out)
		}
	}
	if items, ok := schema["items"].(map[string]any); ok {
		collectPasswordPaths(items, path, out)
	}
	if additional, ok := schema["additionalProperties"].(map[string]any); ok {
		collectPasswordPaths(additional, path, out)
	}
}

func joinPath(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "." + name
}

// credentialWords are the words that make a field's name look like it holds
// a secret value.
var credentialWords = []string{"key", "secret", "token", "password", "credential", "connectionstring", "privatekey"}

// referenceSuffixes name a field that POINTS at a secret or names a public
// identifier, never holds a secret value: a Secret's name (credentialsSecretName,
// initSecretName), a reference object (secretKeyRef), an identifier (kmsKeyId,
// accessKeyId -- the public half of a key pair), or an address (tokenUrl).
var referenceSuffixes = []string{"name", "ref", "id", "url"}

// notCredentials are credential-shaped names that hold no secret value, each
// with the reason. A new entry is a reviewed claim that the value is safe to
// show every member of the organization; when it is not, the field belongs in
// HiddenFields with its password mark instead.
var notCredentials = map[string]string{
	"SecretKeyRef.key":                "the key's NAME inside a referenced Secret, never its value",
	"Toleration.key":                  "a node taint's key (a scheduling label), never a secret",
	"OpenBAOGcpKmsSealSpec.keyRing":   "a Cloud KMS key ring's name; using it needs the vault's own IAM grant",
	"OpenBAOGcpKmsSealSpec.cryptoKey": "a Cloud KMS key's name; the key material never leaves Google",
}

// No field in the declaration may look like it holds a credential unless it
// is hidden, a reference, or a reviewed exception: the declaration carries
// credentials by reference, and this is the test that keeps it so.
func TestNoUnhiddenInlineCredential(t *testing.T) {
	hidden := map[string]bool{}
	for _, p := range HiddenFields {
		hidden[p] = true
	}

	var offenders []string
	walkFields(reflect.TypeFor[PlantonPlatformSpec](), "spec", map[reflect.Type]bool{}, func(owner reflect.Type, jsonName, path string, field reflect.Type) {
		if !holdsText(field) || !credentialShaped(jsonName) {
			return
		}
		if hidden[path] || isReference(jsonName) {
			return
		}
		if _, ok := notCredentials[owner.Name()+"."+jsonName]; ok {
			return
		}
		offenders = append(offenders, path+" ("+owner.Name()+"."+jsonName+")")
	})

	if len(offenders) > 0 {
		sort.Strings(offenders)
		t.Fatalf("these fields look like they hold a credential inline: %s\n"+
			"Carry the credential by reference (a SecretKeyRef), or mark the field "+
			"+kubebuilder:validation:Format=password and list its path in HiddenFields, "+
			"or -- only when the value is genuinely not secret -- add Type.jsonName to "+
			"notCredentials with the reason.", strings.Join(offenders, ", "))
	}
}

// walkFields visits every JSON field reachable from t, depth first, with its
// dotted path. Inline (embedded) fields keep their parent's path.
func walkFields(t reflect.Type, path string, seen map[reflect.Type]bool, visit func(owner reflect.Type, jsonName, path string, field reflect.Type)) {
	t = elem(t)
	if t.Kind() != reflect.Struct || seen[t] {
		return
	}
	seen[t] = true
	defer delete(seen, t)

	for f := range t.Fields() {
		if !f.IsExported() {
			continue
		}
		tag := strings.Split(f.Tag.Get("json"), ",")
		name := tag[0]
		if name == "-" {
			continue
		}
		inline := f.Anonymous || (len(tag) > 1 && tag[1] == "inline")
		if inline || name == "" {
			walkFields(f.Type, path, seen, visit)
			continue
		}
		childPath := joinPath(path, name)
		visit(t, name, childPath, f.Type)
		walkFields(f.Type, childPath, seen, visit)
	}
}

// elem unwraps pointers, slices and map values to the type they hold.
func elem(t reflect.Type) reflect.Type {
	for {
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array:
			t = t.Elem()
		case reflect.Map:
			t = t.Elem()
		default:
			return t
		}
	}
}

// holdsText reports whether a field carries free text a person types: a
// string, a list of strings, or a map of strings.
func holdsText(t reflect.Type) bool {
	return elem(t).Kind() == reflect.String
}

func credentialShaped(jsonName string) bool {
	lower := strings.ToLower(jsonName)
	for _, word := range credentialWords {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

func isReference(jsonName string) bool {
	lower := strings.ToLower(jsonName)
	for _, suffix := range referenceSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}
