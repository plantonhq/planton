---
title: Working in a Cloudflare Workers KV Namespace Through Planton
description: A Workers KV namespace Planton deployed (a CloudflareKvNamespace), worked in without a Cloudflare login. Covers naming the namespace, its settings and the Workers that bind it, listing keys by prefix, reading a value to a file, how the namespace is used (operations, read status, latency, storage, and the account's day against Workers Free's limits), the Access Log, the MCP tools, what is refused and why, and who may do what. A coding agent looks and reads; it never writes or deletes a key.
---

# Working in a Cloudflare Workers KV Namespace Through Planton

A person asks what a key in their KV namespace holds, which keys sit under a prefix, whether their Worker is actually reading the namespace, how big it is, whether Workers Free's daily limits are close, or who changed a key. Planton answers without a Cloudflare login through `planton cloudflare kv` on the CLI arm, and the looks through MCP tools too, with the connection Planton deploys the namespace through. Planton never keeps a value: a read goes from Cloudflare to the person who asked, and is recorded as a read.

Before reading a value, say what will happen: Planton reads that one key's value and metadata from Cloudflare, writes it to the file named, and records the read (who, which key) in the organization's Access Log, never what it held. After, say where the file is and that the value stays only there.

## Name the namespace once

Name the CloudflareKvNamespace component that deploys it with `-r`: `-r CloudflareKvNamespace/<slug> --env <env>` (or `env/CloudflareKvNamespace/slug`, or the component's id). Without `--env`, the environments that hold it are searched. Only namespaces Planton deployed open; one deleted outside Planton is said so, and nothing of it is read.

## Look

```bash
planton cloudflare kv namespace describe -r CloudflareKvNamespace/site-settings --env staging
planton cloudflare kv key list -r CloudflareKvNamespace/site-settings --env staging --prefix redirect:/
planton cloudflare kv key list -r CloudflareKvNamespace/site-settings --env staging --all
```

- `namespace describe` reads its title, id, jurisdiction and mode, the account and connection it is read through, and **Bound By**: the Workers Planton deploys whose KV binding reaches it (binding name, Worker, environment), or "No Worker binds this namespace." A Worker deployed outside Planton isn't listed there, but its reads still show in the metrics.
- `key list` lists keys in KV's byte order, each with when it expires ("Never" when it doesn't) and whether it carries metadata, never a value or what the metadata says. A page holds up to 1,000 keys, and a short page doesn't mean the end: follow `--cursor` with the cursor the page gives, or read every page with `--all`. Listing counts as a KV list operation on the account, as the dashboard's does.
- A key a CloudflareWorkersKvPair component declares is marked with that component. It changes only through the component, never here.

The console's Settings tab shows the same Bound By list, and a binding on a Worker's page opens the namespace's keys.

## Read a value

```bash
planton cloudflare kv key get banner -r CloudflareKvNamespace/site-settings --env staging --out ./banner.txt
```

`key get` reads one key's value and its metadata. With `--out`, the value is written to that file at mode 0600 and never replaces a file already there without `--force`; a coding agent always uses `--out`, so a value never lands in the conversation. A key the namespace no longer holds (expired or deleted) exits 3. The value can be up to 25 MiB, text, JSON or binary.

## How it is used

```bash
planton cloudflare kv namespace metrics -r CloudflareKvNamespace/site-settings --env staging
planton cloudflare kv namespace metrics -r CloudflareKvNamespace/site-settings --env staging --range 7d
```

`namespace metrics` reads Cloudflare's KV analytics live over 24h (the default), 7d or 31d, the 31 days Cloudflare keeps:

- reads, writes, deletes and lists over the range, and keys and storage, which Cloudflare reads once a day, so they are the newest day's;
- reads by how KV answered them: hot (served from a nearby cache), cold (fetched from central storage) and not found (no such key), and read latency at p50 to p99;
- the account's operations today, across every namespace, against Workers Free's daily limits (100,000 reads; 1,000 each of writes, deletes and lists; reset at 00:00 UTC). Past a limit on Free, further operations of that type fail until the reset. Workers Paid has no daily limit, and Cloudflare's reads don't say which plan an account is on, so say both.

Cloudflare reports KV operations about an hour after they happen, so the last hour's traffic may not show yet while yesterday's does, and today's count is at least what it says. Today is the UTC day; say what that is in the person's own time zone. If operations stay flat well past an hour, check Bound By and the Worker's own binding. Planton's own browsing (listing keys, reading a value) is counted like any other operation. Numbers Cloudflare sampled are said as estimates.

## What happened, and who did it

```bash
planton cloudflare kv access-log -r CloudflareKvNamespace/site-settings --env staging --since 24h
planton cloudflare kv access-log -r CloudflareKvNamespace/site-settings --env production --act delete --since 7d
```

Every look (the header, a page of keys, the metrics), read, write and delete through Planton is a line of the organization's Access Log: who, which key, and how it ended, never a value. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else their own.

## MCP tools

`find_cloudflare_kv_namespaces`, `get_cloudflare_kv_namespace`, `list_cloudflare_kv_keys`, `get_cloudflare_kv_namespace_metrics` and `list_cloudflare_kv_namespace_access_entries` answer the looks. None returns a value or what a key's metadata says: an agent reads a value only through `planton cloudflare kv key get --out`, and writing and deleting keys are a person's acts.

## What a refusal means

- **Planton refused the act:** the person holds nothing that grants it in the component's environment. The answer names the role (Cloudflare KV Viewer to look, Cloudflare KV Reader to read a value, Cloudflare KV Editor to write and delete) and who can grant it there.
- **A coding agent was refused a write or delete:** those are a person's acts, whatever the person's role. Tell the person the command to run themselves.
- **A key a component declares was refused:** change it through that component, which writes it on each deploy. That is a deploy, under the environment's own deploy rules and approvals, never a KV write.
- **Cloudflare refused:** the connection's token lacks a permission group: Workers KV Storage Read (looks and reads), Workers KV Storage Write (writes and deletes) or Account Analytics Read (metrics alone; the keys still open). Someone edits the token in Cloudflare to add it, then verifies the connection; the connection's grant includes KV Operations.

## Who may do what

In the environment of the component that deploys the namespace: Cloudflare KV Viewer and the Infrastructure Admin, Auditor and Release Approver seats look; Cloudflare KV Reader and a Developer seat also read values; Cloudflare KV Editor, a Developer seat and the Organization Owner also write and delete keys, and a protected environment asks why. A grant made on the whole organization reaches a protected environment for looking and reading, and stops there for writing and deleting. A coding agent looks and reads wherever its person may, saves a value only to a file through the CLI, and never writes or deletes a key.

## When the person is wary

- **Does Planton keep our values?** No. A value travels from Cloudflare to the person or file that asked; Planton records only that it was read, by whom, and which key.
- **Can an agent change our keys?** No. Writing and deleting are refused to coding agents whatever their person may do, and every attempt is on the Access Log. Planton knows a coding agent by the key it signs in with, which is made for an agent. A key a component declares changes only by deploying that component, under the environment's deploy rules. What an agent does with its own Cloudflare token, outside Planton, Planton neither sees nor records.
- **What does Planton hold in our Cloudflare account?** The connection's API token, which the account's owner made and can narrow or delete in Cloudflare at any time; removing Workers KV Storage Read, Write or Account Analytics Read from it turns off exactly that part.
