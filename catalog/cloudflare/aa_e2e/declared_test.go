package aa_e2e

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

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

// Several test processes may share the account, so a token is a leftover
// only once it was issued longer ago than any lane can run.
func TestOnlyTokensOlderThanAnyLiveLaneAreLeftovers(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	var token laneToken
	if err := json.Unmarshal([]byte(`{"id":"t1","name":"pe2e-x","issued_on":"2026-12-21T22:59:59.123456Z"}`), &token); err != nil {
		t.Fatal(err)
	}
	if !leftover(token.IssuedOn, now) {
		t.Fatal("a 13-hour-old token outlived every lane")
	}
	if leftover(now.Add(-time.Hour).Format(time.RFC3339), now) {
		t.Fatal("an hour-old token may belong to a live lane")
	}
	if leftover("", now) || leftover("not a time", now) {
		t.Fatal("an unreadable issue time is never a leftover")
	}
}

func TestANewTokenIsUsedOnlyAfterConsecutiveAcceptance(t *testing.T) {
	answers := []bool{true, false, true, true, true}
	calls := 0
	a := tokenAcceptance{consecutive: 3, interval: time.Millisecond, timeout: time.Second, verify: func(context.Context) (bool, error) {
		ok := answers[calls]
		calls++
		if !ok {
			return false, errors.New("401 (10000)")
		}
		return true, nil
	}}
	if err := awaitTokenAccepted(context.Background(), "acct", "tok", a); err != nil {
		t.Fatal(err)
	}
	if calls != 5 {
		t.Fatalf("a rejection must restart the streak: %d calls, want 5", calls)
	}
	never := tokenAcceptance{consecutive: 3, interval: time.Millisecond, timeout: 20 * time.Millisecond, verify: func(context.Context) (bool, error) {
		return false, errors.New("401 (10000)")
	}}
	if err := awaitTokenAccepted(context.Background(), "acct", "tok", never); err == nil {
		t.Fatal("a token never accepted must fail the lane")
	}
}

func TestOnlyTheTokenKindProvesWithAVaultHeldToken(t *testing.T) {
	if !vaultHeldKinds["cloudflareaccountapitoken"] {
		t.Fatal("the account API token kind must prove with a dashboard-made token: Cloudflare refuses minted tokens that manage tokens")
	}
	if vaultHeldKinds["cloudflarednsrecord"] {
		t.Fatal("every other kind proves with a minted lane token")
	}
}
