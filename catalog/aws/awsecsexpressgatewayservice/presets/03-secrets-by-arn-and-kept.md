# Service with Secrets

This preset gives the service its configuration and secrets three ways:
a literal for plain configuration, a value this component keeps in its
own Secrets Manager secret, and one key of a JSON secret your team
already owns, read by ARN. The service's configuration carries ARNs,
never values.

## When to Use

- Any service that needs a credential: an API key, a database password
- A team whose database secret already lives in Secrets Manager (an RDS
  managed master password, a rotated secret)

## Key Configuration Choices

- **`value`** -- plain configuration only; anyone who can describe the
  service reads it
- **`secretValue`** -- this component creates a Secrets Manager secret
  named `<service>/<variable>`, readable only by the execution role, and
  points the variable at its exact version: a changed value rolls the
  service
- **`valueFromSecretsManager` with `jsonKey`** -- the execution role reads
  one key of your own JSON secret when each task starts. Grant that role
  `secretsmanager:GetSecretValue` on the secret (and `kms:Decrypt` for a
  customer managed key); AmazonECSTaskExecutionRolePolicy reads no secrets

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<service-name>` | Name of the service (and its name in ECS) | Your service's name (e.g., `api`) |
| `<aws-region>` | AWS region code | Your deployment region |
| `<infrastructure-role-resource-name>` | AwsIamRole carrying the Express infrastructure policy | Your role manifest's `metadata.name` |
| `<execution-role-resource-name>` | AwsIamRole carrying AmazonECSTaskExecutionRolePolicy, allowed to read your secret | Your role manifest's `metadata.name` |
| `<image-uri>` | The container image, tag or digest pinned | Your ECR repository |
| `<stripe-api-key-secret-reference>` | The key, as your platform's secret reference | Your secret store |
| `<database-secret-resource-name>` | AwsSecretsManagerSecret holding the JSON credentials | Your secret manifest's `metadata.name` |

## Common Additions

- `valueFromParameterStore` for values kept in SSM Parameter Store
