---
kinds:
  - CloudflareR2Bucket
  - CloudflareAccountApiToken
  - GcpServiceAccount
  - GcpGcsBucket
  - GcpGkeWorkloadIdentityBinding
  - KubernetesNamespace
  - KubernetesServiceAccount
  - KubernetesPostgres
  - KubernetesMongodb
  - KubernetesMongodbRestore
  - KubernetesMongodbBackup
  - KubernetesPerconaMongoOperator
  - KubernetesOpenBao
  - KubernetesPlantonPlatform
  - KubernetesStigmer
---

# Stateful Kind Disaster Recovery: the Backup Store, the Identity, and the Restore

Three stateful kinds in this catalog — the PostgreSQL database, the MongoDB
replica set, and the OpenBao secrets vault — back themselves up to an object
store the adopter owns and restore a fresh instance from it by declaration.
A fourth, the self-hosted Planton platform, carries a vault INSIDE its
database, so one archive covers its records and its secrets and the vault
never backs itself up at all. They share one composition shape and one set
of failure modes, and a proposal that gets the shape wrong fails late: a
backup job that authenticates anonymously, two live instances corrupting one
archive, a restore that "succeeds" into an empty target, or a restored
platform whose secrets came back sealed with no key to open them. This
pattern states the shared truth once; each kind's guide carries what is that
kind's alone.

## The problem

"Can I get it back?" is the first question a team asks of any stateful
kind, and the answer is a composition, never one manifest: the store,
the credential the instance presents to it, the instance's backup
declaration, and — on the bad day — a second instance declared to restore
from the first one's store. Each hop is a catalog kind wired by reference,
and each hop has a way to go wrong that no single kind's schema can refuse:

- **Anonymous uploads.** A keyless posture (`keyless: true` on an arm)
  authenticates as the pods' cloud identity. Declare it without the identity
  and every upload fails at runtime as an anonymous request; the manifest is
  valid.
- **Two writers, one archive.** Every kind prunes or archives under a path or
  prefix it assumes it owns alone. Two live instances sharing one corrupt each
  other's history — the second writer's pruning deletes the first's objects.
- **A restore into the wrong key.** OpenBao's snapshot is protected by the
  seal key that took it; PostgreSQL's and MongoDB's restores carry the
  source's roles and passwords. A target that does not hold the same key (or
  reference the same credential Secret) restores data nobody can read.
- **A bucket that cannot be retired.** Cloudflare R2 refuses to delete a
  non-empty bucket and the provider has no force-destroy; a store that was
  never emptied blocks its own teardown.

## The composition

Four nodes on the store side and one or two on the instance side, every edge
a `valueFrom` reference so the diagram shows the whole recovery path:

1. **The store** — a bucket kind in the cloud the adopter chose:
   `GcpGcsBucket`, or `CloudflareR2Bucket` for a store outside the cloud that
   runs the cluster. The kind's outputs (`bucket_name`, and for R2
   `account_id` and `jurisdiction`) are what the instance references, so the
   store follows the bucket and never drifts.
2. **The identity or the credential** — keyless where the cloud allows
   (`GcpServiceAccount` + `GcpGkeWorkloadIdentityBinding` on GKE, an IAM role
   on EKS, a managed identity on AKS), declared keys where it does not. R2 has
   no keyless posture from any cluster: its credential is a
   `CloudflareAccountApiToken` whose id and SHA-256 value ARE the S3 key pair,
   exported as `r2_access_key_id` / `r2_secret_access_key`.
3. **The instance's backup block** — the store in its own vocabulary (never
   S3-with-an-endpoint for R2), a path or prefix the instance owns alone, a
   schedule, and a retention.
4. **The restore target, on the bad day** — a second instance of the same kind
   declaring the SAME store and path, the restore member the kind offers, and
   the credential-continuity reference the kind needs (OpenBao: the same
   `autoUnseal` key and a Secret for the fresh cluster's init root token;
   PostgreSQL: the source's `<name>-app` Secret; MongoDB: the source's
   `<name>-secrets` Secret, and the run itself is a KubernetesMongodbRestore).

