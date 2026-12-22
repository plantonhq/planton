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
)

// identityDeclared is the Auth0 declared identity: a machine-to-machine
// application granted, on the tenant's Management API, exactly the scopes of
// the kind's iac/permissions.yaml the scenario turns on
// (provider.DeclaredGroups). The lane signs in as it; the application (and
// with it its grant) is deleted after. The harness's own application must
// hold create:clients, create:client_grants and delete:clients.
const identityDeclared = "declared"

// laneClientPrefix names every lane application, so a killed run's leftovers
// are found and deleted (CleanLaneIdentities).
const laneClientPrefix = "pe2e-"

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(ctx context.Context, tc *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown Auth0 identity %q (supported: %q)", spec, identityDeclared)
	}
	groups, err := provider.DeclaredGroups(ctx, tc)
	if err != nil {
		return "", nil, err
	}
	var scopes []string
	seen := map[string]bool{}
	for _, g := range groups {
		for _, s := range g.Permissions {
			if !seen[s] {
				seen[s] = true
				scopes = append(scopes, s)
			}
		}
	}
	sum := sha256.Sum256([]byte(tc.RunID + "/" + tc.Kind + "/" + tc.ManifestPath + "/" + tc.Engine))
	name := laneClientPrefix + hex.EncodeToString(sum[:])[:16]

	var client struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := h.client.send(http.MethodPost, "clients", map[string]interface{}{"name": name, "app_type": "non_interactive", "client_metadata": map[string]string{"created": time.Now().UTC().Format(time.RFC3339)}}, &client); err != nil {
		return "", nil, errors.Wrap(err, "creating the lane's machine-to-machine application (the harness's application needs create:clients)")
	}
	remove := func() { _ = h.client.send(http.MethodDelete, "clients/"+client.ClientID, nil, nil) }
	grant := map[string]interface{}{"client_id": client.ClientID, "audience": fmt.Sprintf("https://%s/api/v2/", h.client.domain), "scope": scopes}
	if err := h.client.send(http.MethodPost, "client-grants", grant, nil); err != nil {
		remove()
		return "", nil, errors.Wrap(err, "granting the lane's application its scopes (the harness's application needs create:client_grants)")
	}
	// Auth0 creates a user only through an application its connection is
	// enabled for. The fixtures enable the harness's application, which they
	// know, on the connections they make; the lane deploys as this new one,
	// so it is enabled wherever the harness's is. A customer enables the
	// application they deploy as on the connection the same way.
	if err := h.enableWhereHarnessIs(client.ClientID); err != nil {
		remove()
		return "", nil, err
	}
	path, err := provider.WriteProviderConfig("auth0", map[string]interface{}{
		"domain": h.client.domain, "clientId": client.ClientID, "clientSecret": client.ClientSecret,
	})
	if err != nil {
		remove()
		return "", nil, err
	}
	return path, func() { os.RemoveAll(filepath.Dir(path)); remove() }, nil
}

// enableWhereHarnessIs enables an application on every connection the
// harness's own application is enabled for.
func (h *Harness) enableWhereHarnessIs(clientID string) error {
	if h.clientID == "" {
		return nil
	}
	var connections []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := h.client.send(http.MethodGet, "connections?fields=id,name&per_page=100", nil, &connections); err != nil {
		return errors.Wrap(err, "listing connections to enable the lane's application on (the harness's application needs read:connections)")
	}
	for _, c := range connections {
		var enabled struct {
			Clients []struct {
				ClientID string `json:"client_id"`
			} `json:"clients"`
		}
		if err := h.client.send(http.MethodGet, "connections/"+c.ID+"/clients?per_page=100", nil, &enabled); err != nil {
			return errors.Wrapf(err, "reading the applications enabled on connection %s", c.Name)
		}
		harnessEnabled := false
		for _, e := range enabled.Clients {
			harnessEnabled = harnessEnabled || e.ClientID == h.clientID
		}
		if !harnessEnabled {
			continue
		}
		body := []map[string]interface{}{{"client_id": clientID, "status": true}}
		if err := h.client.send(http.MethodPatch, "connections/"+c.ID+"/clients", body, nil); err != nil {
			return errors.Wrapf(err, "enabling the lane's application on connection %s (the harness's application needs update:connections)", c.Name)
		}
	}
	return nil
}

// laneClientMaxAge is how long a lane's application can legitimately live: a
// prove run's whole go test timeout is 10 hours. Only older applications are
// leftovers, since several test processes can share one tenant at once.
const laneClientMaxAge = 12 * time.Hour

// leftoverClient reports whether an application created at the given
// RFC 3339 time (its client_metadata "created") is older than any live lane
// could be. An unreadable time is never a leftover.
func leftoverClient(created string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, created)
	return err == nil && now.Sub(at) > laneClientMaxAge
}

// CleanLaneIdentities deletes the lane applications killed runs left: those
// older than laneClientMaxAge. A younger one may belong to a lane another
// test process is running now.
func (h *Harness) CleanLaneIdentities(_ context.Context) error {
	var clients []struct {
		ClientID       string            `json:"client_id"`
		Name           string            `json:"name"`
		ClientMetadata map[string]string `json:"client_metadata"`
	}
	if err := h.client.send(http.MethodGet, "clients?fields=client_id,name,client_metadata&per_page=100", nil, &clients); err != nil {
		return errors.Wrap(err, "listing applications for lane leftovers")
	}
	now := time.Now()
	for _, c := range clients {
		if strings.HasPrefix(c.Name, laneClientPrefix) && leftoverClient(c.ClientMetadata["created"], now) {
			fmt.Printf("  [auth0] deleting lane application %s left by an earlier run\n", c.Name)
			_ = h.client.send(http.MethodDelete, "clients/"+c.ClientID, nil, nil)
		}
	}
	return nil
}

// send calls the Management API as the harness's application.
func (c *ManagementClient) send(method, path string, body, out interface{}) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, fmt.Sprintf("https://%s/api/v2/%s", c.domain, path), reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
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
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}
