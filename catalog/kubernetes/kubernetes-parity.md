---
title: "Kubernetes Parity"
description: "Measured parity of the Kubernetes catalog against the upstream definitions its modules install"
icon: "check-circle"
order: 90
---

<!-- GENERATED FILE -- DO NOT EDIT.
     Rendered from the stored upstream definitions, the kind registry, the
     Kubernetes modules, the per-kind provider-parity manifests, and the
     E2E profiles.
     parameters: provider=kubernetes lane=sources
     Regenerate: make generate-provider-parity-report -->

# Kubernetes Parity

This catalog is **built for 100% parity** with the software it installs:
every setting of the upstream Helm chart or custom resource a kind deploys
is representable through the kind, or carries a recorded reason why it is
not -- omission is a decision, never an accident. This page is the
measurement, generated from the same accounting that gates the repository's
CI. It makes no achieved-parity claim: a kind counts as PROVEN only when
live end-to-end runs pass on every IaC engine it runs on, and the tables
below show exactly how far that has progressed.

## What is measured

Kubernetes has no single provider schema to measure against. Each kind is
measured against the upstream definitions its own module installs: the
values of the Helm chart it installs, or the CustomResourceDefinition of the
custom resource it creates, at the version the module installs by default.
Every upstream setting is one of:

- **matched** -- a spec field writes it under the same JSON key and path;
- **mapped** -- a spec field of another name writes it, recorded in the
  kind's `iac/provider-parity.yaml`;
- **module-owned** -- the module sets it itself, by recorded judgment;
- **excluded** -- deliberately not offered, with the reason recorded in the
  same file;
- **delegated** -- the value is one of Kubernetes' own types (a pod's
  affinity, a container's resources), which the kind models with a shared
  type: the type is measured once against the API Kubernetes publishes
  (below), and the kind is accounted only when the type is.

In reverse, every spec field must reach an upstream setting or carry a
recorded reason. **Accounted** means both directions hold with no
unexplained gap. **Proven** means live end-to-end runs passed on every IaC
engine the kind runs on.

Breadth is demand-driven for Kubernetes: which kinds exist follows what
people need to run, and every kind the catalog admits is held to full depth.

## Measurement baseline

**98 of 146 kinds measured; 26 at total accounting; 133 proven live.**

Every upstream definition measured, at the exact release it was taken from:

| Source | Upstream | Version | Kinds measured against it |
|---|---|---|---|
| Release manifests | `https://github.com/kubernetes-sigs/agent-sandbox/releases/download/{{version}}/sandbox-with-extensions.yaml` | `v1.0.7` | 3 |
| Release manifests | `https://github.com/kubernetes-sigs/agent-sandbox/releases/download/{{version}}/sandbox.yaml` | `v1.0.7` | 1 |
| Release manifests | `https://github.com/kubernetes-sigs/gateway-api/releases/download/{{version}}/standard-install.yaml` | `v1.6.1` | 8 |
| Release manifests | `https://raw.githubusercontent.com/agent-substrate/substrate/{{version}}/manifests/ate-install/generated/ate.dev_csidriverconfigs.yaml` | `v1.0.1` | 1 |
| Release manifests | `https://raw.githubusercontent.com/agent-substrate/substrate/{{version}}/manifests/ate-install/generated/ate.dev_sandboxconfigs.yaml` | `v1.0.1` | 1 |
| Release manifests | `https://raw.githubusercontent.com/agent-substrate/substrate/{{version}}/manifests/ate-install/generated/ate.dev_workerpools.yaml` | `v1.0.1` | 1 |
| Release manifests | `https://raw.githubusercontent.com/istio/istio/{{version}}/manifests/charts/base/files/crd-all.gen.yaml` | `1.30.3` | 2 |
| Kubernetes API | `https://raw.githubusercontent.com/kubernetes/kubernetes/{{version}}/api/openapi-spec/v3/api__v1_openapi.json` | `v1.37.1` | 39 |
| Kubernetes API | `https://raw.githubusercontent.com/kubernetes/kubernetes/{{version}}/api/openapi-spec/v3/apis__apps__v1_openapi.json` | `v1.37.1` | 6 |
| Kubernetes API | `https://raw.githubusercontent.com/kubernetes/kubernetes/{{version}}/api/openapi-spec/v3/apis__batch__v1_openapi.json` | `v1.37.1` | 5 |
| Helm chart | `https://airflow.apache.org/airflow` | `1.22.0` | 1 |
| Helm chart | `https://apache.github.io/spark-kubernetes-operator/spark-kubernetes-operator` | `1.8.0` | 1 |
| Helm chart | `https://apache.github.io/superset/superset` | `0.22.4` | 1 |
| Helm chart | `https://argoproj.github.io/argo-helm/argo-cd` | `10.2.1` | 1 |
| Helm chart | `https://argoproj.github.io/argo-helm/argo-workflows` | `1.0.23` | 1 |
| Helm chart | `https://blob.istio.io/istio-release/charts/base` | `1.30.3` | 1 |
| Helm chart | `https://blob.istio.io/istio-release/charts/cni` | `1.30.3` | 1 |
| Helm chart | `https://blob.istio.io/istio-release/charts/istiod` | `1.30.3` | 1 |
| Helm chart | `https://blob.istio.io/istio-release/charts/ztunnel` | `1.30.3` | 1 |
| Helm chart | `https://charts.external-secrets.io/external-secrets` | `2.8.0` | 1 |
| Helm chart | `https://charts.gofeatureflag.org/relay-proxy` | `1.56.0` | 1 |
| Helm chart | `https://charts.jenkins.io/jenkins` | `5.8.8` | 1 |
| Helm chart | `https://charts.jetstack.io/cert-manager` | `v1.20.3` | 1 |
| Helm chart | `https://charts.signoz.io/signoz` | `0.133.0` | 1 |
| Helm chart | `https://cloudnative-pg.github.io/charts/cloudnative-pg` | `0.29.0` | 1 |
| Helm chart | `https://cloudnative-pg.github.io/charts/plugin-barman-cloud` | `0.9.0` | 1 |
| Helm chart | `https://docs.altinity.com/clickhouse-operator/altinity-clickhouse-operator` | `0.27.2` | 1 |
| Helm chart | `https://downloads.apache.org/flink/flink-kubernetes-operator-1.15.0/flink-kubernetes-operator` | `1.15.0` | 1 |
| Helm chart | `https://go.temporal.io/helm-charts/temporal` | `1.6.0` | 1 |
| Helm chart | `https://grafana-community.github.io/helm-charts/grafana` | `12.8.0` | 1 |
| Helm chart | `https://grafana-community.github.io/helm-charts/loki` | `18.5.4` | 1 |
| Helm chart | `https://grafana-community.github.io/helm-charts/tempo` | `2.2.3` | 1 |
| Helm chart | `https://helm.cilium.io/cilium` | `1.19.6` | 1 |
| Helm chart | `https://helm.goharbor.io/harbor` | `1.19.1` | 1 |
| Helm chart | `https://helm.neo4j.com/neo4j/neo4j` | `2026.6.0` | 1 |
| Helm chart | `https://hub.jupyter.org/helm-chart/jupyterhub` | `4.4.0` | 1 |
| Helm chart | `https://kedacore.github.io/charts/keda` | `2.20.1` | 1 |
| Helm chart | `https://kubernetes-sigs.github.io/external-dns/external-dns` | `1.21.1` | 1 |
| Helm chart | `https://kubernetes-sigs.github.io/metrics-server/metrics-server` | `3.13.1` | 1 |
| Helm chart | `https://kubernetes.github.io/autoscaler/cluster-autoscaler` | `9.59.0` | 1 |
| Helm chart | `https://kubernetes.github.io/ingress-nginx/ingress-nginx` | `4.15.1` | 1 |
| Helm chart | `https://kyverno.github.io/kyverno/kyverno` | `3.8.2` | 1 |
| Helm chart | `https://langfuse.github.io/langfuse-k8s/langfuse` | `2.1.5` | 1 |
| Helm chart | `https://nats-io.github.io/k8s/helm/charts/nats` | `2.14.2` | 1 |
| Helm chart | `https://open-policy-agent.github.io/gatekeeper/charts/gatekeeper` | `3.23.0` | 1 |
| Helm chart | `https://open-telemetry.github.io/opentelemetry-helm-charts/opentelemetry-operator` | `0.120.0` | 1 |
| Helm chart | `https://openbao.github.io/openbao-helm/openbao` | `0.28.6` | 1 |
| Helm chart | `https://openfga.github.io/helm-charts/openfga` | `0.3.10` | 1 |
| Helm chart | `https://opensearch-project.github.io/opensearch-k8s-operator/opensearch-operator` | `2.8.0` | 1 |
| Helm chart | `https://percona.github.io/percona-helm-charts/psmdb-operator` | `1.24.0` | 5 |
| Helm chart | `https://percona.github.io/percona-helm-charts/pxc-operator` | `1.20.0` | 1 |
| Helm chart | `https://prometheus-community.github.io/helm-charts/kube-prometheus-stack` | `91.8.2` | 3 |
| Helm chart | `https://qdrant.github.io/qdrant-helm/qdrant` | `1.18.2` | 1 |
| Helm chart | `https://ray-project.github.io/kuberay-helm/kuberay-operator` | `1.6.2` | 1 |
| Helm chart | `https://seaweedfs.github.io/seaweedfs/helm/seaweedfs` | `4.40.0` | 1 |
| Helm chart | `https://solr.apache.org/charts/solr-operator` | `0.9.1` | 1 |
| Helm chart | `https://strimzi.io/charts/strimzi-kafka-operator` | `1.1.0` | 1 |
| Helm chart | `https://trinodb.github.io/charts/trino` | `1.42.2` | 1 |
| Helm chart | `https://ui.charts.kafbat.io/kafka-ui` | `1.6.4` | 1 |
| Helm chart | `https://valkey.io/valkey-helm/valkey` | `0.11.0` | 1 |
| Helm chart | `https://vmware-tanzu.github.io/helm-charts/velero` | `12.1.0` | 1 |
| Helm chart | `oci://ghcr.io/actions/actions-runner-controller-charts/gha-runner-scale-set-controller` | `0.14.2` | 1 |
| Helm chart | `oci://ghcr.io/actions/actions-runner-controller-charts/gha-runner-scale-set` | `0.14.2` | 1 |
| Helm chart | `oci://ghcr.io/deliveryhero/helm-charts/locust` | `0.35.0` | 1 |
| Helm chart | `oci://ghcr.io/plantonhq/charts/planton-operator` | `0.30.2` | 1 |
| Helm chart | `oci://ghcr.io/plantonhq/charts/planton-runner` | `0.14.0` | 1 |
| Helm chart | `oci://public.ecr.aws/karpenter/karpenter-crd` | `1.14.0` | 1 |
| Helm chart | `oci://public.ecr.aws/karpenter/karpenter` | `1.14.0` | 1 |
| Served by the platform | `gke` | `1.36.4-gke.2046002` | 1 |

The Kubernetes API release is the newest one every stored custom resource that embeds Kubernetes' own types is generated from. It moves when they do, so no kind offers a field its cluster would prune.

## Depth: per-kind accounting

| Kind | Measured against | Upstream settings | Matched | Mapped | Module-owned | Excluded | Delegated | Unaccounted | Uncovered spec fields | Accounted | Proven |
|---|---|---|---|---|---|---|---|---|---|---|---|
| KubernetesAgentSandbox | `sandbox.yaml@v1.0.7` | 851 | 851 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAgentSandboxClaim | `sandbox-with-extensions.yaml@v1.0.7` | 30 | 30 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAgentSandboxTemplate | `sandbox-with-extensions.yaml@v1.0.7` | 877 | 877 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAgentSandboxWarmPool | `sandbox-with-extensions.yaml@v1.0.7` | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAgentSubstrateCsiDriverConfig | `ate.dev_csidriverconfigs.yaml@v1.0.1` | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAgentSubstrateSandboxConfig | `ate.dev_sandboxconfigs.yaml@v1.0.1` | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAgentSubstrateWorkerPool | `ate.dev_workerpools.yaml@v1.0.1` | 31 | 31 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesAirflow | `airflow@1.22.0` | 11062 | 14 | 0 | 0 | 0 | 8 | 11040 | 105 | ❌ | ✅ pulumi, terraform |
| KubernetesAltinityOperator | `altinity-clickhouse-operator@0.27.2` | 186 | 5 | 0 | 0 | 0 | 2 | 179 | 18 | ❌ | ✅ pulumi, terraform |
| KubernetesArgoWorkflows | `argo-workflows@1.0.23` | 295 | 12 | 0 | 0 | 0 | 2 | 281 | 43 | ❌ | ✅ pulumi, terraform |
| KubernetesArgocd | `argo-cd@10.2.1` | 1136 | 15 | 0 | 0 | 0 | 7 | 1114 | 40 | ❌ | ✅ pulumi, terraform |
| KubernetesAuthorizationPolicy | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesBackendTlsPolicy | `standard-install.yaml@v1.6.1` | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesCertManager | `cert-manager@v1.20.3` | 242 | 14 | 0 | 0 | 0 | 4 | 224 | 20 | ❌ | ✅ pulumi, terraform |
| KubernetesCilium | `cilium@1.19.6` | 1157 | 16 | 0 | 0 | 0 | 1 | 1140 | 24 | ❌ | ✅ pulumi, terraform |
| KubernetesCloudNativePgOperator | `cloudnative-pg@0.29.0` | 69 | 6 | 0 | 0 | 0 | 2 | 61 | 11 | ❌ | ✅ pulumi, terraform |
| KubernetesClusterAutoscaler | `cluster-autoscaler@9.59.0` | 118 | 0 | 0 | 0 | 0 | 0 | 118 | 65 | ❌ | ✅ pulumi, terraform |
| KubernetesCnpgBarmanCloudPlugin | `plugin-barman-cloud@0.9.0` | 51 | 7 | 0 | 0 | 0 | 2 | 42 | 6 | ❌ | ✅ pulumi, terraform |
| KubernetesCronJob | `apis__batch__v1_openapi.json@v1.37.1` | 940 | 7 | 0 | 0 | 0 | 0 | 933 | 605 | ❌ | partial: pulumi, terraform |
| KubernetesDaemonSet | `apis__apps__v1_openapi.json@v1.37.1` | 884 | 3 | 0 | 0 | 0 | 0 | 881 | 590 | ❌ | partial: pulumi, terraform |
| KubernetesDeployment | `apis__apps__v1_openapi.json@v1.37.1` | 887 | 0 | 0 | 0 | 0 | 0 | 887 | 604 | ❌ | ✅ pulumi, terraform |
| KubernetesDestinationRule | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesEnvoyFilter | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesExternalDns | `external-dns@1.21.1` | 141 | 18 | 0 | 0 | 0 | 5 | 118 | 48 | ❌ | ✅ pulumi, terraform |
| KubernetesExternalSecretsOperator | `external-secrets@2.8.0` | 330 | 6 | 0 | 0 | 0 | 4 | 320 | 22 | ❌ | ✅ pulumi, terraform |
| KubernetesFlagd | `apis__apps__v1_openapi.json@v1.37.1` | 887 | 1 | 0 | 0 | 0 | 0 | 886 | 142 | ❌ | ✅ pulumi, terraform |
| KubernetesFlinkOperator | `flink-kubernetes-operator@1.15.0` | 78 | 3 | 0 | 0 | 0 | 0 | 75 | 19 | ❌ | ✅ pulumi, terraform |
| KubernetesGatekeeper | `gatekeeper@3.23.0` | 251 | 1 | 0 | 0 | 0 | 3 | 247 | 44 | ❌ | ✅ pulumi, terraform |
| KubernetesGateway | `standard-install.yaml@v1.6.1` | 45 | 45 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesGatewayClass | `standard-install.yaml@v1.6.1` | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesGhaRunnerScaleSet | `gha-runner-scale-set@0.14.2` | 7 | 1 | 0 | 0 | 0 | 0 | 6 | 31 | ❌ | ✅ pulumi, terraform |
| KubernetesGhaRunnerScaleSetController | `gha-runner-scale-set-controller@0.14.2` | 30 | 6 | 0 | 0 | 0 | 1 | 23 | 23 | ❌ | ✅ pulumi, terraform |
| KubernetesGkeComputeClass | `gke@1.36.4-gke.2046002` | 314 | 314 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | partial: pulumi, tofu |
| KubernetesGoFeatureFlag | `relay-proxy@1.56.0` | 40 | 9 | 0 | 0 | 0 | 3 | 28 | 336 | ❌ | ✅ pulumi, terraform |
| KubernetesGrafana | `apis__batch__v1_openapi.json@v1.37.1`, `grafana@12.8.0` | 1293 | 4 | 0 | 0 | 0 | 1 | 1288 | 79 | ❌ | ✅ pulumi, terraform |
| KubernetesGrpcRoute | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesHarbor | `harbor@1.19.1` | 504 | 22 | 0 | 0 | 0 | 4 | 478 | 111 | ❌ | ✅ pulumi, terraform |
| KubernetesHelmRelease | `release:helm_release` (external) | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesHttpRoute | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesIngressNginx | `ingress-nginx@4.15.1` | 345 | 1 | 0 | 0 | 0 | 1 | 343 | 55 | ❌ | ✅ pulumi, terraform |
| KubernetesIstio | `base@1.30.3`, `cni@1.30.3`, `istiod@1.30.3`, `ztunnel@1.30.3` | 261 | 0 | 0 | 0 | 0 | 0 | 261 | 57 | ❌ | ✅ pulumi, terraform |
| KubernetesJenkins | `jenkins@5.8.8` | 328 | 0 | 0 | 0 | 0 | 0 | 328 | 9 | ❌ | partial: pulumi |
| KubernetesJob | `apis__batch__v1_openapi.json@v1.37.1` | 907 | 17 | 0 | 0 | 0 | 0 | 890 | 589 | ❌ | partial: pulumi, terraform |
| KubernetesJupyterHub | `jupyterhub@4.4.0` | 366 | 5 | 0 | 0 | 0 | 1 | 360 | 85 | ❌ | ✅ pulumi, terraform |
| KubernetesKafkaUi | `kafka-ui@1.6.4` | 73 | 1 | 0 | 0 | 0 | 2 | 70 | 30 | ❌ | ✅ pulumi, terraform |
| KubernetesKarapace | `apis__apps__v1_openapi.json@v1.37.1`, `apis__apps__v1_openapi.json@v1.37.1` | 1774 | 2 | 0 | 0 | 0 | 0 | 1772 | 47 | ❌ | ✅ pulumi, terraform |
| KubernetesKarpenter | `karpenter-crd@1.14.0`, `karpenter@1.14.0` | 86 | 0 | 0 | 0 | 0 | 1 | 85 | 37 | ❌ | partial: pulumi, tofu |
| KubernetesKarpenterEc2NodeClass | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | partial: pulumi, tofu |
| KubernetesKarpenterNodePool | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | partial: pulumi, tofu |
| KubernetesKeda | `keda@2.20.1` | 302 | 6 | 0 | 0 | 0 | 1 | 295 | 33 | ❌ | ✅ pulumi, terraform |
| KubernetesKubePrometheusStack | `kube-prometheus-stack@91.8.2` | 1414 | 3 | 0 | 0 | 0 | 0 | 1411 | 132 | ❌ | ✅ pulumi, terraform |
| KubernetesKubeRayOperator | `kuberay-operator@1.6.2` | 60 | 3 | 0 | 0 | 0 | 2 | 55 | 9 | ❌ | ✅ pulumi, terraform |
| KubernetesKyverno | `kyverno@3.8.2` | 744 | 18 | 0 | 0 | 0 | 9 | 717 | 51 | ❌ | ✅ pulumi, terraform |
| KubernetesLangfuse | `langfuse@2.1.5` | 412 | 10 | 0 | 0 | 0 | 0 | 402 | 623 | ❌ | ✅ pulumi, terraform |
| KubernetesListenerSet | `standard-install.yaml@v1.6.1` | 21 | 21 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesLocust | `locust@0.35.0` | 112 | 6 | 0 | 0 | 0 | 1 | 105 | 50 | ❌ | ✅ pulumi, terraform |
| KubernetesLoki | `loki@18.5.4` | 1908 | 4 | 0 | 0 | 0 | 1 | 1903 | 71 | ❌ | ✅ pulumi, terraform |
| KubernetesMetricsServer | `metrics-server@3.13.1` | 107 | 8 | 0 | 0 | 0 | 3 | 96 | 17 | ❌ | ✅ pulumi, terraform |
| KubernetesMlflow | `apis__apps__v1_openapi.json@v1.37.1`, `apis__batch__v1_openapi.json@v1.37.1` | 1827 | 0 | 0 | 0 | 0 | 0 | 1827 | 69 | ❌ | ✅ pulumi, terraform |
| KubernetesMongodb | `psmdb-operator@1.24.0` | 6752 | 6752 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | partial: pulumi, terraform |
| KubernetesMongodbBackup | `psmdb-operator@1.24.0` | 7 | 7 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | partial: pulumi, terraform |
| KubernetesMongodbClusterSync | `psmdb-operator@1.24.0` | 188 | 188 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | partial: pulumi, terraform |
| KubernetesMongodbRestore | `psmdb-operator@1.24.0` | 101 | 101 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | partial: pulumi, terraform |
| KubernetesNats | `nats@2.14.2` | 242 | 0 | 0 | 0 | 0 | 0 | 242 | 59 | ❌ | ✅ pulumi, terraform |
| KubernetesNeo4j | `neo4j@2026.6.0` | 170 | 3 | 0 | 0 | 0 | 0 | 167 | 35 | ❌ | ✅ pulumi, terraform |
| KubernetesOpenBao | `apis__batch__v1_openapi.json@v1.37.1`, `apis__batch__v1_openapi.json@v1.37.1`, `openbao@0.28.6` | 2087 | 7 | 0 | 0 | 0 | 2 | 2078 | 94 | ❌ | ✅ pulumi, terraform |
| KubernetesOpenFga | `openfga@0.3.10` | 171 | 9 | 0 | 0 | 0 | 1 | 161 | 51 | ❌ | ✅ pulumi, terraform |
| KubernetesOpenSearchOperator | `opensearch-operator@2.8.0` | 67 | 2 | 0 | 0 | 0 | 1 | 64 | 19 | ❌ | ✅ pulumi, terraform |
| KubernetesOtelOperator | `opentelemetry-operator@0.120.0` | 141 | 1 | 0 | 0 | 0 | 0 | 140 | 23 | ❌ | ✅ pulumi, terraform |
| KubernetesPeerAuthentication | `crd-all.gen.yaml@1.30.3` | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesPerconaMongoOperator | `psmdb-operator@1.24.0` | 42 | 22 | 4 | 9 | 0 | 7 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesPerconaMysqlOperator | `pxc-operator@1.20.0` | 31 | 5 | 0 | 0 | 0 | 5 | 21 | 16 | ❌ | ✅ pulumi, terraform |
| KubernetesPlantonOperator | `planton-operator@0.30.2` | 24 | 9 | 0 | 0 | 0 | 5 | 10 | 9 | ❌ | ✅ pulumi, terraform |
| KubernetesPlantonRunner | `planton-runner@0.14.0` | 38 | 5 | 0 | 0 | 0 | 5 | 28 | 10 | ❌ | ✅ pulumi, terraform |
| KubernetesPodMonitor | `kube-prometheus-stack@91.8.2` | 128 | 128 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesPrometheusRule | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesQdrant | `qdrant@1.18.2` | 107 | 2 | 0 | 0 | 0 | 1 | 104 | 26 | ❌ | ✅ pulumi, terraform |
| KubernetesReferenceGrant | `standard-install.yaml@v1.6.1` | 6 | 6 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesRequestAuthentication | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesSeaweedFs | `seaweedfs@4.40.0` | 650 | 13 | 0 | 0 | 0 | 4 | 633 | 29 | ❌ | ✅ pulumi, terraform |
| KubernetesServiceEntry | `crd-all.gen.yaml@1.30.3` | 18 | 18 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesServiceMonitor | `kube-prometheus-stack@91.8.2` | 133 | 133 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesSignoz | `signoz@0.133.0` | 523 | 8 | 0 | 0 | 0 | 2 | 513 | 39 | ❌ | ✅ pulumi, terraform |
| KubernetesSolrOperator | `solr-operator@0.9.1` | 33 | 4 | 0 | 0 | 0 | 2 | 27 | 17 | ❌ | ✅ pulumi, terraform |
| KubernetesSparkOperator | `spark-kubernetes-operator@1.8.0` | 98 | 1 | 0 | 0 | 0 | 0 | 97 | 23 | ❌ | ✅ pulumi, terraform |
| KubernetesStatefulSet | `apis__apps__v1_openapi.json@v1.37.1` | 954 | 3 | 0 | 0 | 0 | 0 | 951 | 603 | ❌ | partial: pulumi, terraform |
| KubernetesStigmer | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesStrimziKafkaOperator | `strimzi-kafka-operator@1.1.0` | 113 | 13 | 0 | 0 | 0 | 5 | 95 | 8 | ❌ | ✅ pulumi, terraform |
| KubernetesSuperset | `superset@0.22.4` | 29 | 7 | 0 | 0 | 0 | 0 | 22 | 59 | ❌ | ✅ pulumi, terraform |
| KubernetesTcpRoute | `standard-install.yaml@v1.6.1` | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesTelemetry | — | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | ❌ | ✅ pulumi, terraform |
| KubernetesTempo | `tempo@2.2.3` | 123 | 1 | 0 | 0 | 0 | 0 | 122 | 51 | ❌ | ✅ pulumi, terraform |
| KubernetesTemporal | `temporal@1.6.0` | 260 | 0 | 0 | 0 | 0 | 0 | 260 | 122 | ❌ | ✅ pulumi, terraform |
| KubernetesTlsRoute | `standard-install.yaml@v1.6.1` | 14 | 14 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesTrino | `trino@1.42.2` | 173 | 10 | 0 | 0 | 0 | 1 | 162 | 78 | ❌ | ✅ pulumi, terraform |
| KubernetesUdpRoute | `standard-install.yaml@v1.6.1` | 13 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | ✅ | ✅ pulumi, terraform |
| KubernetesValkey | `valkey@0.11.0` | 148 | 13 | 0 | 0 | 0 | 1 | 134 | 37 | ❌ | ✅ pulumi, terraform |
| KubernetesVelero | `velero@12.1.0` | 145 | 0 | 0 | 0 | 0 | 0 | 145 | 74 | ❌ | ✅ pulumi, terraform |

