---
title: Working with an EC2 Instance or Auto Scaling Group Through Planton
description: An Amazon EC2 instance (AwsEc2Instance) or Auto Scaling group (AwsAutoScalingGroup) Planton deployed, read and run without an AWS login. Covers an instance's health, alarms, charts and details, why it won't boot (its system log and screenshot), a group's capacity, instances and scaling activity, Stop, Start and Reboot, a Session Manager shell, a type or capacity change through the component, the Access Log and shell replay, the MCP tools, and who may do what (AWS EC2 Viewer, AWS EC2 Operator, Developer, the protected edge, the agent rule, granting a role). Read when someone asks whether an instance is healthy, why it can't be reached or won't boot, whether an Auto Scaling group is at the size it should be or why it launched or terminated an instance, to stop, start or reboot one, for a shell, who did what to it, or who may do what on it.
---

# Working with an EC2 Instance or Auto Scaling Group Through Planton

A person asks whether an instance is healthy, why it stopped answering, why it won't boot, whether an Auto Scaling group is at the size it should be, why it just terminated an instance, to reboot one, for a shell, or who did what to it. Planton answers all of it without an AWS login: through `planton aws ec2` on the CLI arm, through the platform's EC2 tools on the platform-tools arm. Each read and act is judged in the environment of the component that deploys the instance or the group, and written to the organization's Access Log before AWS is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the instance or the group once

Every `planton aws ec2` command names what it reads by its infra component:

- An instance by its component's slug, or `-r AwsEc2Instance/<slug> --env <env>`.
- A group with `-r AwsAutoScalingGroup/<slug> --env <env>`. A bare slug means a group on `instances` and `activity`.
- One of a group's instances by the group and the instance's id: `-r AwsAutoScalingGroup/edi-workers --instance-id i-0ef67cefb471bc591 --env staging`. It is read and acted on only while the group holds it, and judged as the group.

In a script, write `-r` and `--env`. On the platform-tools arm, `find_aws_ec2_instances` lists both kinds, each row with its `kind`; the other tools take `org`, `env` and `slug`, plus `instance` for a group's instance.

## Is the instance healthy?

```bash
planton aws ec2 status -r AwsEc2Instance/edi-gateway --env staging
planton aws ec2 describe -r AwsEc2Instance/edi-gateway --env staging
planton aws ec2 metrics -r AwsEc2Instance/edi-gateway --env staging --range 3h
```

- `status` answers in EC2's own words: its state, "2/3 checks passed" and which check failed (the system and EBS checks are AWS's side, the instance check is the owner's: its operating system and network), AWS's remedy (reboot first, then read the system log), what AWS scheduled for it (a retirement, a reboot), the CloudWatch alarms that watch it with their condition, and what Planton recorded at its last deploy beside the live state. A public IPv4 that isn't an Elastic IP changes on every stop and start.
- `describe` prints its AMI, type, addresses, IAM role, security groups and their rules, volumes and tags. `metrics` (`--range 1h|3h|12h|1d|3d|1w`) prints CPU, network, EBS and, for a burstable type, CPU credits. Memory and disk space need the CloudWatch agent.
- A part AWS refused on its own (the alarms, a security group's rules) is named while the rest still reads.

## Why won't it boot?

```bash
planton aws ec2 system-log -r AwsEc2Instance/edi-gateway --env staging
planton aws ec2 screenshot -r AwsEc2Instance/edi-gateway --env staging --save shot.jpg
```

`system-log` prints what the instance printed to its serial console, as EC2 kept it, with when EC2 captured it: the log usually says why ("Network is unreachable", a kernel panic, a failed mount). The screenshot is the console's image (none on Graviton or bare metal types, or while the instance isn't running). What a machine prints can hold data, so reading it is its own permission (Read System Log) and its own Access Log line. The tool is `read_aws_ec2_system_log`.

## Is the group at the size it should be?

```bash
planton aws ec2 status -r AwsAutoScalingGroup/edi-workers --env staging
planton aws ec2 instances edi-workers --env staging
planton aws ec2 activity edi-workers --env staging --cause
planton aws ec2 metrics -r AwsAutoScalingGroup/edi-workers --env staging
```

- `status` says "At desired capacity" or "Updating capacity", with Desired, In Service and its limits, its launch template and version, health check and Availability Zones. `describe` adds its instances and details (scaling policies and scheduled actions by name, termination policies, suspended processes, propagated tags).
- `instances` lists each instance with AWS's Lifecycle and Health words. `activity` prints the group's scaling activities, newest first, word for word as AWS keeps them for six weeks; `--cause` adds AWS's Cause cut into its steps, and `--all` reads every page. An activity a person's request caused ("a user request update of AutoScalingGroup constraints") names the Planton deploy that applied at that moment as a match by time, never as proof.
- `metrics` charts the group's own metrics when the group publishes them (else it says they're off), and every instance's CPU, network and EBS together.
- The tool is `get_aws_ec2_auto_scaling_group` (`part`: overview, instances, activity).

