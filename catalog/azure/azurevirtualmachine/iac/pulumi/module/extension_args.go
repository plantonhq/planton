package module

import (
	azurevirtualmachinev1alpha1 "github.com/plantonhq/planton/catalog/azure/azurevirtualmachine/v1alpha1"
	"github.com/pulumi/pulumi-azure/sdk/v6/go/azure/compute"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// buildExtensionArgs maps one spec extension onto the VM's extension
// resource. protected_settings is secret material Azure never returns; it is
// sent as a Pulumi secret, and a change re-sends it in place.
func buildExtensionArgs(locals *Locals, vmId pulumi.StringOutput, extension *azurevirtualmachinev1alpha1.AzureVirtualMachineExtension) *compute.ExtensionArgs {
	args := &compute.ExtensionArgs{
		Name:               pulumi.String(extension.Name),
		VirtualMachineId:   vmId,
		Publisher:          pulumi.String(extension.Publisher),
		Type:               pulumi.String(extension.Type),
		TypeHandlerVersion: pulumi.String(extension.TypeHandlerVersion),
		// Presence-guarded true-default optional bool: unset means true.
		AutoUpgradeMinorVersion:   pulumi.Bool(extension.AutoUpgradeMinorVersionEnabled == nil || extension.GetAutoUpgradeMinorVersionEnabled()),
		AutomaticUpgradeEnabled:   pulumi.Bool(extension.AutomaticUpgradeEnabled),
		FailureSuppressionEnabled: pulumi.Bool(extension.FailureSuppressionEnabled),
		Tags:                      pulumi.ToStringMap(extensionTags(locals, extension)),
	}
	if extension.Settings != "" {
		args.Settings = pulumi.StringPtr(extension.Settings)
	}
	if extension.ProtectedSettings != "" {
		args.ProtectedSettings = pulumi.ToSecret(pulumi.String(extension.ProtectedSettings)).(pulumi.StringOutput)
	}
	if keyVault := extension.ProtectedSettingsFromKeyVault; keyVault != nil {
		args.ProtectedSettingsFromKeyVault = compute.ExtensionProtectedSettingsFromKeyVaultArgs{
			SecretUrl:     pulumi.String(keyVault.SecretUrl),
			SourceVaultId: pulumi.String(keyVault.SourceVaultId.GetValue()),
		}
	}
	if len(extension.ProvisionAfterExtensions) > 0 {
		args.ProvisionAfterExtensions = pulumi.ToStringArray(extension.ProvisionAfterExtensions)
	}
	return args
}

// extensionTags is the extension's own tags with Planton's identity tags laid
// over them (an identity key always wins), mirroring the Terraform module's
// merge order. The VM's own tags are not copied onto its extensions.
func extensionTags(locals *Locals, extension *azurevirtualmachinev1alpha1.AzureVirtualMachineExtension) map[string]string {
	tags := map[string]string{}
	for k, v := range extension.Tags {
		tags[k] = v
	}
	for k, v := range locals.IdentityTags {
		tags[k] = v
	}
	return tags
}
