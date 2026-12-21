# Real-Cluster E2E Batches

Some Kubernetes E2E assertions need cloud fabric no local kind cluster can
provide: cloud load balancers, IRSA identity hops, snapshot-capable CSI
storage, real node autoscaling. Those scenarios carry a real-cluster value in
the `planton.dev/e2e-cluster-profile` annotation (e.g. `aws-eks`) — they skip
with a reason on local runs and execute against a batch-provisioned real
cluster through the harness's external-cluster lane.

## Lane contract

```bash
# 1. Provision the batch cluster + IRSA roles + batch test resources:
./aws-eks/bootstrap.sh

# 2. Source the generated env file (lane selection + identifier exports):
source ~/.planton-e2e/planton-e2e-eks/env.sh

# 3. Run targeted per-kind lanes (NEVER tier-wide sweeps):
go test -tags=e2e -timeout=30m -v -count=1 -run 'Test.*KubernetesVelero_' ./e2e/

# 4. Tear down and verify zero residue:
./aws-eks/teardown.sh && ./aws-eks/audit.sh
```

The env file exports two kinds of variables:

- **Lane selection** — `PLANTON_E2E_KUBECONFIG` (adopts the external cluster)
  and `PLANTON_E2E_CLUSTER_PROFILE` (declares what the cluster IS, so
  profile-annotated scenarios are matched rather than assumed; a `cilium-cni`
  scenario can never run onto an EKS batch cluster by accident).
- **Batch identifiers** — `PLANTON_E2E_*` values (IRSA role ARNs, bucket,
  queue, zone id) that scenario manifests reference through
  `${E2E_ENV:PLANTON_E2E_*}` tokens. Committed manifests stay honest: they
  never hardcode one test account's identifiers.

## Why targeted invocations

Kind-level create/verify/destroy is identical to the kind lanes; only
the cluster outlives the run. Run one kind's entrypoints at a time:
capacity managers (Karpenter, ClusterAutoscaler) must never overlap, and a
tier-wide sweep wastes the batch on kinds already proven on kind.

## aws-eks batch

| Asset | Purpose |
|---|---|
| `cluster.eksctl.yaml` | Cluster shape: system + tainted `ca-scale` (min-0) node groups, OIDC, EBS CSI + snapshot-controller addons, Karpenter node-role identity mapping |
| `karpenter-prerequisites.cloudformation.yaml` | Node role, controller policies, interruption SQS queue — vendored from the pinned upstream Karpenter getting-started template |
| `bootstrap.sh` | Stack + cluster + discovery tags + IRSA roles + zone/secret/bucket/queue + storage classes + env file |
| `storage.yaml` | gp3 StorageClass + VolumeSnapshotClass (CSI snapshot lanes) |
| `teardown.sh` | Deletes everything, handling the non-obvious residues (zone records, bucket objects, tagged snapshots) |
| `audit.sh` | Enumerates every resource class by tag/name; fails on any survivor |

