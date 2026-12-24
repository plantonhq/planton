# The readiness gate (widened watch only): this resource reports done only
# when the operator's validating webhook answers, so a PerconaXtraDBCluster
# applied next is never refused for an operator that is still starting.
#
# WHY A GATE: in the widened-watch arms the module registers the
# validationwebhook.pxc.percona.com webhook (failurePolicy Fail) before the
# release. The chart's Deployment carries no readiness probe, so Helm's wait
# ends as soon as the container starts, before the operator's webhook server
# listens. Measured: the operator "deployed" in 21s and a cluster applied 4s
# later was refused ("failed calling webhook ... connection refused").
#
# WHAT IT WAITS FOR: a server-side dry run of a PerconaXtraDBCluster in the
# operator's namespace either succeeding or being denied BY the webhook (any
# answer the webhook itself gives means it serves). Every other answer keeps
# it waiting: the webhook not listening, the CRD not established, the dry run
# refused, a schema error. Own-namespace installs register no webhook and run
# no gate.
#
# THE STAND-IN: a ConfigMap applied after the release and the webhook. Its
# data carries the chart version and force_new replaces it on any change, so
# a new operator release gates again. The gate runs as its create-time
# provisioner: a failure marks it for replacement, so the next apply gates
# again. The Pulumi module declares the same ConfigMap and runs the same
# script as a BeforeCreate hook (readiness_gate.go). The pattern is the
# Tekton operator's (kubernetestektonoperator/iac/tf/readiness_gate.tf).
#
# kubectl must be on PATH where this module runs; the Planton runner image
# carries it.

locals {
  readiness_gate_config_map_name = "${local.release_name}-readiness"

  # The gate's own labels: the ConfigMap is the module's, not the chart's.
  readiness_gate_labels = merge(local.labels, {
    "app.kubernetes.io/name"    = "pxc-operator-readiness"
    "app.kubernetes.io/part-of" = "pxc-operator"
  })

  readiness_gate_data = {
    purpose      = "Marks the Percona XtraDB operator ready to serve: created only after its validating webhook answered a dry-run PerconaXtraDBCluster. Deleting it changes nothing."
    chartVersion = local.chart_version
  }

  # The inputs the script reads, beside the kubeconfig environment the
  # deploy already carries (KUBECONFIG, KUBE_CONFIG_PATH, KUBE_CTX).
  readiness_gate_environment = {
    PXC_OPERATOR_NAMESPACE = local.namespace
    PXC_OPERATOR_RELEASE   = local.release_name
  }

  # parity: readiness_gate.go readinessGateScript
  readiness_gate_script = <<EOT
# The Percona XtraDB operator's readiness gate. It exits 0 once the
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
EOT
}

resource "kubectl_manifest" "readiness_gate" {
  count = local.watch_widened ? 1 : 0

  yaml_body = yamlencode({
    apiVersion = "v1"
    kind       = "ConfigMap"
    metadata = {
      name      = local.readiness_gate_config_map_name
      namespace = local.namespace
      labels    = local.readiness_gate_labels
    }
    data = local.readiness_gate_data
  })

  server_side_apply = true
  field_manager     = "planton"
  force_conflicts   = true
  force_new         = true

  # The script rides the environment and the command only evals it, so the
  # deploy log shows one line rather than the whole script.
  provisioner "local-exec" {
    interpreter = ["/bin/sh", "-c"]
    command     = "eval \"$PXC_OPERATOR_READINESS_GATE\""
    environment = merge(local.readiness_gate_environment, {
      PXC_OPERATOR_READINESS_GATE = local.readiness_gate_script
    })
  }

  depends_on = [
    helm_release.percona_mysql_operator,
    kubernetes_validating_webhook_configuration_v1.pxc_validation,
  ]
}
