package module

import (
	"strings"

	"github.com/pkg/errors"
	kubernetes "github.com/plantonhq/planton/catalog/kubernetes"
	kubernetestektonoperatorv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetestektonoperator/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// skipAwaitTransformation marks every resource in the WORKLOADS group
// with the provider's skip-await annotation. The group applies BEFORE
// the CRDs group (the destroy-ordering chain in Resources), and nothing
// webhook-shaped in it can become ready until the CRDs exist: the
// webhook binary FATALS at startup until the tektoninstallersets CRD is
// served (webhook_init.go deletes/creates its own webhook InstallerSet
// unconditionally — verified in the operator source and live), so
// awaiting the webhook Deployment deadlocks the chain, and awaiting the
// webhook Service deadlocks one layer later on its empty endpoints
// (also verified live). Everything converges once the CRDs land
// (kubelet backoff restarts the pods), and the readiness gate after the
// CRDs waits for that (readiness_gate.go). The Terraform twin sets
// wait_for_rollout = false on the same group for the same reason.
func skipAwaitTransformation() func(state map[string]interface{}, opts ...pulumi.ResourceOption) {
	return func(state map[string]interface{}, _ ...pulumi.ResourceOption) {
		metadata, _ := state["metadata"].(map[string]interface{})
		if metadata == nil {
			metadata = map[string]interface{}{}
			state["metadata"] = metadata
		}
		annotations, _ := metadata["annotations"].(map[string]interface{})
		if annotations == nil {
			annotations = map[string]interface{}{}
			metadata["annotations"] = annotations
		}
		annotations["pulumi.com/skipAwait"] = "true"
	}
}

// autoInstallTransformation ALWAYS patches the tekton-config-defaults
// ConfigMap's AUTOINSTALL_COMPONENTS key to "false" (the release ships
// "true"). This is a design invariant, not a knob: with auto-install on,
// the operator creates its own TektonConfig named `config` (profile
// `all`) at startup — the exact object the KubernetesTekton declaration
// kind renders — and the two managers then fight over the same fields
// through server-side apply. Disabling it makes the declaration kind the
// single owner: installing the operator alone deploys no Tekton
// components. The Terraform twin performs the identical patch through
// locals merges.
func autoInstallTransformation() func(state map[string]interface{}, opts ...pulumi.ResourceOption) {
	return func(state map[string]interface{}, _ ...pulumi.ResourceOption) {
		if state["kind"] != "ConfigMap" {
			return
		}
		metadata, _ := state["metadata"].(map[string]interface{})
		if metadata == nil || metadata["name"] != vars.ConfigDefaultsConfigMapName {
			return
		}
		data, _ := state["data"].(map[string]interface{})
		if data == nil {
			data = map[string]interface{}{}
			state["data"] = data
		}
		data["AUTOINSTALL_COMPONENTS"] = "false"
	}
}

// deploymentTransformation applies the spec's typed overrides onto the
// release manifest's two Deployments — every other document applies
// verbatim (faithful distribution). The Terraform twin performs the
// identical patches through locals merges.
//
// Patched surfaces (all optional):
//   - the operator Deployment's containers (tekton-operator-lifecycle +
//     tekton-operator-cluster-operations share one image): operator_image,
//     operator_resources,
//   - the webhook Deployment's container: webhook_image,
//     webhook_resources,
//   - both pods: nodeSelector / tolerations / imagePullSecrets,
//   - image_registry: both Deployments' manifest images move to the
//     registry (an explicit operator_image / webhook_image still wins), and
//     the lifecycle container, the one that reconciles components, gets its
//     ghcr.io IMAGE_* values moved and every images table entry appended,
//     moved, so each component the operator installs pulls from it too.
//
// images is nil when image_registry is empty.
func deploymentTransformation(spec *kubernetestektonoperatorv1alpha1.KubernetesTektonOperatorSpec, images *tektonImages) (func(state map[string]interface{}, opts ...pulumi.ResourceOption), error) {
	// Kubernetes' own ResourceRequirements and Toleration keys, every
	// resource name the user sets included; nil keeps the release
	// manifest's defaults (none set at the pin).
	operatorResources, err := specprojection.KubernetesValue(spec.GetOperatorResources())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render operator_resources")
	}
	webhookResources, err := specprojection.KubernetesValue(spec.GetWebhookResources())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render webhook_resources")
	}
	tolerations, err := specprojection.KubernetesValues(spec.GetTolerations())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render tolerations")
	}

	return func(state map[string]interface{}, _ ...pulumi.ResourceOption) {
		if state["kind"] != "Deployment" {
			return
		}
		metadata, _ := state["metadata"].(map[string]interface{})
		if metadata == nil {
			return
		}

		var image string
		var resources map[string]interface{}
		isOperator := false
		switch metadata["name"] {
		case vars.OperatorDeploymentName:
			image = joinImage(spec.GetOperatorImage())
			resources = operatorResources
			isOperator = true
		case vars.WebhookDeploymentName:
			image = joinImage(spec.GetWebhookImage())
			resources = webhookResources
		default:
			return
		}
		registry := spec.GetImageRegistry()

		deploymentSpec, _ := state["spec"].(map[string]interface{})
		template, _ := deploymentSpec["template"].(map[string]interface{})
		podSpec, _ := template["spec"].(map[string]interface{})
		if podSpec == nil {
			return
		}

		containers, _ := podSpec["containers"].([]interface{})
		for _, entry := range containers {
			container, _ := entry.(map[string]interface{})
			if container == nil {
				continue
			}
			if image != "" {
				container["image"] = image
			} else if manifestImage, ok := container["image"].(string); ok {
				container["image"] = mirroredImage(manifestImage, registry)
			}
			if resources != nil {
				container["resources"] = resources
			}
			if isOperator && images != nil && container["name"] == vars.LifecycleContainerName {
				container["env"] = mirroredImageEnv(container["env"], images, registry)
			}
		}

		if len(spec.GetNodeSelector()) > 0 {
			nodeSelector := map[string]interface{}{}
			for key, value := range spec.GetNodeSelector() {
				nodeSelector[key] = value
			}
			podSpec["nodeSelector"] = nodeSelector
		}
		if tolerations != nil {
			podSpec["tolerations"] = tolerations
		}
		if names := pullSecretNames(spec); len(names) > 0 {
			pullSecrets := []interface{}{}
			for _, name := range names {
				pullSecrets = append(pullSecrets, map[string]interface{}{"name": name})
			}
			podSpec["imagePullSecrets"] = pullSecrets
		}
	}, nil
}

