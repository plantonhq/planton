# Static Site (Workers Static Assets)

A pure static site or single-page app served from Cloudflare's edge — no
server-side code. This is the build-and-upload hosting model (the converged
successor to Cloudflare Pages): build your site locally or in CI, and the module
uploads the output directory.

## When to use

- A marketing site, docs site, or SPA (React/Vue/Svelte/Angular build output).
- You build the artifact yourself and want to deploy it as desired state — a new
  deploy with a changed `directory` ships a new version.

## Key choices

- `assets.directory`: your build output directory, uploaded at deploy.
- `assets.config.notFoundHandling: single-page-application`: serves `/index.html`
  for unmatched routes (drop this for a multi-page static site, or use `404-page`
  to serve `/404.html`).
- No script source is set — this Worker is assets-only.
- Each deploy with changed files uploads a new version of the site. A
  `deployment` can split requests between two versions (a canary) or serve an
  earlier one again (a rollback); every version in a split must use the same
  `assets.config.basePath`.

## Placeholders

| Placeholder | Description |
|---|---|
| `0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d` | 32-character Cloudflare account ID |
