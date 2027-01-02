# Registry Package, Live Alias

This preset deploys a Lambda function from a zip a build pushed once to an OCI registry, publishes a version on every deploy and keeps a `live` alias on it, and hands the code its database password by reference. It is the shape of a function shipped from Git: the same package reaches every environment by digest, and callers and triggers point at `live`.

## When to Use

- A function built in CI (or by Service Hub) whose zip lives in the team's container registry (ECR, GitHub Container Registry, Artifact Registry, Azure Container Registry, JFrog)
- A service that must run the exact bytes staging ran when it reaches production
- Any function that needs a secret without it showing in the Lambda console

## Key Configuration Choices

- **Registry package** (`spec.package`) — the zip pushed as a single-layer artifact (`oras push <repository>:<tag> function.zip`), named by repository and digest; the deploy machine pulls it with its own registry credentials (`docker login` or a credential helper) and uploads it. Over 50 MB, add `package_upload_bucket` (a bucket in the function's account and Region)
- **Publish with a live alias on current** (`publish: true`, `aliases: [{name: live, current: true}]`) — each deploy publishes a version and `live` moves to it; an unchanged deploy publishes nothing and `live` stays put. For a canary, add `routing_additional_version_weights: {"<serving version>": 0.9}` to send 10% to the new version
- **Secret by reference** (`secrets`) — `DB_PASSWORD_SECRET_ARN` carries the secret's ARN; the code reads the value with GetSecretValue or the AWS Parameters and Secrets Lambda Extension. The execution role must be allowed to read the secret. Use `secret_value` instead to have the module keep the value in a secret only the role can read
- **arm64** (`architecture: arm64`) — Graviton, about 20% better price-performance when the package was built for arm64

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<aws-region>` | AWS region for the function | Your deployment region |
| `<execution-role-name>` | Name of the `AwsIamRole` resource for execution | `AwsIamRole` metadata.name |
| `<registry-repository>` | The repository the zip was pushed to, no tag (e.g. `123456789012.dkr.ecr.us-east-1.amazonaws.com/quote-pricer`) | Your registry, or the build's push step |
| `<package-digest>` | The pushed artifact's digest (`sha256:` and 64 hex characters) | The output of `oras push`, or the build's push step |
| `<secret-arn>` | ARN of the Secrets Manager secret holding the password | Secrets Manager console, or `AwsSecretsManagerSecret` outputs |

## Related Presets

- **01-zip-basic** — a zip already in S3
- **02-container-basic** — a container image in ECR
- **AwsLambdaEventSourceMapping** — point `function_arn` at `status.outputs.alias_arns.live` so queue events follow `live`
