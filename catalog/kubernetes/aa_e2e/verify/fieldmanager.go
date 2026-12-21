package verify

import (
	"context"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// catalogFieldManager is the server-side apply field manager every catalog
// module applies under, on both engines: kubectl_manifest's field_manager on
// OpenTofu, and the patchFieldManager annotation the shared Pulumi provider
// sets on every resource (pkg/iac/pulumi/pulumimodule/provider/kubernetes/
// pulumikubernetesprovider).
const catalogFieldManager = "planton"

// pulumiCreateManager is the name pulumi-kubernetes creates an object under:
// a create that does not upsert is a client-side create with this fixed
// owner, and the provider hands its fields to the resource's server-side
// field manager (catalogFieldManager) on the object's first update
// (provider/pkg/await/await.go, "fixCSAFieldManagers").
const pulumiCreateManager = "pulumi-kubernetes"

// requireCatalogFieldManager proves an object a module applied is owned by
// the catalog's field manager, never kubectl's default, so a person's own
// `kubectl apply --server-side` is a separate owner from the module: on
// OpenTofu, and on Pulumi from the object's first update, the owner is
// catalogFieldManager; an object Pulumi has only created is still owned by
// pulumiCreateManager, which is not kubectl's name either.
func requireCatalogFieldManager(ctx context.Context, kubeconfig, kind, name, namespace string) error {
	out, err := kubectlGetJSONPath(ctx, kubeconfig, kind, name, namespace, "{.metadata.managedFields[*].manager}")
	if err != nil {
		return err
	}
	managers := strings.Fields(out)
	for _, owner := range []string{catalogFieldManager, pulumiCreateManager} {
		for _, m := range managers {
			if m == owner {
				fmt.Printf("  [verify] %s %s/%s is owned by %q\n", kind, namespace, name, owner)
				return nil
			}
		}
	}
	return errors.Errorf("%s %s/%s names no %q field manager (managers: %s): the module applied it under another name, "+
		"so a person's own kubectl apply would share its ownership", kind, namespace, name, catalogFieldManager, strings.Join(managers, ", "))
}

// requireCatalogFieldManagerAfterUpdate proves an object the module has
// updated at least once is owned by catalogFieldManager itself, on either
// engine: on Pulumi, the update handed the create-time owner's fields over.
func requireCatalogFieldManagerAfterUpdate(ctx context.Context, kubeconfig, kind, name, namespace string) error {
	out, err := kubectlGetJSONPath(ctx, kubeconfig, kind, name, namespace, "{.metadata.managedFields[*].manager}")
	if err != nil {
		return err
	}
	for _, m := range strings.Fields(out) {
		if m == catalogFieldManager {
			fmt.Printf("  [verify] after the update, %s %s/%s is owned by %q\n", kind, namespace, name, catalogFieldManager)
			return nil
		}
	}
	return errors.Errorf("after an update %s %s/%s names no %q field manager (managers: %s)", kind, namespace, name, catalogFieldManager, strings.Join(strings.Fields(out), ", "))
}
