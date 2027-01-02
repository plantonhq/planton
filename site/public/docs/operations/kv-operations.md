---
title: "Cloudflare Workers KV Namespaces"
description: "Work with the Workers KV namespaces Planton deployed: keys by prefix, values, writes and deletes, metrics, who may do what, and a record of every act"
icon: cloudflare
order: 28
tags:
  - Cloud Ops
  - Cloudflare
  - Workers KV
  - Access Log
---

# Cloudflare Workers KV Namespaces

Workers KV is Cloudflare's key-value store, where teams keep feature flags, redirects and site settings. With Planton, your team reads and changes the KV namespaces Planton deployed without a Cloudflare login. Each person and each coding agent sees and does only what their role allows in the namespace's environment. Planton records every act before it reaches Cloudflare; if the record can't be written, the act doesn't happen. Planton never keeps a value: it goes from Cloudflare to the person who asked. The console, Planton Desktop and the `planton cloudflare kv` commands do the same things.

Planton reaches Cloudflare through the [Runner](/docs/runner) that runs in your network.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R --> K[Your KV namespace in Cloudflare]
```

## Open a Namespace

A namespace opens from its component's **More** menu with **Open in Workers KV**. It also opens from a Worker's page: in the Worker's **Settings**, a KV binding under **Bindings** links to the namespace's keys. Its page leads with the namespace's title and the component that deploys it. Its tabs follow the dashboard's: **KV Pairs**, **Metrics** and **Settings**.

**Settings** shows the namespace's title, its **Namespace ID** (the id a Worker's binding names in `wrangler.toml`), its jurisdiction, its mode (Classic or Instant) and its Cloudflare account. These are fixed when the namespace is made, or change only through its component. Below them:

- **Declared Keys**: keys you manage as code. A `CloudflareWorkersKvPair` component writes its key on every deploy;
- **Bound By**: the Workers Planton deploys whose KV binding reaches the namespace, with each Worker, its environment and the binding's name in its code. A Worker deployed with `wrangler` outside Planton isn't listed, but its reads still show in **Metrics**.

From the terminal, name a namespace by its component:

```bash
planton cloudflare kv namespace describe -r CloudflareKvNamespace/site-settings --env staging
```

Without `--env`, the environments that hold the component are searched. Only namespaces Planton deployed open, and Planton reads each by the id its last deploy recorded. If someone deleted the namespace outside Planton, Planton says so and reads nothing.

## Keys

**KV Pairs** lists keys in the order KV keeps them, by the bytes of their names. Each key shows when it expires ("Never" when it doesn't) and whether it carries metadata. A value is never listed, nor what a key's metadata says. **Search keys by prefix** finds the keys whose names start with what you type, such as `redirect:/`.

Keys come a page at a time, up to 1,000. A page can hold fewer while more remain, so **Load More** reads on until Cloudflare says the list has ended. Listing keys counts as a KV list operation on your account, as the dashboard's listing does.

A key a `CloudflareWorkersKvPair` component declares is marked **Declared** with that component's name. Planton writes it on each deploy of that component, so it changes only there.

```bash
planton cloudflare kv key list -r CloudflareKvNamespace/site-settings --env staging --prefix redirect:/
planton cloudflare kv key list -r CloudflareKvNamespace/site-settings --env staging --all
```

In the terminal, a page that isn't the last gives the `--cursor` to read on, and `--all` reads every page in turn. The listing adds a **Declared By** column.

## Read a Value

Opening a key shows when it expires and whether it carries metadata. Its value and metadata stay hidden until you press **Show Value**. That read is recorded: its Access Log line names the key, never what it held. Text and JSON draw on the page. A binary value never draws, and a value over 1 MiB is downloaded instead. **Download**, in the key's **More** menu, saves the whole value as a file, and is recorded too. A value can be up to 25 MiB.

```bash
planton cloudflare kv key get banner -r CloudflareKvNamespace/site-settings --env staging --out ./banner.txt
```

With `--out`, the value is written to that file at mode 0600, and never over a file already there unless you add `--force`. Without it, a text or JSON value prints to standard output exactly as stored, and a binary value is never printed. For a key the namespace no longer holds (expired or deleted), the command exits with code 3.

## Change and Delete

Writing and deleting keys takes the **Cloudflare KV Editor** or Developer role in the namespace's environment. In a protected environment (one whose changes wait for an approver), Planton asks for a reason first.

```mermaid
flowchart TD
  A[You ask to write or delete a key] --> B{Your role allows it here?}
  B -->|no| X[Refused, and recorded]
  B -->|yes| C{A component declares the key?}
  C -->|yes| Y[Refused: change it through that component]
  C -->|no| D{Protected environment?}
  D -->|yes| E[Planton asks why]
  D -->|no| F[Planton records the act]
  E --> F
  F --> G[Cloudflare writes or deletes the key]
