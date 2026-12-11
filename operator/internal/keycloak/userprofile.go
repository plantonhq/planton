package keycloak

import (
	"context"
	"fmt"
)

// userProfileEmailAttribute is the user-profile attribute OwnedEmailEditors
// governs.
const userProfileEmailAttribute = "email"

// convergeUserProfile read-modify-writes the one owned key of the realm's
// user profile, the email attribute's edit permission: corrected in place on
// the representation Keycloak returned, so every other attribute, group and
// policy rides back untouched. Zero writes when it already agrees.
func convergeUserProfile(ctx context.Context, admin *AdminClient, realm string, report *Report) error {
	profile, err := admin.GetUserProfile(ctx, realm)
	if err != nil {
		return err
	}
	attributes, _ := profile["attributes"].([]any)
	for _, entry := range attributes {
		attribute, _ := entry.(map[string]any)
		if attribute == nil || attribute["name"] != userProfileEmailAttribute {
			continue
		}
		permissions, _ := attribute["permissions"].(map[string]any)
		if permissions == nil {
			permissions = map[string]any{}
			attribute["permissions"] = permissions
		}
		want := OwnedEmailEditors()
		if jsonEqual(want, permissions["edit"]) {
			return nil
		}
		permissions["edit"] = want
		if err := admin.UpdateUserProfile(ctx, realm, profile); err != nil {
			return err
		}
		report.repaired("user profile corrected: only an administrator edits a person's email")
		return nil
	}
	return fmt.Errorf("realm %s user profile declares no %s attribute, so who may edit it cannot be fixed", realm, userProfileEmailAttribute)
}
