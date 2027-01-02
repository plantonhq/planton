---
title: Working in an Azure Storage Account Through Planton
description: An Azure storage account Planton deployed (an AzureStorageAccount, and an AzureStorageContainer when a container has its own component), read and worked in without an Azure login or the account's keys. Covers browsing containers, folders and blobs with their versions and snapshots, reading a blob's contents by downloading it, the person's acts (upload, delete, undelete), who can reach the account, its capacity and transactions, the Access Log, and who may do what.
---

# Working in an Azure Storage Account Through Planton

A person asks whether a file landed in their storage account, wants to read one, asks whether anyone outside can read the account, how big it is getting, or who touched a blob. Planton answers without an Azure login and without the account's keys: through `planton azure blob` on the CLI arm, through the platform's Blob Storage tools on the platform-tools arm, and in the console with **Open in Blob Storage** on the component's page. Planton reads with the connection's Microsoft Entra ID sign-in and never uses the account's keys.

## Name the account, container or blob once

Name it by its URL, as AzCopy and Storage Explorer write it: `https://<account>.blob.core.windows.net/<container>/<folder>/<blob>`. Planton finds the AzureStorageAccount component that deploys the account. Or name the component with `-r`: `-r AzureStorageAccount/<slug> --env <env>`, after which the first part of a path names the container, or `-r AzureStorageContainer/<slug> --env <env>`, which names its own container.

Only storage accounts Planton deployed open. One deleted or made again outside Planton under the same name is said so, and Planton reads nothing of it.

## Look

```bash
planton azure blob account list
planton azure blob container list https://acmequotesdev.blob.core.windows.net/
planton azure blob list https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/
planton azure blob show https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.pdf
```

- `list` prints one folder level, folders first with a trailing `/`, in the Azure portal's columns (Modified, Access tier, Archive status, Blob type, Size, Lease state). `--recursive` walks every name; `--include deleted` adds what soft delete or versioning keeps. The next page's token is printed in the output.
- `show` reads a blob's Overview (type, size, times, access tier, archive status, lease, ETag, Content-MD5, the names of its metadata, never their values) with its versions and snapshots.
- On the platform-tools arm: `find_azure_storage_accounts`, `get_azure_storage_account`, `list_azure_blob_containers`, `list_azure_blobs` and `get_azure_blob`. All are looks: none returns a blob's contents or a link.

## Read a blob's contents: download it

There is one way to read what a blob holds: download it into the workspace and read the file.

```bash
planton azure blob download https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.csv ./quote.csv
```

The bytes go straight between the machine and Azure on a link Planton signs for five minutes; no link is ever printed. The file lands at mode 0600 and never replaces a local file unless `--force`. No tool answers a blob's contents; on the platform-tools arm, say so and give the person the `planton azure blob download` command.

## The person's acts: upload, delete, undelete

```bash
planton azure blob upload ./quote.pdf https://acmequotesdev.blob.core.windows.net/quote-documents/2026/12/Q-1001/quote.pdf
planton azure blob delete https://acmequotesdev.blob.core.windows.net/quote-documents/drafts/old-quote.pdf
planton azure blob undelete https://acmequotesdev.blob.core.windows.net/quote-documents/drafts/old-quote.pdf
```

These change what a container holds, and Planton refuses them to a coding agent. Never run them, and never route around the refusal with `az storage blob` or AzCopy: give the person the exact command. It asks them first, saying what the account's soft delete and versioning keep of what they replace or delete. An upload never replaces a blob unless `--overwrite`; `delete --recursive` takes a folder.

## Who can reach the account

```bash
planton azure blob access https://acmequotesdev.blob.core.windows.net/
```

`planton azure blob access` (or `get_azure_storage_account_access`) answers as the portal's Security + networking does. Azure's verdict comes first ("Not anonymously readable", "Anonymous access allowed", "Anonymously readable", or "Could not check" when a part couldn't be read) with its one sentence. Then each way in, widest first:

- anonymous read: Allow Blob anonymous access, the containers open to anyone, and the static website, which serves `$web` to anyone whatever the account says;
- the network: Public network access, its IP rules, subnets, exceptions and private endpoints;
- keys and SAS: Allow storage account key access, the SAS expiration policy;
- the roles with data access: who, the role and where it is assigned, inherited or not. While key access is allowed, the roles that can list the account's keys count too, since a key reads everything. A person or group granted outside Planton shows by kind and object id;
- transport and data protection, and the lifecycle rules, each as a sentence.

Each setting says how it compares with Planton's record ("As in Planton's Record", "Differs From Planton's Record", "Not Set by Planton"). Whether the account changed outside Planton is the component's own drift check, which the answer carries. A change always goes through the component, never the account. A container's access is its account's: ask the account.

## Capacity and transactions

```bash
planton azure blob capacity https://acmequotesdev.blob.core.windows.net/ --range 30d
```

`planton azure blob capacity` (`--range 24h|7d|30d|93d`, or `get_azure_storage_account_capacity`) reads Azure Monitor's own metrics, live and never stored: Used Capacity (the whole account), Blob Capacity, Blob Count, Container Count and Transactions per period. How big the account is now comes from Azure's newest hourly reading whatever the range (the CLI's rows marked "now", MCP's `capacity.now`), never a line's last point: a 30d or 93d line is 6-hourly or daily, so its last point can be hours older. Azure recomputes capacity a few times a day, so the answer says how old that reading is; a new account Azure hasn't measured says "No capacity yet", which is not 0, and a figure Azure gave no reading for is left out, never 0.

## Who did what

`planton azure blob access-log` (`--act look|read|change|delete|restore`, `--person`, `--since`, `--until`, `--page-size`), or `list_azure_blob_access_entries`, lists Blob Storage's lines of the organization's Access Log, newest first: every look, read, upload, delete and undelete done through Planton, and every one it refused, with who did it and the agent that acted with them. Organization Owners, Infrastructure Admins and Auditors read every line, anyone else their own.

## Who may do what

- **Look:** Azure Blob Storage Viewer, a Developer, Infrastructure Admin, Auditor or Release Approver seat in the environment of every component that claims what is read (the account's, and a container's own AzureStorageContainer component's when it has one). A coding agent looks wherever its person may.
- **Read contents:** Azure Blob Storage Reader, Azure Blob Storage Editor or a Developer seat. A coding agent downloads wherever its person may read.
- **Upload, delete, undelete:** Azure Blob Storage Editor or a Developer seat. Never a coding agent.

"Azure refused … Microsoft.Storage/…" means the connection's grant lacks Blob Storage Operations, or lacks a read this answer needs: update the grant. No Planton role fixes it. An account whose network rules refuse Planton's runner is said to be unreachable, never missing a permission.
