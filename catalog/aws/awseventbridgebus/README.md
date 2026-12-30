# AwsEventBridgeBus

The **AwsEventBridgeBus** resource provides a standardized way to provision and manage AWS EventBridge custom event buses through Planton. It supports KMS encryption, dead letter queue routing for undeliverable events, configurable logging, and partner event source integration.

## Spec Fields (80/20)

### Essential Fields (80% Use Case)

- **description**: Human-readable description of the event bus (max 512 characters).
- **kms_key_identifier**: KMS key for encrypting events on this bus. Accepts a literal key ARN/ID/alias or a `valueFrom` reference to an AwsKmsKey resource. When omitted, events are encrypted with an AWS-owned key at no additional cost.

### Dead Letter Queue (Production Best Practice)

- **dead_letter_config.arn**: ARN of the SQS queue to use as the bus-level DLQ. Events that fail delivery to any rule target on this bus are routed here. Accepts a literal value or a `valueFrom` reference to an AwsSqsQueue.

### Logging (Observability)

- **log_config.level**: Logging level — `"OFF"`, `"ERROR"`, `"INFO"`, or `"TRACE"`. Required when `log_config` is set. It sets which records the bus produces: `ERROR` writes the `ERROR_LOGS` type, `INFO` adds `INFO_LOGS`, and `TRACE` adds `TRACE_LOGS`.
- **log_config.include_detail**: Whether to include event detail in logs — `"NONE"` or `"FULL"`. Optional; defaults to `"NONE"`.

The level alone writes nothing. EventBridge sends its records through CloudWatch Logs vended log delivery: an **AwsCloudwatchLogDelivery** whose vended source is this bus's `bus_arn`, one source per log type the level writes, delivered to a log group (**AwsCloudwatchLogGroup**), an S3 bucket or a Firehose stream. Without that delivery, no record is kept. See [Delivering the logs](#delivering-the-logs).

### Event Archives (Replay / Disaster Recovery)

- **archives**: Event archives recorded from this bus — replay-able event history for disaster recovery and consumer backfill. Each entry creates one archive sourced from this bus: `name` (unique per account/region, ≤48 chars), optional `description`, `retention_days` (0 = retain indefinitely), `event_pattern` (omit to archive every event), and `kms_key_identifier` (the archive's own key, independent of the bus's). Replay itself is the on-demand EventBridge StartReplay operation — the archive defines what is recorded and for how long. An empty archive costs nothing; storage bills per GB archived.

### Partner Event Sources (Niche)

- **event_source_name**: Partner event source name for SaaS integrations (e.g., Datadog, PagerDuty). Must match the pattern `aws.partner/{partner}/{...}`. The bus name (`metadata.name`) must match this value. Immutable after creation.

## Outputs

After provisioning, the AwsEventBridgeBus resource provides the following outputs:

- **bus_name**: The name of the event bus — the primary identifier used in EventBridge API calls and rule configurations.
- **bus_arn**: The Amazon Resource Name (ARN) of the event bus — used for IAM policies, cross-account event delivery, and as a reference in other resources.
- **archives**: The archives declared in `spec.archives`, in spec order — each entry's name and ARN, for replay operations (StartReplay) and IAM policies.

## How It Works

When you define an AwsEventBridgeBus resource, Planton:

