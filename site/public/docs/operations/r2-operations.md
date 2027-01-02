---
title: "Cloudflare R2 Buckets"
description: "Work with the R2 buckets Planton deployed: preview, download, upload and delete objects, see who can reach a bucket, its metrics, and a record of every act"
icon: cloudflare
order: 27
tags:
  - Cloud Ops
  - Cloudflare
  - R2
  - Access Log
---

# Cloudflare R2 Buckets

From Planton, your team works with the R2 buckets Planton deployed, instead of from the Cloudflare dashboard. Nobody needs a Cloudflare login to browse, preview, download, upload or delete objects, or to read a bucket's settings and metrics. Each person and each coding agent sees and does only what their role allows in the bucket's environment, and every act is written down before it reaches Cloudflare. You can work from the console, Planton Desktop or the `planton cloudflare r2` commands. Where one of them differs, this page says so.

Downloads and uploads never pass through Planton. Planton checks your role and records the act, then the file goes straight between your machine and R2, on a link that works for one object and lasts five minutes. A text preview is the one exception: Planton reads the first 1 MiB of the object and shows it to you. An image or a video previews from a link, straight from R2.

Planton reaches Cloudflare through your organization's [Runner](/docs/runner):

```mermaid
flowchart LR
  P[You or your coding agent] -->|asks| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R -->|Cloudflare's API| B[Your bucket in R2]
  P -->|downloads and uploads, on five-minute links| B
```

## Open a Bucket

Open a bucket with **Open in Cloudflare R2**, in its component's **More** menu. It also opens from the environment or the run of a service that deploys it. It opens from a Worker's page too: under **Bindings**, in the Worker's **Overview** and **Settings**, each R2 binding names the component that deploys the bound bucket, and that name opens the bucket.

The bucket's page leads with its name in Cloudflare, the component that deploys it and its environment. Then come Cloudflare's own facts: **Location**, **Default Storage Class**, **Public Access**, and **Jurisdiction** when the bucket was made in one. Its tabs follow Cloudflare's order: **Objects**, **Metrics** and **Settings**, then **Access Log**.

From the terminal, name a bucket as `wrangler` does, `bucket/key`, and Planton finds the component that deploys it. Or name the component with `-r`, as `CloudflareR2Bucket/` followed by the component's name, and the argument becomes a folder or key inside its bucket. With `-r`, give the environment as `--env`, or lead the value with it (`production/CloudflareR2Bucket/acme-builds`). Without it, Planton uses the only environment that holds the component, or asks you to choose at a terminal; a script must give it. With no bucket and no `-r`, `planton cloudflare r2 ls` lists the R2 buckets Planton deploys that you can see:

```bash
planton cloudflare r2 ls
planton cloudflare r2 ls acme-builds/services/storefront/
planton cloudflare r2 stat acme-site-media/images/hero.png
planton cloudflare r2 ls -r CloudflareR2Bucket/acme-builds --env production services/
```

If two components record the same bucket name, Planton refuses the name as ambiguous; name the component with `-r` instead.

## Objects

Folders and objects list as Cloudflare's Objects tab lists them, in columns named **Objects**, **Type**, **Storage Class**, **Size** and **Modified**, 1,000 at a time. **Load More** reads the next 1,000. **Search this folder** asks R2 for every key in the open folder that starts with what you type, loaded or not. Switch from **Folders** to **Flat** to list every key under the open folder, without folders. **Add Folder** makes an empty folder in the open one. Beside the list, **Usage** shows the bucket's size and its Class A operations (writes and lists) and Class B operations (reads) over the last 30 days.

[Service Hub](/docs/ci-cd/what-is-a-service) stores each Worker build in the R2 bucket the Worker's build settings name ([Cloudflare Workers](/docs/ci-cd/cloudflare-workers)). In that bucket, builds sit under `services/`: one folder per service, then one folder per commit, one per run and one per environment. Planton names those folders for what they hold. A commit's folder reads as its commit's first line and short SHA, with **Latest** on the service's newest build. A run's folder reads as its number, such as **Run #27**. Among the folders already listed, **Search this folder** also finds a commit by its message or SHA, and a run by its number. A folder is named this way only for a service you may see; any other keeps its own name.

<!-- SCREENSHOT: R2 bucket Objects tab with build folders
  Page: /{org}/cloudflare/r2/{env}/{slug}?prefix=services/storefront/
  Action: Open a bucket that holds Service Hub builds, at one service's folder
  Focus: Commit folders named by their message and short SHA, Latest on the newest, and the Usage rail beside the list
  Alt: An R2 bucket's Objects tab listing build folders by commit message and short SHA, with Usage beside the list
