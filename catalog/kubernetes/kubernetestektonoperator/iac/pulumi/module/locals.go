package module

import (
	kubernetestektonoperatorv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetestektonoperator/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Locals holds computed values derived from the IaC input for use across
// the module. Every resolution here has an exact twin in the Terraform
// module's locals.tf — keep them in lockstep.
type Locals struct {
	KubernetesTektonOperator *kubernetestektonoperatorv1alpha1.KubernetesTektonOperator
	Spec                     *kubernetestektonoperatorv1alpha1.KubernetesTektonOperatorSpec

	// ResourceName keys the applied manifest bundle in the Pulumi state.
	ResourceName string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetestektonoperatorv1alpha1.KubernetesTektonOperatorIacInput) *Locals {
	target := iacInput.Target

	return &Locals{
		KubernetesTektonOperator: target,
		Spec:                     target.Spec,
		ResourceName:             target.Metadata.Name,
	}
}
