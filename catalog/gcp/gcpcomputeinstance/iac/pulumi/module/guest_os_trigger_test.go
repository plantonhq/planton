package module

import (
	"testing"

	gcpcomputeinstancev1alpha1 "github.com/plantonhq/planton/catalog/gcp/gcpcomputeinstance/v1alpha1"
)

func TestDeclaredGuestOsFeatures_NeverNullAndJoinedAsOpenTofuJoinsThem(t *testing.T) {
	unset := &gcpcomputeinstancev1alpha1.GcpComputeInstanceSpec{BootDisk: &gcpcomputeinstancev1alpha1.GcpComputeInstanceBootDisk{}}
	if got := declaredGuestOsFeatures(unset); got != "unset" {
		t.Errorf("no declared features = %q, want unset", got)
	}
	declared := &gcpcomputeinstancev1alpha1.GcpComputeInstanceSpec{BootDisk: &gcpcomputeinstancev1alpha1.GcpComputeInstanceBootDisk{
		GuestOsFeatures: []string{"UEFI_COMPATIBLE", "GVNIC"},
	}}
	if got := declaredGuestOsFeatures(declared); got != "UEFI_COMPATIBLE,GVNIC" {
		t.Errorf("declared features = %q, want them joined in order", got)
	}
	if got := len(guestOsFeaturesOptions(declared)); got != 2 {
		t.Errorf("options = %d, want the ignore and the trigger", got)
	}
}
