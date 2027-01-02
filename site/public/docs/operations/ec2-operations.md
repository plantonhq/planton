---
title: "EC2 Operations"
description: "Work with the EC2 instances and Auto Scaling groups Planton deployed: health, the system log, a Session Manager shell, power, capacity and the Access Log"
icon: aws
order: 24
tags:
  - Cloud Ops
  - AWS
  - EC2
  - Auto Scaling
  - Access Log
---

# EC2 Operations

Your team works with the EC2 instances and Auto Scaling groups Planton deployed from Planton, instead of the AWS console. Nobody needs an AWS login. Each person and each coding agent sees and does only what their role allows in their environments, and every act is written down before AWS is asked. The `planton aws ec2` commands read and act as the console does. The two changes that go through the component, **Change Instance Type** and **Edit Capacity**, are in the console.

```mermaid
flowchart LR
  P[You or your coding agent] -->|asks| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R -->|calls| A[Amazon EC2, Auto Scaling, CloudWatch, Systems Manager]
```

## Open an Instance or a Group

**Open in Amazon EC2**, in the **More** menu of the infra component that deploys the instance (an `AwsEc2Instance`) or the group (an `AwsAutoScalingGroup`), opens its page in Planton. If your role doesn't allow it, the item still shows, locked, with the reason. An instance's page lands on **Details**, as the EC2 console does. A group's page lands on **Instances**, and each of its instances opens on a page of its own. The page's own **More** also has **Open in the AWS Console ↗**.

Planton reads through the same AWS connection the component deploys with. That connection's grant must hold **EC2 Operations**, the set of AWS permissions listed in [What Planton Can Do in Your AWS Account](#what-planton-can-do-in-your-aws-account).

In the terminal, a slug names an instance's component. `-r` with the group's kind, as in `-r AwsAutoScalingGroup/ledger-workers`, names a group on every command. (On `instances` and `activity`, which read only groups, a slug alone names the group.)

```bash
planton aws ec2 status ledger-sync --env staging
planton aws ec2 status -r AwsAutoScalingGroup/ledger-workers --env staging
```

<!-- SCREENSHOT: An EC2 instance's Status and Alarms
  Page: /{org}/aws/ec2/instance/{env}/{slug}?view=status-and-alarms
  Action: Open a running instance whose three status checks pass, on its Status and Alarms tab
  Focus: Running and "3/3 checks passed" in the header, the Status Checks table with whose side each check covers, and Planton's Record beside it
  Alt: An EC2 instance in Planton: Running, 3/3 checks passed, each status check with whose side it covers, the CloudWatch alarms that watch it, and what Planton recorded at its last deploy
-->

## Is It Healthy?

The header shows the answer on every tab: the instance's state in EC2's words (Running, Stopped, Pending), how many of its three status checks passed ("3/3 checks passed"), any CloudWatch alarm in the ALARM state, and what AWS scheduled. **Status and Alarms** says whose problem it is:

