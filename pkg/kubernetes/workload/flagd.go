package workload

import (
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

// flagdContainerEnvelopeKeys are the KubernetesFlagdContainer fields the
// renderer translates; every other field is Kubernetes' own Container field
// and passes through.
var flagdContainerEnvelopeKeys = []string{"image", "env", "volumeMounts"}

// renderFlagd writes flagd's Deployment: the pod from spec.pod (the same
// WorkloadPod the workload kinds carry) around flagd's own container.
// ConfigMap sources mount as directories (never subPath, which would never
// see an edit); flagd reads its sources from FLAGD_SOURCES (the module's
// sources Secret) and every other setting from its arguments. Unless the
// spec sets its own probes, liveness is /healthz and readiness /readyz on
// the management port: flagd reports ready only once every source has
// synced. A change to the sources rolls the pods through the
// checksum/sources annotation, because a variable read from a Secret is
// fixed at container start. With no pod.serviceAccount, flagd runs as the
// account the module creates for it, never `default`: a featureFlag source
// reads FeatureFlag resources through a Role bound to that account.
func renderFlagd(m *kubernetesflagdv1alpha1.KubernetesFlagd) (*Object, error) {
	name := m.GetMetadata().GetName()
	spec := m.GetSpec()
	namespace := spec.GetNamespace().GetValue()
	cfg, err := flagdconfig.Build(spec, namespace)
	if err != nil {
		return nil, err
	}
	envSecretName := EnvSecretName(name, spec.GetPod())
	container, mounts, err := renderFlagdContainer(name, spec, cfg, envSecretName)
	if err != nil {
		return nil, errors.Wrap(err, "flagd container")
	}

	templateLabels := FlagdLabels(m)
	for k, v := range flagdconfig.SelectorLabels(name) {
		templateLabels[k] = v
	}
	template, err := renderPod(podInput{
		workloadName:    name,
		pod:             spec.GetPod(),
		containers:      []any{container},
		containerMounts: [][]*kubernetesv1.VolumeMount{spec.GetContainer().GetVolumeMounts()},
		kindVolumes:     mounts.volumes,
		labels:          templateLabels,
		annotations:     map[string]any{"checksum/sources": cfg.SourcesChecksum},
		restartPolicy:   restartAlways,
	})
	if err != nil {
		return nil, err
	}
	podSpec := template["spec"].(map[string]any)
	podSpec["serviceAccountName"] = flagdconfig.ServiceAccountName(name, spec)

	out := map[string]any{
		"selector": matchLabels(flagdconfig.SelectorLabels(name)),
		"template": template,
	}
	setFlagdAvailability(out, spec.GetAvailability())
	return &Object{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       name,
		Namespace:  namespace,
		Labels:     FlagdLabels(m),
		Spec:       out,
	}, nil
}

// flagdMounts are the volumes flagd's own configuration needs and the
// container's mounts of them.
type flagdMounts struct {
	volumes []any
	mounts  []any
}

// flagdOwnMounts lists the volumes flagd's configuration needs: each
// ConfigMap source as a directory, each gRPC source's CA, the server's TLS
// Secret and the telemetry CA and client TLS Secrets. Their names
// (source-<n>, grpc-ca-<n>, server-tls, otel-ca, otel-tls) are refused to
// the spec's own volumes and mounts by its CEL rules.
func flagdOwnMounts(spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec, cfg *flagdconfig.Config) flagdMounts {
	var out flagdMounts
	mount := func(volume, path string, source map[string]any) {
		out.mounts = append(out.mounts, map[string]any{"name": volume, "mountPath": path, "readOnly": true})
		out.volumes = append(out.volumes, source)
	}
	for _, cm := range cfg.ConfigMapMounts {
		mount(cm.Volume, cm.MountPath, map[string]any{"name": cm.Volume, "configMap": map[string]any{"name": cm.ConfigMap}})
	}
	for _, ca := range cfg.GrpcCaMounts {
		mount(ca.Volume, ca.MountPath, secretKeyVolume(ca.Volume, ca.Secret, ca.Key))
	}
	if tls := spec.GetServer().GetTlsSecretName(); tls != "" {
		mount("server-tls", flagdconfig.ServerTlsMountPath, map[string]any{"name": "server-tls", "secret": map[string]any{"secretName": tls}})
	}
	if ca := spec.GetTelemetry().GetOtelCaCertSecret(); ca != nil {
		mount("otel-ca", flagdconfig.OtelCaMountPath, secretKeyVolume("otel-ca", ca.GetName(), ca.GetKey()))
	}
	if tls := spec.GetTelemetry().GetOtelClientTlsSecretName(); tls != "" {
		mount("otel-tls", flagdconfig.OtelTlsMountPath, map[string]any{"name": "otel-tls", "secret": map[string]any{"secretName": tls}})
	}
	return out
}

// renderFlagdContainer writes the flagd container: the spec's container
// fields as Kubernetes writes them, with flagd's name, image, arguments,
// ports, FLAGD_SOURCES and its own mounts composed in, the spec's env and
// mounts after flagd's, and flagd's health checks and sizing where the spec
// sets none.
func renderFlagdContainer(name string, spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec, cfg *flagdconfig.Config, envSecretName string) (map[string]any, flagdMounts, error) {
	c := spec.GetContainer()
	out := map[string]any{}
	if c != nil {
		projected, err := specprojection.Project(c, specprojection.JSONKeys)
		if err != nil {
			return nil, flagdMounts{}, errors.Wrap(err, "project container")
		}
		out = projected
	}
	for _, key := range flagdContainerEnvelopeKeys {
		delete(out, key)
	}
	port, managementPort, syncPort, ofrepPort := flagdconfig.Ports(spec)
	own := flagdOwnMounts(spec, cfg)

	out["name"] = flagdContainerName
	out["image"] = flagdconfig.Image(spec)
	out["args"] = stringsAny(cfg.Args)
	out["ports"] = []any{
		map[string]any{"name": "evaluation", "containerPort": port},
		map[string]any{"name": "management", "containerPort": managementPort},
		map[string]any{"name": "sync", "containerPort": syncPort},
		map[string]any{"name": "ofrep", "containerPort": ofrepPort},
	}
	userEnv, err := declaredEnvVars(c.GetEnv(), envSecretName)
	if err != nil {
		return nil, flagdMounts{}, err
	}
	sources := map[string]any{"name": "FLAGD_SOURCES", "valueFrom": map[string]any{"secretKeyRef": map[string]any{
		"name": flagdconfig.SourcesSecretName(name), "key": flagdconfig.SourcesSecretKey,
	}}}
	out["env"] = append([]any{sources}, userEnv...)
	if envFrom := envFromSources(c.GetEnv()); len(envFrom) > 0 {
		out["envFrom"] = envFrom
	}
	mounts := own.mounts
	for _, vm := range c.GetVolumeMounts() {
		mounts = append(mounts, volumeMount(vm))
	}
	if len(mounts) > 0 {
		out["volumeMounts"] = mounts
	}
	setDefault(out, "livenessProbe", flagdProbe("/healthz", 10))
	setDefault(out, "readinessProbe", flagdProbe("/readyz", 5))
	setDefault(out, "resources", flagdDefaultResources())
	return out, own, nil
}

// flagdContainerName names flagd's container.
const flagdContainerName = "flagd"

// flagdProbe is flagd's own health check: an HTTP GET on the management port.
func flagdProbe(path string, periodSeconds int) map[string]any {
	return map[string]any{
		"httpGet":             map[string]any{"path": path, "port": "management"},
		"initialDelaySeconds": 5,
		"periodSeconds":       periodSeconds,
	}
}

// setDefault sets key when the spec left it unset.
func setDefault(out map[string]any, key string, value any) {
	if _, set := out[key]; !set && value != nil {
		out[key] = value
	}
}

// flagdDefaultResources is the sizing KubernetesFlagdContainer.resources
// declares in its (default_container_resources) option, which the capacity
// estimator reads too, so the footprint and the pod agree.
func flagdDefaultResources() map[string]any {
	fd := (&kubernetesflagdv1alpha1.KubernetesFlagdContainer{}).ProtoReflect().Descriptor().Fields().ByName("resources")
	declared, _ := proto.GetExtension(fd.Options(), kubernetesv1.E_DefaultContainerResources).(*kubernetesv1.ContainerResources)
	if declared == nil {
		return nil
	}
	return containerResources(declared)
}

// setFlagdAvailability writes the Deployment's rollout settings, as the
// KubernetesDeployment renderer does for its own availability. The replica
// count is never written: the module applies it beside the object while it
// owns the size.
func setFlagdAvailability(out map[string]any, a *kubernetesflagdv1alpha1.KubernetesFlagdAvailability) {
	if a == nil {
		return
	}
	if s := a.GetStrategy(); s != nil {
		out["strategy"] = rolloutStrategy(s.GetType(), map[string]any{
			"maxUnavailable": intOrString(s.GetMaxUnavailable()),
			"maxSurge":       intOrString(s.GetMaxSurge()),
		})
	}
	setInt32(out, "minReadySeconds", a.MinReadySeconds)
	setInt32(out, "revisionHistoryLimit", a.RevisionHistoryLimit)
	setInt32(out, "progressDeadlineSeconds", a.ProgressDeadlineSeconds)
	if a.GetPaused() {
		out["paused"] = true
	}
}

// CollectFlagdLiteralEnvSecrets gathers the literal secret values of flagd's
// container and the pod's init containers into the data of the one
// <name>-env-secrets Secret, as CollectLiteralEnvSecrets does for the
// workload kinds.
func CollectFlagdLiteralEnvSecrets(spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec) map[string]string {
	return literalEnvSecrets(flagdEnvs(spec)...)
}

// CollectFlagdRemoteEnvSecrets gathers the secrets external-secrets delivers
// to flagd's container and the pod's init containers, as
// CollectRemoteEnvSecrets does for the workload kinds.
func CollectFlagdRemoteEnvSecrets(spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec) ([]RemoteEnvSecret, error) {
	return remoteEnvSecrets(flagdEnvs(spec)...)
}

// flagdEnvs lists the env blocks of flagd's container and the pod's init
// containers.
func flagdEnvs(spec *kubernetesflagdv1alpha1.KubernetesFlagdSpec) []*kubernetesv1.ContainerEnv {
	return append([]*kubernetesv1.ContainerEnv{spec.GetContainer().GetEnv()}, envsOf(spec.GetPod().GetInitContainers())...)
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
