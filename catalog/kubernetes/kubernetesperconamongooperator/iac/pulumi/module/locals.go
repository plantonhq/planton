package module

import (
	"strconv"
	"strings"

	kubernetesperconamongooperatorv1alpha1 "github.com/plantonhq/planton/catalog/kubernetes/kubernetesperconamongooperator/v1alpha1"
	"github.com/plantonhq/planton/pkg/iac/pulumi/pulumimodule/provider/kubernetes/kuberneteslabelkeys"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Locals holds computed values derived from the IaC input for use across
// the module. Every resolution here has an exact twin in the Terraform
// module's locals.tf — keep them in lockstep.
type Locals struct {
	Spec *kubernetesperconamongooperatorv1alpha1.KubernetesPerconaMongoOperatorSpec

	// Resource-identity labels stamped on the module-created satellites
	// (the namespace — never injected into the chart's own resources;
	// Helm owns those).
	Labels map[string]string

	// Namespace the operator installs into (resolved literal from the
	// spec's value-or-ref). With the default watch scope this is also
	// the only namespace the operator reconciles databases in.
	Namespace string

	// Helm release name — metadata.name. The chart derives every
	// resource name from the release (Deployment, ServiceAccount, RBAC
	// through its fullname helper), so distinct release names keep
	// multiple namespace-scoped installations from colliding.
	ReleaseName string

	// Chart version resolved to the pinned default when unset, so both
	// engines install the same chart whether or not the platform's
	// defaulting middleware ran.
	ChartVersion string

	// ServiceAccountName is the operator's ServiceAccount, named by the
	// chart's fullname helper (see serviceAccountName).
	ServiceAccountName string

	// WatchNamespaces are the resolved names of the fenced watch list.
	WatchNamespaces []string
}

// initializeLocals extracts and transforms spec fields into module-local
// values.
func initializeLocals(_ *pulumi.Context, iacInput *kubernetesperconamongooperatorv1alpha1.KubernetesPerconaMongoOperatorIacInput) *Locals {
	target := iacInput.Target
	spec := target.Spec

	labels := map[string]string{
		kuberneteslabelkeys.Resource:     strconv.FormatBool(true),
		kuberneteslabelkeys.ResourceName: target.Metadata.Name,
		kuberneteslabelkeys.ResourceKind: catalogkind.CatalogKind_KubernetesPerconaMongoOperator.String(),
	}
	if target.Metadata.Id != "" {
		labels[kuberneteslabelkeys.ResourceId] = target.Metadata.Id
	}
	if target.Metadata.Org != "" {
		labels[kuberneteslabelkeys.Organization] = target.Metadata.Org
	}
	if target.Metadata.Env != "" {
		labels[kuberneteslabelkeys.Environment] = target.Metadata.Env
	}

	chartVersion := spec.GetChartVersion()
	if chartVersion == "" {
		chartVersion = vars.DefaultChartVersion
	}

	var watchNamespaces []string
	for _, ns := range spec.GetWatch().GetNamespaces() {
		if ns.GetValue() != "" {
			watchNamespaces = append(watchNamespaces, ns.GetValue())
		}
	}

	return &Locals{
		Spec:               spec,
		Labels:             labels,
		Namespace:          spec.Namespace.GetValue(),
		ReleaseName:        target.Metadata.Name,
		ChartVersion:       chartVersion,
		ServiceAccountName: serviceAccountName(target.Metadata.Name),
		WatchNamespaces:    watchNamespaces,
	}
}

// serviceAccountName is the chart's fullname helper, which names the
// operator's ServiceAccount (and its Deployment and Role): the release name
// when it already contains the chart name, otherwise
// "<release>-psmdb-operator"; cut to 63 characters with a trailing "-"
// trimmed. The module never sets fullnameOverride or nameOverride, so this
// is the whole rule. Twin of the Terraform module's
// local.service_account_name.
func serviceAccountName(releaseName string) string {
	name := releaseName
	if !strings.Contains(releaseName, vars.HelmChartName) {
		name = releaseName + "-" + vars.HelmChartName
	}
	if len(name) > 63 {
		name = name[:63]
	}
	return strings.TrimSuffix(name, "-")
}
