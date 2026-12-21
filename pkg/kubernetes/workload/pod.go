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

// podTemplateInput is what a kind contributes to its pod template beyond the
// shared WorkloadPod.
type podTemplateInput struct {
	workloadName  string
	pod           *kubernetesv1.WorkloadPod
	app           *kubernetesv1.WorkloadContainer
	sidecars      []*kubernetesv1.WorkloadContainer
	labels        map[string]string
	restartPolicy string
}

// renderPodTemplate writes the pod template every workload kind shares:
// Kubernetes' own PodSpec fields from the WorkloadPod as they are, and the
// envelope translated. The template's labels are the workload's labels with
// pod.labels merged under them, so a user label can never change what the
// workload's selector matches.
func renderPodTemplate(in podTemplateInput) (map[string]any, error) {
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

	envSecretName := EnvSecretName(in.workloadName, in.pod)

	containers := []any{}
	app, err := renderContainer(in.app, DefaultAppContainerName, envSecretName)
	if err != nil {
		return nil, errors.Wrap(err, "app container")
	}
	containers = append(containers, app)
	for i, sidecar := range in.sidecars {
		rendered, err := renderContainer(sidecar, "", envSecretName)
		if err != nil {
			return nil, errors.Wrapf(err, "sidecar %d", i)
		}
		containers = append(containers, rendered)
	}
	spec["containers"] = containers

	initContainers := in.pod.GetInitContainers()
	if len(initContainers) > 0 {
		rendered := make([]any, 0, len(initContainers))
		for i, c := range initContainers {
			ic, err := renderContainer(c, "", envSecretName)
			if err != nil {
				return nil, errors.Wrapf(err, "init container %d", i)
			}
			rendered = append(rendered, ic)
		}
		spec["initContainers"] = rendered
	}

	mountSources := append([]*kubernetesv1.WorkloadContainer{in.app}, in.sidecars...)
	mountSources = append(mountSources, initContainers...)
	volumes := append(mountVolumes(mountSources...), declaredVolumes...)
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
	if annotations := in.pod.GetAnnotations(); len(annotations) > 0 {
		metadata["annotations"] = stringMapAny(annotations)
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
