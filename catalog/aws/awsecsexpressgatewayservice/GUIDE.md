# AwsEcsExpressGatewayService -- Kind Guide

The authored wisdom layer for this kind: internal conventions, judgment
calls, and operational judgment earned while building it. The reference for
fields is `v1alpha1/reference.md`; this file explains the decisions the
schema alone cannot.

## Design decisions

- **Defaults are AWS's own, read live.** AWS's pages disagree: the API
  reference says 256 cpu, 512 MiB and `/ping`; the overview and both
  providers say 1024, 2048 and `/`. A service created with only an image
  and two roles reports 1024, 2048, `/`, port 80, `AVERAGE_CPU` at 60, and
  1 to 20 tasks, so those are the spec's defaults, and both modules apply
  them to a spec that leaves them unset.
- **Each variable is one entry with one source.** The provider lists plain
  variables (`environment`) and secret references (`secret`) apart; the
  spec gives every variable one entry with exactly one of `value`,
  `secret_value`, `value_from_secrets_manager` or
  `value_from_parameter_store`, so a credential always has a home beside
  the variable that uses it, and a secret can be wired by reference in a
  chart. The modules render secret-sourced entries into the provider's
  secret list in the order the variables were written.
- **`secret_value` is kept the way the ECS task definition keeps its
  secrets.** One Secrets Manager secret per variable, `<service>/<variable>`,
  a resource policy naming only the execution role, a zero recovery window
  (the value's owner still holds it, and a scheduled deletion would
  reserve the name), and `valueFrom` pinned to the stored version id so a
  changed value rolls the service. It is marked `secret_by_name` with the
  `aws_secrets_manager` store: a platform may instead put the ARN of a
  secret the organization already keeps into `value_from_secrets_manager`.
- **The component's name is the service's name.** `service_name` is
  excluded and wired from `metadata.name`, as AwsEcsService does; AWS
  replaces the service when it changes.
- **`wait_for_steady_state` is not modeled.** It shapes one apply, not the
  service; the platform's own verification owns readiness. AWS reports the
  address in the create response itself.

## Operational judgment

- **The first Express service in a VPC fixes the shared load balancer's
  subnets.** Every later Express service in that VPC shares the same load
  balancer, so public subnets make them all public and private subnets all
  internal. Decide per VPC, not per service.
- **The execution role reads no secrets by default.** AmazonECSTaskExecutionRolePolicy
  covers image pulls and logs only; a variable naming your own secret or
  parameter needs `secretsmanager:GetSecretValue` or `ssm:GetParameters`
  granted on the role (or in the secret's resource policy). A missing grant
  does not fail the deploy: tasks fail to start, and the deployment alarm
  rolls back.
- **One key of a JSON secret works.** `CreateExpressGatewayService` accepts
  `<arn>:<json-key>:<version-stage>:<version-id>`, the grammar ECS task
  definitions take.
- **The infrastructure role is set once.** AWS cannot change it on a running
  service; a different role replaces the service and gives it a new
  address.
- **A custom domain is a DNS CNAME to `endpoint`.** AWS takes no custom
  domain for an Express service and its certificate covers only its own
  address, so browsers reaching a CNAME see a certificate mismatch; put
  CloudFront in front for a branded HTTPS name.

## Coverage decisions

- **CPU architecture (`cpuArchitecture`, `X86_64` or `ARM64`).** The ECS API
  takes it, but neither pinned provider models it (hashicorp/aws 6.69.1,
  pulumi-aws 7.41.0), so neither engine could send it. It enters the spec
  when a provider release models it.
- **`taskDefinitionArn` instead of a primary container.** The API can run a
  registered task definition in place of `primaryContainer`; neither
  provider models that arm. Use AwsEcsService for a task definition you own.
