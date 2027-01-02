---
title: "Azure Virtual Machines"
description: "Work with the Azure VMs and scale sets Planton deployed: health, boot diagnostics, a shell through Azure Bastion, power, instances, roles and the Access Log"
icon: azure
order: 24
tags:
  - Cloud Ops
  - Azure
  - Virtual Machines
  - Scale Sets
  - Access Log
---

# Azure Virtual Machines

From inside Planton, instead of the Azure portal, your team works with the Azure virtual machines and virtual machine scale sets Planton deployed. Nobody needs an Azure login. Each person and each coding agent sees and does only what their role allows in their environments, and every act is written down before Azure is asked. The `planton azure vm` commands do the same things in a terminal. A VM's size and a scale set's instance count change through the infra component that deploys it.

```mermaid
flowchart LR
  P[You or your coding agent] -->|asks| PL[Planton: checks your role, records the act]
  PL -->|secure connection| R[Runner]
  R -->|calls| A[Virtual Machines, Resource Health, Azure Monitor, Azure Bastion]
```

Every call to Azure is made by a [runner](/docs/runner): one you run in your own infrastructure, or a [Planton-hosted runner](/docs/runner/planton-hosted-runners) until you add your own. It calls Azure with the connection the component deploys through.

## Open a VM or a Scale Set

**Open in Virtual Machines** is in the **More** menu of the AzureVirtualMachine or AzureVirtualMachineScaleSet infra component that deploys it. If your role doesn't allow it, the item still shows, locked, with its reason.

A VM's page lands on **Overview**, as the portal does. Its other tabs are **Monitoring**, **Networking**, **Disks**, **Connect** and **Boot Diagnostics**. A scale set's page lands on **Instances**, then **Health and Repair**, **Scaling**, **Upgrade Policy** and **Monitoring**.

Each instance of a Flexible scale set opens on a VM page of its own, inside the scale set, with every VM tab. Your roles on it are your roles on the scale set. Only a Flexible scale set's instances open this way: a Uniform scale set's instances are listed with their health, but Planton doesn't open, restart, stop or open a shell on one.

While the page is open, it reads Azure again every 10 seconds, so you see a start or a stop as Azure carries it out. A component not deployed yet, or torn down, says so, and Azure isn't asked. A VM deleted outside Planton reads **Deleted Outside Planton**. One deleted and recreated under the same name reads **A Different VM Now Has Its Name**. Both offer **Deploy the Component Again**.

Planton reads Azure through the connection the component deploys with. That connection's grant is the set of Azure permissions you gave it ([What Planton May Deploy](/docs/connections/cloud-providers#what-planton-may-deploy)). Besides what Planton may deploy, a grant holds Planton's own uses: groups of Azure actions that Planton's own features need. This page needs the **Virtual Machines Operations** use, whose actions are listed in [What Planton Can Do in Your Azure Subscription](#what-planton-can-do-in-your-azure-subscription). A connection granted before that use existed gets **Update the Grant** ([When Azure Refuses](#when-azure-refuses)).

<!-- SCREENSHOT: An Azure VM's Overview
  Page: /{org}/azure/virtual-machines/vm/{env}/{slug}
  Action: Open a running VM
  Focus: The power state, uptime and monthly compute in the header; the Power and Billing, Resource Health, VM Agent and Boot rows; Details
  Alt: An Azure virtual machine in Planton: Running, how long it has been up and what its compute costs a month, with Resource Health, the VM agent's last report and how far its newest boot got
-->

## Is It Healthy?

The header says where the VM stands, in the portal's words: Running, Starting, Stopping, Stopped, Deallocating or Stopped (deallocated). A running VM adds how long it has been up and what its compute costs a month, from Planton's monthly cost estimate for the component. A provisioning state other than Succeeded shows beside it.

**Stopped is not deallocated.** A VM powered off without being deallocated reads Stopped. Azure keeps its host, so it still bills compute, and the header says so. The Overview leads with **Powered Off, Not Deallocated**. The header's **Stop** deallocates the VM, which ends that charge.

The **Overview** holds the same eight facts in every state:

- **Power and Billing:** the power state, and what it bills now.
- **Resource Health:** Azure's state (Available, Unavailable, Degraded or Unknown) and when Azure reported it. Anything but Available adds Azure's title, summary, cause and recommended actions, as Azure wrote them.
- **VM Agent:** Ready or Not Ready, and when it last reported. Azure keeps the agent's last report until a new one replaces it. So on a running VM, a Ready older than 5 minutes reads as silent: the header says "agent silent", and the Overview says for how long.
- **Boot:** how far the newest boot got, read from boot diagnostics ([Why It Won't Boot](#why-it-wont-boot)).
- **Percentage CPU:** the latest minute and the hour's trace.
- **Maintenance:** Azure's planned maintenance window.
- **At Deploy:** Planton's record of the last deploy, beside the live answer. Where the addresses Azure reports now differ from that record, it says so.
- **Last Act:** the last start, restart or stop made through Planton that led to the VM's current state, with a link to its Access Log line. It shows a dash when the state came from elsewhere, such as a deploy or the portal.

**Details** follows, in the portal's Essentials words: the size with its vCPUs and memory, the operating system and image, the identity, the subscription, boot diagnostics, the addresses, network and subnet, the connection, and the component that manages it. A Spot VM says Azure may evict it.

## Network, Disks and Charts

**Networking** shows each network interface with its addresses, network, subnet, and the security groups on the subnet and on the interface. Under each, **Effective Inbound Rules** lists the security rules Azure applies to it now, from both groups, Azure's default rules among them, lowest priority number first. Outbound rules are collapsed beneath. Azure computes them only while the VM runs, and the answer can take tens of seconds.

**Disks** lists the OS disk, then the data disks by LUN, each with its storage type, size, host caching and state, and its provisioned IOPS and throughput where the type sets them.

**Monitoring** shows Azure Monitor's host metrics over 1 hour to 30 days: Percentage CPU, Network Total, Disk Bytes, Disk Operations/Sec, Available Memory where Azure reports it, CPU Credits on a B-series size, and VM Availability. Planton's deploys are marked on the charts. Planton reads the metrics live and stores none. Planton doesn't chart disk space inside the guest; the tab says that needs the Azure Monitor agent, with a link to how to install it.

The commands name a VM by the slug of the AzureVirtualMachine component that deploys it, and a scale set by its AzureVirtualMachineScaleSet component's slug. `-r` takes the whole component instead, such as `acme/staging/AzureVirtualMachine/invoice-renderer`.

```bash
planton azure vm show invoice-renderer --env staging
planton azure vm rules invoice-renderer --env staging
planton azure vm metrics invoice-renderer --env staging --range 1d
```

`--range` takes `1h`, `6h`, `12h`, `1d`, `7d` or `30d`, and `-o json` prints the full answer as JSON.

## Why It Won't Boot

A VM can read Running to Azure, with Resource Health Available, while its guest sits in emergency mode. What the VM printed to its serial console says why. For someone who may read boot diagnostics, the page follows that serial log while it's open. When the boot stopped short, the header adds "guest in emergency mode" or "guest kernel panicked" beside Azure's Running. The Overview leads with what the serial log shows, quoting the line that says so:

- **The Guest Stopped in Emergency Mode**, or in Maintenance Mode.
- **A Data Disk Never Attached**, when the boot waited for a disk that `/etc/fstab` mounts. Its fix is **Attach the Disk in the Component**. Or someone with root on the VM removes that disk's line from `/etc/fstab`; Planton's shell can't sign in until the boot finishes.
- **The Guest's Kernel Panicked.**
- **The Guest Took Its Network Down**, when the VM agent went silent and the boot log shows the network going down. It names the unit that printed that line, and says when a shell can open again.

**Boot Diagnostics** shows the **Serial Log**, read again every 10 seconds while the page is open, and opens on the line that matters. The screenshot sits in the log's toolbar: the picture on hover, full size on a click. A VM that isn't running has no screenshot, and its serial log keeps what it printed before.

When boot diagnostics is off, the tab says **Boot Diagnostics Is Off for This VM**, with **Turn On in the Component**. Azure starts capturing at the VM's next start or restart, and turning it on changes nothing else.

Reading boot diagnostics is its own permission, because what a machine prints can hold sensitive data. Permission to look at a VM doesn't include it: an Infrastructure Admin, an Auditor or a Release Approver can look at a VM but not read its boot diagnostics.

```bash
planton azure vm boot-log invoice-renderer --env staging
planton azure vm boot-log invoice-renderer --env staging --follow
planton azure vm screenshot invoice-renderer --env staging --save invoice-renderer.png
```

`boot-log` prints the newest 64 KB, or from the byte position `--start` names, and `--follow` keeps reading every 10 seconds. `screenshot` writes the image to the file `--save` names, and never replaces a file unless you add `--force`.

## A Shell Through Azure Bastion

**Connect** opens a shell on a Linux VM in the browser, through the Azure Bastion host that serves the VM's network or a network peered with it. A Windows VM is reached with Remote Desktop through Azure Bastion, in the Azure portal.

Nobody needs an Azure login or an SSH key, and the shell needs no port open to the internet: only Azure Bastion's subnet has to reach the VM's port 22. Planton signs in as the connection's identity, with a Microsoft Entra SSH certificate made for that session alone, and writes nothing to the VM. The shell is an administrator with sudo. It stays open while you look at the page's other tabs.

Before anyone tries, Connect checks each thing the shell needs, names the first one in the way, and offers its fix:

- **A Bastion host in the VM's network**, or in a network peered with it. With none, **Add a Bastion Host Component** starts one: Standard, with native client support on.
- **Bastion Standard or Premium, with native client support on.** Any other SKU serves no native client. Turning native client support on changes the host in place. When Planton deploys the host, the fix opens its component; otherwise the tab says who changes it in Azure.
- **The VM is running.**
- **The VM agent is ready and reporting.** A guest that stopped answering would time a shell out, and a boot stuck in emergency mode lets no shell sign in, so either counts as in the way.
- **Microsoft Entra login is set up on the VM:** the `AADSSHLoginForLinux` extension, installed and Succeeded, and the VM's system-assigned identity. The fixes, **Add the Extension in the Component** and **Turn It On in the Component**, open the component's edit form at the step that adds each. Its **Extensions** step has **Add Microsoft Entra Sign-In**.
- **Planton's connection may sign in to this VM:** its grant holds Virtual Machine Administrator Login's data action, `Microsoft.Compute/virtualMachines/loginAsAdmin/action`. **Open the Connection's Grant** goes to the connection, where applying its grant again adds the action.
- **The security group's rules let `AzureBastionSubnet` reach port 22.** A rule that denies it is named, with its priority. When Planton deploys that security group, the fix opens its component; otherwise the tab says who changes the rule in Azure.

When every check passes, Connect reads **Ready to Connect**, names the Bastion host, and offers **Open Shell**. A [protected environment](/docs/security/authentication-and-authorization#resource-hierarchy) asks why first. Azure publishes no VM's host key, so the first shell records the key the VM presents. A later shell that meets a different key is refused until you choose **Trust the New Key**, and the Access Log keeps that choice. What the terminal showed is recorded, never your keystrokes, and an Organization Owner can replay it from the Access Log. When the shell ends, Connect shows its exit code.

```bash
planton azure vm ssh invoice-renderer --env staging --check
planton azure vm ssh invoice-renderer --env staging
planton azure vm ssh invoice-renderer --env production --reason "renderer stuck on a lock file"
```

`--check` runs the same checks without opening a shell, except two: the VM agent and the security rules. It exits 1 when one fails. When a shell is asked for and the VM doesn't answer on port 22, Planton reads the security rules then, and names the rule in the way or says the guest didn't answer. When a host key changes, the refusal names `--trust-host-key`, which trusts the new key. In a protected environment, `--reason` gives the reason it asks for. The command ends with the shell's own exit code.

## Start, Restart and Stop

The header's buttons are the portal's, offered in the states where Azure takes them. A running VM offers **Restart** and **Stop**. A deallocated one offers **Start**. One powered off without being deallocated offers **Start** and **Stop**. While Azure is starting or deallocating it, the buttons wait until it settles.

- **Start:** Azure allocates a host and boots the VM, and the compute bill starts again. The private address stays; a dynamic public address may change.
- **Restart:** the guest restarts on the same host. Billing and addresses don't change. An open shell ends, and the VM is unreachable until it boots.
- **Stop:** deallocates the VM, as the portal's Stop does. Azure shuts the guest down and releases its host, so the compute bill stops and the disks keep billing. A dynamic public address is released.

Each confirmation says what the act does to the bill and the addresses, from Planton's monthly cost estimate for the component. A protected environment asks why. Once Azure accepts the act, the page reads the VM again and follows it to where it settles. If Azure accepts a start but can't place the VM because the size has no capacity in the zone, the page shows Azure's failure in Azure's words. **Last Act** then names who made the act.

```mermaid
stateDiagram-v2
  state "Stopped (deallocated)" as Deallocated
  state "Stopped, still billing compute" as Stopped
  Running --> Deallocated: Stop
  Deallocated --> Running: Start
  Running --> Running: Restart
  Running --> Stopped: powered off without deallocating
  Stopped --> Deallocated: Stop
  Stopped --> Running: Start
```

None of the three changes what the component declares for the VM. Planton declares no power state, so a stopped VM isn't drift, and the next deploy leaves it as you set it. Planton never powers a VM off without deallocating it, because a powered-off VM still bills compute.

```bash
planton azure vm deallocate invoice-renderer --env staging
planton azure vm start invoice-renderer --env staging
planton azure vm restart invoice-renderer --env production --reason "renderer hung"
```

The commands use `az vm`'s names: `deallocate` is the portal's Stop, and there is no `stop`. Each asks before it acts (`--yes` agrees ahead of time) and returns once Azure accepts the act. Run `planton azure vm show` to see where it settles.

## Resize Through the Component

A VM's size is never a button of its own. **Resize…**, in the **More** menu of the VM page's header, lists every size Azure offers in the VM's region, each with its vCPUs, memory and monthly price from Planton's cost estimate. A size the VM can't take is shown but can't be chosen, with Azure's reason, so nobody learns it from a failed deploy. Before you save, it shows the cost now and after. It also says that a running VM restarts to change size, and that a dynamic public IP address may change. Saving changes the component and opens the deploy it starts.

When an [Infra Stack](/docs/infrastructure/infra-stacks) or a service declares the VM, **Resize…** opens that owner's configuration instead, so the size changes where it is declared. One of a scale set's instances has no **Resize…**: its size is the scale set's.

## A Scale Set

A scale set's header answers "are my instances healthy?" on every tab, such as "2 instances · 1 healthy · 1 unknown".

**Instances** lists each instance in the portal's columns: **Name**, **Computer Name**, **Status**, **Health State**, **Latest Model** where Azure reports it, and **Protection**. Health reads Healthy, Unhealthy or Unknown, with Azure's own sentence on hover. Under a name, Azure's Activity Log says what made the instance, such as "Made by automatic repairs 3m ago". An instance Azure deleted in the last day stays as a Deleted row, with what removed it.

When an instance isn't Healthy, **Instances** explains it once: what Azure will do about it and when, and what Azure answered. Where the probe expects a response body, it shows the body it expects. **Edit the Health Probe** sits beside it. Unknown is not healthy: automatic repairs count Unknown as unhealthy once the grace period ends. A scale set with no health monitor at all, neither the Application Health extension nor a load balancer probe, reads **No Application Health**, with **Add the Extension in the Component**.

- **Health and Repair:** how the scale set learns each instance's health (**Monitor**: the Application Health extension, a load balancer probe, or none) and the probe as the component declares it. Then **Automatic Repairs**, on or off, with the repair action and the grace period. Then each repair Azure made: which instance it replaced with which, and when.
- **Scaling:** the instance count Azure holds the scale set to, the size, zones and fault domains, and what it costs a month. Then the scale-ins and scale-outs from Azure's Activity Log, each with who changed the scale set: a person, the Planton run that applied it at that moment (matched by time, not proof), another application, or Azure itself. An instance created or deleted with no change to the scale set behind it, such as someone deleting one by hand, stands under **Other Instance Changes**, with who made the call.
- **Upgrade Policy:** how a change to the scale set's model reaches its instances (Manual, Automatic or Rolling, with what each means), automatic OS upgrades, the rolling limits, and the latest rolling upgrade with its progress and Azure's message when it faulted.
- **Monitoring:** Azure Monitor's host metrics for the instances together. Each instance's own charts are on its page.

While automatic repairs are on, one of the scale set's instances can be restarted or opened in a shell, but never started or stopped: Azure marks an instance whose health endpoint it can't reach Unhealthy, and repairs replace it.

**Scale…**, a button in the scale set's header, changes the instance count through the component, so the next deploy doesn't undo it. It shows the count now and after, with what the instances' compute costs a month from Planton's cost estimate, and saving opens the deploy it starts. If an instance isn't Healthy when you lower the count, Planton first warns you that Azure, not Planton, picks which instance goes, and Azure doesn't prefer an unhealthy one. **Edit the Health Probe First** sits beside the warning. When an Infra Stack or a service declares the scale set, **Scale…** opens that owner's configuration instead.

```bash
planton azure vm show invoice-workers --env staging
planton azure vm instances invoice-workers --env staging
planton azure vm activity invoice-workers --env staging --days 30
planton azure vm restart invoice-workers --env staging --instance-name invoice-workers_3f9a1c2e
```

`activity` reads the last 7 days unless `--days` says otherwise, up to the 90 Azure keeps. `--instance-name` names one of a Flexible scale set's instances on `show`, `metrics`, `rules`, `boot-log`, `screenshot`, `ssh`, `start`, `restart`, `deallocate` and `access-log`.

## What Planton Never Shows

Planton never asks Azure for a VM's custom data or user data. Azure's answer for a VM's extensions carries their settings, and what an extension reports can carry a script's output; Planton leaves both out of every answer, so they never appear in Planton. `planton azure vm show` lists extensions by name and state alone. A scale set's health probe is shown as its component declares it, never from Azure's copy of the extension's settings. The short-lived links Azure hands back for boot diagnostics are used once inside the read, and never shown or stored.

## Who May Do What

| Act | Who |
|---|---|
| Look at a VM or a scale set | Azure VM Viewer, Azure VM Operator, Developer, Organization Owner, Infrastructure Admin, Auditor, Release Approver |
| Read boot diagnostics (the serial log and the screenshot) | Azure VM Viewer, Azure VM Operator, Developer, Organization Owner |
| Start, restart and stop; open a shell | Azure VM Operator, Developer and Organization Owner, in an unprotected environment; in a protected one, only when the role is granted on that environment itself |

For one of a scale set's instances, your roles on its scale set apply, in the environment of the scale set's component. Grant a role by environment from the environment's **Access** tab, or from the command line:

```bash
planton grant azure-vm-viewer --to sarah@acme.com --env staging
planton grant azure-vm-operator --to team/billing --env production
```

**Access**, in a VM's or a scale set's header in the web console, shows who can **Look**, **Read Boot Diagnostics**, **Power** and **Shell** there, and where each grant was made. **Grant Access** starts granting Azure VM Viewer. Changing a size or an instance count isn't an Azure VM act. It changes the component, so it needs the same role as any other change to that component.

## Give a Coding Agent Its Own Key

When you make a key for a coding agent on the **API Keys** page, choose **A Coding Agent** under "Who will use this key?". From the terminal, pass `--for-agent` to `planton api-key new`, or to `planton sa key create` for a service account's key. On Azure virtual machines and scale sets, such a key can look and read boot diagnostics wherever its holder may. It never starts, restarts or stops a VM, and never opens a shell, whatever its holder's role; the refusal says a person with access can.

A coding agent works through the same `planton azure vm` commands, or through Planton's MCP tools: `find_azure_vms`, `get_azure_vm`, `get_azure_vm_metrics`, `read_azure_vm_boot_log`, `get_azure_vm_scale_set` and `list_azure_vm_access_entries`. All of them only read. When a shell won't open, `get_azure_vm` with `part` set to `connect` tells the agent why, the security rules included, so it can tell you. For a power act or a shell, the agent gives you the command to run.

## Who Did What: the Access Log

Every look, boot diagnostics read, shell and power act you or a coding agent make through Planton is written down before Azure is asked, and so is every replay of a shell's recording. If Planton can't write it down, it doesn't do it. Refusals are written down too. Within 10 minutes, a person's looks at one VM share one line, their serial log reads share another, and their screenshots share a third. A shell's line names the Bastion host it went through. A power act's line names the act and the reason given, and its ID is the correlation ID Azure's Activity Log records for the act, so you can match the two. A line for one of a scale set's instances names the scale set too.

Open **Access Log** in a VM's or a scale set's header for its lines, or **Infrastructure → Access Log** for the whole organization's. Shells and power acts also appear as cards in your organization's activity, for those who read every line.

```bash
planton azure vm access-log invoice-renderer --env staging --act power
planton azure vm access-log invoice-workers --env staging --instance-name invoice-workers_3f9a1c2e --act shell --since 168h
```

`--act` takes `look`, `read-boot-diagnostics`, `shell`, `replay` or `power`. An Organization Owner, an Infrastructure Admin or an Auditor reads every line; anyone else reads their own.

## What Planton Can Do in Your Azure Subscription

The connection's grant holds **Virtual Machines Operations**. Azure grants it on the subscription the connection names, and Planton reads only the VMs and scale sets in its record of the component. On every read, it checks that the one in Azure is the one it deployed.

| What Planton does | Azure actions |
|---|---|
| Reads a VM: its state, agent, maintenance, size, image, identity, extensions by name and state, its disks, and the sizes its region offers | `Microsoft.Compute/virtualMachines/read`, `Microsoft.Compute/virtualMachines/instanceView/read`, `Microsoft.Compute/virtualMachines/extensions/read`, `Microsoft.Compute/disks/read`, `Microsoft.Compute/locations/vmSizes/read`, `Microsoft.Compute/skus/read` |
| Reads a scale set, its instances, its latest rolling upgrade, and its Activity Log | `Microsoft.Compute/virtualMachineScaleSets/read`, `Microsoft.Compute/virtualMachineScaleSets/instanceView/read`, `Microsoft.Compute/virtualMachineScaleSets/virtualMachines/read`, `Microsoft.Compute/virtualMachineScaleSets/virtualMachines/instanceView/read`, `Microsoft.Compute/virtualMachineScaleSets/rollingUpgrades/read`, `Microsoft.Insights/eventtypes/values/Read` |
| Reads a VM's network interfaces and the security rules Azure applies to them | `Microsoft.Network/networkInterfaces/read`, `Microsoft.Network/networkInterfaces/effectiveNetworkSecurityGroups/action`, `Microsoft.Network/locations/operations/read`, `Microsoft.Network/networkSecurityGroups/read`, `Microsoft.Network/publicIPAddresses/read`, `Microsoft.Network/virtualNetworks/subnets/read` |
| Reads Resource Health | `Microsoft.ResourceHealth/availabilityStatuses/read` |
| Reads Azure Monitor's host metrics | `Microsoft.Insights/Metrics/Read`, `Microsoft.Insights/MetricDefinitions/Read` |
| Reads boot diagnostics | `Microsoft.Compute/virtualMachines/retrieveBootDiagnosticsData/action` |
| Opens a person's shell through Azure Bastion | `Microsoft.Network/bastionHosts/read`, `Microsoft.Network/virtualNetworks/read`, and the data action `Microsoft.Compute/virtualMachines/loginAsAdmin/action` |
| Starts, restarts and stops (deallocates) a VM | `Microsoft.Compute/virtualMachines/start/action`, `Microsoft.Compute/virtualMachines/restart/action`, `Microsoft.Compute/virtualMachines/deallocate/action` |

Planton starts, restarts, stops or opens a shell only when a person who may asks. It never changes what the component declares for a VM or a scale set; that goes through the component.

## When Azure Refuses

A refusal from Azure names the action the connection's grant lacks, with **Update the Grant**, where an Organization Owner or an Infrastructure Admin adds Virtual Machines Operations. No Planton role fixes it. If Azure refuses one part, such as Resource Health or the disks, the page names it in its place and shows the rest. If the subscription hasn't registered a resource provider, such as `Microsoft.ResourceHealth`, the page shows the `az provider register` command to run; Planton never registers a provider. When Azure throttles reads in your subscription, the page says so and reads less often.
