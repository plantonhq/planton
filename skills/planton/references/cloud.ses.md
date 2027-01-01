---
title: Amazon SES Through Planton
description: Amazon SES Planton deployed (AwsSesEmailIdentity, AwsSesConfigurationSet and AwsSesAccountSettings components), read and acted on without an AWS login. Covers the account's standing in its region (sandbox or production, Account health, the last 24 hours' sends against the daily quota, the send rate, a production access review), the identities Planton deployed and whether each can send, one identity's verification, DKIM and MAIL FROM in SES's words, every DNS record it needs and where each stands (In Planton, Published, Missing, Different value, Couldn't confirm), the configuration sets and where their events go, CloudWatch's sending and reputation, why a recipient didn't get mail (Check a Recipient and the suppression list), removing an address from the suppression list, sending a test email, the Access Log, the MCP tools, who may do what, what a coding agent may do, and what a refusal means. Read when someone asks why a user didn't get an email, whether an address is suppressed, to take an address off the suppression list, to send a test email, whether their domain can send yet, why SES says pending or failed, which DNS records are missing, whether the account is out of the sandbox, how much of the quota is used, why the bounce or complaint rate is high, or where a configuration set's events go.
---

# Amazon SES Through Planton

A person asks why a user never got their password reset, whether their domain can send yet, which DNS records SES still needs, whether the account is out of the sandbox, or why the bounce rate climbed. Planton answers without an AWS login: through `planton aws ses` on the CLI arm, through the platform's SES tools on the platform-tools arm. Each read is judged in the environment of the component it was opened from and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name any SES component once

SES keeps one account per region, so any SES component opens the same view: an AwsSesEmailIdentity, an AwsSesConfigurationSet or an AwsSesAccountSettings.

- `-r AwsSesEmailIdentity/<slug> --env <env>`.
- The whole `-r <org>/<env>/AwsSesEmailIdentity/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. The account and region come from the component's last deploy, never from a guess. On the platform-tools arm, `find_aws_ses_identities` lists the identities you may see; `get_aws_ses_account` takes `org`, `env`, `kind` and `slug`, and `part` (account, identities, configuration_sets, or metrics with `range` 1d, 7d, 14d or 30d); and `get_aws_ses_identity` reads one identity with its DNS records.

A component not deployed yet or torn down is said so, and AWS isn't asked. An identity deleted in AWS outside Planton, or one whose Planton tag names another component, is said so too: only what the component deployed is shown. A connection that reaches a different AWS account than the component's is named, and nothing is read through it.

## The account's standing

```bash
planton aws ses account -r AwsSesEmailIdentity/example-com --env prod
```

- **Sandbox or production.** In the sandbox SES delivers only to verified addresses and the SES mailbox simulator, whatever the identity's state. A production access request in review is said with its case.
- **Account health** in the console's words (Healthy, Under review, Sending paused). Sending paused means no identity in the account can send.
- **The quota:** sends in the last 24 hours against the daily quota ("21 of 200 sent"), and the send rate per second. Every identity in the region shares both.
- What the account suppresses (bounces, complaints, or nothing) is the account default a configuration set may override.

## Identities: can it send?

```bash
planton aws ses identities -r AwsSesEmailIdentity/example-com --env prod
planton aws ses identity -r AwsSesEmailIdentity/example-com --env prod
```

- The list shows each identity Planton deployed in the account whose component you may see, with whether SES lets mail be sent from it now. Identities Planton didn't deploy are never read.
- **Can it send** is SES's live answer, not the deploy-time `verification_status` in the component's outputs, which is a snapshot from the last deploy.
- One identity's page says its verification (Pending, Success, Failed, Temporary failure) with SES's error in plain words and when SES last checked, how its mail is DKIM-signed, its MAIL FROM domain and what SES does if that domain's MX goes missing, and its default configuration set.

## The DNS records an identity needs

Each domain identity needs Easy DKIM's three CNAMEs, MAIL FROM's MX and SPF when MAIL FROM is set, and the DMARC record the SES console proposes. Each record has one state:

- **In Planton:** a Planton DNS record component declares it, named beside it. It may not be deployed yet; deploy that component.
- **Published:** public DNS answers with the value SES needs. A record you may not see in Planton reads Published too, never "not in Planton": don't create a duplicate.
- **Missing:** public DNS has no such record. The answer says when a record published now will be seen, since resolvers remember "no such name" for a while. Planton asks the zone's own name servers first, so a record just published is never stuck on Missing.
- **Different value:** DNS answers with something else, shown beside what SES needs.
- **Couldn't confirm:** the public resolvers disagreed or didn't answer. Ask again shortly.

To publish the records, the simplest path is the identity itself: set `route53_hosted_zone_id` on the AwsSesEmailIdentity (a reference to the domain's AwsRoute53Zone) and deploy, and the module writes the DKIM CNAMEs, plus the MAIL FROM MX and SPF, into that zone. For a zone elsewhere (Cloudflare, another DNS host), each record is also in the identity's outputs (`dns_records`) for a DNS record component or the host's own console. Changing either is a change to the person's chart; propose it, never apply it uninvited.

## Configuration sets

```bash
planton aws ses configuration-sets -r AwsSesConfigurationSet/ses-default --env prod
```

Each configuration set Planton deployed, with its tracking, what it suppresses (the account default, its own reasons, or nothing), how long SES keeps trying to deliver, and each event destination: where its events go (CloudWatch, an SNS topic, an EventBridge bus, Firehose) and which events. A destination names the Planton component behind it when there is one.

## Sending and reputation

```bash
planton aws ses metrics -r AwsSesEmailIdentity/example-com --env prod --range 7d
```

`--range 1d|7d|14d|30d` (1d by default). Sends, deliveries, bounces and complaints from CloudWatch, and the account's historic bounce and complaint rates as the SES console draws them, against its Warning and Account at risk bands. AWS recommends staying below 2% bounces and 0.1% complaints; it publishes no rate at which it reviews or pauses an account, so never state one. Account health says whether AWS is reviewing the account or has paused it. No data yet means nothing was sent in the range. A message to the mailbox simulator counts against no quota and no reputation.

## Why didn't this person get my email?

The question people bring most. Check a Recipient answers it the way AWS's own troubleshooting asks, in order:

```bash
planton aws ses check-recipient dana@acme.com -r AwsSesEmailIdentity/example-com --env prod
```

1. **Can this account reach the address?** Out of the sandbox, any address. In the sandbox, only an address or domain an identity verifies; the answer names the Planton identity that does. "Not through any identity Planton deployed" means exactly that: an identity Planton didn't deploy may still verify it, and Planton never asks SES about those.
2. **Is it on the suppression list?** SES keeps one list per account and region. While an address is on it, SES sends it nothing from any identity there and counts the message as suppressed. The answer says why (a hard bounce or a complaint), since when, and the message that put it there.
3. **Where do this account's events about it go?** The configuration sets Planton deployed there, with their event destinations. SES keeps no history of a message itself, so a delivery, bounce or complaint is only where a destination sends it, and whether your app called SES at all is in your app's own logs. Leaving the sandbox is a production access request made in the AWS console; Planton never makes it.

On the platform-tools arm, `check_aws_ses_recipient` (`org`, `env`, `kind`, `slug`, `email_address`) gives the same answer for the one address named.

## The suppression list

```bash
planton aws ses suppression-list -r AwsSesEmailIdentity/example-com --env prod --address dana@acme.com
planton aws ses suppression-list -r AwsSesEmailIdentity/example-com --env prod --suppressed-for bounce --since 168h
```

`--address` looks one address up by its exact spelling (SES has no search). Without it, one page of the list, newest first, narrowed by `--suppressed-for bounce|complaint` and `--since`/`--until`; the next page is printed as a command. The list holds people's addresses: read it for the question in front of you, never to collect it. Which reasons the account suppresses for is set by an `AwsSesAccountSettings` component; `planton aws ses account` names it under Suppression ("Set by …") when the person may see it, and that component is where the reasons change.

**Removing an address** is the person's act, never an agent's:

```bash
planton aws ses suppression-list remove dana@acme.com -r AwsSesEmailIdentity/example-com --env prod --reason "Mailbox fixed"
```

SES then sends to it again from every identity in the account and region; if it bounces or complains again, SES adds it back. Remove only once the cause is fixed (the person fixed their mailbox, a typo was corrected). Hand the person the command; it asks before it acts. Nothing in Planton adds an address to the list.

## Sending a test email

```bash
planton aws ses send-test-email -r AwsSesEmailIdentity/example-com --env staging --to bounce --subject "Bounce webhook after deploy"
```

`--to` is a mailbox simulator scenario (`success`, `bounce`, `complaint`, `ooto`, `suppression-list`) or an email address identity Planton deployed and SES verified in the same account and region; Planton sends to nothing else. The simulator counts against no quota and no reputation, never puts an address on the suppression list, and fires every event a configuration set records, so it is the right first test of a webhook: an SNS topic or EventBridge bus the set sends to, whose own receiver then confirms the bounce arrived. `--reason` says why where the identity's or the set's environment is protected. `--configuration-set` sends through one; left out, the identity's default applies. Planton writes the message: it comes from the identity's own address or planton-test at its domain, its subject starts with "[Planton test] ", and its body names who sent it and their Access Log line. SES bills every message.

## Who may do what

Four acts, each its own permission, held by environment:

| Act | Who, by default | In a protected environment |
|---|---|---|
| Look (standing, identities, records, sets, metrics) | AWS SES Viewer, AWS SES Reader, AWS SES Operator, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver | As anywhere |
| Read the suppression list (an address, a page, Check a Recipient) | AWS SES Reader, AWS SES Operator, Developer, Organization Owner | An organization-wide grant still reaches it |
| Remove an address from the suppression list | AWS SES Operator, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |
| Send a test email | AWS SES Operator, Developer, Organization Owner | Only a grant made on that environment, and it asks why (`--reason`) |

The suppression list is shared by every environment that sends from the account, so reading and removing are asked in each environment holding an SES component on that account and region: a grant on staging alone can't read or clear a list production shares, and the refusal names the environment that withheld it. A send is asked in the identity's environment and the configuration set's.

**A coding agent** looks wherever its person may; checks a recipient (`check-recipient`, or `check_aws_ses_recipient` for one named address), reads the list (through the CLI, never paged through beyond the question) and sends a test email to the mailbox simulator only where nothing sharing the account is protected; and never removes an address or sends to a real inbox. The platform enforces this, not the agent's restraint: an act it may not make is refused in the agent rule's own words, naming the environment. Whether an environment is protected is shown on the SES view's Access page. Which other environment shares the account and holds an act back is named in a person's refusal; an agent's refusal says only that one is protected, so ask the person or read the Access page. Tell the person before trying when you expect a refusal.

Granting a role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant aws-ses-reader --to priya@acme.com --env prod
planton grant aws-ses-operator --to leo@acme.com --env staging
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton aws ses access-log -r AwsSesEmailIdentity/example-com --env prod --since 168h
```

Every look, read and act is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the AWS account and region, the connection, and how it ended; one whose line can't be written doesn't happen. A read names the address or filter asked, never what came back; a removal names the address and SES's reason, or that SES held nothing for it; a send names from, to and the set, never its body. Removals that took an address off and sends are also cards in Organization Activity. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … ses:GetAccount" (or `ses:GetEmailIdentity`, `ses:GetConfigurationSet`, `ses:GetConfigurationSetEventDestinations`, `ses:GetSuppressedDestination`, `ses:ListSuppressedDestinations`, `ses:DeleteSuppressedDestination`, `ses:SendEmail`, `cloudwatch:GetMetricData`) means the connection's grant lacks Amazon SES Operations (a grant made before SES's acts may lack the newer ones): an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. SES throttling reads is said in SES's words; its limits are the account's, shared with the person's own console, so ask again shortly.

Removing an address SES holds no entry for isn't a failure: Planton says the address isn't on the list and nothing was removed, and the command exits 0. SES refusing an act is said in SES's own words: a sandboxed account refusing an unverified recipient, an account whose sending is paused. A recipient Planton won't send to (not the simulator, and not an email address identity Planton verified) is refused before SES is asked; nothing is sent.
