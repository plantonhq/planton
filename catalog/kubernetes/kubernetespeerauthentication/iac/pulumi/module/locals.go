package module

import (
	kubernetespeerauthenticationv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetespeerauthentication/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesPeerAuthentication *kubernetespeerauthenticationv1alpha1.KubernetesPeerAuthentication
	// PeerAuthenticationName is the Kubernetes resource name of the
	// PeerAuthentication. It equals the Planton resource metadata.name.
	PeerAuthenticationName string
	// Namespace is the resolved namespace the PeerAuthentication is created in.
	Namespace string
	Labels    map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetespeerauthenticationv1alpha1.KubernetesPeerAuthenticationIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	peerAuthenticationName := metadata.Name

	// namespace is a StringValueOrRef foreign key. The platform middleware
	// resolves valueFrom references to literal strings before the IaC module
	// runs, so GetValue() returns the resolved value.
	namespace := spec.GetNamespace().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesPeerAuthentication",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesPeerAuthentication: target,
		PeerAuthenticationName:       peerAuthenticationName,
		Namespace:                    namespace,
		Labels:                       labels,
	}
}
