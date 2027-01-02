# AWS Lambda

Deploys a complete AWS Lambda function: the code source (an S3 zip archive or an ECR container image), the execution environment (memory, timeout, ephemeral storage, environment variables), VPC attachment with an optional EFS mount, and the function-scoped surface AWS models as separate resources but that are honestly part of the function's own configuration — aliases with canary traffic shifting and provisioned concurrency, the function URL, resource-policy invoke permissions, the asynchronous-invocation config, recursion detection, and runtime patch management. Event sources (SQS, Kinesis, DynamoDB Streams, Kafka) attach through the separate AWS Lambda Event Source Mapping Infra Component, which references this function.

## What Gets Created

When you deploy this Infra Component, the IaC module provisions:

- **Lambda Function** — configured with the specified code source, runtime or image, memory, timeout, architecture, and every environment setting in the spec
- **Aliases** (when defined) — one alias resource per entry, keyed by name, each optionally splitting traffic between two published versions and carrying provisioned concurrency
- **Function URL** (when configured) — the built-in HTTPS endpoint with its authorization mode and CORS rules
- **Invoke Permissions** (when defined) — one resource-policy statement per entry, keyed by statement ID
- **Async Invocation Config** (when configured) — retry, event-age, and success/failure destination settings
- **AWS Tags** — resource metadata tags (organization, environment, resource kind, resource ID) applied automatically

The function's **name comes from `metadata.name`** — create-time immutable in AWS. Its CloudWatch log group is AWS-created (`/aws/lambda/<function-name>`) unless `loggingConfig.logGroup` points at a log group you manage.

## Before You Deploy

### Planton Setup

- **AWS Provider Connection** — an active connection in the Connect module with credentials for the target AWS account. Map it as the default for your environment, or specify it explicitly when creating the Infra Component.
- **Planton Runner** — required when using Runner-based credential delivery. Not needed for inline credentials or cross-account trust authentication modes.

### AWS Account

- **An IAM execution role** trusting `lambda.amazonaws.com` with `AWSLambdaBasicExecutionRole` attached (add `AWSLambdaVPCAccessExecutionRole` for VPC attachment). Provide the ARN directly or reference an AWS IAM Role Infra Component.
- **A deployment artifact** — a zip archive in an S3 bucket in the function's region, or a container image in ECR.
- **VPC subnets and security groups** (optional) — only when the function must reach private resources. Both travel together, and attachment removes default internet access (route through a NAT gateway to restore it).
- **KMS keys** (optional) — one for environment variables at rest (`kmsKeyArn`), one for the deployment package in S3 (`sourceKmsKeyArn`).

## Deploy

### Console

