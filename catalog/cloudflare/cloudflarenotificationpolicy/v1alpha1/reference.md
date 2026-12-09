# CloudflareNotificationPolicy

> Generated from the protobuf schema by `make generate-reference` -- do not
> edit by hand. To change a fact on this page, change the proto field comment
> or validation rule it is derived from, then regenerate.

**apiVersion**: `cloudflare.planton.dev/v1alpha1`

**Guide**: [GUIDE.md](../GUIDE.md) -- authored operational judgment for this kind: conventions, trade-offs, and what pairs well with it.

CloudflareNotificationPolicySpec creates a notification policy: "when
THIS happens, tell THESE destinations." One policy watches one alert type
(a tunnel degrading, an origin failing health checks, a usage threshold,
a DDoS event, ...) and fans the alert out to email addresses, PagerDuty
services, and webhook destinations. A plain CRUD object -- real create,
update, delete.

The `filters` message narrows WHICH events of the alert type fire the
policy. Which filter fields a given alert type reads is owned by
Cloudflare's API (91 types x 53 filter fields is an API-side pairing);
each filter field's comment names the alert families that use it, with
the provider's own wording. Many alert types are themselves gated by plan
or product subscription -- the gate is Cloudflare's, surfaced at create
time; GET /accounts/{account_id}/alerting/v3/available_alerts lists the
types a given account can create. Where the provider states that an
alert type requires a filter, the spec enforces it.

## Example

```yaml
# Complete example manifest for CloudflareNotificationPolicy.
# Pages the on-call inbox and a webhook destination when origin health
# checks fail, narrowed to one health check status.
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareNotificationPolicy
metadata:
  name: origin-health-alerts
spec:
  account_id: "0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d"
  name: origin-health-alerts
  alert_type: health_check_status_notification
  description: page on-call when an origin health check turns unhealthy
  mechanisms:
    emails:
      - oncall@example.com
    webhook_ids:
      - value: "REPLACE_WITH_NOTIFICATION_WEBHOOK_UUID"
  filters:
    status:
      - Unhealthy
```

## Spec Fields