1. **Creates Custom Bus**: Provisions an EventBridge custom event bus with the name from `metadata.name`.
2. **Configures Encryption**: Applies the specified KMS key when `kms_key_identifier` is set.
3. **Sets Up Dead Letter Queue**: Configures bus-level DLQ routing when `dead_letter_config` is provided.
4. **Sets the Log Level**: Applies `log_config` to the bus, which decides what the bus logs. Where the records go is a separate AwsCloudwatchLogDelivery (see [Delivering the logs](#delivering-the-logs)).
5. **Applies Tags**: Tags the bus with Planton metadata (organization, environment, resource kind, resource ID).

## Delivering the Logs

A bus with `log_config` produces records; an AwsCloudwatchLogDelivery delivers them. For a bus at level `ERROR`, one source of type `ERROR_LOGS` sends the records to a log group. At `INFO` or `TRACE`, add a delivery with an `INFO_LOGS` source, and one with a `TRACE_LOGS` source for `TRACE`, each to the same or another destination. Creating the delivery to a log group also writes the log group's resource policy that lets `delivery.logs.amazonaws.com` write to it, so no separate resource policy is needed.

```yaml
apiVersion: aws.planton.dev/v1alpha1
kind: AwsCloudwatchLogGroup
metadata:
  name: my-events-errors
spec:
  region: <aws-region>
  retentionInDays: 30
---
apiVersion: aws.planton.dev/v1alpha1
kind: AwsCloudwatchLogDelivery
metadata:
  name: my-events-errors
spec:
  region: <aws-region>
  vended:
    source:
      name: my-events-errors
      logType: ERROR_LOGS
      resourceArn:
        valueFrom:
          kind: AwsEventBridgeBus
          name: my-events
          fieldPath: status.outputs.bus_arn
    destinations:
      - name: my-events-errors
        deliveryDestinationType: CWL
        destinationResourceArn:
          valueFrom:
            kind: AwsCloudwatchLogGroup
            name: my-events-errors
            fieldPath: status.outputs.log_group_arn
    deliveries:
      - name: my-events-errors
        destinationName: my-events-errors
```

## Use Cases

### Application Event Bus
Create a dedicated bus to isolate your application's events from the default bus. This allows fine-grained access control and prevents cross-application interference.

### Encrypted Event Bus for Compliance
Use a customer-managed KMS key to encrypt events at rest. Required for compliance frameworks that mandate customer-controlled encryption keys (SOC 2, HIPAA, PCI DSS).

### Production Event Bus with DLQ
Attach a dead letter queue to catch events that fail delivery to rule targets. Essential for event-driven architectures where message loss is unacceptable.

### Partner Event Source Integration
Create a bus to receive events from SaaS partners (Datadog, Zendesk, PagerDuty) via the EventBridge partner integration. Set `event_source_name` to the partner's source name.

## Important Notes

### Custom vs Default Bus
- Every AWS account has a "default" event bus that receives events from AWS services automatically. This component creates **custom** buses — you cannot use it to manage the default bus.
- Custom buses receive only events that are explicitly published to them via `PutEvents` API calls or partner integrations.

### Bus Name Immutability
- The bus name (from `metadata.name`) is immutable. Changing it forces bus replacement (delete + recreate).
- For partner event buses, `metadata.name` must match `event_source_name` exactly.

### Bus-Level vs Rule-Level DLQ
- The `dead_letter_config` on this resource is the **bus-level** DLQ — it catches events that fail delivery to any rule target on this bus.
- Individual EventBridge rules can also have their own DLQ configuration for rule-specific failure handling.

### Resource-Based Policy
- The `resource_policy` field carries the bus's resource-based policy — the mechanism for cross-account and cross-organization `events:PutEvents` grants. When unset, only the owning account can put events (the AWS default). One policy per bus; author cross-account grants as statements within it.

## Validation Rules

The API enforces these validations:

1. **Description length**: Maximum 512 characters.
2. **Event source name pattern**: Must match `aws.partner/{partner}/{...}` when set.
3. **Log config level**: Must be one of `OFF`, `ERROR`, `INFO`, `TRACE`.
4. **Log config include_detail**: Must be one of `NONE`, `FULL` when set.
5. **Dead letter config ARN**: Required when `dead_letter_config` is present.
6. **Archive names**: Required, at most 48 characters of letters, digits, dots, hyphens, and underscores — and unique within the bus.
7. **Archive retention**: `retention_days` must be zero (retain indefinitely) or positive.

## References

- [Amazon EventBridge User Guide](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html)
- [Custom Event Buses](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-create-event-bus.html)
- [EventBridge Encryption](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-encryption-at-rest.html)
- [EventBridge Dead-Letter Queues](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html)
- [Partner Event Sources](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-saas.html)

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
