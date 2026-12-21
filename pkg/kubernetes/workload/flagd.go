package workload

import (
	"sort"

	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	kubernetesflagdv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesflagd/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/plantonhq/planton/pkg/kubernetes/flagdconfig"
	"github.com/plantonhq/planton/shared/catalogkind"
	"google.golang.org/protobuf/proto"
)

// FlagdLabels are a KubernetesFlagd's labels: Planton's resource labels,
// without the workload kinds' `app` label (flagd selects its pods by
// flagdconfig.SelectorLabels).
func FlagdLabels(m *kubernetesflagdv1alpha1.KubernetesFlagd) map[string]string {
	return identityLabels(catalogkind.CatalogKind_KubernetesFlagd.String(), m.GetMetadata())
}

// renderFlagd writes flagd's Deployment from its own spec. ConfigMap sources
// mount as directories (never subPath, which would never see an edit); flagd
// reads its sources from FLAGD_SOURCES (the module's sources Secret) and
// every other setting from its arguments. Liveness is /healthz and readiness
// /readyz on the management port: flagd reports ready only once every source
// has synced. A change to the sources rolls the pods through the
// checksum/sources annotation, because a variable read from a Secret is
// fixed at container start.
func renderFlagd(m *kubernetesflagdv1alpha1.KubernetesFlagd) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	namespace := spec.GetNamespace().GetValue()
	cfg, err := flagdconfig.Build(spec, namespace)
	if err != nil {
		return nil, err
	}
	port, managementPort, syncPort, ofrepPort := flagdconfig.Ports(spec)
	labels := FlagdLabels(m)
	selector := flagdconfig.SelectorLabels(name)

	env := []any{map[string]any{"name": "FLAGD_SOURCES", "valueFrom": map[string]any{"secretKeyRef": map[string]any{
		"name": flagdconfig.SourcesSecretName(name), "key": flagdconfig.SourcesSecretKey,
	}}}}
	for _, k := range flagdconfig.SortedKeys(spec.GetExtraEnv()) {
		env = append(env, map[string]any{"name": k, "value": spec.GetExtraEnv()[k]})
	}
	secretEnvNames := make([]string, 0, len(spec.GetExtraEnvFromSecret()))
	for k := range spec.GetExtraEnvFromSecret() {
		secretEnvNames = append(secretEnvNames, k)
	}
	sort.Strings(secretEnvNames)
	for _, k := range secretEnvNames {
		ref := spec.GetExtraEnvFromSecret()[k]
		env = append(env, map[string]any{"name": k, "valueFrom": map[string]any{"secretKeyRef": map[string]any{
			"name": ref.GetName(), "key": ref.GetKey(),
		}}})
	}

	var mounts, volumes []any
	mount := func(volume, path string) {
		mounts = append(mounts, map[string]any{"name": volume, "mountPath": path, "readOnly": true})
	}
	for _, cm := range cfg.ConfigMapMounts {
		mount(cm.Volume, cm.MountPath)
		volumes = append(volumes, map[string]any{"name": cm.Volume, "configMap": map[string]any{"name": cm.ConfigMap}})
	}
	for _, ca := range cfg.GrpcCaMounts {
		mount(ca.Volume, ca.MountPath)
		volumes = append(volumes, secretKeyVolume(ca.Volume, ca.Secret, ca.Key))
	}
	if tls := spec.GetServer().GetTlsSecretName(); tls != "" {
		mount("server-tls", flagdconfig.ServerTlsMountPath)
		volumes = append(volumes, map[string]any{"name": "server-tls", "secret": map[string]any{"secretName": tls}})
	}
	if ca := spec.GetTelemetry().GetOtelCaCertSecret(); ca != nil {
		mount("otel-ca", flagdconfig.OtelCaMountPath)
		volumes = append(volumes, secretKeyVolume("otel-ca", ca.GetName(), ca.GetKey()))
	}
	if tls := spec.GetTelemetry().GetOtelClientTlsSecretName(); tls != "" {
		mount("otel-tls", flagdconfig.OtelTlsMountPath)
		volumes = append(volumes, map[string]any{"name": "otel-tls", "secret": map[string]any{"secretName": tls}})
	}

	pullPolicy := spec.GetImage().GetPullPolicy()
	if pullPolicy == "" {
		pullPolicy = "IfNotPresent"
	}
	container := map[string]any{
		"name":            "flagd",
		"image":           flagdconfig.Image(spec),
		"imagePullPolicy": pullPolicy,
		"args":            stringsAny(cfg.Args),
		"env":             env,
		"ports": []any{
			map[string]any{"name": "evaluation", "containerPort": port},
			map[string]any{"name": "management", "containerPort": managementPort},
			map[string]any{"name": "sync", "containerPort": syncPort},
			map[string]any{"name": "ofrep", "containerPort": ofrepPort},
		},
		"livenessProbe": map[string]any{
			"httpGet":             map[string]any{"path": "/healthz", "port": "management"},
			"initialDelaySeconds": 5,
			"periodSeconds":       10,
		},
		"readinessProbe": map[string]any{
			"httpGet":             map[string]any{"path": "/readyz", "port": "management"},
			"initialDelaySeconds": 5,
			"periodSeconds":       5,
		},
	}
	if len(mounts) > 0 {
		container["volumeMounts"] = mounts
	}
	if r := containerResources(spec.GetResources()); r != nil {
		container["resources"] = r
	}
	if sc := spec.GetContainerSecurityContext(); sc != nil {
		if container["securityContext"], err = projectKubernetes(sc); err != nil {
			return nil, err
		}
	}

	podSpec := map[string]any{
		"containers":         []any{container},
		"serviceAccountName": flagdconfig.ServiceAccountName(name, spec),
		"restartPolicy":      restartAlways,
	}
	if s := spec.GetScheduling(); s != nil {
		// KubernetesFlagdScheduling's fields are PodSpec fields under their
		// own keys: nodeSelector, tolerations, affinity,
		// topologySpreadConstraints, schedulerName.
		scheduling, err := projectKubernetes(s)
		if err != nil {
			return nil, err
		}
		for k, v := range scheduling {
			podSpec[k] = v
		}
	}
	if sc := spec.GetPodSecurityContext(); sc != nil {
		if podSpec["securityContext"], err = projectKubernetes(sc); err != nil {
			return nil, err
		}
	}
	if len(volumes) > 0 {
		podSpec["volumes"] = volumes
	}
	if names := spec.GetImage().GetPullSecretNames(); len(names) > 0 {
		refs := make([]any, 0, len(names))
		for _, n := range names {
			refs = append(refs, map[string]any{"name": n})
		}
		podSpec["imagePullSecrets"] = refs
	}

	// The pod's labels: the user's, then Planton's, then the selector, each
	// winning over the one before.
	templateLabels := podLabels(labels, spec.GetPodLabels())
	for k, v := range selector {
		templateLabels[k] = v
	}
	annotations := map[string]any{"checksum/sources": cfg.SourcesChecksum}
	for k, v := range spec.GetPodAnnotations() {
		annotations[k] = v
	}

	return &Object{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       name,
		Namespace:  namespace,
		Labels:     labels,
		Spec: map[string]any{
			"selector": matchLabels(selector),
			"template": map[string]any{
				"metadata": map[string]any{"labels": templateLabels, "annotations": annotations},
				"spec":     podSpec,
			},
		},
	}, nil
}

