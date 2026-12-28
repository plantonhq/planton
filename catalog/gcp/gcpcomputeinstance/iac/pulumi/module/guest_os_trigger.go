package module

import (
	"strings"

	gcpcomputeinstancev1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpcomputeinstance/v1alpha1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// guestOsFeaturesOptions keep a change in a public image's own guest OS
// features out of the VM's next deploy, while a real edit of the declared
// features still replaces it.
//
// Google merges a declared list with the image's features when it creates
// the boot disk, and an image's set grows between releases (debian-12 added
// SUSPEND_SAFE_FPR), so the stored list stops matching any list declared
// before it. The provider compares that list with replace-on-change
// semantics, so every later deploy would replace the VM. The instance
// therefore ignores the stored list, and the replacement trigger carries what
// the spec declares instead. A replacement is created from the program's
// inputs, so the new VM is created with the declared list. The same tracker
// is terraform_data.guest_os_features in the OpenTofu module.
//
// The trigger is never null ("unset" when no feature is declared): the
// engine treats a null trigger as no trigger. A VM deployed before the
// trigger existed has none recorded, and a trigger new to a resource
// replaces nothing.
func guestOsFeaturesOptions(spec *gcpcomputeinstancev1alpha1.GcpComputeInstanceSpec) []pulumi.ResourceOption {
	return []pulumi.ResourceOption{
		pulumi.IgnoreChanges([]string{"bootDisk.guestOsFeatures"}),
		pulumi.ReplacementTrigger(pulumi.String(declaredGuestOsFeatures(spec))),
	}
}

// declaredGuestOsFeatures is the spec's guest OS features as the trigger
// holds them, joined as the OpenTofu module joins them.
func declaredGuestOsFeatures(spec *gcpcomputeinstancev1alpha1.GcpComputeInstanceSpec) string {
	features := spec.GetBootDisk().GetGuestOsFeatures()
	if len(features) == 0 {
		return "unset"
	}
	return strings.Join(features, ",")
}
