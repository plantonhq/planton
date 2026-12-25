# Azure Cognitive Account -- Operational Guide

Judgment that saves real time when running AI services accounts. The field reference lives in the API Explorer; this is the operational layer above it.

## Deleting an account does not free its name

Cognitive accounts soft-delete: the deleted account becomes a purgeable ghost that keeps holding the account name (the Key Vault recycle-bin pattern). A teardown followed by a recreate under the same name fails with a name conflict until the ghost is purged -- the module purges on destroy by default, but accounts deleted outside Planton (portal, scripts) linger. `az cognitiveservices account list-deleted` shows the ghosts; `az cognitiveservices account purge` clears one.

## Set the custom subdomain on day one

Network ACLs and Entra ID (token) authentication both require a custom subdomain, and while one can be ADDED to an account that never had one, CHANGING it replaces the account. Naming it at creation costs nothing and keeps every hardening path open; retrofitting a rename later costs a re-deploy of the account and everything on it.

## OpenAI capacity is quota, not money

A Standard/GlobalStandard account and its deployments carry no idle cost -- but every model deployment draws from a per-subscription, per-region quota of tokens-per-minute. A rejected deployment ("InsufficientQuota") is a quota request away, not a pricing tier away. The expensive class is different: ProvisionedManaged deployments bill their PTU capacity continuously from the moment they exist.

## Kind changes: one pair upgrades, everything else replaces

`OpenAI` <-> `AIServices` changes apply in place -- that is the designed growth path from "we deploy models" to "we run AI Foundry projects and agents". Any other kind change replaces the account (new endpoint, new keys, dependents re-wire). Treat single-service accounts as fixed-purpose.

## Keys off is the hardened posture -- flip it before dependents exist

`localAuthEnabled: false` empties both key outputs and forces Entra ID tokens. Flipping it later invalidates whatever consumed the keys, so decide the auth posture before applications wire themselves to `primary_access_key`. The system-assigned identity output is what Key Vault and storage grants bind to.

## Responsible-AI policies are account-level, selection is per-deployment

Filters live on the account (`raiPolicies`), deployments opt in by name (`raiPolicyName`). Renaming a policy replaces the ARM child AND breaks every deployment that selected the old name -- treat policy names as an interface, not a label. A policy referencing a custom blocklist needs the blocklist on the same account; define both in one spec and the module orders them.

## Binary content filters deploy through Terraform only (for now)

The graded filters (Hate, Sexual, Violence, Selfharm) carry a `severityThreshold` and deploy on both engines. The severity-less BINARY filters (Jailbreak, Indirect Attack, Protected Material Text/Code) deploy through Terraform only: the classic Pulumi SDK still requires a severity on every filter while Azure rejects one on the binary names, so the Pulumi module fails loudly rather than send a value Azure never asked for. A policy that must include a binary filter pins the resource to the Terraform provisioner until a v5-bridged Pulumi SDK ships.

## A blocklist can fail the whole deploy -- test one before you rely on it

Creating a `raiBlocklists` entry can fail with Azure's own "Failed to create blocklist" (a 500), after about 30 minutes of retries, leaving the account behind half-configured. Measured in one subscription in December 2026, and still failing there on 2026-12-25: every region and API version tried, and the subscription's owner calling Azure directly, got the same answer, so it is not a permission. Whether other subscriptions are affected is not known.

Before you put `raiBlocklists` in a manifest you depend on, create one by hand in your own subscription (`<account-id>` is the account's ARM id, `/subscriptions/...`):

```
az rest --method put \
  --url "https://management.azure.com<account-id>/raiBlocklists/probe?api-version=2024-10-01" \
  --body '{"properties":{"description":"probe"}}'
```

If that fails, deploy the account without the list and add it later: blocklists are separate children, so adding one does not replace the account. Planton's own proof of this kind covers the account and its policies; no passing run has yet created a blocklist or adopted one.

