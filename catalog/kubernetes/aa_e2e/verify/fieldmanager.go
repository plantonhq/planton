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

// requireCatalogFieldManager proves an object a module applied names the
// catalog's field manager among its managedFields owners, so a person's own
// `kubectl apply --server-side` is a separate owner from the module.
func requireCatalogFieldManager(ctx context.Context, kubeconfig, kind, name, namespace string) error {
	out, err := kubectlGetJSONPath(ctx, kubeconfig, kind, name, namespace, "{.metadata.managedFields[*].manager}")
	if err != nil {
		return err
	}
	managers := strings.Fields(out)
	for _, m := range managers {
		if m == catalogFieldManager {
			fmt.Printf("  [verify] %s %s/%s is applied as %q\n", kind, namespace, name, catalogFieldManager)
			return nil
		}
	}
	return errors.Errorf("%s %s/%s names no %q field manager (managers: %s): the module applied it under another name, "+
		"so a person's own kubectl apply would share its ownership", kind, namespace, name, catalogFieldManager, strings.Join(managers, ", "))
}