| Path | Type | Required | Default | References |
|---|---|---|---|---|
| `spec.accountId` | `string` | yes |  |  |
| `spec.name` | `string` | yes |  |  |
| `spec.alertType` | `string` | yes |  |  |
| `spec.description` | `string` |  |  |  |
| `spec.enabled` | `bool` |  |  |  |
| `spec.alertInterval` | `string` |  |  |  |
| `spec.mechanisms` | `CloudflareNotificationPolicyMechanisms` | yes |  |  |
| `spec.mechanisms.emails` | `[]string` |  |  |  |
| `spec.mechanisms.pagerdutyIds` | `[]string` |  |  |  |
| `spec.mechanisms.webhookIds` | `[]string \| valueFrom` |  |  | CloudflareNotificationWebhook (`status.outputs.webhook_id`) |
| `spec.filters` | `CloudflareNotificationPolicyFilters` |  |  |  |
| `spec.filters.actions` | `[]string` |  |  |  |
| `spec.filters.affectedAsns` | `[]string` |  |  |  |
| `spec.filters.affectedComponents` | `[]string` |  |  |  |
| `spec.filters.affectedLocations` | `[]string` |  |  |  |
| `spec.filters.airportCode` | `[]string` |  |  |  |
| `spec.filters.alertTriggerPreferences` | `[]string` |  |  |  |
| `spec.filters.alertTriggerPreferencesValue` | `[]string` |  |  |  |
| `spec.filters.enabled` | `[]string` |  |  |  |
| `spec.filters.environment` | `[]string` |  |  |  |
| `spec.filters.event` | `[]string` |  |  |  |
| `spec.filters.eventSource` | `[]string` |  |  |  |
| `spec.filters.eventType` | `[]string` |  |  |  |
| `spec.filters.groupBy` | `[]string` |  |  |  |
| `spec.filters.healthCheckId` | `[]string` |  |  |  |
| `spec.filters.incidentImpact` | `[]string` |  |  |  |
| `spec.filters.inputId` | `[]string` |  |  |  |
| `spec.filters.insightClass` | `[]string` |  |  |  |
| `spec.filters.limit` | `[]string` |  |  |  |
| `spec.filters.logoTag` | `[]string` |  |  |  |
| `spec.filters.megabitsPerSecond` | `[]string` |  |  |  |
| `spec.filters.newHealth` | `[]string` |  |  |  |
| `spec.filters.newStatus` | `[]string` |  |  |  |
| `spec.filters.packetsPerSecond` | `[]string` |  |  |  |
| `spec.filters.poolId` | `[]string` |  |  |  |
| `spec.filters.popNames` | `[]string` |  |  |  |
| `spec.filters.product` | `[]string` |  |  |  |
| `spec.filters.projectId` | `[]string` |  |  |  |
| `spec.filters.protocol` | `[]string` |  |  |  |
| `spec.filters.queryTag` | `[]string` |  |  |  |
| `spec.filters.requestsPerSecond` | `[]string` |  |  |  |
| `spec.filters.selectors` | `[]string` |  |  |  |
| `spec.filters.services` | `[]string` |  |  |  |
| `spec.filters.slo` | `[]string` |  |  |  |
| `spec.filters.status` | `[]string` |  |  |  |
| `spec.filters.targetHostname` | `[]string` |  |  |  |
| `spec.filters.targetIp` | `[]string` |  |  |  |
| `spec.filters.targetZoneName` | `[]string` |  |  |  |
| `spec.filters.trafficExclusions` | `[]string` |  |  |  |
| `spec.filters.tunnelId` | `[]string` |  |  |  |
| `spec.filters.tunnelName` | `[]string` |  |  |  |
| `spec.filters.type` | `[]string` |  |  |  |
| `spec.filters.where` | `[]string` |  |  |  |
| `spec.filters.zones` | `[]string` |  |  |  |
| `spec.filters.alertTriggerPreferencesLongWindow` | `[]string` |  |  |  |
| `spec.filters.alertTriggerPreferencesMinimumThreshold` | `[]string` |  |  |  |
| `spec.filters.alertTriggerPreferencesOperator` | `[]string` |  |  |  |
| `spec.filters.alertTriggerPreferencesShortWindow` | `[]string` |  |  |  |
| `spec.filters.checkId` | `[]string` |  |  |  |
| `spec.filters.executionInterval` | `[]string` |  |  |  |
| `spec.filters.queryId` | `[]string` |  |  |  |
| `spec.filters.source` | `[]string` |  |  |  |
| `spec.filters.totalSpendDollars` | `[]string` |  |  |  |
| `spec.filters.tokenId` | `[]string \| valueFrom` |  |  | CloudflareZeroTrustAccessServiceToken (`status.outputs.service_token_id`) |

## Field Details

### spec.accountId

`string` · required

The Cloudflare account the policy belongs to.

- rule: account_id must be a 32-character hex string
- rule: {"required":true}

### spec.name

`string` · required

The policy's name, shown in the dashboard's notifications list.

- rule: {"required":true}

### spec.alertType

`string` · required

The event class this policy watches. The accepted values are the
provider's own list at the pinned version, which names every alert type
rather than the ones a given account can create: some depend on
entitlements or the account type, and Cloudflare refuses those at
create time. Changes apply in place.

