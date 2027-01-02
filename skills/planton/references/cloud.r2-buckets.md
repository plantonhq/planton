---
title: Working in a Cloudflare R2 Bucket Through Planton
description: A Cloudflare R2 bucket Planton deployed (a CloudflareR2Bucket), worked in without a Cloudflare login. Covers naming the bucket, listing its folders and objects (a Service Hub build's folders named by their commit and run), an object's details, copying objects down and up, deleting them, who can reach the bucket, its settings and metrics, the Access Log, the MCP tools, what is refused and why, and who may do what.
---

# Working in a Cloudflare R2 Bucket Through Planton

A person asks whether a build's bundle landed in their R2 bucket, what a folder holds, what an object is, to copy one down or up, to delete old builds, whether anyone on the internet can reach the bucket, or what it costs in operations. Planton answers without a Cloudflare login through `planton cloudflare r2` on the CLI arm, and the looks through MCP tools too. It works with the connection Planton deploys the bucket through: REST calls with its API token, and objects through R2's S3 API with the key pair Cloudflare derives from that token. Bytes never pass through Planton: a copy travels on a link signed with a temporary credential Cloudflare mints for that one act, limited to its objects, for five minutes.

## Name the bucket once

Name it as wrangler does, `bucket/key`: Planton finds the CloudflareR2Bucket component that deploys it. Or name the component with `-r`: `-r CloudflareR2Bucket/<slug> --env <env>`, after which the argument is a prefix or key inside its bucket. R2 names are unique per account and jurisdiction, so when two components record the same name, the name is refused as ambiguous and the answer names the `-r` form to use.

Only buckets Planton deployed open. One deleted outside Planton is said so; one deleted and made again under the same name is refused as recreated outside Planton until its component is applied again, and Planton reads and writes nothing of it.

## Look

```bash
planton cloudflare r2 ls
planton cloudflare r2 ls kiln29-builds/services/site/
planton cloudflare r2 stat kiln29-builds/services/site/16f3e98/svcpipe_01m9c/production/index.js
```

- `ls` with no argument lists the R2 buckets Planton deploys that the person can see, each with the `-r` reference to copy. With a bucket, it prints one folder level as `aws s3 ls` does: folders first as `PRE`, then each object with its modified time, its size in bytes and its name. A folder Service Hub stored a Worker's build in is followed by the commit behind it (its first line and short sha, `Latest` on the newest), and a run's folder by its run number, for a service the person may see. `--recursive` lists every key under the prefix. `-o json` writes one page whole; `--starting-token` with its `next_continuation_token` reads the next.
- `stat` reads an object's details as Cloudflare's dashboard lists them: size, when it was written, type (or "Not set" when the upload named none: Cloudflare then serves it as `application/octet-stream`), storage class, entity tag, CRC64NVME, and the names of its custom metadata, never their values. An object the bucket doesn't have exits 3.

Looking never reads what an object holds.

## Who can reach it, how it is configured, what it does

```bash
planton cloudflare r2 access kiln29-builds
planton cloudflare r2 settings kiln29-builds
planton cloudflare r2 metrics kiln29-builds --range 7d
```

- `access` answers first whether the bucket is public, and through which way in: its Public Development URL (r2.dev, rate-limited, for development only) and each custom domain with its ownership and certificate states. Each is set beside what Planton's record declares, and the component's drift verdict is said as its drift check gave it.
- `settings` reads the bucket's configuration in Cloudflare's dashboard order: its CORS policy (and whether the web console may upload to it), object lifecycle rules (Cloudflare's own Default Multipart Abort Rule reads "Set by Cloudflare" on a bucket that declares none), bucket lock rules, event notifications and default storage class, each as recorded, differing, or not set by Planton. Where a setting differs, `planton cloudflare r2 settings` and `get_cloudflare_r2_bucket_settings` also give Planton's record of it (the declared storage class, CORS rules, or the lifecycle or lock rule of that id in words), and they list the lifecycle and lock rules Planton declares that Cloudflare no longer holds; `access` and `get_cloudflare_r2_bucket_access` do the same for custom domains. These change only through the component, never behind it.
- `metrics` reads Cloudflare's analytics live over 24h, 7d or 30d: average storage, data retrieved, Class A and Class B operations split by operation, failed operations by what failed, and whether the month sits inside R2's free tier. The money is the component's Cost tab. It exits 1 when Cloudflare refuses both storage and operations.

When r2.dev was turned on in Cloudflare's dashboard behind Planton's back, the drift check says "Changed Outside Planton". A person puts it back through the component: the console's Reconcile deploys it and names everything it puts back first (r2.dev back to the record, a CORS rule added outside Planton removed, a dropped lock rule returned), replacing the Public Development URL resource on OpenTofu-run components; it never touches an object. On a Pulumi-run component, Deploy puts back the rest, and r2.dev is turned off in Cloudflare's dashboard, which the next drift check reads.

## Copy and delete

```bash
planton cloudflare r2 cp kiln29-builds/services/site/16f3e98/svcpipe_01m9c/production/index.js ./index.js
planton cloudflare r2 cp ./media/ kiln29-site-media/case-studies/ --recursive
planton cloudflare r2 rm kiln29-site-media/case-studies/old.png
planton cloudflare r2 rm kiln29-site-media/drafts/ --recursive
```

- `cp` copies both ways. The side on this machine is written as a path (`./`, `/`, `.`, `~/`); anything else is refused with the command to fix it. A download lands in a hidden file beside the destination at mode 0600, then moves into place, and never replaces a file already there without `--force`. An upload above 100 MiB goes in parts, four at a time, each bound to its CRC64NVME, and is read back before it is called done; overwriting an object asks first, since R2 keeps no earlier copy. `--content-type` names the type; by each file's extension when left out. No link ever appears in any output format.
- `rm` asks first: R2 keeps no versions, so a deleted object is gone for good. Before asking, it names any Service Hub build among the keys that an environment serves or that a release waits on at a gate; it never blocks on them. It deletes 1,000 keys an act and prints each key's result. A key a bucket lock rule holds is refused on its own, naming the rule and when it can go; the command exits 1 when R2 refused any key. Several acts of one copy or delete are told once in Organization Activity.

An Infrequent Access object's read is billed by Cloudflare as a retrieval: say so before copying many down.

## What happened, and who did it

```bash
planton cloudflare r2 access-log kiln29-builds --since 24h
```

Every look, read, change and delete through Planton is a line of the organization's Access Log, in one sentence each: who, which object or folder, and how it ended (a download is "Link Issued", since Planton never sees whether a link was used; an upload's checksum matched the file; a delete names what R2 refused). Cloudflare's own audit logs skip object operations, so this is the record of what was done through Planton. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else their own.

## MCP tools

`find_cloudflare_r2_buckets`, `get_cloudflare_r2_bucket`, `list_cloudflare_r2_objects`, `get_cloudflare_r2_object`, `get_cloudflare_r2_bucket_access`, `get_cloudflare_r2_bucket_settings`, `get_cloudflare_r2_bucket_metrics` and `list_cloudflare_r2_access_entries` answer the looks. None returns an object's contents, a custom metadata value or a link: an agent reads an object only through `planton cloudflare r2 cp`, and uploading and deleting are a person's acts.

## What a refusal means

- **Planton refused the act:** the person holds nothing that grants it in the component's environment. The answer names the role (Cloudflare R2 Viewer to look, Cloudflare R2 Reader to read, Cloudflare R2 Editor to upload and delete) and who can grant it there.
- **A coding agent was refused an upload or delete:** those are a person's acts, whatever the person's role.
- **Cloudflare refused:** the connection's token lacks a permission group: Workers R2 Storage Read (looks and reads), Workers R2 Storage Write (copies up, deletes, and every transfer link's credential) or Account Analytics Read (metrics). Someone edits the token in Cloudflare to add it, then verifies the connection; the connection's grant includes R2 Operations.
- **R2 isn't turned on for the account,** or **Cloudflare is limiting the account's API calls** (1,200 per 5 minutes, the dashboard's own included): said as such; ask again in a few minutes.

## Who may do what

In the environment of the component that deploys the bucket: Cloudflare R2 Viewer and the Infrastructure Admin, Auditor and Release Approver seats look; Cloudflare R2 Reader also reads (copies down, previews); Cloudflare R2 Editor, a Developer seat and the Organization Owner also upload and delete. A grant made on the whole organization reaches a protected environment for looking and reading, and stops there for uploading and deleting. A coding agent looks and reads wherever its person may, reads contents only through the CLI, and never uploads or deletes.
