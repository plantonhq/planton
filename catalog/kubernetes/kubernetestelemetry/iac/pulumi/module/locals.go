package module

import (
	kubernetestelemetryv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetestelemetry/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesTelemetry *kubernetestelemetryv1alpha1.KubernetesTelemetry
	// TelemetryName is the Kubernetes resource name of the Telemetry resource. It
	// equals the Planton resource metadata.name.
	TelemetryName string
	// Namespace is the resolved namespace the Telemetry resource is created in.
	Namespace string
	Labels    map[string]string
}

func initializeLocals(_ *pulumi.Context, iacInput *kubernetestelemetryv1alpha1.KubernetesTelemetryIacInput) *Locals {
	target := iacInput.Target
	metadata := target.Metadata
	spec := target.Spec

	telemetryName := metadata.Name

	// namespace is a StringValueOrRef foreign key. The platform middleware resolves
	// valueFrom references to literal strings before the IaC module runs, so
	// GetValue() returns the resolved value.
	namespace := spec.GetNamespace().GetValue()

	// Planton's identity labels, the same set the OpenTofu module stamps
	// (one definition: pkg/kubernetes/manifestprojection).
	labels := manifestprojection.IdentityLabels(manifestprojection.Identity{
		Kind:         "KubernetesTelemetry",
		Name:         metadata.Name,
		ID:           metadata.Id,
		Organization: metadata.Org,
		Environment:  metadata.Env,
	})

	return &Locals{
		KubernetesTelemetry: target,
		TelemetryName:       telemetryName,
		Namespace:           namespace,
		Labels:              labels,
	}
}
