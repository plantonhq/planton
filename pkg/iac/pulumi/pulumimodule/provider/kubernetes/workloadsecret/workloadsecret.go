// Package workloadsecret applies the one object a workload kind's Pulumi
// module creates through a helper: the env ExternalSecret, when the pod's
// secrets reach it through external-secrets. What the object holds is
// rendered by pkg/kubernetes/workload, which both engines share; this package
// only registers it.
package workloadsecret

import (
	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// EnvExternalSecretArgs is what a workload module hands NewEnvExternalSecret.
type EnvExternalSecretArgs struct {
	// Name is the ExternalSecret's name and the Secret it syncs
	// (workload.EnvSecretName).
	Name      string
	Namespace string
	Labels    map[string]string
	Delivery  *kubernetesv1.WorkloadSecretDeliveryExternalSecret
	Entries   []workload.RemoteEnvSecret
}

// NewEnvExternalSecret declares the workload's env ExternalSecret. No await:
// the Secret appears when the operator reaches the store, which is not part
// of applying this resource. Nothing is declared when no secret names a
// location.
func NewEnvExternalSecret(ctx *pulumi.Context, args EnvExternalSecretArgs, opts ...pulumi.ResourceOption) error {
	if len(args.Entries) == 0 {
		return nil
	}
	_, err := apiextensions.NewCustomResource(ctx, args.Name, &apiextensions.CustomResourceArgs{
		ApiVersion: pulumi.String("external-secrets.io/v1"),
		Kind:       pulumi.String("ExternalSecret"),
		Metadata: &metav1.ObjectMetaArgs{
			Name:      pulumi.String(args.Name),
			Namespace: pulumi.String(args.Namespace),
			Labels:    pulumi.ToStringMap(args.Labels),
		},
		OtherFields: kubernetes.UntypedArgs{"spec": workload.EnvExternalSecretSpec(args.Name, args.Delivery, args.Entries)},
	}, opts...)
	if err != nil {
		return errors.Wrap(err, "failed to create the workload's env ExternalSecret")
	}
	return nil
}
