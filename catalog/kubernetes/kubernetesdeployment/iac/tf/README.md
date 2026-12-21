# Terraform Module to Deploy a Microservice on Kubernetes

## Namespace Management

This module supports flexible namespace management through the `create_namespace` variable:

- **`create_namespace = true`**: The module creates the namespace with appropriate labels. Use this for new deployments.
- **`create_namespace = false`**: The module uses an existing namespace without creating it. The namespace must already exist in the cluster. Use this when:
  - Multiple deployments share the same namespace
  - Namespaces are managed centrally
  - Using GitOps workflows where namespaces are managed separately

## Usage Commands

```shell
planton tofu init --manifest e2e/manifest.yaml --backend-type s3 \
  --backend-config="bucket=planton-tf-state-backend" \
  --backend-config="dynamodb_table=planton-tf-state-backend-lock" \
  --backend-config="region=ap-south-2" \
  --backend-config="key=kubernetes-stacks/test-microservice-on-kuberentes.tfstate"
```

```shell
planton tofu plan --manifest e2e/manifest.yaml
```

```shell
planton tofu apply --manifest e2e/manifest.yaml --auto-approve
```

```shell
planton tofu destroy --manifest e2e/manifest.yaml --auto-approve
```

## How the workload is applied

The Deployment arrives whole in the `workload_object` variable, rendered by the same Go renderer the Pulumi module uses (`pkg/kubernetes/workload`), in Kubernetes' own JSON. The module applies it verbatim with `kubectl_manifest` and server-side apply, so every PodSpec and Container field the spec carries, every volume source included, is written identically by both engines.

The rendered object never carries `spec.replicas`. When the spec declares `availability.replicas` and the inline HPA is off, a second `kubectl_manifest` (`replicas`) holds the count under its own field manager; otherwise the HPA, an external autoscaler or Kubernetes owns the live count, and no apply moves it.
