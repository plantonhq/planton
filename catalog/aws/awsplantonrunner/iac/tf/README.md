# Terraform Module to Deploy AwsPlantonRunner

This module provisions a standing Planton runner appliance on ECS
Fargate: the runner token in the `<name>-token` Secrets Manager secret
(zero-day recovery window -- the token is re-mintable credential
material -- injected into the container by the ECS agent at task
start; the secret's own resource policy lets only the execution role
read it), the execution role (image pull and logs, through the AWS
managed execution policy), the runtime IAM role (the runner's own AWS
identity -- created permissionless, or the referenced `task_role`
passed through), an explicit-retention CloudWatch log group, an
outbound-only security group in the VPC derived from the first
referenced subnet, a dedicated ECS cluster, the task definition, and a
Fargate service holding exactly one runner.

The container's environment contract: `PLANTON_RUNNER_TOKEN` (resolved
from the secret by the ECS agent), `PLANTON_RUNNER_NAME` (the
registration name, `<env>-<metadata.name>` or `metadata.name` outside
an environment), `PLANTON_RUNNER_ENDPOINT` only when a control-plane
endpoint is declared (omitted, the runner's built-in hosted default
applies), `PORT` 50051, `LOG_LEVEL` info, and `STOP_GRACE` 120s, the same
value as the container's `stopTimeout` (Fargate's maximum), so a replaced
runner finishes its running infra jobs for all but the last 45 seconds. No execution-mode
variable exists: the runner self-configures its mode from the join
response.

The service deliberately does not gate on task steady state: the
runner's readiness contract is its work queue (operations wait there
until the worker polls), never ECS task liveness.

When the connection's Access Granting names roles, both roles the
module creates carry the connection's permissions boundary, which
Planton delivers as `TF_VAR_permissions_boundary_arn` (declared in
`permissions_boundary.tf`; empty, the roles carry none).

`variables.tf` reflects the proto schema for `AwsPlantonRunner`.

## Usage

Use the Planton CLI (tofu) with the default local backend:

```shell
planton tofu init --manifest e2e/manifest.yaml
planton tofu plan --manifest e2e/manifest.yaml
planton tofu apply --manifest e2e/manifest.yaml --auto-approve
planton tofu destroy --manifest e2e/manifest.yaml --auto-approve
```

**Note**: AWS provider credentials are provided via IaC input (CLI), not in the manifest `spec`.

See [`e2e/manifest.yaml`](../../e2e/manifest.yaml) for a minimal test manifest.
