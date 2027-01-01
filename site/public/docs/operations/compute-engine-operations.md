---
title: "Compute Engine Operations"
description: "Work with the Compute Engine VMs and managed instance groups Planton deployed: whether a VM is healthy, why it won't boot, a shell through Identity-Aware Proxy, starting and stopping it, a group's VMs and their health, who may do what, and a record of every act"
icon: gcp
order: 24
tags:
  - Cloud Ops
  - Compute Engine
  - Virtual Machines
  - SSH
  - Access Log
---

# Compute Engine Operations

Your team works with the Compute Engine VMs and managed instance groups Planton deployed from Planton, instead of the Google Cloud console. Nobody needs a Google login. Each person and each coding agent sees and does only what their role allows in their environments, and every act is written down before Google is asked. The console and the `planton gcp gce` commands do the same things.

```mermaid
flowchart LR
  P[You or your coding agent] --> PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner in your network]
  R --> G[Compute Engine, Cloud Monitoring, Identity-Aware Proxy]
```

## Open a VM or a Group

**Open in Compute Engine** is in the **More** menu of the infra component that deploys the VM or the group, and on each of its runs. A door you may not open stays in place, locked, with the role it takes. A group's page lists its VMs, and each opens on a VM's page of its own.

Planton reads through your organization's Google Cloud connection, which needs the **Compute Engine Operations** use. A connection made before it existed reads "Update the Grant" until its grant is applied again.

<!-- SCREENSHOT: A Compute Engine VM's page
  Page: /{org}/gcp/compute-engine/instance/{env}/{slug}
  Action: Open a running VM
  Focus: The status, machine type and uptime in the header, the latest serial port line under it, and Details
  Alt: A Compute Engine VM in Planton: Running, its machine type and how long it has been up, the last line it printed to its serial port, and its details in Compute Engine's own words
-->

## Is It Healthy?

A VM's page says what the Google Cloud console says, in its words: its status (Running, Stopped, Suspended, Repairing), machine type, how long it has been up, its addresses, and the **Details** sections, with the firewall rules that reach each network interface. A rule Planton deployed names its component. Planton's last deploy sits beside the live state, so a VM changed outside Planton says what differs. **Observability** shows Cloud Monitoring's charts (CPU, network and disk) with Planton's deploys marked on them.

```bash
planton gcp gce status calendar-bridge --env staging
planton gcp gce describe calendar-bridge --env staging
planton gcp gce metrics calendar-bridge --env staging --range 1d
```

## Why It Won't Boot

A VM can read Running to Google while it sits in emergency mode or never brings its network up. **Serial Port** shows what it printed while it booted, and follows it live. When the boot stopped, the page says so above the details and quotes the line. A VM that isn't running keeps no serial output in Compute Engine, and the tab says that rather than an error.

```bash
planton gcp gce serial-output calendar-bridge --env staging --follow
planton gcp gce screenshot calendar-bridge --env staging --save boot.png
```

## A Shell

**SSH** opens a shell in the browser through Identity-Aware Proxy, signed in with OS Login. Nothing is written to the VM or the project's metadata, and no key outlives the sign-in. Before anything opens, it checks each thing the shell needs and names whatever is in the way, in Google's words, with what fixes it:
- the VM is running;
- OS Login is on;
- a firewall rule lets Identity-Aware Proxy reach port 22;
- the connection may use the tunnel, sign in, and act as the VM's service account.

A VM's host key is trusted the first time and a changed one is refused until you trust it. In a protected environment the shell asks why. The session is recorded and can be replayed; what you type at a password prompt is not.

```bash
planton gcp gce ssh calendar-bridge --env staging --check
planton gcp gce ssh calendar-bridge --env staging
```

## Start, Stop, Suspend and Reset

The header's buttons are the console's: **Start** (or **Resume**), **Stop**, and **VM State** for Suspend and Reset. Each says what Google will do before you confirm (a stop releases an ephemeral external address; a reset is a hard restart), and a protected environment asks why. The page then says who made the act behind the VM's state. When the VM's component declares its power state, an act that would leave the VM unlike it goes through the component instead, since the next deploy would undo it.

Changing the machine type is never a button on the VM: **More → Change Machine Type** lists the types the zone offers, each priced, and saves the component, whose deploy stops the VM, changes it and starts it.

```bash
planton gcp gce stop calendar-bridge --env staging
planton gcp gce start calendar-bridge --env staging
planton gcp gce reset calendar-bridge --env production --reason "sync stuck"
```

## A Managed Instance Group

A group's page says whether the group is at rest (Ready) or what Compute Engine is doing to its VMs ("Updating · 1 recreating"), and whether its VMs still run an older template after a template change. **VM Instances** lists each VM with its status, the action Compute Engine is taking on it, and its health by the group's health check. **Monitoring** shows the group's size and its VMs' CPU and network together. **Errors** lists the errors Compute Engine kept for the group, grouped by cause.

**Resize** changes the group's size or its autoscaler's range through its component, priced, so the next deploy never puts Compute Engine's count back. One of the group's VMs can be reset and opened in a shell, but never started, stopped or suspended: the group recreates a VM that stops.

```bash
planton gcp gce status calendar-workers --env staging
planton gcp gce instances calendar-workers --env staging
planton gcp gce errors calendar-workers --env staging
planton gcp gce serial-output calendar-workers --env staging --instance-name calendar-worker-mx3l
```

## Who May Do What

| Act | Who |
|---|---|
| Look | GCP Compute Engine Observer, GCP Compute Engine Operator, Developer, Infrastructure Admin |
| Read the serial port and screenshot | GCP Compute Engine Observer, GCP Compute Engine Operator, Developer |
| Open a shell, start, stop, suspend, resume and reset | GCP Compute Engine Operator and Developer; in a protected environment, only when the role is granted on that environment itself |

Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant gcp-compute-engine-observer --to sarah@acme.com --env production
```

**Access** in a VM's or group's header shows who can do each act there, and where production holds back a role granted across the organization.

A key made for a coding agent looks and reads the serial port wherever its holder may. It never opens a shell or presses a power button; it names the command for its person instead.

## Who Did What: the Access Log

Every look, serial port read, shell and power act you or a coding agent make through Planton is written down before Google is asked. If Planton can't write it down, it doesn't do it. Refusals are written down too, and a power act's line names the button pressed and the reason given. Open **Access Log** in a VM's or group's header for its lines, or **Infrastructure → Access Log** for every runtime's. Shells and power acts are also cards in your organization's activity.

```bash
planton gcp gce access-log calendar-bridge --env staging --act power
planton gcp gce access-log calendar-bridge --env staging --act shell --since 168h
```

## When Google Refuses

A refusal from Google names the permission the connection's grant lacks. Applying the connection's grant again fixes it; no Planton role does. A Google Cloud API turned off in the connection's own project is named as itself, and applying the grant again turns it on.
