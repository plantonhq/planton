# KubernetesPerconaMongodbApiOCICredentialsSpec

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**Message**: `dev.planton.kubernetes.KubernetesPerconaMongodbApiOCICredentialsSpec` -- described once here; every kind that holds it links to this page.

KubernetesPerconaMongodbApiOCICredentialsSpec is how PBM authenticates to
OCI. Faithful to upstream OCICredentialsSpec.

## Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `type` | `string` |  |  |  |
| `secretName` | `string \| valueFrom` |  |  | KubernetesSecret (`status.outputs.secret_name`) |

## Field Details

### type

`string`

`okeWorkloadIdentity` (keyless on OKE: the pod group's ServiceAccount),
`instancePrincipal` (the node's identity) or `userPrincipal` (an API key
in `secretName`).

- rule: {"ignore":"IGNORE_IF_ZERO_VALUE","string":{"in":["userPrincipal","instancePrincipal","okeWorkloadIdentity"]}}

### secretName

`string | valueFrom`

For `userPrincipal`: a Secret holding `OCI_TENANCY`, `OCI_USER`,
`OCI_FINGERPRINT`, `OCI_PRIVATE_KEY` and optionally
`OCI_PRIVATE_KEY_PASSPHRASE`. A KubernetesSecret by default.

- references: KubernetesSecret (`status.outputs.secret_name`)
- rule: write the literal as is (or as {value: <literal>}), or {valueFrom: {kind: KubernetesSecret, name: <that resource's name>, fieldPath: status.outputs.secret_name}}

## Validation Rules

- `oci.user_principal_needs_secret`: A userPrincipal credential reads the API key from a Secret: set secretName.

## Used By

- KubernetesMongodb
- KubernetesMongodbRestore
