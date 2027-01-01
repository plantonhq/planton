# Filtered Consumer

This preset creates a subscription with a SQL filter rule. Only
messages the rule matches arrive: Azure removes its auto-created
`$Default` catch-all when the first rule is added.

## When to Use

- A consumer that cares about a slice of the stream (one region, one
  event type, one priority band)
- Cost/noise control -- unmatched messages are never delivered, so
  the consumer never pays to discard them

## Key Configuration Choices

- **Rules are the whole filter** -- keep at least one. Azure never
  restores the catch-all, so removing every rule means nothing arrives;
  to receive everything again, declare a SQL rule `1=1`
- **`filterType: SQL_FILTER`** -- SQL-92-like expressions over system
  (`sys.Label`) and user properties; switch to CORRELATION_FILTER for
  cheap equality matching at high throughput

## Values to Customize

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `my-event-topic` | The AzureServiceBusTopic's Planton resource name | Your messaging composition |
| `emea-consumer` | ≤50 chars | Your naming convention |
| `region = 'emea' AND priority > 3` | e.g. `region = 'emea' AND priority > 3` | Your message property contract |