## Changing what runs is the person's

Stopping, starting and rebooting an instance, and opening a shell on it, are a person's acts, each its own permission and Access Log line. An agent is refused them, so when its person wants one, give them the command:

```bash
planton aws ec2 reboot -r AwsEc2Instance/edi-gateway --env staging --reason "instance check failed"
planton aws ec2 stop -r AwsEc2Instance/edi-gateway --env staging
planton aws ec2 shell -r AwsEc2Instance/edi-gateway --env staging
planton aws ec2 reboot -r AwsAutoScalingGroup/edi-workers --instance-id i-0ef67cefb471bc591 --env staging
```

- Each asks first and takes `--yes` as the yes ahead of time; a protected environment asks why (`--reason`).
- **A group's instance is rebooted, never stopped.** The group's health check counts a stopped instance as unhealthy and replaces it, so Stop and Start on one are refused; change the group's Desired instead.
- **The shell** (`planton aws ec2 shell`) opens through Session Manager under the account's own Session Manager settings (logging, idle timeout, Run As). When it can't open, it names the blocker and its remedy: not running, no role with `AmazonSSMManagedInstanceCore`, an agent that hasn't checked in, an agent Systems Manager can't reach, a Windows instance, or an instance the group no longer holds.
- **The type and the capacity change through the component,** so the next deploy keeps them: an instance's type in its component (the console's Change Instance Type…), a group's Minimum, Desired and Maximum in its component (the console's Edit Capacity). A group's Desired is either pinned at a number, which every deploy sets, or left to its scaling policies; a pinned count fights its policies on every deploy.

## Who may do what

Each act is its own permission on EC2, held in an environment: **look** (an instance's health, alarms, charts and details; a group's capacity, instances and activity), **Read System Log**, **Power** (stop, start, reboot) and **shell**.

| Role | Look | Read System Log | Power | Shell |
|---|---|---|---|---|
| AWS EC2 Viewer | Yes | Yes | | |
| AWS EC2 Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide Power and shells.** A role granted on the organization still looks and reads the system log there, but stops, starts, reboots and opens shells only when it is granted on that environment itself. Organization Owners are stopped the same way.
- **A key made for a coding agent** looks and reads the system log wherever its holder may, and never stops, starts, reboots or opens a shell. A refusal says so; do not look for another way in.
- **A type or capacity change** asks what any change to the component asks (update on the infra component), not an EC2 role.
- **Granting a role** is the person's (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant aws-ec2-viewer --to priya@acme.com --env staging
  planton grant aws-ec2-operator --to team/integrations --env staging
  ```

  Without `--env` the grant covers the whole organization, which a protected environment stops for Power and shells. In the console, a person grants these roles from Grant Access on the environment's Access tab or on a member's page.

## Who did what: the Access Log

```bash
planton aws ec2 access-log edi-gateway --env staging --act shell --since 168h
planton aws ec2 access-log -r AwsAutoScalingGroup/edi-workers --env staging
planton aws ec2 access-log --person rahul@haul18.example --act power
planton aws ec2 access-log replay <line>
```

`planton aws ec2 access-log` lists each look, system log read, Power act and shell on EC2 through Planton: who acted and with which agent, the act (with the reason a protected environment asked for), the instance or group, when, and how it ended. A group's lines cover its instances. The tool is `list_aws_ec2_access_entries`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. Only Organization Owners replay a shell, and each replay is a line of its own. The people who read every line also see a stop, start, reboot or shell as a card in Organization Activity.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_aws_ec2_instances` | The organization's EC2 instances and Auto Scaling groups Planton deploys, each with its `kind` |
| `get_aws_ec2_instance` | `part`: overview, details, events; `instance` for a group's instance |
| `get_aws_ec2_metrics` | An instance's or a group's charts (`kind`, and `instance` for a group's instance) |
| `read_aws_ec2_system_log` | What an instance printed; `instance` for a group's instance |
| `get_aws_ec2_auto_scaling_group` | `part`: overview, instances, activity (`page_token`) |
| `list_aws_ec2_access_entries` | The Access Log's EC2 lines |

There is no Power or shell tool. Each look and each read is a line in the Access Log, judged in the component's environment.

## When AWS refuses

- "AWS refused … ec2:DescribeInstances" (or `autoscaling:DescribeAutoScalingGroups`, `ec2:GetConsoleOutput`, `ec2:RebootInstances`, `ssm:StartSession`) means the connection's grant lacks EC2 Operations, or predates what this read or act needs: apply the connection's grant again. No Planton role fixes it.
- "AWS is throttling reads" means the account's own read limits are spent; ask again shortly.
