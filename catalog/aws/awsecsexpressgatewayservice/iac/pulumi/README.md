# Pulumi Module to Deploy AwsEcsExpressGatewayService

This module declares one `aws.ecs.ExpressGatewayService`, matching the
OpenTofu module resource for resource. AWS provisions and owns everything
around it -- the shared HTTPS load balancer, its certificate, security
groups, autoscaling, the log group and the deployment alarm -- so the module
never creates the roles, the cluster or the network it references.

- `module/secrets.go` keeps every `secret_value` variable in its own Secrets
  Manager secret, named `<service>/<variable>`, readable only by the
  execution role, and pins the stored version into the variable's
  `valueFrom`.
- `module/service.go` renders the container: literal variables to its
  environment, and every secret it reads (kept values, then your own
  Secrets Manager secrets, then parameters) to its secrets, in the order
  the variables were written.
- `module/outputs.go` exports the address and access type from the
  service's one ingress path, with its ARNs and cluster.

## CLI usage (Planton pulumi)

```bash
# Preview
planton pulumi preview \
  --manifest ../../e2e/manifest.yaml \
  --stack organization/<project>/<stack> \
  --module-dir .

# Update (apply)
planton pulumi update \
  --manifest ../../e2e/manifest.yaml \
  --stack organization/<project>/<stack> \
  --module-dir . \
  --yes

# Destroy
planton pulumi destroy \
  --manifest ../../e2e/manifest.yaml \
  --stack organization/<project>/<stack> \
  --module-dir .
```

**Note**: Credentials are provided via IaC input (CLI), not in the manifest `spec`.

For a working example, see [`e2e/manifest.yaml`](../../e2e/manifest.yaml).
