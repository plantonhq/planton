package module

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/pkg/errors"
	kubernetescorev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	kubernetesmetav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// readinessGate declares, in the widened-watch arms only, the stand-in
// ConfigMap whose creation waits until the operator's validating webhook
// answers (Terraform twin: kubectl_manifest.readiness_gate in
// iac/tf/readiness_gate.tf, which carries the full rationale). The chart's
// Deployment has no readiness probe, so the release reports ready before the
// webhook listens, and a PerconaXtraDBCluster applied right after would be
// refused by the Fail-closed webhook the module registers.
//
// The gate is a BeforeCreate hook, as in the Tekton operator: a failing
// before hook fails the step before the ConfigMap is recorded, so the next
// `up` creates it again and gates again. ReplaceOnChanges("*") with
// DeleteBeforeReplace mirrors the Terraform twin's force_new, and the chart
// version in the data makes a new release gate again. The hook never runs on
// a destroy or a preview.
func readinessGate(ctx *pulumi.Context, locals *Locals, kubernetesProvider pulumi.ProviderResource, deps []pulumi.Resource) error {
	hook, err := ctx.RegisterResourceHook(readinessGateConfigMapName(locals), func(*pulumi.ResourceHookArgs) error {
		_ = ctx.Log.Info("waiting for the Percona XtraDB operator's webhook to answer a dry-run PerconaXtraDBCluster", nil)
		if err := runReadinessGate(locals); err != nil {
			return err
		}
		_ = ctx.Log.Info("the Percona XtraDB operator's webhook is serving", nil)
		return nil
	}, nil)
	if err != nil {
		return errors.Wrap(err, "registering the pxc-operator readiness gate")
	}

	_, err = kubernetescorev1.NewConfigMap(ctx, readinessGateConfigMapName(locals),
		&kubernetescorev1.ConfigMapArgs{
			Metadata: &kubernetesmetav1.ObjectMetaArgs{
				Name:      pulumi.String(readinessGateConfigMapName(locals)),
				Namespace: pulumi.String(locals.Namespace),
				Labels:    pulumi.ToStringMap(readinessGateLabels(locals)),
			},
			Data: pulumi.ToStringMap(readinessGateData(locals)),
		},
		pulumi.Provider(kubernetesProvider),
		pulumi.DependsOn(deps),
		pulumi.ReplaceOnChanges([]string{"*"}),
		pulumi.DeleteBeforeReplace(true),
		pulumi.ResourceHooks(&pulumi.ResourceHookBinding{
			BeforeCreate: []*pulumi.ResourceHook{hook},
		}))
	if err != nil {
		return errors.Wrap(err, "failed to apply the pxc-operator readiness gate")
	}
	return nil
}

// readinessGateConfigMapName is the stand-in's name, the Terraform twin's
// readiness_gate_config_map_name.
func readinessGateConfigMapName(locals *Locals) string {
	return locals.ReleaseName + "-readiness"
}

// readinessGateLabels are the stand-in's labels, identical to the Terraform
// twin's readiness_gate_labels.
func readinessGateLabels(locals *Locals) map[string]string {
	labels := map[string]string{}
	for k, v := range locals.Labels {
		labels[k] = v
	}
	labels["app.kubernetes.io/name"] = "pxc-operator-readiness"
	labels["app.kubernetes.io/part-of"] = "pxc-operator"
	return labels
}

// readinessGateData is the stand-in's data, identical to the Terraform
// twin's readiness_gate_data. The chart version is in it so a new release
// replaces the ConfigMap and gates again.
func readinessGateData(locals *Locals) map[string]string {
	return map[string]string{
		"purpose":      "Marks the Percona XtraDB operator ready to serve: created only after its validating webhook answered a dry-run PerconaXtraDBCluster. Deleting it changes nothing.",
		"chartVersion": locals.ChartVersion,
	}
}

// runReadinessGate runs the gate script with the deploy's environment, and on
// failure returns the script's own explanation (bounded, so a chatty kubectl
// never floods the engine's diagnostics).
func runReadinessGate(locals *Locals) error {
	cmd := exec.Command("/bin/sh", "-c", readinessGateScript)
	cmd.Env = append(os.Environ(),
		"PXC_OPERATOR_NAMESPACE="+locals.Namespace,
		"PXC_OPERATOR_RELEASE="+locals.ReleaseName)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	explanation := strings.TrimSpace(string(out))
	if len(explanation) > 4096 {
		explanation = "..." + explanation[len(explanation)-4096:]
	}
	return fmt.Errorf("the Percona XtraDB operator is not ready to serve (%v):\n%s", err, explanation)
}

// readinessGateScript is the gate itself. PARITY: the Terraform module carries
// this exact text (iac/tf/readiness_gate.tf, local readiness_gate_script); its
// `# parity:` marker lets the repository's cross-engine parity guard
// (hack/guards/ensure_cross_engine_script_parity.sh) prove the two are
// byte-identical, so the engines can never gate on different conditions.
const readinessGateScript = `# The Percona XtraDB operator's readiness gate. It exits 0 once the
# operator's validating webhook answers for a PerconaXtraDBCluster, and
# otherwise says what it waited for and what to check. Inputs:
# PXC_OPERATOR_NAMESPACE, PXC_OPERATOR_RELEASE, and the deploy's kubeconfig
# environment.
if ! command -v kubectl >/dev/null 2>&1; then
  echo "the Percona XtraDB operator's readiness gate needs kubectl on PATH to ask the cluster whether the operator's webhook answers; install kubectl where this deploy runs" >&2
  exit 1
fi
if [ -z "$KUBECONFIG" ] && [ -n "$KUBE_CONFIG_PATH" ]; then
  KUBECONFIG="$KUBE_CONFIG_PATH"
  export KUBECONFIG
fi
set -- --namespace "$PXC_OPERATOR_NAMESPACE"
if [ -n "$KUBE_CTX" ]; then
  set -- "$@" --context "$KUBE_CTX"
fi
answer_file=$(mktemp)
trap 'rm -f "$answer_file"' EXIT
deadline=$(( $(date +%s) + 300 ))
while :; do
  # A server-side dry run of a PerconaXtraDBCluster passes through the
  # operator's webhook and writes nothing. Only two answers prove the
  # webhook served it: the dry run succeeding, or the webhook denying it by
  # name. An AlreadyExists comes only after admission, so it counts too.
  # Anything else (the webhook not listening yet, the CRD not established,
  # the dry run itself refused, a schema error) keeps it waiting.
  if printf 'apiVersion: pxc.percona.com/v1\nkind: PerconaXtraDBCluster\nmetadata:\n  name: planton-readiness-probe\n' | kubectl "$@" create --dry-run=server -f - >/dev/null 2>"$answer_file"; then
    exit 0
  fi
  if grep -q 'admission webhook "validationwebhook.pxc.percona.com" denied' "$answer_file"; then
    exit 0
  fi
  if grep -q '(AlreadyExists)' "$answer_file"; then
    exit 0
  fi
  if [ "$(date +%s)" -ge "$deadline" ]; then
    echo "the Percona XtraDB operator's webhook did not answer within 5m, so a PerconaXtraDBCluster applied now would be refused; the API server's last answer: $(cat "$answer_file"); read the operator's log (kubectl -n $PXC_OPERATOR_NAMESPACE logs -l app.kubernetes.io/instance=$PXC_OPERATOR_RELEASE)" >&2
    exit 1
  fi
  sleep 5
done
`
