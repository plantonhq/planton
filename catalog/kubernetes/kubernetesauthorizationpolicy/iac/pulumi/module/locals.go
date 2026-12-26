package module

import (
	kubernetesauthorizationpolicyv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesauthorizationpolicy/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesAuthorizationPolicy *kubernetesauthorizationpolicyv1alpha1.KubernetesAuthorizationPolicy
	// AuthorizationPolicyName is the Kubernetes resource name of the
	// AuthorizationPolicy. It equals the Planton resource metadata.name.
	AuthorizationPolicyName string
	// Namespace is the resolved namespace the AuthorizationPolicy is created in.
	Namespace string
	Labels    map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesauthorizationpolicyv1alpha1.KubernetesAuthorizationPolicyIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	authorizationPolicyName := metadata.Name

	// namespace is a StringValueOrRef foreign key. The platform middleware
	// resolves valueFrom references to literal strings before the IaC module
	// runs, so GetValue() returns the resolved value.
	namespace := spec.GetNamespace().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesAuthorizationPolicy",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesAuthorizationPolicy: target,
		AuthorizationPolicyName:       authorizationPolicyName,
		Namespace:                     namespace,
		Labels:                        labels,
	}
}