- rule: alert_type must be one of the provider's notification alert types (abuse_report_alert, access_custom_certificate_expiration_type, advanced_ddos_attack_l4_alert, advanced_ddos_attack_l7_alert, advanced_http_alert_error, attack_lifecycle, bgp_advertisement_change, bgp_hijack_notification, billing_budget_alert, billing_usage_alert, block_notification_block_removed, block_notification_new_block, block_notification_review_rejected, bot_traffic_basic_alert, brand_protection_alert, brand_protection_digest, casb_weekly_digest, clickhouse_alert_fw_anomaly, clickhouse_alert_fw_ent_anomaly, closed_port_scan_alert, cloudforce_one_request_notification, cmd_managed_defense_notification, cni_maintenance_notification, containers_security_alert, custom_analytics, custom_bot_detection_alert, custom_ssl_certificate_event_type, dedicated_ssl_certificate_event_type, device_connectivity_anomaly_alert, dex_device_connectivity_alert, dex_synthetic_test_availability_alert, dex_synthetic_test_latency_alert, dos_attack_l4, dos_attack_l7, executive_communications, expiring_service_token_alert, failing_logpush_job_disabled_alert, fbm_auto_advertisement, fbm_dosd_attack, fbm_volumetric_attack, health_check_status_notification, hostname_aop_custom_certificate_expiration_type, http_alert_edge_error, http_alert_origin_error, image_notification, image_resizing_notification, incident_alert, leaked_service_token_alert, load_balancing_health_alert, load_balancing_pool_enablement_alert, log_explorer_ingest_rate_limit, log_explorer_scheduled_query_results_alert, logo_match_alert, magic_endpoint_healthcheck_alert, magic_tunnel_health_check_event, magic_wan_tunnel_health, maintenance_event_notification, mtls_certificate_store_certificate_expiration_type, open_port_scan_alert, pages_event_alert, radar_notification, real_origin_monitoring, scriptmonitor_alert_new_code_change_detections, scriptmonitor_alert_new_hosts, scriptmonitor_alert_new_malicious_hosts, scriptmonitor_alert_new_malicious_scripts, scriptmonitor_alert_new_malicious_url, scriptmonitor_alert_new_max_length_resource_url, scriptmonitor_alert_new_resources, secondary_dns_all_primaries_failing, secondary_dns_primaries_failing, secondary_dns_warning, secondary_dns_zone_successfully_updated, secondary_dns_zone_validation_warning, security_insights_alert, sentinel_alert, stakeout_credential_leak_alert, stakeout_saved_query_daily_digest_alert, stakeout_saved_query_immediate_alert, stream_live_notifications, synthetic_test_latency_alert, synthetic_test_low_availability_alert, traffic_anomalies_alert, tunnel_health_event, tunnel_update_event, universal_ssl_event_type, web_analytics_metrics_update, workers_for_platforms_security_alert, workers_observability_alert, workers_observability_real_time_issue, zone_aop_custom_certificate_expiration_type)
- rule: {"required":true}

### spec.description

`string`

A description of what the policy watches, shown in the dashboard.

### spec.enabled

`bool` · optional (explicit presence)

Whether the policy fires. Cloudflare's default is enabled; the modules
send the flag only when set.

### spec.alertInterval

`string`

Minimum time between successive notifications for the same condition
(e.g. "30m", "2h"). Only some alert types honor a refire interval;
empty uses Cloudflare's per-type behavior.

### spec.mechanisms

`CloudflareNotificationPolicyMechanisms` · required

Where alerts are delivered. At least one destination must be declared.

- rule: {"required":true}
- rule: declare at least one destination (an email address, a PagerDuty service, or a webhook)

### spec.mechanisms.emails

`[]string`

Email addresses to notify.

### spec.mechanisms.pagerdutyIds

`[]string`

PagerDuty service UUIDs to page (from the account's PagerDuty
integrations, connected in the Cloudflare dashboard).

### spec.mechanisms.webhookIds

`[]string | valueFrom`

Webhook destinations to invoke, by webhook UUID.
When using value_from, defaults to CloudflareNotificationWebhook kind and status.outputs.webhook_id field path.

- references: CloudflareNotificationWebhook (`status.outputs.webhook_id`)
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareNotificationWebhook, name: <that resource's name>, fieldPath: status.outputs.webhook_id}} -- a bare string does not parse

### spec.filters

`CloudflareNotificationPolicyFilters`

Narrows which events of the alert type fire this policy. Empty fires on
every event of the type.

### spec.filters.actions

`[]string`

Usage depends on specific alert type.

### spec.filters.affectedAsns

`[]string`

Used for configuring radar_notification.

### spec.filters.affectedComponents

`[]string`

Used for configuring incident_alert.

### spec.filters.affectedLocations

`[]string`

Used for configuring radar_notification.

### spec.filters.airportCode

`[]string`

Used for configuring maintenance_event_notification.

### spec.filters.alertTriggerPreferences

`[]string`

Usage depends on specific alert type.

### spec.filters.alertTriggerPreferencesValue

`[]string`

Usage depends on specific alert type.

