# Ubuntu with Entra ID Sign-in

This preset creates a zonal Ubuntu 24.04 LTS VM that people sign in to with their Microsoft Entra ID accounts. It turns on the VM's system-assigned identity and installs the `AADSSHLoginForLinux` extension, which signs the machine in to Entra ID as that identity. Access is then a role assignment, not a shared key: who may sign in, and who gets sudo, is decided in Azure RBAC and revoked there.

## When to Use

- Linux servers a team shares, where handing out and rotating SSH keys is the pain
- Organizations that require Entra ID sign-in, MFA and Conditional Access for server access
- Any VM whose access should end when a person leaves the directory

## Key Configuration Choices

- **`identity: SYSTEM_ASSIGNED`** -- the extension needs it to sign the machine in to Entra ID; without it Azure reports the extension as failed and nobody can sign in with Entra ID
- **`extensions: AADSSHLoginForLinux`** -- publisher `Microsoft.Azure.ActiveDirectory`, version `1.0`. The extension is its own Azure resource on the VM: adding or removing it never touches the machine
- **A break-glass SSH key** -- the admin account and its key stay as the path in when Entra ID is unreachable. Changing the keys later replaces the VM, so pick one you keep
- **Grant access after deploy** -- create an `AzureRoleAssignment` scoped to this VM's `vm_id` output granting `Virtual Machine User Login` (or `Virtual Machine Administrator Login` for sudo) to a person or group. They connect with `az ssh vm -n app-vm -g <resource-group>`
- **Windows** -- the same shape works with type `AADLoginForWindows`, version `2.0`, and RDP with an Entra ID account

## Placeholders to Replace

| Placeholder | Description | Where to Find |
| --- | --- | --- |
| `<azure-region>` | Azure region (must match the NIC's region) | Your regional deployment strategy |
| `<your-resource-group-name>` | Name of the resource group | Azure portal or `AzureResourceGroup` status outputs |
| `<your-network-interface-resource-name>` | Planton metadata name of the `AzureNetworkInterface` | Your NIC resource |
| `<your-break-glass-ssh-public-key>` | An OpenSSH public key kept for emergencies, e.g. `ssh-ed25519 AAAA...` | Your key management |
