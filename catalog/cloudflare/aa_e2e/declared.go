package aa_e2e

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
	"github.com/plantonhq/planton/pkg/iac/actioninventory"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// identityDeclared is the Cloudflare declared identity: an account API token
// minted for the lane from exactly the permission groups the kind's
// iac/permissions.yaml names for the scenario (provider.DeclaredGroups), each
// at its scope in the test account, and revoked after the lane. The harness's
// own token holds Account API Tokens Write, which is what minting needs.
const identityDeclared = "declared"

// laneTokenPrefix names every lane token, so a killed run's leftovers are
// found and revoked (CleanLaneIdentities).
const laneTokenPrefix = "pe2e-"

const (
	scopeAccount = "com.cloudflare.api.account"
	scopeZone    = "com.cloudflare.api.account.zone"
)

// vaultHeldKinds prove with a token made by hand in the dashboard and held in
// the vault, never one the harness mints: Cloudflare refuses to let a token
// minted through the API manage other tokens (400, code 1001, "sub-token is
// not allowed to have permissions to manage other tokens"), and managing
// tokens is exactly what these kinds do.
var vaultHeldKinds = map[string]bool{
	"cloudflareaccountapitoken": true,
}

func (h *Harness) provisionDeclared(ctx context.Context, tc *provider.KindTestContext) (string, func(), error) {
	if vaultHeldKinds[tc.Kind] {
		return provisionVaultHeld(tc)
	}
	groups, err := provider.DeclaredGroups(ctx, tc)
	if err != nil {
		return "", nil, err
	}
	inventory, err := actioninventory.LoadCloudflare(filepath.Join(tc.RepoRoot, "pkg", "iac", "actioninventory"))
	if err != nil {
		return "", nil, errors.Wrap(err, "loading Cloudflare's permission-group inventory")
	}
	policies, err := tokenPolicies(groups, inventory, h.client.AccountID())
	if err != nil {
		return "", nil, err
	}
	name := laneTokenName(tc)
	id, value, err := h.client.createToken(ctx, name, policies)
	if err != nil {
		return "", nil, err
	}
	revoke := func() { _ = h.client.deleteToken(context.Background(), id) }
	if err := awaitTokenAccepted(ctx, h.client.AccountID(), value, tokenAcceptance{}); err != nil {
		revoke()
		return "", nil, err
	}
	body, err := json.Marshal(map[string]interface{}{"authScheme": "api_token", "apiToken": value})
	if err != nil {
		revoke()
		return "", nil, err
	}
	dir, err := os.MkdirTemp("", "planton-e2e-cloudflare-identity-")
	if err != nil {
		revoke()
		return "", nil, err
	}
	path := filepath.Join(dir, "provider-config.yaml")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		os.RemoveAll(dir)
		revoke()
		return "", nil, err
	}
	return path, func() {
		os.RemoveAll(dir)
		// A token left behind is a standing grant on the test account, so
		// a failed revoke fails the lane rather than passing silently.
		if err := h.client.deleteToken(context.Background(), id); err != nil {
			msg := fmt.Sprintf("the lane's token %s (%s) was not revoked: %v", name, id, err)
			if tc.T != nil {
				tc.T.Errorf("%s", msg)
			} else {
				fmt.Fprintln(os.Stderr, msg)
			}
		}
	}, nil
}

// tokenPolicy is one policy of an account token: permission groups over a
// set of resources.
type tokenPolicy struct {
	Effect           string                 `json:"effect"`
	PermissionGroups []map[string]string    `json:"permission_groups"`
	Resources        map[string]interface{} `json:"resources"`
}

