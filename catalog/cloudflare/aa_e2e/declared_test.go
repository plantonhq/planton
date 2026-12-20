package aa_e2e

import (
	"testing"

	"github.com/plantonhq/planton/pkg/iac/actioninventory"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

func TestALaneTokenHoldsTheHeldGroupsAtTheirScopes(t *testing.T) {
	inventory := &actioninventory.GroupInventory{Groups: []actioninventory.PermissionGroup{
		{ID: "r2w", Name: "Workers R2 Storage Write", Scopes: []string{scopeAccount}},
		{ID: "dnsw", Name: "DNS Write", Scopes: []string{scopeZone}},
	}}
	groups := []permissions.Group{
		{Key: "ManageBucket", Permissions: []string{"Workers R2 Storage Write@" + scopeAccount}},
		{Key: "ManageRecords", Permissions: []string{"DNS Write@" + scopeZone}},
	}
	policies, err := tokenPolicies(groups, inventory, "acct1")
	if err != nil {
		t.Fatal(err)
	}
	if len(policies) != 2 {
		t.Fatalf("got %d policies, want one per scope", len(policies))
	}
	if policies[0].PermissionGroups[0]["id"] != "r2w" || policies[0].Resources["com.cloudflare.api.account.acct1"] != "*" {
		t.Fatalf("account policy %+v", policies[0])
	}
	zone, ok := policies[1].Resources["com.cloudflare.api.account.acct1"].(map[string]string)
	if !ok || zone[scopeZone+".*"] != "*" || policies[1].PermissionGroups[0]["id"] != "dnsw" {
		t.Fatalf("zone policy %+v", policies[1])
	}
}

func TestAGroupTheInventoryLacksIsRefused(t *testing.T) {
	inventory := &actioninventory.GroupInventory{}
	groups := []permissions.Group{{Key: "X", Permissions: []string{"Made Up@" + scopeAccount}}}
	if _, err := tokenPolicies(groups, inventory, "acct1"); err == nil {
		t.Fatal("a group Cloudflare's inventory lacks must be refused before minting")
	}
}
