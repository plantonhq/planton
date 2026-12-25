# AWS ECS Express Gateway Service

Runs one container image as an HTTPS service with nothing around it to build. ECS Express Mode puts the container on Fargate behind its own address, `https://<id>.ecs.<region>.on.aws`, and provisions and owns the rest: the cluster, an Application Load Balancer shared by up to 25 Express services in a VPC, its certificate and HTTPS listener, security groups, autoscaling, a log group and a deployment alarm. You give an image and two IAM roles; every update rolls out as a canary and rolls back on failure. Express itself carries no charge: you pay for the Fargate tasks, the load balancer and its public addresses, the secrets it keeps, and logs.

## What Gets Created

When you deploy this Infra Component, the IaC module provisions:

- **ECS Express Gateway Service** — the service, its container, size, health check, network placement and scaling target; AWS creates the load balancer, certificate, listener, security groups, scalable target, log group and alarm with the infrastructure role
- **Secrets Manager secrets** — one per variable whose value this component keeps (`secretValue`), named `<service>/<variable>` and readable only by the execution role
- **AWS Tags** — resource metadata tags (organization, environment, resource kind, resource ID) on the service and its kept secrets

## Before You Deploy

### Planton Setup

- **AWS Provider Connection** — an active connection in the Connect module with credentials for the target AWS account. Map it as the default for your environment, or specify it explicitly when creating the Infra Component.
- **Infrastructure role** — an AWS IAM Role trusting `ecs.amazonaws.com` with the AWS managed policy `AmazonECSInfrastructureRoleforExpressGatewayServices`, referenced by its `role_arn` output. Set once: a different role replaces the service.
- **Execution role** — an AWS IAM Role trusting `ecs-tasks.amazonaws.com` with `AmazonECSTaskExecutionRolePolicy`, plus read access to any secret or parameter your variables name.
- **Networking** (optional) — AWS Subnet and AWS Security Group resources when the service should run outside the default VPC.

### AWS Account

- **Permissions** — the credentials used by the Provider Connection need `ecs:CreateExpressGatewayService`, `ecs:DescribeExpressGatewayService`, `ecs:UpdateExpressGatewayService`, `ecs:DeleteExpressGatewayService` and ECS tagging, `iam:PassRole` on the three roles, and, for kept secrets, Secrets Manager create, read, write and delete on those secrets. A deploy's online check reads the service (`ecs:DescribeServices`) and, when a rollout fails, its stopped tasks (`ecs:ListTasks`, `ecs:DescribeTasks`) to say why a task stopped.
- **A default VPC, or your own subnets** — with no `network`, AWS places the service in the default VPC's subnets.
- **Egress for private tasks** — tasks in private subnets pull images and reach AWS APIs through a NAT gateway or VPC endpoints.

## Deploy

### Console