// projectKubernetes writes a message in Kubernetes JSON.
func projectKubernetes(msg proto.Message) (map[string]any, error) {
	out, err := specprojection.Project(msg, specprojection.JSONKeys)
	if err != nil {
		return nil, errors.Wrapf(err, "project %s", msg.ProtoReflect().Descriptor().Name())
	}
	return out, nil
}

// secretKeyVolume mounts one key of a Secret as a file of the same name.
func secretKeyVolume(volume, secret, key string) map[string]any {
	return map[string]any{"name": volume, "secret": map[string]any{
		"secretName": secret,
		"items":      []any{map[string]any{"key": key, "path": key}},
	}}
}

// containerResources writes Planton's cpu/memory resources as Kubernetes
// ResourceRequirements, or nil when neither requests nor limits are set.
func containerResources(r *kubernetesv1.ContainerResources) map[string]any {
	out := map[string]any{}
	if m := cpuMemory(r.GetRequests()); len(m) > 0 {
		out["requests"] = m
	}
	if m := cpuMemory(r.GetLimits()); len(m) > 0 {
		out["limits"] = m
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cpuMemory(c *kubernetesv1.CpuMemory) map[string]any {
	out := map[string]any{}
	if c.GetCpu() != "" {
		out["cpu"] = c.GetCpu()
	}
	if c.GetMemory() != "" {
		out["memory"] = c.GetMemory()
	}
	return out
}
