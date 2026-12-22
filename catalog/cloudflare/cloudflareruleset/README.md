# Cloudflare Ruleset

Provision and manage Cloudflare Rulesets using Planton's unified API — Origin Rules, WAF Custom Rules, Cache Rules, Redirect Rules, Transform Rules, and more.

## Overview

Cloudflare Rulesets are ordered collections of rules that execute during specific phases of HTTP request processing on the Cloudflare edge network. A single `CloudflareRuleset` component can model any phase — the `phase` and rule `action` fields determine the behavior.

Common use cases include:

- **Origin Rules** (`http_request_origin`) — Override the origin server for matching requests (e.g., split traffic between origins based on URL path)
- **WAF Custom Rules** (`http_request_firewall_custom`) — Block, challenge, or log requests matching security expressions
- **Cache Rules** (`http_request_cache_settings`) — Configure per-path caching behavior, edge TTL, and browser TTL
- **Redirect Rules** (`http_request_dynamic_redirect`) — Redirect requests with custom status codes
- **Transform Rules** (`http_request_transform`, `http_response_headers_transform`) — Rewrite URLs or modify headers

This kind models the full v5 `cloudflare_ruleset` surface — every phase and action, with the complete `action_parameters` tree — so an advanced organization can reach the long tail (custom cache keys, Cache Reserve, set_config, set_cache_control directives, log custom fields, rate limiting) rather than just the common knobs.

## Key Features

- **All 24 Phases**: Full coverage of Cloudflare's request processing pipeline
- **20 Action Types**: route, block, challenge, execute, skip, redirect, rewrite, score, compress_response, serve_error, set_cache_settings, set_cache_control, set_cache_tags, set_config, log_custom_field, and more
- **Rate Limiting**: Per-rule `ratelimit` (characteristics, period, thresholds, mitigation timeout) for the `http_ratelimit` phase
- **Configuration Rules**: `set_config` per-path settings — SSL mode, security level, Rocket Loader, Polish, auto-minify, email obfuscation, the WebMCP bridge and its tool packs, and the rest
- **Origin Override**: Route traffic to different origins with custom Host headers and SNI
- **Managed WAF Integration**: Execute Cloudflare's managed rulesets with per-rule and per-category overrides; `exposed_credential_check` for leaked-credential detection
- **Advanced Cache Control**: Custom cache keys (cookie/header/host/query-string/user), Cache Reserve, edge/browser TTLs, vary, origin range requests, set-cache-control directives, and serve-stale
- **Validation**: Built-in protobuf/CEL validation for required fields, enum value sets, and mutual-exclusion constraints
- **Zone or Account Scope**: Create rulesets at zone level (single domain) or account level (all domains)

## Prerequisites

