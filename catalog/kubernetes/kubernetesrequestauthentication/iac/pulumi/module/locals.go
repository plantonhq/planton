package module

import (
	kubernetesrequestauthenticationv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesrequestauthentication/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesRequestAuthentication *kubernetesrequestauthenticationv1alpha1.KubernetesRequestAuthentication
	// RequestAuthenticationName is the Kubernetes resource name of the
	// RequestAuthentication. It equals the Planton resource metadata.name.
	RequestAuthenticationName string
	// Namespace is the resolved namespace the RequestAuthentication is created in.
	Namespace string
	Labels    map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesrequestauthenticationv1alpha1.KubernetesRequestAuthenticationIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	requestAuthenticationName := metadata.Name

	// namespace is a StringValueOrRef foreign key. The platform middleware
	// resolves valueFrom references to literal strings before the IaC module
	// runs, so GetValue() returns the resolved value.
	namespace := spec.GetNamespace().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesRequestAuthentication",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesRequestAuthentication: target,
		RequestAuthenticationName:       requestAuthenticationName,
		Namespace:                       namespace,
		Labels:                          labels,
	}
}
