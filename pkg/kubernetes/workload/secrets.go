package workload

import (
	"sort"
	"strings"

	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/externalsecretsstore"
	"github.com/plantonhq/planton/pkg/kubernetes/dockerconfigjson"
)

// The Secrets a workload module creates beside the workload, rendered here so
// both engines fill them identically. The workload object references them by
// name (EnvSecretName, ImagePullSecretName); the module creates them before
// the workload, because a pod that starts before its Secret exists fails.

// ExternalSecretDelivery returns the pod's external-secrets delivery, or nil
// when its secrets reach the pod as a Kubernetes Secret the module writes.
func ExternalSecretDelivery(pod *kubernetesv1.WorkloadPod) *kubernetesv1.WorkloadSecretDeliveryExternalSecret {
	return pod.GetSecretDelivery().GetExternalSecret()
}

// CollectLiteralEnvSecrets gathers the literal secret values of every
// container handed to it (app, sidecars and init containers) into the data
// of the one <workload>-env-secrets Secret, keyed by env name. One Secret per
// workload keeps teardown atomic; sharing it across containers is safe
// because each container reads its keys by explicit secretKeyRef.
func CollectLiteralEnvSecrets(containers ...*kubernetesv1.WorkloadContainer) map[string]string {
	return literalEnvSecrets(envsOf(containers)...)
}

// literalEnvSecrets is CollectLiteralEnvSecrets over the containers' env
// blocks, which is all it reads: a kind whose containers are not all
// WorkloadContainers (KubernetesFlagd's own container) hands its env blocks
// here directly.
func literalEnvSecrets(envs ...*kubernetesv1.ContainerEnv) map[string]string {
	data := map[string]string{}
	for _, env := range envs {
		for _, s := range env.GetSecrets() {
			if src, ok := s.GetSource().(*kubernetesv1.SecretEnvVar_Value); ok && src.Value != "" {
				data[s.GetName()] = src.Value
			}
		}
	}
	return data
}

// RemoteEnvSecret is one env secret the External Secrets Operator syncs: the
// env name (its key in the synced Secret) and where its value lives.
type RemoteEnvSecret struct {
	Name     string
	Key      string
	Property string
}

// CollectRemoteEnvSecrets gathers every secret that names where it lives
// (remoteRef) across the containers handed to it, sorted by name so the
// ExternalSecret renders stably. A secret still holding a value is refused:
// a `$secret/` reference is resolved to its location only by Planton, and a
// literal would land in the ExternalSecret in plain text (the specs' CEL
// rules refuse both first; this is the renderer's own guard).
func CollectRemoteEnvSecrets(containers ...*kubernetesv1.WorkloadContainer) ([]RemoteEnvSecret, error) {
	return remoteEnvSecrets(envsOf(containers)...)
}

// remoteEnvSecrets is CollectRemoteEnvSecrets over the containers' env
// blocks, which is all it reads.
func remoteEnvSecrets(envs ...*kubernetesv1.ContainerEnv) ([]RemoteEnvSecret, error) {
	byName := map[string]RemoteEnvSecret{}
	for _, env := range envs {
		for _, s := range env.GetSecrets() {
			switch src := s.GetSource().(type) {
			case *kubernetesv1.SecretEnvVar_RemoteRef:
				byName[s.GetName()] = RemoteEnvSecret{Name: s.GetName(), Key: src.RemoteRef.GetKey(), Property: src.RemoteRef.GetProperty()}
			case *kubernetesv1.SecretEnvVar_Value:
				if strings.HasPrefix(src.Value, "$secret/") {
					return nil, errors.Errorf("secret %s is a $secret/ reference, which only Planton resolves to where it lives; "+
						"outside Planton, name where it lives in the store with remoteRef", s.GetName())
				}
				return nil, errors.Errorf("secret %s holds a value, but this workload's secrets reach the pod through external-secrets, "+
					"which reads each value from the store; name where it lives with remoteRef, or deliver the workload's secrets as a Kubernetes Secret", s.GetName())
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

// EnvExternalSecretSpec renders the spec of the workload's env ExternalSecret
// (external-secrets.io/v1), named EnvSecretName: one data entry per remote
// secret, its secretKey the env name the containers read, synced into a
// Secret of the same name that the ExternalSecret owns.
func EnvExternalSecretSpec(name string, delivery *kubernetesv1.WorkloadSecretDeliveryExternalSecret, entries []RemoteEnvSecret) map[string]any {
	data := make([]any, 0, len(entries))
	for _, e := range entries {
		remoteRef := map[string]any{"key": e.Key}
		if e.Property != "" {
			remoteRef["property"] = e.Property
		}
		data = append(data, map[string]any{"secretKey": e.Name, "remoteRef": remoteRef})
	}
	spec := map[string]any{
		"secretStoreRef": externalsecretsstore.StoreRef(delivery.GetStore()),
		"target":         map[string]any{"name": name, "creationPolicy": "Owner"},
		"data":           data,
	}
	if delivery.RefreshInterval != nil {
		spec["refreshInterval"] = delivery.GetRefreshInterval()
	}
	return spec
}

// ImagePullSecretDataKey is the one key a kubernetes.io/dockerconfigjson
// Secret carries.
const ImagePullSecretDataKey = ".dockerconfigjson"

// ImagePullSecretData renders pod.image_registries as the data of the
// workload's <workload>-image-pull Secret, or nil when the pod declares no
// registry (a public image, or a registry the cluster's own identity reaches,
// needs no Secret). The renderer adds the Secret to the pod's
// imagePullSecrets exactly when this is non-nil. Passwords arrive resolved:
// the platform replaces each `$secret/` reference before any module runs.
func ImagePullSecretData(pod *kubernetesv1.WorkloadPod) (map[string]string, error) {
	if len(pod.GetImageRegistries()) == 0 {
		return nil, nil
	}
	auths := make([]dockerconfigjson.Auth, 0, len(pod.GetImageRegistries()))
	for _, r := range pod.GetImageRegistries() {
		if r == nil {
			continue
		}
		auths = append(auths, dockerconfigjson.Auth{
			Server:   r.GetServer(),
			Username: r.GetUsername(),
			Password: r.GetPassword(),
			Email:    r.GetEmail(),
		})
	}
	doc, err := dockerconfigjson.Encode(auths)
	if err != nil {
		return nil, errors.Wrap(err, "failed to build the image-pull secret from pod.image_registries")
	}
	return map[string]string{ImagePullSecretDataKey: doc}, nil
}

// envsOf lists the containers' env blocks; a nil container has none.
func envsOf(containers []*kubernetesv1.WorkloadContainer) []*kubernetesv1.ContainerEnv {
	envs := make([]*kubernetesv1.ContainerEnv, 0, len(containers))
	for _, c := range containers {
		envs = append(envs, c.GetEnv())
	}
	return envs
}
