---
title: Reading Amazon SES Through Planton
description: Amazon SES Planton deployed (AwsSesEmailIdentity, AwsSesConfigurationSet and AwsSesAccountSettings components), read without an AWS login. Covers the account's standing in its region (sandbox or production, Account health, the last 24 hours' sends against the daily quota, the send rate, a production access review), the identities Planton deployed and whether each can send, one identity's verification, DKIM and MAIL FROM in SES's words, every DNS record it needs and where each stands (In Planton, Published, Missing, Different value, Couldn't confirm), the configuration sets and where their events go, CloudWatch's sending and reputation, the Access Log, the MCP tools, who may look, and what a refusal means. Read when someone asks whether their domain can send yet, why SES says pending or failed, which DNS records are missing, whether the account is out of the sandbox, how much of the quota is used, why the bounce or complaint rate is high, or where a configuration set's events go.
---

# Reading Amazon SES Through Planton

A person asks whether their domain can send yet, which DNS records SES still needs, whether the account is out of the sandbox, or why the bounce rate climbed. Planton answers without an AWS login: through `planton ses` on the CLI arm, through the platform's SES tools on the platform-tools arm. Each read is judged in the environment of the component it was opened from and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only rules every read here obeys.

## Name any SES component once

SES keeps one account per region, so any SES component opens the same view: an AwsSesEmailIdentity, an AwsSesConfigurationSet or an AwsSesAccountSettings.

- `-r AwsSesEmailIdentity/<slug> --env <env>`.
- The whole `-r <org>/<env>/AwsSesEmailIdentity/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. The account and region come from the component's last deploy, never from a guess. On the platform-tools arm, `find_ses_identities` lists the identities you may see; `get_ses_account` takes `org`, `env`, `kind` and `slug`, and `part` (account, identities, configuration_sets, or metrics with `range` 1d, 7d, 14d or 30d); and `get_ses_identity` reads one identity with its DNS records.

A component not deployed yet or torn down is said so, and AWS isn't asked. An identity deleted in AWS outside Planton, or one whose Planton tag names another component, is said so too: only what the component deployed is shown. A connection that reaches a different AWS account than the component's is named, and nothing is read through it.

## The account's standing

```bash
planton ses account -r AwsSesEmailIdentity/example-com --env prod
```

- **Sandbox or production.** In the sandbox SES delivers only to verified addresses and the SES mailbox simulator, whatever the identity's state. A production access request in review is said with its case.
- **Account health** in the console's words (Healthy, Under review, Sending paused). Sending paused means no identity in the account can send.
- **The quota:** sends in the last 24 hours against the daily quota ("21 of 200 sent"), and the send rate per second. Every identity in the region shares both.
- What the account suppresses (bounces, complaints, or nothing) is the account default a configuration set may override.

## Identities: can it send?

```bash
planton ses identities -r AwsSesEmailIdentity/example-com --env prod
planton ses identity -r AwsSesEmailIdentity/example-com --env prod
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
planton ses configuration-sets -r AwsSesConfigurationSet/ses-default --env prod
```

Each configuration set Planton deployed, with its tracking, what it suppresses (the account default, its own reasons, or nothing), how long SES keeps trying to deliver, and each event destination: where its events go (CloudWatch, an SNS topic, an EventBridge bus, Firehose) and which events. A destination names the Planton component behind it when there is one.

## Sending and reputation

```bash
planton ses metrics -r AwsSesEmailIdentity/example-com --env prod --range 7d
```

`--range 1d|7d|14d|30d` (1d by default). Sends, deliveries, bounces and complaints from CloudWatch, and the account's historic bounce and complaint rates against AWS's marks: AWS reviews an account above 5% bounces or 0.1% complaints, and pauses sending above 10% or 0.5%. A rate past the warning mark is said so. No data yet means nothing was sent in the range.

## Who may look

Looking at SES (the standing, the identities and their records, the configuration sets, the charts) is one permission, held in the component's environment, and a protected environment doesn't stop it: SES Viewer, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver all look. A key made for a coding agent looks wherever its holder may. Granting the role is the person's (an Access Admin or an Organization Owner); give them the command, which shows the role's rules and asks before it saves:

```bash
planton grant ses-viewer --to priya@acme.com --env prod
```

Without `--env` the grant covers the whole organization.

## Who looked: the Access Log

```bash
planton ses access-log -r AwsSesEmailIdentity/example-com --env prod --since 168h
```

Every look is a line in the organization's Access Log before AWS is asked, with who (and whether a coding agent acted), the AWS account and region, the connection, and how it ended; a read whose line can't be written doesn't happen. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own.

## When AWS refuses

"AWS refused … ses:GetAccount" (or `ses:GetEmailIdentity`, `ses:GetConfigurationSet`, `ses:GetConfigurationSetEventDestinations`, `ses:ListTagsForResource`, `cloudwatch:GetMetricData`) means the connection's grant lacks Amazon SES Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. SES throttling reads is said in SES's words; its limits are the account's, shared with the person's own console, so ask again shortly.