- **Status Checks** — System Status (the host's hardware, network and power) and EBS Status (the volumes attached to it) are AWS's side. Instance Status (the operating system and its network) is your side. A failed check says whose side it is and gives AWS's remedy. On your side: reboot, then read the system log if it still fails. On AWS's side: wait for AWS, or stop and start the instance, which moves it to healthy hardware.
- **CloudWatch Alarms** — The metric alarms that watch the instance, with their condition and state. An alarm can fire while every check passes.
- **Scheduled Events** — What AWS scheduled for the instance, with a countdown to its window.
- **Planton's Record** — What Planton recorded at the last deploy, shown beside the live state, never in place of it.

When something needs you, it is said above every tab, with the remedy as a button: **Reboot** and **Read System Log** for a failed instance check; **Stop**, then **Start**, for AWS's side or before a retirement or scheduled stop; **Reboot** to take a scheduled reboot early.

**Details** holds the facts people copy, grouped as the EC2 console groups them: the instance, its networking, its security groups and their rules, its storage and its tags. A public IPv4 that isn't an Elastic IP changes on every stop and start, and the page says so.

**Monitoring** shows CloudWatch's CPU, network and EBS charts, and CPU credits on a burstable type. It covers anything from the last hour to the last week, with Planton's deploys marked on the charts. It doesn't chart memory or disk space: those need the CloudWatch agent on the instance, and the tab links AWS's page on what the agent adds.

```bash
planton aws ec2 status ledger-sync --env staging
planton aws ec2 describe ledger-sync --env staging
planton aws ec2 metrics ledger-sync --env staging --range 1d
```

`--range` takes `1h`, `3h`, `12h`, `1d`, `3d` or `1w`.

## Why It Won't Boot

When an instance fails its instance status check, what it printed while it booted usually says why. **System Log** shows what the instance printed to its serial console: the boot, the kernel and cloud-init. It is what the EC2 console's "Get system log" gives, with the time EC2 captured it. Under it is the screenshot: what a monitor plugged into the instance would show. AWS takes no screenshot of a Graviton or bare metal type, or of an instance that isn't running.

Reading either one is a separate act, **Read System Log**, because what a machine prints can hold data. Opening the **System Log** tab reads both, and **Refresh** reads again; nothing is read before you open the tab. Each read is a line in the Access Log: the log and the screenshot each get their own, and the same person's reads of one instance within ten minutes share a line.

```bash
planton aws ec2 system-log ledger-sync --env staging
planton aws ec2 screenshot ledger-sync --env staging --save ledger-sync.jpg
```

The CLI prints the log alone on stdout, so it pipes to `grep`. EC2 keeps the newest 64 KB. `--save` never overwrites an existing file unless you pass `--force`.

## A Shell

The header's **Connect** opens the **Connect** tab, where **Open Shell** opens a shell on the instance in the browser, through Session Manager. It needs no SSH key, no open port and no AWS login. It follows the account's own Session Manager preferences: its session logging, its idle timeout and its Run As user. Unless the account names another user, the shell runs as ssm-user, which has root rights. AWS calls made from the shell use the instance's role.

Before anything opens, the tab reads what Systems Manager knows and names the one thing in the way. It checks in this order:

```mermaid
flowchart TD
  S[Open Shell] --> A{Running?}
  A -->|no| A1[Isn't Running]
  A -->|yes| B{Agent checked in?}
  B -->|no, and no role| B1[No Role for Systems Manager]
  B -->|no, has a role| B2[The Agent Hasn't Checked In]
  B -->|yes| C{Linux?}
  C -->|no| C1[Planton's Shell Opens on Linux Instances]
  C -->|yes| D{Agent reachable?}
  D -->|no| D1[The Agent Can't Be Reached]
  D -->|yes| O[Shell opens]
```

- **Isn't Running** (with the instance's name) — A shell opens only on a running instance. A stopped one can be started above, then the shell opened.
- **No Role for Systems Manager** — The instance has no instance role, and the account's Default Host Management Configuration is off. Give it an instance profile whose role has `AmazonSSMManagedInstanceCore`, then reboot it. In Planton, that is an IAM role from the "EC2 with SSM" preset, an instance profile for that role, and the instance's instance profile set to it. The tab's button opens the configuration that sets the instance profile.
- **The Agent Hasn't Checked In** — It has a role, and its Session Manager agent hasn't registered yet. A reboot starts the agent again with the role. It usually checks in within a minute, and Planton asks Systems Manager again every 30 seconds.
- **Planton's Shell Opens on Linux Instances** — Planton's shell opens only on Linux instances. A Windows instance is reached with Remote Desktop or Fleet Manager in the AWS console, and the tab opens the instance there.
- **The Agent Can't Be Reached** — Systems Manager knows the agent but can't reach it. In AWS's order, the causes are: no route to Systems Manager's endpoints, port 443 blocked, the agent stopped, or the instance out of CPU, memory or disk. The tab links AWS's page on what Session Manager needs. When the instance status check failed too, the tab says **Instance Unreachable** instead, and the failed check's callout has AWS's remedy.

One case shows only once you press **Open Shell**: when the account's Session Manager preferences encrypt sessions with a KMS key, the tab says **Session Manager Encrypts Sessions With a KMS Key**, and no shell opens. Planton's shell can't open on that account.

