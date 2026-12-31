package verify

import (
	"context"
	"strings"
	"time"

	"github.com/pkg/errors"
	firestore "google.golang.org/api/firestore/v1"
	"google.golang.org/api/googleapi"
)

// firestoreFieldVerifier probes a Firestore field's settings via the
// Firestore Admin API (collectionGroups.fields.get on the name output).
//
// A field is never created or deleted in Firestore, so the two checks read
// settings, not existence. While deployed: a TTL policy the live field
// carries is CREATING or ACTIVE, never NEEDS_REPAIR. After destroy: the field is still readable (Firestore keeps every
// field) and its settings are reset -- no TTL policy and the inherited index
// configuration -- which proves the provider's destroy did what the kind's
// docs say. A 404 or 403 there means the chain's database is already gone,
// which also leaves nothing behind.
type firestoreFieldVerifier struct{}

func (v *firestoreFieldVerifier) IDOutputKey() string { return "name" }

func (v *firestoreFieldVerifier) VerifyExists(ctx context.Context, svc *Services, outputs map[string]string) error {
	name := outputs["name"]
	if name == "" {
		return errors.New("name output missing after deploy")
	}

	field, err := svc.Firestore.Projects.Databases.CollectionGroups.Fields.Get(name).Context(ctx).Do()
	if err != nil {
		return errors.Wrapf(err, "firestore field %s not readable after deploy", name)
	}
	if field.TtlConfig != nil {
		if field.TtlConfig.State != "CREATING" && field.TtlConfig.State != "ACTIVE" {
			return errors.Errorf("firestore field %s TTL state is %q, want ACTIVE (or CREATING while Google applies it)", name, field.TtlConfig.State)
		}
	}
	return nil
}

func (v *firestoreFieldVerifier) VerifyAbsent(ctx context.Context, svc *Services, outputs map[string]string) error {
	name := outputs["name"]
	if name == "" {
		return nil
	}

	// The destroy waits for its own operation, so the reset is normally
	// visible at once; a short poll absorbs a TTL removal Google still
	// reports for a moment.
	deadline := time.Now().Add(2 * time.Minute)
	for {
		field, err := svc.Firestore.Projects.Databases.CollectionGroups.Fields.Get(name).Context(ctx).Do()
		if err != nil {
			var apiErr *googleapi.Error
			if errors.As(err, &apiErr) && (apiErr.Code == 404 || apiErr.Code == 403) {
				// The chain's database may already be destroyed, which can
				// surface as a permission-shaped error.
				return nil
			}
			return errors.Wrapf(err, "unexpected error probing firestore field %s after destroy", name)
		}
		reason := fieldNotReset(field)
		if reason == "" {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.Errorf("firestore field %s was not reset by destroy: %s", name, reason)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

// fieldNotReset says what is left of a field's settings after a destroy that
// should have reset them, or "" when nothing is.
func fieldNotReset(field *firestore.GoogleFirestoreAdminV1Field) string {
	if field.TtlConfig != nil && field.TtlConfig.State != "" {
		return "it still carries a TTL policy in state " + field.TtlConfig.State
	}
	// The "*" field has no ancestor: its reset configuration is the
	// database's own default, so only an ordinary field is held to it.
	if !strings.HasSuffix(field.Name, "/fields/*") && field.IndexConfig != nil && !field.IndexConfig.UsesAncestorConfig {
		return "its index configuration still overrides the inherited one"
	}
	return ""
}
