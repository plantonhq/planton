# CloudflareNotificationPolicy guide

The judgment this guide protects you from: which filters a given alert type reads is Cloudflare's contract, and an alert with no working destination fails silently in the worst possible moment.

## Filters belong to alert types, and the pairing is API-owned

The `filters` message carries 53 fields because that is the provider's full set -- but a given alert type reads only a handful. `incident_impact` means something to `incident_alert` and nothing to `tunnel_health_event`; `pool_id` matters to the load-balancing families only. Each field's comment carries the provider's own guidance ("Used for configuring radar_notification", and so on) -- start there. A filter the type ignores is accepted and silently does nothing, which is the quiet way to build a policy that never fires the way you expected.

Four filter fields are enum-walled here, because those four are walled in the provider: `incident_impact`, `traffic_exclusions`, `alert_trigger_preferences_operator` (`<`, `>`, `<=`, `>=`, `==`, `!=`) and `source` (`workers_analytics_engine` or `sql_api`). Everything else is free-form by Cloudflare's design, including numeric thresholds and booleans, which all travel as strings. Where the provider says a filter takes one value (the trigger windows, the minimum threshold, the operator, the execution interval, the query, the source, the budget), the spec refuses a second.

## Where a type needs a filter, the spec says so

A few alert types don't work without their filter, and the provider says so, so validation refuses the manifest early instead of at apply:

- `custom_analytics` needs `source`, `alert_trigger_preferences_operator` and `alert_trigger_preferences_short_window` (at least `1m`). The operator must be `<` unless `alert_trigger_preferences` is `threshold`. `alert_trigger_preferences_long_window` is needed for `slo` and the z-score triggers (at most `24h`, and for z-scores at least six times the short window). `execution_interval` applies only with `source: [sql_api]`; leave it out and Cloudflare sets the query's minimum (`1m`, or `10m` for Log Explorer datasets), and removing it later keeps the stored interval.
- `billing_budget_alert` needs `total_spend_dollars`: one budget threshold in US dollars, greater than zero.
- `stakeout_saved_query_daily_digest_alert` and `stakeout_saved_query_immediate_alert` need `query_id`, the saved query.
- `magic_endpoint_healthcheck_alert` needs `check_id` (health check UUIDs), together with `alert_trigger_preferences: [slo]`, a numeric `alert_trigger_preferences_value` and `selectors: [failures]`.

`expiring_service_token_alert` watches every current and future Access service token unless `token_id` names some. Each entry is a service token ID, or a reference to a `CloudflareZeroTrustAccessServiceToken` in the same chart.

## At least one destination, and destinations must be real

This spec requires at least one of `emails`, `pagerduty_ids`, or `webhook_ids` -- the provider does not, so a destination-less policy is a shape Cloudflare will happily accept and never deliver from. That is a real footgun on an alerting product, hence the tightening.

Being present is not the same as working. A PagerDuty service UUID must come from an integration already connected in the Cloudflare dashboard, and a webhook UUID must point at a live `CloudflareNotificationWebhook`. Neither is validated at deploy; both fail at delivery time, which is exactly when you are relying on the alert.

## Many alert types need a bigger plan

The alert-type list is every type Cloudflare has, not the ones your account can create. Advanced DDoS (L4 and L7), bot traffic, several script-monitor and security-insight families, and others are Business or Enterprise features. `GET /accounts/{account_id}/alerting/v3/available_alerts` lists what a given account can create. Cloudflare refuses the create when the plan does not carry the type -- the failure is honest and immediate, but it happens at apply time, not at review time. Check the type against the account's plan before you promote the manifest.

## Deleting a policy is silent

Nothing downstream changes when a policy disappears: no destination is touched and no other policy notices. The only symptom is alerts that stop arriving, which nobody observes until the thing you were watching for happens. Treat alert coverage as reviewable infrastructure -- it belongs in the manifest for exactly that reason.

## Test what you can before you rely on it

Cloudflare's own alerting surface offers no synthetic fire, so the cheapest confidence is a policy on a type you can actually cause (a health check you can fail on purpose, a tunnel you can stop) delivered to a destination you can watch. Do that once per channel -- email, PagerDuty, webhook -- and you have proven the pipe rather than the configuration.

## Pairs well with

- [CloudflareNotificationWebhook](../cloudflarenotificationwebhook/README.md) -- register the webhook destinations this policy delivers to.
- [CloudflareHealthcheck](../cloudflarehealthcheck/README.md) -- the origin probes behind health-check alerts.
- [CloudflareLogpushJob](../cloudflarelogpushjob/README.md) -- pair a policy on `failing_logpush_job_disabled_alert` with every job that matters.