### The bundled platform: one archive for records and secrets

The self-hosted platform (`KubernetesPlantonPlatform`) is the case where
the secrets vault is not a fourth stateful kind to back up. The platform's
bundled OpenBao stores its data in the platform's own PostgreSQL, so the
platform's one `database.postgresql.backup` block archives every record AND
every connection credential, managed secret, and signing key to the same
instant, and `database.postgresql.recoverFrom` brings both back in one
declaration. The vault has no backup block, no snapshot, no store of its
own — which is why the store side of this pattern (the bucket, the identity
or the token, one path per live platform) applies to the platform exactly
as it applies to the database kind, and the vault side collapses to one
question: **what opens the restored vault?**

Two answers, and the kind refuses a backup with neither:

- **A cloud key** — `vault.autoUnseal` with the same four arms the
  standalone vault speaks (GCP Cloud KMS by reference to `GcpKmsKeyRing`,
  `GcpKmsKey`, and a `GcpServiceAccount` for the keyless identity; AWS KMS;
  Azure Key Vault; a central OpenBao's transit engine). The restored vault
  opens itself on a cluster that has never seen it. The seal set is the
  standalone vault's, byte for byte — the GCP identity needs both
  `roles/cloudkms.cryptoKeyEncrypterDecrypter` and `roles/cloudkms.viewer`,
  because the server reads the key when it configures its seal at START —
  with one difference in the binding: the vault's Kubernetes ServiceAccount
  is `<platform>-openbao` (the operator names it after its release), and the
  database's is `<platform>-postgres` (CloudNativePG names it after the
  Cluster), so a keyless platform on GKE carries two bindings.
- **A Secret you own** — `vault.initSecretName`. The operator writes the
  vault's unseal keys (recovery keys under a cloud seal) and root token into
  it at first boot, without an owner reference, and never deletes it. It is
  the one object no archive carries: keep a copy outside the cluster, because
  a namespace the declaration owns is deleted with the platform and takes
  every Secret in it.

The platform kind's guide embeds the GKE set (the seal identity, ring, key,
both grants, the vault's binding, and the platform) and names the R2 shape
by preset slug; the store set beside them is the GKE keyless store set
below, with the database's ServiceAccount name in its binding.

The R2 store pair, complete — one private bucket and one token scoped to it
with the least privilege an S3 client that writes backups needs (`Workers R2
Storage Bucket Item Write`: read, write, list objects in THIS bucket, nothing
at the account level). The policy's resource string spells the bucket by
account, jurisdiction, and name because a map key cannot carry a reference:

```yaml
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareR2Bucket
metadata:
  name: prod-archive
spec:
  bucketName: prod-archive
  accountId: 0123456789abcdef0123456789abcdef
  jurisdiction: default
---
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareAccountApiToken
metadata:
  name: prod-archive-writer
spec:
  account_id: 0123456789abcdef0123456789abcdef
  name: prod-archive-writer
  policies:
    - effect: allow
      permission_group_ids:
        - 2efd5506f9c8494dacb1fa10a3e7d5b6
      resources:
        "com.cloudflare.edge.r2.bucket.0123456789abcdef0123456789abcdef_default_prod-archive":
          permission: "*"
```

The vault on that store — the OpenBao kind's own `05-production-ha-r2-backups`
preset, where the store is declared entirely by reference and the module
composes the S3 dialect underneath:

```yaml
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesOpenBao
metadata:
  name: openbao
spec:
  namespace:
    value: openbao
  createNamespace: true
  server:
    raft:
      dataStorage:
        size: 10Gi
    replicas: 3
  backup:
    schedule: "0 * * * *"
    retentionDays: 14
    objectStore:
      prefix: openbao/openbao
      r2:
        bucket:
          valueFrom:
            kind: CloudflareR2Bucket
            name: prod-archive
            fieldPath: status.outputs.bucket_name
        accountId:
          valueFrom:
            kind: CloudflareR2Bucket
            name: prod-archive
            fieldPath: status.outputs.account_id
        jurisdiction:
          valueFrom:
            kind: CloudflareR2Bucket
            name: prod-archive
            fieldPath: status.outputs.jurisdiction
        credentials:
          accessKeyId:
            valueFrom:
              kind: CloudflareAccountApiToken
              name: prod-archive-writer
              fieldPath: status.outputs.r2_access_key_id
          secretAccessKey:
            valueFrom:
              kind: CloudflareAccountApiToken
              name: prod-archive-writer
              fieldPath: status.outputs.r2_secret_access_key
```

