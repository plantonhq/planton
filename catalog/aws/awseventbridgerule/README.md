# AwsEventBridgeRule

The **AwsEventBridgeRule** resource provides a standardized way to provision and manage AWS EventBridge rules with bundled targets through Planton. It supports event pattern matching, schedule-based triggering, input transformation, per-target dead letter queues, retry policies, and service-typed target parameter blocks (SQS, Kinesis, HTTP/API destinations, Batch, ECS RunTask, Redshift Data API, SSM Run Command, SageMaker Pipelines, AppSync).

## Spec Fields (80/20)

### Rule Configuration

- **event_bus_name**: Name of the event bus to attach this rule to. Defaults to "default" (the built-in AWS event bus). Accepts a `valueFrom` reference to an AwsEventBridgeBus resource. Changing this forces rule replacement. Note: AWS only supports `schedule_expression` on the DEFAULT bus — custom buses take event-pattern rules only.
- **description**: Human-readable description of the rule (max 512 characters).
- **event_pattern**: JSON event pattern for matching incoming events. Expressed as a structured object in YAML. AWS caps the serialized pattern at 4096 characters. Mutually exclusive with `schedule_expression`.
- **schedule_expression**: Cron or rate expression for time-based triggering. Mutually exclusive with `event_pattern`. Examples: `"rate(5 minutes)"`, `"cron(0 12 * * ? *)"`.
- **state**: Rule state — `"ENABLED"`, `"DISABLED"`, or `"ENABLED_WITH_ALL_CLOUDTRAIL_MANAGEMENT_EVENTS"` (additionally matches read-only CloudTrail management events, which ENABLED rules never receive). Unset means `"ENABLED"`. The state is always applied, so a deploy puts back a rule someone disabled or enabled in the console. To adopt a rule that is disabled in AWS and keep it disabled, set `"DISABLED"`.
- **role_arn**: Rule-level IAM role EventBridge assumes when invoking targets. Per-target `role_arn` takes precedence for its own target. Accepts a `valueFrom` reference to an AwsIamRole resource.
- **force_destroy**: Force rule deletion even when out-of-band consumers attached extra targets (AWS refuses to delete a rule with targets unless forced). The module manages its own targets' teardown ordering either way; keep the default (false) so an unexpectedly shared rule fails loudly.

### Targets

- **targets[].name**: User-assigned name for the target (max 64 chars, alphanumeric plus `-`, `_`, `.`). Used as the EventBridge `target_id` and Pulumi resource name.
- **targets[].arn**: ARN of the target resource (Lambda function, SQS queue, SNS topic, Step Functions state machine, ECS cluster, etc.). Accepts `valueFrom` references.
- **targets[].role_arn**: IAM role for EventBridge to assume when invoking this target. Required for Step Functions, ECS, Kinesis, Batch. Leave it empty for Lambda, SQS and SNS: those targets admit EventBridge through their own resource policy, set on the target's component (see [Target permissions](#target-permissions)).

### Input Transformation (mutually exclusive)

- **targets[].input**: Constant JSON input to pass instead of the matched event.
- **targets[].input_path**: JSONPath expression to extract a portion of the event.
- **targets[].input_transformer**: Template-based transformation with `input_paths` (extraction) and `input_template` (assembly).

### Reliability

- **targets[].dead_letter_config.arn**: SQS queue ARN for events that fail delivery after all retries. Accepts `valueFrom` reference to AwsSqsQueue.
- **targets[].retry_policy.maximum_event_age_in_seconds**: How long to keep retrying (60-86400 seconds, default 86400).
- **targets[].retry_policy.maximum_retry_attempts**: Max retry count (0-185, default 185). Set to 0 to send failures straight to the DLQ.

### Service-Typed Parameter Blocks (at most one per target)