Only a person can use **Open Shell**; a coding agent can't ([below](#give-a-coding-agent-its-own-key)). In a [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy) it asks why. What the terminal showed is recorded and can be replayed; your keystrokes are not. A dropped connection reconnects by itself, and the shell keeps running for five minutes without you. If a session ends before the shell itself exits, everything the shell started is ended on the instance, whether you ended it or nobody came back within those five minutes. If your access to open shells there is taken away, the open shell closes.

```bash
planton aws ec2 shell ledger-sync --env staging
planton aws ec2 shell ledger-sync --env production --reason "disk full alarm"
```

The CLI's shell is interactive only: it opens a terminal, and every key goes to the instance.

## Stop, Start and Reboot

**Instance State** in the header holds three of the EC2 console's acts: **Stop** and **Reboot** for a running instance, and **Start** for a stopped one. Each says what EC2 will do before you confirm:

- **Stop** erases the instance store and memory and releases an auto-assigned public IPv4. Its EBS volumes, private addresses and Elastic IP stay.
- **Start** usually moves it to a new host, with a new public IPv4 unless it has an Elastic IP.
- **Reboot** restarts its operating system on the same host. It keeps its addresses and DNS names, and an open shell on it ends.

A protected environment asks why. A stop isn't drift: nothing the instance declares changes, so its next deploy leaves it stopped. EC2 refuses a stop when the instance's stop protection is on. A stopped instance's page says when and why it stopped, in EC2's own words, with **Start**. EC2 doesn't say who stopped it; the Access Log names anyone who did it through Planton.

**Instance State** doesn't change the instance type. **More → Change Instance Type…** lists the types EC2 offers in the instance's Availability Zone for its architecture, each with its vCPUs and memory. Choosing one saves the component. Its deploy stops the instance, changes its type and starts it again, and the dialog says so before you save. Saving starts that deploy and opens it; a component whose deploys wait for someone to start them says so first. A protected environment asks for a reason, which its approver reads. When an [Infra Stack](/docs/infrastructure/infra-stacks) or a service declares the component, the menu item opens that stack or service instead, where the type is declared. Changing the type takes permission to change the component in its environment, not an EC2 role.

```bash
planton aws ec2 stop ledger-sync --env staging
planton aws ec2 start ledger-sync --env staging
planton aws ec2 reboot ledger-sync --env production --reason "instance check failed"
```

Each command asks you to confirm. `--yes` confirms ahead of time, for a script.

## An Auto Scaling Group

A group's header says whether it is at the size it should be: **At Desired Capacity**, **Updating Capacity** while instances launch or terminate, or **Couldn't Launch** when its newest launch failed and it runs short. Beside it is how many instances AWS marks Unhealthy. The header also shows its capacity: Desired, In Service and Limits (its Minimum to its Maximum).

- **Instances** — Each instance the group holds, with its Instance ID, Lifecycle, Health Status, Availability Zone, Instance Type and Launch Template Version, in AWS's words. Each opens its own page.
- **Activity** — AWS's six weeks of scaling activity, newest first, in AWS's words. A row opens into AWS's Cause, step by step. When a person's request caused an activity, and its time lines up with a Planton deploy of the group, the row names that deploy. The match is by time only, never proof.
- **Monitoring** — The group's own metrics (Desired, In Service, Pending and Terminating), when the group publishes them, then CPU, network and EBS for all its instances together, with Planton's deploys marked. When the group doesn't publish its metrics, the tab says so, and that **Group Metrics** under **Fleet Size** in the component's configuration turns them on.
- **Details** — Its health check and grace period, Availability Zones and subnets, launch template, termination policies, scaling policies, scheduled actions, suspended processes and tags.

When a launch failed and the group runs short, the page says so above every tab, with AWS's message and the fix AWS suggests. While AWS marks an instance Unhealthy, the page names it and says the group is replacing it.

An instance in a group is judged as its group: who may act on it is who may act on the group, and its Access Log lines are under the group's. It can be rebooted and opened in a shell, but never stopped or started from Planton, because the group replaces an instance that stops. Change the group's Desired instead. Its type comes from the group's launch template, so **Change Instance Type** is unavailable on it.

