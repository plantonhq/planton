# AzureServiceBusSubscription

A subscription under an Azure Service Bus topic: an independent,
optionally filtered view of the topic's stream, with its own consumer
semantics (lock duration, delivery counts, sessions, dead-lettering).
Filter rules fold inside the subscription and combine with OR
semantics. Declared with no rules, the subscription keeps Azure's
`$Default` catch-all and receives every message; declared with rules,
it receives only what they match.

## When to Use

Use AzureServiceBusSubscription when you need:

- **A consumer's view of a topic** -- one subscription per consuming
  application, each reading at its own pace
- **Filtered delivery** -- SQL or correlation rules admit only the
  messages this consumer cares about
- **Fan-out-then-collect routing** -- filter here, `forward_to` a work
  queue for the actual processing fleet

## Key Configuration

- `topic_id` -- the parent topic, referenced from an
  AzureServiceBusTopic output (fixed at creation)
- `max_delivery_count` -- required; Azure has no server default for a
  subscription's delivery tolerance
- `rules` -- folded filter rules. Azure creates a `$Default` catch-all
  on every new subscription and removes it when the first rule is
  added, so declared rules are the whole filter. Azure never restores
  the catch-all: removing every rule later means nothing arrives. To
  receive every message, declare a SQL rule `1=1` (`$Default` itself
  is a reserved name)
- `requires_session` -- ForceNew; pairs with the topic's
  `support_ordering` for ordered publish-subscribe

## Composition

```yaml
topicId:
  valueFrom:
    kind: AzureServiceBusTopic
    name: order-events
    fieldPath: status.outputs.topic_id
```

## Documentation

  contract, recorded skips
- [Presets](presets/) -- remixable starting points
- [Terraform module](iac/tf/README.md) / [Pulumi module](iac/pulumi/README.md)

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
