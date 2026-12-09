# CloudflareLoadBalancer

A zone-scoped Cloudflare Load Balancer: Global Server Load Balancing (GSLB) that
attaches a DNS hostname to one or more **pools** and steers traffic across them
with health-aware failover, geo-routing, weighted distribution, and session
affinity.

## The three resources

Cloudflare models load balancing as three resources with distinct scopes and
lifecycles, and Planton mirrors that with three composable kinds:

| Kind | Scope | Role |
|---|---|---|
| `CloudflareLoadBalancerMonitor` | account | Health check that probes origins |
| `CloudflareLoadBalancerPool` | account | A group of origins, health-checked by a monitor |
| `CloudflareLoadBalancer` | zone | Attaches a hostname to pools and steers traffic |

Pools and monitors are **account-scoped and reusable** — one pool can back many
load balancers, and one monitor can health-check many pools. This load balancer
references pools by ID or `valueFrom`; define the pools and monitor as their own
resources.

## Requirements

- **Load Balancing add-on**: Cloudflare Load Balancing is a paid account add-on and
  must be enabled on the account first, or the entire Load Balancing API returns `403`.
- **API token**: requires **Zone → Load Balancers → Edit** for the load balancer
  (zone-scoped), plus **Account → Load Balancing: Monitors and Pools → Edit** for the
  pools and monitors it references. Note the zone-scoped `Load Balancers` group is
  distinct from the account-level "Load Balancers Account" permission — the zone-scoped
  group is what authorizes creating a load balancer on a zone
  (`POST /zones/{zone}/load_balancers`).

## Quick start

```yaml
# 1. A health check (account-scoped, reusable)
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareLoadBalancerMonitor
metadata:
  name: web-https
spec:
  accountId: 0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d
  type: https
  path: /health
  expectedCodes: "2xx"
---
# 2. A pool of origins, health-checked by the monitor
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareLoadBalancerPool
metadata:
  name: web-pool
spec:
  accountId: 0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d
  name: web-pool
  origins:
    - name: primary
      address:
        value: 203.0.113.10
    - name: secondary
      address:
        value: 198.51.100.20
  monitor:
    valueFrom:
      kind: CloudflareLoadBalancerMonitor
      name: web-https
      fieldPath: status.outputs.monitor_id
---
# 3. The load balancer (zone-scoped) referencing the pool
apiVersion: cloudflare.planton.dev/v1alpha1
kind: CloudflareLoadBalancer
metadata:
  name: api-lb
spec:
  hostname: api.example.com
  zoneId:
    valueFrom:
      kind: CloudflareDnsZone
      name: example-zone
      fieldPath: status.outputs.zone_id
  defaultPools:
    - valueFrom:
        kind: CloudflareLoadBalancerPool
        name: web-pool
        fieldPath: status.outputs.pool_id
  fallbackPool:
    valueFrom:
      kind: CloudflareLoadBalancerPool
      name: web-pool
      fieldPath: status.outputs.pool_id
  proxied: true
  sessionAffinity: cookie
  steeringPolicy: off
```

## Configuration reference

| Field | Required | Description |
|---|---|---|
| `hostname` | yes | Fully-qualified DNS hostname for the load balancer (`app.example.com`; Cloudflare rejects a bare label with 400 code 1002) |
| `zoneId` | yes | Zone that owns the hostname (ID or `CloudflareDnsZone` ref) |
| `defaultPools[]` | yes | Ordered pools by failover priority (pool IDs/refs) |
| `fallbackPool` | yes | Pool of last resort when all others are unhealthy |
| `proxied` | no | Proxy through Cloudflare (orange cloud); default false |
| `enabled` | no | Enable the load balancer; default true |
| `steeringPolicy` | no | `off` (default), `geo`, `random`, `dynamic_latency`, `proximity`, `least_outstanding_requests`, `least_connections` |
| `sessionAffinity` | no | `none` (default), `cookie`, `ip_cookie`, `header` |
| `sessionAffinityTtl` | no | Affinity session expiry (seconds) |
| `sessionAffinityAttributes` | no | Drain, headers, cookie flags, zero-downtime failover |
| `ttl` | no | DNS TTL (gray-clouded only) |
| `regionPools` / `countryPools` / `popPools` | no | Geo code -> ordered pool list |
| `adaptiveRouting` | no | Zero-downtime failover across pools |
| `locationStrategy` | no | Location steering for non-proxied requests |
| `randomSteering` | no | Pool weights for random/least-* policies |
| `rules[]` | no | Traffic rules: condition -> steering overrides or a fixed response (rule count is capped by the Load Balancing subscription tier — Basic allows 1) |
| `networks` | no | Private networks the load balancer is enabled on |
| `poolSets[]` | no | Ordered pool sets, first match wins: match requests by location (or all of them) and route them to a flat pool list of their own, or answer with a fixed response |

