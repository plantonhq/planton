package module

import (
	kubernetesreferencegrantv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesreferencegrant/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Locals holds the resolved inputs the module operates on: the full target
// resource plus the scalar identifiers used for the resource name, namespace,
// labels, and outputs.
type Locals struct {
	KubernetesReferenceGrant *kubernetesreferencegrantv1alpha1.KubernetesReferenceGrant
	ReferenceGrantName       string
	Namespace                string
	Labels                   map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesreferencegrantv1alpha1.KubernetesReferenceGrantIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	referenceGrantName := metadata.Name

	// namespace is a StringValueOrRef foreign key. The platform middleware
	// resolves valueFrom references to literal strings before the IaC module
	// runs, so GetValue() returns the resolved value. This is the "to" namespace:
	// the grant lives alongside the resources it authorizes inbound references to.
	namespace := spec.GetNamespace().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesReferenceGrant",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesReferenceGrant: target,
		ReferenceGrantName:       referenceGrantName,
		Namespace:                namespace,
		Labels:                   labels,
	}
}
