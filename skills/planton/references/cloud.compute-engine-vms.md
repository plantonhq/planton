---
title: Working with a Compute Engine VM or Managed Instance Group Through Planton
description: A Compute Engine VM (GcpComputeInstance) or managed instance group (GcpComputeMig) Planton deployed, read and run without a Google Cloud login. Covers a VM's health, details, firewall reach and charts, why it won't boot (its serial port and screenshot), a group's state, its VMs with what Compute Engine is doing to each and their health, its autoscaler, errors and charts, one of a group's VMs on its own, Start, Stop, Suspend, Resume and Reset, an SSH shell through Identity-Aware Proxy, a machine type or size change through the component, the Access Log and shell replay, the MCP tools, and who may do what (GCP Compute Engine Observer, GCP Compute Engine Operator, Developer, the protected edge, the agent rule, granting a role). Read when someone asks whether a VM is healthy, why it can't be reached or won't boot, what is open to it, whether a group is at rest or why it keeps recreating a VM, to start, stop or reset one, for a shell, who did what to it, or who may do what on it.
---

# Working with a Compute Engine VM or Managed Instance Group Through Planton

A person asks whether a VM is healthy, why it stopped answering, why it won't boot, which ports are open to it, whether a managed instance group is at rest or why it keeps recreating a VM, to stop or reset one, for a shell, or who did what to it. Planton answers all of it without a Google Cloud login: through `planton gcp gce` on the CLI arm, through the platform's Compute Engine tools on the platform-tools arm. Each read and act is judged in the environment of the component that deploys the VM or the group, and written to the organization's Access Log before Google is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every act here obeys.

## Name the VM or the group once

Every `planton gcp gce` command names what it reads by its infra component:

- A VM by its component's slug, or `-r GcpComputeInstance/<slug> --env <env>`.
- A group by its component's slug, or `-r GcpComputeMig/<slug> --env <env>`. `status`, `describe` and `metrics` answer whichever the slug names.
- One of a group's VMs by the group and the VM's name: `planton gcp gce status calendar-workers --instance-name calendar-worker-mx3l --env staging`. It is read and acted on only while the group holds it, and judged as the group.

An environment left out is found among those the component lives in. In a script, write `-r` and `--env`. On the platform-tools arm, `find_gcp_gce_instances` lists both kinds, each row with its `kind`; the other tools take `org`, `env` and `slug`, plus `group_instance_name` for one of a group's VMs.

## Is the VM healthy?

```bash
planton gcp gce status calendar-bridge --env staging
planton gcp gce describe calendar-bridge --env staging
planton gcp gce metrics calendar-bridge --env staging --range 6h
```

- `status` answers in Compute Engine's own words: its status (the API's `TERMINATED` is the console's Stopped), its zone, machine type with vCPUs and memory, how long it has been up, its external and internal addresses (an ephemeral external address may change on every stop and start), and what Planton recorded at its last deploy beside the live state. **Running means powered on:** Compute Engine can't see inside the VM, so a VM whose network is down still reads Running.
- `describe` prints the console's Details: machine configuration, the network interfaces with **the firewall rules that reach the VM** (Compute Engine's own computation, VPC rules and firewall policies alike; a rule Planton deployed names its GcpFirewallRule component), network tags, disks (zonal or regional) and the boot image, the service account, whether OS Login is on, labels, and the keys of its custom metadata, never their values.
- `metrics` (`--range 1h|6h|12h|1d|2d|4d|1w`) prints Cloud Monitoring's CPU utilization (a shared-core type may read above 100%), network and disk charts, a few minutes behind. Memory and disk space need the Ops Agent on the VM.
- A part Google refused on its own (the firewall rules, a disk, the machine type, the image) is named while the rest still reads. A VM deleted or recreated outside Planton is said so.

## Why won't it boot?

```bash
planton gcp gce serial-output calendar-bridge --env staging
planton gcp gce serial-output calendar-bridge --env staging --follow
planton gcp gce screenshot calendar-bridge --env staging --save shot.png
```

