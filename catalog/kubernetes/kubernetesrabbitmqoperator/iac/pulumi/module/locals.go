package module

import (
	"fmt"
	kubernetesrabbitmqoperatorv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesrabbitmqoperator/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Locals holds computed values derived from the IaC input for use across
// the module. Every resolution here has an exact twin in the Terraform
// module's locals.tf — keep them in lockstep.
type Locals struct {
	KubernetesRabbitMqOperator *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperator
	Spec                       *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorSpec

	// ResourceName keys the applied manifest bundle in the Pulumi state.
	ResourceName string

	// MetricsEndpoint is the in-cluster Prometheus metrics endpoint of
	// the operator (release-manifest Service + port).
	MetricsEndpoint string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorIacInput) *Locals {
	target := iacInput.Target

	return &Locals{
		KubernetesRabbitMqOperator: target,
		Spec:                       target.Spec,
		ResourceName:               target.Metadata.Name,
		MetricsEndpoint: fmt.Sprintf("http://%s.%s.svc.cluster.local:%d/metrics",
			vars.MetricsServiceName, vars.Namespace, vars.MetricsPort),
	}
}