## Shared types: Kubernetes' own types

A chart value that is one of Kubernetes' own types (affinity, tolerations,
resources, a security context) is modeled with a shared type, and measured
once, against the API Kubernetes publishes, instead of in every kind. A type
that holds another delegates that field to it. Every kind using a type
with gaps shares them, and is not accounted until the type is.

**26 of 28 shared types at total accounting.**

| Type | Kubernetes type | Kubernetes settings | Matched | Mapped | Delegated | Unaccounted | Uncovered fields | Accounted |
|---|---|---|---|---|---|---|---|---|
| ContainerResources | `io.k8s.api.core.v1.ResourceRequirements` | 4 | 0 | 0 | 0 | 4 | 4 | ❌ |
| KubernetesCoreV1ApiAffinity | `io.k8s.api.core.v1.Affinity` | 63 | 0 | 0 | 63 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiAppArmorProfile | `io.k8s.api.core.v1.AppArmorProfile` | 2 | 2 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiCapabilities | `io.k8s.api.core.v1.Capabilities` | 2 | 2 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiHostAlias | `io.k8s.api.core.v1.HostAlias` | 2 | 2 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiLabelSelector | `io.k8s.apimachinery.pkg.apis.meta.v1.LabelSelector` | 4 | 1 | 0 | 3 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiLabelSelectorRequirement | `io.k8s.apimachinery.pkg.apis.meta.v1.LabelSelectorRequirement` | 3 | 3 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiLocalObjectReference | `io.k8s.api.core.v1.LocalObjectReference` | 1 | 1 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiNodeAffinity | `io.k8s.api.core.v1.NodeAffinity` | 13 | 0 | 0 | 13 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiNodeSelector | `io.k8s.api.core.v1.NodeSelector` | 6 | 0 | 0 | 6 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiNodeSelectorRequirement | `io.k8s.api.core.v1.NodeSelectorRequirement` | 3 | 3 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiNodeSelectorTerm | `io.k8s.api.core.v1.NodeSelectorTerm` | 6 | 0 | 0 | 6 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiPodAffinity | `io.k8s.api.core.v1.PodAffinity` | 25 | 0 | 0 | 25 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiPodAffinityTerm | `io.k8s.api.core.v1.PodAffinityTerm` | 12 | 4 | 0 | 8 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiPodAntiAffinity | `io.k8s.api.core.v1.PodAntiAffinity` | 25 | 0 | 0 | 25 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiPodSecurityContext | `io.k8s.api.core.v1.PodSecurityContext` | 22 | 8 | 0 | 14 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiPreferredSchedulingTerm | `io.k8s.api.core.v1.PreferredSchedulingTerm` | 7 | 1 | 0 | 6 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiResourceClaim | `io.k8s.api.core.v1.ResourceClaim` | 2 | 2 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiResourceRequirements | `io.k8s.api.core.v1.ResourceRequirements` | 4 | 2 | 0 | 2 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiSELinuxOptions | `io.k8s.api.core.v1.SELinuxOptions` | 4 | 4 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiSeccompProfile | `io.k8s.api.core.v1.SeccompProfile` | 2 | 2 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiSecurityContext | `io.k8s.api.core.v1.SecurityContext` | 21 | 7 | 0 | 14 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiSysctl | `io.k8s.api.core.v1.Sysctl` | 2 | 2 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiToleration | `io.k8s.api.core.v1.Toleration` | 5 | 5 | 0 | 0 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiWeightedPodAffinityTerm | `io.k8s.api.core.v1.WeightedPodAffinityTerm` | 13 | 1 | 0 | 12 | 0 | 0 | ✅ |
| KubernetesCoreV1ApiWindowsSecurityContextOptions | `io.k8s.api.core.v1.WindowsSecurityContextOptions` | 4 | 4 | 0 | 0 | 0 | 0 | ✅ |
| WorkloadPodSecurityContext | `io.k8s.api.core.v1.PodSecurityContext` | 22 | 10 | 0 | 0 | 12 | 0 | ❌ |
| WorkloadToleration | `io.k8s.api.core.v1.Toleration` | 5 | 5 | 0 | 0 | 0 | 0 | ✅ |

<details><summary>ContainerResources — 8 gaps</summary>

- unaccounted upstream setting `io.k8s.api.core.v1.ResourceRequirements: claims.name`
- unaccounted upstream setting `io.k8s.api.core.v1.ResourceRequirements: claims.request`
- unaccounted upstream setting `io.k8s.api.core.v1.ResourceRequirements: limits`
- unaccounted upstream setting `io.k8s.api.core.v1.ResourceRequirements: requests`
- spec field `ContainerResources.limits.cpu` reaches no upstream setting
- spec field `ContainerResources.limits.memory` reaches no upstream setting
- spec field `ContainerResources.requests.cpu` reaches no upstream setting
- spec field `ContainerResources.requests.memory` reaches no upstream setting

</details>

<details><summary>WorkloadPodSecurityContext — 12 gaps</summary>

- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: appArmorProfile.localhostProfile`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: appArmorProfile.type`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: seLinuxChangePolicy`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: seLinuxOptions.level`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: seLinuxOptions.role`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: seLinuxOptions.type`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: seLinuxOptions.user`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: supplementalGroupsPolicy`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: windowsOptions.gmsaCredentialSpec`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: windowsOptions.gmsaCredentialSpecName`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: windowsOptions.hostProcess`
- unaccounted upstream setting `io.k8s.api.core.v1.PodSecurityContext: windowsOptions.runAsUserName`

</details>

## Open gaps

Each kind not yet at total accounting, with what is still open.

<details><summary>KubernetesAirflow — 11146 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.operator`
- unaccounted upstream setting `values:airflow: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.values`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchLabels`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.matchLabelKeys`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.mismatchLabelKeys`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchLabels`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaces`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.topologyKey`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.labelSelector.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.labelSelector.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.labelSelector.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.labelSelector.matchLabels`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.matchLabelKeys`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.mismatchLabelKeys`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.namespaceSelector.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.namespaceSelector.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.namespaceSelector.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.namespaceSelector.matchLabels`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.namespaces`
- unaccounted upstream setting `values:airflow: affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.topologyKey`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchLabels`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.matchLabelKeys`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.mismatchLabelKeys`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchExpressions.key`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchExpressions.operator`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchExpressions.values`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaceSelector.matchLabels`
- unaccounted upstream setting `values:airflow: affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.namespaces`

and 11096 more — run `planton provider-parity --provider kubernetes --kind KubernetesAirflow`

</details>