- When a VM reads Running but won't answer (a bad fstab line drops it into emergency mode, its network never came up), `serial-output` prints what it printed to its console, serial port 1, oldest line first on stdout (the port and read time go to stderr), the newest 64 KB unless `--start` names a byte position. `--port 2` to `4` reads another port, and `--follow` keeps reading what it prints next.
- Compute Engine keeps a port's output only while the VM runs: a stopped or suspended VM has nothing to read and says so (exit 0; `unavailable: vm_not_running` from the MCP tool), and `--follow` waits, then reads the new boot once it runs.
- `screenshot --save` writes its display as an image; most VMs have no display device, which it says.
- Reading either is its own permission, Read Serial Port, because what a machine prints can hold data, and its own Access Log line. The tool is `read_gcp_gce_serial_output` (`port`, `start`: pass the answer's `next` to read only what followed).

## Is the group at rest, and why does it keep recreating a VM?

```bash
planton gcp gce status calendar-workers --env staging
planton gcp gce instances calendar-workers --env staging
planton gcp gce errors calendar-workers --env staging
planton gcp gce metrics calendar-workers --env staging
```

- `status` says the group's state as Compute Engine's console does: **Ready** when every VM is at rest and runs the group's template; **Updating** with what is under way ("Updating · 1 recreating"); or, after a template change, that VMs still run an older template (the default update policy replaces a VM only when it is recreated). Then its target size, or its autoscaler's range and the size it recommends, its autohealing health check and delay, and a regional group's zones. `describe` adds its versions and templates (a template a later deploy deleted is named as gone) and the autoscaler's reasons when its size can't move ("capped at 5 VMs").
- `instances` lists each VM with its Status, **Current Action** (what Compute Engine is doing to it: Creating, Verifying, Recreating, Deleting; the column Google's console leaves out) and Health by the group's check. **A new or recreated VM reads Checking until its health check first passes;** that is Compute Engine verifying it, never a failure. A VM autohealing recreated keeps its name and gets a new id. When the group runs more than one template (after a template change, VMs still on the old one), a **Template** column names each VM's, marking one Compute Engine has deleted "(deleted)".
- `errors` prints the errors Compute Engine kept for the group (its newest 500, for 8 days), grouped by cause in Google's words, with how often, when, and the VMs each happened on.
- `metrics` charts the group's size and each VM's CPU and network; a VM the group removed or recreated is charted for the time it ran.
- To see why one VM keeps failing, read it on its own: `planton gcp gce serial-output calendar-workers --instance-name calendar-worker-mx3l --env staging`.
- The tool is `get_gcp_gce_instance_group` (`part`: overview, instances, errors).

## Changing what runs is the person's

Starting, stopping, suspending, resuming and resetting a VM, and opening a shell on it, are a person's acts, each its own permission and Access Log line. An agent is refused them, so when its person wants one, give them the command:

```bash
planton gcp gce reset calendar-bridge --env staging --reason "emergency mode after the fstab edit"
planton gcp gce stop calendar-bridge --env staging
planton gcp gce ssh calendar-bridge --env staging
planton gcp gce reset calendar-workers --instance-name calendar-worker-mx3l --env staging
```

- Each asks first and takes `--yes` as the yes ahead of time; a protected environment asks why (`--reason`).
- **A group's VM is reset, never stopped.** The group recreates a VM that stops, so Start, Stop, Suspend and Resume on one are refused in those words; change the group's size instead. A reset of one of a group's VMs names the VM the person looked at: when autohealing recreated it since, the reset is refused rather than sent to its replacement.
- **The Desired Status a component declares wins.** When a VM's component declares one, an act that would leave the VM unlike it is refused, since the next deploy would undo it: the Desired Status changes in the component and deploys. `get_gcp_gce_instance` says whether the person may act (`caller_may.power`), who made the act behind the VM's state (`last_act`, or Google's own words when it accepted a start it then couldn't do, such as no capacity in the zone) and what the component declares (`declared`).
- **The shell** (`planton gcp gce ssh`) is an SSH shell through Identity-Aware Proxy, signed in with OS Login as the connection's identity (`sa_…` for a service account), with sudo, recorded under the person's name, with no Google login and no external address. Before anyone tries, `planton gcp gce ssh <vm> --check` (or `get_gcp_gce_instance` with `part: ssh`) says what stands in the way, in order: the VM not running, OS Login off (`enable-oslogin` on the VM or its project), no firewall rule letting `35.235.240.0/20` reach port 22, the connection's grant lacking IAP's tunnel or OS Login's sign-in (apply the grant again), or, on a VM that runs as a service account, the connection unable to act as it. Name that blocker to the person with its fix and the command to run once it is fixed.
- **The machine type and the group's size change through the component,** so the next deploy keeps them: a VM's machine type in its component (the console's Change Machine Type, in the Compute Engine page's More), a group's target size or its autoscaler's range in its component (Resize on the group's page). Through the component, a startup script edit updates the VM in place and its next boot runs it; a machine type, service account or display change stops the VM, applies and starts it again unless `allowStoppingForUpdate` is `false`; a group's template change makes a new template, and its VMs move to it as they are recreated.

## Who may do what

Each act is its own permission on Compute Engine, held in an environment: **look** (a VM's health, details and charts; a group's state, VMs, autoscaler, errors and charts), **Read Serial Port**, **Power** (start, stop, suspend, resume, reset) and **Open Shell**.

| Role | Look | Read Serial Port | Power | Open Shell |
|---|---|---|---|---|
| GCP Compute Engine Observer | Yes | Yes | | |
| GCP Compute Engine Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide Power and shells.** A role granted on the organization still looks and reads serial ports there, but acts and opens shells only when it is granted on that environment itself. Organization Owners are stopped the same way.
- **A key made for a coding agent** looks and reads serial ports wherever its holder may, and never acts on a VM or opens a shell. A refusal says so; do not look for another way in.
- **A group and its VMs are judged as the group,** in the group's environment, under the same roles.
- **A machine type or size change** asks what any change to the component asks (update on the infra component), not a Compute Engine role.
- **Granting a role** is the person's (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant gcp-compute-engine-observer --to priya@acme.com --env staging
  planton grant gcp-compute-engine-operator --to team/platform --env staging
  ```

  Without `--env` the grant covers the whole organization, which a protected environment stops for Power and shells. In the console, a person grants these roles from Grant Access on the environment's Access tab, on a member's page, or from Access on the VM's or group's page.

## Who did what: the Access Log

```bash
planton gcp gce access-log calendar-bridge --env staging --act power
planton gcp gce access-log -r GcpComputeMig/calendar-workers --env staging
planton gcp gce access-log --person rahul@slotwren.example --act shell --since 168h
planton gcp gce access-log replay <line>
```

`planton gcp gce access-log` lists each look, serial port read, Power act and shell on Compute Engine through Planton, newest first: who acted and with which agent, the act (which serial port or the screenshot; for a Power act the button, the reason a protected environment asked for, the status the VM was in and Google's operation; for a shell how the host key was trusted), the VM or the group, its project and zone, when, and how it ended. Planton writes the line before the act reaches Google, and an act Planton refused is a line too. A VM or group named that isn't there answers not found (exit 3), never every line. It narrows by act (`--act look|read-serial-port|shell|replay|power`), person, environment and time (`--since`, `--until`: a duration such as `24h` or a date). A group's lines cover its VMs. The tool is `list_gcp_gce_access_entries`. Organization Owners, Infrastructure Admins and Auditors read every line; anyone else reads their own. Only Organization Owners replay a shell, and each replay is a line of its own. In the console the lines are under Infrastructure, Access Log, and behind the **Access Log** button on the VM's or group's page.

"Who reset calendar-bridge last night?" is one command: `planton gcp gce access-log calendar-bridge --act power --since 24h`.

## The platform-tools arm

| Tool | What it answers |
|---|---|
| `find_gcp_gce_instances` | The organization's Compute Engine VMs and managed instance groups Planton deploys, each with its `kind` |
| `get_gcp_gce_instance` | `part`: overview, details, firewalls, ssh; `group_instance_name` for a group's VM |
| `get_gcp_gce_metrics` | A VM's or a group's charts; `group_instance_name` for a group's VM |
| `read_gcp_gce_serial_output` | What a VM printed (`port`, `start`); `group_instance_name` for a group's VM |
| `get_gcp_gce_instance_group` | `part`: overview, instances, errors |
| `list_gcp_gce_access_entries` | The Access Log's Compute Engine lines |

There is no Power or shell tool. Each look and each read is a line in the Access Log, judged in the component's environment.

## When Google refuses

- "Google refused … compute.instances.get" (or `compute.instanceGroupManagers.get`, `compute.instances.getSerialPortOutput`, `compute.instances.reset`, `iap.tunnelInstances.accessViaIAP`) means the connection's grant lacks Compute Engine Operations, or predates what this read or act needs: apply the connection's grant again. No Planton role fixes it.
- "Google is throttling reads" means the project's own read limits are spent; ask again shortly.
- A VM stopped outside Planton releases its ephemeral address, which a drift check doesn't count: a deploy would keep it.