## Traffic rules

Each rule matches requests with a [condition expression](https://developers.cloudflare.com/load-balancing/understand-basics/load-balancing-rules/expressions)
and does one of two things:

- **Override steering** for matched traffic: any subset of the load balancer's
  steering surface (pools, policy, affinity, TTLs, geo maps) can be overridden
  per rule. An unset override inherits the load balancer's setting; an explicit
  value — including `off`/`none` — overrides it.
- **Answer with a fixed response** at the edge (status code, content type,
  body, `Location` header) instead of routing to a pool. A fixed-response rule
  is always terminating.

Rules run in `priority` order (lower first). When no rule sets a priority, the
list order decides — set priorities explicitly only when you need cross-list
ordering guarantees.

```yaml
spec:
  rules:
    - name: maintenance-page
      condition: http.request.uri.path contains "/maintenance"
      fixedResponse:
        contentType: text/html
        messageBody: "<h1>Down for maintenance</h1>"
        statusCode: 503
    - name: api-no-affinity
      condition: http.request.uri.path contains "/api"
      overrides:
        sessionAffinity: none
        steeringPolicy: "off"
```

## Pool sets

A pool set is a simpler alternative to a rule when the only question is
*where* a request comes from. Each one matches by topology (`countries`,
`pops`, `regions`; a request matches when it appears in any populated list) or
matches everything (`matchAll`), and then routes to its own ordered `pools`
(with an optional `fallbackPool`, `steeringPolicy` and weights), or answers
with a `fixedResponse`. Pool sets are evaluated top to bottom and the first
match wins; they are independent of the steering fields above. The list is
sent whole, so removing one pool set of several removes it. A manifest with no
pool sets leaves the live ones alone (so an adopted load balancer imports
unchanged); to stop using the last pool set, mark it `disabled`.

```yaml
spec:
  poolSets:
    - name: europe
      match:
        topology:
          regions: [WEU, EEU]
      overrides:
        pools:
          - valueFrom:
              kind: CloudflareLoadBalancerPool
              name: eu-pool
              fieldPath: status.outputs.pool_id
    - name: everyone-else
      match:
        matchAll: true
      overrides:
        pools:
          - valueFrom:
              kind: CloudflareLoadBalancerPool
              name: us-pool
              fieldPath: status.outputs.pool_id
```

## Steering policies

- **`off`** (default): static failover over `defaultPools` (priority order).
- **`geo`**: route by `regionPools` / `countryPools` / `popPools`.
- **`random`**: weighted random selection (`randomSteering`).
- **`dynamic_latency`**: closest pool by round-trip time.
- **`proximity`**: closest pool by pool latitude/longitude.
- **`least_outstanding_requests`** / **`least_connections`**: load-aware selection.

## Outputs

| Output | Description |
|---|---|
| `load_balancer_id` | The load balancer ID |
| `load_balancer_dns_record_name` | The load balancer hostname |
| `load_balancer_cname_target` | The hostname clients point their DNS at |
| `zone_id` | The owning zone (the load balancer's API identity is `zones/{zone_id}/load_balancers/{id}`) |

## Composition

```
Monitor (account) -> Pool (account) -> LoadBalancer (zone) -> CloudflareDnsZone
```

Define a monitor and pool once, then reference the pool from any number of load
balancers across zones. Origins can themselves reference compute outputs, so the
whole traffic path is expressible as a dependency graph.

## Related kinds

- `CloudflareLoadBalancerPool` — referenced by `defaultPools`/`fallbackPool`/geo maps.
- `CloudflareLoadBalancerMonitor` — referenced by a pool's `monitor`.
- `CloudflareDnsZone` — provides `zoneId`.

---

© Planton. Licensed under [Apache-2.0](https://github.com/plantonhq/planton/blob/main/LICENSE).
