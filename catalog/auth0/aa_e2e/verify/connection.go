package verify

import (
	"net/url"
	"sort"
	"strings"

	"github.com/pkg/errors"
)

// DeclaredSocialOptions is what a manifest's spec.social_options declares that
// Auth0 reads back on the connection's options: Sign in with Apple's Team ID
// and Key ID, the two profile options every social strategy carries, and the
// scopes. An empty field was not declared, and is not checked.
type DeclaredSocialOptions struct {
	TeamID                string
	KeyID                 string
	SetUserRootAttributes string
	NonPersistentAttrs    []string
	Scopes                []string
}

// SocialOptionsVerifier is implemented by a verifier that can prove the
// deployed connection carries what the manifest declared, not only that it
// exists: an existence check alone passes even when an engine drops a field on
// its way to Auth0. The harness calls it after VerifyExists, after the deploy
// and again after an upgrade manifest's apply, with that manifest's values.
type SocialOptionsVerifier interface {
	VerifySocialOptions(checker ResourceChecker, id string, declared DeclaredSocialOptions) error
}

// connectionVerifier verifies Auth0Connection: the connection exists, and its
// options hold the social options the manifest declared.
type connectionVerifier struct {
	apiPathVerifier
}

func newConnectionVerifier() *connectionVerifier {
	return &connectionVerifier{apiPathVerifier{kind: "auth0connection", pathFormat: "connections/%s"}}
}

func (v *connectionVerifier) VerifySocialOptions(checker ResourceChecker, id string, declared DeclaredSocialOptions) error {
	body, exists, err := checker.ReadResource("connections/" + url.PathEscape(id))
	if err != nil {
		return errors.Wrap(err, "auth0connection: reading the connection failed")
	}
	if !exists {
		return errors.Errorf("auth0connection: connection %s not found when reading its options", id)
	}
	options, _ := body["options"].(map[string]interface{})

	// Auth0 names the Key ID "kid" on the connection (it is the JWT header
	// Apple reads), and the scopes "scope".
	checks := []struct {
		label    string
		key      string
		declared string
	}{
		{"team_id", "team_id", declared.TeamID},
		{"key_id", "kid", declared.KeyID},
		{"set_user_root_attributes", "set_user_root_attributes", declared.SetUserRootAttributes},
	}
	for _, c := range checks {
		if c.declared == "" {
			continue
		}
		got, _ := options[c.key].(string)
		if got != c.declared {
			return errors.Errorf("auth0connection: %s is %q on the deployed connection (options.%s), the manifest declares %q", c.label, got, c.key, c.declared)
		}
	}

	if len(declared.NonPersistentAttrs) > 0 {
		if got := tokens(options["non_persistent_attrs"]); !sameSet(got, declared.NonPersistentAttrs) {
			return errors.Errorf("auth0connection: non_persistent_attrs is %v on the deployed connection, the manifest declares %v", got, declared.NonPersistentAttrs)
		}
	}
	if len(declared.Scopes) > 0 {
		if got := tokens(options["scope"]); !sameSet(got, declared.Scopes) {
			return errors.Errorf("auth0connection: scopes are %v on the deployed connection (options.scope), the manifest declares %v", got, declared.Scopes)
		}
	}
	return nil
}

// tokens reads a list Auth0 may return either as a JSON array or as one
// space-separated string (a social connection's scope).
func tokens(value interface{}) []string {
	switch v := value.(type) {
	case string:
		return strings.Fields(v)
	case []interface{}:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

// sameSet reports whether two lists hold the same values, in any order.
func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x := append([]string(nil), a...)
	y := append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}
