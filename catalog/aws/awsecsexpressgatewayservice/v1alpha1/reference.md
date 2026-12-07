# AwsEcsExpressGatewayService

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `aws.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

AwsEcsExpressGatewayServiceSpec defines an ECS Express Mode service: one
container image that AWS runs on Fargate and puts behind its own HTTPS
address, from nothing more than the image and two IAM roles.

AWS provisions and owns everything around the container: the cluster
("default" unless one is named), an Application Load Balancer shared by up
to 25 Express services in the same VPC, its ACM certificate and HTTPS
listener, security groups, Application Auto Scaling (1 to 20 tasks on
average CPU by default), a CloudWatch log group, and a deployment alarm.
Every update rolls out as a canary deployment. The service answers at its
own address (outputs.endpoint, "https://<id>.ecs.<region>.on.aws"); no
load balancer, listener, target group or certificate is declared here, and
none can be: AWS manages them and offers no custom domain.

Choose Express when one HTTP service per name is the whole job: a web app,
an API, a webhook receiver. Choose AwsEcsService (with an AwsEcsCluster,
an AwsEcsTaskDefinition and your own load balancer) when you need several
containers per task, a sidecar, EC2 or Spot capacity, Service Connect,
blue/green with lifecycle hooks, or a listener you control.

There is no extra charge for Express itself: the service pays for its
Fargate tasks (cpu and memory, per second), its share of the load
balancer, and its logs.

## Example

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsEcsExpressGatewayService
metadata:
  name: awsecsexpressgatewayservice-demo
spec:
  region: us-west-2
  infrastructureRole:
    value: arn:aws:iam::123456789012:role/ecsExpressInfrastructureRole
  executionRole:
    value: arn:aws:iam::123456789012:role/ecsTaskExecutionRole
  taskRole:
    value: arn:aws:iam::123456789012:role/api-task
  primaryContainer:
    image: 123456789012.dkr.ecr.us-west-2.amazonaws.com/api:1.4.2
    containerPort: 8080
    command: ["gunicorn", "app:app", "--bind", "0.0.0.0:8080"]
    environment:
      - name: LOG_LEVEL
        value: info
      - name: API_TOKEN
        secretValue: not-a-real-token
      - name: DB_PASSWORD
        valueFromSecretsManager:
          secret:
            value: arn:aws:secretsmanager:us-west-2:123456789012:secret:api/db-AbCdEf
          jsonKey: password
      - name: FEATURE_FLAGS
        valueFromParameterStore:
          parameter:
            value: arn:aws:ssm:us-west-2:123456789012:parameter/api/flags
    awsLogsConfiguration:
      logGroup:
        value: /api/service
      logStreamPrefix: api
  cpu: 1024
  memory: 2048
  healthCheckPath: /health
  network:
    subnets:
      - value: subnet-0123456789abcdef0
      - value: subnet-0fedcba9876543210
    securityGroups:
      - value: sg-0123456789abcdef0
  scalingTarget:
    autoScalingMetric: REQUEST_COUNT_PER_TARGET
    autoScalingTargetValue: 1000
    minTaskCount: 2
    maxTaskCount: 10
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.region` | `string` | yes |  |  |
| `spec.infrastructureRole` | `string \| valueFrom` | yes |  | AwsIamRole (`status.outputs.role_arn`) |
| `spec.executionRole` | `string \| valueFrom` | yes |  | AwsIamRole (`status.outputs.role_arn`) |
| `spec.taskRole` | `string \| valueFrom` |  |  | AwsIamRole (`status.outputs.role_arn`) |
| `spec.cluster` | `string \| valueFrom` |  |  | AwsEcsCluster (`status.outputs.cluster_arn`) |
| `spec.primaryContainer` | `AwsEcsExpressGatewayServiceContainer` | yes |  |  |
| `spec.primaryContainer.image` | `string` | yes |  |  |
| `spec.primaryContainer.containerPort` | `int32` |  | `80` |  |
| `spec.primaryContainer.command` | `[]string` |  |  |  |
| `spec.primaryContainer.environment` | `[]AwsEcsExpressGatewayServiceEnvVar` |  |  |  |
| `spec.primaryContainer.environment[].name` | `string` | yes |  |  |
| `spec.primaryContainer.environment[].value` | `string` (no secrets: use `secretValue`) |  |  |  |
| `spec.primaryContainer.environment[].secretValue` | `string` (sensitive) (by name: `valueFromSecretsManager`) |  |  |  |
| `spec.primaryContainer.environment[].valueFromSecretsManager` | `AwsEcsExpressGatewayServiceSecretsManagerSource` |  |  |  |
| `spec.primaryContainer.environment[].valueFromSecretsManager.secret` | `string \| valueFrom` | yes |  | AwsSecretsManagerSecret (`status.outputs.secret_arn`) |
| `spec.primaryContainer.environment[].valueFromSecretsManager.jsonKey` | `string` |  |  |  |
| `spec.primaryContainer.environment[].valueFromSecretsManager.versionStage` | `string` |  |  |  |
| `spec.primaryContainer.environment[].valueFromSecretsManager.versionId` | `string` |  |  |  |
| `spec.primaryContainer.environment[].valueFromParameterStore` | `AwsEcsExpressGatewayServiceParameterStoreSource` |  |  |  |
| `spec.primaryContainer.environment[].valueFromParameterStore.parameter` | `string \| valueFrom` | yes |  | AwsSsmParameter (`status.outputs.parameter_arn`) |
| `spec.primaryContainer.repositoryCredentials` | `string \| valueFrom` |  |  | AwsSecretsManagerSecret (`status.outputs.secret_arn`) |
| `spec.primaryContainer.awsLogsConfiguration` | `AwsEcsExpressGatewayServiceLogs` |  |  |  |
| `spec.primaryContainer.awsLogsConfiguration.logGroup` | `string \| valueFrom` | yes |  | AwsCloudwatchLogGroup (`status.outputs.log_group_name`) |
| `spec.primaryContainer.awsLogsConfiguration.logStreamPrefix` | `string` | yes | `ecs` |  |
| `spec.cpu` | `int32` |  | `1024` |  |
| `spec.memory` | `int32` |  | `2048` |  |
| `spec.healthCheckPath` | `string` |  | `/` |  |
| `spec.network` | `AwsEcsExpressGatewayServiceNetwork` |  |  |  |
| `spec.network.subnets` | `[]string \| valueFrom` |  |  | AwsSubnet (`status.outputs.subnet_id`) |
| `spec.network.securityGroups` | `[]string \| valueFrom` |  |  | AwsSecurityGroup (`status.outputs.security_group_id`) |
| `spec.scalingTarget` | `AwsEcsExpressGatewayServiceScalingTarget` |  |  |  |
| `spec.scalingTarget.autoScalingMetric` | `string` |  | `AVERAGE_CPU` |  |
| `spec.scalingTarget.autoScalingTargetValue` | `int32` |  | `60` |  |
| `spec.scalingTarget.minTaskCount` | `int32` |  | `1` |  |
| `spec.scalingTarget.maxTaskCount` | `int32` |  | `20` |  |

