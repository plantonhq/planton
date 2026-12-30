# Production Encrypted Bus

This preset creates a production-grade EventBridge custom event bus with customer-managed KMS encryption, a dead letter queue for undeliverable events, and error-level logging. Designed for workloads that require compliance-grade encryption, zero event loss, and operational observability.

## When to Use

- Production event-driven architectures where event loss is unacceptable
- Compliance environments requiring customer-managed encryption keys (SOC 2, HIPAA, PCI DSS)
- Systems that need audit trails for event delivery failures
- Any high-value event bus where operational visibility is critical

## Key Configuration Choices

- **KMS encryption** (`kmsKeyIdentifier`) — customer-managed key for event encryption at rest; provides key rotation control, CloudTrail audit logging, and cross-account key sharing
- **Dead letter queue** (`deadLetterConfig`) — routes events that fail delivery to any rule target to an SQS queue for investigation and reprocessing
- **Error logging** (`logConfig.level: ERROR`) — the bus logs failures only (the `ERROR_LOGS` type), without the volume overhead of logging all events. A log delivery sends the records to a log group (see below)
- **Exclude event detail** (`logConfig.includeDetail: NONE`) — reduces log volume by excluding full event payloads from log entries
- **Event archive** (`archives`) — 90-day replay-able history of every event on the bus; replay via EventBridge StartReplay is the recovery lever after a consumer bug or outage (scope with `eventPattern` or shorten `retentionDays` to control storage cost)

## Placeholders to Replace

| Placeholder | Description | Example |
|-------------|-------------|---------|
| `<kms-key-arn>` | ARN of a KMS key for event encryption | `arn:aws:kms:us-east-1:123456789012:key/mrk-abc123` |
| `<dlq-queue-arn>` | ARN of an SQS queue for the dead letter queue | `arn:aws:sqs:us-east-1:123456789012:my-events-dlq` |

Alternatively, replace the literal values with `valueFrom` references to other Planton resources:

```yaml
kmsKeyIdentifier:
  valueFrom:
    kind: AwsKmsKey
    name: my-key
    fieldPath: status.outputs.key_arn
deadLetterConfig:
  arn:
    valueFrom:
      kind: AwsSqsQueue
      name: my-events-dlq
      fieldPath: status.outputs.queue_arn
```

## Delivering the Error Logs

The level alone writes nothing. Deploy a log group and a log delivery whose vended source is this bus, of log type `ERROR_LOGS`. Creating the delivery writes the log group's resource policy that lets CloudWatch Logs deliver to it.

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

## Common Additions

- Increase `logConfig.level` to `TRACE` with `includeDetail: FULL` for debugging event routing during incident investigation, and add deliveries with `INFO_LOGS` and `TRACE_LOGS` sources so those records are kept
- Add EventBridge rules (AwsEventBridgeRule) to route events from this bus to Lambda, SQS, or Step Functions targets

## Related Presets

- **01-simple-custom-bus** — use for development/staging where encryption and DLQ are not required
- **03-partner-event-bus** — use when integrating with a SaaS partner via EventBridge
