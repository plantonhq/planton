package module

import (
	"github.com/pkg/errors"
	kubernetesgatewayapicrdsv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesgatewayapicrds/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	pulumiyaml "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/yaml"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources creates all Pulumi resources for the Gateway API CRDs installation.
func Resources(ctx *pulumi.Context, iacInput *kubernetesgatewayapicrdsv1alpha1.KubernetesGatewayApiCrdsIacInput) error {
	// Initialize locals with computed values
	locals := initializeLocals(ctx, iacInput)

	// The upsert provider takes over objects the cluster already carries
	// instead of failing "already exists": a managed cluster often ships the
	// Gateway API CRDs. Twin of the Terraform module's kubectl_manifest with
	// force_conflicts. A destroy still removes them.
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfigUpsert(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to set up kubernetes provider")
	}

	// --------------------------------------------------------------------
	// Apply Gateway API CRDs
	//
	// The Gateway API CRDs are cluster-scoped resources that enable
	// Gateway, HTTPRoute, GRPCRoute, and other Gateway API resources.
	//
	// Depending on the channel:
	// - Standard (GA/beta): GatewayClass, Gateway, ListenerSet, HTTPRoute,
	//   GRPCRoute, TLSRoute, TCPRoute, UDPRoute, ReferenceGrant,
	//   BackendTLSPolicy, plus upstream's safe-upgrades admission policy
	// - Experimental: everything in standard (with experimental fields) plus
	//   the x- experimental resources
	//
	// The CRDs stay in this ConfigFile, so their resource names never change
	// (a move would delete every Gateway API CRD). The bundle's admission
	// policy and its binding are left out of it and applied after the CRDs
	// (policy.go).
	// --------------------------------------------------------------------
	if err := preflight(iacInput.ProviderConfig, locals); err != nil {
		return err
	}

	crds, err := pulumiyaml.NewConfigFile(ctx, locals.ResourceName,
		&pulumiyaml.ConfigFileArgs{
			File:            locals.ManifestURL,
			Transformations: []pulumiyaml.Transformation{withoutPolicyDocuments},
		},
		pulumi.Provider(kubernetesProvider))
	if err != nil {
		return errors.Wrap(err, "failed to apply Gateway API CRDs")
	}

	if err := policy(ctx, locals, kubernetesProvider, crds); err != nil {
		return err
	}

	// Export outputs
	return exportOutputs(ctx, locals, crds)
}