IRSA trust policies bind to each chart's **rendered** ServiceAccount name
(documented in the modules' `vars.go`/`locals.go`): `kube-system/karpenter`,
`cluster-autoscaler/cluster-autoscaler-aws-cluster-autoscaler`,
`velero/velero-server`, `keda/keda-operator`, plus the scenario-named
external-dns SA and the ESO store fixture's ServiceAccount. Renaming a
scenario that owns one of these means updating `bootstrap.sh` to match.

## gcp-gke batch

Runs against an EXISTING GKE cluster with Workload Identity (the batch never
creates or deletes the cluster). Everything the lanes need beside the cluster
is created FROM THE CATALOG through the CLI's set lane — one dependency-ordered
`planton apply -f <dir>` over the rendered manifests, references resolved
between them exactly as an Infra Chart would — so the batch is itself a proof
that the resource set the guides document composes.

| Asset | Purpose |
|---|---|
| `manifests/01-backup-identities.yaml` | Four `GcpServiceAccount`s: the keyless identities the Postgres pods, the MongoDB backup agents, the Percona MongoDB operator and the OpenBao backup job assume |
| `manifests/02-workload-identity.yaml` | `GcpGkeWorkloadIdentityBinding`s for the Postgres source and recovery clusters (KSA = cluster name), the OpenBao source and target backup jobs (KSA = `<vault>-backup`), the MongoDB lanes' backup ServiceAccount (`e2e-mdb-gke/e2e-mdb-gke-backup`) and the Percona operator's own (`psmdb-operator-system/e2e-psmdb-op-for-mongodb-psmdb-operator`, the operator kind's outputs). The MongoDB lanes that back up or restore keylessly install that operator through the substitute `catalog/kubernetes/kubernetesmongodbrestore/e2e/prerequisites/kubernetesperconamongooperator.gke.yaml`, which carries its workload identity: the operator reads the bucket to check a backup before a restore and to delete a backup's data |
| `manifests/03-backup-bucket.yaml` | The GCS `GcpGcsBucket`, every backup identity granted `objectAdmin` AND `legacyBucketReader` |
| `manifests/04-r2-backup-store.yaml` | The Cloudflare R2 side: a `CloudflareR2Bucket` and a `CloudflareAccountApiToken` scoped to it with `Workers R2 Storage Bucket Item Write` — the `r2` arms archive here |
| `manifests/05-openbao-unseal.yaml` | The OpenBao seal set: the server identity `GcpServiceAccount`, its bindings on both vaults' ServiceAccounts (KSA = vault name), a `GcpKmsKeyRing` (permanent by GCP design, fixed name), a `GcpKmsKey` named by the bootstrap's batch id (a destroyed key's name is never reusable), and the two `GcpKmsKeyIamMember`s a seal needs — `cryptoKeyEncrypterDecrypter` to use the key and `cloudkms.viewer` to read it (the server checks the key exists when it configures its seal at start) |
| `manifests/06-langfuse-gcs.yaml` | Langfuse's keyless storage set: its own `GcpServiceAccount`, a `GcpGkeWorkloadIdentityBinding` on the scenario's ServiceAccount (`e2e-langfuse/e2e-lf-gke`, KSA = resource name) and its own `GcpGcsBucket` with `objectAdmin` -- the bucket Langfuse's native GCS driver writes events to through Application Default Credentials |
| `manifests/07-agent-substrate-gcs.yaml` | Agent Substrate's keyless snapshot set: one `GcpServiceAccount` each for the node agent and the API server, their `GcpGkeWorkloadIdentityBinding`s on upstream's own ServiceAccounts (`ate-system/atelet`, `ate-system/ate-api-server`), and the control plane's `GcpGcsBucket` granting both `objectAdmin` and `bucketViewer`. The Agent Substrate lane also needs the cluster to serve the pod-certificate and cluster-trust-bundle APIs (`certificates.k8s.io` PodCertificateRequest and ClusterTrustBundle): on GKE, a version that serves them or a cluster created with them enabled |
| `bootstrap.sh` | Renders the placeholders (plus the per-bootstrap `PLANTON_E2E_GKE_BATCH_ID`, reused on re-runs), adopts the permanent KMS key ring back into its node's state when a previous batch left it in the project (its teardown is an abandon, so the next bootstrap's create would 409), applies the set, reads the R2 token's S3 pair from the set lane's node state, writes the kubeconfig and `env.sh` (mode 600) |
| `teardown.sh` | Empties the R2 bucket over the S3 API (R2 refuses to delete a non-empty bucket), then destroys every node in reverse order from its set-lane workspace — the KMS ring's destroy is an abandon by GCP design |
| `audit.sh` | Enumerates the GCP and Cloudflare resource classes; fails on any survivor, and asserts the KMS residue GCP leaves by design is in its expected shape (ring present, no enabled version left on this batch's key) |

Inputs: `GCP_PROJECT_ID`, `GCP_REGION`, `KUBE_CONTEXT`, `CLOUDFLARE_API_TOKEN`
(with `Workers R2 Storage Write` and `Account API Tokens Write`), and
`CLOUDFLARE_ACCOUNT_ID`; the engines read their credentials ambiently (ADC for
GCP, the Cloudflare token for Cloudflare). Run the scripts with the shell's
`KUBECONFIG` unset (`env -u KUBECONFIG ./gcp-gke/bootstrap.sh`): the batch
writes its own kubeconfig and an inherited one changes what the lanes target.

```bash
env -u KUBECONFIG ./gcp-gke/bootstrap.sh
source ~/.planton-e2e/planton-e2e-gke/env.sh
go test -tags=e2e -timeout=60m -v -count=1 -run 'TestKubernetesPostgres_' ./e2e/
go test -tags=e2e -timeout=60m -v -count=1 -run 'TestKubernetesMongodb(Restore|Backup)?_' ./e2e/
go test -tags=e2e -timeout=90m -v -count=1 -run 'TestKubernetesOpenBao_' ./e2e/
./gcp-gke/teardown.sh && ./gcp-gke/audit.sh
```

The env file publishes `PLANTON_E2E_GKE_*`: the GCS bucket, the backup
identities' emails (`_MONGO_BACKUP_GSA`, `_MONGO_OPERATOR_GSA` among them), the R2 side (`_R2_ACCOUNT_ID`, `_R2_BUCKET`,
`_R2_JURISDICTION`, `_R2_ACCESS_KEY_ID`, `_R2_SECRET_ACCESS_KEY`), and the
OpenBao seal set (`_OPENBAO_BACKUP_GSA`, `_OPENBAO_UNSEAL_GSA`,
`_OPENBAO_KEY_RING`, `_OPENBAO_CRYPTO_KEY`, `_BATCH_ID`). The set lane
deploys the Cloudflare nodes from the PUBLISHED module, so `bootstrap.sh`
derives the token's S3 pair itself (Cloudflare's rule: the token id, and the
SHA-256 of the token value) — the same pair the token kind exports as
`r2_access_key_id` / `r2_secret_access_key`.