-->

An object's page leads with its storage class and when it was created. Then come its **Preview**, its **Object Details** (type, size and checksums) and the names of its **Custom Metadata**, never their values. The preview shows text, an image or a video. A text preview reads the object's first 1 MiB. A gzipped object is unzipped first. A Worker bundle stored without a type still previews as text.

Cloudflare bills each read of an object in Infrequent Access as a retrieval. So such an object's page opens on **Billed as a Retrieval**, with what one read of it costs, whether a download or a preview, and its preview waits until you press **Show Preview**.

**Download** is the page's main action. **More** holds **Copy Link**, **Copy Key** and **Delete**. **Copy Link** copies the address of this object's page in Planton, not a download link: whoever opens it sees only what their own role allows.

## Download, Upload and Delete

The console downloads the objects you choose; a whole folder downloads from the terminal. `planton cloudflare r2 cp` copies between your machine and a bucket, so one side is always a local path:

```bash
planton cloudflare r2 cp acme-builds/services/storefront/ ./build/ --recursive
planton cloudflare r2 cp ./hero.png acme-site-media/images/
```

Uploading from the browser needs the bucket's **CORS Policy** to name Planton's console. When it doesn't, **Upload** shows the other ways to upload, the rule to add to the component's `cors` field, and a link to where the bucket is declared. The **Settings** tab's **CORS Policy** has **Allow the Console to Upload**, which opens the same place. The rule takes effect with the component's next deploy. Planton never writes it straight to the bucket. Planton Desktop and the CLI upload without it.

An upload counts as finished only once Planton has read the object back from R2 and checked its size and checksum (CRC64NVME). Files over 100 MiB go in parts.

R2 keeps no versions, so an overwrite replaces the object for good. `planton cloudflare r2 cp` asks before it overwrites; `--yes` answers yes ahead of time. The console's **Upload** and Planton Desktop send the files you choose without asking, so a file named like an object already in the folder replaces it.

Like an overwrite, a delete is for good. **Delete** lists the keys it will remove. When they hold a Service Hub build that an environment serves, or that a release waits on at an approval gate, the confirmation names each build first. It warns and never blocks.

You delete one folder at a time, on its own. Planton first counts every object under it, up to 100,000; past that, use `planton cloudflare r2 rm --recursive`. Then it asks you to type the folder's name, or a build folder's short SHA. Planton deletes keys 1,000 at a time. If a bucket lock rule holds a key, only that key is refused, with the rule named and when the key can go. The rest are deleted.

```bash
planton cloudflare r2 rm acme-site-media/images/old-hero.png
planton cloudflare r2 rm acme-site-media/drafts/ --recursive
```

`planton cloudflare r2 rm` asks first (`--yes` answers yes ahead of time), and exits 1 after naming each key R2 refused.

## Metrics

**Metrics** shows what the bucket holds and does, read live from Cloudflare's analytics over **24 Hours**, **7 Days** or **30 Days**. It opens on 30 days. Its tiles are Cloudflare's: **Average Storage**, **Data Retrieved**, **Class A Operations** and **Class B Operations**.

Under the tiles, each class is split by operation, so a bill can be explained: PutObject and ListObjects under Class A, GetObject and HeadObject under Class B. Class A operations write and list, Class B read, and deletes are free. One line shows how much of this month's free allowance the account has used: 1 million Class A and 10 million Class B operations, shared by every bucket on the account. What the bucket costs is on the component's **Cost** tab.

Below them come **Errors by What Failed**, the **Average Storage** and **Operations** charts, and **Request Distribution by Region** when Cloudflare names a region.

```bash
planton cloudflare r2 metrics acme-builds --range 30d
```

`--range` takes `24h`, `7d` or `30d`, the tab's three choices.

## Who Can Reach It

**Settings** opens on two answers. The first is whether the bucket's settings still match Planton's record, what the component declares: **In Sync**, or a callout about what differs (below). The second is Cloudflare's answer to who on the internet can reach it: **Public Access Enabled**, naming the custom domains and the Public Development URL that serve it, or **Public Access Disabled**. When Cloudflare serves the bucket in a way Planton's record doesn't declare, a red **This Bucket Is Public** leads instead. The header's **Public Access** gives the same answer. From the terminal, `planton cloudflare r2 access` gives it too.

Below, Cloudflare's sections come in Cloudflare's order, each setting with **In Planton's Record** beside **In Cloudflare**:

- **General**: name, location, jurisdiction, when the bucket was created, and its S3 API address;
- **Public Access**: its **Custom Domains**, each with its minimum TLS version, and its ownership and SSL status until the domain serves; and its **Public Development URL** (r2.dev);
- **CORS Policy**: each rule on one line;
- **Object Lifecycle Rules** and **Bucket Lock Rules**: each rule in words;
- **Event Notifications**: each a sentence of which actions send to which queue; Planton doesn't manage them, so each shows as Cloudflare holds it;
- **Default Storage Class**.

A setting that matches the record carries no mark. One Cloudflare holds otherwise reads **Differs From Planton's Record**, or **Changed Outside Planton** when the component's drift check found the change. A rule only Cloudflare holds reads **Not in Planton's Record**, and one only the record holds reads **In Planton's Record, Not in Cloudflare**. Cloudflare's own default lifecycle rule reads **Set by Cloudflare**.

<!-- SCREENSHOT: R2 bucket Settings tab with a change outside Planton
  Page: /{org}/cloudflare/r2/{env}/{slug}?view=settings
  Action: Show the Settings tab of a bucket whose Public Development URL was turned on in Cloudflare's dashboard
  Focus: The leading callout with Edit in Template and Reconcile, and the In Planton's Record and In Cloudflare columns
  Alt: R2 bucket Settings with a callout naming a change outside Planton, and each setting beside Planton's record
-->

When a setting differs, the tab opens on a callout that names each setting that differs. Its title is **Changed Outside Planton** when the component's drift check found the change. Its buttons are **View Changes** (only when the drift check found the change), **Edit in Template** and **Reconcile**. Changes always go through the component.

The drift check can't see the Public Development URL, or a lock rule removed from the record, so Planton reads those live from Cloudflare. **Reconcile** deploys the component and puts back the changes made outside Planton. Before you press it, it names each one: the Public Development URL set back to the record, a CORS rule added outside Planton removed, a rule Cloudflare dropped put back. It needs permission to change the component.

A deploy leaves two things alone. A custom domain Planton's record doesn't declare stays: remove it in Cloudflare, or declare it with **Edit in Template**. And on a component deployed with Pulumi whose Public Development URL differs, the button reads **Deploy**: it puts back every other change, but you turn the Public Development URL off yourself in Cloudflare's dashboard, on the bucket's Settings, then check for drift again.

```bash
planton cloudflare r2 access acme-builds
planton cloudflare r2 settings acme-builds
```

## Who May Do What

| You want to | Console | CLI | Role in the bucket's environment |
|---|---|---|---|
| Look at folders, objects, settings and metrics | Objects, Metrics, Settings | `planton cloudflare r2 ls`, `stat`, `access`, `settings`, `metrics` | Cloudflare R2 Viewer |
| Preview or download an object | Preview, Download | `planton cloudflare r2 cp` from the bucket | Cloudflare R2 Reader |
| Upload, add a folder or delete | Upload, Add Folder, Delete | `planton cloudflare r2 cp` to the bucket, `planton cloudflare r2 rm` | Cloudflare R2 Editor |

