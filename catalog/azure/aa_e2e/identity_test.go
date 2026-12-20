package aa_e2e

import (
	"reflect"
	"testing"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

func TestTheLaneRoleHoldsTheHeldGroupsActionsAndDataActions(t *testing.T) {
	manifest := &permissionsv1.CatalogKindPermissions{Spec: &permissionsv1.CatalogKindPermissionsSpec{Azure: &permissionsv1.AzurePermissions{
		Groups: []*permissionsv1.AzureActionGroup{
			{Purpose: "ManageAccount", Actions: []string{"Microsoft.Storage/storageAccounts/write", "Microsoft.Storage/storageAccounts/read"}},
			{Purpose: "ReadBlobs", DataActions: []string{"Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read"}},
			{Purpose: "UseKey", Actions: []string{"Microsoft.KeyVault/vaults/read"},
				Condition: &permissionsv1.PermissionCondition{SpecFieldSet: "customer_managed_key"}},
		},
	}}}
	actions, dataActions := roleActions(manifest, permissions.HeldGroups(manifest, []map[string]interface{}{{}}))
	if !reflect.DeepEqual(actions, []string{"Microsoft.Storage/storageAccounts/write", "Microsoft.Storage/storageAccounts/read"}) {
		t.Fatalf("actions %v", actions)
	}
	if !reflect.DeepEqual(dataActions, []string{"Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read"}) {
		t.Fatalf("data actions %v", dataActions)
	}
}

func TestALaneRoleIsAddressedByAStableGUID(t *testing.T) {
	a, b := deterministicGUID("pe2e-1/role"), deterministicGUID("pe2e-1/role")
	if a != b || len(a) != 36 || a[14] != '4' {
		t.Fatalf("guid %q / %q", a, b)
	}
}