The database and the replica set declare the same store pair in their own
shapes — PostgreSQL's archive is a `destinationPath` with the bucket inside
it (`s3://prod-archive/prod-db`), MongoDB's is a named `s3` storage with a
`bucket`, a `prefix` and R2's endpoint, its keys in a `KubernetesSecret`
(`credentialsSecret`) under the names Percona Backup for MongoDB reads. Their
complete manifests are the kinds' own R2 presets, named by slug
(`05-gke-ha-r2-backups` for PostgreSQL, `04-replica-set-r2-backups` for
MongoDB; presets ship in the release's `presets.zip` and the catalog
repository, not in the skill's pack); PostgreSQL's wiring onto
`CloudflareR2Bucket` and `CloudflareAccountApiToken` is byte-for-byte the
vault's.

### The GKE keyless store set, complete

The same three nodes every keyless GKE backup stands on, whichever of the
three kinds writes the backups: an identity with no key, a bucket that grants
that identity TWO roles, and the Workload Identity trust that lets one
Kubernetes ServiceAccount act as the identity. The instance then declares the
bucket by reference and `keyless: true`, and names the identity in its
`workloadIdentity` block (OpenBao, PostgreSQL) — nothing is pasted, nothing
rotates by hand.

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpServiceAccount
metadata:
  name: openbao-backup
spec:
  serviceAccountId: openbao-backup
  projectId:
    value: my-gcp-project
  displayName: OpenBao snapshots via Workload Identity
  description: Keyless identity the backup job's ServiceAccount assumes through GKE Workload Identity to write and prune snapshots
---
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpGcsBucket
metadata:
  name: openbao-snapshots
spec:
  projectId:
    value: my-gcp-project
  bucketName: openbao-snapshots-my-gcp-project
  location: asia-south1
  uniformBucketLevelAccessEnabled: true
  publicAccessPrevention: enforced
  iamMembers:
    - role: roles/storage.objectAdmin
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: openbao-backup
          fieldPath: status.outputs.member
    - role: roles/storage.legacyBucketReader
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: openbao-backup
          fieldPath: status.outputs.member
---
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpGkeWorkloadIdentityBinding
metadata:
  name: openbao-backup-wi
spec:
  projectId:
    value: my-gcp-project
  serviceAccountEmail:
    valueFrom:
      kind: GcpServiceAccount
      name: openbao-backup
      fieldPath: status.outputs.email
  # The backup job's ServiceAccount, as the vault names it (<name>-backup).
  ksaNamespace:
    valueFrom:
      kind: KubernetesOpenBao
      name: openbao
      fieldPath: status.outputs.namespace
  ksaName:
    valueFrom:
      kind: KubernetesOpenBao
      name: openbao
      fieldPath: status.outputs.backup_service_account_name
```

Three rules ride with the set:

- **The bucket grants two roles, not one.** `roles/storage.objectAdmin`
  writes, reads, and deletes objects; `roles/storage.legacyBucketReader`
  carries `storage.buckets.get`, which rclone, Barman Cloud, and the storage
  clients exercise on the bucket before they write. With the first role
  alone the first backup fails on the bucket-level GET, not on the object.
- **The binding references the ServiceAccount the KIND renders**, and each
  kind renders a different one. OpenBao's backup job runs as `<name>-backup`
  in the vault's namespace, which the vault exports
  (`backup_service_account_name`), so the binding references it.
  CloudNativePG names the instance ServiceAccount after the Cluster and
  PostgreSQL exports no ServiceAccount output, so PostgreSQL's binding gives
  the database's own name as a value. A restore target is another instance
  with another ServiceAccount and needs its own binding on the same
  identity.
- **MongoDB binds a ServiceAccount the cluster names, and the operator's
  own.** Percona's cluster takes a ServiceAccount by name on each pod group,
  so the set adds a `KubernetesServiceAccount` whose workload identity is
  the store's identity, the binding references that ServiceAccount, and the
  cluster's `gcs` storage says `keyless: true` with `serviceAccountName` on
  every data-bearing group. The operator reads the store too: it checks a
  backup exists before a restore. (Operator 1.24.0 cannot delete a keyless
  GCS backup's data: its delete finalizer asks for a key, so a backup there
  must not list `percona.com/delete-backup`, or its removal never ends.) So the
  `KubernetesPerconaMongoOperator` carries a workload identity of its own (a
  second keyless `GcpServiceAccount`, which the bucket also grants), and its
  binding references the operator's `namespace` and `service_account_name`
  outputs. Without it a keyless restore fails the operator's check before it
  starts. The operator serves every cluster it watches, so its identity is
  one per operator, granted on each cluster's bucket.

For MongoDB the set grows by the ServiceAccount the cluster names and by
the operator's own identity. Composed whole, with a restore point taken
before a risky change:

```yaml
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpServiceAccount
metadata:
  name: prod-mongo-backup
spec:
  serviceAccountId: prod-mongo-backup
  projectId:
    value: my-gcp-project
  displayName: MongoDB backups via Workload Identity
  description: Keyless identity the backup agents in the cluster's pods assume to write backups and oplog chunks
---
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpServiceAccount
metadata:
  name: psmdb-operator
spec:
  serviceAccountId: psmdb-operator
  projectId:
    value: my-gcp-project
  displayName: Percona MongoDB operator via Workload Identity
  description: Keyless identity the operator assumes to check a backup before a restore
---
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpGcsBucket
metadata:
  name: prod-mongo-backups
spec:
  projectId:
    value: my-gcp-project
  bucketName: prod-mongo-backups-my-gcp-project
  location: asia-south1
  uniformBucketLevelAccessEnabled: true
  publicAccessPrevention: enforced
  iamMembers:
    - role: roles/storage.objectAdmin
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: prod-mongo-backup
          fieldPath: status.outputs.member
    - role: roles/storage.legacyBucketReader
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: prod-mongo-backup
          fieldPath: status.outputs.member
    - role: roles/storage.objectAdmin
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: psmdb-operator
          fieldPath: status.outputs.member
    - role: roles/storage.legacyBucketReader
      member:
        valueFrom:
          kind: GcpServiceAccount
          name: psmdb-operator
          fieldPath: status.outputs.member
---
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesPerconaMongoOperator
metadata:
  name: psmdb-operator
spec:
  namespace:
    value: percona-mongo
  createNamespace: true
  workloadIdentity:
    gke:
      serviceAccountEmail:
        valueFrom:
          kind: GcpServiceAccount
          name: psmdb-operator
          fieldPath: status.outputs.email
---
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpGkeWorkloadIdentityBinding
metadata:
  name: psmdb-operator-wi
spec:
  projectId:
    value: my-gcp-project
  serviceAccountEmail:
    valueFrom:
      kind: GcpServiceAccount
      name: psmdb-operator
      fieldPath: status.outputs.email
  # The operator's own ServiceAccount, from the operator's outputs.
  ksaNamespace:
    valueFrom:
      kind: KubernetesPerconaMongoOperator
      name: psmdb-operator
      fieldPath: status.outputs.namespace
  ksaName:
    valueFrom:
      kind: KubernetesPerconaMongoOperator
      name: psmdb-operator
      fieldPath: status.outputs.service_account_name
---
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesNamespace
metadata:
  name: prod-mongo
spec:
  name: prod-mongo
---
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesServiceAccount
metadata:
  name: prod-mongo-backup
spec:
  name: prod-mongo-backup
  namespace:
    valueFrom:
      kind: KubernetesNamespace
      name: prod-mongo
      fieldPath: status.outputs.namespace
  workloadIdentity:
    gke:
      serviceAccountEmail:
        valueFrom:
          kind: GcpServiceAccount
          name: prod-mongo-backup
          fieldPath: status.outputs.email
---
apiVersion: gcp.planton.dev/v1alpha1
kind: GcpGkeWorkloadIdentityBinding
metadata:
  name: prod-mongo-backup-wi
spec:
  projectId:
    value: my-gcp-project
  serviceAccountEmail:
    valueFrom:
      kind: GcpServiceAccount
      name: prod-mongo-backup
      fieldPath: status.outputs.email
  # The ServiceAccount the cluster's pods run as (both fields default to it).
  ksaNamespace:
    valueFrom:
      kind: KubernetesServiceAccount
      name: prod-mongo-backup
      fieldPath: status.outputs.namespace
  ksaName:
    valueFrom:
      kind: KubernetesServiceAccount
      name: prod-mongo-backup
      fieldPath: status.outputs.service_account_name
---
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodb
metadata:
  name: prod-mongo
spec:
  namespace:
    valueFrom:
      kind: KubernetesNamespace
      name: prod-mongo
      fieldPath: status.outputs.namespace
  replsets:
    - name: rs0
      size: 3
      serviceAccountName:
        valueFrom:
          kind: KubernetesServiceAccount
          name: prod-mongo-backup
          fieldPath: status.outputs.service_account_name
      volumeSpec:
        persistentVolumeClaim:
          resources:
            requests:
              storage: 100Gi
  backup:
    enabled: true
    storages:
      gcs:
        type: gcs
        main: true
        gcs:
          bucket:
            valueFrom:
              kind: GcpGcsBucket
              name: prod-mongo-backups
              fieldPath: status.outputs.bucket_name
          prefix: prod-mongo
          keyless: true
    pitr:
      enabled: true
---
# The restore point taken before the change; the change is ordered after it
# and starts only once the backup is ready.
apiVersion: kubernetes.planton.dev/v1alpha1
kind: KubernetesMongodbBackup
metadata:
  name: before-schema-v2
spec:
  namespace:
    valueFrom:
      kind: KubernetesMongodb
      name: prod-mongo
      fieldPath: status.outputs.namespace
  clusterName:
    valueFrom:
      kind: KubernetesMongodb
      name: prod-mongo
      fieldPath: status.outputs.cluster_name
  storageName: gcs
```

The way back is declared only once the change has gone wrong: a
`KubernetesMongodbRestore` whose `clusterName` is the live cluster and whose
`backupName` references `before-schema-v2`. The operator reads the bucket
through its own identity to check the backup before it starts, which is why
the operator's binding and its two roles sit in the set from day one.

The vault's `04-gke-ha-gcs-backups` preset is the instance on this set; its
guide embeds the Cloud KMS seal set beside it (a declared restore needs the
same key on source and target) and the bad-day restore target.

## Choices and consequences

| Choice | What it buys | What it costs | On the diagram |
|---|---|---|---|
| **Keyless posture** (GKE Workload Identity for GCS, EKS IRSA for S3, AKS Workload Identity for Azure Blob) | No stored credential anywhere; rotation is the cloud's | Only where the cluster and the store share a cloud; the identity and its binding are two more nodes, and the binding names the exact ServiceAccount the kind renders (a restore target is another instance and needs its own binding) | The identity is a visible node with an edge to the bucket and to the instance |
| **Declared keys** (an access-key pair, a service-account key, an Azure key or connection string) | Works from any cluster to any store | A live credential the module materializes as a Kubernetes Secret; reference it (`key_base64`, an organization secret), never paste it | The credential source is a node only when it is a catalog kind; a pasted key is invisible |
| **Cloudflare R2 by reference** | The store outside the cloud that runs the cluster; one token per bucket, least privilege; the store follows the bucket's jurisdiction | No keyless posture exists; emptying the bucket before teardown is yours | Bucket and token are two nodes; the instance draws edges to both |
| **One archive identity per install** | Retention and archiving stay correct | A store refuses, often quietly, to write one install's history over another's. PostgreSQL makes this the kind's job: each install archives into its own series beneath the path (`backup_server_name`), so a recreate or a restore target may share the source's path. OpenBao and MongoDB still key on the path, so a restore target reads the SOURCE's path and (OpenBao) suspends its schedule while the restore is declared | None; the identity is a string, which is why the rule is taught here |
| **The GCS bucket's two roles** | rclone, Barman, and the storage clients read the bucket's attributes before writing | `roles/storage.objectAdmin` alone fails with `storage.buckets.get`; add `roles/storage.legacyBucketReader` on the bucket's `iamMembers` | None |
| **The bundled platform's vault rides the database's archive** (`KubernetesPlantonPlatform`) | One backup, one schedule, one retention, one restore for records and secrets, to the same instant; the vault has no volume, no snapshot job, no second store | The database's outage is the vault's; the keys that OPEN the vault are never in the archive, so a backup is refused unless `vault.autoUnseal` or `vault.initSecretName` makes them outlive the platform; the seal is decided at creation and a changed seal is refused before render | The platform is one node; the seal set draws edges to the KMS ring, key, and identity kinds; the keys Secret is a name, not a node — which is why the copy outside the cluster is taught here |
| **OpenBao's storage engine** (integrated Raft, or PostgreSQL by reference to a `KubernetesPostgres`) | Raft: the vault owns its recovery — this pattern's snapshot, store, and restore apply to it directly. PostgreSQL: ONE backup covers the database and the vault; the vault's bad day is the database's restore, and the kind refuses a `backup` block so two stories are never run by accident | Raft: a second store and a second rehearsal beside the database's. PostgreSQL: the database's outage is the vault's; the seal key is still required on restore (the barrier key wraps the data on either engine); the vault's connection pool counts against the database's headroom | Raft: the vault and its own volume, no edge. PostgreSQL: edges from the vault to the database node and to its credential Secret — the dependency is a visible node. The judgment of when to choose which is the [OpenBao guide's engine section](../kubernetes/kubernetesopenbao/GUIDE.md#storage-engine-raft-or-postgresql) |

## A per-install archive identity comes from the install itself

An archive keyed only by a name the declaration carries (the resource's
name, a fixed path) is shared by every install of that declaration, so a
destroy and recreate from the same files writes into its predecessor's
history. The store's refusal is the dangerous part: Barman keeps the
database healthy while it silently stops archiving. The durable fix is an
identity the stack mints for itself, earlier in the same run, from an
object that lives and dies with the install. KubernetesPostgres names its
series after the backup ObjectStore's UID; the self-hosted platform's
operator names its own after the platform resource's UID. Two properties
follow: a recreate always gets a fresh identity, and an import (which keeps
the live object) keeps the live identity. A number a person must remember
to bump, or a random value held only in IaC state, gives neither.

## The restore is a declaration, and one step stays yours

Every kind here restores by declaring a fresh instance against the source's
store; none can perform the runtime handshake that makes the restored state
readable, and each guide names the one step that stays with the operator:

- **OpenBao** — the snapshot is bound to the seal key that took it, so a
  declared restore requires the same `autoUnseal` key on both sides. The
  fresh cluster is initialized by hand (`bao operator init`), and the
  returned root token is handed to the restore Job through a Secret the spec
  names; the token stops existing when the source's state lands. While the
  restore is declared the target's backup schedule is suspended. A Shamir
  vault has no key to point a restore at; it is restored by hand with the
  source's shares present (the guide's runbook).
- **PostgreSQL** — the recovered data carries the source's roles and
  passwords; the target references the source's `<name>-app` Secret, so that
  Secret must outlive the source (back it up with the archive). The target
  names the source's series (`source_server_name` = the source's
  `backup_server_name`) and archives into a series of its own.
- **MongoDB** — the restored database carries the source's users; the target
  runs with the source's `<name>-secrets` Secret (`secrets.users`), and the
  restore is its own resource (`KubernetesMongodbRestore`), created once the
  target cluster's apply has waited for it to report ready.
- **The bundled platform** — the vault's data comes back with the database,
  and what stays with the operator is the key that opens it. Under a cloud
  seal: nothing — the key, its grants, and the vault's binding must exist in
  the new cluster's project and cluster before the platform, and the vault
  opens itself. Under the built-in seal: recreate `vault.initSecretName`
  from the copy you kept before (or within minutes of) declaring
  `recoverFrom`; a restore that finds no Secret is refused in one sentence
  that names the archive, the Secret, its keys, and this step, and the next
  pass unseals once the Secret is back. Nothing is ever guessed and nothing
  is destroyed; `status.backup.vault` says which posture applies and which
  Secret to keep.

Two consequences follow. First, a declared restore that is waiting is in a
designed state, not a failed one — the vault's restore pod sits in
`CreateContainerConfigError` until the token Secret exists; a
KubernetesMongodbRestore is not created until its target cluster reports
ready — and the
kind's field doc names the state, so read it before calling the deploy stuck.
Second, "restore again" means different things per kind, and deleting the
wrong object is how a restore runs over live data. OpenBao's restore Job and
a KubernetesMongodbRestore's run are each named by a hash of the declaration: a
changed declaration is a new restore, and a deleted object is recreated on
the next apply and restores AGAIN over whatever the instance has written
since — change the declaration to restore deliberately; never delete the
object to "clean up". A KubernetesMongodbBackup, the backup taken before a
change, keeps its resource's name instead, so a restore that references it
never runs again because the backup was taken again. PostgreSQL's recovery is the cluster's bootstrap: it
runs once, when the cluster is first created, and a second recovery is a
second cluster.

Stigmer, the AI agent platform, follows the same shape with one more piece. With an `object_store`, its bundled database archives to the bucket from its first minute; a fresh install declares `database.bundled.recover_from` with the source's archive name. Every record it stores is sealed with the keys in the `stigmer-keys` Secret, which the operator keeps through a destroy and mints anew only when it is missing. So the step that stays yours is the keys: save them with the kind's `keys_export_command` while the source runs, and apply that file in the new namespace before the restore. A KubernetesStigmer refuses to declare a restore until the keys are there, in one sentence that names the file.

## When not to use this

- A store inside the same cluster (an in-cluster `KubernetesSeaweedFs`
  reached by its S3 endpoint) protects against pod loss, not cluster loss.
  It is the right lab shape and the wrong disaster-recovery shape; say so in
  the proposal — for the platform as much as for the three kinds.
- A self-hosted platform's vault is never backed up on its own: it has no
  `backup` block and needs none. Proposing a second archive for it is the
  wrong shape; the platform's one backup already carries it, and the only
  question is the seal or the Secret above.
- An OpenBao in `dev` has nothing to snapshot, and an OpenBao on
  PostgreSQL storage is backed up by its database -- its disaster recovery
  is the database's, and the kind refuses a backup block on both, with the
  reason. Snapshots exist only for integrated Raft.
- A restore is never an edit to a running instance's backup settings:
  PostgreSQL's is a new instance declared with the recovery bootstrap,
  MongoDB's a KubernetesMongodbRestore run against the instance, and
  OpenBao's a declared restore that only suspends the schedule while it runs.

## See also

- [KubernetesOpenBao guide](../kubernetes/kubernetesopenbao/GUIDE.md) — the
  resource sets for GKE and R2, the login recipe, the bad-day runbook, and
  the Shamir runbook.
- [KubernetesPlantonPlatform guide](../kubernetes/kubernetesplantonplatform/GUIDE.md)
  — the self-hosted platform's GKE and R2 resource sets with the vault's
  seal and keys Secret, and the bad-day runbook per seal.
- [KubernetesPostgres guide](../kubernetes/kubernetespostgres/GUIDE.md) and
  [KubernetesMongodb guide](../kubernetes/kubernetesmongodb/GUIDE.md) — the
  same two resource sets for the databases, with each kind's credential
  continuity rule.
- [CloudflareR2Bucket](../cloudflare/cloudflarer2bucket/v1alpha1/reference.md)
  and
  [CloudflareAccountApiToken](../cloudflare/cloudflareaccountapitoken/v1alpha1/reference.md)
  — the outputs every R2 arm references.
- [namespace-ownership](namespace-ownership.md) — a restore target is a new
  instance and usually a new namespace; the sole-tenant case applies.