// tokenPolicies turns the held groups (each permission a "<name>@<scope>"
// pair, as permissions.Groups spells Cloudflare's) into one policy per scope,
// each group resolved to its id through the committed inventory.
func tokenPolicies(groups []permissions.Group, inventory *actioninventory.GroupInventory, accountID string) ([]tokenPolicy, error) {
	byScope := map[string][]map[string]string{}
	for _, g := range groups {
		for _, permission := range g.Permissions {
			name, scope, ok := strings.Cut(permission, "@")
			if !ok {
				return nil, errors.Errorf("group %s: %q is not a Cloudflare permission group", g.Key, permission)
			}
			id := groupID(inventory, name, scope)
			if id == "" {
				return nil, errors.Errorf("group %s: Cloudflare's inventory has no %q at %s", g.Key, name, scope)
			}
			byScope[scope] = append(byScope[scope], map[string]string{"id": id})
		}
	}
	account := scopeAccount + "." + accountID
	var policies []tokenPolicy
	if ids := byScope[scopeAccount]; len(ids) > 0 {
		policies = append(policies, tokenPolicy{Effect: "allow", PermissionGroups: ids, Resources: map[string]interface{}{account: "*"}})
	}
	if ids := byScope[scopeZone]; len(ids) > 0 {
		policies = append(policies, tokenPolicy{Effect: "allow", PermissionGroups: ids,
			Resources: map[string]interface{}{account: map[string]string{scopeZone + ".*": "*"}}})
	}
	for scope := range byScope {
		if scope != scopeAccount && scope != scopeZone {
			return nil, errors.Errorf("a lane token cannot be minted at scope %s (only %s and %s)", scope, scopeAccount, scopeZone)
		}
	}
	return policies, nil
}

func groupID(inventory *actioninventory.GroupInventory, name, scope string) string {
	for _, g := range inventory.Groups {
		if g.Name != name {
			continue
		}
		for _, s := range g.Scopes {
			if s == scope {
				return g.ID
			}
		}
	}
	return ""
}

func laneTokenName(tc *provider.KindTestContext) string {
	sum := sha256.Sum256([]byte(tc.RunID + "/" + tc.Kind + "/" + tc.ManifestPath + "/" + tc.Engine))
	return laneTokenPrefix + hex.EncodeToString(sum[:])[:16]
}

// createToken mints an account token and returns its id and secret value.
func (c *Client) createToken(ctx context.Context, name string, policies []tokenPolicy) (string, string, error) {
	body, err := json.Marshal(map[string]interface{}{"name": name, "policies": policies})
	if err != nil {
		return "", "", err
	}
	var created struct {
		Success bool `json:"success"`
		Result  struct {
			ID    string `json:"id"`
			Value string `json:"value"`
		} `json:"result"`
		Errors json.RawMessage `json:"errors"`
	}
	if err := c.send(ctx, http.MethodPost, fmt.Sprintf("accounts/%s/tokens", c.accountID), body, &created); err != nil {
		return "", "", errors.Wrap(err, "minting the lane's account token")
	}
	if !created.Success || created.Result.Value == "" {
		return "", "", errors.Errorf("minting the lane's account token: Cloudflare answered %s", created.Errors)
	}
	return created.Result.ID, created.Result.Value, nil
}

func (c *Client) deleteToken(ctx context.Context, id string) error {
	return c.send(ctx, http.MethodDelete, fmt.Sprintf("accounts/%s/tokens/%s", c.accountID, id), nil, nil)
}

// laneToken is a lane token as the account's token list shows it.
type laneToken struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IssuedOn string `json:"issued_on"`
}

// listLaneTokens returns every lane token in the account.
func (c *Client) listLaneTokens(ctx context.Context) ([]laneToken, error) {
	var listed struct {
		Result []laneToken `json:"result"`
	}
	if err := c.send(ctx, http.MethodGet, fmt.Sprintf("accounts/%s/tokens?per_page=100", c.accountID), nil, &listed); err != nil {
		return nil, err
	}
	var tokens []laneToken
	for _, t := range listed.Result {
		if strings.HasPrefix(t.Name, laneTokenPrefix) {
			tokens = append(tokens, t)
		}
	}
	return tokens, nil
}

// laneIdentityMaxAge is how long a lane's token can legitimately live: a
// prove run's whole go test timeout is 10 hours. Only older tokens are
// leftovers, since several test processes (a prover, a compile check, a
// second session) can share one account at once.
const laneIdentityMaxAge = 12 * time.Hour