- **targets[].sqs_target.message_group_id**: Message group ID for FIFO SQS queue targets. Without it, EventBridge cannot deliver to a FIFO queue at all.
- **targets[].kinesis_target.partition_key_path**: JSONPath extracting the partition key from the event (shard routing). When unset, EventBridge uses the event ID.
- **targets[].http_target**: Path wildcards, query string parameters, and header parameters for EventBridge API destination targets.
- **targets[].batch_target**: Batch job submission parameters — `job_definition` (a reference to an AwsBatchJobDefinition's revision-carrying ARN output, or a literal name/name:revision) and `job_name` (required), optional `array_size` (2-10000) and `job_attempts` (1-10). The target `arn` is the job QUEUE (an AwsBatchJobQueue's `job_queue_arn` output).
- **targets[].ecs_target**: ECS RunTask parameters — the target `arn` is the CLUSTER, and this block carries `task_definition_arn` (required, accepts an AwsEcsTaskDefinition reference), task count, launch type or capacity provider strategy, awsvpc network configuration, placement strategies/constraints, tagging behavior, and per-task `tags` (cost allocation on the launched tasks). The target's `role_arn` is required — EventBridge assumes it to call `ecs:RunTask`.
- **targets[].redshift_target**: Redshift Data API parameters — the target `arn` is the CLUSTER; this block carries the `database` (required), the SQL statement each event runs, an optional statement name, `with_event` context delivery, and credentials as either `db_user` (temporary credentials) or `secrets_manager_arn`. The target's `role_arn` is required.
- **targets[].run_command_targets**: SSM Run Command instance selectors (up to 5, AND-ed) — the target `arn` is the DOCUMENT (e.g. `AWS-RunShellScript`); each selector pairs a `key` (`InstanceIds` or `tag:<key>`) with 1–50 `values`. The target's `role_arn` is required.
- **targets[].sagemaker_pipeline_target**: SageMaker pipeline execution parameters (`pipeline_parameter_list`, up to 200 name/value pairs) — the target `arn` is the PIPELINE. The target's `role_arn` is required.
- **targets[].appsync_target**: the GraphQL operation (query or mutation, with its selection set) each event invokes — the target `arn` is the AppSync API's endpoint ARN. The target's `role_arn` is required.

## Outputs

After provisioning, the AwsEventBridgeRule resource provides:

- **rule_arn**: The Amazon Resource Name (ARN) of the rule — used in IAM policies.
- **rule_name**: The name of the rule — used in EventBridge API calls.

## How It Works

When you define an AwsEventBridgeRule resource, Planton:

1. **Creates Rule**: Provisions an EventBridge rule with the name from `metadata.name`, attached to the specified event bus.
2. **Configures Matching**: Sets up either event pattern matching or schedule-based triggering.
3. **Creates Targets**: Provisions an EventTarget for each entry in `targets`, linked to the rule, including any service-typed parameter block.
4. **Configures Reliability**: Applies dead letter queues and retry policies to individual targets.
5. **Applies Tags**: Tags the rule with Planton metadata (organization, environment, resource kind, resource ID).