Open the deployment store, find **AWS ECS Express Gateway Service**, and click **Deploy**. The creation wizard walks you through preset selection, environment and connection configuration, and spec fields. Start from the **Public Web Service** preset in the [Presets](#presets) tab for a working baseline.

### CLI

Create a manifest and apply it:

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsEcsExpressGatewayService
metadata:
  name: api
  org: acme-corp
  env: prod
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
  healthCheckPath: /health
```

```bash
planton apply -f api.yaml
```

The InfraPipeline deploys the two roles first, then creates the service against their outputs; `status.outputs.endpoint` carries its HTTPS address.

### InfraChart

```yaml
# The two roles and the service, wired by reference.
apiVersion: aws.planton.dev/v1alpha1
kind: AwsIamRole
metadata:
  name: ecs-express-infrastructure
spec:
  region: us-west-2
  managedPolicyArns:
    - value: arn:aws:iam::aws:policy/service-role/AmazonECSInfrastructureRoleforExpressGatewayServices
  trustPolicy:
    Version: "2012-10-17"
    Statement:
      - Effect: Allow
        Principal:
          Service: ecs.amazonaws.com
        Action: sts:AssumeRole
---
apiVersion: aws.planton.dev/v1alpha1
kind: AwsIamRole
metadata:
  name: ecs-task-execution
spec:
  region: us-west-2
  managedPolicyArns:
    - value: arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy
  trustPolicy:
    Version: "2012-10-17"
    Statement:
      - Effect: Allow
        Principal:
          Service: ecs-tasks.amazonaws.com
        Action: sts:AssumeRole
---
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
```

## Key Configuration

These are the most important decisions when configuring an Express service. Explore the full field reference in the [API Explorer](#api-explorer) tab.

**Express or full ECS** — Express runs one container per task behind a load balancer AWS manages. Choose AWS ECS Service (with an AWS ECS Cluster, an AWS ECS Task Definition and your own load balancer) for several containers per task, sidecars, EC2 or Spot capacity, Service Connect, or a listener you control.

**The two roles** — the infrastructure role lets ECS build and remove the load balancer, certificate, security groups, scaling and alarm; AWS cannot change it on a running service, so a different one replaces the service and its address. The execution role pulls the image, writes logs and reads the secrets your variables name. Add a task role when the code calls AWS APIs.

**Each variable takes its value one way** — `value` for plain configuration (anyone who can describe the service reads it); `secretValue` for a value this component keeps in its own Secrets Manager secret; `valueFromSecretsManager` for your own secret by ARN, or one key of a JSON secret with `jsonKey`; `valueFromParameterStore` for a parameter. The execution role must be allowed to read your own secrets and parameters — `AmazonECSTaskExecutionRolePolicy` reads none.

**Size is the cost lever** — `cpu` and `memory` must be one of Fargate's pairs (1024 and 2048 by default); every running task bills its size per second, and `scalingTarget.minTaskCount` tasks run even when idle.

**Placement decides who can reach it** — with no `network`, the default VPC's subnets give a public address. The first Express service in a VPC fixes which subnets the VPC's shared load balancer uses: private subnets make every Express service in that VPC internal.

**Scale on the signal that fits** — `AVERAGE_CPU` (the default, at 60%), `AVERAGE_MEMORY`, or `REQUEST_COUNT_PER_TARGET` (requests per task per minute), between `minTaskCount` (1) and `maxTaskCount` (20).

## Outputs and Dependencies

### What This Kind Consumes

| Dependency | Field | Reference Path |
|------------|-------|-------------------|
| **AWS IAM Role** | `infrastructureRole`, `executionRole`, `taskRole` | `status.outputs.role_arn` |
| **AWS ECS Cluster** | `cluster` | `status.outputs.cluster_arn` |
| **AWS Subnet** | `network.subnets[]` | `status.outputs.subnet_id` |
| **AWS Security Group** | `network.securityGroups[]` | `status.outputs.security_group_id` |
| **AWS Secrets Manager Secret** | `primaryContainer.environment[].valueFromSecretsManager.secret`, `primaryContainer.repositoryCredentials` | `status.outputs.secret_arn` |
| **AWS SSM Parameter** | `primaryContainer.environment[].valueFromParameterStore.parameter` | `status.outputs.parameter_arn` |
| **AWS CloudWatch Log Group** | `primaryContainer.awsLogsConfiguration.logGroup` | `status.outputs.log_group_name` |

### What This Kind Provides

After provisioning, `status.outputs` contains values that downstream Infra Components can reference:

| Output | Description | Common Downstream Use |
|--------|-------------|----------------------|
| `endpoint` | The service's HTTPS address | A DNS CNAME, another service's configuration, a health monitor |
| `ingress_access_type` | `PUBLIC` or `PRIVATE` | Knowing whether the address is reachable from the internet |
| `service_arn` | Amazon Resource Name of the service | IAM policies, event rules, auditing |
| `service_name` | The service's name | `aws ecs describe-express-gateway-service` |
| `service_revision_arn` | The revision currently deployed | Recording exactly which rollout is live |
| `cluster` | The cluster the service runs in | Cluster-level dashboards and Container Insights |

## Common Patterns

Browse the [Presets](#presets) tab for ready-to-deploy configurations.

**Public web service** — an image, two roles, AWS's defaults, a health path: live on the internet in one deploy. Start from the **Public Web Service** preset.

**Internal API** — private subnets in two zones, your own security group, request-count scaling between 2 and 10 tasks. Start from the **Private Service, Scaled on Requests** preset.

**Service with secrets** — a kept API key and one key of the team's own database secret, read by ARN. Start from the **Service with Secrets** preset.

## Works With

- [**AWS IAM Role**](/infra-catalog/aws-iam-role) — the infrastructure, execution and task roles.
- [**AWS Secrets Manager Secret**](/infra-catalog/aws-secrets-manager-secret) — secrets a variable reads by ARN, and private registry credentials.
- [**AWS SSM Parameter**](/infra-catalog/aws-ssm-parameter) — parameters a variable reads by ARN.
- [**AWS Subnet**](/infra-catalog/aws-subnet) and [**AWS Security Group**](/infra-catalog/aws-security-group) — placement and egress outside the default VPC.
- [**AWS ECR Repo**](/infra-catalog/aws-ecr-repo) — where the image lives; the execution role pulls it.
- [**AWS CloudWatch Log Group**](/infra-catalog/aws-cloudwatch-log-group) — a log group you own, with its retention and encryption.
- [**AWS ECS Service**](/infra-catalog/aws-ecs-service) — the full ECS path, when one container behind a managed load balancer is not enough.