## Field Details

### spec.region

`string` · required

The AWS region the service is created in. The roles, the cluster, the
subnets and every secret the service reads must be in the same region.
Example: "us-west-2", "eu-west-1".

- rule: {"string":{"minLen":"1"}}

### spec.infrastructureRole

`string | valueFrom` · required

The infrastructure role: the IAM role ECS assumes to create and manage
the service's load balancer, certificate, security groups, scaling and
alarms. It trusts "ecs.amazonaws.com" and carries the AWS managed policy
AmazonECSInfrastructureRoleforExpressGatewayServices
(arn:aws:iam::aws:policy/service-role/AmazonECSInfrastructureRoleforExpressGatewayServices).
ECS uses it only while it creates, updates or deletes the service.
Set once: AWS cannot change it on a running service, so a different
role replaces the service (and its address).
Reference an AwsIamRole's role_arn output or pass a literal role ARN.

- references: AwsIamRole (`status.outputs.role_arn`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsIamRole, name: <that resource's name>, fieldPath: status.outputs.role_arn}} -- a bare string does not parse

### spec.executionRole

`string | valueFrom` · required

The task execution role: the IAM role the ECS agent uses to pull the
image, write the container's logs, and read every secret the variables
name. It trusts "ecs-tasks.amazonaws.com" and carries the AWS managed
policy AmazonECSTaskExecutionRolePolicy (image pulls from ECR and log
writes). That policy reads no secrets: a variable that names your own
Secrets Manager secret or Parameter Store parameter needs this role
allowed to read it (secretsmanager:GetSecretValue or ssm:GetParameters,
on the role or in the secret's resource policy). Values this component
keeps (secret_value) need nothing: their secrets let this role read them.
Reference an AwsIamRole's role_arn output or pass a literal role ARN.

- references: AwsIamRole (`status.outputs.role_arn`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsIamRole, name: <that resource's name>, fieldPath: status.outputs.role_arn}} -- a bare string does not parse

### spec.taskRole

`string | valueFrom`

The task role: the application's own AWS identity, the credentials the
AWS SDKs inside the container pick up. It trusts
"ecs-tasks.amazonaws.com" and holds exactly what the code calls (an S3
bucket, a DynamoDB table, a queue). Leave unset for a service that calls
no AWS API.
Reference an AwsIamRole's role_arn output or pass a literal role ARN.

- references: AwsIamRole (`status.outputs.role_arn`)
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsIamRole, name: <that resource's name>, fieldPath: status.outputs.role_arn}} -- a bare string does not parse

### spec.cluster

`string | valueFrom`

The ECS cluster the service runs in, by name or ARN. Unset uses the
account's "default" cluster, which AWS creates on the first Express
service if it does not exist. Name one to keep a team's services apart
(cluster-level Container Insights, capacity, permissions).
Reference an AwsEcsCluster's cluster_arn output or pass a literal.

- references: AwsEcsCluster (`status.outputs.cluster_arn`)
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsEcsCluster, name: <that resource's name>, fieldPath: status.outputs.cluster_arn}} -- a bare string does not parse

### spec.primaryContainer

`AwsEcsExpressGatewayServiceContainer` · required

The one container the service runs: its image, port, command and
variables. Deployment pipelines set the built image at `image` on every
deploy (the image-slot contract): the service runs exactly one
container, so there is no sidecar to leave alone.

- rule: {"required":true}
- rule: each environment variable name may appear only once

### spec.primaryContainer.image

`string` · required

The container image: an ECR URI ("<account>.dkr.ecr.<region>.amazonaws.com/api:1.4.2"),
a public registry image ("public.ecr.aws/nginx/nginx:latest"), or a
private registry image with repository_credentials. A new tag or digest
rolls the service through a canary deployment. Pin a tag or digest for
anything you deploy twice: "latest" changes under you.

- rule: {"required":true,"string":{"minLen":"1"}}

### spec.primaryContainer.containerPort

`int32` · optional (explicit presence)

The port the container listens on; the load balancer sends traffic and
health checks there.

- default: `80`
- rule: {"int32":{"lte":65535,"gte":1}}

### spec.primaryContainer.command

`[]string`

Overrides the image's CMD, as the exec form: ["gunicorn", "app:app",
"--bind", "0.0.0.0:8080"]. Unset runs the image's own command.

### spec.primaryContainer.environment

`[]AwsEcsExpressGatewayServiceEnvVar`

The container's environment variables. Each takes its value one way: a
literal, a secret this component keeps for you, your own Secrets
Manager secret, or your own Parameter Store parameter.

- rule: an environment variable takes exactly one of a literal value, a secret_value, a value_from_secrets_manager, or a value_from_parameter_store

### spec.primaryContainer.environment[].name

`string` · required

Variable name, e.g. "DATABASE_URL". Must not start with a digit.

- rule: {"required":true,"string":{"maxLen":"255","pattern":"^[A-Za-z_][A-Za-z0-9_.-]*$"}}

### spec.primaryContainer.environment[].value

`string` · no secrets

Literal value, written into the service's configuration where anyone
who can describe the service reads it. Fine for configuration; never a
credential: a credential goes in secret_value (or a value_from_*).

- secrets: this value is stored where anyone who can view the resource reads it, so a secret reference (`$secret/...`) here is refused -- put a secret in `secretValue`, which keeps it in a secret store the workload reads by reference
### spec.primaryContainer.environment[].secretValue

`string` · sensitive

A secret value this component keeps for you. It creates one Secrets
Manager secret for this variable, named "<service>/<variable>", whose
resource policy lets only the execution role read it, stores the value
as a version, and points the variable at that exact version: the
service's configuration carries the secret's ARN, never the value. A
changed value stores a new version and rolls the service, so rotation
is a deploy. Destroying the service deletes the secret at once (no
recovery window: the value's owner still holds it). A platform whose
secret already lives in this account's and region's Secrets Manager may
instead hand the service that secret's ARN in value_from_secrets_manager,
naming the execution role in the secret's own policy, so no copy is kept.

- by name: when the secret a reference names already lives in the organization's own AWS Secrets Manager, a platform may put the secret's ARN (and the JSON key to read, if any) in `valueFromSecretsManager` instead, which the workload's execution role reads when a task starts (so it must be allowed to read the secret), so the value never passes through the platform or the module
### spec.primaryContainer.environment[].valueFromSecretsManager

`AwsEcsExpressGatewayServiceSecretsManagerSource`

A Secrets Manager secret you already own, read by the execution role
when each task starts. The value never passes through this component.

- rule: set version_stage or version_id, not both

### spec.primaryContainer.environment[].valueFromSecretsManager.secret

`string | valueFrom` · required

The secret's ARN. Reference an AwsSecretsManagerSecret's secret_arn
output or pass a literal ARN.

- references: AwsSecretsManagerSecret (`status.outputs.secret_arn`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsSecretsManagerSecret, name: <that resource's name>, fieldPath: status.outputs.secret_arn}} -- a bare string does not parse

### spec.primaryContainer.environment[].valueFromSecretsManager.jsonKey

`string`

One key of a JSON secret: with {"username": "app", "password": "..."},
json_key "password" gives the variable just the password. Unset gives
the variable the whole secret string.

### spec.primaryContainer.environment[].valueFromSecretsManager.versionStage

`string`

The version stage to read, e.g. "AWSPREVIOUS". Unset reads
"AWSCURRENT". Mutually exclusive with version_id.

### spec.primaryContainer.environment[].valueFromSecretsManager.versionId

`string`

The exact version to read. Unset reads the current version, so a new
version reaches tasks that start after it is stored. Mutually exclusive
with version_stage.

### spec.primaryContainer.environment[].valueFromParameterStore

`AwsEcsExpressGatewayServiceParameterStoreSource`

A Systems Manager Parameter Store parameter you already own (a String
or SecureString), read by the execution role when each task starts.

### spec.primaryContainer.environment[].valueFromParameterStore.parameter

`string | valueFrom` · required

The parameter's ARN. Reference an AwsSsmParameter's parameter_arn
output or pass a literal ARN.

- references: AwsSsmParameter (`status.outputs.parameter_arn`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsSsmParameter, name: <that resource's name>, fieldPath: status.outputs.parameter_arn}} -- a bare string does not parse

### spec.primaryContainer.repositoryCredentials

`string | valueFrom`

The Secrets Manager secret holding the username and password for a
private registry outside ECR (Docker Hub, GitHub Container Registry),
as a JSON object {"username": "...", "password": "..."}. The execution
role must be allowed to read it. Not needed for ECR or public images.
Reference an AwsSecretsManagerSecret's secret_arn output or pass a
literal secret ARN.

- references: AwsSecretsManagerSecret (`status.outputs.secret_arn`)
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsSecretsManagerSecret, name: <that resource's name>, fieldPath: status.outputs.secret_arn}} -- a bare string does not parse

### spec.primaryContainer.awsLogsConfiguration

`AwsEcsExpressGatewayServiceLogs`

Where the container's stdout and stderr go. Unset, AWS creates a log
group named "/aws/ecs/<cluster>/<service>-<suffix>" with the stream
prefix "ecs".

### spec.primaryContainer.awsLogsConfiguration.logGroup

`string | valueFrom` · required

The CloudWatch Logs group, by name. Reference an
AwsCloudwatchLogGroup's log_group_name output (to own its retention and
encryption) or pass a literal name.

- references: AwsCloudwatchLogGroup (`status.outputs.log_group_name`)
- rule: {"required":true}
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsCloudwatchLogGroup, name: <that resource's name>, fieldPath: status.outputs.log_group_name}} -- a bare string does not parse

### spec.primaryContainer.awsLogsConfiguration.logStreamPrefix

`string` · required · optional (explicit presence)

The prefix of each task's log stream name ("<prefix>/<container>/<task-id>").

- default: `ecs`
- rule: {"string":{"minLen":"1"}}

### spec.cpu

`int32` · optional (explicit presence)

CPU units per task: 256 (.25 vCPU), 512, 1024 (1 vCPU), 2048, 4096,
8192 or 16384. Express runs Fargate tasks, so cpu and memory must be one
of Fargate's pairs (see memory). The single biggest cost lever: every
running task bills its cpu and memory per second.

- default: `1024`
- rule: {"int32":{"in":[256,512,1024,2048,4096,8192,16384]}}

### spec.memory

`int32` · optional (explicit presence)

Memory per task, in MiB, paired with cpu as Fargate allows:
256 cpu: 512, 1024 or 2048. 512 cpu: 1024 to 4096. 1024 cpu: 2048 to
8192. 2048 cpu: 4096 to 16384. 4096 cpu: 8192 to 30720 (each in 1024
steps). 8192 cpu: 16384 to 61440 in 4096 steps. 16384 cpu: 32768 to
122880 in 8192 steps.

- default: `2048`
- rule: {"int32":{"gte":512}}

### spec.healthCheckPath

`string` · optional (explicit presence)

The path the load balancer's health check requests. It must start with
"/" and may carry a query string ("/health", "/ping?format=json"). A
task that does not answer it with a 2xx is replaced, and a deployment
whose new tasks never pass rolls back.

- default: `/`
- rule: {"string":{"maxLen":"1024","prefix":"/"}}

### spec.network

`AwsEcsExpressGatewayServiceNetwork`

Where the tasks run. Unset places them in the default VPC's subnets with
the security group AWS creates. The first Express service in a VPC fixes
which subnets the VPC's shared load balancer uses: public subnets give a
public address, private subnets an internal one.

### spec.network.subnets

`[]string | valueFrom`

The subnets the tasks run in, in at least two Availability Zones. All
must be in one VPC. Public subnets give the service a public address;
private subnets an internal one, reachable only inside the VPC (private
subnets need a NAT gateway or VPC endpoints to pull images). Reference
AwsSubnet subnet_id outputs or pass literal subnet IDs.

- references: AwsSubnet (`status.outputs.subnet_id`)
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsSubnet, name: <that resource's name>, fieldPath: status.outputs.subnet_id}} -- a bare string does not parse

### spec.network.securityGroups

`[]string | valueFrom`

Security groups for the tasks. Unset, AWS creates one that admits the
load balancer on the container port. Name your own to let the tasks
reach a database or cache that admits only listed groups. Reference
AwsSecurityGroup security_group_id outputs or pass literal group IDs.

- references: AwsSecurityGroup (`status.outputs.security_group_id`)
- rule: write as {value: <literal>} or {valueFrom: {kind: AwsSecurityGroup, name: <that resource's name>, fieldPath: status.outputs.security_group_id}} -- a bare string does not parse

### spec.scalingTarget

`AwsEcsExpressGatewayServiceScalingTarget`

How the service scales. Unset scales between 1 and 20 tasks on average
CPU at 60 percent.

- rule: min_task_count must not exceed max_task_count
- rule: a CPU or memory target is a percent: auto_scaling_target_value must be 100 or less

### spec.scalingTarget.autoScalingMetric

`string` · optional (explicit presence)

The metric to track: "AVERAGE_CPU" (percent), "AVERAGE_MEMORY"
(percent), or "REQUEST_COUNT_PER_TARGET" (requests per task per minute
through the load balancer, the steadiest signal for request-bound web
services).

- default: `AVERAGE_CPU`
- rule: {"string":{"in":["AVERAGE_CPU","AVERAGE_MEMORY","REQUEST_COUNT_PER_TARGET"]}}

### spec.scalingTarget.autoScalingTargetValue

`int32` · optional (explicit presence)

The value AWS keeps the metric at, adding tasks above it and removing
them below it: a percent for AVERAGE_CPU and AVERAGE_MEMORY, a request
count for REQUEST_COUNT_PER_TARGET.

- default: `60`
- rule: {"int32":{"gte":1}}

### spec.scalingTarget.minTaskCount

`int32` · optional (explicit presence)

The fewest tasks the service runs, even when idle. 2 or more keeps the
service up through a task's replacement.

- default: `1`
- rule: {"int32":{"gte":1}}

### spec.scalingTarget.maxTaskCount

`int32` · optional (explicit presence)

The most tasks the service scales to: the ceiling on what a traffic
spike can cost.

- default: `20`
- rule: {"int32":{"gte":1}}

## Validation Rules

- `fargate_cpu_memory_pair`: cpu and memory must be one of Fargate's pairs: 256 cpu takes 512, 1024 or 2048 MiB; 512 takes 1024-4096; 1024 takes 2048-8192; 2048 takes 4096-16384; 4096 takes 8192-30720 (each in 1024 steps); 8192 takes 16384-61440 in 4096 steps; 16384 takes 32768-122880 in 8192 steps

## Outputs

Reference an output from another manifest as `valueFrom: {kind: AwsEcsExpressGatewayService, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.endpoint` | `string` | The service's HTTPS address, "https://<id>.ecs.<region>.on.aws": where users and other services reach it. Point a DNS CNAME here to give it a friendlier name for humans; TLS still presents AWS's certificate for this address. |
| `status.outputs.ingress_access_type` | `string` | Who can reach the address: "PUBLIC" (the internet, when the service runs in public subnets) or "PRIVATE" (only inside the VPC). |
| `status.outputs.service_arn` | `string` | The ARN of the service (e.g. "arn:aws:ecs:us-west-2:123456789012: service/default/api"), the handle for IAM policies, audit tooling and imports. |
| `status.outputs.service_name` | `string` | The service's name (metadata.name), the ECS API's join key together with the cluster. |
| `status.outputs.service_revision_arn` | `string` | The ARN of the service revision currently deployed. It changes with every update, so a downstream that must follow each rollout can key on it. |
| `status.outputs.cluster` | `string` | The cluster the service runs in, as AWS reports it (the "default" cluster's ARN when none was named). |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.infrastructureRole` | AwsIamRole | `status.outputs.role_arn` |
| `spec.executionRole` | AwsIamRole | `status.outputs.role_arn` |
| `spec.taskRole` | AwsIamRole | `status.outputs.role_arn` |
| `spec.cluster` | AwsEcsCluster | `status.outputs.cluster_arn` |
| `spec.primaryContainer.environment[].valueFromSecretsManager.secret` | AwsSecretsManagerSecret | `status.outputs.secret_arn` |
| `spec.primaryContainer.environment[].valueFromParameterStore.parameter` | AwsSsmParameter | `status.outputs.parameter_arn` |
| `spec.primaryContainer.repositoryCredentials` | AwsSecretsManagerSecret | `status.outputs.secret_arn` |
| `spec.primaryContainer.awsLogsConfiguration.logGroup` | AwsCloudwatchLogGroup | `status.outputs.log_group_name` |
| `spec.network.subnets` | AwsSubnet | `status.outputs.subnet_id` |
| `spec.network.securityGroups` | AwsSecurityGroup | `status.outputs.security_group_id` |

## See Also

- [Overview](../README.md)