It creates nothing on the targets themselves: each target's grant to EventBridge lives on the target's own component (see [Target permissions](#target-permissions)).

## Use Cases

### Scheduled Lambda Invocation
Trigger a Lambda function on a recurring schedule (e.g., daily cleanup, hourly data sync). This is the serverless alternative to traditional cron jobs.

### Event-Driven Routing
Match specific events (EC2 state changes, S3 operations, custom application events) and route them to processing targets. The backbone of event-driven architectures.

### Fan-Out to Multiple Targets
Route a single event to multiple targets simultaneously — for example, sending an order event to both a processing Lambda and an analytics SQS queue.

### Event Transformation
Reshape event data before delivery using input transformers. Extract specific fields, add static context, or reformat the payload for the target's expected schema.

### Event-Launched ECS Tasks
Launch a containerized job per matched event with `ecs_target` — for example, spinning up a transcoding task whenever an upload event lands.

## Important Notes

### Rule vs Bus
- Rules are attached to a specific event bus. The default bus receives AWS service events automatically.
- For custom application events, create an AwsEventBridgeBus first, then attach rules to it.
- Schedule rules only work on the DEFAULT bus — AWS rejects a `schedule_expression` on a custom bus at deploy time. This is documented rather than CEL-validated because `event_bus_name` accepts references that only resolve at deploy time.

### Target Permissions
A rule creates no permission on its targets. Each target must let EventBridge deliver to it, or the rule deploys and every event it sends to that target fails with `NO_PERMISSIONS`, with no retry.

- **SQS queue** (a target or a dead letter queue): the AwsSqsQueue's `policy` allows `sqs:SendMessage` to the `events.amazonaws.com` principal, with an `aws:SourceArn` condition naming this rule.
- **SNS topic**: the AwsSnsTopic's `policy` allows `sns:Publish` to `events.amazonaws.com`, with the same condition.
- **Lambda function**: an AwsLambda `invoke_permissions` entry with principal `events.amazonaws.com` and `source_arn` naming this rule.
- **Step Functions, ECS, Kinesis, Batch and the other role-invoked targets**: `role_arn`. EventBridge assumes this role to invoke the target.

The rule's ARN is `arn:aws:events:<region>:<account>:rule/<bus>/<rule>` on a custom bus and `arn:aws:events:<region>:<account>:rule/<rule>` on the default bus, where `<rule>` is the rule's `metadata.name`. Write it as text in the target's grant. A `valueFrom` reference to this rule's `rule_arn` would be a cycle, because the rule already references the target. A `rule/*` wildcard on the default bus would admit every rule in the account, AWS's own included.

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsSqsQueue
metadata:
  name: order-events
spec:
  region: us-east-1
  policy:
    Version: "2012-10-17"
    Statement:
      - Sid: AllowTheOrderPlacedRule
        Effect: Allow
        Principal:
          Service: events.amazonaws.com
        Action: sqs:SendMessage
        Resource: arn:aws:sqs:us-east-1:123456789012:order-events
        Condition:
          ArnEquals:
            aws:SourceArn: arn:aws:events:us-east-1:123456789012:rule/orders/order-placed
```

### Event Pattern vs Schedule
- Exactly one of `event_pattern` or `schedule_expression` must be set.
- Event patterns match incoming events by structure (source, detail-type, detail fields).
- Schedule expressions fire on a time-based schedule (rate or cron).

### AWS Limits
- Maximum 5 targets per rule.
- Maximum 300 rules per event bus (soft limit, can be increased).
- Serialized event patterns are capped at 4096 characters.

## Validation Rules

1. **Exactly one trigger**: Either `event_pattern` or `schedule_expression` must be set, not both.
2. **At least one target**: The `targets` list must contain at least one entry.
3. **State values**: Must be `"ENABLED"`, `"DISABLED"`, or `"ENABLED_WITH_ALL_CLOUDTRAIL_MANAGEMENT_EVENTS"` when set; unset means `"ENABLED"`.
4. **Target name format**: Max 64 chars, pattern `^[0-9A-Za-z_.-]+$`.
5. **Input mutual exclusion**: Only one of `input`, `input_path`, or `input_transformer` per target.
6. **Input template required**: When `input_transformer` is present, `input_template` is required.
7. **Retry policy ranges**: `maximum_event_age_in_seconds` (60-86400), `maximum_retry_attempts` (0-185).
8. **DLQ ARN required**: When `dead_letter_config` is present, `arn` is required.
9. **One typed block per target**: At most one of `sqs_target`, `kinesis_target`, `http_target`, `batch_target`, or `ecs_target`.
10. **ECS constraints**: `launch_type` XOR `capacity_provider_strategy`; `platform_version` requires the FARGATE launch type; placement strategy/constraint types and `memberOf` expressions are validated.

## References

- [Amazon EventBridge Rules](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html)
- [Event Patterns](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html)
- [Schedule Expressions](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-schedule-expressions.html)
- [EventBridge Targets](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-targets.html)
- [Retry Policy and DLQ](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html)

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