```

- **Add Entry** writes a new key: its value, when it expires (never, after a time, or at a time) and its metadata. **Edit**, on an open key, replaces it; opening **Edit** reads the value, so it is recorded as a read. A write replaces the whole pair, so writing a key again without an expiration or metadata keeps neither. Before replacing a key, Planton warns you what the new write drops, and the terminal asks for a yes.
- **Delete** sits last in a key's **More** menu. To delete several, choose their checkboxes and press the delete button, which names the count (**Delete 3 Keys**). A delete always asks first, naming the keys and the environment.
- KV keeps nothing it overwrites or deletes: a replaced value or a deleted key is gone for good. Changes reach every Cloudflare location within about a minute; until then, some readers may still get the old value.
- A key's name holds at most 512 bytes and its metadata at most 1,024. An expiration is at least 60 seconds away.
- The console writes text and JSON values up to 1 MiB. Change a binary value or a larger one from the terminal with `--path`, up to 25 MiB.
- When Cloudflare refuses some keys of a delete (Cloudflare allows one write per second to the same key), the page says how many went and keeps the rest selected, and **Try Again** deletes them.
- When Planton can't tell whether Cloudflare wrote a key (the answer never came), the page says it may or may not have been written and offers **Read the Key**, rather than writing again.

A declared key's checkbox, **Edit** and **Delete** are shut, saying which component writes it. Change it there: Planton shows a plan first, and the change goes through the environment's own deploy rules. Choosing every key listed leaves the declared ones out of the delete, and the confirm says so.

```bash
planton cloudflare kv key put banner "Closed 24-26 December" -r CloudflareKvNamespace/site-settings --env staging
planton cloudflare kv key put flags --path ./flags.json --metadata '{"source":"ci"}' --ttl 86400 -r CloudflareKvNamespace/site-settings --env production --reason "launch flags"
planton cloudflare kv key delete redirect:/old -r CloudflareKvNamespace/site-settings --env production --reason "retired page" --yes
planton cloudflare kv bulk delete ./old-redirects.json -r CloudflareKvNamespace/site-settings --env staging
```

`--yes` gives the yes ahead of time, and `--reason` the why a protected environment asks for. A value typed after the key stays in your shell's history; `--path` keeps it out. `bulk delete` takes a JSON array of key names, or the objects `wrangler kv key list` writes, up to 1,000 keys per command. When a component declares any of the keys, the whole delete is refused before anything is deleted. Writing many keys at once isn't offered: write one key at a time with `planton cloudflare kv key put`.

## Metrics

**Metrics** reads Cloudflare's Workers KV analytics live over the last **24 Hours**, the last **7 Days**, or **31 Days**: the last 31 full UTC days, which is all Cloudflare keeps:

- **Reads**, **Writes**, **Deletes** and **Lists** over the range;
- **Keys** and **Storage**, which Cloudflare reads once a day, so they are its newest daily reading;
- how KV answered reads: **Hot Reads** (served from a nearby cache), **Cold Reads** (fetched from central storage) and **Not Found** (no such key), and read latency from P50 to P99.

Cloudflare reports KV operations about an hour after they happen. The page says how far its data runs, and each chart's line stops at the last point Cloudflare has wholly reported, so a point still filling never reads as a drop. Planton's own browsing (listing keys, reading a value) counts like any other operation. When Cloudflare sampled the counts, they carry "≈".

**Today on Workers Free** shows the account's operations today, across every namespace in it, against Workers Free's daily limits: 100,000 reads, and 1,000 each of writes, deletes and lists. Each count is at least what it shows, because of the hour's delay. The day resets at 00:00 UTC, and the page says when that is in your time zone. On Workers Free, an operation type past its limit fails until the reset. Workers Paid has no daily limit. Cloudflare doesn't tell Planton which plan the account is on, so the page shows Free's limits and says Paid has none. Near or past a limit, it offers **Open Workers Plans in Cloudflare**.

```bash
planton cloudflare kv namespace metrics -r CloudflareKvNamespace/site-settings --env staging
planton cloudflare kv namespace metrics -r CloudflareKvNamespace/site-settings --env production --range 7d
```

The terminal says every time in UTC. `-o json` writes every point of every chart.

## Who May Do What

| You want to | Console | CLI | Role in the namespace's environment |
|---|---|---|---|
| Look at its settings, keys and metrics | KV Pairs, Metrics, Settings | `planton cloudflare kv namespace describe`, `namespace metrics`, `key list` | Cloudflare KV Viewer |
| Read a value and its metadata | Show Value, Download | `planton cloudflare kv key get` | Cloudflare KV Reader |
| Write or delete keys | Add Entry, Edit, Delete | `planton cloudflare kv key put`, `key delete`, `bulk delete` | Cloudflare KV Editor |

The Developer role in the environment reads values and writes and deletes keys too. Infrastructure Admins, Auditors and Release Approvers see settings, keys and metrics, but not values. The Organization Owner reads values and writes and deletes keys. The roles are in the [roles table](/docs/security/authentication-and-authorization#roles).

**Access**, in the namespace's header, shows who can **Look**, **Read** and **Change** there, and where each grant was made. **Grant Access** starts a grant on Cloudflare KV Viewer. A grant made on the whole organization reaches a protected environment for looking and reading, and stops there for changing: only a grant made on that environment writes or deletes. Access is in the web console: Planton Desktop runs for one person, so it has no Access view.

```bash
planton grant cloudflare-kv-reader --to team/support --env production
```

## Coding Agents

A coding agent looks and reads wherever the person it acts for may. It saves a value only to a file, with `planton cloudflare kv key get --out`, so the value never enters its conversation; the MCP tools never return a value or what a key's metadata says. It never writes or deletes a key, whatever that person's role allows.

## Who Did What: the Access Log

Every look (the settings, a page of keys, the metrics), read, write and delete made through Planton is a line, and so is every one Planton refused. Each line says who, the coding agent they acted through, the namespace, what was asked and how it ended:

- a search's prefix;
- the key read, and whether it was shown or downloaded;
- the key written, its size, and whether an expiration or metadata was set;
- the keys a delete named, and how many Cloudflare deleted;
- the reason, when one was asked.

Never a value, nor what a key's metadata says. Planton writes the line before the act reaches Cloudflare, and an act whose line can't be written doesn't happen.

**Access Log**, in the namespace's header, opens the organization's log narrowed to the namespace. An open key shows its own last three lines, with **All Lines**. Owners, Infrastructure Admins and Auditors read everyone's lines, anyone else their own. Writes and deletes also appear in **Organization Activity**, where a bulk delete appears as one entry.

```bash
planton cloudflare kv access-log -r CloudflareKvNamespace/site-settings --env production --act read --since 24h
planton cloudflare kv access-log -r CloudflareKvNamespace/site-settings --env production --act delete --since 7d
```

## What Planton Needs in Cloudflare

Planton needs three permission groups on the Cloudflare connection's token. On the connection they are one choice, **KV Operations**, under **Planton's Own Uses**:

| Permission group | What it lets Planton do |
|---|---|
| Workers KV Storage Read | Read the namespace, its keys, and, when a person who may read values asks, a key's value and its metadata |
| Workers KV Storage Write | Write a key and delete keys, only when a person who may change them asks; coding agents never do |
| Account Analytics Read | Read **Metrics**; without it only Metrics is refused, and the keys still open |

Every token that deploys a KV namespace already holds Workers KV Storage Read and Write. A token made only to deploy KV doesn't hold Account Analytics Read. When Cloudflare refuses, the page names the missing group and the person who made the connection: add the group to the token in Cloudflare, then press **Verify** on the connection ([what Verify tells you](/docs/connections/cloud-providers#what-verify-tells-you)). Removing a group from the token turns off exactly that part.
