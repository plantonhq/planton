package module

import (
	kubernetesgatewayv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesgateway/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesGateway *kubernetesgatewayv1alpha1.KubernetesGateway
	// GatewayName is the Kubernetes resource name of the Gateway. It equals the
	// Planton resource metadata.name.
	GatewayName string
	// Namespace is the resolved namespace the Gateway is created in.
	Namespace string
	// GatewayClassName is the resolved name of the GatewayClass this Gateway
	// belongs to.
	GatewayClassName string
	Labels           map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetesgatewayv1alpha1.KubernetesGatewayIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	gatewayName := metadata.Name

	// namespace and gateway_class_name are StringValueOrRef foreign keys. The
	// platform middleware resolves valueFrom references to literal strings
	// before the IaC module runs, so GetValue() returns the resolved value.
	namespace := spec.GetNamespace().GetValue()
	gatewayClassName := spec.GetGatewayClassName().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesGateway",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesGateway: target,
		GatewayName:       gatewayName,
		Namespace:         namespace,
		GatewayClassName:  gatewayClassName,
		Labels:            labels,
	}
}
