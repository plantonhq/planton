package workload

import (
	"fmt"
	"sort"
	"strings"

	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/kuberneteslabelkeys"
	"github.com/plantonhq/planton/shared"
)

// Planton's labels on a workload and on every object its module creates
// beside it: "app" and the planton.dev/* identity family every Kubernetes
// module stamps, whose one home is kuberneteslabelkeys.
const (
	LabelApp          = "app"
	LabelResourceName = kuberneteslabelkeys.ResourceName
	LabelResourceKind = kuberneteslabelkeys.ResourceKind
	LabelResourceID   = kuberneteslabelkeys.ResourceId
	LabelOrganization = kuberneteslabelkeys.Organization
	LabelEnvironment  = kuberneteslabelkeys.Environment
	// LabelVersion carries a KubernetesDeployment's track (spec.version): a
	// plain label, never a selector key, because a selector is immutable and
	// the track changes on every pipeline run.
	LabelVersion = "version"
)

// DefaultAppContainerName names the app container when the spec leaves its
// name empty.
const DefaultAppContainerName = "app"

// SelectorLabels are a workload's pod-selection identity: the Deployment's,
// StatefulSet's or DaemonSet's selector, and the selector of the Service and
// PodDisruptionBudget beside it. They key off the resource name so workloads
// sharing a namespace never select each other's pods.
func SelectorLabels(name string) map[string]string {
	return map[string]string{
		LabelApp:          name,
		LabelResourceName: name,
	}
}

// Labels are the labels stamped on a workload, its pod template and every
// object its module creates beside it: the selector labels, Planton's
// resource labels, and the organization and environment when set.
func Labels(kind string, metadata *shared.CatalogObjectMetadata) map[string]string {
	labels := identityLabels(kind, metadata)
	labels[LabelApp] = metadata.GetName()
	return labels
}

func identityLabels(kind string, metadata *shared.CatalogObjectMetadata) map[string]string {
	labels := map[string]string{
		LabelResourceName: metadata.GetName(),
		LabelResourceKind: kind,
	}
	if id := metadata.GetId(); id != "" {
		labels[LabelResourceID] = id
	}
	if org := metadata.GetOrg(); org != "" {
		labels[LabelOrganization] = org
	}
	if env := metadata.GetEnv(); env != "" {
		labels[LabelEnvironment] = env
	}
	return labels
}

// FormatSelector writes labels as a sorted "k=v,k=v" string, the syntax
// kubectl's -l flag and NetworkPolicy tooling read.
func FormatSelector(labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%s", k, labels[k]))
	}
	return strings.Join(pairs, ",")
}

// EnvSecretName names the Secret a workload's containers read env.secrets
// from: <workload>-env-secrets, which the module writes, or
// <workload>-env-external, which the External Secrets Operator writes when
// the pod's secret_delivery is external_secret. The ExternalSecret carries
// the same name. The two names differ on purpose: switching delivery creates
// the new Secret beside the old one and rolls the pods onto it, instead of
// handing one live Secret between the module and the operator.
func EnvSecretName(workloadName string, pod *kubernetesv1.WorkloadPod) string {
	if ExternalSecretDelivery(pod) != nil {
		return workloadName + "-env-external"
	}
	return workloadName + "-env-secrets"
}

// ImagePullSecretName names the docker-registry Secret the module builds
// from pod.image_registries.
func ImagePullSecretName(workloadName string) string {
	return workloadName + "-image-pull"
}
