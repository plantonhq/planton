# Public Web Service

This preset runs one container image as a public HTTPS service with
nothing else to build: AWS puts it behind its own load balancer and
certificate in the default VPC, scales it between 1 and 20 tasks on
average CPU, and gives it an address like
`https://<id>.ecs.<region>.on.aws`.

## When to Use

- A web app, an API or a webhook receiver that should be on the internet
  today, without a cluster, a load balancer or a certificate to run
- The first service of a small team on AWS

## Key Configuration Choices

- **Two roles, composed by reference** -- the infrastructure role
  (`AmazonECSInfrastructureRoleforExpressGatewayServices`, trusting
  `ecs.amazonaws.com`) lets ECS build the load balancer, certificate and
  scaling; the execution role (`AmazonECSTaskExecutionRolePolicy`,
  trusting `ecs-tasks.amazonaws.com`) pulls the image and writes logs
- **`containerPort: 8080`** -- the port the app listens on; the load
  balancer sends traffic and health checks there
- **`healthCheckPath: /health`** -- a task that does not answer it with a
  2xx is replaced, and a deploy whose new tasks never pass rolls back
- **1 vCPU and 2 GiB** -- AWS's own default size, a sound start for most
  web apps; every running task bills its size per second

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<service-name>` | Name of the service (and its name in ECS) | Your service's name (e.g., `api`) |
| `<aws-region>` | AWS region code | Your deployment region |
| `<infrastructure-role-resource-name>` | AwsIamRole carrying the Express infrastructure policy | Your role manifest's `metadata.name` |
| `<execution-role-resource-name>` | AwsIamRole carrying AmazonECSTaskExecutionRolePolicy | Your role manifest's `metadata.name` |
| `<image-uri>` | The container image, tag or digest pinned | Your ECR repository or registry |

## Common Additions

- `taskRole` when the code calls AWS APIs (S3, DynamoDB, SQS)
- `primaryContainer.environment` for configuration and secrets
- `scalingTarget.minTaskCount: 2` to stay up through a task's replacement
