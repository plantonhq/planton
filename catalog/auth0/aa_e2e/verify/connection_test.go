package verify

import (
	"strings"
	"testing"
)

// appleConnection is how the Management API answers for a Sign in with Apple
// connection: the Key ID under "kid", the scopes as one space-separated string.
func appleConnection() map[string]interface{} {
	return map[string]interface{}{
		"id": "con_apple",
		"options": map[string]interface{}{
			"team_id":                  "A1B2C3D4E5",
			"kid":                      "K9J8H7G6F5",
			"set_user_root_attributes": "on_first_login",
			"non_persistent_attrs":     []interface{}{"gender", "ethnicity"},
			"scope":                    "name email",
		},
	}
}

func socialOptionsVerifier(t *testing.T) SocialOptionsVerifier {
	t.Helper()
	v, err := GetVerifier("auth0connection")
	if err != nil {
		t.Fatal(err)
	}
	sv, ok := v.(SocialOptionsVerifier)
	if !ok {
		t.Fatal("the auth0connection verifier does not read back social options")
	}
	return sv
}

func TestConnectionCarriesTheDeclaredSocialOptions(t *testing.T) {
	checker := &recordingChecker{exists: true, body: appleConnection()}
	declared := DeclaredSocialOptions{
		TeamID:                "A1B2C3D4E5",
		KeyID:                 "K9J8H7G6F5",
		SetUserRootAttributes: "on_first_login",
		NonPersistentAttrs:    []string{"ethnicity", "gender"},
		Scopes:                []string{"email", "name"},
	}
	if err := socialOptionsVerifier(t).VerifySocialOptions(checker, "con_apple", declared); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if checker.path != "connections/con_apple" {
		t.Errorf("path = %q, want connections/con_apple", checker.path)
	}
}

// An engine that drops a field on its way to Auth0 fails the lane, naming the
// field, what Auth0 holds and what the manifest declared.
func TestConnectionMissingAKeyIDFails(t *testing.T) {
	body := appleConnection()
	delete(body["options"].(map[string]interface{}), "kid")
	err := socialOptionsVerifier(t).VerifySocialOptions(&recordingChecker{exists: true, body: body}, "con_apple", DeclaredSocialOptions{KeyID: "K9J8H7G6F5"})
	if err == nil || !strings.Contains(err.Error(), "key_id") || !strings.Contains(err.Error(), "K9J8H7G6F5") {
		t.Fatalf("want a key_id mismatch naming the declared value, got %v", err)
	}
}

func TestConnectionWithOtherScopesFails(t *testing.T) {
	err := socialOptionsVerifier(t).VerifySocialOptions(&recordingChecker{exists: true, body: appleConnection()}, "con_apple", DeclaredSocialOptions{Scopes: []string{"email"}})
	if err == nil || !strings.Contains(err.Error(), "scopes") {
		t.Fatalf("want a scopes mismatch, got %v", err)
	}
}

// Nothing declared is nothing checked: a database connection's scenario
// declares no social options.
func TestNothingDeclaredChecksNothing(t *testing.T) {
	checker := &recordingChecker{exists: true, body: map[string]interface{}{"options": map[string]interface{}{}}}
	if err := socialOptionsVerifier(t).VerifySocialOptions(checker, "con_db", DeclaredSocialOptions{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
