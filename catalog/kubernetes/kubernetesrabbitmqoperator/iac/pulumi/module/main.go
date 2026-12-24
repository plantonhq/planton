package module

import (
	"github.com/pkg/errors"
	kubernetesrabbitmqoperatorv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesrabbitmqoperator/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	pulumiyaml "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/yaml"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources installs the RabbitMQ Cluster Operator from its released
// single-file manifest — the operator's OFFICIAL distribution (it has no
// Helm chart). The manifest applies per document, with the spec's typed
// overrides patched onto the operator Deployment and every other document
// applied verbatim: the namespace `rabbitmq-system`, the RabbitmqCluster
// CRD, RBAC, the webhook + metrics Services, the cert-manager Issuer and
// Certificates, and the mutating/validating webhook configurations.
//
// CERT-MANAGER IS A HARD PREREQUISITE (a registry prerequisite of this
// kind): the webhook serving certificate is a cert-manager Certificate
// with CA injection — without a running cert-manager the certificate
// never issues and every RabbitmqCluster admission fails (the webhooks
// are failurePolicy: Fail).
//
// APPLY MODE: the shared provider helper enables server-side apply, which
// this manifest REQUIRES — the RabbitmqCluster CRD document (~342 KB)
// exceeds the client-side last-applied-configuration annotation cap
// (256 KB). The Terraform twin applies with server_side_apply = true for
// the same reason.
//
// The manifest applies as two groups (manifest_documents.go): the CRD
// through the upsert provider, which takes over a CRD the cluster already
// carries, and every other document through the plain provider. The groups
// apply side by side, as the single file did: the operator Deployment
// becomes ready only once the CRD exists, so ordering the CRD after it
// would wait forever on a fresh cluster.
//
// DESTROY SEMANTICS: every document deletes with the resource, INCLUDING
// the CRD (also one that was on the cluster before) — which cascade-deletes
// every RabbitmqCluster on the cluster. The spec's CRD-lifecycle note
// carries the warning.
func Resources(ctx *pulumi.Context, iacInput *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorIacInput) error {
	locals := initializeLocals(ctx, iacInput)

	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfig(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to set up kubernetes provider")
	}

	// The CRDs alone go through the upsert provider, so a CRD the cluster
	// already carries is taken over instead of failing "already exists":
	// the twin of the Terraform module's kubectl_manifest with
	// force_conflicts. A destroy still removes it, including one that was
	// there before.
	crdProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfigUpsert(
		ctx, iacInput.ProviderConfig, "rabbitmq-operator-crds")
	if err != nil {
		return errors.Wrap(err, "failed to set up the kubernetes provider for the cluster-operator CRDs")
	}

	patchDeployment, err := deploymentTransformation(locals.Spec)
	if err != nil {
		return errors.Wrap(err, "failed to render the operator Deployment overrides")
	}

	partitions, err := fetchManifestPartitions(ManifestURL())
	if err != nil {
		return errors.Wrap(err, "failed to fetch the cluster-operator release manifest")
	}

	_, err = pulumiyaml.NewConfigGroup(ctx, locals.ResourceName,
		&pulumiyaml.ConfigGroupArgs{
			YAML: []string{partitions.WorkloadsYaml},
			Transformations: []pulumiyaml.Transformation{
				patchDeployment,
			},
		},
		pulumi.Provider(kubernetesProvider))
	if err != nil {
		return errors.Wrap(err, "failed to apply the cluster-operator workloads")
	}

	crdsGroup, err := pulumiyaml.NewConfigGroup(ctx, locals.ResourceName+"-crds",
		&pulumiyaml.ConfigGroupArgs{
			YAML: []string{partitions.CrdsYaml},
		},
		pulumi.Provider(crdProvider))
	if err != nil {
		return errors.Wrap(err, "failed to apply the cluster-operator CRDs")
	}

	return exportOutputs(ctx, locals, crdsGroup)
}