1. **Cloudflare Zone** (for zone-level rulesets): Use the `CloudflareDnsZone` component or provide a zone ID
2. **API Token**: a Cloudflare API token with the permission of the phase you deploy. On a zone that is Zone WAF for firewall and rate limiting rules, Cache Rules for cache rules, Config Rules for configuration rules, Origin Rules for origin rules, Single Redirect for redirects, Transform Rules for rewrites and header changes, Custom Error Rules for error pages, and Response Compression for compression, each with Edit. On an account it is Account Rulesets with Edit
3. **Cloudflare Proxy Enabled**: Origin Rules and most request-phase rulesets require Cloudflare proxy (orange cloud) to be enabled on the DNS record
4. **Planton CLI**: Install from [planton.dev](https://planton.dev)

## Quick Start

### Origin Rule

Route non-marketing traffic to a Kubernetes origin:

```yaml
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareRuleset
metadata:
  name: planton-origin-routing
spec:
  zoneId: "<your-zone-id>"
  rulesetKind: zone
  phase: http_request_origin
  name: "Route app traffic to K8s"
  rules:
    - expression: >-
        not (
          http.request.uri.path eq "/" or
          starts_with(http.request.uri.path, "/docs") or
          starts_with(http.request.uri.path, "/features") or
          starts_with(http.request.uri.path, "/_site")
        )
      action: route
      description: "Route non-marketing paths to K8s origin"
      actionParameters:
        hostHeader: "planton.ai"
        origin:
          host: "<k8s-lb-hostname>"
          port: 443
```

Deploy:

```bash
planton apply -f ruleset.yaml
```

### WAF Custom Rule

Block requests from specific IPs:

```yaml
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareRuleset
metadata:
  name: block-bad-actors
spec:
  zoneId: "<your-zone-id>"
  rulesetKind: zone
  phase: http_request_firewall_custom
  name: "Block malicious traffic"
  rules:
    - expression: 'ip.src eq 192.0.2.1'
      action: block
      description: "Block known bad actor"
      actionParameters:
        response:
          statusCode: 403
          content: "Access denied"
          contentType: "text/plain"
```

### Cache Rule

Override caching for static assets:

```yaml
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareRuleset
metadata:
  name: cache-static-assets
spec:
  zoneId: "<your-zone-id>"
  rulesetKind: zone
  phase: http_request_cache_settings
  name: "Cache static assets aggressively"
  rules:
    - expression: 'starts_with(http.request.uri.path, "/assets")'
      action: set_cache_settings
      description: "Cache assets for 24 hours at edge"
      actionParameters:
        cache: true
        edgeTtl:
          mode: "override_origin"
          defaultTtl: 86400
        browserTtl:
          mode: "override_origin"
          defaultTtl: 3600
```

## Spec Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `zoneId` | StringValueOrRef | One of zone/account | Cloudflare Zone ID |
| `accountId` | string | One of zone/account | Cloudflare Account ID |
| `rulesetKind` | enum | No (default: zone) | `zone`, `custom`, `managed`, `root` |
| `phase` | enum | Yes | Processing phase (24 values) |
| `name` | string | Yes | Human-readable ruleset name |
| `description` | string | No | Informative description |
| `rules` | repeated Rule | Yes (min 1) | Ordered list of rules |

### Rule Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `ref` | string | No | Stable reference ID (prevents rule recreation) |
| `expression` | string | Yes | Cloudflare wirefilter expression |
| `action` | enum | Yes | Action to perform (20 values) |
| `description` | string | No | Rule description |
| `enabled` | bool | No (default: true) | Whether rule is active |
| `actionParameters` | message | Depends on action | Action-specific configuration |
| `ratelimit` | message | For `http_ratelimit` | Rate-limit characteristics, period, thresholds |
| `logging` | message | No | Per-rule logging toggle |
| `exposedCredentialCheck` | message | No | Leaked-credential detection expressions |

### Action Parameters (by action type)

| Action | Key Parameters |
|--------|---------------|
| `route` | `hostHeader`, `origin { host, port }`, `sni { value }` |
| `block` | `response { statusCode, content, contentType }` |
| `rewrite` | `uri { path, query }`, `headers` (map) |
| `redirect` | `fromValue { targetUrl, statusCode, preserveQueryString }` |
| `skip` | `phases`, `products`, `ruleset`, `rulesets`, `rules` (map of ruleset ID → rule IDs to skip inside it; incompatible with `ruleset`) |
| `execute` | `id`, `overrides { action, enabled, categories, rules }`, `matchedData { publicKey }` |
| `redirect` (from list) | `fromList { name (literal list name or a reference to a CloudflareList), key }` |
| `score` | `increment` |
| `compress_response` | `algorithms [{ name }]` |
| `serve_error` | `assetName`, `content`, `contentType`, `statusCode` |
| `set_cache_settings` | `cache`, `edgeTtl`, `browserTtl`, `serveStale`, `cacheKey`, `cacheReserve`, `vary`, `originRangeRequests { mode }`, `additionalCacheablePorts`, strip/respect toggles |
| `set_cache_control` | `maxAge`, `sMaxage`, `staleWhileRevalidate`, `private`, `noCache`, `mustRevalidate`, `immutable`, `noStore`, `public`, … |
| `set_cache_tags` | `operation`, `values`, `expression` |
| `set_config` | `ssl`, `securityLevel`, `polish`, `rocketLoader`, `autominify`, `bic`, `emailObfuscation`, `webmcpEnabled`, `webmcpPacks { values }`, … |
| `log_custom_field` | `cookieFields`, `requestFields`, `responseFields`, `rawResponseFields`, `transformedRequestFields` |

## Outputs

| Output | Type | Description |
|--------|------|-------------|
| `ruleset_id` | string | Cloudflare-assigned ruleset ID |
| `version` | string | Current ruleset version |
| `zone_id` | string | Zone ID (pass-through) |
| `phase` | string | Phase (pass-through) |
| `last_updated` | string | RFC3339 timestamp of the ruleset's last update |

## Phases Reference

| Phase | Purpose |
|-------|---------|
| `http_request_origin` | Origin Rules (override origin server) |
| `http_request_firewall_custom` | WAF Custom Rules |
| `http_request_firewall_managed` | WAF Managed Rulesets |
| `http_request_cache_settings` | Cache Rules |
| `http_request_dynamic_redirect` | Dynamic Redirect Rules |
| `http_request_redirect` | Bulk Redirect Rules |
| `http_request_transform` | URL Rewrite Rules |
| `http_response_headers_transform` | Response Header Modification |
| `http_ratelimit` | Rate Limiting Rules |
| `http_request_late_transform` | Late Transform Rules |
| `http_config_settings` | Configuration Rules |
| `http_custom_errors` | Custom Error Responses |

See `spec.proto` for the complete list of 24 phases.

## Expression Language

Rules use Cloudflare's wirefilter expression language. Common fields:

- `http.request.uri.path` — Request path (e.g., `"/api"`)
- `http.host` — Request hostname
- `ip.src` — Client IP address
- `ip.geoip.country` — Client country code
- `cf.threat_score` — Cloudflare threat score (0-100)
- `http.request.method` — HTTP method

Operators: `eq`, `ne`, `contains`, `in`, `not`, `and`, `or`. For prefix/suffix matching, prefer the FUNCTION form `starts_with(field, "value")` / `ends_with(field, "value")` — the bare `starts_with`/`ends_with` OPERATORS are rejected by the filter parser on free-plan zones (measured: 400 code 20127 "expected ComparisonOp"), while the function form parses on every plan.

Example: `not (starts_with(http.request.uri.path, "/static") or http.request.uri.path eq "/")`

## Best Practices

1. **One ruleset per phase per zone**: Cloudflare allows only one custom ruleset per phase per zone. Multiple rules go in the same ruleset.
2. **Use `ref` for stable rule identity**: Prevents Terraform from recreating rules when their position changes in the list.
3. **Order matters**: Rules are evaluated top-to-bottom. Place more specific rules before general ones.
4. **Test expressions**: Use the Cloudflare dashboard's expression builder to validate expressions before deploying.
5. **Proxy required**: Most request-phase rulesets require the orange cloud (Cloudflare proxy) to be enabled on the DNS record.

## Related Kinds

- **CloudflareDnsZone** — Manage the DNS zone that this ruleset applies to
- **CloudflareDnsRecord** — Manage DNS records (must be proxied for rulesets to take effect)

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
