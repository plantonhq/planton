---
title: Working in an Azure Virtual Machine Through Planton
description: An Azure virtual machine (an AzureVirtualMachine component) or virtual machine scale set (an AzureVirtualMachineScaleSet) Planton deployed, read without an Azure login. Covers a VM's power state, the VM agent and when it last reported, Resource Health, its network interfaces and the security rules Azure applies to them, its disks, Azure Monitor's host metrics, boot diagnostics (the serial log and the screenshot), a person's shell through Azure Bastion and why one won't open, starting, restarting and stopping it, its size, a scale set's instances and their application health, its automatic repairs, upgrade policy and the repairs and scale-ins Azure made, its instance count, the Access Log, the MCP tools, who may do what (Azure VM Viewer, Azure VM Operator, Developer, the protected edge, the agent rule, granting a role), and what a refusal means. Read when someone asks whether an Azure VM is up, why it stopped answering, why it won't boot, what reaches it on a port, how busy it is, how to get a shell on it, whether a scale set's instances are healthy or why an instance was replaced, who did what to a VM, or who may do what on one.
---

# Working in an Azure Virtual Machine Through Planton

A person asks whether an Azure VM is up, why it stopped answering, why it won't boot, what can reach it on a port, how busy it is, whether a scale set's instances are healthy, or why one was replaced. Planton answers without an Azure login: through `planton azure-vm` on the CLI arm, through the platform's Azure VM tools on the platform-tools arm. Each look and each read of boot diagnostics is judged in the environment of the component that deploys the VM and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the VM once

A VM is named by the AzureVirtualMachine infra component that deploys it, a scale set by its AzureVirtualMachineScaleSet component.

- `<slug> --env <env>`, or `-r AzureVirtualMachine/<slug> --env <env>`. A bare slug is a VM, or a scale set when no VM has it; it means a scale set on `instances` and `activity`.
- One of a scale set's Flexible instances by the scale set and the instance's name: `quote-pdf-workers --instance-name quote-pdf-workers_f7ae8025 --env dev`. It is read and acted on only while Azure says it belongs to the scale set, and judged as the scale set.
- The whole `-r <org>/<env>/AzureVirtualMachine/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_vms` lists VMs and scale sets, each row with its `kind`; `get_azure_vm` takes `org`, `env` and `slug`, plus `instance` for a scale set's instance, and `part` (overview, network, disks or connect); `get_azure_vm_metrics` reads the charts (a scale set's slug charts all its instances together), `read_azure_vm_boot_log` the serial log, `get_azure_vm_scale_set` a scale set (`part`: overview, instances, health, upgrades or activity), and `list_azure_vm_access_entries` the Access Log.

A component not deployed yet or torn down is said so, and Azure isn't asked. A VM deleted outside Planton is said so; one deleted and made again under the same name keeps its name and ARM id but not its vmId, and reads as recreated outside Planton until its component is deployed again.

## Look: is it up?

```bash
planton azure-vm show quote-pdf-renderer --env dev
planton azure-vm rules -r AzureVirtualMachine/quote-pdf-renderer --env dev
planton azure-vm metrics quote-pdf-renderer --env dev --range 1d
```

- `show` answers in Azure's own words: the power state as the portal says it (Running, Stopped, Stopped (deallocated), Starting, Deallocating), the provisioning state when it isn't Succeeded, and any warning or error Azure attached. Then the VM agent and **when it last reported**: Azure keeps the agent's last report, so a guest that stopped answering can read Ready for minutes, and the report's age tells a stale Ready from a live one. Then Resource Health (Available, Unavailable, Degraded, Unknown) with Azure's title, summary and recommended actions, the size with its vCPUs and memory, the image, zone, addresses, network interfaces with the security groups on each and on its subnet, the disks, and the extensions by name and state (never their settings or what they report). Planton's record of the last apply sits beside the live answer, never over it: a dynamic public address changes when the VM is deallocated and started.
- **Stopped is not deallocated.** A VM the guest shut down reads Stopped and still bills for compute; Stopped (deallocated) doesn't. Power is below; a size change goes through the component.
- `rules` prints the security rules Azure applies to each network interface now, from the groups on the interface and on its subnet, Azure's default rules among them, by priority. Azure computes them only for a running VM, and the read can take tens of seconds.
- `metrics` (`--range 1h|6h|12h|1d|7d|30d`, 1h by default) prints Azure Monitor's host metrics: CPU, available memory, network, disk bytes and operations, VM availability, and CPU credits on a B-series size, from the VM's creation. Disk space inside the guest needs the Azure Monitor agent and isn't there.

Planton stores no metrics: each answer is read live. `-o json` writes the answers whole.

## Read: why won't it boot?

