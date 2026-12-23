package module

import (
	"github.com/pkg/errors"
	kubernetesistiobasecrdsv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesistiobasecrds/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	pulumiyaml "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/yaml"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources installs the Istio base CRDs on the target Kubernetes cluster.
func Resources(ctx *pulumi.Context, iacInput *kubernetesistiobasecrdsv1alpha1.KubernetesIstioBaseCrdsIacInput) error {
	// Initialize locals with computed values
	locals := initializeLocals(ctx, iacInput)

	// The upsert provider takes over CRDs the cluster already carries instead
	// of failing "already exists": an earlier install of this kind leaves them
	// behind by design, and KubernetesIstio applies the same bundle.
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfigUpsert(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to set up kubernetes provider")
	}

	// --------------------------------------------------------------------
	// Apply the istio/base CRDs-only bundle.
	//
	// This installs ONLY the Istio CustomResourceDefinitions (networking,
	// security, telemetry, etc.) -- no istiod and no controller -- so the typed
	// Istio API components can be applied and server-side validated. The bundle
	// version is pinned (vars.IstioRelease) to the crd2pulumi SDK ref so the CRD
	// schema matches the typed custom resources.
	//
	// A destroy KEEPS the CRDs: deleting one deletes every object of that kind
	// in the cluster, and once KubernetesIstio is installed over them they are
	// the running mesh's CRDs. Twin of apply_only in the Terraform module.
	// --------------------------------------------------------------------
	crds, err := pulumiyaml.NewConfigFile(ctx, locals.ResourceName,
		&pulumiyaml.ConfigFileArgs{
			File: locals.ManifestURL,
		},
		pulumi.Provider(kubernetesProvider),
		// A transformation, because the option set on a ConfigFile doesn't
		// reach the CRDs inside it.
		pulumi.Transformations([]pulumi.ResourceTransformation{
			func(args *pulumi.ResourceTransformationArgs) *pulumi.ResourceTransformationResult {
				return &pulumi.ResourceTransformationResult{
					Props: args.Props,
					Opts:  append(args.Opts, pulumi.RetainOnDelete(true)),
				}
			},
		}))
	if err != nil {
		return errors.Wrap(err, "failed to apply istio base CRDs")
	}

	// Export outputs
	return exportOutputs(ctx, locals, crds)
}
