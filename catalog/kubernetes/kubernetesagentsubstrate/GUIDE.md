# KubernetesAgentSubstrate Guide

The judgment this guide carries: this kind is the one Agent Substrate control plane on a cluster. It installs upstream's own release the way upstream's installer composes it, generates the secrets upstream's installer generates, and refuses the things that do irreversible damage: taking over someone else's installation, starting a new minor release on an older one's data, and installing a release whose shape this catalog does not know.

## One per cluster, in fixed namespaces

Everything installs into `ate-system`, and the pod-certificate controller into `podcertificate-controller-system`, with upstream's own resource names. The namespace is not a field because upstream bakes it in three times: in the manifests, in the API's server name (`api.ate-system.svc`) and in its token audience. Who owns `ate-system` is a choice, as for the agent-sandbox controller:

- **`createNamespace: true`** — this resource creates it and deletes it on destroy.
- **A KubernetesNamespace named `ate-system`**, referenced from `namespace` — right when a Secret this kind reads must be there first: the S3 access key, an external database's connection strings, image pull secrets.

`podcertificate-controller-system` holds only the pod-certificate controller and three of the CA pools, so it is always this resource's. The deploy refuses a namespace that is missing while another resource owns it, one someone else created while this resource would create it, and turning `createNamespace` off on a live installation.

## The cluster it needs

Substrate's components authenticate each other with certificates that Kubernetes itself issues, through the PodCertificateRequest and ClusterTrustBundle APIs, signed by Substrate's own pod-certificate controller. A cluster without those APIs cannot run any of it.

- **GKE** — version 1.36 created with `k8sBetaApis` enabling `certificates.k8s.io/v1beta1/podcertificaterequests` and `clustertrustbundles`, or 1.37. They can only be enabled at cluster creation.
- **Other clusters** — Kubernetes 1.37 with the `ClusterTrustBundle`, `ClusterTrustBundleProjection` and `PodCertificateRequest` feature gates and the `certificates.k8s.io/v1beta1` API, as Substrate's own kind clusters run.

The network must enforce NetworkPolicy: every pod in `ate-system` is behind a default-deny ingress policy, with allowances for exactly the paths the components use. A caller reaches the API only from a namespace labelled `ate.dev/api-access=true` (the `api_access_namespace_label` output).

## Who may call

Two doors, each closed to anyone the spec does not name:

- **The API** authorizes every call. A caller authenticates with its service-account token or its pod certificate, and reaches an atespace only through an access policy. `apiServer.authorization.bootstrapOwners` names the principals that always own everything, which is how the first owner gets in: name the service account your product calls the API as. Left empty, it is upstream's `system:serviceaccount:ate-system:ate-client`, which only someone who can create that service account in `ate-system` can act as.
- **The router** carries requests to agents only from the workloads `router.allowedClientSpiffeIds` names, by the SPIFFE ID of the pod certificate they present (`spiffe://cluster.local/ns/<namespace>/sa/<service-account>`, from the signer the `router_client_signer_name` output names) at the `router_tls_endpoint` output. Either dataplane serves nothing else (agentgateway through upstream's static-mTLS component), so it needs at least one client.

Both doors serve certificates from Substrate's service-DNS signer, so a caller trusts that signer's bundle. Project it into the caller's pod by signer and label, as Substrate's own workloads do: a `clusterTrustBundle` source with `signerName` set to the `api_trust_bundle_signer` output and `labelSelector` `podcert.ate.dev/canarying: live`. Never by its name (`api_trust_bundle_name`): a kubelet keeps serving a by-name projection the first content it read, so after a reinstall a caller projecting it by name still trusts the previous install's root and every call fails verification, while a projection by signer follows the bundle at once.

The identity server publishes the keys agent tokens are signed with at the actor-JWT issuer (`https://idp.ate-system.svc` unless `apiServer.actorJwt.issuer` names your own host), so a service verifies a token an agent presents without calling the API. The issuer is a host, with no path, because the identity server serves the discovery document at its root.

## The platform

`platform.gke` and `platform.generic` decide three things.

**Whose tokens the API trusts.** The API server authenticates a caller by its Kubernetes service-account token, so it must know the cluster's token issuer. On GKE that is the cluster's own (`https://container.googleapis.com/v1/projects/<p>/locations/<l>/clusters/<c>`), derived from `clusterId`. Elsewhere, `serviceAccountIssuer` names it; read it with `kubectl get --raw /.well-known/openid-configuration`. For the two in-cluster forms (`https://kubernetes.default.svc` and its `.cluster.local` sibling, which kind and kubeadm clusters use), the API server verifies tokens against the cluster itself, as upstream's installer arranges.

**The GKE-only pieces.** GKE keeps the router's Managed Service for Prometheus `PodMonitoring`, and the node agent's mount of GKE's image credential provider, which lets agents pull private Artifact Registry images with the node's identity. Elsewhere both are left out, exactly as upstream's kind overlay leaves them out.

**Keyless access.** GCS storage and Cloud SQL authenticate through GKE Workload Identity, so they need `platform.gke`; the spec refuses them elsewhere. `apiServerServiceAccount` and `nodeAgentServiceAccount` name the Google service accounts the two components act as (the annotation on their Kubernetes service accounts). Leave them empty to grant the roles to each Kubernetes service account's own Workload Identity principal instead, which is upstream's own setup. With GCS, `snapshotTransferServiceAccount` names a third account, which every snapshot transfer runs as (below).

## The database

The API server keeps every atespace, template, actor and policy in PostgreSQL, through two pools: an owner pool that runs schema migrations at every start, and a read/write pool that serves requests. Each assumes a NOLOGIN role, so the login users can be anything that may assume them.

- **Bundled** — upstream's PostgreSQL 18 StatefulSet. The API server connects with client certificates the pod-certificate controller issues; no password exists. Upstream's installer runs the setup script (roles, users, schema) by exec after every deploy, which no IaC engine can do, so the database's own start hook runs it instead, with upstream's exact variables, in one transaction (the script is idempotent). The volume (`data-postgres-0`, 500Gi by default) is created by the StatefulSet and outlives a destroy while another resource owns `ate-system`; with `createNamespace: true` the destroy deletes the namespace, and the volume with it.
- **External** — your PostgreSQL. Run upstream's `pkg/postgressetup/setup.sql` on it once, then give the connection strings by Secret reference; they reach the API server as environment entries read from your Secret, never copied. A CA certificate for `sslmode=verify-full` goes in `serverCaCertificate`, mounted at `/run/postgres-server-ca/server-ca.pem`.
- **Cloud SQL** — through upstream's Cloud SQL Auth Proxy sidecar. With `iamAuthentication` on (the default), the proxy logs in as the API server's Google service account, keylessly: create the Cloud SQL IAM user named after it, and run the setup script once. With it off, give a password connection string by Secret reference.

Changing a database setting rolls the API server: its pod template carries upstream's own environment digest.

## Storage

Snapshots of suspended agents, and the sandbox runtime files every node downloads, move through an object-storage sidecar beside the API server and on every node.

- **GCS** — the bucket, keyless through Workload Identity. Every snapshot moves as one transfer service account (`platform.gke.snapshotTransferServiceAccount`): the API server impersonates it and hands each node agent a token narrowed to the one agent it moves, so a node can never read another agent's snapshots. Grants:
  - the API server's account: `storage.objectAdmin` and `storage.bucketViewer` on the bucket, and `roles/iam.serviceAccountTokenCreator` on the transfer account (a GcpServiceAccountIamMember);
  - the transfer account: `storage.objectAdmin` and `storage.bucketViewer` on the bucket;
  - the node agent's account: nothing on the bucket; `artifactregistry.reader` on the project for private agent images, and, for microVM workers, `storage.objectViewer` on the asset bucket holding their guest kernels and images (upstream names it `<snapshot-bucket>-assets`). A gVisor-only install needs no asset bucket: gVisor's releases come from the public `gs://gvisor`.
- **S3-compatible** — the endpoint, bucket, region and path style, and a Secret in `ate-system` holding the access key (Kubernetes reads a Secret only from the pod's own namespace). SeaweedFS and MinIO need path-style addressing, the default.

Snapshots land under the bucket's root, or under `storage.snapshotPrefix` for a bucket shared with other data or installations. That location, the `storage_location` output, is the API server's: every agent's snapshots go there, and an actor template names another only with the `PerTemplateSnapshotLocation` preview gate.

## The generated secrets

Upstream's installer creates five certificate authorities, and a signing key for the JWTs the API server mints for agents:

| Pool | Namespace | Key | What it signs |
|------|-----------|-----|---------------|
| `service-dns-ca-pool` | `podcertificate-controller-system` | Ed25519 | every in-cluster Substrate service's serving certificate |
| `pod-identity-ca-pool` | `podcertificate-controller-system` | Ed25519 | every component's SPIFFE client certificate |
| `postgres-ca-pool` | `podcertificate-controller-system` | Ed25519 | the bundled database's client certificates |
| `actor-id-ca-pool` | `ate-system` | ECDSA P-256 | agent identity certificates (P-256 because relying parties outside the cluster trust this root) |
| `egress-mitm-ca-pool` | `ate-system` | ECDSA P-256 | the short-lived certificates that intercept agents' https traffic |
| `actor-id-jwt-pool` | `ate-system` | ES256 or RS256 | agent identity tokens |

The module generates each with the TLS provider, both engines alike, and writes them in upstream's exact pool format. It also applies the ClusterTrustBundle each pod-certificate pool's root is published under, before the controller and every workload: a bundle is cluster-scoped and outlives a destroy, so a reinstall would otherwise start its components against the previous install's roots, and the router would refuse every client. The object is the controller's own, so the controller leaves it as it is, and a destroy removes it, as upstream's installer does. Both engines' pools are parsed by upstream's own parsers in a test. They live in the deployment's state: a re-apply never replaces them, and a destroy does, like an upstream reinstall.

Two choices differ from upstream's installer, both on purpose:

- **Ten-year authorities, not one.** Every connection that chains to an expired root fails, so an upstream install stops working on day 366. Worse, the TLS provider would replace an expired root on the next apply, rotating trust out from under every certificate already issued. Ten years is the kubeadm convention for self-managed roots; the certificates under them last 24 hours (pod certificates) or 15 minutes (interception). Rotating an authority with overlap, which the pool format allows, is not offered by upstream yet.
- **The token key's ID.** Upstream names the key by hashing its public key's DER; Terraform hashes only text, so both engines name it by hashing the public key's PEM, in the same base64url form. Upstream accepts any ID, and the published key set carries whatever ID the pool names. Changing `actorJwt.algorithm` replaces the key, so tokens signed with the old one stop verifying.

The identity server publishes the pool's public key set through OIDC discovery, and the API server's credential exchange fetches it from there to verify agent tokens, so nothing beside the pool is stored. A custom `actorJwt.issuer` must therefore answer OIDC discovery from inside the API server's pod, over a certificate that verifies against the system roots or Substrate's service-DNS trust bundle: one that does not stops the exchange sidecar at start.

## Settings that take effect

The API server reads its authentication file once, the credential provider reads its namespace policy once, and every component reads the OpenTelemetry settings once. Upstream's installer also writes the authentication file and the policy only on first install, so later edits silently do nothing. This kind reconciles both from the spec, and each workload's pod template carries a digest of the configuration it reads, so a change rolls exactly the workloads that read it. The API server's configuration file (`ate-api-config`, which carries its log level) is read at start too, so a change to it rolls the API server, as upstream's installer does. Edits made by hand to these ConfigMaps are replaced on the next apply.

## The version

`version` picks the Agent Substrate release to install, any release upstream publishes, and defaults to v1.0.1.

The modules install straight from what upstream publishes: the tag's own manifests (`manifests/ate-install/`), resource definitions (`manifests/ate-install/generated/`) and database setup script (`pkg/postgressetup/setup.sql`), read from `raw.githubusercontent.com` at deploy time, and every image upstream's manifests name pinned by the digest `ghcr.io` serves for the tag, as upstream's own installer pins them. Nothing is copied or republished.

**Most new upstream releases need nothing from Planton:** set `version` to one. Both v1.0.1 and v1.1.0 are proven, fresh and moving from one to the other. The catalog changes only when upstream changes what the modules read or edit: a file moves, a resource definition is added or dropped, an object, container or patch target the modules edit is renamed, or a flag they set is removed. A release that moved a file, added a definition the modules do not know, named an image by a placeholder they do not know, or does not publish an image is refused before this resource changes anything. The refusal comes when this resource deploys: `planton infra stack plan` compares declarations and does not run the module, so resources ahead of it in a stack have already applied. For example:

- **Observed:** Agent Substrate v1.2.0 has no manifests/ate-install/components/cordon-system-infra-components/kustomization.yaml.
- **Meaning:** v1.2.0 is not a release upstream published, or upstream moved a file this module's composition reads.
- **Next step:** set spec.version to a published release, or leave it empty for v1.0.1; a published release that moved this file needs a catalog update.

A release that removes a flag the modules set fails the component's rollout instead, since nothing short of running it shows that. The resource definitions are the release's own, so a release that changes them installs its changes, and one that drops a definition installs without it (v1.1 dropped CSIDriverConfig); a rollback one minor back restores that release's definitions, as upstream's rollback does (`docs/guides/upgrade.md`).

**Adopting a new release:**
1. Set `version` and apply: the control plane moves in place, either way between releases of a minor.
2. Redeploy your worker pools: a pool takes its worker image from this resource's outputs when it deploys, so its workers run the new release's image only after its next deploy. Upstream's rolling order (`docs/guides/upgrade.md`: the pod-certificate controller, then each node's agent, then the workers, then the system bundle) is what an upgrade of a busy cluster follows.
3. If you pull images from your own mirror (`imageRegistry`), copy the new release's images there first.

## Upgrades

Upstream's policy: the API server migrates its database schema irreversibly on its first start, so from 1.0 a release moves one minor at a time, and a rollback goes back at most one; a new major is a reinstall, and so was every minor before 1.0 (upstream squashed its migrations up to v0.6.0, so a v0.x database cannot be upgraded to v1.0). Patch releases are always free. Upstream writes no version marker and checks nothing, so the module stamps two:

- the installed release, on the API server Deployment;
- the minor that wrote the bundled database, on its volume, which carries it past a destroy.

An apply that breaks the policy stops before this resource changes anything:

- **Observed:** Deployment ate-system/ate-api-server records Agent Substrate v0.6.0 on this cluster, and this KubernetesAgentSubstrate installs v1.0.1.
- **Meaning:** Agent Substrate does not move from v0.6.0 to v1.0.1 in place: before 1.0 every minor release is a reinstall.
- **Next step:** back up what you need, destroy this resource, clear the database it used (`kubectl -n ate-system delete pvc data-postgres-0` for the bundled one, or drop the schema of an external one), replace every node that ran v0.6.0, and apply again; or set `version` back to the installed release.

When this catalog later composes a new shape, an installation of the old one is re-applied from it only when the upgrade rule allows the move: the next minor from 1.0 moves in place, while a skipped minor, a new major or a release before 1.0 is a reinstall.

**The kept definitions move too.** From v1.0.0 Substrate serves WorkerPool, SandboxConfig and CSIDriverConfig at `ate.dev/v1` only, and Kubernetes refuses a definition that drops a version objects are stored at. So a reinstall from a release before 1.0 also deletes the definitions it kept (`kubectl delete crd workerpools.ate.dev sandboxconfigs.ate.dev csidriverconfigs.ate.dev`, which deletes every worker pool and sandbox config), and redeploys its worker pools, sandbox configs and CSI driver configs after; the deploy refuses with that step, by name, while one is still stored at the old version.

**Moving to v1.1 leaves CSIDriverConfig behind.** v1.1 keeps CSI drivers in Substrate's own database and no longer carries the CSIDriverConfig definition. The move leaves the old definition and its objects on the cluster, unused, because a rollback to v1.0 reads them. Once you no longer plan to roll back, delete it:

```shell
kubectl delete crd csidriverconfigs.ate.dev
```

With `crds.keepOnUninstall: false` the move deletes the definition and every CSIDriverConfig itself. The engines act on the setting as it stood after the last apply, so to change it, apply that change alone before you move. If your agents use external volumes, a preview feature, read upstream's upgrade guide first: it asks you to delete the agents that hold them before the move and to register each driver again after it.

**Workers restart twice on the move to v1.1.** The new controller changes the worker's pod, so every pool rolls when the control plane moves, and rolls again when you redeploy the pool for the new worker image.

**Nodes keep state of their own.** Each node agent keeps its image cache, its sandbox runtime files and its actors' working state under `/var/lib/ate` on the node's disk, and that outlives a destroy. A new minor can change its layout: v0.6.0's node agent refused v0.5.0's image cache. Clearing `/var/lib/ate` brings the node agent back but is not enough, since the sandbox runtime can still fail to start the template sandbox on that node. So a reinstall across minors replaces every node the old release ran on: cordon it, drain it, and delete it from its node pool, which brings up fresh nodes. A patch keeps the layout, so a patch never needs it.

The volume stamp catches the quieter case: a destroy that left the bundled database's volume behind, followed by an apply of a newer minor. An external or Cloud SQL database's schema version lives inside the database, out of the module's sight; clear it yourself when moving across a minor.

## Destroying it

Destroy runs in reverse: the default SandboxConfig first, while the controller that clears its finalizer still runs, then the control plane, then the namespaces. The definitions are kept unless `crds.keepOnUninstall` is false, so worker pools survive, stopped until a control plane returns. Destroy worker pools before the control plane: a worker pool that still runs `gvisor-default` holds that SandboxConfig in deletion until the pool goes. A KubernetesAgentSubstrateWorkerPool that takes its worker image from this resource's outputs is ordered after it, so a combined destroy removes the pool first and never waits.

## Pulling from a mirror

`imageRegistry` replaces the registry part of every image the install runs, keeping each path, tag and digest, so a mirror must copy images byte for byte. A Docker Hub name without a registry (`postgres:18-alpine`) is read the way container runtimes read it, `docker.io/library/postgres:18-alpine`. Upstream's Substrate images live at `ghcr.io/agent-substrate/substrate/<image>`, so a mirror holds them at `<registry>/agent-substrate/substrate/<image>` (`crane copy` keeps the digest). The worker-image outputs follow the mirror. Upstream's Cloud SQL proxy is its one image pinned by tag alone.

## Parity accounting

Built for 100% parity with every setting upstream's installer and its components offer at v1.0.1. The settings v1.1 added are not here yet; a v1.1 install runs them at upstream's defaults. A setting left unset keeps upstream's value: the module writes a flag only when it differs from upstream's default, except the three upstream's installer always writes (the API server's bootstrap owners, the identity server's issuer, the Envoy router's allowed clients).

