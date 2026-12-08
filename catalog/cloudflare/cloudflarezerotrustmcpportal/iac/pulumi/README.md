# CloudflareZeroTrustMcpPortal Pulumi Module

Pulumi (Go) IaC module for MCP portals (curated, Access-protected MCP server collections).

## Architecture

```
main.go                   — Entrypoint loading the IaC input
module/main.go            — Resources(): provider setup, resource, outputs
module/locals.go          — Locals initialization
module/mcp_portal.go      — cloudflare.ZeroTrustAccessAiControlsMcpPortal
module/outputs.go         — output keys
```

## Behavior

Mirrors the Terraform module's contract exactly. The portal's `portal_id` (the provider's `id`) is user-supplied and forces replacement; `hostname` and `name` update in place. The `servers` rows are an ordered list at the provider: they are sent in declaration order, and reordering spec rows is an in-place update.

## Outputs

| Name | Description |
|------|-------------|
| `portal_id` | The portal's identifier (the user-chosen slug) |
| `hostname` | The hostname the portal is served on |

## Provider Version

Uses `pulumi-cloudflare` SDK v6 (Cloudflare Terraform provider v5 line).