Open the deployment store, find **AWS Lambda**, and click **Deploy**. The creation wizard walks you through preset selection, environment and connection configuration, and spec fields. Start from the **Zip-Based Lambda Function** preset in the [Presets](#presets) tab to pre-populate a working configuration.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsLambda
metadata:
  name: payment-processor
  org: acme-corp
  env: prod
spec:
  region: us-east-1
  roleArn:
    value: "arn:aws:iam::123456789012:role/lambda-exec-role"
  s3:
    bucket:
      value: my-deploy-bucket
    key: functions/payment-processor.zip
  runtime: nodejs22.x
  handler: index.handler
  memorySizeMb: 512
  timeoutSeconds: 30
```

```shell
planton apply -f lambda.yaml
```

This creates the function from the S3 deployment package. An Infra Job tracks the provisioning and streams progress in real time.

### InfraChart

When deploying as part of a multi-resource environment, use references to wire the function to resources deployed in the same InfraPipeline:

```yaml
spec:
  roleArn:
    valueFrom:
      kind: AwsIamRole
      name: lambda-exec-role
      fieldPath: status.outputs.role_arn
  s3:
    bucket:
      valueFrom:
        kind: AwsS3Bucket
        name: lambda-artifacts
        fieldPath: status.outputs.bucket_id
  subnetIds:
    - valueFrom:
        kind: AwsSubnet
        name: private-a
        fieldPath: status.outputs.subnet_id
    - valueFrom:
        kind: AwsSubnet
        name: private-b
        fieldPath: status.outputs.subnet_id
  securityGroupIds:
    - valueFrom:
        kind: AwsSecurityGroup
        name: lambda-sg
        fieldPath: status.outputs.security_group_id
  kmsKeyArn:
    valueFrom:
      kind: AwsKmsKey
      name: lambda-env-key
      fieldPath: status.outputs.key_arn
```

The InfraPipeline resolves the dependency graph, deploys the referenced resources first, then provisions the function with the resolved values.

## Key Configuration

These are the most important decisions when configuring AWS Lambda. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**Code source** — Exactly one of `package` (a zip in an OCI registry, named by `repository` and `digest`), `s3` (a zip in S3), or `imageUri` (an ECR image carrying its own runtime and entrypoint; `imageConfig` can override the entrypoint without rebuilding). A zip needs `runtime` and `handler`. A build that pushes its zip once to the team's registry (`oras push <repository>:<tag> function.zip`) names it in `package`, and every environment deploys those exact bytes: the deploy machine pulls it with its own registry credentials and uploads it to Lambda, directly up to 50 MB or through `packageUploadBucket` beyond. Images suit heavy dependency trees (up to 10 GB).

**Memory buys CPU** — `memorySizeMb` (128–10240) is Lambda's only sizing dial: CPU and network scale linearly with it, and a full vCPU arrives around 1769 MB. For CPU-bound code, a larger size often costs less overall by finishing sooner.

**Architecture** — Empty keeps the AWS default (`x86_64`). Set `arm64` for ~20% better price-performance when your runtime and native dependencies support Graviton.

**VPC attachment travels as a unit** — `subnetIds` and `securityGroupIds` go together, and the optional `fileSystemConfig` (EFS) requires them. Attachment removes default internet access.

**The deploy model** — Enable `publish` to freeze an immutable version on every change, then define `aliases` (e.g. `live`) as the stable invocation targets. `current: true` points an alias at the version each apply publishes, so `live` serves every deploy with no version number in the manifest; `functionVersion` holds an alias on a version you know. A canary is the alias's weight map: `current: true` with `routingAdditionalVersionWeights: {"41": 0.9}` keeps 90% on version 41 and sends 10% to the new one. `snapStart` (JVM cold-start elimination) applies to published versions only. `publishTo: LATEST_PUBLISHED` additionally maintains the `$LATEST.PUBLISHED` head — a moving qualifier that always resolves to the newest published version, which `scalingConfigs` and qualified invocations can pin without naming version numbers. The head is a newer AWS capability still rolling out: regions/accounts without it reject the value at create (`InvalidParameterValueException`) — and AWS creates the function before rejecting the parameter, so clean up the half-created function if a deploy fails on this field. The function URL and the async/runtime-management satellites each take an optional `qualifier` to serve an alias (or version) instead of the unpublished head.

**The execution platform** — Three arms move the function off the default on-demand fleet: `managedInstances` runs it on a Lambda Managed Instances capacity provider (dedicated EC2 capacity AWS manages — steady high throughput, memory beyond 10 GB), `tenantIsolationMode: PER_TENANT` dedicates execution environments to the tenant id callers pass at invoke time (create-time immutable), and `durableConfig` makes invocations durable — AWS checkpoints progress so week-long workflows survive interruption and resume (adding or removing the block replaces the function; per-qualifier `scalingConfigs` pin the environment fleet between a floor and a ceiling).

**Secrets by reference** — `secrets` are variables that carry a Secrets Manager secret's ARN, never its value, and the execution role reads the value at runtime (GetSecretValue, or the AWS Parameters and Secrets Lambda Extension). `valueFromSecretsManager` names a secret the team already keeps (the role must be allowed to read it); `secretValue` is kept by the module in a secret named `<function>/<variable>` that only the role can read. Plain `environment` values stay visible to anyone who reads the function's configuration, so a password never goes there.

**Reserved concurrency is tri-state** — Unset draws from the account pool; a positive value is both a guarantee and a ceiling; an explicit `0` throttles every invocation — the operational kill switch.

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|------------|-------|-------------------|
| **AWS IAM Role** | `roleArn` | `status.outputs.role_arn` |
| **AWS S3 Bucket** | `s3.bucket`, `packageUploadBucket` | `status.outputs.bucket_id` |
| **AWS Secrets Manager Secret** (optional) | `secrets[].valueFromSecretsManager.secret` | `status.outputs.secret_arn` |
| **AWS KMS Key** (optional) | `kmsKeyArn`, `sourceKmsKeyArn` | `status.outputs.key_arn` |
| **AWS Subnet** (optional) | `subnetIds` | `status.outputs.subnet_id` |
| **AWS Security Group** (optional) | `securityGroupIds` | `status.outputs.security_group_id` |
| **AWS SQS Queue** (optional) | `deadLetterTargetArn`, `asyncInvokeConfig.*DestinationArn` | `status.outputs.queue_arn` |
| **AWS EFS Access Point** (optional) | `fileSystemConfig.accessPointArn` | `status.outputs.access_point_arn` |
| **AWS CloudWatch Log Group** (optional) | `loggingConfig.logGroup` | `status.outputs.log_group_name` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference:

| Output | Description | Common Downstream Use |
|--------|-------------|----------------------|
| `function_arn` | The function ARN | Event source mappings, trigger configs, IAM policies |
| `function_name` | The function name | SDK invoke calls, CLI commands, CloudWatch alarms |
| `invoke_arn` | The apigateway-shaped invocation ARN | API Gateway integrations |
| `qualified_arn` | ARN of the most recently published version | Version-pinned invocation (empty when publish is off) |
| `version` | The most recently published version number | Alias definitions, deploy automation |
| `function_url` | The HTTPS endpoint | Webhook registration (empty when no URL is configured) |
| `alias_arns` | Alias ARNs keyed by alias name | Stable invocation targets, e.g. `status.outputs.alias_arns.live` |
| `alias_invoke_arns` | Each alias's API Gateway invoke ARN | REST API integrations and HTTP API authorizers through an alias, e.g. `status.outputs.alias_invoke_arns.live` |
| `log_group_name` | The CloudWatch log group receiving the logs | Log subscriptions, metric filters |

## Common Patterns

Browse the [Presets](#presets) tab for ready-to-deploy configurations.

**Zip-based event handler** — S3 code source, a current runtime, explicit sizing, and a failure destination on the async config. The standard configuration for API endpoints, webhook handlers, and queue workers. Start from the **Zip-Based Lambda Function** preset.

**Container-based function** — ECR image code source for functions with large dependency trees or image-standardized build pipelines. Start from the **Container-Based Lambda Function** preset.

**A function from a registry package** — `package` names the zip a build pushed once, `live` follows each deploy (`current: true`), and secrets reach the code by reference. Triggers point at `status.outputs.alias_arns.live` (or `alias_invoke_arns.live` for API Gateway) with an invoke grant scoped to `qualifier: live`, so events follow what `live` serves. Start from the **Registry Package, Live Alias** preset.

**Traffic-shifted production service** — `publish` on, a `live` alias with a canary weight for progressive rollouts, and provisioned concurrency on the steady alias when cold starts matter.

## Works With

- [**AWS Lambda Event Source Mapping**](/infra/catalog/aws/lambda-event-source-mapping) — wires SQS queues, Kinesis/DynamoDB streams, and Kafka topics into this function
- [**AWS IAM Role**](/infra/catalog/aws/iam-role) — provides the execution role
- [**AWS S3 Bucket**](/infra/catalog/aws/s3-bucket) — holds the zip deployment package
- [**AWS Subnet**](/infra/catalog/aws/subnet) — provides subnets for VPC-attached functions
- [**AWS Security Group**](/infra/catalog/aws/security-group) — controls network access for the function's ENIs
- [**AWS KMS Key**](/infra/catalog/aws/kms-key) — encrypts environment variables and the deployment artifact
- [**AWS SQS Queue**](/infra/catalog/aws/sqs-queue) — receives dead-letter and async failure records
- [**AWS Elastic File System**](/infra/catalog/aws/elastic-file-system) — durable shared storage mounted into the execution environment
- [**AWS CloudWatch Log Group**](/infra/catalog/aws/cloudwatch-log-group) — a managed destination for the function's logs
