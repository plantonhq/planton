# Terraform Module to Deploy AwsEcsExpressGatewayService

This module declares one `aws_ecs_express_gateway_service`. AWS provisions
and owns everything around it -- the shared HTTPS load balancer, its
certificate, security groups, autoscaling, the log group and the deployment
alarm -- so the module never creates the roles, the cluster or the network
it references.

It also keeps every `secret_value` variable in its own Secrets Manager
secret (`secrets.tf`), named `<service>/<variable>`, readable only by the
execution role through the secret's resource policy, and points the
variable at the stored version (`<arn>:::<version-id>`), so a changed value
rolls the service. Variables from your own Secrets Manager secrets render in
ECS's `<arn>:<json-key>:<version-stage>:<version-id>` grammar, and
parameters by ARN. Unset cpu, memory, health path, port and scaling take
AWS's own defaults.

Generated `variables.tf` reflects the proto schema for
`AwsEcsExpressGatewayService`.

## Usage

Use the Planton CLI (tofu) with the default local backend:

```shell
planton tofu init --manifest e2e/manifest.yaml
planton tofu plan --manifest e2e/manifest.yaml
planton tofu apply --manifest e2e/manifest.yaml --auto-approve
planton tofu destroy --manifest e2e/manifest.yaml --auto-approve
```

**Note**: Credentials are provided via IaC input (CLI), not in the manifest `spec`.

For a working example, see [`e2e/manifest.yaml`](../../e2e/manifest.yaml).
