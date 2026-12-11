package aa_e2e

import (
	"os"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/catalog/auth0/aa_e2e/verify"
	"sigs.k8s.io/yaml"
)

// declaredSocialOptions reads spec.social_options from the manifest a lane
// applied (the scenario, or its upgrade manifest after the update), for the
// verifier to compare against what Auth0 holds. Scenarios spell fields in
// snake_case and charts in camelCase; both are read. ok is false when the
// manifest declares no social options.
func declaredSocialOptions(manifestPath string) (declared verify.DeclaredSocialOptions, ok bool, err error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return declared, false, errors.Wrap(err, "reading the applied manifest")
	}
	var manifest map[string]interface{}
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		return declared, false, errors.Wrap(err, "parsing the applied manifest")
	}
	spec, _ := field(manifest, "spec").(map[string]interface{})
	social, _ := field(spec, "social_options").(map[string]interface{})
	if social == nil {
		return declared, false, nil
	}
	declared = verify.DeclaredSocialOptions{
		TeamID:                text(field(social, "team_id")),
		KeyID:                 text(field(social, "key_id")),
		SetUserRootAttributes: text(field(social, "set_user_root_attributes")),
		NonPersistentAttrs:    texts(field(social, "non_persistent_attrs")),
		Scopes:                texts(field(social, "scopes")),
	}
	return declared, true, nil
}

// field reads a key by its proto name or its JSON (camelCase) name.
func field(m map[string]interface{}, protoName string) interface{} {
	if m == nil {
		return nil
	}
	if v, ok := m[protoName]; ok {
		return v
	}
	return m[camel(protoName)]
}

func camel(snake string) string {
	parts := strings.Split(snake, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

func text(v interface{}) string {
	s, _ := v.(string)
	return s
}

func texts(v interface{}) []string {
	items, _ := v.([]interface{})
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