### spec.filters.enabled

`[]string`

Used for configuring load_balancing_pool_enablement_alert (the pool
enablement state, as "true"/"false" strings).

### spec.filters.environment

`[]string`

Used for configuring pages_event_alert.

### spec.filters.event

`[]string`

Used for configuring pages_event_alert.

### spec.filters.eventSource

`[]string`

Used for configuring load_balancing_health_alert.

### spec.filters.eventType

`[]string`

Usage depends on specific alert type.

### spec.filters.groupBy

`[]string`

Usage depends on specific alert type.

### spec.filters.healthCheckId

`[]string`

Used for configuring health_check_status_notification.

### spec.filters.incidentImpact

`[]string`

Used for configuring incident_alert.

- rule: incident_impact entries must be one of INCIDENT_IMPACT_NONE, INCIDENT_IMPACT_MINOR, INCIDENT_IMPACT_MAJOR, INCIDENT_IMPACT_CRITICAL

### spec.filters.inputId

`[]string`

Used for configuring stream_live_notifications.

### spec.filters.insightClass

`[]string`

Used for configuring security_insights_alert.

### spec.filters.limit

`[]string`

Used for configuring billing_usage_alert (the usage threshold).

### spec.filters.logoTag

`[]string`

Used for configuring logo_match_alert.

### spec.filters.megabitsPerSecond

`[]string`

Used for configuring advanced_ddos_attack_l4_alert.

### spec.filters.newHealth

`[]string`

Used for configuring load_balancing_health_alert.

### spec.filters.newStatus

`[]string`

Used for configuring tunnel_health_event.

### spec.filters.packetsPerSecond

`[]string`

Used for configuring advanced_ddos_attack_l4_alert.

### spec.filters.poolId

`[]string`

Usage depends on specific alert type.

### spec.filters.popNames

`[]string`

Usage depends on specific alert type.

### spec.filters.product

`[]string`

Used for configuring billing_usage_alert (the product the threshold
watches).

### spec.filters.projectId

`[]string`

Used for configuring pages_event_alert.

### spec.filters.protocol

`[]string`

Used for configuring advanced_ddos_attack_l4_alert.

### spec.filters.queryTag

`[]string`

Usage depends on specific alert type.

### spec.filters.requestsPerSecond

`[]string`

Used for configuring advanced_ddos_attack_l7_alert.

### spec.filters.selectors

`[]string`

Usage depends on specific alert type.

### spec.filters.services

`[]string`

Used for configuring clickhouse_alert_fw_ent_anomaly.

### spec.filters.slo

`[]string`

Usage depends on specific alert type.

### spec.filters.status

`[]string`

Used for configuring health_check_status_notification.

### spec.filters.targetHostname

`[]string`

Used for configuring advanced_ddos_attack_l7_alert.

### spec.filters.targetIp

`[]string`

Used for configuring advanced_ddos_attack_l4_alert.

### spec.filters.targetZoneName

`[]string`

Used for configuring advanced_ddos_attack_l7_alert.

### spec.filters.trafficExclusions

`[]string`

Used for configuring traffic_anomalies_alert.

- rule: traffic_exclusions entries must be security_events

### spec.filters.tunnelId

`[]string`

Used for configuring tunnel_health_event.

### spec.filters.tunnelName

`[]string`

Usage depends on specific alert type.

### spec.filters.type

`[]string`

Usage depends on specific alert type.

### spec.filters.where

`[]string`

Usage depends on specific alert type.

### spec.filters.zones

`[]string`

Usage depends on specific alert type (the zones the policy watches).

### spec.filters.alertTriggerPreferencesLongWindow

`[]string`

The long evaluation window, as a duration such as "4h". Takes at most
one value. custom_analytics requires it when alert_trigger_preferences
is slo, zscore_spike, zscore_drop or zscore_spike_and_drop; there it
must be at most 24h, and for the z-score types at least six times
alert_trigger_preferences_short_window.

- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.alertTriggerPreferencesMinimumThreshold

`[]string`

The minimum value the alert considers, as a number in a string (for
example "10"). Takes at most one value; usage depends on the alert
type.

