---
title: "Amazon S3 Buckets"
description: "Work with the S3 buckets Planton deployed: browse, preview, download, upload and delete objects, see who can reach a bucket and how it is configured, its size over time, and a record of every act"
icon: aws
order: 22
tags:
  - Cloud Ops
  - AWS
  - S3
  - Access Log
---

# Amazon S3 Buckets

Your team works with the S3 buckets Planton deployed from Planton instead of the AWS console. Nobody needs an AWS sign-in. Each person and each coding agent sees and does only what their role allows in the bucket's environment, and every act is written down before it reaches S3. The console, Planton Desktop and the `planton aws s3` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> S[Your bucket in S3]
```

## Open a Bucket

A bucket opens from its component's page with **Open in Amazon S3**, and from the runs that applied it. Its page leads with the bucket's real name, its region, its account, and the component that deploys it. Its tabs follow the S3 console's order: **Objects**, **Properties**, **Permissions**, **Metrics**, **Management** and **Access Log**.

From the terminal, name a bucket by its S3 URI, as `aws s3` does:

```bash
planton aws s3 ls
planton aws s3 ls s3://acme-reports-dev/q4/ --human-readable --summarize
```

## Objects

Folders and objects list as the S3 console lists them: name, type, last modified, size and storage class, a thousand at a time. **Find objects by prefix** narrows the open folder. **Show versions** appears when the bucket's versioning was ever on. **Calculate Folder Size** counts the open folder's current objects.

An object's page shows its overview (key, S3 URI, ARN, ETag, size, storage class, encryption, content type, and the names of its metadata and tags) and a **Preview** of text, JSON, CSV, logs and gzipped files, shown as text.

| You want to | Console | CLI | Role in the bucket's environment |
|---|---|---|---|
| Look at folders, objects and settings | The bucket's page | `planton aws s3 ls`, `head-object`, `access`, `settings`, `metrics` | AWS S3 Viewer |
| Preview or download an object | Preview, Download | `planton aws s3 cp s3://… ./file` | AWS S3 Reader |
| Upload, make a folder, delete | Upload, Create Folder, Actions › Delete | `planton aws s3 cp ./file s3://…`, `planton aws s3 rm s3://…` | AWS S3 Editor |

Files travel straight between your machine and S3 on links that last five minutes and work for one object; they never pass through Planton. A download saves the object's bytes exactly as S3 stores them. Uploading from the browser needs the bucket's CORS rules to name Planton's console; **Upload** shows the rule and opens where the bucket is declared. Planton Desktop and the CLI upload without it.

**Delete** on a folder deletes everything in it, one folder at a time: Planton lists every current object under it first (up to 100,000; past that, use `planton aws s3 rm --recursive`), says what S3 does with them by the bucket's versioning, and asks you to type the folder's name only when nothing S3 keeps could bring them back.

Coding agents look and download; they never upload or delete.

## Who May Do What

**Access**, in the bucket's header, shows who can **Look**, **Read** and **Change** the bucket in its environment, and where each grant was made. In a protected environment, Change is held back from grants made on the whole organization. **Grant Access** starts a grant here, on AWS S3 Viewer.

## Who Can Reach It

**Permissions** opens on S3's own answer to "can anyone on the internet reach this bucket?": *Bucket and objects not public*, *Objects can be public*, *Public*, or *Only authorized users of this account*. Below it:

- **Block Public Access**, the bucket's four settings beside the account's;
- **Bucket Policy**, each statement as a sentence of what AWS enforces, with its JSON one click away;
- **Object Ownership**, the ACL when ACLs act, **CORS**, static website hosting, and replication to other accounts;
- **IAM Access Analyzer**'s active findings for the bucket, when an analyzer runs in its account and region.

Every setting says how it compares with what Planton applied: *As in Planton's Record*, *Differs From Planton's Record*, or *Not Set by Planton* for a setting the component leaves to AWS. When the component's drift check found changes made outside Planton, the tab opens on them, with **View Changes** and **Edit in Template**. Changes always go through the component.

```bash
planton aws s3 access s3://acme-reports-dev
planton aws s3 settings s3://acme-reports-dev
```

## Size Over Time

**Metrics** charts **Total bucket size**, by storage class, and **Total number of objects**, from the daily figures S3 publishes free to CloudWatch, over up to 15 months. The figures are a day old and count every version and unfinished upload. **Largest Prefixes** counts the current objects in each top-level folder, up to 100,000 objects. Request metrics appear when the component turns them on.

```bash
planton aws s3 metrics s3://acme-reports-dev --range 3m
```

## Who Did What: the Access Log

Every look, read, upload and delete made through Planton is a line, written before S3 is asked: who, the coding agent they acted through, what, where and how it ended. A download ends *Link Issued*; an upload ends *Done* once Planton has read the object back. The bucket's **Access Log** tab lists its own lines; Owners, Infrastructure Admins and Auditors read everyone's, anyone else their own. Writes made outside Planton are in AWS CloudTrail.

Uploads, new folders and deletes S3 has done also appear in **Organization Activity** for the people who read every line, each opening its line. One action is one entry: deleting a folder of 40,000 objects reads "deleted 40,000 objects from logs/", and twelve files uploaded together read as one upload.

```bash
planton aws s3 access-log s3://acme-reports-dev --act delete --since 168h
```

## What Planton Needs in AWS

The bucket's AWS connection holds **Amazon S3 Operations**: it reads the buckets Planton deployed, their objects, who can reach them, their settings and their size, and uploads and deletes objects when a person with the right permission asks. Planton reads only the buckets it deployed, and checks the bucket's owner and Planton's tag on every call.