The Developer role in the environment previews, downloads, uploads and deletes too. So does the Organization Owner, except in a protected environment (below). Infrastructure Admins, Auditors and Release Approvers can look, but can't preview or download an object. The bucket's own settings change only through its component. The roles are in the [roles table](/docs/security/authentication-and-authorization#roles).

In a [protected environment](/docs/ci-cd/deployment-targets#approval-gates), a grant made on the whole organization lets people look and read, but not change. That includes the Organization Owner's grant. Only a grant made on that environment itself lets someone upload or delete there:

```bash
planton grant cloudflare-r2-editor --to team/storefront --env production
planton grant cloudflare-r2-reader --to team/support --env production
```

The roles are `cloudflare-r2-viewer`, `cloudflare-r2-reader` and `cloudflare-r2-editor` in `planton grant`.

**Access**, in the bucket's header, shows who can **Look**, **Read** and **Change** the bucket, grouped by where each grant was made. **Grant Access** opens a new grant with Cloudflare R2 Viewer chosen. When your role doesn't allow an act, the page says why under the header and offers **Request Access**. Access is in the console only. Planton Desktop has no Access view, and `planton cloudflare r2 access` answers a different question: who on the internet can reach the bucket.

## Coding Agents

A coding agent looks and reads wherever the person it acts for may, protected environments included. It reads an object's contents only by downloading it to a file with `planton cloudflare r2 cp`. It never uploads or deletes, whatever that person's role allows. To give an agent its own key, see [Give a Coding Agent Its Own Key](/docs/operations/kubernetes-operations#give-a-coding-agent-its-own-key).

Through Planton's MCP server it has eight tools, and they only look: `find_cloudflare_r2_buckets`, `get_cloudflare_r2_bucket`, `list_cloudflare_r2_objects`, `get_cloudflare_r2_object`, `get_cloudflare_r2_bucket_access`, `get_cloudflare_r2_bucket_settings`, `get_cloudflare_r2_bucket_metrics` and `list_cloudflare_r2_access_entries`. None returns an object's contents, a custom metadata value or a link.

## Who Did What: the Access Log

Every look, read, upload and delete made through Planton is a line, and so is every one Planton refused. Each line says who, the coding agent they acted through, the bucket, what was asked and how it ended:

- a download ends **Link Issued**, since Planton never sees whether a link was used;
- an upload ends **Done** once Planton has read the object back and its checksum matched, or **Not Confirmed** if it never was;
- a delete names the keys asked, how many R2 deleted, and each key it refused. Each batch of up to 1,000 keys is its own line.

No line holds anything an object contains. Planton writes the line before the act reaches Cloudflare, and an act whose line can't be written doesn't happen. What a Worker, `wrangler` or an S3-compatible tool does goes straight to Cloudflare and is not in the log.

The bucket's **Access Log** tab lists its own lines, and **Infrastructure → Access Log** lists the whole organization's, R2's among them. Organization Owners, Infrastructure Admins and Auditors read everyone's lines, anyone else their own.

Uploads, new folders and deletes R2 has done also appear in **Organization Activity** for Organization Owners, Infrastructure Admins and Auditors. Each entry opens its Access Log line. One action is one entry: deleting a folder of 40,000 objects reads "deleted 40,000 objects from logs/ in acme-builds for good", and twelve files uploaded together read as one upload.

```bash
planton cloudflare r2 access-log acme-builds --act delete --since 168h
planton cloudflare r2 access-log --person priya@acme.com
```

`--since` takes a duration such as `2h`, or a date. A duration has no days, so a week is `168h`.

## What Planton Needs in Cloudflare

Planton needs three permission groups on the Cloudflare connection's token. On the connection, the three come as one option, **R2 Operations**, under **Planton's Own Uses**:

| Permission group | What it lets Planton do |
|---|---|
| Workers R2 Storage Read | Read the bucket's settings, folders and objects, and an object's contents for a text preview when a person who may read asks |
| Workers R2 Storage Write | Upload, add folders and delete when a person who may change them asks, and get the temporary credential every download and upload link is signed with; without it, no such link can be issued |
| Account Analytics Read | Read **Metrics** and **Usage** |

Every token that deploys an R2 bucket already holds Workers R2 Storage Read and Write. When Cloudflare refuses, the part of the page that needs the missing group names it, and the rest of the page still works. Add the group to the token in Cloudflare, then press **Verify** on the connection ([what Verify tells you](/docs/connections/cloud-providers#what-verify-tells-you)).

You create no separate R2 access keys: Planton works from the connection's API token. Each link is signed with a temporary credential Cloudflare issues for that one act, limited to its objects, for five minutes, and the CLI never prints a link. Planton reads only the buckets it deployed. Before every answer, it checks the bucket is still the one its component made. If the bucket was deleted outside Planton, or deleted and made again under the same name, Planton says so. It then reads nothing from the bucket and writes nothing to it. When Cloudflare is limiting the account's API calls (1,200 every 5 minutes), Planton says so, and **Refresh** waits until the limit lifts, within a few minutes.

## The CLI

| Command | What it does |
|---|---|
| `planton cloudflare r2 ls` | Lists a bucket's folders and objects, or the R2 buckets Planton deploys that you can see |
| `planton cloudflare r2 stat` | Shows one object's details |
| `planton cloudflare r2 cp` | Copies files between your machine and a bucket |
| `planton cloudflare r2 rm` | Deletes objects |
| `planton cloudflare r2 access` | Shows who on the internet can reach the bucket (not who holds a role; that is the console's **Access**) |
| `planton cloudflare r2 settings` | Shows how the bucket is configured, beside Planton's record |
| `planton cloudflare r2 metrics` | Shows the bucket's storage, operations and errors |
| `planton cloudflare r2 access-log` | Lists who looked at, read, uploaded to, added folders to or deleted from your R2 buckets through Planton |

`-o json` prints the full answer as JSON.