// leftover reports whether a token issued at the given RFC 3339 time is
// older than any live lane could be. An unreadable time is never a leftover.
func leftover(issuedOn string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, issuedOn)
	return err == nil && now.Sub(at) > laneIdentityMaxAge
}

// CleanLaneIdentities revokes the lane tokens killed runs left: those issued
// more than laneIdentityMaxAge ago. A younger one may belong to a lane
// another test process is running now.
func (h *Harness) CleanLaneIdentities(ctx context.Context) error {
	tokens, err := h.client.listLaneTokens(ctx)
	if err != nil {
		return errors.Wrap(err, "listing account tokens for lane leftovers")
	}
	now := time.Now()
	for _, t := range tokens {
		if !leftover(t.IssuedOn, now) {
			continue
		}
		fmt.Printf("  [cloudflare] revoking lane token %s left by an earlier run\n", t.ID)
		if err := h.client.deleteToken(ctx, t.ID); err != nil {
			fmt.Printf("  [cloudflare] could not revoke lane token %s: %v\n", t.ID, err)
		}
	}
	return nil
}

func (c *Client) send(ctx context.Context, method, path string, body []byte, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, method, fmt.Sprintf("%s/%s", apiBaseURL, path), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.Wrapf(err, "%s %s", method, path)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return errors.Errorf("%s %s: %d %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// tokenAcceptance is how long a new token is watched before a lane uses it.
// A just-minted Cloudflare token is not accepted everywhere at once: a lane
// that used one at once got 401 (10000) on one call and success on the
// next, with the same groups. So a token is used only after several
// consecutive verify calls, spaced apart, all accept it.
type tokenAcceptance struct {
	consecutive int
	interval    time.Duration
	timeout     time.Duration
	verify      func(ctx context.Context) (bool, error)
}

func (a tokenAcceptance) withDefaults(accountID, value string) tokenAcceptance {
	if a.consecutive == 0 {
		a.consecutive = 3
	}
	if a.interval == 0 {
		a.interval = 5 * time.Second
	}
	if a.timeout == 0 {
		a.timeout = 3 * time.Minute
	}
	if a.verify == nil {
		a.verify = func(ctx context.Context) (bool, error) { return verifyToken(ctx, accountID, value) }
	}
	return a
}

// awaitTokenAccepted returns once the token has been accepted by the given
// number of consecutive verify calls, or fails after the timeout.
func awaitTokenAccepted(ctx context.Context, accountID, value string, a tokenAcceptance) error {
	a = a.withDefaults(accountID, value)
	deadline := time.Now().Add(a.timeout)
	streak := 0
	var last error
	for {
		ok, err := a.verify(ctx)
		if ok {
			streak++
			if streak >= a.consecutive {
				return nil
			}
		} else {
			streak = 0
			last = err
		}
		if time.Now().After(deadline) {
			return errors.Errorf("the lane's new token was not accepted %d times in a row within %s (last answer: %v)", a.consecutive, a.timeout, last)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(a.interval):
		}
	}
}

// verifyToken asks Cloudflare whether an account token is active, signing
// with that token itself.
func verifyToken(ctx context.Context, accountID, value string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/accounts/%s/tokens/verify", apiBaseURL, accountID), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+value)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	var body struct {
		Success bool `json:"success"`
		Result  struct {
			Status string `json:"status"`
		} `json:"result"`
	}
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &body) != nil || !body.Success || body.Result.Status != "active" {
		return false, errors.Errorf("%d %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return true, nil
}

// provisionVaultHeld writes the provider configuration for a kind whose
// declared token is held in the vault (provider.VaultHeldCredential). The
// token is made and deleted by hand, so the lane neither mints nor revokes it.
func provisionVaultHeld(tc *provider.KindTestContext) (string, func(), error) {
	value, err := provider.VaultHeldCredential(tc.Kind)
	if err != nil {
		return "", nil, err
	}
	path, err := provider.WriteProviderConfig("cloudflare", map[string]interface{}{"authScheme": "api_token", "apiToken": value})
	if err != nil {
		return "", nil, err
	}
	return path, func() { os.RemoveAll(filepath.Dir(path)) }, nil
}