**Edit Capacity** changes the group's Minimum, Desired and Maximum in its component, so the next deploy keeps the new numbers. Desired is either pinned at a number, which every deploy sets, or left to the group's scaling policies and scheduled actions. A pinned count resets what they set on every deploy. The dialog warns you when the component declares them. A protected environment asks for a reason, which its approver reads. Saving starts a deploy and opens it.

```bash
planton aws ec2 status -r AwsAutoScalingGroup/ledger-workers --env staging
planton aws ec2 instances -r AwsAutoScalingGroup/ledger-workers --env staging
planton aws ec2 activity -r AwsAutoScalingGroup/ledger-workers --env staging --cause
planton aws ec2 reboot -r AwsAutoScalingGroup/ledger-workers --env staging --instance-id i-0a1b2c3d4e5f67890
```

`activity` reads the newest page of results AWS returns; `--all` reads every page of the six weeks, and `--cause` adds AWS's Cause under each activity, cut into its steps. `--instance-id` names one of the group's instances on the commands that read or act on an instance.

<!-- SCREENSHOT: An Auto Scaling group's page
  Page: /{org}/aws/ec2/auto-scaling-group/{env}/{slug}
  Action: Open a group at its desired capacity, on its Instances tab
  Focus: At Desired Capacity and the Desired, In Service and Limits strip in the header, Edit Capacity, and the Instances table
  Alt: An Auto Scaling group in Planton: At Desired Capacity, its Desired, In Service and Limits, and each instance with its Lifecycle, Health Status and Availability Zone
-->

## Who May Do What

| Act | Who |
|---|---|
| Look at an instance or a group | AWS EC2 Viewer, AWS EC2 Operator, Developer, Organization Owner, Infrastructure Admin, Auditor and Release Approver |
| Read the system log and screenshot | AWS EC2 Viewer, AWS EC2 Operator, Developer and Organization Owner, in protected environments too |
| Stop, start, reboot and open a shell | AWS EC2 Operator, Developer and Organization Owner, in an unprotected environment; in a protected one, only when the role is granted on that environment itself |
| Change the instance type or a group's capacity | Whoever may change the component in its environment |
| Replay a shell's recording | Organization Owner, by default |

