package module

import (
	"fmt"

	"github.com/pkg/errors"
	kubernetesdeploymentv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesdeployment/v1alpha1"
	"github.com/plantonhq/planton/pkg/kubernetes/workload"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Locals struct {
	KubernetesDeployment *kubernetesdeploymentv1alpha1.KubernetesDeployment

	// Object is the workload object this module applies (pkg/kubernetes/workload).
	Object    *workload.Object
	Namespace string

	// SelectorLabels are the immutable pod-selection identity of this workload.
	// They key off metadata.name so multiple deployments coexist in one namespace
	// without cross-selecting each other's pods. The version label is deliberately
	// NOT part of the selector: selectors are immutable on apps/v1 Deployments, and
	// version changes on every pipeline run.
	SelectorLabels map[string]string

	// Labels are the full governance label set stamped on every created object
	// (selector labels + Planton resource tracking + the deployment track version).
	Labels map[string]string

	KubeServiceName        string
	KubeServiceFqdn        string
	KubePortForwardCommand string

	// Computed satellite resource names, prefixed with metadata.name so multiple
	// instances sharing a namespace never collide.
	EnvSecretName       string
	ImagePullSecretName string
	ImagePullSecretData map[string]string
}

func initializeLocals(ctx *pulumi.Context, iacInput *kubernetesdeploymentv1alpha1.KubernetesDeploymentIacInput) (*Locals, error) {
	locals := &Locals{}

	locals.KubernetesDeployment = iacInput.Target
	target := iacInput.Target

	if target.Spec.Container == nil || target.Spec.Container.App == nil || target.Spec.Container.App.Image == nil {
		return nil, errors.New("spec.container.app.image is required")
	}

	// The workload object, rendered once for both engines. Every object this
	// module creates beside it carries its labels.
	object, err := workload.Render(target)
	if err != nil {
		return nil, err
	}
	locals.Object = object
	locals.Labels = object.Labels
	locals.SelectorLabels = workload.SelectorLabels(target.Metadata.Name)

	locals.Namespace = target.Spec.Namespace.GetValue()
	ctx.Export(OpNamespace, pulumi.String(locals.Namespace))
	ctx.Export(OpDeploymentName, pulumi.String(target.Metadata.Name))

	// Selector labels exported as a deterministic "k=v,k=v" string so downstream
	// resources (NetworkPolicies, sibling workloads' anti-affinity, kubectl -l) can
	// consume them without re-deriving the labeling convention.
	ctx.Export(OpSelectorLabels, pulumi.String(workload.FormatSelector(locals.SelectorLabels)))

	locals.EnvSecretName = workload.EnvSecretName(target.Metadata.Name, target.Spec.Pod)
	locals.ImagePullSecretName = workload.ImagePullSecretName(target.Metadata.Name)

	// The image-pull Secret's data comes from the workload's OWN spec — the registry
	// logins declared on pod.image_registries — and from nowhere else. Nil when the
	// pod declares none: a public image, or a same-cloud registry the cluster's own
	// identity reaches, or a Secret declared beside the workload and named in
	// pod.image_pull_secrets, all need no Secret from this module.
	imagePullSecretData, err := workload.ImagePullSecretData(target.Spec.Pod)
	if err != nil {
		return nil, err
	}
	locals.ImagePullSecretData = imagePullSecretData

	// The Service is only created when the app container exposes ports, but the
	// name is always derived so outputs stay stable.
	locals.KubeServiceName = target.Metadata.Name
	if len(target.Spec.Container.App.Ports) > 0 {
		ctx.Export(OpService, pulumi.String(locals.KubeServiceName))

		locals.KubeServiceFqdn = fmt.Sprintf("%s.%s.svc.cluster.local", locals.KubeServiceName, locals.Namespace)
		ctx.Export(OpKubeEndpoint, pulumi.String(locals.KubeServiceFqdn))

		locals.KubePortForwardCommand = fmt.Sprintf("kubectl port-forward -n %s service/%s 8080:8080",
			locals.Namespace, locals.KubeServiceName)
		ctx.Export(OpPortForwardCommand, pulumi.String(locals.KubePortForwardCommand))
	} else {
		ctx.Export(OpService, pulumi.String(""))
		ctx.Export(OpKubeEndpoint, pulumi.String(""))
		ctx.Export(OpPortForwardCommand, pulumi.String(""))
	}

	return locals, nil
}
