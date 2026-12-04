# Web Service with Secrets from External Secrets

This preset deploys the same web service as `01-web-service`, with its secrets delivered by the External Secrets Operator from a store your platform team runs (Azure Key Vault, AWS Secrets Manager, GCP Secret Manager, Vault or OpenBao). The module writes no secret value: it declares one ExternalSecret naming where each value lives, and the operator reads the values from the store into the `my-web-service-env-external` Secret the container reads.

## When to Use

- Your clusters run the External Secrets Operator, and your rule is that secrets reach pods only from your own vault
- A security review asks that no deployment tool ever reads your application's secret values

## Key Configuration Choices

- **`pod.secretDelivery.externalSecret`** — one choice for the whole workload: the app container, sidecars and init containers all read from the operator's Secret
- **`remoteRef.key`** — where the value lives in the store; add `property` to read one field of a structured entry. On Planton, write `value: $secret/<slug>` instead, and Planton resolves it to where the secret lives in your vault
- **A ClusterSecretStore** — the usual platform-team pattern: one store any namespace can read. Use `secretStore` for a store in this namespace

## Placeholders to Replace

| Placeholder | Description | Where to Find |
|---|---|---|
| `<your-namespace>` | Target namespace for the deployment | Your namespace management or `KubernetesNamespace` resource |
| `<your-container-registry>/<your-image>` | Container image repository (e.g., `ghcr.io/org/app`) | Your container registry |
| `<your-image-tag>` | Image tag or version (e.g., `v1.2.3`) | Your CI/CD pipeline output |
| `<your-secret-key-in-the-store>` | The secret's name in the store's backend | Your vault, or `planton secret snippet <slug>` |
| `<your-cluster-secret-store>` | The store the operator reads from | A `KubernetesClusterSecretStore` resource |

## Related Presets

- **01-web-service** — The same service with secrets written into a Kubernetes Secret by the module
- **04-hardened-production** — Restricted-profile security hardening with topology spread