<details><summary>KubernetesAltinityOperator — 198 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:altinity-clickhouse-operator: additionalResources`
- unaccounted upstream setting `values:altinity-clickhouse-operator: affinity`
- unaccounted upstream setting `values:altinity-clickhouse-operator: commonAnnotations`
- unaccounted upstream setting `values:altinity-clickhouse-operator: commonLabels`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.confdFiles`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.configdFiles.01-clickhouse-01-listen.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.configdFiles.01-clickhouse-02-logger.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.configdFiles.01-clickhouse-03-query_log.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.configdFiles.01-clickhouse-04-part_log.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.configdFiles.01-clickhouse-05-trace_log.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.annotation.exclude`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.annotation.include`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.password`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.port`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.rootCA`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.scheme`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.secret.name`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.secret.namespace`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.timeouts.connect`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.timeouts.query`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.access.username`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.files`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.profiles.clickhouse_operator/format_display_secrets_in_show_and_select`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.quotas`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.settings.display_secrets_in_show_and_select`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.users.{clickhouseOperatorUser}/access_management`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.users.{clickhouseOperatorUser}/named_collection_control`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.users.{clickhouseOperatorUser}/show_named_collections`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.spec.configuration.users.{clickhouseOperatorUser}/show_named_collections_secrets`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.addons.rules.version`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.file.path.common`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.file.path.host`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.file.path.user`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.network.hostRegexpTemplate`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.user.default.networksIP`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.user.default.password`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.user.default.profile`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configuration.user.default.quota`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.files/*.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.files/config.d/*.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.files/config.d/*dict*.xml`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.files/config.d/*no_restart*`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.profiles/default/background_*_pool_size`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.profiles/default/max_*_for_server`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.settings/*`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.settings/access_control_path`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.settings/dictionaries_config`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.settings/display_secrets_in_show_and_select`
- unaccounted upstream setting `values:altinity-clickhouse-operator: configs.files.config.yaml.clickhouse.configurationRestartPolicy.rules.rules.settings/logger`

and 148 more — run `planton provider-parity --provider kubernetes --kind KubernetesAltinityOperator`

</details>

<details><summary>KubernetesArgoWorkflows — 325 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:argo-workflows: apiVersionOverrides.autoscaling`
- unaccounted upstream setting `values:argo-workflows: apiVersionOverrides.cloudgoogle`
- unaccounted upstream setting `values:argo-workflows: apiVersionOverrides.monitoring`
- unaccounted upstream setting `values:argo-workflows: artifactRepository.azure`
- unaccounted upstream setting `values:argo-workflows: artifactRepository.gcs`
- unaccounted upstream setting `values:argo-workflows: artifactRepository.s3`
- unaccounted upstream setting `values:argo-workflows: artifactRepositoryRef`
- unaccounted upstream setting `values:argo-workflows: commonLabels`
- unaccounted upstream setting `values:argo-workflows: controller.affinity`
- unaccounted upstream setting `values:argo-workflows: controller.clusterWorkflowTemplates.enabled`
- unaccounted upstream setting `values:argo-workflows: controller.clusterWorkflowTemplates.serviceAccounts`
- unaccounted upstream setting `values:argo-workflows: controller.columns`
- unaccounted upstream setting `values:argo-workflows: controller.configMap.annotations`
- unaccounted upstream setting `values:argo-workflows: controller.configMap.create`
- unaccounted upstream setting `values:argo-workflows: controller.configMap.name`
- unaccounted upstream setting `values:argo-workflows: controller.cronWorkflowWorkers`
- unaccounted upstream setting `values:argo-workflows: controller.deploymentAnnotations`
- unaccounted upstream setting `values:argo-workflows: controller.envFrom`
- unaccounted upstream setting `values:argo-workflows: controller.extraArgs`
- unaccounted upstream setting `values:argo-workflows: controller.extraContainers`
- unaccounted upstream setting `values:argo-workflows: controller.extraEnv`
- unaccounted upstream setting `values:argo-workflows: controller.extraInitContainers`
- unaccounted upstream setting `values:argo-workflows: controller.failedPodRestart.enabled`
- unaccounted upstream setting `values:argo-workflows: controller.failedPodRestart.maxRestarts`
- unaccounted upstream setting `values:argo-workflows: controller.image.registry`
- unaccounted upstream setting `values:argo-workflows: controller.image.repository`
- unaccounted upstream setting `values:argo-workflows: controller.image.tag`
- unaccounted upstream setting `values:argo-workflows: controller.initialDelay`
- unaccounted upstream setting `values:argo-workflows: controller.instanceID.enabled`
- unaccounted upstream setting `values:argo-workflows: controller.instanceID.explicitID`
- unaccounted upstream setting `values:argo-workflows: controller.instanceID.useReleaseName`
- unaccounted upstream setting `values:argo-workflows: controller.kubeConfig`
- unaccounted upstream setting `values:argo-workflows: controller.links`
- unaccounted upstream setting `values:argo-workflows: controller.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:argo-workflows: controller.livenessProbe.httpGet.path`
- unaccounted upstream setting `values:argo-workflows: controller.livenessProbe.httpGet.port`
- unaccounted upstream setting `values:argo-workflows: controller.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:argo-workflows: controller.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:argo-workflows: controller.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:argo-workflows: controller.loadBalancerClass`
- unaccounted upstream setting `values:argo-workflows: controller.loadBalancerSourceRanges`
- unaccounted upstream setting `values:argo-workflows: controller.logging.format`
- unaccounted upstream setting `values:argo-workflows: controller.logging.globallevel`
- unaccounted upstream setting `values:argo-workflows: controller.logging.level`
- unaccounted upstream setting `values:argo-workflows: controller.metricsConfig.enabled`
- unaccounted upstream setting `values:argo-workflows: controller.metricsConfig.headlessService`
- unaccounted upstream setting `values:argo-workflows: controller.metricsConfig.honorLabels`
- unaccounted upstream setting `values:argo-workflows: controller.metricsConfig.ignoreErrors`
- unaccounted upstream setting `values:argo-workflows: controller.metricsConfig.interval`

and 275 more — run `planton provider-parity --provider kubernetes --kind KubernetesArgoWorkflows`

</details>

<details><summary>KubernetesArgocd — 1155 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:argo-cd: apiVersionOverrides`
- unaccounted upstream setting `values:argo-cd: applicationSet.affinity`
- unaccounted upstream setting `values:argo-cd: applicationSet.allowAnyNamespace`
- unaccounted upstream setting `values:argo-cd: applicationSet.automountServiceAccountToken`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.additionalHosts`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.annotations`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.domain`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.duration`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.enabled`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.issuer.group`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.issuer.kind`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.issuer.name`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.privateKey.algorithm`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.privateKey.encoding`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.privateKey.rotationPolicy`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.privateKey.size`
- unaccounted upstream setting `values:argo-cd: applicationSet.certificate.renewBefore`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerPorts.metrics`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerPorts.probe`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerPorts.webhook`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerSecurityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerSecurityContext.capabilities.drop`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerSecurityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:argo-cd: applicationSet.containerSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:argo-cd: applicationSet.deploymentAnnotations`
- unaccounted upstream setting `values:argo-cd: applicationSet.deploymentLabels`
- unaccounted upstream setting `values:argo-cd: applicationSet.deploymentStrategy`
- unaccounted upstream setting `values:argo-cd: applicationSet.dnsConfig`
- unaccounted upstream setting `values:argo-cd: applicationSet.dnsPolicy`
- unaccounted upstream setting `values:argo-cd: applicationSet.emptyDir.sizeLimit`
- unaccounted upstream setting `values:argo-cd: applicationSet.extraArgs`
- unaccounted upstream setting `values:argo-cd: applicationSet.extraContainers`
- unaccounted upstream setting `values:argo-cd: applicationSet.extraEnv`
- unaccounted upstream setting `values:argo-cd: applicationSet.extraEnvFrom`
- unaccounted upstream setting `values:argo-cd: applicationSet.extraVolumeMounts`
- unaccounted upstream setting `values:argo-cd: applicationSet.extraVolumes`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.annotations`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.enabled`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.hostnames`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.labels`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.parentRefs`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.rules.matches.path.type`
- unaccounted upstream setting `values:argo-cd: applicationSet.httproute.rules.matches.path.value`
- unaccounted upstream setting `values:argo-cd: applicationSet.image.imagePullPolicy`
- unaccounted upstream setting `values:argo-cd: applicationSet.image.repository`
- unaccounted upstream setting `values:argo-cd: applicationSet.image.tag`
- unaccounted upstream setting `values:argo-cd: applicationSet.imagePullSecrets`
- unaccounted upstream setting `values:argo-cd: applicationSet.ingress.annotations`

and 1105 more — run `planton provider-parity --provider kubernetes --kind KubernetesArgocd`

</details>

<details><summary>KubernetesAuthorizationPolicy — 1 gap</summary>

- not measured: security.istio.io/AuthorizationPolicy's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesAuthorizationPolicy` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesCertManager — 245 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:cert-manager: acmesolver.image.digest`
- unaccounted upstream setting `values:cert-manager: acmesolver.image.name`
- unaccounted upstream setting `values:cert-manager: acmesolver.image.pullPolicy`
- unaccounted upstream setting `values:cert-manager: acmesolver.image.registry`
- unaccounted upstream setting `values:cert-manager: acmesolver.image.repository`
- unaccounted upstream setting `values:cert-manager: acmesolver.image.tag`
- unaccounted upstream setting `values:cert-manager: affinity`
- unaccounted upstream setting `values:cert-manager: approveSignerNames`
- unaccounted upstream setting `values:cert-manager: automountServiceAccountToken`
- unaccounted upstream setting `values:cert-manager: cainjector.affinity`
- unaccounted upstream setting `values:cert-manager: cainjector.automountServiceAccountToken`
- unaccounted upstream setting `values:cert-manager: cainjector.config`
- unaccounted upstream setting `values:cert-manager: cainjector.containerSecurityContext`
- unaccounted upstream setting `values:cert-manager: cainjector.deploymentAnnotations`
- unaccounted upstream setting `values:cert-manager: cainjector.enableServiceLinks`
- unaccounted upstream setting `values:cert-manager: cainjector.extraArgs`
- unaccounted upstream setting `values:cert-manager: cainjector.extraEnv`
- unaccounted upstream setting `values:cert-manager: cainjector.featureGates`
- unaccounted upstream setting `values:cert-manager: cainjector.image.digest`
- unaccounted upstream setting `values:cert-manager: cainjector.image.name`
- unaccounted upstream setting `values:cert-manager: cainjector.image.pullPolicy`
- unaccounted upstream setting `values:cert-manager: cainjector.image.registry`
- unaccounted upstream setting `values:cert-manager: cainjector.image.repository`
- unaccounted upstream setting `values:cert-manager: cainjector.image.tag`
- unaccounted upstream setting `values:cert-manager: cainjector.networkPolicy.egress`
- unaccounted upstream setting `values:cert-manager: cainjector.networkPolicy.enabled`
- unaccounted upstream setting `values:cert-manager: cainjector.networkPolicy.ingress`
- unaccounted upstream setting `values:cert-manager: cainjector.nodeSelector`
- unaccounted upstream setting `values:cert-manager: cainjector.podAnnotations`
- unaccounted upstream setting `values:cert-manager: cainjector.podDisruptionBudget.enabled`
- unaccounted upstream setting `values:cert-manager: cainjector.podDisruptionBudget.maxUnavailable`
- unaccounted upstream setting `values:cert-manager: cainjector.podDisruptionBudget.minAvailable`
- unaccounted upstream setting `values:cert-manager: cainjector.podDisruptionBudget.unhealthyPodEvictionPolicy`
- unaccounted upstream setting `values:cert-manager: cainjector.podLabels`
- unaccounted upstream setting `values:cert-manager: cainjector.replicaCount`
- unaccounted upstream setting `values:cert-manager: cainjector.securityContext`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceAccount.annotations`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceAccount.automountServiceAccountToken`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceAccount.create`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceAccount.labels`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceAccount.name`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceAnnotations`
- unaccounted upstream setting `values:cert-manager: cainjector.serviceLabels`
- unaccounted upstream setting `values:cert-manager: cainjector.strategy`
- unaccounted upstream setting `values:cert-manager: cainjector.tolerations`
- unaccounted upstream setting `values:cert-manager: cainjector.topologySpreadConstraints`
- unaccounted upstream setting `values:cert-manager: cainjector.volumeMounts`
- unaccounted upstream setting `values:cert-manager: cainjector.volumes`
- unaccounted upstream setting `values:cert-manager: config`

and 195 more — run `planton provider-parity --provider kubernetes --kind KubernetesCertManager`

</details>

<details><summary>KubernetesCilium — 1165 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:cilium: MTU`
- unaccounted upstream setting `values:cilium: affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution`
- unaccounted upstream setting `values:cilium: agent`
- unaccounted upstream setting `values:cilium: agentNotReadyTaintKey`
- unaccounted upstream setting `values:cilium: aksbyocni.enabled`
- unaccounted upstream setting `values:cilium: alibabacloud.enabled`
- unaccounted upstream setting `values:cilium: alibabacloud.nodeSpec.securityGroupTags`
- unaccounted upstream setting `values:cilium: alibabacloud.nodeSpec.securityGroups`
- unaccounted upstream setting `values:cilium: alibabacloud.nodeSpec.vSwitchTags`
- unaccounted upstream setting `values:cilium: alibabacloud.nodeSpec.vSwitches`
- unaccounted upstream setting `values:cilium: annotateK8sNode`
- unaccounted upstream setting `values:cilium: annotations`
- unaccounted upstream setting `values:cilium: apiRateLimit`
- unaccounted upstream setting `values:cilium: authentication.enabled`
- unaccounted upstream setting `values:cilium: authentication.gcInterval`
- unaccounted upstream setting `values:cilium: authentication.mutual.connectTimeout`
- unaccounted upstream setting `values:cilium: authentication.mutual.port`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.adminSocketPath`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.agentSocketPath`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.annotations`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.connectionTimeout`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.enabled`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.affinity`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.annotations`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.image.digest`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.image.override`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.image.pullPolicy`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.image.repository`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.image.tag`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.image.useDigest`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.labels`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.nodeSelector`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.podSecurityContext`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.priorityClassName`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.resources`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.securityContext`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.serviceAccount.create`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.serviceAccount.name`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.skipKubeletVerification`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.agent.tolerations`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.enabled`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.existingNamespace`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.initImage.digest`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.initImage.override`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.initImage.pullPolicy`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.initImage.repository`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.initImage.tag`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.initImage.useDigest`
- unaccounted upstream setting `values:cilium: authentication.mutual.spire.install.namespace`

and 1115 more — run `planton provider-parity --provider kubernetes --kind KubernetesCilium`

</details>

<details><summary>KubernetesCloudNativePgOperator — 73 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:cloudnative-pg: additionalArgs`
- unaccounted upstream setting `values:cloudnative-pg: additionalEnv`
- unaccounted upstream setting `values:cloudnative-pg: affinity`
- unaccounted upstream setting `values:cloudnative-pg: commonAnnotations`
- unaccounted upstream setting `values:cloudnative-pg: config.clusterWide`
- unaccounted upstream setting `values:cloudnative-pg: config.create`
- unaccounted upstream setting `values:cloudnative-pg: config.data`
- unaccounted upstream setting `values:cloudnative-pg: config.maxConcurrentReconciles`
- unaccounted upstream setting `values:cloudnative-pg: config.name`
- unaccounted upstream setting `values:cloudnative-pg: config.secret`
- unaccounted upstream setting `values:cloudnative-pg: containerSecurityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:cloudnative-pg: containerSecurityContext.capabilities.drop`
- unaccounted upstream setting `values:cloudnative-pg: containerSecurityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:cloudnative-pg: containerSecurityContext.runAsGroup`
- unaccounted upstream setting `values:cloudnative-pg: containerSecurityContext.runAsUser`
- unaccounted upstream setting `values:cloudnative-pg: containerSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:cloudnative-pg: crds.create`
- unaccounted upstream setting `values:cloudnative-pg: dnsPolicy`
- unaccounted upstream setting `values:cloudnative-pg: fullnameOverride`
- unaccounted upstream setting `values:cloudnative-pg: global`
- unaccounted upstream setting `values:cloudnative-pg: hostNetwork`
- unaccounted upstream setting `values:cloudnative-pg: image.pullPolicy`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.annotations`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.configMapName`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.create`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.labels`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.namespace`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.sidecarLabel`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.grafanaDashboard.sidecarLabelValue`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.podMonitorAdditionalLabels`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.podMonitorMetricRelabelings`
- unaccounted upstream setting `values:cloudnative-pg: monitoring.podMonitorRelabelings`
- unaccounted upstream setting `values:cloudnative-pg: monitoringQueriesConfigMap.name`
- unaccounted upstream setting `values:cloudnative-pg: monitoringQueriesConfigMap.queries`
- unaccounted upstream setting `values:cloudnative-pg: nameOverride`
- unaccounted upstream setting `values:cloudnative-pg: namespaceOverride`
- unaccounted upstream setting `values:cloudnative-pg: podAnnotations`
- unaccounted upstream setting `values:cloudnative-pg: podLabels`
- unaccounted upstream setting `values:cloudnative-pg: podSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:cloudnative-pg: podSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:cloudnative-pg: rbac.aggregateClusterRoles`
- unaccounted upstream setting `values:cloudnative-pg: rbac.create`
- unaccounted upstream setting `values:cloudnative-pg: replicaCount`
- unaccounted upstream setting `values:cloudnative-pg: service.ipFamilies`
- unaccounted upstream setting `values:cloudnative-pg: service.ipFamilyPolicy`
- unaccounted upstream setting `values:cloudnative-pg: service.name`
- unaccounted upstream setting `values:cloudnative-pg: service.port`
- unaccounted upstream setting `values:cloudnative-pg: service.type`
- unaccounted upstream setting `values:cloudnative-pg: serviceAccount.create`

and 23 more — run `planton provider-parity --provider kubernetes --kind KubernetesCloudNativePgOperator`

</details>

<details><summary>KubernetesClusterAutoscaler — 183 gaps</summary>

- unaccounted upstream setting `values:cluster-autoscaler: additionalLabels`
- unaccounted upstream setting `values:cluster-autoscaler: affinity`
- unaccounted upstream setting `values:cluster-autoscaler: autoDiscovery.clusterName`
- unaccounted upstream setting `values:cluster-autoscaler: autoDiscovery.labels`
- unaccounted upstream setting `values:cluster-autoscaler: autoDiscovery.namespace`
- unaccounted upstream setting `values:cluster-autoscaler: autoDiscovery.roles`
- unaccounted upstream setting `values:cluster-autoscaler: autoDiscovery.tags`
- unaccounted upstream setting `values:cluster-autoscaler: autoscalingGroups`
- unaccounted upstream setting `values:cluster-autoscaler: autoscalingGroupsnamePrefix`
- unaccounted upstream setting `values:cluster-autoscaler: awsAccessKeyID`
- unaccounted upstream setting `values:cluster-autoscaler: awsRegion`
- unaccounted upstream setting `values:cluster-autoscaler: awsSecretAccessKey`
- unaccounted upstream setting `values:cluster-autoscaler: azureClientID`
- unaccounted upstream setting `values:cluster-autoscaler: azureClientSecret`
- unaccounted upstream setting `values:cluster-autoscaler: azureEnableForceDelete`
- unaccounted upstream setting `values:cluster-autoscaler: azureEnableVMSSEtag`
- unaccounted upstream setting `values:cluster-autoscaler: azureResourceGroup`
- unaccounted upstream setting `values:cluster-autoscaler: azureSubscriptionID`
- unaccounted upstream setting `values:cluster-autoscaler: azureTenantID`
- unaccounted upstream setting `values:cluster-autoscaler: azureUseManagedIdentityExtension`
- unaccounted upstream setting `values:cluster-autoscaler: azureUseWorkloadIdentityExtension`
- unaccounted upstream setting `values:cluster-autoscaler: azureUserAssignedIdentityID`
- unaccounted upstream setting `values:cluster-autoscaler: azureVMType`
- unaccounted upstream setting `values:cluster-autoscaler: civoApiKey`
- unaccounted upstream setting `values:cluster-autoscaler: civoApiUrl`
- unaccounted upstream setting `values:cluster-autoscaler: civoClusterID`
- unaccounted upstream setting `values:cluster-autoscaler: civoRegion`
- unaccounted upstream setting `values:cluster-autoscaler: cloudConfigPath`
- unaccounted upstream setting `values:cluster-autoscaler: cloudProvider`
- unaccounted upstream setting `values:cluster-autoscaler: clusterAPICloudConfigPath`
- unaccounted upstream setting `values:cluster-autoscaler: clusterAPIConfigMapsNamespace`
- unaccounted upstream setting `values:cluster-autoscaler: clusterAPIKubeconfigSecret`
- unaccounted upstream setting `values:cluster-autoscaler: clusterAPIMode`
- unaccounted upstream setting `values:cluster-autoscaler: clusterAPIWorkloadKubeconfigPath`
- unaccounted upstream setting `values:cluster-autoscaler: containerSecurityContext`
- unaccounted upstream setting `values:cluster-autoscaler: customArgs`
- unaccounted upstream setting `values:cluster-autoscaler: deployment.annotations`
- unaccounted upstream setting `values:cluster-autoscaler: deployment.selector`
- unaccounted upstream setting `values:cluster-autoscaler: dnsConfig`
- unaccounted upstream setting `values:cluster-autoscaler: dnsPolicy`
- unaccounted upstream setting `values:cluster-autoscaler: envFromConfigMap`
- unaccounted upstream setting `values:cluster-autoscaler: envFromSecret`
- unaccounted upstream setting `values:cluster-autoscaler: expanderPriorities`
- unaccounted upstream setting `values:cluster-autoscaler: extraArgs.logtostderr`
- unaccounted upstream setting `values:cluster-autoscaler: extraArgs.stderrthreshold`
- unaccounted upstream setting `values:cluster-autoscaler: extraArgs.v`
- unaccounted upstream setting `values:cluster-autoscaler: extraEnv`
- unaccounted upstream setting `values:cluster-autoscaler: extraEnvConfigMaps`
- unaccounted upstream setting `values:cluster-autoscaler: extraEnvSecrets`
- unaccounted upstream setting `values:cluster-autoscaler: extraObjects`

and 133 more — run `planton provider-parity --provider kubernetes --kind KubernetesClusterAutoscaler`

</details>

<details><summary>KubernetesCnpgBarmanCloudPlugin — 49 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:plugin-barman-cloud: additionalArgs`
- unaccounted upstream setting `values:plugin-barman-cloud: additionalEnv`
- unaccounted upstream setting `values:plugin-barman-cloud: affinity`
- unaccounted upstream setting `values:plugin-barman-cloud: certificate.createClientCertificate`
- unaccounted upstream setting `values:plugin-barman-cloud: certificate.createIssuer`
- unaccounted upstream setting `values:plugin-barman-cloud: certificate.createServerCertificate`
- unaccounted upstream setting `values:plugin-barman-cloud: certificate.duration`
- unaccounted upstream setting `values:plugin-barman-cloud: certificate.issuerName`
- unaccounted upstream setting `values:plugin-barman-cloud: certificate.renewBefore`
- unaccounted upstream setting `values:plugin-barman-cloud: commonAnnotations`
- unaccounted upstream setting `values:plugin-barman-cloud: containerSecurityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:plugin-barman-cloud: containerSecurityContext.capabilities.drop`
- unaccounted upstream setting `values:plugin-barman-cloud: containerSecurityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:plugin-barman-cloud: containerSecurityContext.runAsGroup`
- unaccounted upstream setting `values:plugin-barman-cloud: containerSecurityContext.runAsUser`
- unaccounted upstream setting `values:plugin-barman-cloud: containerSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:plugin-barman-cloud: crds.create`
- unaccounted upstream setting `values:plugin-barman-cloud: dnsPolicy`
- unaccounted upstream setting `values:plugin-barman-cloud: fullnameOverride`
- unaccounted upstream setting `values:plugin-barman-cloud: global`
- unaccounted upstream setting `values:plugin-barman-cloud: hostNetwork`
- unaccounted upstream setting `values:plugin-barman-cloud: image.pullPolicy`
- unaccounted upstream setting `values:plugin-barman-cloud: image.registry`
- unaccounted upstream setting `values:plugin-barman-cloud: logLevel`
- unaccounted upstream setting `values:plugin-barman-cloud: nameOverride`
- unaccounted upstream setting `values:plugin-barman-cloud: namespaceOverride`
- unaccounted upstream setting `values:plugin-barman-cloud: podAnnotations`
- unaccounted upstream setting `values:plugin-barman-cloud: podLabels`
- unaccounted upstream setting `values:plugin-barman-cloud: podSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:plugin-barman-cloud: podSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:plugin-barman-cloud: rbac.cnpgGroup`
- unaccounted upstream setting `values:plugin-barman-cloud: rbac.create`
- unaccounted upstream setting `values:plugin-barman-cloud: replicaCount`
- unaccounted upstream setting `values:plugin-barman-cloud: service.ipFamilies`
- unaccounted upstream setting `values:plugin-barman-cloud: service.ipFamilyPolicy`
- unaccounted upstream setting `values:plugin-barman-cloud: service.name`
- unaccounted upstream setting `values:plugin-barman-cloud: service.port`
- unaccounted upstream setting `values:plugin-barman-cloud: serviceAccount.create`
- unaccounted upstream setting `values:plugin-barman-cloud: serviceAccount.name`
- unaccounted upstream setting `values:plugin-barman-cloud: sidecarImage.registry`
- unaccounted upstream setting `values:plugin-barman-cloud: topologySpreadConstraints`
- unaccounted upstream setting `values:plugin-barman-cloud: updateStrategy`
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.crds.install` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.replicas` reaches no upstream setting

</details>

<details><summary>KubernetesCronJob — 1538 gaps</summary>

- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.annotations`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.creationTimestamp`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.deletionTimestamp`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.finalizers`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.generateName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.generation`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.labels`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.manager`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.operation`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.subresource`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.time`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.name`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.namespace`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.name`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.resourceVersion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.selfLink`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.uid`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.backoffLimit`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.backoffLimitPerIndex`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.completionMode`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.completions`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.managedBy`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.manualSelector`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.maxFailedIndexes`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.parallelism`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.action`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onExitCodes.containerName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onExitCodes.operator`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onExitCodes.values`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onPodConditions.status`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onPodConditions.type`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podReplacementPolicy`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.disruptionMode.all`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.disruptionMode.single`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.resourceClaims.name`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.resourceClaims.resourceClaimName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.resourceClaims.resourceClaimTemplateName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.schedulingConstraints.topology.key`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.schedulingPolicy.basic`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.schedulingPolicy.gang.minCount`

and 1488 more — run `planton provider-parity --provider kubernetes --kind KubernetesCronJob`

</details>

<details><summary>KubernetesDaemonSet — 1471 gaps</summary>

- unaccounted upstream setting `api:apps/v1/DaemonSet: selector.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/DaemonSet: selector.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/DaemonSet: selector.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/DaemonSet: selector.matchLabels`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.annotations`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.finalizers`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.generateName`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.generation`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.labels`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.managedFields.time`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.name`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.namespace`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.resourceVersion`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.selfLink`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.metadata.uid`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.values`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.labelSelector.matchLabels`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.matchLabelKeys`
- unaccounted upstream setting `api:apps/v1/DaemonSet: template.spec.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.podAffinityTerm.mismatchLabelKeys`

and 1421 more — run `planton provider-parity --provider kubernetes --kind KubernetesDaemonSet`

</details>

<details><summary>KubernetesDeployment — 1491 gaps</summary>

- unaccounted upstream setting `api:apps/v1/Deployment: minReadySeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: paused`
- unaccounted upstream setting `api:apps/v1/Deployment: progressDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: replicas`
- unaccounted upstream setting `api:apps/v1/Deployment: revisionHistoryLimit`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchLabels`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.rollingUpdate.maxSurge`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.rollingUpdate.maxUnavailable`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.type`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.annotations`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.finalizers`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.generateName`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.generation`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.labels`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.time`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.name`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.namespace`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.resourceVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.selfLink`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.uid`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`

and 1441 more — run `planton provider-parity --provider kubernetes --kind KubernetesDeployment`

</details>

<details><summary>KubernetesDestinationRule — 1 gap</summary>

- not measured: networking.istio.io/DestinationRule's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesDestinationRule` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesEnvoyFilter — 1 gap</summary>

- not measured: networking.istio.io/EnvoyFilter's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesEnvoyFilter` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesExternalDns — 167 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:external-dns: affinity`
- unaccounted upstream setting `values:external-dns: annotationPrefix`
- unaccounted upstream setting `values:external-dns: automountServiceAccountToken`
- unaccounted upstream setting `values:external-dns: commonLabels`
- unaccounted upstream setting `values:external-dns: deploymentAnnotations`
- unaccounted upstream setting `values:external-dns: deploymentStrategy.type`
- unaccounted upstream setting `values:external-dns: dnsConfig`
- unaccounted upstream setting `values:external-dns: dnsPolicy`
- unaccounted upstream setting `values:external-dns: enableGatewayListenerSets`
- unaccounted upstream setting `values:external-dns: enabled`
- unaccounted upstream setting `values:external-dns: env`
- unaccounted upstream setting `values:external-dns: extraArgs`
- unaccounted upstream setting `values:external-dns: extraContainers`
- unaccounted upstream setting `values:external-dns: extraVolumeMounts`
- unaccounted upstream setting `values:external-dns: extraVolumes`
- unaccounted upstream setting `values:external-dns: fullnameOverride`
- unaccounted upstream setting `values:external-dns: gatewayNamespace`
- unaccounted upstream setting `values:external-dns: global.imagePullSecrets`
- unaccounted upstream setting `values:external-dns: image.pullPolicy`
- unaccounted upstream setting `values:external-dns: image.repository`
- unaccounted upstream setting `values:external-dns: image.tag`
- unaccounted upstream setting `values:external-dns: imagePullSecrets`
- unaccounted upstream setting `values:external-dns: initContainers`
- unaccounted upstream setting `values:external-dns: livenessProbe.failureThreshold`
- unaccounted upstream setting `values:external-dns: livenessProbe.httpGet.path`
- unaccounted upstream setting `values:external-dns: livenessProbe.httpGet.port`
- unaccounted upstream setting `values:external-dns: livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:external-dns: livenessProbe.periodSeconds`
- unaccounted upstream setting `values:external-dns: livenessProbe.successThreshold`
- unaccounted upstream setting `values:external-dns: livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:external-dns: nameOverride`
- unaccounted upstream setting `values:external-dns: namespaceOverride`
- unaccounted upstream setting `values:external-dns: podAnnotations`
- unaccounted upstream setting `values:external-dns: podLabels`
- unaccounted upstream setting `values:external-dns: podSecurityContext.fsGroup`
- unaccounted upstream setting `values:external-dns: podSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:external-dns: podSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:external-dns: provider.name`
- unaccounted upstream setting `values:external-dns: provider.webhook.args`
- unaccounted upstream setting `values:external-dns: provider.webhook.env`
- unaccounted upstream setting `values:external-dns: provider.webhook.extraVolumeMounts`
- unaccounted upstream setting `values:external-dns: provider.webhook.image.pullPolicy`
- unaccounted upstream setting `values:external-dns: provider.webhook.image.repository`
- unaccounted upstream setting `values:external-dns: provider.webhook.image.tag`
- unaccounted upstream setting `values:external-dns: provider.webhook.limits.cpu`
- unaccounted upstream setting `values:external-dns: provider.webhook.limits.memory`
- unaccounted upstream setting `values:external-dns: provider.webhook.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:external-dns: provider.webhook.livenessProbe.httpGet.path`
- unaccounted upstream setting `values:external-dns: provider.webhook.livenessProbe.httpGet.port`

and 117 more — run `planton provider-parity --provider kubernetes --kind KubernetesExternalDns`

</details>

<details><summary>KubernetesExternalSecretsOperator — 343 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:external-secrets: affinity`
- unaccounted upstream setting `values:external-secrets: bitwarden-sdk-server.enabled`
- unaccounted upstream setting `values:external-secrets: bitwarden-sdk-server.namespaceOverride`
- unaccounted upstream setting `values:external-secrets: certController.affinity`
- unaccounted upstream setting `values:external-secrets: certController.create`
- unaccounted upstream setting `values:external-secrets: certController.deploymentAnnotations`
- unaccounted upstream setting `values:external-secrets: certController.extraArgs`
- unaccounted upstream setting `values:external-secrets: certController.extraEnv`
- unaccounted upstream setting `values:external-secrets: certController.extraInitContainers`
- unaccounted upstream setting `values:external-secrets: certController.extraVolumeMounts`
- unaccounted upstream setting `values:external-secrets: certController.extraVolumes`
- unaccounted upstream setting `values:external-secrets: certController.hostAliases`
- unaccounted upstream setting `values:external-secrets: certController.hostNetwork`
- unaccounted upstream setting `values:external-secrets: certController.hostUsers`
- unaccounted upstream setting `values:external-secrets: certController.image.flavour`
- unaccounted upstream setting `values:external-secrets: certController.image.pullPolicy`
- unaccounted upstream setting `values:external-secrets: certController.image.repository`
- unaccounted upstream setting `values:external-secrets: certController.image.tag`
- unaccounted upstream setting `values:external-secrets: certController.imagePullSecrets`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.enabled`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.port`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.successThreshold`
- unaccounted upstream setting `values:external-secrets: certController.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:external-secrets: certController.log.level`
- unaccounted upstream setting `values:external-secrets: certController.log.timeEncoding`
- unaccounted upstream setting `values:external-secrets: certController.metrics.listen.auth.enabled`
- unaccounted upstream setting `values:external-secrets: certController.metrics.listen.port`
- unaccounted upstream setting `values:external-secrets: certController.metrics.listen.secure.certDir`
- unaccounted upstream setting `values:external-secrets: certController.metrics.listen.secure.certFile`
- unaccounted upstream setting `values:external-secrets: certController.metrics.listen.secure.enabled`
- unaccounted upstream setting `values:external-secrets: certController.metrics.listen.secure.keyFile`
- unaccounted upstream setting `values:external-secrets: certController.metrics.service.annotations`
- unaccounted upstream setting `values:external-secrets: certController.metrics.service.enabled`
- unaccounted upstream setting `values:external-secrets: certController.metrics.service.port`
- unaccounted upstream setting `values:external-secrets: certController.networkPolicy.egress`
- unaccounted upstream setting `values:external-secrets: certController.networkPolicy.enabled`
- unaccounted upstream setting `values:external-secrets: certController.networkPolicy.ingress.ports.port`
- unaccounted upstream setting `values:external-secrets: certController.networkPolicy.ingress.ports.protocol`
- unaccounted upstream setting `values:external-secrets: certController.nodeSelector`
- unaccounted upstream setting `values:external-secrets: certController.podAnnotations`
- unaccounted upstream setting `values:external-secrets: certController.podDisruptionBudget.enabled`
- unaccounted upstream setting `values:external-secrets: certController.podDisruptionBudget.minAvailable`
- unaccounted upstream setting `values:external-secrets: certController.podDisruptionBudget.nameOverride`
- unaccounted upstream setting `values:external-secrets: certController.podLabels`
- unaccounted upstream setting `values:external-secrets: certController.podSecurityContext.enabled`
- unaccounted upstream setting `values:external-secrets: certController.priorityClassName`

and 293 more — run `planton provider-parity --provider kubernetes --kind KubernetesExternalSecretsOperator`

</details>

<details><summary>KubernetesFlagd — 1028 gaps</summary>

- unaccounted upstream setting `api:apps/v1/Deployment: minReadySeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: paused`
- unaccounted upstream setting `api:apps/v1/Deployment: progressDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: revisionHistoryLimit`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchLabels`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.rollingUpdate.maxSurge`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.rollingUpdate.maxUnavailable`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.type`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.annotations`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.finalizers`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.generateName`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.generation`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.labels`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.time`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.name`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.namespace`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.resourceVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.selfLink`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.uid`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.operator`

and 978 more — run `planton provider-parity --provider kubernetes --kind KubernetesFlagd`

</details>

<details><summary>KubernetesFlinkOperator — 94 gaps</summary>

- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.append`
- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.create`
- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.flink-conf.yaml`
- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.log4j-console.properties`
- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.log4j-operator.properties`
- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.logback-console.xml`
- unaccounted upstream setting `values:flink-kubernetes-operator: defaultConfiguration.logback-operator.xml`
- unaccounted upstream setting `values:flink-kubernetes-operator: fullnameOverride`
- unaccounted upstream setting `values:flink-kubernetes-operator: image.digest`
- unaccounted upstream setting `values:flink-kubernetes-operator: image.pullPolicy`
- unaccounted upstream setting `values:flink-kubernetes-operator: image.repository`
- unaccounted upstream setting `values:flink-kubernetes-operator: image.tag`
- unaccounted upstream setting `values:flink-kubernetes-operator: jobServiceAccount.annotations.helm.sh/resource-policy`
- unaccounted upstream setting `values:flink-kubernetes-operator: jobServiceAccount.create`
- unaccounted upstream setting `values:flink-kubernetes-operator: jobServiceAccount.name`
- unaccounted upstream setting `values:flink-kubernetes-operator: jvmArgs.operator`
- unaccounted upstream setting `values:flink-kubernetes-operator: jvmArgs.webhook`
- unaccounted upstream setting `values:flink-kubernetes-operator: logging.framework`
- unaccounted upstream setting `values:flink-kubernetes-operator: metrics.port`
- unaccounted upstream setting `values:flink-kubernetes-operator: nameOverride`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorHealth.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorHealth.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorHealth.port`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorHealth.startupProbe.failureThreshold`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorHealth.startupProbe.periodSeconds`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.affinity`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.annotations`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.dnsConfig`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.dnsPolicy`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.env`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.envFrom`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.initContainers`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.labels`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.nodeSelector`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.priorityClassName`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.resources`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.sidecarContainers`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.tolerations`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.topologySpreadConstraints`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.webhook.container.env`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorPod.webhook.resources`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorSecurityContext`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorServiceAccount.annotations`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorServiceAccount.create`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorServiceAccount.name`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorVolumeMounts.create`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorVolumeMounts.data.mountPath`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorVolumeMounts.data.name`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorVolumes.create`
- unaccounted upstream setting `values:flink-kubernetes-operator: operatorVolumes.data.hostPath.path`

and 44 more — run `planton provider-parity --provider kubernetes --kind KubernetesFlinkOperator`

</details>

<details><summary>KubernetesGatekeeper — 292 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:gatekeeper: admissionEventsInvolvedNamespace`
- unaccounted upstream setting `values:gatekeeper: audit.affinity`
- unaccounted upstream setting `values:gatekeeper: audit.containerName`
- unaccounted upstream setting `values:gatekeeper: audit.disableAuditOperation`
- unaccounted upstream setting `values:gatekeeper: audit.disableAuditSidecar`
- unaccounted upstream setting `values:gatekeeper: audit.disableCertRotation`
- unaccounted upstream setting `values:gatekeeper: audit.disableGenerateOperation`
- unaccounted upstream setting `values:gatekeeper: audit.disableStatusOperation`
- unaccounted upstream setting `values:gatekeeper: audit.dnsPolicy`
- unaccounted upstream setting `values:gatekeeper: audit.exportConnection.maxAuditResults`
- unaccounted upstream setting `values:gatekeeper: audit.exportConnection.path`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.image`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.imagePullPolicy`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.name`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.capabilities.drop`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.runAsGroup`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.runAsNonRoot`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.runAsUser`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.securityContext.seccompProfile.type`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.volumeMounts.mountPath`
- unaccounted upstream setting `values:gatekeeper: audit.exportSidecar.volumeMounts.name`
- unaccounted upstream setting `values:gatekeeper: audit.exportVolume.emptyDir`
- unaccounted upstream setting `values:gatekeeper: audit.exportVolume.name`
- unaccounted upstream setting `values:gatekeeper: audit.exportVolumeMount.path`
- unaccounted upstream setting `values:gatekeeper: audit.extraRules`
- unaccounted upstream setting `values:gatekeeper: audit.healthPort`
- unaccounted upstream setting `values:gatekeeper: audit.hostNetwork`
- unaccounted upstream setting `values:gatekeeper: audit.livenessTimeout`
- unaccounted upstream setting `values:gatekeeper: audit.metricsPort`
- unaccounted upstream setting `values:gatekeeper: audit.nodeSelector.kubernetes.io/os`
- unaccounted upstream setting `values:gatekeeper: audit.podLabels`
- unaccounted upstream setting `values:gatekeeper: audit.podSecurityContext.fsGroup`
- unaccounted upstream setting `values:gatekeeper: audit.podSecurityContext.supplementalGroups`
- unaccounted upstream setting `values:gatekeeper: audit.priorityClassName`
- unaccounted upstream setting `values:gatekeeper: audit.readinessTimeout`
- unaccounted upstream setting `values:gatekeeper: audit.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:gatekeeper: audit.securityContext.capabilities.drop`
- unaccounted upstream setting `values:gatekeeper: audit.securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:gatekeeper: audit.securityContext.runAsGroup`
- unaccounted upstream setting `values:gatekeeper: audit.securityContext.runAsNonRoot`
- unaccounted upstream setting `values:gatekeeper: audit.securityContext.runAsUser`
- unaccounted upstream setting `values:gatekeeper: audit.serviceAccount.automountServiceAccountToken`
- unaccounted upstream setting `values:gatekeeper: audit.serviceAccount.name`
- unaccounted upstream setting `values:gatekeeper: audit.tolerations`
- unaccounted upstream setting `values:gatekeeper: audit.writeToRAMDisk`
- unaccounted upstream setting `values:gatekeeper: auditChunkSize`
- unaccounted upstream setting `values:gatekeeper: auditEventsInvolvedNamespace`

and 242 more — run `planton provider-parity --provider kubernetes --kind KubernetesGatekeeper`

</details>

<details><summary>KubernetesGhaRunnerScaleSet — 37 gaps</summary>

- unaccounted upstream setting `values:gha-runner-scale-set: githubConfigSecret.github_token`
- unaccounted upstream setting `values:gha-runner-scale-set: namespaceOverride`
- unaccounted upstream setting `values:gha-runner-scale-set: scaleSetLabels`
- unaccounted upstream setting `values:gha-runner-scale-set: template.spec.containers.command`
- unaccounted upstream setting `values:gha-runner-scale-set: template.spec.containers.image`
- unaccounted upstream setting `values:gha-runner-scale-set: template.spec.containers.name`
- spec field `spec.auth.existing_secret_name` reaches no upstream setting
- spec field `spec.auth.github_app.app_id` reaches no upstream setting
- spec field `spec.auth.github_app.installation_id` reaches no upstream setting
- spec field `spec.auth.github_app.private_key` reaches no upstream setting
- spec field `spec.auth.pat.token` reaches no upstream setting
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.container_mode.kubernetes_work_volume.size` reaches no upstream setting
- spec field `spec.container_mode.kubernetes_work_volume.storage_class` reaches no upstream setting
- spec field `spec.container_mode.mode` reaches no upstream setting
- spec field `spec.controller_service_account.name` reaches no upstream setting
- spec field `spec.controller_service_account.namespace` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.github_server_tls.config_map_name` reaches no upstream setting
- spec field `spec.github_server_tls.key` reaches no upstream setting
- spec field `spec.github_server_tls.runner_mount_path` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.max_runners` reaches no upstream setting
- spec field `spec.min_runners` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.proxy.http.credential_secret_name` reaches no upstream setting
- spec field `spec.proxy.http.url` reaches no upstream setting
- spec field `spec.proxy.https.credential_secret_name` reaches no upstream setting
- spec field `spec.proxy.https.url` reaches no upstream setting
- spec field `spec.proxy.no_proxy` reaches no upstream setting
- spec field `spec.runner.image` reaches no upstream setting
- spec field `spec.runner.resources.limits.cpu` reaches no upstream setting
- spec field `spec.runner.resources.limits.memory` reaches no upstream setting
- spec field `spec.runner.resources.requests.cpu` reaches no upstream setting
- spec field `spec.runner.resources.requests.memory` reaches no upstream setting
- spec field `spec.runner_group` reaches no upstream setting
- spec field `spec.runner_scale_set_name` reaches no upstream setting

</details>

<details><summary>KubernetesGhaRunnerScaleSetController — 47 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:gha-runner-scale-set-controller: affinity`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: env`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: fullnameOverride`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: image.pullPolicy`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: image.repository`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: labels`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: nameOverride`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: namespaceOverride`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: nodeSelector`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: podAnnotations`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: podLabels`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: podSecurityContext`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: pprof`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: priorityClassName`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: replicaCount`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: securityContext`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: serviceAccount.annotations`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: serviceAccount.create`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: serviceAccount.name`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: tolerations`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: topologySpreadConstraints`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: volumeMounts`
- unaccounted upstream setting `values:gha-runner-scale-set-controller: volumes`
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.flags.exclude_label_propagation_prefixes` reaches no upstream setting
- spec field `spec.flags.health_probe_bind_address` reaches no upstream setting
- spec field `spec.flags.k8s_client_rate_limiter_burst` reaches no upstream setting
- spec field `spec.flags.k8s_client_rate_limiter_qps` reaches no upstream setting
- spec field `spec.flags.priority_class_name` reaches no upstream setting
- spec field `spec.flags.rate_limiter` reaches no upstream setting
- spec field `spec.flags.watch_single_namespace` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.image.pull_secret_name` reaches no upstream setting
- spec field `spec.image.repo` reaches no upstream setting
- spec field `spec.metrics.controller_manager_addr` reaches no upstream setting
- spec field `spec.metrics.listener_addr` reaches no upstream setting
- spec field `spec.metrics.listener_endpoint` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.replicas` reaches no upstream setting
- spec field `spec.scheduling.node_selector` reaches no upstream setting
- spec field `spec.scheduling.tolerations.effect` reaches no upstream setting
- spec field `spec.scheduling.tolerations.key` reaches no upstream setting
- spec field `spec.scheduling.tolerations.operator` reaches no upstream setting
- spec field `spec.scheduling.tolerations.toleration_seconds` reaches no upstream setting
- spec field `spec.scheduling.tolerations.value` reaches no upstream setting

</details>

<details><summary>KubernetesGoFeatureFlag — 366 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- waiting on the shared type WorkloadPodSecurityContext, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:relay-proxy: affinity`
- unaccounted upstream setting `values:relay-proxy: autoscaling.enabled`
- unaccounted upstream setting `values:relay-proxy: autoscaling.maxReplicas`
- unaccounted upstream setting `values:relay-proxy: autoscaling.minReplicas`
- unaccounted upstream setting `values:relay-proxy: autoscaling.targetCPUUtilizationPercentage`
- unaccounted upstream setting `values:relay-proxy: autoscaling.targetMemoryUtilizationPercentage`
- unaccounted upstream setting `values:relay-proxy: env`
- unaccounted upstream setting `values:relay-proxy: extraManifests`
- unaccounted upstream setting `values:relay-proxy: fullnameOverride`
- unaccounted upstream setting `values:relay-proxy: imagePullSecrets`
- unaccounted upstream setting `values:relay-proxy: ingress.annotations`
- unaccounted upstream setting `values:relay-proxy: ingress.className`
- unaccounted upstream setting `values:relay-proxy: ingress.enabled`
- unaccounted upstream setting `values:relay-proxy: ingress.hosts.host`
- unaccounted upstream setting `values:relay-proxy: ingress.hosts.paths.path`
- unaccounted upstream setting `values:relay-proxy: ingress.hosts.paths.pathType`
- unaccounted upstream setting `values:relay-proxy: ingress.tls`
- unaccounted upstream setting `values:relay-proxy: nameOverride`
- unaccounted upstream setting `values:relay-proxy: nodeSelector`
- unaccounted upstream setting `values:relay-proxy: pdb.enable`
- unaccounted upstream setting `values:relay-proxy: relayproxy.config`
- unaccounted upstream setting `values:relay-proxy: replicaCount`
- unaccounted upstream setting `values:relay-proxy: securityContext`
- unaccounted upstream setting `values:relay-proxy: service.port`
- unaccounted upstream setting `values:relay-proxy: service.type`
- unaccounted upstream setting `values:relay-proxy: serviceAccount.create`
- unaccounted upstream setting `values:relay-proxy: serviceAccount.name`
- unaccounted upstream setting `values:relay-proxy: tolerations`
- spec field `spec.authorized_keys.admin` reaches no upstream setting
- spec field `spec.authorized_keys.evaluation` reaches no upstream setting
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.container_security_context.allow_privilege_escalation` reaches no upstream setting
- spec field `spec.container_security_context.capabilities.add` reaches no upstream setting
- spec field `spec.container_security_context.capabilities.drop` reaches no upstream setting
- spec field `spec.container_security_context.privileged` reaches no upstream setting
- spec field `spec.container_security_context.read_only_root_filesystem` reaches no upstream setting
- spec field `spec.container_security_context.run_as_group` reaches no upstream setting
- spec field `spec.container_security_context.run_as_non_root` reaches no upstream setting
- spec field `spec.container_security_context.run_as_user` reaches no upstream setting
- spec field `spec.container_security_context.seccomp_profile.localhost_profile` reaches no upstream setting
- spec field `spec.container_security_context.seccomp_profile.type` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.extra_env` reaches no upstream setting
- spec field `spec.extra_env_from_secret.key` reaches no upstream setting
- spec field `spec.extra_env_from_secret.name` reaches no upstream setting
- spec field `spec.flag_sets.items.api_keys` reaches no upstream setting
- spec field `spec.flag_sets.items.name` reaches no upstream setting
- spec field `spec.flag_sets.items.source.disable_notifier_on_init` reaches no upstream setting

and 316 more — run `planton provider-parity --provider kubernetes --kind KubernetesGoFeatureFlag`

</details>

<details><summary>KubernetesGrafana — 1368 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `api:batch/v1/Job: activeDeadlineSeconds`
- unaccounted upstream setting `api:batch/v1/Job: backoffLimit`
- unaccounted upstream setting `api:batch/v1/Job: backoffLimitPerIndex`
- unaccounted upstream setting `api:batch/v1/Job: completionMode`
- unaccounted upstream setting `api:batch/v1/Job: completions`
- unaccounted upstream setting `api:batch/v1/Job: managedBy`
- unaccounted upstream setting `api:batch/v1/Job: manualSelector`
- unaccounted upstream setting `api:batch/v1/Job: maxFailedIndexes`
- unaccounted upstream setting `api:batch/v1/Job: parallelism`
- unaccounted upstream setting `api:batch/v1/Job: podFailurePolicy.rules.action`
- unaccounted upstream setting `api:batch/v1/Job: podFailurePolicy.rules.onExitCodes.containerName`
- unaccounted upstream setting `api:batch/v1/Job: podFailurePolicy.rules.onExitCodes.operator`
- unaccounted upstream setting `api:batch/v1/Job: podFailurePolicy.rules.onExitCodes.values`
- unaccounted upstream setting `api:batch/v1/Job: podFailurePolicy.rules.onPodConditions.status`
- unaccounted upstream setting `api:batch/v1/Job: podFailurePolicy.rules.onPodConditions.type`
- unaccounted upstream setting `api:batch/v1/Job: podReplacementPolicy`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.disruptionMode.all`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.disruptionMode.single`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.resourceClaims.name`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.resourceClaims.resourceClaimName`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.resourceClaims.resourceClaimTemplateName`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.schedulingConstraints.topology.key`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.schedulingPolicy.basic`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.schedulingPolicy.gang.minCount`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchExpressions.key`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchExpressions.operator`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchExpressions.values`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchLabels`
- unaccounted upstream setting `api:batch/v1/Job: successPolicy.rules.succeededCount`
- unaccounted upstream setting `api:batch/v1/Job: successPolicy.rules.succeededIndexes`
- unaccounted upstream setting `api:batch/v1/Job: suspend`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.annotations`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.finalizers`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.generateName`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.generation`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.labels`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.time`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.name`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.namespace`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.apiVersion`

and 1318 more — run `planton provider-parity --provider kubernetes --kind KubernetesGrafana`

</details>

<details><summary>KubernetesGrpcRoute — 1 gap</summary>

- not measured: gateway.networking.k8s.io/GRPCRoute's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesGrpcRoute` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesHarbor — 590 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:harbor: caSecretName`
- unaccounted upstream setting `values:harbor: cache.enabled`
- unaccounted upstream setting `values:harbor: cache.expireHours`
- unaccounted upstream setting `values:harbor: containerSecurityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:harbor: containerSecurityContext.capabilities.drop`
- unaccounted upstream setting `values:harbor: containerSecurityContext.privileged`
- unaccounted upstream setting `values:harbor: containerSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:harbor: containerSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:harbor: core.affinity`
- unaccounted upstream setting `values:harbor: core.artifactPullAsyncFlushDuration`
- unaccounted upstream setting `values:harbor: core.automountServiceAccountToken`
- unaccounted upstream setting `values:harbor: core.configureUserSettings`
- unaccounted upstream setting `values:harbor: core.existingSecret`
- unaccounted upstream setting `values:harbor: core.existingXsrfSecret`
- unaccounted upstream setting `values:harbor: core.existingXsrfSecretKey`
- unaccounted upstream setting `values:harbor: core.extraEnvVars`
- unaccounted upstream setting `values:harbor: core.gdpr.auditLogsCompliant`
- unaccounted upstream setting `values:harbor: core.gdpr.deleteUser`
- unaccounted upstream setting `values:harbor: core.image.repository`
- unaccounted upstream setting `values:harbor: core.image.tag`
- unaccounted upstream setting `values:harbor: core.initContainers`
- unaccounted upstream setting `values:harbor: core.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:harbor: core.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:harbor: core.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:harbor: core.livenessProbe.successThreshold`
- unaccounted upstream setting `values:harbor: core.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:harbor: core.nodeSelector`
- unaccounted upstream setting `values:harbor: core.podAnnotations`
- unaccounted upstream setting `values:harbor: core.podDisruptionBudget.enabled`
- unaccounted upstream setting `values:harbor: core.podDisruptionBudget.minAvailable`
- unaccounted upstream setting `values:harbor: core.podLabels`
- unaccounted upstream setting `values:harbor: core.priorityClassName`
- unaccounted upstream setting `values:harbor: core.quotaUpdateProvider`
- unaccounted upstream setting `values:harbor: core.readinessProbe.failureThreshold`
- unaccounted upstream setting `values:harbor: core.readinessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:harbor: core.readinessProbe.periodSeconds`
- unaccounted upstream setting `values:harbor: core.readinessProbe.successThreshold`
- unaccounted upstream setting `values:harbor: core.readinessProbe.timeoutSeconds`
- unaccounted upstream setting `values:harbor: core.revisionHistoryLimit`
- unaccounted upstream setting `values:harbor: core.secret`
- unaccounted upstream setting `values:harbor: core.secretName`
- unaccounted upstream setting `values:harbor: core.serviceAccountName`
- unaccounted upstream setting `values:harbor: core.serviceAnnotations`
- unaccounted upstream setting `values:harbor: core.startupProbe.enabled`
- unaccounted upstream setting `values:harbor: core.startupProbe.failureThreshold`
- unaccounted upstream setting `values:harbor: core.startupProbe.initialDelaySeconds`
- unaccounted upstream setting `values:harbor: core.startupProbe.periodSeconds`
- unaccounted upstream setting `values:harbor: core.startupProbe.successThreshold`
- unaccounted upstream setting `values:harbor: core.startupProbe.timeoutSeconds`

and 540 more — run `planton provider-parity --provider kubernetes --kind KubernetesHarbor`

</details>

<details><summary>KubernetesHttpRoute — 1 gap</summary>

- not measured: gateway.networking.k8s.io/HTTPRoute's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesHttpRoute` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesIngressNginx — 399 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:ingress-nginx: commonLabels`
- unaccounted upstream setting `values:ingress-nginx: controller.addHeaders`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.annotations`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.certManager.admissionCert.duration`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.certManager.admissionCert.revisionHistoryLimit`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.certManager.enabled`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.certManager.rootCert.duration`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.certManager.rootCert.revisionHistoryLimit`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.certificate`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.activeDeadlineSeconds`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.name`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.resources`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.capabilities.drop`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.runAsGroup`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.runAsNonRoot`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.runAsUser`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.securityContext.seccompProfile.type`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.volumeMounts`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.createSecretJob.volumes`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.enabled`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.extraEnvs`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.failurePolicy`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.key`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.labels`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.name`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.namespaceSelector`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.objectSelector`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.enabled`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.image.digest`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.image.image`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.image.pullPolicy`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.image.tag`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.labels`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.networkPolicy.enabled`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.nodeSelector.kubernetes.io/os`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.podAnnotations`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.priorityClassName`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.rbac.create`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.runtimeClassName`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.securityContext`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.serviceAccount.automountServiceAccountToken`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.serviceAccount.create`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.serviceAccount.name`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patch.tolerations`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patchWebhookJob.activeDeadlineSeconds`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patchWebhookJob.name`
- unaccounted upstream setting `values:ingress-nginx: controller.admissionWebhooks.patchWebhookJob.resources`

and 349 more — run `planton provider-parity --provider kubernetes --kind KubernetesIngressNginx`

</details>

<details><summary>KubernetesIstio — 318 gaps</summary>

- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.base.enableCRDTemplates`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.base.enableIstioConfigCRDs`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.base.excludedCRDs`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.base.validationCABundle`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.base.validationURL`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.defaultRevision`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.experimental.stableValidationPolicy`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.global.enableReaderRBAC`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.global.imagePullSecrets`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.global.istioNamespace`
- unaccounted upstream setting `values:base: _internal_defaults_do_not_set.global.resourceScope`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.affinity`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.configDir`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.dnsCapture`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enableAmbientDetectionRetry`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enabled`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enablementSelectors.namespaceSelector.matchLabels.istio.io/dataplane-mode`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enablementSelectors.podSelector.matchExpressions.key`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enablementSelectors.podSelector.matchExpressions.operator`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enablementSelectors.podSelector.matchExpressions.values`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.enablementSelectors.podSelector.matchLabels.istio.io/dataplane-mode`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.ipv6`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.reconcileIptablesOnStartup`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ambient.shareHostNetworkNamespace`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.chained`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.cniBinDir`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.cniConfDir`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.cniConfFileName`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.cniNetnsDir`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.daemonSetLabels`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.env`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.excludeNamespaces`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.defaultResources.requests.cpu`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.defaultResources.requests.memory`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.hub`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.imagePullPolicy`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.imagePullSecrets`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.logAsJson`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.logging.level`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.nativeNftables`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.networkPolicy.enabled`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.resourceScope`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.tag`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.global.variant`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.hub`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.image`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.istioOwnedCNIConfig`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.istioOwnedCNIConfigFileName`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.logging.level`
- unaccounted upstream setting `values:cni: _internal_defaults_do_not_set.ownerName`

and 268 more — run `planton provider-parity --provider kubernetes --kind KubernetesIstio`

</details>

<details><summary>KubernetesJenkins — 337 gaps</summary>

- unaccounted upstream setting `values:jenkins: additionalAgents`
- unaccounted upstream setting `values:jenkins: additionalClouds`
- unaccounted upstream setting `values:jenkins: agent.TTYEnabled`
- unaccounted upstream setting `values:jenkins: agent.additionalContainers`
- unaccounted upstream setting `values:jenkins: agent.alwaysPullImage`
- unaccounted upstream setting `values:jenkins: agent.annotations`
- unaccounted upstream setting `values:jenkins: agent.args`
- unaccounted upstream setting `values:jenkins: agent.command`
- unaccounted upstream setting `values:jenkins: agent.componentName`
- unaccounted upstream setting `values:jenkins: agent.connectTimeout`
- unaccounted upstream setting `values:jenkins: agent.containerCap`
- unaccounted upstream setting `values:jenkins: agent.customJenkinsLabels`
- unaccounted upstream setting `values:jenkins: agent.defaultsProviderTemplate`
- unaccounted upstream setting `values:jenkins: agent.directConnection`
- unaccounted upstream setting `values:jenkins: agent.disableDefaultAgent`
- unaccounted upstream setting `values:jenkins: agent.enabled`
- unaccounted upstream setting `values:jenkins: agent.envVars`
- unaccounted upstream setting `values:jenkins: agent.garbageCollection.enabled`
- unaccounted upstream setting `values:jenkins: agent.garbageCollection.namespaces`
- unaccounted upstream setting `values:jenkins: agent.garbageCollection.timeout`
- unaccounted upstream setting `values:jenkins: agent.hostNetworking`
- unaccounted upstream setting `values:jenkins: agent.idleMinutes`
- unaccounted upstream setting `values:jenkins: agent.image.repository`
- unaccounted upstream setting `values:jenkins: agent.image.tag`
- unaccounted upstream setting `values:jenkins: agent.imagePullSecretName`
- unaccounted upstream setting `values:jenkins: agent.inheritYamlMergeStrategy`
- unaccounted upstream setting `values:jenkins: agent.jenkinsTunnel`
- unaccounted upstream setting `values:jenkins: agent.jenkinsUrl`
- unaccounted upstream setting `values:jenkins: agent.jnlpregistry`
- unaccounted upstream setting `values:jenkins: agent.kubernetesConnectTimeout`
- unaccounted upstream setting `values:jenkins: agent.kubernetesReadTimeout`
- unaccounted upstream setting `values:jenkins: agent.livenessProbe`
- unaccounted upstream setting `values:jenkins: agent.maxRequestsPerHostStr`
- unaccounted upstream setting `values:jenkins: agent.namespace`
- unaccounted upstream setting `values:jenkins: agent.nodeSelector`
- unaccounted upstream setting `values:jenkins: agent.nodeUsageMode`
- unaccounted upstream setting `values:jenkins: agent.podLabels`
- unaccounted upstream setting `values:jenkins: agent.podName`
- unaccounted upstream setting `values:jenkins: agent.podRetention`
- unaccounted upstream setting `values:jenkins: agent.podTemplates`
- unaccounted upstream setting `values:jenkins: agent.privileged`
- unaccounted upstream setting `values:jenkins: agent.resources.limits.cpu`
- unaccounted upstream setting `values:jenkins: agent.resources.limits.memory`
- unaccounted upstream setting `values:jenkins: agent.resources.requests.cpu`
- unaccounted upstream setting `values:jenkins: agent.resources.requests.memory`
- unaccounted upstream setting `values:jenkins: agent.restrictedPssSecurityContext`
- unaccounted upstream setting `values:jenkins: agent.retentionTimeout`
- unaccounted upstream setting `values:jenkins: agent.runAsGroup`
- unaccounted upstream setting `values:jenkins: agent.runAsUser`
- unaccounted upstream setting `values:jenkins: agent.secretEnvVars`

and 287 more — run `planton provider-parity --provider kubernetes --kind KubernetesJenkins`

</details>

<details><summary>KubernetesJob — 1479 gaps</summary>

- unaccounted upstream setting `api:batch/v1/Job: managedBy`
- unaccounted upstream setting `api:batch/v1/Job: manualSelector`
- unaccounted upstream setting `api:batch/v1/Job: podReplacementPolicy`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.disruptionMode.all`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.disruptionMode.single`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.resourceClaims.name`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.resourceClaims.resourceClaimName`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.resourceClaims.resourceClaimTemplateName`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.schedulingConstraints.topology.key`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.schedulingPolicy.basic`
- unaccounted upstream setting `api:batch/v1/Job: scheduling.schedulingPolicy.gang.minCount`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchExpressions.key`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchExpressions.operator`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchExpressions.values`
- unaccounted upstream setting `api:batch/v1/Job: selector.matchLabels`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.annotations`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.finalizers`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.generateName`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.generation`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.labels`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.managedFields.time`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.name`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.namespace`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.resourceVersion`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.selfLink`
- unaccounted upstream setting `api:batch/v1/Job: template.metadata.uid`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:batch/v1/Job: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`

and 1429 more — run `planton provider-parity --provider kubernetes --kind KubernetesJob`

</details>

<details><summary>KubernetesJupyterHub — 446 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:jupyterhub: cull.adminUsers`
- unaccounted upstream setting `values:jupyterhub: cull.concurrency`
- unaccounted upstream setting `values:jupyterhub: cull.enabled`
- unaccounted upstream setting `values:jupyterhub: cull.every`
- unaccounted upstream setting `values:jupyterhub: cull.maxAge`
- unaccounted upstream setting `values:jupyterhub: cull.removeNamedServers`
- unaccounted upstream setting `values:jupyterhub: cull.timeout`
- unaccounted upstream setting `values:jupyterhub: cull.users`
- unaccounted upstream setting `values:jupyterhub: custom`
- unaccounted upstream setting `values:jupyterhub: debug.enabled`
- unaccounted upstream setting `values:jupyterhub: enabled`
- unaccounted upstream setting `values:jupyterhub: fullnameOverride`
- unaccounted upstream setting `values:jupyterhub: global.safeToShowValues`
- unaccounted upstream setting `values:jupyterhub: httpRoute.annotations`
- unaccounted upstream setting `values:jupyterhub: httpRoute.enabled`
- unaccounted upstream setting `values:jupyterhub: httpRoute.gateway.name`
- unaccounted upstream setting `values:jupyterhub: httpRoute.gateway.namespace`
- unaccounted upstream setting `values:jupyterhub: httpRoute.gateway.sectionName`
- unaccounted upstream setting `values:jupyterhub: httpRoute.hostnames`
- unaccounted upstream setting `values:jupyterhub: hub.annotations`
- unaccounted upstream setting `values:jupyterhub: hub.args`
- unaccounted upstream setting `values:jupyterhub: hub.authenticatePrometheus`
- unaccounted upstream setting `values:jupyterhub: hub.baseUrl`
- unaccounted upstream setting `values:jupyterhub: hub.command`
- unaccounted upstream setting `values:jupyterhub: hub.config.JupyterHub.subdomain_host`
- unaccounted upstream setting `values:jupyterhub: hub.consecutiveFailureLimit`
- unaccounted upstream setting `values:jupyterhub: hub.containerSecurityContext`
- unaccounted upstream setting `values:jupyterhub: hub.cookieSecret`
- unaccounted upstream setting `values:jupyterhub: hub.db.password`
- unaccounted upstream setting `values:jupyterhub: hub.db.pvc.accessModes`
- unaccounted upstream setting `values:jupyterhub: hub.db.pvc.annotations`
- unaccounted upstream setting `values:jupyterhub: hub.db.pvc.selector`
- unaccounted upstream setting `values:jupyterhub: hub.db.pvc.storage`
- unaccounted upstream setting `values:jupyterhub: hub.db.pvc.storageClassName`
- unaccounted upstream setting `values:jupyterhub: hub.db.pvc.subPath`
- unaccounted upstream setting `values:jupyterhub: hub.db.type`
- unaccounted upstream setting `values:jupyterhub: hub.db.upgrade`
- unaccounted upstream setting `values:jupyterhub: hub.db.url`
- unaccounted upstream setting `values:jupyterhub: hub.deploymentStrategy.rollingUpdate`
- unaccounted upstream setting `values:jupyterhub: hub.deploymentStrategy.type`
- unaccounted upstream setting `values:jupyterhub: hub.existingSecret`
- unaccounted upstream setting `values:jupyterhub: hub.extraConfig`
- unaccounted upstream setting `values:jupyterhub: hub.extraContainers`
- unaccounted upstream setting `values:jupyterhub: hub.extraEnv`
- unaccounted upstream setting `values:jupyterhub: hub.extraFiles`
- unaccounted upstream setting `values:jupyterhub: hub.extraPodSpec`
- unaccounted upstream setting `values:jupyterhub: hub.extraVolumeMounts`
- unaccounted upstream setting `values:jupyterhub: hub.extraVolumes`
- unaccounted upstream setting `values:jupyterhub: hub.fsGid`

and 396 more — run `planton provider-parity --provider kubernetes --kind KubernetesJupyterHub`

</details>

<details><summary>KubernetesKafkaUi — 101 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:kafka-ui: affinity`
- unaccounted upstream setting `values:kafka-ui: annotations`
- unaccounted upstream setting `values:kafka-ui: autoscaling.enabled`
- unaccounted upstream setting `values:kafka-ui: autoscaling.maxReplicas`
- unaccounted upstream setting `values:kafka-ui: autoscaling.minReplicas`
- unaccounted upstream setting `values:kafka-ui: env`
- unaccounted upstream setting `values:kafka-ui: envs.config`
- unaccounted upstream setting `values:kafka-ui: envs.configMappings`
- unaccounted upstream setting `values:kafka-ui: envs.secret`
- unaccounted upstream setting `values:kafka-ui: envs.secretMappings`
- unaccounted upstream setting `values:kafka-ui: existingConfigMap`
- unaccounted upstream setting `values:kafka-ui: existingSecret`
- unaccounted upstream setting `values:kafka-ui: extraContainers`
- unaccounted upstream setting `values:kafka-ui: fullnameOverride`
- unaccounted upstream setting `values:kafka-ui: hostAliases`
- unaccounted upstream setting `values:kafka-ui: image.pullPolicy`
- unaccounted upstream setting `values:kafka-ui: image.registry`
- unaccounted upstream setting `values:kafka-ui: image.repository`
- unaccounted upstream setting `values:kafka-ui: image.tag`
- unaccounted upstream setting `values:kafka-ui: imagePullSecrets`
- unaccounted upstream setting `values:kafka-ui: ingress.annotations`
- unaccounted upstream setting `values:kafka-ui: ingress.enabled`
- unaccounted upstream setting `values:kafka-ui: ingress.host`
- unaccounted upstream setting `values:kafka-ui: ingress.ingressClassName`
- unaccounted upstream setting `values:kafka-ui: ingress.labels`
- unaccounted upstream setting `values:kafka-ui: ingress.path`
- unaccounted upstream setting `values:kafka-ui: ingress.pathType`
- unaccounted upstream setting `values:kafka-ui: ingress.precedingPaths`
- unaccounted upstream setting `values:kafka-ui: ingress.succeedingPaths`
- unaccounted upstream setting `values:kafka-ui: ingress.tls.enabled`
- unaccounted upstream setting `values:kafka-ui: ingress.tls.secretName`
- unaccounted upstream setting `values:kafka-ui: initContainers`
- unaccounted upstream setting `values:kafka-ui: labels`
- unaccounted upstream setting `values:kafka-ui: nameOverride`
- unaccounted upstream setting `values:kafka-ui: networkPolicy.egressRules.customRules`
- unaccounted upstream setting `values:kafka-ui: networkPolicy.enabled`
- unaccounted upstream setting `values:kafka-ui: networkPolicy.ingressRules.customRules`
- unaccounted upstream setting `values:kafka-ui: podAnnotations`
- unaccounted upstream setting `values:kafka-ui: podLabels`
- unaccounted upstream setting `values:kafka-ui: podSecurityContext.fsGroup`
- unaccounted upstream setting `values:kafka-ui: probes.liveness.initialDelaySeconds`
- unaccounted upstream setting `values:kafka-ui: probes.liveness.periodSeconds`
- unaccounted upstream setting `values:kafka-ui: probes.liveness.timeoutSeconds`
- unaccounted upstream setting `values:kafka-ui: probes.readiness.initialDelaySeconds`
- unaccounted upstream setting `values:kafka-ui: probes.readiness.periodSeconds`
- unaccounted upstream setting `values:kafka-ui: probes.readiness.timeoutSeconds`
- unaccounted upstream setting `values:kafka-ui: probes.startup.failureThreshold`
- unaccounted upstream setting `values:kafka-ui: probes.startup.periodSeconds`
- unaccounted upstream setting `values:kafka-ui: probes.startup.timeoutSeconds`

and 51 more — run `planton provider-parity --provider kubernetes --kind KubernetesKafkaUi`

</details>

<details><summary>KubernetesKarapace — 1819 gaps</summary>

- unaccounted upstream setting `api:registry: minReadySeconds`
- unaccounted upstream setting `api:registry: paused`
- unaccounted upstream setting `api:registry: progressDeadlineSeconds`
- unaccounted upstream setting `api:registry: revisionHistoryLimit`
- unaccounted upstream setting `api:registry: selector.matchExpressions.key`
- unaccounted upstream setting `api:registry: selector.matchExpressions.operator`
- unaccounted upstream setting `api:registry: selector.matchExpressions.values`
- unaccounted upstream setting `api:registry: selector.matchLabels`
- unaccounted upstream setting `api:registry: strategy.rollingUpdate.maxSurge`
- unaccounted upstream setting `api:registry: strategy.rollingUpdate.maxUnavailable`
- unaccounted upstream setting `api:registry: strategy.type`
- unaccounted upstream setting `api:registry: template.metadata.annotations`
- unaccounted upstream setting `api:registry: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:registry: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:registry: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:registry: template.metadata.finalizers`
- unaccounted upstream setting `api:registry: template.metadata.generateName`
- unaccounted upstream setting `api:registry: template.metadata.generation`
- unaccounted upstream setting `api:registry: template.metadata.labels`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:registry: template.metadata.managedFields.time`
- unaccounted upstream setting `api:registry: template.metadata.name`
- unaccounted upstream setting `api:registry: template.metadata.namespace`
- unaccounted upstream setting `api:registry: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:registry: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:registry: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:registry: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:registry: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:registry: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:registry: template.metadata.resourceVersion`
- unaccounted upstream setting `api:registry: template.metadata.selfLink`
- unaccounted upstream setting `api:registry: template.metadata.uid`
- unaccounted upstream setting `api:registry: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`
- unaccounted upstream setting `api:registry: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.operator`

and 1769 more — run `planton provider-parity --provider kubernetes --kind KubernetesKarapace`

</details>

<details><summary>KubernetesKarpenter — 123 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:karpenter-crd: additionalAnnotations`
- unaccounted upstream setting `values:karpenter: additionalAnnotations`
- unaccounted upstream setting `values:karpenter: additionalClusterRoleRules`
- unaccounted upstream setting `values:karpenter: additionalLabels`
- unaccounted upstream setting `values:karpenter: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `values:karpenter: affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `values:karpenter: affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.topologyKey`
- unaccounted upstream setting `values:karpenter: controller.containerName`
- unaccounted upstream setting `values:karpenter: controller.env`
- unaccounted upstream setting `values:karpenter: controller.envFrom`
- unaccounted upstream setting `values:karpenter: controller.extraVolumeMounts`
- unaccounted upstream setting `values:karpenter: controller.healthProbe.port`
- unaccounted upstream setting `values:karpenter: controller.image.digest`
- unaccounted upstream setting `values:karpenter: controller.image.repository`
- unaccounted upstream setting `values:karpenter: controller.image.tag`
- unaccounted upstream setting `values:karpenter: controller.metrics.port`
- unaccounted upstream setting `values:karpenter: controller.securityContext.appArmorProfile`
- unaccounted upstream setting `values:karpenter: controller.securityContext.seLinuxOptions`
- unaccounted upstream setting `values:karpenter: controller.securityContext.seccompProfile`
- unaccounted upstream setting `values:karpenter: controller.sidecarContainer`
- unaccounted upstream setting `values:karpenter: controller.sidecarVolumeMounts`
- unaccounted upstream setting `values:karpenter: dnsConfig`
- unaccounted upstream setting `values:karpenter: dnsPolicy`
- unaccounted upstream setting `values:karpenter: extraVolumes`
- unaccounted upstream setting `values:karpenter: fullnameOverride`
- unaccounted upstream setting `values:karpenter: hostNetwork`
- unaccounted upstream setting `values:karpenter: imagePullPolicy`
- unaccounted upstream setting `values:karpenter: imagePullSecrets`
- unaccounted upstream setting `values:karpenter: initContainers`
- unaccounted upstream setting `values:karpenter: logErrorOutputPaths`
- unaccounted upstream setting `values:karpenter: logLevel`
- unaccounted upstream setting `values:karpenter: logOutputPaths`
- unaccounted upstream setting `values:karpenter: nameOverride`
- unaccounted upstream setting `values:karpenter: nodeSelector.kubernetes.io/os`
- unaccounted upstream setting `values:karpenter: podAnnotations`
- unaccounted upstream setting `values:karpenter: podDisruptionBudget.maxUnavailable`
- unaccounted upstream setting `values:karpenter: podDisruptionBudget.name`
- unaccounted upstream setting `values:karpenter: podLabels`
- unaccounted upstream setting `values:karpenter: podSecurityContext.fsGroup`
- unaccounted upstream setting `values:karpenter: podSecurityContext.seccompProfile.type`
- unaccounted upstream setting `values:karpenter: priorityClassName`
- unaccounted upstream setting `values:karpenter: replicas`
- unaccounted upstream setting `values:karpenter: revisionHistoryLimit`
- unaccounted upstream setting `values:karpenter: schedulerName`
- unaccounted upstream setting `values:karpenter: service.annotations`
- unaccounted upstream setting `values:karpenter: serviceAccount.annotations`
- unaccounted upstream setting `values:karpenter: serviceAccount.create`
- unaccounted upstream setting `values:karpenter: serviceAccount.name`
- unaccounted upstream setting `values:karpenter: serviceMonitor.additionalLabels`

and 73 more — run `planton provider-parity --provider kubernetes --kind KubernetesKarpenter`

</details>

<details><summary>KubernetesKarpenterEc2NodeClass — 1 gap</summary>

- not measured: karpenter.k8s.aws/EC2NodeClass's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesKarpenterEc2NodeClass` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesKarpenterNodePool — 1 gap</summary>

- not measured: karpenter.sh/NodePool's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesKarpenterNodePool` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesKeda — 328 gaps</summary>

- unaccounted upstream setting `values:keda: additionalAnnotations`
- unaccounted upstream setting `values:keda: additionalLabels`
- unaccounted upstream setting `values:keda: affinity`
- unaccounted upstream setting `values:keda: asciiArt`
- unaccounted upstream setting `values:keda: certificates.autoGenerated`
- unaccounted upstream setting `values:keda: certificates.certManager.caSecretName`
- unaccounted upstream setting `values:keda: certificates.certManager.duration`
- unaccounted upstream setting `values:keda: certificates.certManager.enabled`
- unaccounted upstream setting `values:keda: certificates.certManager.generateCA`
- unaccounted upstream setting `values:keda: certificates.certManager.issuer.generate`
- unaccounted upstream setting `values:keda: certificates.certManager.issuer.group`
- unaccounted upstream setting `values:keda: certificates.certManager.issuer.kind`
- unaccounted upstream setting `values:keda: certificates.certManager.issuer.name`
- unaccounted upstream setting `values:keda: certificates.certManager.renewBefore`
- unaccounted upstream setting `values:keda: certificates.certManager.secretTemplate`
- unaccounted upstream setting `values:keda: certificates.mountPath`
- unaccounted upstream setting `values:keda: certificates.operator`
- unaccounted upstream setting `values:keda: certificates.secretName`
- unaccounted upstream setting `values:keda: clusterDomain`
- unaccounted upstream setting `values:keda: clusterName`
- unaccounted upstream setting `values:keda: crds.additionalAnnotations`
- unaccounted upstream setting `values:keda: customManagedBy`
- unaccounted upstream setting `values:keda: enableServiceLinks`
- unaccounted upstream setting `values:keda: env`
- unaccounted upstream setting `values:keda: extraArgs.keda`
- unaccounted upstream setting `values:keda: extraArgs.metricsAdapter`
- unaccounted upstream setting `values:keda: extraObjects`
- unaccounted upstream setting `values:keda: global.dnsConfig`
- unaccounted upstream setting `values:keda: global.image.registry`
- unaccounted upstream setting `values:keda: grpcTLSCertsSecret`
- unaccounted upstream setting `values:keda: hashiCorpVaultTLS`
- unaccounted upstream setting `values:keda: hostAliases`
- unaccounted upstream setting `values:keda: http.keepAlive.enabled`
- unaccounted upstream setting `values:keda: http.minTlsVersion`
- unaccounted upstream setting `values:keda: http.timeout`
- unaccounted upstream setting `values:keda: http.tlsCipherList`
- unaccounted upstream setting `values:keda: image.keda.registry`
- unaccounted upstream setting `values:keda: image.keda.repository`
- unaccounted upstream setting `values:keda: image.keda.tag`
- unaccounted upstream setting `values:keda: image.metricsApiServer.registry`
- unaccounted upstream setting `values:keda: image.metricsApiServer.repository`
- unaccounted upstream setting `values:keda: image.metricsApiServer.tag`
- unaccounted upstream setting `values:keda: image.pullPolicy`
- unaccounted upstream setting `values:keda: image.webhooks.registry`
- unaccounted upstream setting `values:keda: image.webhooks.repository`
- unaccounted upstream setting `values:keda: image.webhooks.tag`
- unaccounted upstream setting `values:keda: imagePullSecrets`
- unaccounted upstream setting `values:keda: logging.metricServer.level`
- unaccounted upstream setting `values:keda: logging.metricServer.stderrthreshold`
- unaccounted upstream setting `values:keda: logging.metricServer.zapEncoder`

and 278 more — run `planton provider-parity --provider kubernetes --kind KubernetesKeda`

</details>

<details><summary>KubernetesKubePrometheusStack — 1543 gaps</summary>

- unaccounted upstream setting `values:kube-prometheus-stack: additionalPrometheusRulesMap`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.additionalLabels`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.additionalArgs`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.additionalConfig`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.additionalConfigString`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.additionalPeers`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.affinity`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.alertmanagerConfigMatcherStrategy`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.alertmanagerConfigNamespaceSelector`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.alertmanagerConfigSelector`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.alertmanagerConfiguration`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.automountServiceAccountToken`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterAdvertiseAddress`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterGossipInterval`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterLabel`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterPeerName`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterPeerTimeout`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterPushpullInterval`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.clusterTLS`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.configMaps`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.containers`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.dnsConfig`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.dnsPolicy`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.enableServiceLinks`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.externalUrl`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.forceEnableClusterMode`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.hostAliases`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.hostNetwork`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.hostUsers`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.image.pullPolicy`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.image.registry`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.image.repository`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.image.sha`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.image.tag`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.initContainers`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.limits`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.listenLocal`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.logFormat`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.logLevel`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.minReadySeconds`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.nodeSelector`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.paused`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.persistentVolumeClaimRetentionPolicy`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.podAntiAffinity`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.podAntiAffinityTopologyKey`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.podManagementPolicy`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.podMetadata`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.portName`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.priorityClassName`
- unaccounted upstream setting `values:kube-prometheus-stack: alertmanager.alertmanagerSpec.replicas`

and 1493 more — run `planton provider-parity --provider kubernetes --kind KubernetesKubePrometheusStack`

</details>

<details><summary>KubernetesKubeRayOperator — 65 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:kuberay-operator: affinity`
- unaccounted upstream setting `values:kuberay-operator: annotations`
- unaccounted upstream setting `values:kuberay-operator: batchScheduler.enabled`
- unaccounted upstream setting `values:kuberay-operator: batchScheduler.name`
- unaccounted upstream setting `values:kuberay-operator: componentOverride`
- unaccounted upstream setting `values:kuberay-operator: configuration.defaultContainerEnvs`
- unaccounted upstream setting `values:kuberay-operator: configuration.enabled`
- unaccounted upstream setting `values:kuberay-operator: configuration.headSidecarContainers`
- unaccounted upstream setting `values:kuberay-operator: configuration.workerSidecarContainers`
- unaccounted upstream setting `values:kuberay-operator: crNamespacedRbacEnable`
- unaccounted upstream setting `values:kuberay-operator: env`
- unaccounted upstream setting `values:kuberay-operator: fullnameOverride`
- unaccounted upstream setting `values:kuberay-operator: image.pullPolicy`
- unaccounted upstream setting `values:kuberay-operator: image.repository`
- unaccounted upstream setting `values:kuberay-operator: image.tag`
- unaccounted upstream setting `values:kuberay-operator: imagePullSecrets`
- unaccounted upstream setting `values:kuberay-operator: kubeClient.burst`
- unaccounted upstream setting `values:kuberay-operator: kubeClient.qps`
- unaccounted upstream setting `values:kuberay-operator: labels`
- unaccounted upstream setting `values:kuberay-operator: livenessProbe.failureThreshold`
- unaccounted upstream setting `values:kuberay-operator: livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:kuberay-operator: livenessProbe.periodSeconds`
- unaccounted upstream setting `values:kuberay-operator: logging.baseDir`
- unaccounted upstream setting `values:kuberay-operator: logging.fileEncoder`
- unaccounted upstream setting `values:kuberay-operator: logging.fileName`
- unaccounted upstream setting `values:kuberay-operator: logging.sizeLimit`
- unaccounted upstream setting `values:kuberay-operator: logging.stdoutEncoder`
- unaccounted upstream setting `values:kuberay-operator: metrics.enabled`
- unaccounted upstream setting `values:kuberay-operator: metrics.serviceMonitor.enabled`
- unaccounted upstream setting `values:kuberay-operator: metrics.serviceMonitor.honorLabels`
- unaccounted upstream setting `values:kuberay-operator: metrics.serviceMonitor.interval`
- unaccounted upstream setting `values:kuberay-operator: metrics.serviceMonitor.namespace`
- unaccounted upstream setting `values:kuberay-operator: metrics.serviceMonitor.selector`
- unaccounted upstream setting `values:kuberay-operator: nameOverride`
- unaccounted upstream setting `values:kuberay-operator: nodeSelector`
- unaccounted upstream setting `values:kuberay-operator: operatorCommand`
- unaccounted upstream setting `values:kuberay-operator: podSecurityContext`
- unaccounted upstream setting `values:kuberay-operator: priorityClassName`
- unaccounted upstream setting `values:kuberay-operator: rbacEnable`
- unaccounted upstream setting `values:kuberay-operator: readinessProbe.failureThreshold`
- unaccounted upstream setting `values:kuberay-operator: readinessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:kuberay-operator: readinessProbe.periodSeconds`
- unaccounted upstream setting `values:kuberay-operator: reconcileConcurrency`
- unaccounted upstream setting `values:kuberay-operator: replicas`
- unaccounted upstream setting `values:kuberay-operator: securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:kuberay-operator: securityContext.capabilities.drop`
- unaccounted upstream setting `values:kuberay-operator: securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:kuberay-operator: securityContext.runAsNonRoot`
- unaccounted upstream setting `values:kuberay-operator: securityContext.seccompProfile.type`

and 15 more — run `planton provider-parity --provider kubernetes --kind KubernetesKubeRayOperator`

</details>

<details><summary>KubernetesKyverno — 769 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:kyverno: admissionController.annotations`
- unaccounted upstream setting `values:kyverno: admissionController.antiAffinity.enabled`
- unaccounted upstream setting `values:kyverno: admissionController.apiPriorityAndFairness`
- unaccounted upstream setting `values:kyverno: admissionController.autoscaling.behavior`
- unaccounted upstream setting `values:kyverno: admissionController.autoscaling.enabled`
- unaccounted upstream setting `values:kyverno: admissionController.autoscaling.targetCPUUtilizationPercentage`
- unaccounted upstream setting `values:kyverno: admissionController.autoscaling.targetMemoryUtilizationPercentage`
- unaccounted upstream setting `values:kyverno: admissionController.caCertificates.data`
- unaccounted upstream setting `values:kyverno: admissionController.caCertificates.volume`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.algorithm`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.ca.duration`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.ca.renewBefore`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.createSelfSignedIssuer`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.enabled`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.issuerRef.group`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.issuerRef.kind`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.issuerRef.name`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.size`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.tls.duration`
- unaccounted upstream setting `values:kyverno: admissionController.certManager.tls.renewBefore`
- unaccounted upstream setting `values:kyverno: admissionController.container.extraArgs`
- unaccounted upstream setting `values:kyverno: admissionController.container.extraEnvVars`
- unaccounted upstream setting `values:kyverno: admissionController.container.image.defaultRegistry`
- unaccounted upstream setting `values:kyverno: admissionController.container.image.pullPolicy`
- unaccounted upstream setting `values:kyverno: admissionController.container.image.registry`
- unaccounted upstream setting `values:kyverno: admissionController.container.image.repository`
- unaccounted upstream setting `values:kyverno: admissionController.container.image.tag`
- unaccounted upstream setting `values:kyverno: admissionController.container.resources.limits.memory`
- unaccounted upstream setting `values:kyverno: admissionController.container.resources.requests.cpu`
- unaccounted upstream setting `values:kyverno: admissionController.container.resources.requests.memory`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.capabilities.drop`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.privileged`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.runAsGroup`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.runAsNonRoot`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.runAsUser`
- unaccounted upstream setting `values:kyverno: admissionController.container.securityContext.seccompProfile.type`
- unaccounted upstream setting `values:kyverno: admissionController.crdWatcher`
- unaccounted upstream setting `values:kyverno: admissionController.createSelfSignedCert`
- unaccounted upstream setting `values:kyverno: admissionController.dnsConfig`
- unaccounted upstream setting `values:kyverno: admissionController.dnsPolicy`
- unaccounted upstream setting `values:kyverno: admissionController.extraContainers`
- unaccounted upstream setting `values:kyverno: admissionController.extraInitContainers`
- unaccounted upstream setting `values:kyverno: admissionController.extraVolumeMounts`
- unaccounted upstream setting `values:kyverno: admissionController.extraVolumes`
- unaccounted upstream setting `values:kyverno: admissionController.featuresOverride.admissionReports.backPressureThreshold`
- unaccounted upstream setting `values:kyverno: admissionController.hostNetwork`
- unaccounted upstream setting `values:kyverno: admissionController.imagePullSecrets`

and 719 more — run `planton provider-parity --provider kubernetes --kind KubernetesKyverno`

</details>

<details><summary>KubernetesLangfuse — 1025 gaps</summary>

- unaccounted upstream setting `values:langfuse: clickhouse.auth.existingSecret`
- unaccounted upstream setting `values:langfuse: clickhouse.auth.existingSecretKey`
- unaccounted upstream setting `values:langfuse: clickhouse.auth.password`
- unaccounted upstream setting `values:langfuse: clickhouse.auth.username`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.affinity`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.image.repository`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.image.tag`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.logger`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.nodeSelector`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.priorityClassName`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.profileSettings`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.replicas`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.resources.limits.memory`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.resources.requests.cpu`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.resources.requests.memory`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.settings`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.storage.accessModes`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.storage.className`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.storage.size`
- unaccounted upstream setting `values:langfuse: clickhouse.cluster.tolerations`
- unaccounted upstream setting `values:langfuse: clickhouse.clusterDomain`
- unaccounted upstream setting `values:langfuse: clickhouse.crdCheck`
- unaccounted upstream setting `values:langfuse: clickhouse.deploy`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.affinity`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.clusterDomain`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.enabled`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.image.repository`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.image.tag`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.logger`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.nodeSelector`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.priorityClassName`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.replicas`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.resources.limits.memory`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.resources.requests.cpu`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.resources.requests.memory`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.settings`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.storage.accessModes`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.storage.className`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.storage.size`
- unaccounted upstream setting `values:langfuse: clickhouse.keeper.tolerations`
- unaccounted upstream setting `values:langfuse: clickhouse.migration.autoMigrate`
- unaccounted upstream setting `values:langfuse: clickhouse.migration.ssl`
- unaccounted upstream setting `values:langfuse: clickhouse.migration.url`
- unaccounted upstream setting `values:langfuse: extraManifests`
- unaccounted upstream setting `values:langfuse: fullnameOverride`
- unaccounted upstream setting `values:langfuse: langfuse.additionalEnv`
- unaccounted upstream setting `values:langfuse: langfuse.additionalEnvFrom`
- unaccounted upstream setting `values:langfuse: langfuse.affinity`
- unaccounted upstream setting `values:langfuse: langfuse.aiFeatures.apiKey.secretKeyRef.key`
- unaccounted upstream setting `values:langfuse: langfuse.aiFeatures.apiKey.secretKeyRef.name`

and 975 more — run `planton provider-parity --provider kubernetes --kind KubernetesLangfuse`

</details>

<details><summary>KubernetesLocust — 156 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:locust: affinity`
- unaccounted upstream setting `values:locust: extraConfigMaps`
- unaccounted upstream setting `values:locust: extraLabels`
- unaccounted upstream setting `values:locust: extraObjects`
- unaccounted upstream setting `values:locust: fullnameOverride`
- unaccounted upstream setting `values:locust: hostAliases`
- unaccounted upstream setting `values:locust: image.pullPolicy`
- unaccounted upstream setting `values:locust: ingress.annotations`
- unaccounted upstream setting `values:locust: ingress.className`
- unaccounted upstream setting `values:locust: ingress.enabled`
- unaccounted upstream setting `values:locust: ingress.hosts.host`
- unaccounted upstream setting `values:locust: ingress.hosts.path`
- unaccounted upstream setting `values:locust: ingress.hosts.pathType`
- unaccounted upstream setting `values:locust: ingress.tls`
- unaccounted upstream setting `values:locust: loadtest.environment`
- unaccounted upstream setting `values:locust: loadtest.environment_external_secret`
- unaccounted upstream setting `values:locust: loadtest.environment_load_from_secrets`
- unaccounted upstream setting `values:locust: loadtest.environment_secret`
- unaccounted upstream setting `values:locust: loadtest.excludeTags`
- unaccounted upstream setting `values:locust: loadtest.headless`
- unaccounted upstream setting `values:locust: loadtest.locustCmd`
- unaccounted upstream setting `values:locust: loadtest.locust_host`
- unaccounted upstream setting `values:locust: loadtest.locust_lib_configmap`
- unaccounted upstream setting `values:locust: loadtest.locust_locustfile`
- unaccounted upstream setting `values:locust: loadtest.locust_locustfile_configmap`
- unaccounted upstream setting `values:locust: loadtest.locust_locustfile_path`
- unaccounted upstream setting `values:locust: loadtest.locust_requirementsfile_path`
- unaccounted upstream setting `values:locust: loadtest.mount_external_secret`
- unaccounted upstream setting `values:locust: loadtest.name`
- unaccounted upstream setting `values:locust: loadtest.pip_packages`
- unaccounted upstream setting `values:locust: loadtest.pip_requirementsfile`
- unaccounted upstream setting `values:locust: loadtest.pip_requirementsfile_configmap`
- unaccounted upstream setting `values:locust: loadtest.tags`
- unaccounted upstream setting `values:locust: master.affinity`
- unaccounted upstream setting `values:locust: master.args`
- unaccounted upstream setting `values:locust: master.auth.enabled`
- unaccounted upstream setting `values:locust: master.auth.password`
- unaccounted upstream setting `values:locust: master.auth.username`
- unaccounted upstream setting `values:locust: master.command`
- unaccounted upstream setting `values:locust: master.deploymentAnnotations`
- unaccounted upstream setting `values:locust: master.environment`
- unaccounted upstream setting `values:locust: master.envs_include_default`
- unaccounted upstream setting `values:locust: master.extraPorts`
- unaccounted upstream setting `values:locust: master.extraVolumeMounts`
- unaccounted upstream setting `values:locust: master.extraVolumes`
- unaccounted upstream setting `values:locust: master.image`
- unaccounted upstream setting `values:locust: master.initContainers`
- unaccounted upstream setting `values:locust: master.lifecycle`
- unaccounted upstream setting `values:locust: master.livenessProbe`

and 106 more — run `planton provider-parity --provider kubernetes --kind KubernetesLocust`

</details>

<details><summary>KubernetesLoki — 1975 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:loki: backend.affinity`
- unaccounted upstream setting `values:loki: backend.annotations`
- unaccounted upstream setting `values:loki: backend.automountServiceAccountToken`
- unaccounted upstream setting `values:loki: backend.autoscaling.behavior`
- unaccounted upstream setting `values:loki: backend.autoscaling.enabled`
- unaccounted upstream setting `values:loki: backend.autoscaling.maxReplicas`
- unaccounted upstream setting `values:loki: backend.autoscaling.minReplicas`
- unaccounted upstream setting `values:loki: backend.autoscaling.targetCPUUtilizationPercentage`
- unaccounted upstream setting `values:loki: backend.autoscaling.targetMemoryUtilizationPercentage`
- unaccounted upstream setting `values:loki: backend.dnsConfig`
- unaccounted upstream setting `values:loki: backend.enabled`
- unaccounted upstream setting `values:loki: backend.extraArgs`
- unaccounted upstream setting `values:loki: backend.extraContainers`
- unaccounted upstream setting `values:loki: backend.extraEnv`
- unaccounted upstream setting `values:loki: backend.extraEnvFrom`
- unaccounted upstream setting `values:loki: backend.extraVolumeMounts`
- unaccounted upstream setting `values:loki: backend.extraVolumes`
- unaccounted upstream setting `values:loki: backend.fullnameOverride`
- unaccounted upstream setting `values:loki: backend.hostUsers`
- unaccounted upstream setting `values:loki: backend.image.registry`
- unaccounted upstream setting `values:loki: backend.image.repository`
- unaccounted upstream setting `values:loki: backend.image.tag`
- unaccounted upstream setting `values:loki: backend.initContainers`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.behavior`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.cooldownPeriod`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.enabled`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.fallback`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.maxReplicas`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.minReplicas`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.pollingInterval`
- unaccounted upstream setting `values:loki: backend.kedaAutoscaling.triggers`
- unaccounted upstream setting `values:loki: backend.kind`
- unaccounted upstream setting `values:loki: backend.labels`
- unaccounted upstream setting `values:loki: backend.maxUnavailable`
- unaccounted upstream setting `values:loki: backend.nodeSelector`
- unaccounted upstream setting `values:loki: backend.persistence.accessModes`
- unaccounted upstream setting `values:loki: backend.persistence.annotations`
- unaccounted upstream setting `values:loki: backend.persistence.dataVolumeParameters`
- unaccounted upstream setting `values:loki: backend.persistence.enableStatefulSetAutoDeletePVC`
- unaccounted upstream setting `values:loki: backend.persistence.enabled`
- unaccounted upstream setting `values:loki: backend.persistence.labels`
- unaccounted upstream setting `values:loki: backend.persistence.selector`
- unaccounted upstream setting `values:loki: backend.persistence.size`
- unaccounted upstream setting `values:loki: backend.persistence.storageClass`
- unaccounted upstream setting `values:loki: backend.persistence.volumeAttributesClassName`
- unaccounted upstream setting `values:loki: backend.persistence.volumeClaimsEnabled`
- unaccounted upstream setting `values:loki: backend.persistence.whenDeleted`
- unaccounted upstream setting `values:loki: backend.persistence.whenScaled`
- unaccounted upstream setting `values:loki: backend.podAnnotations`

and 1925 more — run `planton provider-parity --provider kubernetes --kind KubernetesLoki`

</details>

<details><summary>KubernetesMetricsServer — 114 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:metrics-server: addonResizer.enabled`
- unaccounted upstream setting `values:metrics-server: addonResizer.image.repository`
- unaccounted upstream setting `values:metrics-server: addonResizer.image.tag`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.cpu`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.extraCpu`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.extraMemory`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.memory`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.minClusterSize`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.pollPeriod`
- unaccounted upstream setting `values:metrics-server: addonResizer.nanny.threshold`
- unaccounted upstream setting `values:metrics-server: addonResizer.resources.limits.cpu`
- unaccounted upstream setting `values:metrics-server: addonResizer.resources.limits.memory`
- unaccounted upstream setting `values:metrics-server: addonResizer.resources.requests.cpu`
- unaccounted upstream setting `values:metrics-server: addonResizer.resources.requests.memory`
- unaccounted upstream setting `values:metrics-server: addonResizer.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:metrics-server: addonResizer.securityContext.capabilities.drop`
- unaccounted upstream setting `values:metrics-server: addonResizer.securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:metrics-server: addonResizer.securityContext.runAsNonRoot`
- unaccounted upstream setting `values:metrics-server: addonResizer.securityContext.runAsUser`
- unaccounted upstream setting `values:metrics-server: addonResizer.securityContext.seccompProfile.type`
- unaccounted upstream setting `values:metrics-server: affinity`
- unaccounted upstream setting `values:metrics-server: apiService.annotations`
- unaccounted upstream setting `values:metrics-server: apiService.insecureSkipTLSVerify`
- unaccounted upstream setting `values:metrics-server: args`
- unaccounted upstream setting `values:metrics-server: commonLabels`
- unaccounted upstream setting `values:metrics-server: containerPort`
- unaccounted upstream setting `values:metrics-server: defaultArgs`
- unaccounted upstream setting `values:metrics-server: deploymentAnnotations`
- unaccounted upstream setting `values:metrics-server: dnsConfig`
- unaccounted upstream setting `values:metrics-server: extraVolumeMounts`
- unaccounted upstream setting `values:metrics-server: extraVolumes`
- unaccounted upstream setting `values:metrics-server: fullnameOverride`
- unaccounted upstream setting `values:metrics-server: hostNetwork.enabled`
- unaccounted upstream setting `values:metrics-server: image.pullPolicy`
- unaccounted upstream setting `values:metrics-server: imagePullSecrets`
- unaccounted upstream setting `values:metrics-server: livenessProbe.failureThreshold`
- unaccounted upstream setting `values:metrics-server: livenessProbe.httpGet.path`
- unaccounted upstream setting `values:metrics-server: livenessProbe.httpGet.port`
- unaccounted upstream setting `values:metrics-server: livenessProbe.httpGet.scheme`
- unaccounted upstream setting `values:metrics-server: livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:metrics-server: livenessProbe.periodSeconds`
- unaccounted upstream setting `values:metrics-server: metrics.enabled`
- unaccounted upstream setting `values:metrics-server: nameOverride`
- unaccounted upstream setting `values:metrics-server: podAnnotations`
- unaccounted upstream setting `values:metrics-server: podDisruptionBudget.enabled`
- unaccounted upstream setting `values:metrics-server: podDisruptionBudget.maxUnavailable`
- unaccounted upstream setting `values:metrics-server: podDisruptionBudget.minAvailable`
- unaccounted upstream setting `values:metrics-server: podDisruptionBudget.unhealthyPodEvictionPolicy`
- unaccounted upstream setting `values:metrics-server: podLabels`

and 64 more — run `planton provider-parity --provider kubernetes --kind KubernetesMetricsServer`

</details>

<details><summary>KubernetesMlflow — 1896 gaps</summary>

- unaccounted upstream setting `api:apps/v1/Deployment: minReadySeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: paused`
- unaccounted upstream setting `api:apps/v1/Deployment: progressDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: replicas`
- unaccounted upstream setting `api:apps/v1/Deployment: revisionHistoryLimit`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: selector.matchLabels`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.rollingUpdate.maxSurge`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.rollingUpdate.maxUnavailable`
- unaccounted upstream setting `api:apps/v1/Deployment: strategy.type`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.annotations`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.finalizers`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.generateName`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.generation`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.labels`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.managedFields.time`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.name`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.namespace`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.resourceVersion`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.selfLink`
- unaccounted upstream setting `api:apps/v1/Deployment: template.metadata.uid`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/Deployment: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`

and 1846 more — run `planton provider-parity --provider kubernetes --kind KubernetesMlflow`

</details>

<details><summary>KubernetesNats — 301 gaps</summary>

- unaccounted upstream setting `values:nats: config.cluster.enabled`
- unaccounted upstream setting `values:nats: config.cluster.merge`
- unaccounted upstream setting `values:nats: config.cluster.noAdvertise`
- unaccounted upstream setting `values:nats: config.cluster.patch`
- unaccounted upstream setting `values:nats: config.cluster.port`
- unaccounted upstream setting `values:nats: config.cluster.replicas`
- unaccounted upstream setting `values:nats: config.cluster.routeURLs.k8sClusterDomain`
- unaccounted upstream setting `values:nats: config.cluster.routeURLs.password`
- unaccounted upstream setting `values:nats: config.cluster.routeURLs.useFQDN`
- unaccounted upstream setting `values:nats: config.cluster.routeURLs.user`
- unaccounted upstream setting `values:nats: config.cluster.tls.cert`
- unaccounted upstream setting `values:nats: config.cluster.tls.dir`
- unaccounted upstream setting `values:nats: config.cluster.tls.enabled`
- unaccounted upstream setting `values:nats: config.cluster.tls.key`
- unaccounted upstream setting `values:nats: config.cluster.tls.merge`
- unaccounted upstream setting `values:nats: config.cluster.tls.patch`
- unaccounted upstream setting `values:nats: config.cluster.tls.secretName`
- unaccounted upstream setting `values:nats: config.gateway.enabled`
- unaccounted upstream setting `values:nats: config.gateway.merge`
- unaccounted upstream setting `values:nats: config.gateway.patch`
- unaccounted upstream setting `values:nats: config.gateway.port`
- unaccounted upstream setting `values:nats: config.gateway.tls.cert`
- unaccounted upstream setting `values:nats: config.gateway.tls.dir`
- unaccounted upstream setting `values:nats: config.gateway.tls.enabled`
- unaccounted upstream setting `values:nats: config.gateway.tls.key`
- unaccounted upstream setting `values:nats: config.gateway.tls.merge`
- unaccounted upstream setting `values:nats: config.gateway.tls.patch`
- unaccounted upstream setting `values:nats: config.gateway.tls.secretName`
- unaccounted upstream setting `values:nats: config.jetstream.enabled`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.dir`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.enabled`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.maxSize`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.pvc.enabled`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.pvc.merge`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.pvc.name`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.pvc.patch`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.pvc.size`
- unaccounted upstream setting `values:nats: config.jetstream.fileStore.pvc.storageClassName`
- unaccounted upstream setting `values:nats: config.jetstream.memoryStore.enabled`
- unaccounted upstream setting `values:nats: config.jetstream.memoryStore.maxSize`
- unaccounted upstream setting `values:nats: config.jetstream.merge`
- unaccounted upstream setting `values:nats: config.jetstream.patch`
- unaccounted upstream setting `values:nats: config.leafnodes.enabled`
- unaccounted upstream setting `values:nats: config.leafnodes.merge`
- unaccounted upstream setting `values:nats: config.leafnodes.patch`
- unaccounted upstream setting `values:nats: config.leafnodes.port`
- unaccounted upstream setting `values:nats: config.leafnodes.tls.cert`
- unaccounted upstream setting `values:nats: config.leafnodes.tls.dir`
- unaccounted upstream setting `values:nats: config.leafnodes.tls.enabled`
- unaccounted upstream setting `values:nats: config.leafnodes.tls.key`

and 251 more — run `planton provider-parity --provider kubernetes --kind KubernetesNats`

</details>

<details><summary>KubernetesNeo4j — 202 gaps</summary>

- unaccounted upstream setting `values:neo4j: additionalVolumeMounts`
- unaccounted upstream setting `values:neo4j: additionalVolumes`
- unaccounted upstream setting `values:neo4j: analytics.enabled`
- unaccounted upstream setting `values:neo4j: analytics.type.name`
- unaccounted upstream setting `values:neo4j: apoc_config`
- unaccounted upstream setting `values:neo4j: apoc_credentials`
- unaccounted upstream setting `values:neo4j: clusterDomain`
- unaccounted upstream setting `values:neo4j: config.dbms.security.tls_reload_enabled`
- unaccounted upstream setting `values:neo4j: config.internal.dbms.sharded_property_database.enabled`
- unaccounted upstream setting `values:neo4j: config.server.config.strict_validation.enabled`
- unaccounted upstream setting `values:neo4j: containerSecurityContext.capabilities.drop`
- unaccounted upstream setting `values:neo4j: containerSecurityContext.runAsGroup`
- unaccounted upstream setting `values:neo4j: containerSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:neo4j: containerSecurityContext.runAsUser`
- unaccounted upstream setting `values:neo4j: disableLookups`
- unaccounted upstream setting `values:neo4j: env`
- unaccounted upstream setting `values:neo4j: fullnameOverride`
- unaccounted upstream setting `values:neo4j: image.imagePullPolicy`
- unaccounted upstream setting `values:neo4j: jvm.additionalJvmArguments`
- unaccounted upstream setting `values:neo4j: jvm.useNeo4jDefaultJvmArguments`
- unaccounted upstream setting `values:neo4j: ldapPasswordFromSecret`
- unaccounted upstream setting `values:neo4j: ldapPasswordMountPath`
- unaccounted upstream setting `values:neo4j: livenessProbe.failureThreshold`
- unaccounted upstream setting `values:neo4j: livenessProbe.periodSeconds`
- unaccounted upstream setting `values:neo4j: livenessProbe.tcpSocket.port`
- unaccounted upstream setting `values:neo4j: livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:neo4j: logInitialPassword`
- unaccounted upstream setting `values:neo4j: logging.serverLogsXml`
- unaccounted upstream setting `values:neo4j: logging.userLogsXml`
- unaccounted upstream setting `values:neo4j: nameOverride`
- unaccounted upstream setting `values:neo4j: neo4j.acceptLicenseAgreement`
- unaccounted upstream setting `values:neo4j: neo4j.edition`
- unaccounted upstream setting `values:neo4j: neo4j.labels`
- unaccounted upstream setting `values:neo4j: neo4j.name`
- unaccounted upstream setting `values:neo4j: neo4j.offlineMaintenanceModeEnabled`
- unaccounted upstream setting `values:neo4j: neo4j.operations.enableServer`
- unaccounted upstream setting `values:neo4j: neo4j.operations.image`
- unaccounted upstream setting `values:neo4j: neo4j.operations.imagePullPolicy`
- unaccounted upstream setting `values:neo4j: neo4j.operations.labels`
- unaccounted upstream setting `values:neo4j: neo4j.operations.protocol`
- unaccounted upstream setting `values:neo4j: neo4j.operations.resources.cpu`
- unaccounted upstream setting `values:neo4j: neo4j.operations.resources.memory`
- unaccounted upstream setting `values:neo4j: neo4j.operations.ssl.disableHostnameVerification`
- unaccounted upstream setting `values:neo4j: neo4j.operations.ssl.insecureSkipVerify`
- unaccounted upstream setting `values:neo4j: neo4j.password`
- unaccounted upstream setting `values:neo4j: neo4j.passwordFromSecret`
- unaccounted upstream setting `values:neo4j: neo4j.resources.cpu`
- unaccounted upstream setting `values:neo4j: neo4j.resources.memory`
- unaccounted upstream setting `values:neo4j: nodeSelector`
- unaccounted upstream setting `values:neo4j: podDisruptionBudget.enabled`

and 152 more — run `planton provider-parity --provider kubernetes --kind KubernetesNeo4j`

</details>

<details><summary>KubernetesOpenBao — 2173 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `api:batch/v1/CronJob: concurrencyPolicy`
- unaccounted upstream setting `api:batch/v1/CronJob: failedJobsHistoryLimit`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.annotations`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.creationTimestamp`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.deletionTimestamp`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.finalizers`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.generateName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.generation`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.labels`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.manager`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.operation`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.subresource`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.managedFields.time`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.name`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.namespace`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.name`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.resourceVersion`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.selfLink`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.metadata.uid`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.backoffLimit`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.backoffLimitPerIndex`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.completionMode`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.completions`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.managedBy`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.manualSelector`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.maxFailedIndexes`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.parallelism`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.action`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onExitCodes.containerName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onExitCodes.operator`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onExitCodes.values`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onPodConditions.status`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podFailurePolicy.rules.onPodConditions.type`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.podReplacementPolicy`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.disruptionMode.all`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.disruptionMode.single`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.resourceClaims.name`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.resourceClaims.resourceClaimName`
- unaccounted upstream setting `api:batch/v1/CronJob: jobTemplate.spec.scheduling.resourceClaims.resourceClaimTemplateName`

and 2123 more — run `planton provider-parity --provider kubernetes --kind KubernetesOpenBao`

</details>

<details><summary>KubernetesOpenFga — 213 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:openfga: affinity`
- unaccounted upstream setting `values:openfga: allowEvaluating1_0Models`
- unaccounted upstream setting `values:openfga: allowWriting1_0Models`
- unaccounted upstream setting `values:openfga: annotations`
- unaccounted upstream setting `values:openfga: authn.method`
- unaccounted upstream setting `values:openfga: authn.preshared.keysSecret`
- unaccounted upstream setting `values:openfga: autoscaling.enabled`
- unaccounted upstream setting `values:openfga: autoscaling.maxReplicas`
- unaccounted upstream setting `values:openfga: autoscaling.minReplicas`
- unaccounted upstream setting `values:openfga: autoscaling.targetCPUUtilizationPercentage`
- unaccounted upstream setting `values:openfga: autoscaling.targetMemoryUtilizationPercentage`
- unaccounted upstream setting `values:openfga: changelogHorizonOffset`
- unaccounted upstream setting `values:openfga: checkQueryCache.enabled`
- unaccounted upstream setting `values:openfga: checkQueryCache.limit`
- unaccounted upstream setting `values:openfga: checkQueryCache.ttl`
- unaccounted upstream setting `values:openfga: common`
- unaccounted upstream setting `values:openfga: commonLabels`
- unaccounted upstream setting `values:openfga: customLivenessProbe`
- unaccounted upstream setting `values:openfga: customReadinessProbe`
- unaccounted upstream setting `values:openfga: customStartupProbe`
- unaccounted upstream setting `values:openfga: datastore.applyMigrations`
- unaccounted upstream setting `values:openfga: datastore.engine`
- unaccounted upstream setting `values:openfga: datastore.existingSecret`
- unaccounted upstream setting `values:openfga: datastore.maxCacheSize`
- unaccounted upstream setting `values:openfga: datastore.metrics.enabled`
- unaccounted upstream setting `values:openfga: datastore.migrationType`
- unaccounted upstream setting `values:openfga: datastore.password`
- unaccounted upstream setting `values:openfga: datastore.secondary.engine`
- unaccounted upstream setting `values:openfga: datastore.secondary.existingSecret`
- unaccounted upstream setting `values:openfga: datastore.secondary.password`
- unaccounted upstream setting `values:openfga: datastore.secondary.secretKeys.passwordKey`
- unaccounted upstream setting `values:openfga: datastore.secondary.secretKeys.uriKey`
- unaccounted upstream setting `values:openfga: datastore.secondary.secretKeys.usernameKey`
- unaccounted upstream setting `values:openfga: datastore.secondary.uri`
- unaccounted upstream setting `values:openfga: datastore.secondary.uriSecret`
- unaccounted upstream setting `values:openfga: datastore.secondary.username`
- unaccounted upstream setting `values:openfga: datastore.secretKeys.passwordKey`
- unaccounted upstream setting `values:openfga: datastore.secretKeys.uriKey`
- unaccounted upstream setting `values:openfga: datastore.secretKeys.usernameKey`
- unaccounted upstream setting `values:openfga: datastore.uri`
- unaccounted upstream setting `values:openfga: datastore.uriSecret`
- unaccounted upstream setting `values:openfga: datastore.username`
- unaccounted upstream setting `values:openfga: datastore.waitForMigrations`
- unaccounted upstream setting `values:openfga: enabled`
- unaccounted upstream setting `values:openfga: experimentals`
- unaccounted upstream setting `values:openfga: extraEnvVars`
- unaccounted upstream setting `values:openfga: extraInitContainers`
- unaccounted upstream setting `values:openfga: extraObjects`
- unaccounted upstream setting `values:openfga: extraVolumeMounts`

and 163 more — run `planton provider-parity --provider kubernetes --kind KubernetesOpenFga`

</details>

<details><summary>KubernetesOpenSearchOperator — 83 gaps</summary>

- unaccounted upstream setting `values:opensearch-operator: fullnameOverride`
- unaccounted upstream setting `values:opensearch-operator: installCRDs`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.enable`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.image.repository`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.image.tag`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.httpGet.path`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.httpGet.port`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.httpGet.scheme`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.successThreshold`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.failureThreshold`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.httpGet.path`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.httpGet.port`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.httpGet.scheme`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.periodSeconds`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.successThreshold`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.readinessProbe.timeoutSeconds`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.resources.limits.cpu`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.resources.limits.memory`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.resources.requests.cpu`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.resources.requests.memory`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.securityContext.capabilities.drop`
- unaccounted upstream setting `values:opensearch-operator: kubeRbacProxy.securityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:opensearch-operator: manager.dnsBase`
- unaccounted upstream setting `values:opensearch-operator: manager.extraEnv`
- unaccounted upstream setting `values:opensearch-operator: manager.image.pullPolicy`
- unaccounted upstream setting `values:opensearch-operator: manager.image.repository`
- unaccounted upstream setting `values:opensearch-operator: manager.image.tag`
- unaccounted upstream setting `values:opensearch-operator: manager.imagePullSecrets`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.httpGet.path`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.httpGet.port`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.successThreshold`
- unaccounted upstream setting `values:opensearch-operator: manager.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:opensearch-operator: manager.loglevel`
- unaccounted upstream setting `values:opensearch-operator: manager.parallelRecoveryEnabled`
- unaccounted upstream setting `values:opensearch-operator: manager.pprofEndpointsEnabled`
- unaccounted upstream setting `values:opensearch-operator: manager.readinessProbe.failureThreshold`
- unaccounted upstream setting `values:opensearch-operator: manager.readinessProbe.httpGet.path`
- unaccounted upstream setting `values:opensearch-operator: manager.readinessProbe.httpGet.port`
- unaccounted upstream setting `values:opensearch-operator: manager.readinessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:opensearch-operator: manager.readinessProbe.periodSeconds`
- unaccounted upstream setting `values:opensearch-operator: manager.readinessProbe.successThreshold`

and 33 more — run `planton provider-parity --provider kubernetes --kind KubernetesOpenSearchOperator`

</details>

<details><summary>KubernetesOtelOperator — 163 gaps</summary>

- unaccounted upstream setting `values:opentelemetry-operator: additionalLabels`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.autoGenerateCert.certPeriodDays`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.autoGenerateCert.enabled`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.autoGenerateCert.recreate`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.caFile`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certFile`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certManager.certificateAnnotations`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certManager.duration`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certManager.enabled`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certManager.issuerAnnotations`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certManager.issuerRef`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.certManager.renewBefore`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.create`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.failurePolicy`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.keyFile`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.namePrefix`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.namespaceSelector`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.objectSelector`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.pods.failurePolicy`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.secretAnnotations`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.secretLabels`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.secretName`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.serviceAnnotations`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.servicePort`
- unaccounted upstream setting `values:opentelemetry-operator: admissionWebhooks.timeoutSeconds`
- unaccounted upstream setting `values:opentelemetry-operator: affinity`
- unaccounted upstream setting `values:opentelemetry-operator: automountServiceAccountToken`
- unaccounted upstream setting `values:opentelemetry-operator: clusterDomain`
- unaccounted upstream setting `values:opentelemetry-operator: clusterRole.create`
- unaccounted upstream setting `values:opentelemetry-operator: crds.create`
- unaccounted upstream setting `values:opentelemetry-operator: enabled`
- unaccounted upstream setting `values:opentelemetry-operator: extraObjects`
- unaccounted upstream setting `values:opentelemetry-operator: fullnameOverride`
- unaccounted upstream setting `values:opentelemetry-operator: global`
- unaccounted upstream setting `values:opentelemetry-operator: hostNetwork`
- unaccounted upstream setting `values:opentelemetry-operator: hostUsers`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentation.go.enabled`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.apacheHttpd.repository`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.apacheHttpd.tag`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.dotnet.repository`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.dotnet.tag`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.go.repository`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.go.tag`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.java.repository`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.java.tag`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.nginx.repository`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.nginx.tag`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.nodejs.repository`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.nodejs.tag`
- unaccounted upstream setting `values:opentelemetry-operator: manager.autoInstrumentationImage.python.repository`

and 113 more — run `planton provider-parity --provider kubernetes --kind KubernetesOtelOperator`

</details>

<details><summary>KubernetesPerconaMysqlOperator — 38 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:pxc-operator: affinity`
- unaccounted upstream setting `values:pxc-operator: containerSecurityContext`
- unaccounted upstream setting `values:pxc-operator: extraEnvVars`
- unaccounted upstream setting `values:pxc-operator: featureGates.xtrabackupSidecar`
- unaccounted upstream setting `values:pxc-operator: fullnameOverride`
- unaccounted upstream setting `values:pxc-operator: image`
- unaccounted upstream setting `values:pxc-operator: imagePullPolicy`
- unaccounted upstream setting `values:pxc-operator: leaderElectionEnabled`
- unaccounted upstream setting `values:pxc-operator: leaseDuration`
- unaccounted upstream setting `values:pxc-operator: leaseName`
- unaccounted upstream setting `values:pxc-operator: logLevel`
- unaccounted upstream setting `values:pxc-operator: logStructured`
- unaccounted upstream setting `values:pxc-operator: nameOverride`
- unaccounted upstream setting `values:pxc-operator: operatorImageRepository`
- unaccounted upstream setting `values:pxc-operator: podAnnotations`
- unaccounted upstream setting `values:pxc-operator: rbac.create`
- unaccounted upstream setting `values:pxc-operator: renewDeadline`
- unaccounted upstream setting `values:pxc-operator: replicaCount`
- unaccounted upstream setting `values:pxc-operator: retryPeriod`
- unaccounted upstream setting `values:pxc-operator: serviceAccount.create`
- unaccounted upstream setting `values:pxc-operator: watchAllNamespaces`
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.image.repository` reaches no upstream setting
- spec field `spec.image.tag` reaches no upstream setting
- spec field `spec.leader_election.enabled` reaches no upstream setting
- spec field `spec.leader_election.lease_duration` reaches no upstream setting
- spec field `spec.leader_election.renew_deadline` reaches no upstream setting
- spec field `spec.leader_election.retry_period` reaches no upstream setting
- spec field `spec.log.level` reaches no upstream setting
- spec field `spec.log.structured` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.replicas` reaches no upstream setting
- spec field `spec.watch.cluster_wide` reaches no upstream setting
- spec field `spec.watch.namespaces` reaches no upstream setting
- spec field `spec.xtrabackup_sidecar` reaches no upstream setting

</details>

<details><summary>KubernetesPlantonOperator — 20 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:planton-operator: affinity`
- unaccounted upstream setting `values:planton-operator: crds.enabled`
- unaccounted upstream setting `values:planton-operator: crds.keep`
- unaccounted upstream setting `values:planton-operator: fullnameOverride`
- unaccounted upstream setting `values:planton-operator: healthProbe.port`
- unaccounted upstream setting `values:planton-operator: image.pullPolicy`
- unaccounted upstream setting `values:planton-operator: janitor.sweepInterval`
- unaccounted upstream setting `values:planton-operator: leaderElection.enabled`
- unaccounted upstream setting `values:planton-operator: nameOverride`
- unaccounted upstream setting `values:planton-operator: replicaCount`
- spec field `spec.chart_repository` reaches no upstream setting
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.crds.install` reaches no upstream setting
- spec field `spec.crds.keep_on_uninstall` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.leader_election` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.replicas` reaches no upstream setting

</details>

<details><summary>KubernetesPlantonRunner — 39 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:planton-runner: affinity`
- unaccounted upstream setting `values:planton-runner: build.rbac.create`
- unaccounted upstream setting `values:planton-runner: build.webhookPort`
- unaccounted upstream setting `values:planton-runner: commonLabels`
- unaccounted upstream setting `values:planton-runner: enrollment.endpoint`
- unaccounted upstream setting `values:planton-runner: enrollment.existingSecret`
- unaccounted upstream setting `values:planton-runner: enrollment.existingSecretKey`
- unaccounted upstream setting `values:planton-runner: enrollment.runnerName`
- unaccounted upstream setting `values:planton-runner: enrollment.token`
- unaccounted upstream setting `values:planton-runner: fullnameOverride`
- unaccounted upstream setting `values:planton-runner: iac.maxConcurrency`
- unaccounted upstream setting `values:planton-runner: image.pullPolicy`
- unaccounted upstream setting `values:planton-runner: image.repository`
- unaccounted upstream setting `values:planton-runner: image.tag`
- unaccounted upstream setting `values:planton-runner: imagePullSecrets`
- unaccounted upstream setting `values:planton-runner: nameOverride`
- unaccounted upstream setting `values:planton-runner: nodeSelector`
- unaccounted upstream setting `values:planton-runner: podAnnotations`
- unaccounted upstream setting `values:planton-runner: runner.executionMode`
- unaccounted upstream setting `values:planton-runner: runner.logLevel`
- unaccounted upstream setting `values:planton-runner: runner.port`
- unaccounted upstream setting `values:planton-runner: runner.stopGraceSeconds`
- unaccounted upstream setting `values:planton-runner: serviceAccount.annotations`
- unaccounted upstream setting `values:planton-runner: serviceAccount.create`
- unaccounted upstream setting `values:planton-runner: serviceAccount.name`
- unaccounted upstream setting `values:planton-runner: temporal.address`
- unaccounted upstream setting `values:planton-runner: temporal.namespace`
- unaccounted upstream setting `values:planton-runner: tolerations`
- spec field `spec.chart_repository` reaches no upstream setting
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.control_plane_endpoint` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.image_repository` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.runner_name` reaches no upstream setting
- spec field `spec.runner_version` reaches no upstream setting
- spec field `spec.token` reaches no upstream setting

</details>

<details><summary>KubernetesPrometheusRule — 1 gap</summary>

- not measured: monitoring.coreos.com/PrometheusRule's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesPrometheusRule` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesQdrant — 131 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:qdrant: additionalAnnotations`
- unaccounted upstream setting `values:qdrant: additionalLabels`
- unaccounted upstream setting `values:qdrant: additionalVolumeMounts`
- unaccounted upstream setting `values:qdrant: additionalVolumes`
- unaccounted upstream setting `values:qdrant: affinity`
- unaccounted upstream setting `values:qdrant: args`
- unaccounted upstream setting `values:qdrant: chartTests.dbInteraction.image`
- unaccounted upstream setting `values:qdrant: chartTests.dbInteraction.resources.limits.cpu`
- unaccounted upstream setting `values:qdrant: chartTests.dbInteraction.resources.limits.memory`
- unaccounted upstream setting `values:qdrant: chartTests.dbInteraction.resources.requests.cpu`
- unaccounted upstream setting `values:qdrant: chartTests.dbInteraction.resources.requests.memory`
- unaccounted upstream setting `values:qdrant: config.cluster.consensus.tick_period_ms`
- unaccounted upstream setting `values:qdrant: config.cluster.enabled`
- unaccounted upstream setting `values:qdrant: config.cluster.p2p.enable_tls`
- unaccounted upstream setting `values:qdrant: config.cluster.p2p.port`
- unaccounted upstream setting `values:qdrant: config.service.enable_tls`
- unaccounted upstream setting `values:qdrant: containerSecurityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:qdrant: containerSecurityContext.privileged`
- unaccounted upstream setting `values:qdrant: containerSecurityContext.readOnlyRootFilesystem`
- unaccounted upstream setting `values:qdrant: containerSecurityContext.runAsGroup`
- unaccounted upstream setting `values:qdrant: containerSecurityContext.runAsNonRoot`
- unaccounted upstream setting `values:qdrant: containerSecurityContext.runAsUser`
- unaccounted upstream setting `values:qdrant: env`
- unaccounted upstream setting `values:qdrant: fullnameOverride`
- unaccounted upstream setting `values:qdrant: image.pullPolicy`
- unaccounted upstream setting `values:qdrant: image.useUnprivilegedImage`
- unaccounted upstream setting `values:qdrant: imagePullSecrets`
- unaccounted upstream setting `values:qdrant: ingress.additionalLabels`
- unaccounted upstream setting `values:qdrant: ingress.annotations`
- unaccounted upstream setting `values:qdrant: ingress.enabled`
- unaccounted upstream setting `values:qdrant: ingress.hosts.host`
- unaccounted upstream setting `values:qdrant: ingress.hosts.paths.path`
- unaccounted upstream setting `values:qdrant: ingress.hosts.paths.pathType`
- unaccounted upstream setting `values:qdrant: ingress.hosts.paths.servicePort`
- unaccounted upstream setting `values:qdrant: ingress.ingressClassName`
- unaccounted upstream setting `values:qdrant: ingress.tls`
- unaccounted upstream setting `values:qdrant: lifecycle.preStop.exec.command`
- unaccounted upstream setting `values:qdrant: livenessProbe.enabled`
- unaccounted upstream setting `values:qdrant: livenessProbe.failureThreshold`
- unaccounted upstream setting `values:qdrant: livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:qdrant: livenessProbe.periodSeconds`
- unaccounted upstream setting `values:qdrant: livenessProbe.successThreshold`
- unaccounted upstream setting `values:qdrant: livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:qdrant: metrics.serviceMonitor.additionalLabels`
- unaccounted upstream setting `values:qdrant: metrics.serviceMonitor.authorization`
- unaccounted upstream setting `values:qdrant: metrics.serviceMonitor.enabled`
- unaccounted upstream setting `values:qdrant: metrics.serviceMonitor.metricRelabelings`
- unaccounted upstream setting `values:qdrant: metrics.serviceMonitor.relabelings`
- unaccounted upstream setting `values:qdrant: metrics.serviceMonitor.scrapeInterval`

and 81 more — run `planton provider-parity --provider kubernetes --kind KubernetesQdrant`

</details>

<details><summary>KubernetesRequestAuthentication — 1 gap</summary>

- not measured: security.istio.io/RequestAuthentication's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesRequestAuthentication` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesSeaweedFs — 663 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:seaweedfs: admin.affinity`
- unaccounted upstream setting `values:seaweedfs: admin.annotations`
- unaccounted upstream setting `values:seaweedfs: admin.containerSecurityContext`
- unaccounted upstream setting `values:seaweedfs: admin.data.annotations`
- unaccounted upstream setting `values:seaweedfs: admin.data.claimName`
- unaccounted upstream setting `values:seaweedfs: admin.data.hostPathPrefix`
- unaccounted upstream setting `values:seaweedfs: admin.data.size`
- unaccounted upstream setting `values:seaweedfs: admin.data.storageClass`
- unaccounted upstream setting `values:seaweedfs: admin.data.type`
- unaccounted upstream setting `values:seaweedfs: admin.dataDir`
- unaccounted upstream setting `values:seaweedfs: admin.extraArgs`
- unaccounted upstream setting `values:seaweedfs: admin.extraEnvironmentVars`
- unaccounted upstream setting `values:seaweedfs: admin.extraVolumeMounts`
- unaccounted upstream setting `values:seaweedfs: admin.extraVolumes`
- unaccounted upstream setting `values:seaweedfs: admin.grpcPort`
- unaccounted upstream setting `values:seaweedfs: admin.imageOverride`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.annotations`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.className`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.enabled`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.host`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.path`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.pathType`
- unaccounted upstream setting `values:seaweedfs: admin.ingress.tls`
- unaccounted upstream setting `values:seaweedfs: admin.initContainers`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.enabled`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.httpGet.path`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.httpGet.scheme`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.successThreshold`
- unaccounted upstream setting `values:seaweedfs: admin.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:seaweedfs: admin.loggingOverrideLevel`
- unaccounted upstream setting `values:seaweedfs: admin.logs.annotations`
- unaccounted upstream setting `values:seaweedfs: admin.logs.claimName`
- unaccounted upstream setting `values:seaweedfs: admin.logs.hostPathPrefix`
- unaccounted upstream setting `values:seaweedfs: admin.logs.size`
- unaccounted upstream setting `values:seaweedfs: admin.logs.storageClass`
- unaccounted upstream setting `values:seaweedfs: admin.logs.type`
- unaccounted upstream setting `values:seaweedfs: admin.masters`
- unaccounted upstream setting `values:seaweedfs: admin.nodeSelector`
- unaccounted upstream setting `values:seaweedfs: admin.podAnnotations`
- unaccounted upstream setting `values:seaweedfs: admin.podLabels`
- unaccounted upstream setting `values:seaweedfs: admin.podManagementPolicy`
- unaccounted upstream setting `values:seaweedfs: admin.podSecurityContext`
- unaccounted upstream setting `values:seaweedfs: admin.port`
- unaccounted upstream setting `values:seaweedfs: admin.priorityClassName`
- unaccounted upstream setting `values:seaweedfs: admin.readinessProbe.enabled`
- unaccounted upstream setting `values:seaweedfs: admin.readinessProbe.failureThreshold`

and 613 more — run `planton provider-parity --provider kubernetes --kind KubernetesSeaweedFs`

</details>

<details><summary>KubernetesSignoz — 553 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:signoz: clickhouse.affinity`
- unaccounted upstream setting `values:signoz: clickhouse.allowedNetworkIps`
- unaccounted upstream setting `values:signoz: clickhouse.annotations`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.asynchronousInsertLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.asynchronousInsertLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.asynchronousMetricLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.asynchronousMetricLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.backupLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.backupLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.blobStorageLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.blobStorageLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.crashLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.crashLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.image.pullPolicy`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.image.registry`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.image.repository`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.image.tag`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.imagePullSecrets`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.logger.console`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.logger.count`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.logger.level`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.logger.size`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.image.pullPolicy`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.image.registry`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.image.repository`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.image.tag`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.name`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.service.annotations`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.service.port`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.metricsExporter.service.type`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.name`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.nodeSelector`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.partLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.partLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.podAnnotations.signoz.io/port`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.podAnnotations.signoz.io/scrape`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.processorsProfileLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.processorsProfileLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.queryLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.queryLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.queryThreadLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.queryThreadLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.queryViewsLog.flushInterval`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.queryViewsLog.ttl`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.serviceAccount.annotations`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.serviceAccount.create`
- unaccounted upstream setting `values:signoz: clickhouse.clickhouseOperator.serviceAccount.name`

and 503 more — run `planton provider-parity --provider kubernetes --kind KubernetesSignoz`

</details>

<details><summary>KubernetesSolrOperator — 45 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:solr-operator: affinity`
- unaccounted upstream setting `values:solr-operator: annotations`
- unaccounted upstream setting `values:solr-operator: envVars`
- unaccounted upstream setting `values:solr-operator: fullnameOverride`
- unaccounted upstream setting `values:solr-operator: image.imagePullSecret`
- unaccounted upstream setting `values:solr-operator: image.pullPolicy`
- unaccounted upstream setting `values:solr-operator: labels`
- unaccounted upstream setting `values:solr-operator: leaderElection.enable`
- unaccounted upstream setting `values:solr-operator: mTLS.caCertSecret`
- unaccounted upstream setting `values:solr-operator: mTLS.caCertSecretKey`
- unaccounted upstream setting `values:solr-operator: mTLS.clientCertSecret`
- unaccounted upstream setting `values:solr-operator: mTLS.insecureSkipVerify`
- unaccounted upstream setting `values:solr-operator: mTLS.watchForUpdates`
- unaccounted upstream setting `values:solr-operator: metrics.enable`
- unaccounted upstream setting `values:solr-operator: nameOverride`
- unaccounted upstream setting `values:solr-operator: priorityClassName`
- unaccounted upstream setting `values:solr-operator: rbac.create`
- unaccounted upstream setting `values:solr-operator: replicaCount`
- unaccounted upstream setting `values:solr-operator: securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:solr-operator: securityContext.runAsNonRoot`
- unaccounted upstream setting `values:solr-operator: serviceAccount.annotations`
- unaccounted upstream setting `values:solr-operator: serviceAccount.create`
- unaccounted upstream setting `values:solr-operator: serviceAccount.name`
- unaccounted upstream setting `values:solr-operator: sidecarContainers`
- unaccounted upstream setting `values:solr-operator: zookeeper-operator.crd.create`
- unaccounted upstream setting `values:solr-operator: zookeeper-operator.install`
- unaccounted upstream setting `values:solr-operator: zookeeper-operator.use`
- spec field `spec.chart_version` reaches no upstream setting
- spec field `spec.crds.install` reaches no upstream setting
- spec field `spec.crds.keep_on_uninstall` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.image_pull_secret` reaches no upstream setting
- spec field `spec.leader_election_enabled` reaches no upstream setting
- spec field `spec.metrics_enabled` reaches no upstream setting
- spec field `spec.mtls.ca_cert_secret` reaches no upstream setting
- spec field `spec.mtls.ca_cert_secret_key` reaches no upstream setting
- spec field `spec.mtls.client_cert_secret` reaches no upstream setting
- spec field `spec.mtls.insecure_skip_verify` reaches no upstream setting
- spec field `spec.mtls.watch_for_updates` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting
- spec field `spec.replicas` reaches no upstream setting
- spec field `spec.zookeeper_operator.install` reaches no upstream setting
- spec field `spec.zookeeper_operator.use_existing` reaches no upstream setting

</details>

<details><summary>KubernetesSparkOperator — 120 gaps</summary>

- unaccounted upstream setting `values:spark-kubernetes-operator: fullnameOverride`
- unaccounted upstream setting `values:spark-kubernetes-operator: image.digest`
- unaccounted upstream setting `values:spark-kubernetes-operator: image.pullPolicy`
- unaccounted upstream setting `values:spark-kubernetes-operator: image.repository`
- unaccounted upstream setting `values:spark-kubernetes-operator: image.tag`
- unaccounted upstream setting `values:spark-kubernetes-operator: nameOverride`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.append`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.configMap.annotations`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.configMap.labels`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.dynamicConfig.annotations`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.dynamicConfig.create`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.dynamicConfig.data`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.dynamicConfig.enable`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.log4j2.properties`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.metrics.properties`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorConfiguration.spark-operator.properties`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.networkPolicy.enable`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.networkPolicy.metricsIngress`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.additionalContainers`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.affinity`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.annotations`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.dnsConfig`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.dnsPolicy`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.labels`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.nodeSelector`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.env.name`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.env.value`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.envFrom`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.jvmArgs`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.metrics.port`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.livenessProbe.failureThreshold`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.livenessProbe.initialDelaySeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.livenessProbe.periodSeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.livenessProbe.timeoutSeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.port`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.readinessProbe.failureThreshold`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.readinessProbe.periodSeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.readinessProbe.timeoutSeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.startupProbe.failureThreshold`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.startupProbe.initialDelaySeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.startupProbe.periodSeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.probes.startupProbe.timeoutSeconds`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.resources.limits.cpu`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.resources.limits.ephemeral-storage`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.resources.limits.memory`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.resources.requests.cpu`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.resources.requests.ephemeral-storage`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.resources.requests.memory`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.securityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:spark-kubernetes-operator: operatorDeployment.operatorPod.operatorContainer.securityContext.capabilities.drop`

and 70 more — run `planton provider-parity --provider kubernetes --kind KubernetesSparkOperator`

</details>

<details><summary>KubernetesStatefulSet — 1554 gaps</summary>

- unaccounted upstream setting `api:apps/v1/StatefulSet: minReadySeconds`
- unaccounted upstream setting `api:apps/v1/StatefulSet: persistentVolumeClaimRetentionPolicy.whenDeleted`
- unaccounted upstream setting `api:apps/v1/StatefulSet: persistentVolumeClaimRetentionPolicy.whenScaled`
- unaccounted upstream setting `api:apps/v1/StatefulSet: replicas`
- unaccounted upstream setting `api:apps/v1/StatefulSet: revisionHistoryLimit`
- unaccounted upstream setting `api:apps/v1/StatefulSet: selector.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/StatefulSet: selector.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/StatefulSet: selector.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/StatefulSet: selector.matchLabels`
- unaccounted upstream setting `api:apps/v1/StatefulSet: serviceName`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.annotations`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.creationTimestamp`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.deletionGracePeriodSeconds`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.deletionTimestamp`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.finalizers`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.generateName`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.generation`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.labels`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.apiVersion`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.fieldsType`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.fieldsV1`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.manager`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.operation`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.subresource`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.managedFields.time`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.name`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.namespace`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.ownerReferences.apiVersion`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.ownerReferences.blockOwnerDeletion`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.ownerReferences.controller`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.ownerReferences.kind`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.ownerReferences.name`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.ownerReferences.uid`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.resourceVersion`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.selfLink`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.metadata.uid`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.activeDeadlineSeconds`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.key`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.preference.matchFields.values`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.weight`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.key`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.operator`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchExpressions.values`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.key`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.operator`
- unaccounted upstream setting `api:apps/v1/StatefulSet: template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.matchFields.values`

and 1504 more — run `planton provider-parity --provider kubernetes --kind KubernetesStatefulSet`

</details>

<details><summary>KubernetesStigmer — 1 gap</summary>

- helm_release.operator is not measured: the version is the user's choice: `var.spec.version` has no default -- when no upstream can be named by design, record an external judgment under "release:operator" in the kind's provider-parity.yaml

</details>

<details><summary>KubernetesStrimziKafkaOperator — 104 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:strimzi-kafka-operator: affinity`
- unaccounted upstream setting `values:strimzi-kafka-operator: annotations`
- unaccounted upstream setting `values:strimzi-kafka-operator: buildah.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: buildah.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: buildah.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: buildah.image.tag`
- unaccounted upstream setting `values:strimzi-kafka-operator: connectBuildTimeoutMs`
- unaccounted upstream setting `values:strimzi-kafka-operator: createAggregateRoles`
- unaccounted upstream setting `values:strimzi-kafka-operator: cruiseControl.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: cruiseControl.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: cruiseControl.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: cruiseControl.image.tagPrefix`
- unaccounted upstream setting `values:strimzi-kafka-operator: dashboards.annotations`
- unaccounted upstream setting `values:strimzi-kafka-operator: dashboards.enabled`
- unaccounted upstream setting `values:strimzi-kafka-operator: dashboards.extraLabels`
- unaccounted upstream setting `values:strimzi-kafka-operator: dashboards.label`
- unaccounted upstream setting `values:strimzi-kafka-operator: dashboards.labelValue`
- unaccounted upstream setting `values:strimzi-kafka-operator: dashboards.namespace`
- unaccounted upstream setting `values:strimzi-kafka-operator: defaultImageRegistry`
- unaccounted upstream setting `values:strimzi-kafka-operator: defaultImageRepository`
- unaccounted upstream setting `values:strimzi-kafka-operator: defaultImageTag`
- unaccounted upstream setting `values:strimzi-kafka-operator: deploymentAnnotations`
- unaccounted upstream setting `values:strimzi-kafka-operator: deploymentLabels`
- unaccounted upstream setting `values:strimzi-kafka-operator: deploymentStrategy`
- unaccounted upstream setting `values:strimzi-kafka-operator: extraEnvs`
- unaccounted upstream setting `values:strimzi-kafka-operator: hostUsers`
- unaccounted upstream setting `values:strimzi-kafka-operator: image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafka.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafka.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafka.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafka.image.tagPrefix`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaBridge.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaBridge.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaBridge.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaBridge.image.tag`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaConnect.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaConnect.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaConnect.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaConnect.image.tagPrefix`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaExporter.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaExporter.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaExporter.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaExporter.image.tagPrefix`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaInit.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaInit.image.registry`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaInit.image.repository`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaInit.image.tag`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaMirrorMaker2.image.name`
- unaccounted upstream setting `values:strimzi-kafka-operator: kafkaMirrorMaker2.image.registry`

and 54 more — run `planton provider-parity --provider kubernetes --kind KubernetesStrimziKafkaOperator`

</details>

<details><summary>KubernetesSuperset — 81 gaps</summary>

- unaccounted upstream setting `values:superset: cache.driver`
- unaccounted upstream setting `values:superset: cache.enabled`
- unaccounted upstream setting `values:superset: cache.ssl.enabled`
- unaccounted upstream setting `values:superset: cluster.databaseServiceName`
- unaccounted upstream setting `values:superset: cluster.domain`
- unaccounted upstream setting `values:superset: cluster.redisServiceName`
- unaccounted upstream setting `values:superset: cluster.websocketServiceName`
- unaccounted upstream setting `values:superset: config`
- unaccounted upstream setting `values:superset: database.driver`
- unaccounted upstream setting `values:superset: database.host`
- unaccounted upstream setting `values:superset: database.name`
- unaccounted upstream setting `values:superset: database.password`
- unaccounted upstream setting `values:superset: database.port`
- unaccounted upstream setting `values:superset: database.ssl.enabled`
- unaccounted upstream setting `values:superset: database.ssl.mode`
- unaccounted upstream setting `values:superset: database.uri`
- unaccounted upstream setting `values:superset: database.user`
- unaccounted upstream setting `values:superset: globalPodAnnotations`
- unaccounted upstream setting `values:superset: image.pullPolicy`
- unaccounted upstream setting `values:superset: serviceAccount.annotations`
- unaccounted upstream setting `values:superset: serviceAccount.create`
- unaccounted upstream setting `values:superset: serviceAccount.name`
- spec field `spec.beat.enabled` reaches no upstream setting
- spec field `spec.bootstrap_script` reaches no upstream setting
- spec field `spec.cache.password_secret.secret_key` reaches no upstream setting
- spec field `spec.cache.password_secret.secret_name` reaches no upstream setting
- spec field `spec.cache.username` reaches no upstream setting
- spec field `spec.config_overrides` reaches no upstream setting
- spec field `spec.create_namespace` reaches no upstream setting
- spec field `spec.extra_env` reaches no upstream setting
- spec field `spec.extra_env_from_secret.secret_key` reaches no upstream setting
- spec field `spec.extra_env_from_secret.secret_name` reaches no upstream setting
- spec field `spec.flower.enabled` reaches no upstream setting
- spec field `spec.helm_values` reaches no upstream setting
- spec field `spec.image_pull_secrets` reaches no upstream setting
- spec field `spec.init.admin.email` reaches no upstream setting
- spec field `spec.init.admin.password_secret.secret_key` reaches no upstream setting
- spec field `spec.init.admin.password_secret.secret_name` reaches no upstream setting
- spec field `spec.init.admin.username` reaches no upstream setting
- spec field `spec.init.load_examples` reaches no upstream setting
- spec field `spec.mcp.enabled` reaches no upstream setting
- spec field `spec.metadata_database.database_name` reaches no upstream setting
- spec field `spec.metadata_database.host` reaches no upstream setting
- spec field `spec.metadata_database.password_secret.secret_key` reaches no upstream setting
- spec field `spec.metadata_database.password_secret.secret_name` reaches no upstream setting
- spec field `spec.metadata_database.port` reaches no upstream setting
- spec field `spec.metadata_database.ssl.enabled` reaches no upstream setting
- spec field `spec.metadata_database.ssl.mode` reaches no upstream setting
- spec field `spec.metadata_database.username` reaches no upstream setting
- spec field `spec.namespace` reaches no upstream setting

and 31 more — run `planton provider-parity --provider kubernetes --kind KubernetesSuperset`

</details>

<details><summary>KubernetesTelemetry — 1 gap</summary>

- not measured: telemetry.istio.io/Telemetry's definition is not in the store -- once the spec mirrors it, add it with `make generate-kubernetes-schemas KIND=KubernetesTelemetry` (for a definition a platform serves, capture it by hand into pkg/kubernetes/upstreamschemas/definitions)

</details>

<details><summary>KubernetesTempo — 173 gaps</summary>

- unaccounted upstream setting `values:tempo: affinity`
- unaccounted upstream setting `values:tempo: annotations`
- unaccounted upstream setting `values:tempo: config`
- unaccounted upstream setting `values:tempo: extraContainers`
- unaccounted upstream setting `values:tempo: extraLabels`
- unaccounted upstream setting `values:tempo: extraVolumes`
- unaccounted upstream setting `values:tempo: fullnameOverride`
- unaccounted upstream setting `values:tempo: global.commonLabels`
- unaccounted upstream setting `values:tempo: global.imageRegistry`
- unaccounted upstream setting `values:tempo: hostAliases`
- unaccounted upstream setting `values:tempo: initContainers`
- unaccounted upstream setting `values:tempo: labels`
- unaccounted upstream setting `values:tempo: nameOverride`
- unaccounted upstream setting `values:tempo: networkPolicy.allowExternal`
- unaccounted upstream setting `values:tempo: networkPolicy.egress.blockDNSResolution`
- unaccounted upstream setting `values:tempo: networkPolicy.egress.enabled`
- unaccounted upstream setting `values:tempo: networkPolicy.egress.ports`
- unaccounted upstream setting `values:tempo: networkPolicy.egress.to`
- unaccounted upstream setting `values:tempo: networkPolicy.enabled`
- unaccounted upstream setting `values:tempo: networkPolicy.explicitNamespacesSelector`
- unaccounted upstream setting `values:tempo: networkPolicy.ingress`
- unaccounted upstream setting `values:tempo: nodeSelector`
- unaccounted upstream setting `values:tempo: persistence.accessModes`
- unaccounted upstream setting `values:tempo: persistence.enableStatefulSetAutoDeletePVC`
- unaccounted upstream setting `values:tempo: persistence.enabled`
- unaccounted upstream setting `values:tempo: persistence.size`
- unaccounted upstream setting `values:tempo: podAnnotations`
- unaccounted upstream setting `values:tempo: podLabels`
- unaccounted upstream setting `values:tempo: priorityClassName`
- unaccounted upstream setting `values:tempo: securityContext.fsGroup`
- unaccounted upstream setting `values:tempo: securityContext.runAsGroup`
- unaccounted upstream setting `values:tempo: securityContext.runAsNonRoot`
- unaccounted upstream setting `values:tempo: securityContext.runAsUser`
- unaccounted upstream setting `values:tempo: service.annotations`
- unaccounted upstream setting `values:tempo: service.clusterIP`
- unaccounted upstream setting `values:tempo: service.labels`
- unaccounted upstream setting `values:tempo: service.loadBalancerIP`
- unaccounted upstream setting `values:tempo: service.protocol`
- unaccounted upstream setting `values:tempo: service.targetPort`
- unaccounted upstream setting `values:tempo: service.type`
- unaccounted upstream setting `values:tempo: serviceAccount.annotations`
- unaccounted upstream setting `values:tempo: serviceAccount.automountServiceAccountToken`
- unaccounted upstream setting `values:tempo: serviceAccount.create`
- unaccounted upstream setting `values:tempo: serviceAccount.imagePullSecrets`
- unaccounted upstream setting `values:tempo: serviceAccount.labels`
- unaccounted upstream setting `values:tempo: serviceAccount.name`
- unaccounted upstream setting `values:tempo: serviceMonitor.additionalLabels`
- unaccounted upstream setting `values:tempo: serviceMonitor.annotations`
- unaccounted upstream setting `values:tempo: serviceMonitor.enabled`
- unaccounted upstream setting `values:tempo: serviceMonitor.interval`

and 123 more — run `planton provider-parity --provider kubernetes --kind KubernetesTempo`

</details>

<details><summary>KubernetesTemporal — 382 gaps</summary>

- unaccounted upstream setting `values:temporal: additionalAnnotations`
- unaccounted upstream setting `values:temporal: additionalLabels`
- unaccounted upstream setting `values:temporal: admintools.additionalEnv`
- unaccounted upstream setting `values:temporal: admintools.additionalEnvConfigMapName`
- unaccounted upstream setting `values:temporal: admintools.additionalEnvSecretName`
- unaccounted upstream setting `values:temporal: admintools.additionalInitContainers`
- unaccounted upstream setting `values:temporal: admintools.additionalVolumeMounts`
- unaccounted upstream setting `values:temporal: admintools.additionalVolumes`
- unaccounted upstream setting `values:temporal: admintools.affinity`
- unaccounted upstream setting `values:temporal: admintools.containerSecurityContext`
- unaccounted upstream setting `values:temporal: admintools.deploymentAnnotations`
- unaccounted upstream setting `values:temporal: admintools.deploymentLabels`
- unaccounted upstream setting `values:temporal: admintools.deploymentStrategy`
- unaccounted upstream setting `values:temporal: admintools.enabled`
- unaccounted upstream setting `values:temporal: admintools.image.pullPolicy`
- unaccounted upstream setting `values:temporal: admintools.image.repository`
- unaccounted upstream setting `values:temporal: admintools.image.tag`
- unaccounted upstream setting `values:temporal: admintools.minReadySeconds`
- unaccounted upstream setting `values:temporal: admintools.nodeSelector`
- unaccounted upstream setting `values:temporal: admintools.podAnnotations`
- unaccounted upstream setting `values:temporal: admintools.podDisruptionBudget`
- unaccounted upstream setting `values:temporal: admintools.podLabels`
- unaccounted upstream setting `values:temporal: admintools.resources`
- unaccounted upstream setting `values:temporal: admintools.securityContext`
- unaccounted upstream setting `values:temporal: admintools.service.annotations`
- unaccounted upstream setting `values:temporal: admintools.service.port`
- unaccounted upstream setting `values:temporal: admintools.service.type`
- unaccounted upstream setting `values:temporal: admintools.tolerations`
- unaccounted upstream setting `values:temporal: debug`
- unaccounted upstream setting `values:temporal: extraObjects`
- unaccounted upstream setting `values:temporal: fullnameOverride`
- unaccounted upstream setting `values:temporal: imagePullSecrets`
- unaccounted upstream setting `values:temporal: nameOverride`
- unaccounted upstream setting `values:temporal: schema.activeDeadlineSeconds`
- unaccounted upstream setting `values:temporal: schema.backoffLimit`
- unaccounted upstream setting `values:temporal: schema.containerSecurityContext`
- unaccounted upstream setting `values:temporal: schema.jobAnnotations`
- unaccounted upstream setting `values:temporal: schema.podAnnotations`
- unaccounted upstream setting `values:temporal: schema.podLabels`
- unaccounted upstream setting `values:temporal: schema.resources`
- unaccounted upstream setting `values:temporal: schema.securityContext`
- unaccounted upstream setting `values:temporal: schema.ttlSecondsAfterFinished`
- unaccounted upstream setting `values:temporal: schema.useHelmHooks`
- unaccounted upstream setting `values:temporal: server.additionalEnv`
- unaccounted upstream setting `values:temporal: server.additionalEnvConfigMapName`
- unaccounted upstream setting `values:temporal: server.additionalEnvSecretName`
- unaccounted upstream setting `values:temporal: server.additionalInitContainers`
- unaccounted upstream setting `values:temporal: server.additionalVolumeMounts`
- unaccounted upstream setting `values:temporal: server.additionalVolumes`
- unaccounted upstream setting `values:temporal: server.affinity`

and 332 more — run `planton provider-parity --provider kubernetes --kind KubernetesTemporal`

</details>

<details><summary>KubernetesTrino — 241 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:trino: accessControl`
- unaccounted upstream setting `values:trino: additionalCatalogs`
- unaccounted upstream setting `values:trino: additionalExchangeManagerProperties`
- unaccounted upstream setting `values:trino: additionalLogProperties`
- unaccounted upstream setting `values:trino: additionalNodeProperties`
- unaccounted upstream setting `values:trino: auth`
- unaccounted upstream setting `values:trino: catalogs.tpcds`
- unaccounted upstream setting `values:trino: catalogs.tpch`
- unaccounted upstream setting `values:trino: commonLabels`
- unaccounted upstream setting `values:trino: configMounts`
- unaccounted upstream setting `values:trino: containerSecurityContext.allowPrivilegeEscalation`
- unaccounted upstream setting `values:trino: containerSecurityContext.capabilities.drop`
- unaccounted upstream setting `values:trino: coordinator.additionalConfigFiles`
- unaccounted upstream setting `values:trino: coordinator.additionalExposedPorts`
- unaccounted upstream setting `values:trino: coordinator.additionalJVMConfig`
- unaccounted upstream setting `values:trino: coordinator.additionalVolumeMounts`
- unaccounted upstream setting `values:trino: coordinator.additionalVolumes`
- unaccounted upstream setting `values:trino: coordinator.affinity`
- unaccounted upstream setting `values:trino: coordinator.annotations`
- unaccounted upstream setting `values:trino: coordinator.config.memory.heapHeadroomPerNode`
- unaccounted upstream setting `values:trino: coordinator.config.nodeScheduler.includeCoordinator`
- unaccounted upstream setting `values:trino: coordinator.config.query.maxMemoryPerNode`
- unaccounted upstream setting `values:trino: coordinator.configMounts`
- unaccounted upstream setting `values:trino: coordinator.deployment.annotations`
- unaccounted upstream setting `values:trino: coordinator.deployment.progressDeadlineSeconds`
- unaccounted upstream setting `values:trino: coordinator.deployment.revisionHistoryLimit`
- unaccounted upstream setting `values:trino: coordinator.deployment.strategy`
- unaccounted upstream setting `values:trino: coordinator.jvm.gcMethod.g1.heapRegionSize`
- unaccounted upstream setting `values:trino: coordinator.jvm.gcMethod.type`
- unaccounted upstream setting `values:trino: coordinator.jvm.initialHeapPercent`
- unaccounted upstream setting `values:trino: coordinator.jvm.minHeapSize`
- unaccounted upstream setting `values:trino: coordinator.labels`
- unaccounted upstream setting `values:trino: coordinator.lifecycle`
- unaccounted upstream setting `values:trino: coordinator.livenessProbe`
- unaccounted upstream setting `values:trino: coordinator.nodeSelector`
- unaccounted upstream setting `values:trino: coordinator.priorityClassName`
- unaccounted upstream setting `values:trino: coordinator.readinessProbe`
- unaccounted upstream setting `values:trino: coordinator.secretMounts`
- unaccounted upstream setting `values:trino: coordinator.startupProbe`
- unaccounted upstream setting `values:trino: coordinator.terminationGracePeriodSeconds`
- unaccounted upstream setting `values:trino: coordinator.tolerations`
- unaccounted upstream setting `values:trino: coordinatorNameOverride`
- unaccounted upstream setting `values:trino: env`
- unaccounted upstream setting `values:trino: envFrom`
- unaccounted upstream setting `values:trino: fullnameOverride`
- unaccounted upstream setting `values:trino: gateway.annotations`
- unaccounted upstream setting `values:trino: gateway.enabled`
- unaccounted upstream setting `values:trino: gateway.hostnames`
- unaccounted upstream setting `values:trino: gateway.parentRefs`

and 191 more — run `planton provider-parity --provider kubernetes --kind KubernetesTrino`

</details>

<details><summary>KubernetesValkey — 172 gaps</summary>

- waiting on the shared type ContainerResources, which is not at total accounting (see Shared types)
- unaccounted upstream setting `values:valkey: affinity`
- unaccounted upstream setting `values:valkey: auth.aclConfig`
- unaccounted upstream setting `values:valkey: auth.aclUsers`
- unaccounted upstream setting `values:valkey: auth.enabled`
- unaccounted upstream setting `values:valkey: auth.usersExistingSecret`
- unaccounted upstream setting `values:valkey: clusterDomain`
- unaccounted upstream setting `values:valkey: commonLabels`
- unaccounted upstream setting `values:valkey: dataStorage.accessModes`
- unaccounted upstream setting `values:valkey: dataStorage.annotations`
- unaccounted upstream setting `values:valkey: dataStorage.className`
- unaccounted upstream setting `values:valkey: dataStorage.enabled`
- unaccounted upstream setting `values:valkey: dataStorage.hostPath`
- unaccounted upstream setting `values:valkey: dataStorage.keepPvc`
- unaccounted upstream setting `values:valkey: dataStorage.labels`
- unaccounted upstream setting `values:valkey: dataStorage.persistentVolumeClaimName`
- unaccounted upstream setting `values:valkey: dataStorage.requestedSize`
- unaccounted upstream setting `values:valkey: dataStorage.subPath`
- unaccounted upstream setting `values:valkey: dataStorage.volumeName`
- unaccounted upstream setting `values:valkey: deploymentStrategy`
- unaccounted upstream setting `values:valkey: env`
- unaccounted upstream setting `values:valkey: extraInitContainers`
- unaccounted upstream setting `values:valkey: extraSecretValkeyConfigs`
- unaccounted upstream setting `values:valkey: extraValkeyConfigs`
- unaccounted upstream setting `values:valkey: extraValkeySecrets`
- unaccounted upstream setting `values:valkey: extraVolumeMounts`
- unaccounted upstream setting `values:valkey: extraVolumes`
- unaccounted upstream setting `values:valkey: fullnameOverride`
- unaccounted upstream setting `values:valkey: global.imagePullSecrets`
- unaccounted upstream setting `values:valkey: global.imageRegistry`
- unaccounted upstream setting `values:valkey: image.pullPolicy`
- unaccounted upstream setting `values:valkey: initResources`
- unaccounted upstream setting `values:valkey: metrics.exporter.args`
- unaccounted upstream setting `values:valkey: metrics.exporter.command`
- unaccounted upstream setting `values:valkey: metrics.exporter.extraEnvs`
- unaccounted upstream setting `values:valkey: metrics.exporter.extraExporterSecrets`
- unaccounted upstream setting `values:valkey: metrics.exporter.extraVolumeMounts`
- unaccounted upstream setting `values:valkey: metrics.exporter.image.pullPolicy`
- unaccounted upstream setting `values:valkey: metrics.exporter.image.registry`
- unaccounted upstream setting `values:valkey: metrics.exporter.image.repository`
- unaccounted upstream setting `values:valkey: metrics.exporter.image.tag`
- unaccounted upstream setting `values:valkey: metrics.exporter.port`
- unaccounted upstream setting `values:valkey: metrics.exporter.resources`
- unaccounted upstream setting `values:valkey: metrics.exporter.securityContext`
- unaccounted upstream setting `values:valkey: metrics.podMonitor.additionalLabels`
- unaccounted upstream setting `values:valkey: metrics.podMonitor.annotations`
- unaccounted upstream setting `values:valkey: metrics.podMonitor.enabled`
- unaccounted upstream setting `values:valkey: metrics.podMonitor.extraLabels`
- unaccounted upstream setting `values:valkey: metrics.podMonitor.honorLabels`
- unaccounted upstream setting `values:valkey: metrics.podMonitor.interval`

and 122 more — run `planton provider-parity --provider kubernetes --kind KubernetesValkey`

</details>

<details><summary>KubernetesVelero — 219 gaps</summary>

- unaccounted upstream setting `values:velero: affinity`
- unaccounted upstream setting `values:velero: annotations`
- unaccounted upstream setting `values:velero: backupsEnabled`
- unaccounted upstream setting `values:velero: cleanUpCRDs`
- unaccounted upstream setting `values:velero: configMaps`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.accessMode`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.annotations`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.backupSyncPeriod`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.bucket`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.caCert`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.config`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.credential`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.default`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.name`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.prefix`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.provider`
- unaccounted upstream setting `values:velero: configuration.backupStorageLocation.validationFrequency`
- unaccounted upstream setting `values:velero: configuration.extraArgs`
- unaccounted upstream setting `values:velero: configuration.extraEnvVars`
- unaccounted upstream setting `values:velero: configuration.namespace`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.latestJobsCount`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.limits.cpu`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.limits.memory`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.keepLatestMaintenanceJobs`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.loadAffinity.nodeSelector`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.podResources.cpuLimit`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.podResources.cpuRequest`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.podResources.memoryLimit`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.podResources.memoryRequest`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.global.priorityClassName`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.name`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.repositories.keepLatestMaintenanceJobs`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.repositories.loadAffinity.nodeSelector`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.repositories.podResources.cpuLimit`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.repositories.podResources.cpuRequest`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.repositories.podResources.memoryLimit`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.repositoryConfigData.repositories.podResources.memoryRequest`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.requests.cpu`
- unaccounted upstream setting `values:velero: configuration.repositoryMaintenanceJob.requests.memory`
- unaccounted upstream setting `values:velero: configuration.volumeSnapshotLocation.annotations`
- unaccounted upstream setting `values:velero: configuration.volumeSnapshotLocation.config`
- unaccounted upstream setting `values:velero: configuration.volumeSnapshotLocation.credential`
- unaccounted upstream setting `values:velero: configuration.volumeSnapshotLocation.name`
- unaccounted upstream setting `values:velero: configuration.volumeSnapshotLocation.provider`
- unaccounted upstream setting `values:velero: containerSecurityContext`
- unaccounted upstream setting `values:velero: credentials.existingSecret`
- unaccounted upstream setting `values:velero: credentials.extraEnvVars`
- unaccounted upstream setting `values:velero: credentials.extraSecretRef`
- unaccounted upstream setting `values:velero: credentials.name`
- unaccounted upstream setting `values:velero: credentials.secretContents`

and 169 more — run `planton provider-parity --provider kubernetes --kind KubernetesVelero`

</details>

## Not measured yet

Kinds whose upstream definition the accounting cannot name yet, each
with what would make it measurable.

| Kind | Why it is not measured |
|---|---|
| KubernetesAgentSandboxController | installs the definitions other kinds are measured against (bundle:https://github.com/kubernetes-sigs/agent-sandbox/releases/download/{{version}}/sandbox.yaml@v1.0.7); its own settings configure upstream's release manifests, which publish no schema to measure them against |
| KubernetesAgentSubstrate | installs the definitions other kinds are measured against (bundle:https://raw.githubusercontent.com/agent-substrate/substrate/{{version}}/manifests/ate-install/generated/ate.dev_csidriverconfigs.yaml@v1.0.1, bundle:https://raw.githubusercontent.com/agent-substrate/substrate/{{version}}/manifests/ate-install/generated/ate.dev_sandboxconfigs.yaml@v1.0.1, bundle:https://raw.githubusercontent.com/agent-substrate/substrate/{{version}}/manifests/ate-install/generated/ate.dev_workerpools.yaml@v1.0.1); its own settings configure upstream's release manifests, which publish no schema to measure them against |
| KubernetesCertificate | the module renders custom resources (cert-manager.io/v1) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it; its prerequisites (KubernetesCertManager) install them |
| KubernetesClickHouse | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (clickhouse-keeper.altinity.com/v1, clickhouse.altinity.com/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesAltinityOperator) install them |
| KubernetesClusterIssuer | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (cert-manager.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesCertManager) install them |
| KubernetesClusterSecretStore | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (external-secrets.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesExternalSecretsOperator) install them |
| KubernetesConfigMap | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesExternalSecret | the module renders custom resources (external-secrets.io/v1) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it; its prerequisites (KubernetesExternalSecretsOperator) install them |
| KubernetesFlagdFlagFile | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesFlinkDeployment | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (flink.apache.org/v1beta1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesFlinkOperator) install them |
| KubernetesGatewayApiCrds | installs upstream's release manifests, which it downloads (data "http"): the definitions they carry are measured where they are used, by the kinds that render them, and the kind's own settings configure the manifests, which publish no schema to measure them against |
| KubernetesGoFeatureFlagFlagFile | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesHorizontalPodAutoscaler | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesIngress | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesIssuer | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (cert-manager.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesCertManager) install them |
| KubernetesIstioBaseCrds | installs upstream's release manifests, which it downloads (data "http"): the definitions they carry are measured where they are used, by the kinds that render them, and the kind's own settings configure the manifests, which publish no schema to measure them against |
| KubernetesKafka | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (kafka.strimzi.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesStrimziKafkaOperator) install them |
| KubernetesKafkaConnect | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (kafka.strimzi.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesKafka) install them |
| KubernetesKafkaConnector | the module renders custom resources (kafka.strimzi.io/v1) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it; its prerequisites (KubernetesKafkaConnect) install them |
| KubernetesKafkaMirrorMaker2 | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (kafka.strimzi.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesKafka) install them |
| KubernetesKafkaTopic | the module renders custom resources (kafka.strimzi.io/v1) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it; its prerequisites (KubernetesKafka) install them |
| KubernetesKafkaUser | the module renders custom resources (kafka.strimzi.io/v1) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it; its prerequisites (KubernetesKafka) install them |
| KubernetesKeycloak | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (k8s.keycloak.org/v2beta1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesKeycloakOperator, KubernetesPostgres) install them |
| KubernetesKeycloakOperator | installs upstream's release manifests, which it downloads (data "http"): the definitions they carry are measured where they are used, by the kinds that render them, and the kind's own settings configure the manifests, which publish no schema to measure them against |
| KubernetesManifest | the module applies manifests the spec supplies (or whose apiVersion it computes), so which definitions they use is the user's choice and none can be read from the module |
| KubernetesMysql | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (pxc.percona.com/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesPerconaMysqlOperator) install them |
| KubernetesNamespace | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesNetworkPolicy | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesOpenSearch | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (opensearch.opster.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesOpenSearchOperator) install them |
| KubernetesOtelCollector | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (opentelemetry.io/v1beta1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesOtelOperator) install them |
| KubernetesPersistentVolumeClaim | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesPlantonPlatform | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (planton.ai/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesPlantonOperator) install them |
| KubernetesPodDisruptionBudget | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesPostgres | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (barmancloud.cnpg.io/v1, postgresql.cnpg.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesCloudNativePgOperator) install them |
| KubernetesPriorityClass | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesRabbitMq | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (rabbitmq.com/v1beta1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesRabbitMqOperator) install them |
| KubernetesRabbitMqOperator | installs upstream's release manifests, which it downloads (data "http"): the definitions they carry are measured where they are used, by the kinds that render them, and the kind's own settings configure the manifests, which publish no schema to measure them against |
| KubernetesRayCluster | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (ray.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesKubeRayOperator) install them |
| KubernetesRbac | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesResourceQuota | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesSecret | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesSecretStore | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (external-secrets.io/v1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesExternalSecretsOperator) install them |
| KubernetesService | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesServiceAccount | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesSolr | the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (solr.apache.org/v1beta1) that no kubernetes_manifest_projection ties to an upstream definition; its prerequisites (KubernetesSolrOperator) install them |
| KubernetesStorageClass | no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet |
| KubernetesTekton | the module renders custom resources (operator.tekton.dev/v1alpha1) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it; its prerequisites (KubernetesTektonOperator) install them |
| KubernetesTektonOperator | installs upstream's release manifests, which it downloads (data "http"): the definitions they carry are measured where they are used, by the kinds that render them, and the kind's own settings configure the manifests, which publish no schema to measure them against |
