# KubernetesPerconaMongodbApiSecretsSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiSecretsSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiSecretsSpec names the Secrets the cluster reads.
Each is a KubernetesSecret by default; the operator creates the ones it can
when they do not exist. Faithful to upstream SecretsSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `users` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `ssl` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `sslInternal` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `sslPBM` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `keyFile` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `encryptionKey` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `vault` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `sse` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |
| `ldapSecret` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |

## Field Details

### users

`string | valueFrom`

The system users Secret: the passwords of the operator's system users
(backup, monitor, cluster admin, user admin, database admin). The
operator generates it when it does not exist. Defaults to
`<name>-secrets`.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### ssl

`string | valueFrom`

The TLS certificate Secret for client connections. Created by the
operator when missing.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### sslInternal

`string | valueFrom`

The TLS certificate Secret for member-to-member traffic. Created by the
operator when missing.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### sslPBM

`string | valueFrom`

A TLS certificate Secret for the backup agent's connections to mongod.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### keyFile

`string | valueFrom`

The Secret holding the replica set's internal authentication key file.
Generated when missing.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### encryptionKey

`string | valueFrom`

The Secret holding the data-at-rest encryption key. Generated when
missing.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### vault

`string | valueFrom`

The Secret holding a Vault token, when encryption keys come from Vault.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### sse

`string | valueFrom`

The Secret holding the server-side encryption keys for S3 backups.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

### ldapSecret

`string | valueFrom`

The Secret holding the LDAP bind credentials.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

## Used By

- KubernetesMongodb
