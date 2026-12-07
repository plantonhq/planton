# AwsEcsExpressGatewayService

Runs one container image as an ECS Express Mode service: AWS puts it on
Fargate behind its own HTTPS address, load balancer, certificate and
scaling, from nothing more than the image and two IAM roles.

## Purpose

Express Mode is AWS's shortest path from an image to a live HTTPS service.
The kind declares the service; AWS provisions and owns everything around
it: the cluster (`default` unless one is named), an Application Load
Balancer shared by up to 25 Express services in a VPC, its ACM certificate
and HTTPS listener, security groups, Application Auto Scaling (1 to 20
tasks on average CPU by default), a log group and a deployment alarm.
Every update rolls out as a canary deployment, and a failing one rolls
back. The service answers at its own address,
`https://<id>.ecs.<region>.on.aws` (`outputs.endpoint`).

Choose it when one HTTP service per name is the whole job. Choose
`AwsEcsService` with an `AwsEcsCluster`, an `AwsEcsTaskDefinition` and
your own load balancer when you need several containers per task, a
sidecar, EC2 or Spot capacity, Service Connect, or a listener you control.

## Key Features

- **Two roles, composed by reference** -- the infrastructure role
  (`AmazonECSInfrastructureRoleforExpressGatewayServices`, trusting
  `ecs.amazonaws.com`) lets ECS build the load balancer, certificate and
  scaling; the execution role pulls the image, writes logs and reads
  secrets. An optional task role is the code's own AWS identity.
- **Every way to give a variable its value** -- a literal; a value this
  component keeps in its own Secrets Manager secret, readable only by the
  execution role; your own Secrets Manager secret by ARN (or one key of a
  JSON secret); or a Parameter Store parameter. The service's
  configuration carries ARNs, never values.
- **AWS's real defaults, read live** -- 1 vCPU and 2 GiB per task, health
  checks on `/`, port 80, CPU scaling at 60% across 1 to 20 tasks; cpu and
  memory are held to Fargate's legal pairs before anything deploys.
- **Public or private by placement** -- the default VPC's subnets (or your
  public subnets) give a public address; private subnets make the shared
  load balancer internal.
- **Scaling on the signal that fits** -- average CPU, average memory, or
  requests per task through the load balancer, between a floor and a
  ceiling.

## Example

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsEcsExpressGatewayService
metadata:
  name: api
spec:
  region: us-west-2
  infrastructureRole:
    valueFrom:
      kind: AwsIamRole
      name: ecs-express-infrastructure
      fieldPath: status.outputs.role_arn
  executionRole:
    valueFrom:
      kind: AwsIamRole
      name: ecs-task-execution
      fieldPath: status.outputs.role_arn
  primaryContainer:
    image: 123456789012.dkr.ecr.us-west-2.amazonaws.com/api:1.4.2
    containerPort: 8080
    environment:
      - name: LOG_LEVEL
        value: info
      - name: DB_PASSWORD
        valueFromSecretsManager:
          secret:
            valueFrom:
              kind: AwsSecretsManagerSecret
              name: api-db
              fieldPath: status.outputs.secret_arn
          jsonKey: password
  healthCheckPath: /health
```

Outputs: `endpoint` (the HTTPS address), `ingress_access_type` (`PUBLIC`
or `PRIVATE`), `service_arn`, `service_name`, `service_revision_arn`,
`cluster`.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