- rule: alert_trigger_preferences_minimum_threshold must be a number written as a string, such as "10" or "0.5"
- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.alertTriggerPreferencesOperator

`[]string`

The operator that compares the query result with
alert_trigger_preferences_value: <, >, <=, >=, == or !=. Used for
custom_analytics, which requires exactly one value; it must be < unless
alert_trigger_preferences is threshold.

- rule: alert_trigger_preferences_operator must be one of <, >, <=, >=, ==, !=
- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.alertTriggerPreferencesShortWindow

`[]string`

The short evaluation window, as a duration such as "5m". Takes at most
one value. custom_analytics requires it (at least 1m there), and so does
queues_lag_alert (at least 5m).

- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.checkId

`[]string`

Magic endpoint health check IDs, each a UUID. Used for configuring
magic_endpoint_healthcheck_alert, which requires check_id together with
alert_trigger_preferences set to slo, a numeric
alert_trigger_preferences_value, and selectors set to failures.

- rule: {"repeated":{"items":{"string":{"uuid":true}}}}

### spec.filters.executionInterval

`[]string`

How often the alert's query runs, as a duration in whole seconds such as
"5m". Used for configuring custom_analytics when source is sql_api
(other sources reject it). Takes at most one value, never shorter than
the query's minimum: 1m, or 10m for Log Explorer datasets. Unset keeps
the stored interval, which Cloudflare sets to that minimum on create.

- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.queryId

`[]string`

The saved query ID. Used for configuring
stakeout_saved_query_daily_digest_alert and
stakeout_saved_query_immediate_alert, which require exactly one value.

- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.source

`[]string`

The dataset the alert queries: workers_analytics_engine or sql_api. Used
for configuring custom_analytics, which requires exactly one value.

- rule: source must be workers_analytics_engine or sql_api
- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.totalSpendDollars

`[]string`

The budget threshold in US dollars, as a number greater than zero in a
string (for example "500"). Used for configuring billing_budget_alert,
which requires exactly one value.

- rule: total_spend_dollars must be a number greater than zero written as a string, such as "500"
- rule: {"repeated":{"maxItems":"1"}}

### spec.filters.tokenId

`[]string | valueFrom`

The Access service tokens expiring_service_token_alert watches, by
service token ID. Leave it empty to watch every current and future
service token.
When using value_from, defaults to CloudflareZeroTrustAccessServiceToken kind and status.outputs.service_token_id field path.

- references: CloudflareZeroTrustAccessServiceToken (`status.outputs.service_token_id`)
- rule: write as {value: <literal>} or {valueFrom: {kind: CloudflareZeroTrustAccessServiceToken, name: <that resource's name>, fieldPath: status.outputs.service_token_id}} -- a bare string does not parse

## Validation Rules

- `custom_analytics.required_filters`: custom_analytics requires filters.source, filters.alert_trigger_preferences_operator and filters.alert_trigger_preferences_short_window, one value each
- `billing_budget_alert.required_filters`: billing_budget_alert requires filters.total_spend_dollars, the budget threshold in US dollars
- `stakeout_saved_query.required_filters`: stakeout_saved_query_daily_digest_alert and stakeout_saved_query_immediate_alert require filters.query_id, the saved query ID
- `magic_endpoint_healthcheck_alert.required_filters`: magic_endpoint_healthcheck_alert requires filters.check_id (one or more health check IDs)
- `execution_interval.sql_api_only`: filters.execution_interval applies only to custom_analytics with source sql_api -- other sources reject it

## Outputs

Reference an output from another manifest as `valueFrom: {kind: CloudflareNotificationPolicy, name: <resource-name>, fieldPath: status.outputs.<output>}`.

| Output | Type | Description |
|---|---|---|
| `status.outputs.policy_id` | `string` | The Cloudflare-assigned UUID of the policy. |

## References

Fields that can point at another resource's outputs:

| Field | Kind | Output |
|---|---|---|
| `spec.mechanisms.webhookIds` | CloudflareNotificationWebhook | `status.outputs.webhook_id` |
| `spec.filters.tokenId` | CloudflareZeroTrustAccessServiceToken | `status.outputs.service_token_id` |

## See Also

- [Overview](../README.md)
