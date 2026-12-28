---
title: Working in an Azure Virtual Machine Through Planton
description: An Azure virtual machine Planton deployed (an AzureVirtualMachine component), read without an Azure login. Covers its power state, the VM agent and when it last reported, Resource Health, its network interfaces and the security rules Azure applies to them, its disks, Azure Monitor's host metrics, boot diagnostics (the serial log and the screenshot), a person's shell through Azure Bastion and why one won't open, starting, restarting and stopping it, its size, who may look, read, power it and open a shell, the MCP tools, and what a refusal means. Read when someone asks whether an Azure VM is up, why it stopped answering, why it won't boot, what reaches it on a port, how busy it is, or how to get a shell on it.
---

# Working in an Azure Virtual Machine Through Planton

A person asks whether an Azure VM is up, why it stopped answering, why it won't boot, what can reach it on a port, or how busy it is. Planton answers without an Azure login: through `planton azure-vm` on the CLI arm, through the platform's Azure VM tools on the platform-tools arm. Each look and each read of boot diagnostics is judged in the environment of the component that deploys the VM and written to the organization's Access Log before Azure is asked. This reference is the craft; `cloud.exploration.md` holds the read-only and consent rules every read here obeys.

## Name the VM once

A VM is named by the AzureVirtualMachine infra component that deploys it.

- `<slug> --env <env>`, or `-r AzureVirtualMachine/<slug> --env <env>`.
- The whole `-r <org>/<env>/AzureVirtualMachine/<slug>`, or the component's id. In a script, write the whole form.

An environment left out is found among those the component lives in. On the platform-tools arm, `find_azure_vms` lists the VMs; `get_azure_vm` takes `org`, `env` and `slug`, and `part` (overview, network or disks); `get_azure_vm_metrics` reads the charts and `read_azure_vm_boot_log` the serial log.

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

## Who may look and read

- Azure VM Viewer looks and reads boot diagnostics; Azure VM Operator also starts, restarts, stops and opens a shell; a Developer seat in the component's environment does all of it; an Infrastructure Admin seat looks; the Owner, the Auditor and the Release Approver read everything there by class. A grant on the organization powers a VM and opens a shell outside protected environments only.
- A coding agent looks and reads boot diagnostics wherever its person may, never starts, restarts, stops or opens a shell, and changes the size, image, disks, extensions and boot diagnostics only through the component, as every deploy is judged.
- Every look, read and act is a line in the organization's Access Log; a person following one VM's serial log is one line for ten minutes, and a screenshot is a line of its own.

## When Azure refuses

"Azure refused … Microsoft.Compute/virtualMachines/read" (or another action the answer names: the instance view, the disks, the network interfaces, `effectiveNetworkSecurityGroups/action`, `Microsoft.Insights/Metrics/Read`, `retrieveBootDiagnosticsData/action`, `start/action`, `restart/action`, `deallocate/action`, `Microsoft.Compute/skus/read`) means the connection's grant lacks Virtual Machines Operations: an Owner or Infrastructure Admin updates the connection's grant. No Planton role fixes it. A part Azure refused on its own is named while the rest still reads. Resource Health in a subscription that hasn't registered `Microsoft.ResourceHealth` is said in Azure's words with `az provider register --namespace Microsoft.ResourceHealth`; the subscription's owner registers it once, and Planton never registers a provider. Azure throttling the subscription's reads is said; ask again shortly.