### Installer settings

| Upstream setting | Spec field |
|------------------|------------|
| `namespace` | `namespace` (fixed: upstream's deploy refuses any other) |
| `kindCluster.enabled` | `platform.generic` (the kind overlay's GKE-only removals) |
| `gcp.projectID`, `gcp.clusterLocation`, `gcp.clusterName` | `platform.gke.clusterId` (the issuer derivation; the installer's `gcloud` credential fetch is the provider connection's job) |
| `ateapi.expectedJWTIssuer` | `platform.generic.serviceAccountIssuer`, or derived on GKE |
| `actorJWT.algorithm`, `actorJWT.issuer` | `apiServer.actorJwt.algorithm`, `.issuer` (the identity server serves it) |
| `ateapi.authz.bootstrapOwners`, `ateapi.logLevel` | `apiServer.authorization.bootstrapOwners`, `apiServer.logLevel` (the configuration file's) |
| `ateapi.postgres.readWrite.connectionString`, `owner.connectionString` | `database.external` / `database.cloudSql` `readWriteConnectionString`, `ownerConnectionString` (Secret references) |
| `ateapi.postgres.readWrite.role`, `owner.role`, `schema` | `database.external.roles` / `database.cloudSql.roles` |
| `ateapi.postgres.poolMaxConns` | `database.poolMaxConnections` |
| `ateapi.postgres.serverCAFile` | `database.external.serverCaCertificate` |
| `ateapi.postgres.storageClass` | `database.bundled.storageClass` |
| `ateapi.postgres.cloudsql.instance`, `.iamAuth`, `.ipType`, `.gsa` | `database.cloudSql.instanceConnectionName`, `.iamAuthentication`, `.ipType`, and `platform.gke.apiServerServiceAccount` |
| `storage.bucketName`, `storage.snapshotLocation` | `storage.gcs.bucket` / `storage.s3.bucket` and `storage.snapshotPrefix` (the `storage_location` output) |
| `storage.transferGSAName` | `platform.gke.snapshotTransferServiceAccount` |
| `ingressAllowedSPIFFEIDs` | `router.allowedClientSpiffeIds` |
| `preview` | `previewGates` (written to every component, as the installer writes it) |
| `atenet.dataplane` | `router.dataplane` |
| `atenet.egress.credentialProvider` | `egress.credentialProvider` |
| `atenet.egress.additionalExtprocService` | `egress.additionalExtProcService` |
| `clusterSize` | `clusterSize` |
| `cordonSystemInfraComponents` | `cordonSystemInfraComponents` |
| `podcert.workersPerSigner` | `podCertificates.workersPerSigner` |
| `e2e.envoyConcurrency` | `egress.envoyConcurrency` |
| `otlpEndpoint` | `telemetry.otlpEndpoint` |
| `images.repo`, `images.tag` | `version` (upstream's release, its digests pinned at deploy) and `imageRegistry` |
| `rolloutTimeout` | the engines' own rollout waits |

### Component settings

| Component | Upstream flag or variable | Spec field |
|-----------|---------------------------|------------|
| API server | `--authz-bootstrap-owners`, the configuration file's log level | `apiServer.authorization.bootstrapOwners`, `apiServer.logLevel` |
| API server | `--drain-delay`, `--drain-timeout`, `--template-resync-interval` | `apiServer.drainDelay`, `.drainTimeout`, `.templateResyncInterval` |
| API server | replicas, resources | `apiServer.replicas`, `.resources` |
| Identity server | `--issuer`, `--log-level`, `--drain-grace`, replicas, resources | `apiServer.actorJwt.issuer`, `identityServer.logLevel`, `.drainGrace`, `.replicas`, `.resources` |
| Controller | `--log-level`, `--worker-sync-concurrency` | `controller.logLevel`, `.workerSyncConcurrency` |
| Node agent | `--log-level`, `--actor-stats-poll-interval`, `--drain-delay`, `--drain-timeout` | `nodeAgent.logLevel`, `.actorStatsPollInterval`, `.drainDelay`, `.drainTimeout` |
| Node agent | `--image-cache-gc-period`, `-high-percent`, `-low-percent`, `-max-bytes`, `-min-age`, `-gc-dry-run` | `nodeAgent.imageCache` |
| Node agent | `--snapshot-upload-delay`, `-detach-delay`, `-upload-timeout`, `-upload-est-throughput-mib`, `-upload-workers`, `-detach-workers`, `-report-workers`, `-report-give-up-after` | `nodeAgent.snapshots` |
| Node agent | `--sandbox-asset-cache-min-age`, `--sandbox-asset-fetch-timeout`, `--sandbox-asset-cache-gc-period`, `-max-bytes`, `-gc-dry-run` | `nodeAgent.sandboxAssetCache` |
| Node agent | `--snapshot-cache-dir` (empty turns it off), `--snapshot-cache-min-age`, `-fetch-timeout`, `-gc-period`, `-max-bytes`, `-gc-dry-run` | `nodeAgent.snapshotCache` |
| Node agent | objectstore `--asset-staging-capacity`, `--upload-memory-budget` | `nodeAgent.assetStagingCapacityGib`, `nodeAgent.snapshots.uploadMemoryBudget` |
| Node agent | node selector, tolerations, resources | `nodeAgent.nodeSelector`, `.tolerations`, `.resources` |
| Router | `--log-level`, `--ingress-allowed-spiffe-ids`, `--route-timeout` | `router.logLevel`, `.allowedClientSpiffeIds`, `.routeTimeout` |
| Router | `--parked-request-budget`, `-max`, `-retry-interval`, `-retry-factor`, `-retry-jitter` | `router.parkedRequests` |
| Router | `--extproc-max-requests`, `--drain-delay`, `--drain-timeout` | `router.extProcMaxRequests`, `.drainDelay`, `.drainTimeout` |
| Router | replicas, resources | `router.replicas`, `.resources` |
| Egress | `--log-level`, `--egress-policy-cache-ttl`, `--drain-delay` | `egress.logLevel`, `.policyCacheTtl`, `.drainDelay` |
| Egress | sdsmint `--leaf-cert-ttl`, `--log-level` | `egress.interceptCertificateTtl`, `egress.logLevel` |
| Egress | replicas, resources | `egress.replicas`, `.resources` |
| Credential provider | `--log-level`, `--kube-api-qps`, `--kube-api-burst`, `--drain-grace`, the namespace policy | `egress.credentialProvider.kubernetesSecrets` `logLevel`, `kubeApiQps`, `kubeApiBurst`, `drainGrace`, `grants` |
| Pod certificates | `--kube-api-qps`, `--kube-api-burst`, resources | `podCertificates.kubeApiQps`, `.kubeApiBurst`, `.resources` |
| Bundled database | volume size, resources | `database.bundled.volumeSize`, `.resources` |
| All | `OTEL_TRACES_EXPORTER`, `OTEL_METRICS_EXPORTER`, `OTEL_LOGS_EXPORTER` | `telemetry.tracesExporters`, `.metricsExporters`, `.logsExporters` |
| All | `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG`, `OTEL_METRIC_EXPORT_INTERVAL`, `OTEL_METRIC_EXPORT_TIMEOUT` | `telemetry.tracesSampler`, `.tracesSamplerRatio`, `.metricExportIntervalMs`, `.metricExportTimeoutMs` |
| Workers | `ATE_WORKER_OTEL_TRACES_EXPORTER`, `_METRICS_EXPORTER`, `_LOGS_EXPORTER` (the controller hands them to worker pods) | `telemetry.workerTracesExporters`, `.workerMetricsExporters`, `.workerLogsExporters` |
| All but Envoy | `--preview` | `previewGates` |
| All | image pull secrets | `imagePullSecrets` |

With agentgateway, upstream's components replace the router and egress binaries with agentgateway's static configuration, so their flags above no longer apply; resources still do. Its static-mTLS component is applied too, as upstream's installer always applies it with agentgateway: the router serves only mutual TLS and admits only the clients `router.allowedClientSpiffeIds` names, so that list is required with either dataplane.

### What the module adds

- The generated secrets and their ten-year validity (above).
- The database setup in the bundled database's own start hook (above).
- The rollout digests on each workload's pod template (above).
- The version stamps and the upgrade refusal (above).
- A release's files, images and image placeholders, checked before anything is applied (above).
- On a generic cluster with no OTLP endpoint, traces and logs off and metrics left on each component's Prometheus endpoint, so nothing dials a collector that is not there.

### Not modeled, and why

- **Wiring flags** — the components' socket paths, mounted file paths, listener ports, the API address they dial, the configuration file's path, the node agent's cache directories, and the SPIFFE IDs and service accounts they expect of each other (the API server's sidecar identity, the node agent's allowed caller, the controller's view of the node agent's and router's accounts). Each is matched by a Service, a NetworkPolicy, a volume or another component's flag in upstream's manifests, so changing one alone breaks the install.
- **`--dns-egress-policy`** — upstream's controller accepts only the value its manifest sets.
- **`--localhost-registry-replacement`** — the kind overlay's pointer at a local development registry.
- **`csi.setup`** — installs third-party test CSI drivers from upstream's `hack/` tree. Register real drivers with a [KubernetesAgentSubstrateCsiDriverConfig](../kubernetesagentsubstratecsidriverconfig/README.md).
- **`fakeDataPlane.enabled`, `benchmark.*`, `demo.*`** — upstream's benchmark and demo machinery.
- **`kubeconfig`, `context`, `ko.*`, `docker.buildFlags`, `record.dir`, `kindCluster.name`** — the installer's own machine settings; the provider connection and Planton's image line take their place.
- **Worker settings** (`--max-actors` and the like) — a worker pool's, not the control plane's ([KubernetesAgentSubstrateWorkerPool](../kubernetesagentsubstrateworkerpool/README.md)).
- **More than one egress credential provider** — upstream's installer accepts a list from v1.0.0 (`atenet.egress.credentialProvider` as a JSON array, the egress gateway's provider flags repeated); this kind wires one, the shape every install so far uses.
- **The default microVM SandboxConfig** — upstream's installer stages the microVM guest assets in a bucket and installs `microvm-default` beside `gvisor-default`; this kind installs the gVisor default, and a microVM runtime is declared with a [KubernetesAgentSubstrateSandboxConfig](../kubernetesagentsubstratesandboxconfig/README.md).
- **`e2eTuning`** — upstream's end-to-end test tuning of the control plane.

## Pairs well with

- **[KubernetesAgentSubstrateWorkerPool](../kubernetesagentsubstrateworkerpool/README.md)** — the workers agents run on, from this release's `gvisor_worker_image` or `microvm_worker_image` output.
- **[KubernetesAgentSubstrateSandboxConfig](../kubernetesagentsubstratesandboxconfig/README.md)** — a runtime of your own beside `gvisor-default`: a pinned gVisor release, a rollout with a way back, or microVM.
- **[KubernetesAgentSubstrateCsiDriverConfig](../kubernetesagentsubstratecsidriverconfig/README.md)** — your CSI driver registered for agents' external volumes.
- **KubernetesNamespace** — own `ate-system`, with the S3 Secret or the database Secret placed first.
- **KubernetesSecret** — the S3 access key, or an external database's connection strings.
- **KubernetesSeaweedFs** — an in-cluster S3 store.
- **GcpGkeCluster**, **GcpServiceAccount**, **GcpCloudSql**, **GcpGcsBucket** — the keyless Google Cloud setup.
