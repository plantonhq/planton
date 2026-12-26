package module

import (
	kubernetesdestinationrulev1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdestinationrule/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesDestinationRule *kubernetesdestinationrulev1alpha1.KubernetesDestinationRule
	// DestinationRuleName is the Kubernetes resource name of the DestinationRule. It equals
	// the Planton resource metadata.name.
	DestinationRuleName string
	// Namespace is the resolved namespace the DestinationRule is created in.
	Namespace string
	Labels    map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesdestinationrulev1alpha1.KubernetesDestinationRuleIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	destinationRuleName := metadata.Name

	// namespace is a StringValueOrRef foreign key. The platform middleware resolves
	// valueFrom references to literal strings before the IaC module runs, so GetValue()
	// returns the resolved value.
	namespace := spec.GetNamespace().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesDestinationRule",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesDestinationRule: target,
		DestinationRuleName:       destinationRuleName,
		Namespace:                 namespace,
		Labels:                    labels,
	}
}
