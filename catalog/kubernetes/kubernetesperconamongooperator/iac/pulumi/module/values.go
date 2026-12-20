package module

import (
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"sigs.k8s.io/yaml"
)

// buildHelmValues renders the typed spec into the psmdb-operator chart's
// values map, then merges the spec's helm_values escape hatch over it with
// Helm `-f` semantics (maps deep-merge with the later document winning,
// lists replace).
//
// PARITY: the Terraform module reaches the same result natively — its
// helm_release passes values = [yamlencode(typed values), helm_values] and
// the provider merges the documents in exactly this order. Keep every typed
// mapping below in lockstep with the Terraform module's locals;
// parity_test.go compares the two renderings.
//
// Chart-default-matching values render only on divergence (telemetry,
// structured logging, and the cluster-wide switch all default off
// upstream), so the rendered values stay minimal on both engines.
func buildHelmValues(locals *Locals) (map[string]interface{}, error) {
	spec := locals.Spec

	values := map[string]interface{}{}
	set := func(key string, v map[string]interface{}) {
		if len(v) > 0 {
			values[key] = v
		}
	}
	setList := func(key string, v []interface{}) {
		if len(v) > 0 {
			values[key] = v
		}
	}

	// ---- operator sizing -------------------------------------------------
	if spec.Replicas != nil {
		values["replicaCount"] = int(spec.GetReplicas())
	}
	if spec.RevisionHistoryLimit != nil {
		values["revisionHistoryLimit"] = int(spec.GetRevisionHistoryLimit())
	}

	// ---- watch scope -----------------------------------------------------
	// The chart models the scope with two independent values:
	// watchAllNamespaces (default false) and watchNamespace (a
	// comma-separated namespace list; blank = the operator's own
	// namespace). Spec CEL rules make the two spec arms mutually exclusive,
	// so at most one of the values renders. Both arms render cluster-scoped
	// RBAC in the chart.
	//
	// The chart's own `createNamespace` value (create the WATCHED
	// namespaces as kept objects nothing owns) is never rendered: watched
	// namespaces are KubernetesNamespace resources in the graph.
	if spec.GetWatch().GetClusterWide() {
		values["watchAllNamespaces"] = true
	}
	if namespaces := locals.WatchNamespaces; len(namespaces) > 0 {
		values["watchNamespace"] = strings.Join(namespaces, ",")
	}

	// ---- reconciliation ----------------------------------------------------
	// Rendered as a STRING to match the chart's own declared type (its
	// default is the string "1"); the deployment template quotes the value
	// into the MAX_CONCURRENT_RECONCILES environment variable either way,
	// and the string keeps both engines byte-identical with the chart's
	// values file.
	if spec.MaxConcurrentReconciles != nil {
		values["maxConcurrentReconciles"] = strconv.Itoa(int(spec.GetMaxConcurrentReconciles()))
	}
	env, err := projected(spec.GetEnv())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render env")
	}
	set("env", env)

	// ---- logging -----------------------------------------------------------
	// logStructured matches the chart default (false) — rendered only when
	// on. logLevel renders whenever the spec carries a value.
	if spec.GetLog().GetStructured() {
		values["logStructured"] = true
	}
	if spec.GetLog() != nil && spec.GetLog().Level != nil && spec.GetLog().GetLevel() != "" {
		values["logLevel"] = spec.GetLog().GetLevel()
	}

	// ---- telemetry ----------------------------------------------------------
	// Chart default false (telemetry on) — rendered only on explicit
	// opt-out.
	if spec.GetDisableTelemetry() {
		values["disableTelemetry"] = true
	}
	if spec.CertManagerNamespace != nil {
		values["certManagerNamespace"] = spec.GetCertManagerNamespace()
	}

	// ---- identity: ServiceAccount, workload identity, RBAC ------------------
	// The chart creates the operator ServiceAccount; the identity annotation
	// rides serviceAccount.annotations beside the spec's own.
	serviceAccount := map[string]interface{}{}
	if spec.GetServiceAccount() != nil && spec.GetServiceAccount().Create != nil {
		serviceAccount["create"] = spec.GetServiceAccount().GetCreate()
	}
	annotations := stringMapToInterface(spec.GetServiceAccount().GetAnnotations())
	for k, v := range workloadIdentityAnnotations(locals) {
		annotations[k] = v
	}
	if len(annotations) > 0 {
		serviceAccount["annotations"] = annotations
	}
	set("serviceAccount", serviceAccount)
	if spec.GetRbac() != nil && spec.GetRbac().Create != nil {
		values["rbac"] = map[string]interface{}{"create": spec.GetRbac().GetCreate()}
	}

	// ---- Deployment and pod metadata --------------------------------------
	set("annotations", stringMapToInterface(spec.GetAnnotations()))
	set("labels", stringMapToInterface(spec.GetLabels()))
	set("podAnnotations", stringMapToInterface(spec.GetPodAnnotations()))
	podLabels := stringMapToInterface(spec.GetPodLabels())
	if spec.GetWorkloadIdentity().GetAks() != nil {
		// The azure-workload-identity webhook only injects the federated
		// token volume into pods carrying this label.
		podLabels["azure.workload.identity/use"] = "true"
	}
	set("podLabels", podLabels)

	// ---- Kubernetes-typed values (exact core/v1 shapes) ---------------------
	podSecurityContext, err := projected(spec.GetPodSecurityContext())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render pod_security_context")
	}
	set("podSecurityContext", podSecurityContext)
	securityContext, err := projected(spec.GetSecurityContext())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render security_context")
	}
	set("securityContext", securityContext)
	resources, err := projected(spec.GetResources())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render resources")
	}
	set("resources", resources)
	affinity, err := projected(spec.GetAffinity())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render affinity")
	}
	set("affinity", affinity)
	tolerations, err := projectedList(spec.GetTolerations())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render tolerations")
	}
	setList("tolerations", tolerations)
	hostAliases, err := projectedList(spec.GetHostAliases())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render host_aliases")
	}
	setList("hostAliases", hostAliases)
	set("nodeSelector", stringMapToInterface(spec.GetNodeSelector()))

	// ---- probe timing ----------------------------------------------------------
	// Helm merges these over the chart's own probes, so the operator's fixed
	// httpGet endpoint stays as the chart declares it.
	livenessProbe, err := projected(spec.GetLivenessProbe())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render liveness_probe")
	}
	set("livenessProbe", livenessProbe)
	readinessProbe, err := projected(spec.GetReadinessProbe())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render readiness_probe")
	}
	set("readinessProbe", readinessProbe)

	// ---- disruption budget ------------------------------------------------------
	// The chart writes minAvailable / maxUnavailable unquoted, so "1" renders
	// as the number 1 and "50%" as a percentage.
	podDisruptionBudget, err := projected(spec.GetPodDisruptionBudget())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render pod_disruption_budget")
	}
	set("podDisruptionBudget", podDisruptionBudget)

	// ---- image ----------------------------------------------------------------
	// Pull secrets render as the raw Kubernetes object list ([{name: ...}]) —
	// the chart pipes imagePullSecrets straight into the pod spec. The image
	// override renders only the halves that are set: the chart composes
	// "<repository>:<tag>" itself, so an unset half keeps the chart's
	// default for it (repository percona/percona-server-mongodb-operator;
	// tag = the chart version).
	imagePullSecrets, err := projectedList(spec.GetImagePullSecrets())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render image_pull_secrets")
	}
	setList("imagePullSecrets", imagePullSecrets)
	image, err := projected(spec.GetImage())
	if err != nil {
		return nil, errors.Wrap(err, "failed to render image")
	}
	set("image", image)

	// ---- escape hatch (merged LAST, helm -f semantics) --------------------------
	if spec.GetHelmValues() != "" {
		overrides := map[string]interface{}{}
		if err := yaml.Unmarshal([]byte(spec.GetHelmValues()), &overrides); err != nil {
			return nil, errors.Wrap(err, "failed to parse helm_values as a YAML document")
		}
		values = mergeMaps(values, overrides)
	}

	return values, nil
}

// workloadIdentityAnnotations is the ServiceAccount annotation the spec's
// workload identity asks for (empty without one). Twin of the Terraform
// module's local.workload_identity_annotations.
func workloadIdentityAnnotations(locals *Locals) map[string]interface{} {
	out := map[string]interface{}{}
	wi := locals.Spec.GetWorkloadIdentity()
	if gke := wi.GetGke(); gke != nil {
		out["iam.gke.io/gcp-service-account"] = gke.GetServiceAccountEmail().GetValue()
	}
	if eks := wi.GetEks(); eks != nil {
		out["eks.amazonaws.com/role-arn"] = eks.GetRoleArn().GetValue()
	}
	if aks := wi.GetAks(); aks != nil {
		out["azure.workload.identity/client-id"] = aks.GetClientId().GetValue()
		if aks.TenantId != nil {
			out["azure.workload.identity/tenant-id"] = aks.GetTenantId()
		}
	}
	return out
}
