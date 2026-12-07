# Private Service, Scaled on Requests

This preset runs an internal service inside your own VPC: its tasks and
the shared load balancer sit in private subnets, so the address answers
only inside the VPC. It scales on requests per task between 2 and 10
tasks, and its own security group lets it reach a database or cache.

## When to Use

- An internal API other services call, never the internet
- A request-bound web service whose CPU lags behind its traffic

## Key Configuration Choices

- **Private subnets in two zones** -- the first Express service in a VPC
  fixes which subnets the VPC's shared load balancer uses, so private
  subnets make every Express service in that VPC internal. The subnets
  need a NAT gateway or VPC endpoints to pull images
- **Your own security group** -- add it to the database's or cache's
  allowed sources; AWS still creates the group that admits the load
  balancer
- **`REQUEST_COUNT_PER_TARGET` at 1000** -- requests per task per minute,
  the steadiest signal for request-bound services
- **2 to 10 tasks** -- two keep the service up through a task's
  replacement; ten cap what a spike can cost
- **A task role** -- the code's own AWS identity

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<service-name>` | Name of the service (and its name in ECS) | Your service's name (e.g., `orders`) |
| `<aws-region>` | AWS region code | Your deployment region |
| `<infrastructure-role-resource-name>` | AwsIamRole carrying the Express infrastructure policy | Your role manifest's `metadata.name` |
| `<execution-role-resource-name>` | AwsIamRole carrying AmazonECSTaskExecutionRolePolicy | Your role manifest's `metadata.name` |
| `<task-role-resource-name>` | AwsIamRole the code runs as | Your role manifest's `metadata.name` |
| `<image-uri>` | The container image, tag or digest pinned | Your ECR repository |
| `<private-subnet-a-resource-name>` / `<private-subnet-b-resource-name>` | Private AwsSubnet resources in two zones | Your subnet manifests' `metadata.name` |
| `<security-group-resource-name>` | AwsSecurityGroup for the tasks | Your security-group manifest's `metadata.name` |

## Common Additions

- `primaryContainer.awsLogsConfiguration` referencing an
  `AwsCloudwatchLogGroup` to own retention and encryption
