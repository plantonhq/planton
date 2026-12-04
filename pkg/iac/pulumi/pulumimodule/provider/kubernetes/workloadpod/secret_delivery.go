package workloadpod

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/externalsecretsstore"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes"
	"github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apiextensions"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// How a workload's secrets reach its pods (WorkloadPod.secret_delivery).
//
// By default the module writes every literal value into ONE workload-scoped
// Secret, <workload>-env-secrets (CollectLiteralEnvSecrets). With
// external_secret, the module writes no value at all: it declares ONE
// ExternalSecret, <workload>-env-external, and the External Secrets Operator
// reads each value from the store's backend into a Secret of that name. The
// containers reference whichever Secret the delivery names, so the env wiring
// is identical in both modes; only who writes the Secret changes.
//
// The two modes use different Secret names on purpose: switching a workload
// from one to the other creates the new Secret beside the old one and rolls
// the pods onto it, instead of handing one live Secret from the module to the
// operator (where the module's delete of its own Secret would race the
// operator's create).

// ExternalSecretDelivery returns the workload's external-secrets delivery, or
// nil when its secrets reach the pod as a Kubernetes Secret the module writes.
func ExternalSecretDelivery(pod *kubernetesv1.WorkloadPod) *kubernetesv1.WorkloadSecretDeliveryExternalSecret {
	return pod.GetSecretDelivery().GetExternalSecret()
}

// EnvSecretName names the Secret a workload's containers read env.secrets from:
// <workload>-env-secrets, or <workload>-env-external when the secrets arrive
// through external-secrets.
func EnvSecretName(workloadName string, pod *kubernetesv1.WorkloadPod) string {
	if ExternalSecretDelivery(pod) != nil {
		return fmt.Sprintf("%s-env-external", workloadName)
	}
	return fmt.Sprintf("%s-env-secrets", workloadName)
}

// RemoteEnvSecret is one env secret the operator syncs: the env name (the key in
// the materialized Secret) and where its value lives in the store.
type RemoteEnvSecret struct {
	Name     string
	Key      string
	Property string
}

// CollectRemoteEnvSecrets gathers every secret that names where it lives
// (remoteRef) across the containers handed to it -- app, sidecars and init
// containers, the same set CollectLiteralEnvSecrets reads -- sorted by name so
// the rendered ExternalSecret is stable. A secret still holding a value in this
// mode is refused: a `$secret/` reference is resolved to its location only by
// Planton, and a literal would land in the ExternalSecret in plain text (the
// workload specs' CEL rules refuse both first; this is the module's own guard).
func CollectRemoteEnvSecrets(containers ...*kubernetesv1.WorkloadContainer) ([]RemoteEnvSecret, error) {
	byName := map[string]RemoteEnvSecret{}
	for _, c := range containers {
		if c == nil || c.Env == nil {
			continue
		}
		for _, s := range c.Env.Secrets {
			switch src := s.Source.(type) {
			case *kubernetesv1.SecretEnvVar_RemoteRef:
				byName[s.Name] = RemoteEnvSecret{Name: s.Name, Key: src.RemoteRef.GetKey(), Property: src.RemoteRef.GetProperty()}
			case *kubernetesv1.SecretEnvVar_Value:
				if strings.HasPrefix(src.Value, "$secret/") {
					return nil, errors.Errorf("secret %s is a $secret/ reference, which only Planton resolves to where it lives; "+
						"outside Planton, name where it lives in the store with remoteRef", s.Name)
				}
				return nil, errors.Errorf("secret %s holds a value, but this workload's secrets reach the pod through external-secrets, "+
					"which reads each value from the store; name where it lives with remoteRef, or deliver the workload's secrets as a Kubernetes Secret", s.Name)
			}
		}
	}
	entries := make([]RemoteEnvSecret, 0, len(byName))
	for _, e := range byName {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries, nil
}

// EnvExternalSecretArgs is what a workload module hands NewEnvExternalSecret.
type EnvExternalSecretArgs struct {
	// The ExternalSecret's name and the Secret it materializes (EnvSecretName).
	Name      string
	Namespace string
	Labels    map[string]string
	Delivery  *kubernetesv1.WorkloadSecretDeliveryExternalSecret
	Entries   []RemoteEnvSecret
}

// NewEnvExternalSecret declares the workload's env ExternalSecret: one data
// entry per secret, its secretKey the env name the containers reference. No
// await: the Secret appears when the operator reaches the store, which is not
// part of applying this resource (the same never-block-on-a-controller posture
// as the KubernetesExternalSecret kind). Nothing is declared when the workload
// has no secret that names a location.
func NewEnvExternalSecret(ctx *pulumi.Context, args EnvExternalSecretArgs, opts ...pulumi.ResourceOption) error {
	if len(args.Entries) == 0 {
		return nil
	}
	data := make([]interface{}, 0, len(args.Entries))
	for _, e := range args.Entries {
		remoteRef := map[string]interface{}{"key": e.Key}
		if e.Property != "" {
			remoteRef["property"] = e.Property
		}
		data = append(data, map[string]interface{}{"secretKey": e.Name, "remoteRef": remoteRef})
	}
	spec := map[string]interface{}{
		"secretStoreRef": externalsecretsstore.StoreRef(args.Delivery.GetStore()),
		"target":         map[string]interface{}{"name": args.Name, "creationPolicy": "Owner"},
		"data":           data,
	}
	if args.Delivery.RefreshInterval != nil {
		spec["refreshInterval"] = args.Delivery.GetRefreshInterval()
	}
	_, err := apiextensions.NewCustomResource(ctx, args.Name, &apiextensions.CustomResourceArgs{
		ApiVersion: pulumi.String("external-secrets.io/v1"),
		Kind:       pulumi.String("ExternalSecret"),
		Metadata: &metav1.ObjectMetaArgs{
			Name:      pulumi.String(args.Name),
			Namespace: pulumi.String(args.Namespace),
			Labels:    pulumi.ToStringMap(args.Labels),
		},
		OtherFields: kubernetes.UntypedArgs{"spec": spec},
	}, opts...)
	if err != nil {
		return errors.Wrap(err, "failed to create the workload's env ExternalSecret")
	}
	return nil
}
