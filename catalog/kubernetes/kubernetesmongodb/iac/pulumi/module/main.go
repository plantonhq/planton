package module

import (
	"github.com/pkg/errors"
	kubernetesmongodbv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesmongodb/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/manifestcr"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/pulumikubernetesprovider"
	"github.com/plantonhq/planton/pkg/kubernetes/manifestprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Resources creates one PerconaServerMongoDB.
//
// The object is the manifest's projection: every spec key reaches the custom
// resource under Percona's own key, `namespace` becomes metadata.namespace
// and `finalizers` metadata.finalizers. Every field the spec gains reaches
// the object with no change here. The module adds only what the projection
// cannot know (Object):
//
//   - the default finalizer, when the manifest names none;
//   - the await on `status.state == ready`, so a restore, a sync or an
//     application composed on the cluster starts against a database that
//     takes connections (a Restore applied to a cluster still starting parks
//     for good in "get backup meta: not found");
//   - the connection outputs (Connection).
//
// Terraform equivalent: the hand-owned kubectl_manifest with the same wait_for
// and the same outputs (iac/tf); parity_test.go holds the two engines to the
// same object and outputs.
func Resources(ctx *pulumi.Context, iacInput *kubernetesmongodbv1alpha1.KubernetesMongodbIacInput) error {
	kubernetesProvider, err := pulumikubernetesprovider.GetWithKubernetesProviderConfig(
		ctx, iacInput.ProviderConfig, "kubernetes")
	if err != nil {
		return errors.Wrap(err, "failed to create kubernetes provider")
	}

	obj, err := Object(iacInput.Target)
	if err != nil {
		return err
	}
	if err := manifestcr.ApplyObject(ctx, obj, pulumi.Provider(kubernetesProvider)); err != nil {
		return errors.Wrap(err, "failed to create the cluster")
	}

	c := Connection(iacInput.Target)
	ctx.Export(OpNamespace, pulumi.String(c.Namespace))
	ctx.Export(OpClusterName, pulumi.String(c.ClusterName))
	ctx.Export(OpService, pulumi.String(c.Service))
	ctx.Export(OpKubeEndpoint, pulumi.String(c.KubeEndpoint))
	ctx.Export(OpReplicaSet, pulumi.String(c.ReplicaSet))
	ctx.Export(OpPortForwardCommand, pulumi.String(c.PortForwardCommand))
	ctx.Export(OpAdminPasswordSecret, pulumi.ToStringMap(map[string]string{
		"name": c.UsersSecretName,
		"key":  AdminPasswordKey,
	}))
	ctx.Export(OpConnectionURI, pulumi.String(c.ConnectionURI))
	return nil
}

// Object renders the cluster's custom resource: the manifest's projection,
// plus the default finalizer and, unless the cluster never reports ready, the
// await annotations.
func Object(target *kubernetesmongodbv1alpha1.KubernetesMongodb) (*manifestprojection.Object, error) {
	obj, err := manifestprojection.Render(target)
	if err != nil {
		return nil, errors.Wrap(err, "render the cluster")
	}
	if len(obj.Finalizers) == 0 {
		obj.Finalizers = []string{DefaultFinalizer}
	}
	// The system users Secret is always named, `<name>-secrets` unless the
	// manifest names one: the operator's own default is one fixed name per
	// namespace that every cluster in it would share, and the outputs name
	// this Secret (Connection).
	secrets, _ := obj.Spec["secrets"].(map[string]interface{})
	if secrets == nil {
		secrets = map[string]interface{}{}
		obj.Spec["secrets"] = secrets
	}
	if users, _ := secrets["users"].(string); users == "" {
		secrets["users"] = Connection(target).UsersSecretName
	}
	if AwaitsReady(target.GetSpec()) {
		if obj.Annotations == nil {
			obj.Annotations = map[string]string{}
		}
		obj.Annotations["pulumi.com/waitFor"] = "jsonpath={.status.state}=" + ReadyState
		obj.Annotations["pulumi.com/timeoutSeconds"] = ReadyTimeoutSeconds
	}
	return obj, nil
}
