---
title: Looking in a Cloudflare R2 Bucket Through Planton
description: A Cloudflare R2 bucket Planton deployed (a CloudflareR2Bucket), looked in without a Cloudflare login. Covers naming the bucket, listing its folders and objects (a Service Hub build's folders named by their commit and run), an object's details, what is refused and why, and who may look.
---

# Looking in a Cloudflare R2 Bucket Through Planton

A person asks whether a build's bundle landed in their R2 bucket, what a folder holds, or what an object is (its size, type, when it was written). Planton answers without a Cloudflare login through `planton r2` on the CLI arm. It reads with the connection Planton deploys the bucket through: REST calls with its API token, and objects through R2's S3 API with the key pair Cloudflare derives from that token.

## Name the bucket once

Name it as wrangler does, `bucket/key`: Planton finds the CloudflareR2Bucket component that deploys it. Or name the component with `-r`: `-r CloudflareR2Bucket/<slug> --env <env>`, after which the argument is a prefix or key inside its bucket. R2 names are unique per account and jurisdiction, so when two components record the same name, the name is refused as ambiguous and the answer names the `-r` form to use.

Only buckets Planton deployed open. One deleted outside Planton is said so; one deleted and made again under the same name is refused as recreated outside Planton until its component is applied again, and Planton reads nothing of it.

## Look

```bash
planton r2 ls
planton r2 ls kiln29-builds/services/site/
planton r2 stat kiln29-builds/services/site/16f3e98/svcpipe_01m9c/production/index.js
```

- `ls` with no argument lists the R2 buckets Planton deploys that the person can see, each with the `-r` reference to copy. With a bucket, it prints one folder level as `aws s3 ls` does: folders first as `PRE`, then each object with its modified time, its size in bytes and its name. A folder Service Hub stored a Worker's build in is followed by the commit behind it (its first line and short sha, `Latest` on the newest), and a run's folder by its run number, for a service the person may see. `--recursive` lists every key under the prefix. `-o json` writes one page whole; `--starting-token` with its `next_continuation_token` reads the next.
- `stat` reads an object's details as Cloudflare's dashboard lists them: size, when it was written, type (or "Not set" when the upload named none: Cloudflare then serves it as `application/octet-stream`), storage class, entity tag, CRC64NVME, and the names of its custom metadata, never their values. An object the bucket doesn't have exits 3.

Looking never reads what an object holds.

## What a refusal means

- **Planton refused the look:** the person holds nothing that looks at R2 in the component's environment. The answer names who can grant R2 Viewer there.
- **Cloudflare refused the read:** the connection's token lacks Workers R2 Storage Read. Someone edits the token in Cloudflare to add the group, then verifies the connection.
- **R2 isn't turned on for the account,** or **Cloudflare is limiting the account's API calls** (1,200 per 5 minutes, the dashboard's own included): said as such; ask again in a few minutes.

## Who may look

Looking takes R2 Viewer, or a Developer, Infrastructure Admin, Auditor or Release Approver seat, in the environment of the component that deploys the bucket. A coding agent looks wherever its person may. Every look is a line in the organization's Access Log.
