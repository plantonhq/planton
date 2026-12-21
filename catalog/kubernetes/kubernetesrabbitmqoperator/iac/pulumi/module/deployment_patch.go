package module

import (
	"github.com/pkg/errors"
	kubernetesrabbitmqoperatorv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesrabbitmqoperator/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/specprojection"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// deploymentTransformation returns the yaml.Transformation that applies the
// spec's typed overrides onto the release manifest's operator Deployment —
// every other document applies verbatim (faithful distribution). The
// Terraform twin performs the identical patch through locals merges.
//
// Patched surfaces (all optional):
//   - OPERATOR_SCOPE_NAMESPACE env (watch_namespaces, comma-joined; absent
//     = the operator watches ALL namespaces, the upstream default),
//   - DEFAULT_RABBITMQ_IMAGE / DEFAULT_USER_UPDATER_IMAGE env (fleet-wide
//     image defaults for air-gapped clusters),
//   - the operator container image (operator_image),
//   - the operator container resources,
//   - pod nodeSelector / tolerations / imagePullSecrets.
//
// Resources and tolerations render in Kubernetes' own keys, so every
// resource name the spec sets reaches the container; unset, the release
// manifest's own (200m/500Mi requests and limits) stay.
func deploymentTransformation(spec *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorSpec) (func(state map[string]interface{}, opts ...pulumi.ResourceOption), error) {
	resources, err := specprojection.KubernetesValue(spec.GetResources())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render resources")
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
		if metadata == nil || metadata["name"] != vars.DeploymentName {
			return
		}

		deploymentSpec, _ := state["spec"].(map[string]interface{})
		template, _ := deploymentSpec["template"].(map[string]interface{})
		podSpec, _ := template["spec"].(map[string]interface{})
		if podSpec == nil {
			return
		}

		containers, _ := podSpec["containers"].([]interface{})
		if len(containers) > 0 {
			// The release manifest ships exactly one container ("operator");
			// patch it in place.
			container, _ := containers[0].(map[string]interface{})
			if container != nil {
				if extraEnv := extraEnvEntries(spec); len(extraEnv) > 0 {
					env, _ := container["env"].([]interface{})
					container["env"] = append(env, extraEnv...)
				}
				if image := resolveOperatorImage(spec); image != "" {
					container["image"] = image
				}
				if resources != nil {
					container["resources"] = resources
				}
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

// extraEnvEntries builds the env entries appended to the release
// manifest's own (which carry OPERATOR_NAMESPACE via fieldRef).
func extraEnvEntries(spec *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorSpec) []interface{} {
	entries := []interface{}{}
	if len(spec.GetWatchNamespaces()) > 0 {
		entries = append(entries, map[string]interface{}{
			"name":  "OPERATOR_SCOPE_NAMESPACE",
			"value": joinComma(spec.GetWatchNamespaces()),
		})
	}
	if spec.GetDefaultRabbitmqImage() != "" {
		entries = append(entries, map[string]interface{}{
			"name":  "DEFAULT_RABBITMQ_IMAGE",
			"value": spec.GetDefaultRabbitmqImage(),
		})
	}
	if spec.GetDefaultUserUpdaterImage() != "" {
		entries = append(entries, map[string]interface{}{
			"name":  "DEFAULT_USER_UPDATER_IMAGE",
			"value": spec.GetDefaultUserUpdaterImage(),
		})
	}
	return entries
}

func joinComma(values []string) string {
	out := ""
	for i, value := range values {
		if i > 0 {
			out += ","
		}
		out += value
	}
	return out
}

// pullSecretNames joins image_pull_secrets with operator_image's own
// pull_secret_name, deduplicated — a private image override naturally
// travels with its own pull secret (Terraform twin:
// image_pull_secret_names in locals.tf).
func pullSecretNames(spec *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorSpec) []string {
	names := append([]string{}, spec.GetImagePullSecrets()...)
	if extra := spec.GetOperatorImage().GetPullSecretName(); extra != "" {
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

// resolveOperatorImage joins repo:tag when either is set; empty keeps the
// release manifest's pinned image.
func resolveOperatorImage(spec *kubernetesrabbitmqoperatorv1alpha1.KubernetesRabbitMqOperatorSpec) string {
	image := spec.GetOperatorImage()
	if image.GetRepo() == "" && image.GetTag() == "" {
		return ""
	}
	if image.GetRepo() == "" || image.GetTag() == "" {
		return image.GetRepo() + image.GetTag()
	}
	return image.GetRepo() + ":" + image.GetTag()
}