// mirroredImageEnv moves the lifecycle container's IMAGE_* values to the
// registry and appends every table entry the manifest does not already set,
// in table order, so both engines render one env list.
func mirroredImageEnv(env interface{}, images *tektonImages, registry string) []interface{} {
	entries, _ := env.([]interface{})
	out := make([]interface{}, 0, len(entries)+len(images.Images))
	present := map[string]bool{}
	for _, raw := range entries {
		entry, _ := raw.(map[string]interface{})
		if entry == nil {
			out = append(out, raw)
			continue
		}
		name, _ := entry["name"].(string)
		present[name] = true
		if value, ok := entry["value"].(string); ok && strings.HasPrefix(name, "IMAGE_") {
			moved := map[string]interface{}{}
			for key, field := range entry {
				moved[key] = field
			}
			moved["value"] = mirroredImage(value, registry)
			entry = moved
		}
		out = append(out, entry)
	}
	for _, image := range images.Images {
		if present[image.Name] {
			continue
		}
		out = append(out, map[string]interface{}{
			"name":  image.Name,
			"value": mirroredImage(image.Image, registry),
		})
	}
	return out
}

// joinImage folds repo:tag; empty keeps the release manifest's
// digest-pinned image.
func joinImage(image *kubernetes.ContainerImage) string {
	if image.GetRepo() == "" && image.GetTag() == "" {
		return ""
	}
	if image.GetRepo() == "" || image.GetTag() == "" {
		return image.GetRepo() + image.GetTag()
	}
	return image.GetRepo() + ":" + image.GetTag()
}

// pullSecretNames joins image_pull_secrets with both image overrides' own
// pull_secret_name entries, deduplicated — a private image override
// naturally travels with its own pull secret (Terraform twin:
// image_pull_secret_names in locals.tf).
func pullSecretNames(spec *kubernetestektonoperatorv1alpha1.KubernetesTektonOperatorSpec) []string {
	names := append([]string{}, spec.GetImagePullSecrets()...)
	for _, extra := range []string{
		spec.GetOperatorImage().GetPullSecretName(),
		spec.GetWebhookImage().GetPullSecretName(),
	} {
		if extra == "" {
			continue
		}
		seen := false
		for _, name := range names {
			if name == extra {
				seen = true
				break
			}
		}
		if !seen {
			names = append(names, extra)
		}
	}
	return names
}
