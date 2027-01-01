# AzureServiceBusSubscription - Terraform Module

OpenTofu/Terraform implementation for the AzureServiceBusSubscription
kind, at 100% behavioral parity with the Pulumi module.

## Resources Created

- `azurerm_servicebus_subscription` -- the consuming view, addressed by
  the parent topic's ARM id
- `azurerm_servicebus_subscription_rule` -- one per declared rule,
  keyed by rule name (folded: rules have no life outside their
  subscription)

## Implementation Notes

- The provider block is EMPTY -- credentials arrive as ARM_* environment
  variables (service principal or keyless OIDC).
- Rules are keyed by `rule_name`, so a duplicate name fails the plan
  instead of silently upserting one rule at ARM.
- Azure removes its `$Default` catch-all when the first rule is
  added, and never restores it: declared rules receive only what they
  match, and removing every rule later means nothing arrives. The spec
  reserves the `$Default` name; a SQL rule `1=1` receives every
  message.
- The client-scoped block's presence drives
  `client_scoped_subscription_enabled`; the provider round-trips the
  internal `{name}${client_id}$D` entity naming.

## Validate

```bash
tofu init -backend=false && tofu validate
```
