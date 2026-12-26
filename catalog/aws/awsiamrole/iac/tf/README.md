# Terraform Module to Deploy AwsIamRole

This module provisions an AWS IAM role with support for trust policies, managed policies, and inline policies.
It includes configurable role paths, descriptions, and comprehensive policy management capabilities.

When the connection's Access Granting names roles, the role carries the connection's permissions boundary, which Planton delivers as `TF_VAR_permissions_boundary_arn` (declared in `permissions_boundary.tf`). A spec that sets its own `permissions_boundary` under such a connection is refused at plan, never silently overridden, unless that boundary is one the deployment accepts: the cluster add-on boundary a connection with Cluster add-on permissions turned on lets its identity create roles with, delivered as `TF_VAR_accepted_permissions_boundary_arns`. The role then keeps its own boundary.

Generated `variables.tf` reflects the proto schema for `AwsIamRole`.

## Usage

Use the Planton CLI (tofu) with the default local backend:

```shell
planton tofu init --manifest e2e/manifest.yaml
planton tofu plan --manifest e2e/manifest.yaml
planton tofu apply --manifest e2e/manifest.yaml --auto-approve
planton tofu destroy --manifest e2e/manifest.yaml --auto-approve
```

**Note**: Credentials are provided via IaC input (CLI), not in the manifest `spec`.

For more examples, see `../../e2e/manifest.yaml` and [`e2e/manifest.yaml`](../../e2e/manifest.yaml).

