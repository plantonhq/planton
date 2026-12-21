package workload

import (
	"github.com/pkg/errors"
	kubernetesv1 "github.com/plantonhq/planton/catalog/kubernetes"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
)

// podEnvelopeKeys are the WorkloadPod fields Planton translates; every other
// field is Kubernetes' own PodSpec field and passes through. `volumes` is
// Kubernetes' own too, but joins the volumes the mounts declare.
var podEnvelopeKeys = []string{
	"serviceAccount", "imagePullSecrets", "imageRegistries", "secretDelivery",
	"initContainers", "labels", "annotations", "volumes",
}

// Restart policies the renderer writes: Always for the long-running kinds,
// and a Job's own field, Never unless set.
const (
	restartAlways = "Always"
	restartNever  = "Never"
)

// podTemplateInput is what a workload kind contributes to its pod template
// beyond the shared WorkloadPod: its app container and sidecars.
type podTemplateInput struct {
	workloadName  string
	pod           *kubernetesv1.WorkloadPod
	app           *kubernetesv1.WorkloadContainer
	sidecars      []*kubernetesv1.WorkloadContainer
	labels        map[string]string
	restartPolicy string
}

// renderPodTemplate writes the pod template every workload kind shares: the
// app container and sidecars rendered from their WorkloadContainers, inside
// the pod renderPod builds.
func renderPodTemplate(in podTemplateInput) (map[string]any, error) {
	envSecretName := EnvSecretName(in.workloadName, in.pod)
	containers := []any{}
	app, err := renderContainer(in.app, DefaultAppContainerName, envSecretName)
	if err != nil {
		return nil, errors.Wrap(err, "app container")
	}
	containers = append(containers, app)
	mounts := [][]*kubernetesv1.VolumeMount{in.app.GetVolumeMounts()}
	for i, sidecar := range in.sidecars {
		rendered, err := renderContainer(sidecar, "", envSecretName)
		if err != nil {
			return nil, errors.Wrapf(err, "sidecar %d", i)
		}
		containers = append(containers, rendered)
		mounts = append(mounts, sidecar.GetVolumeMounts())
	}
	return renderPod(podInput{
		workloadName:    in.workloadName,
		pod:             in.pod,
		containers:      containers,
		containerMounts: mounts,
		labels:          in.labels,
		restartPolicy:   in.restartPolicy,
	})
}

// podInput is a pod template's parts beyond the shared WorkloadPod: the
// containers the kind rendered and the mounts they declare, the kind's own
// volumes (KubernetesFlagd's sources), and the template's labels and
// annotations.
type podInput struct {
	workloadName    string
	pod             *kubernetesv1.WorkloadPod
	containers      []any
	containerMounts [][]*kubernetesv1.VolumeMount
	kindVolumes     []any
	labels          map[string]string
	annotations     map[string]any
	restartPolicy   string
}

// renderPod writes a pod template around the containers a kind rendered:
// Kubernetes' own PodSpec fields from the WorkloadPod as they are, and the
// envelope translated (init containers, the volumes the mounts declare,
// pull Secrets, the ServiceAccount). The template's labels are the
// workload's labels with pod.labels merged under them, so a user label can
// never change what the workload's selector matches; its annotations are the
// kind's with pod.annotations laid over them.
func renderPod(in podInput) (map[string]any, error) {
	spec := map[string]any{}
	if in.pod != nil {
		projected, err := specprojection.Project(in.pod, specprojection.JSONKeys)
		if err != nil {
			return nil, errors.Wrap(err, "project pod")
		}
		spec = projected
	}
	declaredVolumes, _ := spec["volumes"].([]any)
	for _, key := range podEnvelopeKeys {
		delete(spec, key)
	}
	spec["containers"] = in.containers

	envSecretName := EnvSecretName(in.workloadName, in.pod)
	initContainers := in.pod.GetInitContainers()
	mounts := in.containerMounts
	if len(initContainers) > 0 {
		rendered := make([]any, 0, len(initContainers))
		for i, c := range initContainers {
			ic, err := renderContainer(c, "", envSecretName)
			if err != nil {
				return nil, errors.Wrapf(err, "init container %d", i)
			}
			rendered = append(rendered, ic)
			mounts = append(mounts, c.GetVolumeMounts())
		}
		spec["initContainers"] = rendered
	}

	volumes := append(mountVolumes(mounts...), in.kindVolumes...)
	volumes = append(volumes, declaredVolumes...)
	if len(volumes) > 0 {
		spec["volumes"] = volumes
	}

	if sa := in.pod.GetServiceAccount().GetValue(); sa != "" {
		spec["serviceAccountName"] = sa
	}
	if pullSecrets := imagePullSecrets(in.workloadName, in.pod); len(pullSecrets) > 0 {
		spec["imagePullSecrets"] = pullSecrets
	}
	spec["restartPolicy"] = in.restartPolicy

	metadata := map[string]any{"labels": podLabels(in.labels, in.pod.GetLabels())}
	annotations := map[string]any{}
	for k, v := range in.annotations {
		annotations[k] = v
	}
	for k, v := range in.pod.GetAnnotations() {
		annotations[k] = v
	}
	if len(annotations) > 0 {
		metadata["annotations"] = annotations
	}
	return map[string]any{"metadata": metadata, "spec": spec}, nil
}

// imagePullSecrets lists the pod's pull Secrets: the ones image_pull_secrets
// names (references the platform has resolved to names; an empty one is
// dropped), then the module's <workload>-image-pull when the pod declares
// image_registries. Pull Secrets attached to the ServiceAccount need no entry.
func imagePullSecrets(workloadName string, pod *kubernetesv1.WorkloadPod) []any {
	var out []any
	for _, ref := range pod.GetImagePullSecrets() {
		if name := ref.GetValue(); name != "" {
			out = append(out, map[string]any{"name": name})
		}
	}
	if len(pod.GetImageRegistries()) > 0 {
		out = append(out, map[string]any{"name": ImagePullSecretName(workloadName)})
	}
	return out
}

// podLabels lays the workload's labels over the user's pod labels: a key in
// both keeps the workload's value.
func podLabels(workload, user map[string]string) map[string]any {
	out := make(map[string]any, len(workload)+len(user))
	for k, v := range user {
		out[k] = v
	}
	for k, v := range workload {
		out[k] = v
	}
	return out
}