```bash
planton azure-vm boot-log quote-pdf-renderer --env dev
planton azure-vm boot-log quote-pdf-renderer --env dev --follow
planton azure-vm screenshot quote-pdf-renderer --env dev --save quote-pdf-renderer.png
```

- `boot-log` prints what the VM printed to its serial console, from boot diagnostics, as readable text: the newest 64 KB, or from `--start` (a previous answer's next), and `--follow` keeps reading every 10 seconds. When the agent and Resource Health both say all is well but the VM doesn't answer, the serial log is what tells the truth: an emergency-mode prompt, a kernel panic, a network that never came up.
- `screenshot` saves the VM's display as an image (it never replaces a file unless `--force`).
- "Boot diagnostics is off" means the component doesn't turn it on: set its boot diagnostics and deploy (it turns on in place, with no reboot). "Nothing written yet" means it is on but the VM hasn't booted since. A VM that isn't running has no screenshot; its serial log keeps what it printed.
- Reading boot diagnostics is its own act, because what a machine prints can hold data: looking never covers it.

## Get in: a person's shell

```bash
planton azure-vm ssh quote-pdf-renderer --env dev --check
planton azure-vm ssh quote-pdf-renderer --env dev
```

- A person opens a shell through the Azure Bastion host that serves the VM's network (or one peered with it), with no Azure login, SSH key or open port: Planton signs in as the connection's identity with a Microsoft Entra SSH certificate made for that session, and writes nothing to the VM. The shell is an administrator, and the command ends with the shell's own exit code. The console's Connect tab does the same.
- **You never open a shell; read why one won't open.** `--check` (or `get_azure_vm` with `part` connect on the platform-tools arm) names the first thing in the way and who fixes it: the VM not running; `AADSSHLoginForLinux` or the VM's system-assigned identity missing (added in the component); no Bastion host in the network, the Developer or Basic SKU, or native client support off (Bastion Standard, about $212 a month for a network, with native client on); the connection's grant lacking the sign-in data action `Microsoft.Compute/virtualMachines/loginAsAdmin/action` (whoever manages the connection applies its grant again); a security rule keeping the Bastion subnet from port 22, named with its priority. Tell your person that, and leave the shell to them.
- Azure publishes no VM's host key: the first shell records the one the VM presents, and a later one is refused when it differs, until the person trusts the new key (`--trust-host-key`), a choice the Access Log keeps.
- A protected environment asks the person why (`--reason`). Every shell is a line in the Access Log before Azure is asked, with its recording (what the terminal showed, never keystrokes), the Bastion host it went through and the Linux user Azure signed in.

## Power and size

```bash
planton azure-vm deallocate quote-pdf-renderer --env dev
planton azure-vm start quote-pdf-renderer --env dev
planton azure-vm restart -r acme/prod/AzureVirtualMachine/quote-pdf-renderer --reason "quote PDFs failing"
```

- The commands are `az vm`'s: `start`, `restart` and `deallocate`. **Deallocate is the portal's Stop**: Azure releases the host, so compute stops billing and the disks keep billing. There is no `stop`, because `az vm stop` powers the VM off and keeps the compute bill; a VM in that state is ended with `deallocate`.
- **You never start, restart or stop a VM.** Name the command and let your person run it. Each asks first (`--yes` agrees ahead), a protected environment asks why (`--reason`), and each is a line in the Access Log before Azure is asked, kept in Azure's Activity Log under the same id. The command returns once Azure accepted the act; `planton azure-vm show` follows it to where it settles, and a start Azure accepts and then can't place (no capacity for the size in the zone) shows there as Failed, in Azure's words.
- None changes what the VM declares, so a stopped VM isn't drift and its next deploy leaves it stopped.
- **A size changes through the component**: its `size` field, deployed as every change is (the console's Resize lists the sizes Azure offers in the region with their monthly price, and greys the ones the VM can't take with Azure's reason). A running VM restarts to change size, and a dynamic public address may change.

## A scale set: are its instances healthy?

```bash
planton azure-vm instances quote-pdf-workers --env dev
planton azure-vm activity quote-pdf-workers --env dev --days 7
planton azure-vm show quote-pdf-workers --env dev
```

- `instances` lists each instance with its power state and its application health in Azure's own words ("The VM is reporting itself as healthy", "The VM health is unknown"), whether it runs the latest model where Azure says, and its protection; then how the scale set monitors health (the Application Health extension, a load balancer probe, or nothing) and whether automatic repairs are on. A Flexible instance is a virtual machine of its own: every VM verb reads it with `--instance-name`.
- **Unknown is not healthy.** The Application Health extension reads Unknown when the app's answer says neither healthy nor unhealthy (a 200 with no body, for its rich health states), and automatic repairs treat Unknown as unhealthy once the grace period ends: they replace the instance, and the replacement reads Unknown again until the probe answers `{"ApplicationHealthState":"Healthy"}`. The probe is the component's `extensions` entry; its fix goes through the component.
- `activity` prints what Azure did to the instances, newest first, from Azure's activity log (90 days; `--days` up to 90, 7 by default): each repair and the instance it replaced, and the instances created or deleted after a change to the scale set, with who changed it: a person by their handle, an application that changed it while a Planton run applied the scale set as that run ("divya's run"), any other application as "an Azure application" (its object id is in `-o json`), and Azure itself for a repair. A change Planton's connection made names the Planton change that applied at that moment, as a match by time, never as proof. An instance created or deleted with no scale set change behind it (someone deleting one by hand, or Azure replacing one on its own) reads as that, with whoever made the call ("Deleted by james", "Created by Azure"), never as a scale-in.
- `show` on a scale set prints its size, capacity, zones, health monitor, automatic repairs, upgrade policy (Manual, Automatic or Rolling) and its latest rolling upgrade, and what it costs a month.
- **A scale set's instance is restarted, not stopped, while automatic repairs are on.** Azure marks an instance whose health endpoint can't be reached Unhealthy and repairs replace it, so Start and Stop on one are refused then; `restart` still works. Change the instance count instead.
- **The instance count changes through the component** (its `instances` field, the console's Scale…). Azure, not Planton, picks which instance a scale-in removes, and its policy doesn't prefer an unhealthy one: on Northmere it removed the healthy instance and kept the unknown one.

## Who may do what

Each act is its own permission on Azure VMs, held in an environment, for VMs and scale sets alike: **look** (a VM's state, health, network, disks and charts; a scale set's instances, health, repairs, upgrades and activity), **Read Boot Diagnostics**, **Power** (start, restart, stop) and **shell**.

| Role | Look | Read Boot Diagnostics | Power | Shell |
|---|---|---|---|---|
| Azure VM Viewer | Yes | Yes | | |
| Azure VM Operator | Yes | Yes | Yes | Yes |
| Developer | Yes | Yes | Yes | Yes |
| Organization Owner | Yes | Yes | Yes | Yes |
| Infrastructure Admin, Auditor, Release Approver | Yes | | | |

- **A protected environment stops organization-wide Power and shells.** A role granted on the organization still looks and reads boot diagnostics there, but powers a VM and opens a shell only when it is granted on that environment itself, and the person is asked why.
- **A key made for a coding agent** looks and reads boot diagnostics wherever its holder may, and never starts, restarts, stops or opens a shell. A refusal says so; do not look for another way in.
- **A size or instance count change** asks what any change to the component asks (update on the infra component), not an Azure VM role.
- **Granting a role** is the person's (an Access Admin or an Organization Owner). Give them the command, which shows the role's rules and asks before it saves:

  ```bash
  planton grant azure-vm-viewer --to priya@acme.com --env staging
  planton grant azure-vm-operator --to team/integrations --env staging
  ```

  Without `--env` the grant covers the whole organization, which a protected environment stops for Power and shells. In the console, a person grants these roles from Grant Access on the environment's Access tab or on a member's page.

## Who did what: the Access Log

```bash
planton azure-vm access-log quote-pdf-renderer --env dev --act power
planton azure-vm access-log quote-pdf-workers --instance-name quote-pdf-workers_f7ae8025 --env dev --act shell
```

Every look, read and act is a line in the organization's Access Log before Azure is asked; a person following one VM's serial log is one line for ten minutes, and a screenshot is a line of its own. A power act's line id is the correlation id Azure's own Activity Log keeps it under. A line on one of a scale set's instances names the scale set, and `--instance-name` (the tool's `instance`) is answered by the server, so every page comes back full. On the platform-tools arm, `list_azure_vm_access_entries` reads the same lines.

## When Azure refuses

"Azure refused … Microsoft.Compute/virtualMachines/read" (or another action the answer names: the instance view, the disks, the network interfaces, `effectiveNetworkSecurityGroups/action`, `Microsoft.Insights/Metrics/Read`, `retrieveBootDiagnosticsData/action`, `start/action`, `restart/action`, `deallocate/action`, `Microsoft.Compute/skus/read`, a scale set's `Microsoft.Compute/virtualMachineScaleSets/read` and its instances' and rolling upgrade's reads, `Microsoft.Insights/eventtypes/values/Read` for its activity) means the connection's grant lacks Virtual Machines Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own is named while the rest still reads. Resource Health in a subscription that hasn't registered `Microsoft.ResourceHealth` is said in Azure's words with `az provider register --namespace Microsoft.ResourceHealth`; the subscription's owner registers it once, and Planton never registers a provider. Azure throttling the subscription's reads is said; ask again shortly.
