package module

import (
	kubernetesgatewayclassv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesgatewayclass/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesGatewayClass *kubernetesgatewayclassv1alpha1.KubernetesGatewayClass
	// GatewayClassName is the cluster-scoped name of the GatewayClass resource.
	// It equals the Planton resource metadata.name.
	GatewayClassName string
	ControllerName   string
	Labels           map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesgatewayclassv1alpha1.KubernetesGatewayClassIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	// GatewayClass is cluster-scoped, so its Kubernetes resource name is simply
	// the Planton resource name (no namespace qualifier).
	gatewayClassName := metadata.Name

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesGatewayClass",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesGatewayClass: target,
		GatewayClassName:       gatewayClassName,
		ControllerName:         spec.ControllerName,
		Labels:                 labels,
	}
}
