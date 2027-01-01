---
title: "Amazon SES"
description: "See your SES account's standing and whether each identity can send, find out why someone didn't get an email, clear the suppression list, and send a test email"
icon: aws
order: 23
tags:
  - Cloud Ops
  - AWS
  - SES
  - Access Log
---

# Amazon SES

Your team works with the Amazon SES identities Planton deployed from Planton instead of the AWS console. Nobody needs an AWS sign-in. Each person and each coding agent sees and does only what their role allows, and every read and act is written down before it reaches SES. The console, Planton Desktop and the `planton aws ses` commands show the same things; who has access is managed in the web console.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> S[SES in your AWS account]
```

## Open SES

SES keeps one account per region, shared by every identity there, so any SES component opens it: an email identity, a configuration set or the account settings, each with **Open in Amazon SES**. The account's standing heads every tab: **Sending** (in the sandbox or in production), **Account Health**, **Sent, Last 24 Hours** against the daily quota, and **Maximum Send Rate**. The tabs follow the SES console: **Account Dashboard**, **Identities**, **Configuration Sets**, **Suppression List** and **Access Log**.

```bash
planton aws ses account -r AwsSesEmailIdentity/example-com --env prod
```

The account view also names the component that sets the account's suppression reasons ("Set by …").

## Can It Send?

An identity's page answers whether SES lets mail go out from it now, then its verification, DKIM and custom MAIL FROM in SES's words. Every DNS record it needs is listed twice over: **In DNS** says what public DNS answers (Published, Missing, Different value, Not in DNS yet, or Couldn't confirm), and **In Planton** names the component that holds the record. For a missing record no component holds, **Add as DNS Component** opens Route 53's DNS record wizard with the record filled in. When Planton deploys the Route 53 zone for the identity's domain, **Publish from This Identity** opens the identity's component: set the zone there, and the identity writes its own DKIM and MAIL FROM records.

```bash
planton aws ses identity -r AwsSesEmailIdentity/example-com --env prod
```

## Why Didn't They Get My Email?

**Check a Recipient**, on the **Account Dashboard** under "Someone Didn't Get Your Email?", answers in the order AWS's own troubleshooting asks. Can this account reach the address? In the sandbox, only addresses and domains an identity verifies receive mail, and Planton counts only the identities it deployed: an address verified outside Planton reads "Only if it's verified outside Planton". Is the address on the suppression list, why, and since when? Where do this account's events about it go?

```bash
planton aws ses check-recipient dana@example.com -r AwsSesEmailIdentity/example-com --env prod
```

## The Suppression List

SES won't send to an address on the account's suppression list from any identity in that region. The tab opens on its **Account-Level Settings**: whether the list is on, the reasons SES suppresses for, the component that sets them ("Set by", a link to that component, wherever the view was opened from), and which environments share the list. **Look Up an Address** finds one by its exact spelling; **Browse the List** reads a page at a time, by reason and date. **Remove…** takes an address off the list, once its cause is fixed. If it bounces or complains again, SES adds it back. Removing an address SES holds no entry for isn't a failure: Planton says nothing was removed. Nothing is ever added to the list here.

```bash
planton aws ses suppression-list -r AwsSesEmailIdentity/example-com --env prod --address dana@example.com
planton aws ses suppression-list remove dana@example.com -r AwsSesEmailIdentity/example-com --env prod --reason "Mailbox fixed"
```

The list is shared by every environment that sends from the account, so reading it and removing an address need a grant in each environment holding an SES component on that account and region. A grant on staging alone can't clear an address production's mail needs.

## Send a Test Email

**Send Test Email** on an identity sends one message, either to a mailbox simulator scenario or to an email address identity Planton deployed and SES verified in that account and region. The scenarios are **Successful delivery**, **Bounce**, **Complaint**, **Automatic response** and **Recipient address on suppression list** (in the CLI: `success`, `bounce`, `complaint`, `ooto`, `suppression-list`). The simulator counts against no quota and no reputation, and fires its scenario's event to your configuration set, so it is the quickest check that a bounce webhook still works. Planton writes the message: it comes from the identity's own address, or planton-test at its domain, its subject starts with "[Planton test]", and its body names who sent it.

```bash
planton aws ses send-test-email -r AwsSesEmailIdentity/example-com --env staging --to bounce --subject "Bounce webhook after deploy"
```

## Who May Do What

| | Look | Read Suppressed Addresses | Remove | Send Test Email |
|---|---|---|---|---|
| AWS SES Viewer | ✓ | | | |
| AWS SES Reader | ✓ | ✓ | | |
| AWS SES Operator | ✓ | ✓ | ✓ | ✓ |
| Developer | ✓ | ✓ | ✓ | ✓ |

Each role is granted on an environment or on the whole organization, from **Access** in the view's header in the web console, which shows who can do each act and where each grant was made. In a protected environment, a grant made on the whole organization still looks and reads, but removing and sending need a grant on that environment, and Planton asks why. A coding agent looks wherever its person may, checks a recipient, reads the list and sends to the mailbox simulator only where nothing sharing the account is protected, and never removes an address.

## Who Did What: the Access Log

Every look, read and act is a line in the organization's Access Log before SES is asked: who, whether a coding agent acted, the account and region, and how it ended. A read names the address or filter asked, never what came back. A removal names the address and why SES had suppressed it, or that SES held nothing for it; a send names from, to and the configuration set, and SES's id for the message, never the body. Where a protected environment asked why, the line keeps the person's reason. Removals that took an address off the list, and test emails SES accepted, also appear in Organization Activity.

```bash
planton aws ses access-log -r AwsSesEmailIdentity/example-com --env prod --since 168h
```

## What Planton Needs in AWS

The AWS connection's **Amazon SES Operations** use: reading the account, the identities and configuration sets Planton deployed, the account's sending metrics and the suppression list; removing an address from the list; and sending a test email from an identity Planton deployed. AWS can't limit a test email's recipients through IAM, so Planton does: test emails go only to the mailbox simulator and to email address identities Planton deployed and SES verified in that account.