Each act is judged in the environment of the component that deploys the instance or the group. Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant aws-ec2-viewer --to priya@acme.com --env staging
planton grant aws-ec2-operator --to team/integrations --env production
```

**Access** in an instance's or a group's header shows who holds Look, Read System Log, Power and Shell there, with **Grant Access** for someone who may grant. An instance in a group shows its group's access.

## Give a Coding Agent Its Own Key

When you make a key for a coding agent, choose **A Coding Agent** under "Who will use this key?" (or pass `--for-agent` to `planton api-key new`). On EC2, such a key looks, and reads the system log and screenshot, wherever the key's owner may. It never stops, starts or reboots an instance, and never opens a shell, whatever the owner's roles. Instead, it hands back the command for a person to run.

A coding agent works through the same `planton aws ec2` commands, or through Planton's MCP tools: `find_aws_ec2_instances`, `get_aws_ec2_instance`, `get_aws_ec2_metrics`, `read_aws_ec2_system_log`, `get_aws_ec2_auto_scaling_group` and `list_aws_ec2_access_entries`. There is no power or shell tool.

## Who Did What: the Access Log

Every look, system log read, power act and shell you or a coding agent make through Planton is written down before AWS is asked. If Planton can't write it down, it doesn't do it. Refusals are written down too. Each line says who acted and the coding agent they acted through, the instance (and the group it is one of), what was asked and how it ended. A power act's line names the act and the reason given.

Open **Access Log** in an instance's or a group's header for its lines (a group's cover its instances), or **Infrastructure → Access Log** for the organization's whole Access Log. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. A shell's line, opened, has **Replay Shell**. Each stop, start or reboot made through Planton that EC2 carried out, and every shell, also appears as a card in your organization's activity, for the people who read every line.

```bash
planton aws ec2 access-log ledger-sync --env staging --act power
planton aws ec2 access-log -r AwsAutoScalingGroup/ledger-workers --env staging --act shell --since 168h
planton aws ec2 access-log replay ace_01jq8m4v2k7x9t3n5r6w0yb1cd
```

`--act` takes `look`, `read-system-log`, `power`, `shell` or `replay`. `replay` plays a shell's recording by the id in its line's Line column. Opening a recording is for Organization Owners by default, and each replay is a line of its own.

## What Planton Can Do in Your AWS Account

The component's AWS connection needs **EC2 Operations**. A connection granted **Everything Planton Can Deploy** includes it; with **Only What I Pick**, tick it under **Planton's Own Uses** ([Connections > Cloud Providers](/docs/connections/cloud-providers)). With it, Planton does this:

| What | AWS actions |
|---|---|
| Reads an instance: its state, status checks, scheduled events, AMI, stop and termination protection, security group rules and volumes | `ec2:DescribeInstances`, `ec2:DescribeInstanceStatus`, `ec2:DescribeInstanceAttribute`, `ec2:DescribeInstanceCreditSpecifications`, `ec2:DescribeImages`, `ec2:DescribeSecurityGroups`, `ec2:DescribeVolumes` |
| Reads a group: its capacity, instances and their health, scaling activity, scaling policies and scheduled actions | `autoscaling:DescribeAutoScalingGroups`, `autoscaling:DescribeScalingActivities`, `autoscaling:DescribePolicies`, `autoscaling:DescribeScheduledActions` |
| Names the IAM role an instance acts as, never the role's policies | `iam:GetInstanceProfile` |
| Reads the charts and the alarms that watch an instance | `cloudwatch:GetMetricData`, `cloudwatch:DescribeAlarms` |
| Reads the system log and the screenshot, sending the instance no keystroke | `ec2:GetConsoleOutput`, `ec2:GetConsoleScreenshot` |
| Lists the types Change Instance Type offers | `ec2:DescribeInstanceTypes`, `ec2:DescribeInstanceTypeOfferings` |
| Reads whether Session Manager can reach an instance, and the account's Session Manager preferences | `ssm:DescribeInstanceInformation`, `ssm:GetServiceSetting`, `ssm:GetDocument` |
| Stops, starts and reboots an instance, when a person who may asks | `ec2:StartInstances`, `ec2:StopInstances`, `ec2:RebootInstances` |
| Opens and ends a shell, when a person who may asks | `ssm:StartSession`, `ssm:TerminateSession` |

AWS grants these for every instance the connection's role reaches. Planton reads only the instances and groups its own records name. It acts only on the instance its record names, or on one its group holds right now. It refuses an instance whose Planton tag names another component. Nothing the instance declares (its type, AMI or subnet) changes through these; that goes through the component.

## When AWS Refuses

When AWS refuses a read or an act, the page says so at the spot where it was refused. It names the connection, with a link, and the AWS action the connection's role lacks. It offers **Update the Grant** to someone who may change the connection, which gives the role what EC2 Operations lists; anyone else gets **Ask an Infrastructure Admin**, which copies a note to send them. No Planton role fixes a refusal from AWS. When AWS refuses only one part (the alarms, a security group's rules, a group's scaling policies), that part says "Not read" and the rest of the page still shows. When AWS is throttling reads in your account, the page says so.

## Related Documentation

- [Operations Overview](/docs/operations) — What Cloud Ops is and which clouds it reads
- [ECS Operations](/docs/operations/ecs-operations) — The same for Amazon ECS services
- [Compute Engine Operations](/docs/operations/compute-engine-operations) — The same for Compute Engine VMs and managed instance groups
- [Authentication and Authorization](/docs/security/authentication-and-authorization) — Every role, and what a protected environment changes
- [Connections > Cloud Providers](/docs/connections/cloud-providers) — How an AWS connection's grant is chosen and updated
- [Runner](/docs/runner) — The agent in your network that carries every operation
- [Security](/docs/security) — Roles, audit trails, and what Planton's staff can reach
