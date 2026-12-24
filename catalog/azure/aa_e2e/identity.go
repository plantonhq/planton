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

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/pkg/errors"

	"github.com/plantonhq/planton/e2e/framework/provider"
	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/failure"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// The Azure declared identity: an Entra app registration and its service
// principal, holding one custom role at the test subscription whose actions
// and data actions are exactly the groups of the kind's iac/permissions.yaml
// the scenario turns on (provider.DeclaredGroups), with a client secret that
// lives a few hours. The lane deploys, updates and destroys as it; the app,
// the role and the assignment are removed after.
//
// The harness's own identity must be able to register an application in
// Entra (Application Developer, or Application.ReadWrite.All) and to write
// role definitions and assignments on the subscription; without the first,
// the provisioner refuses before anything is created, naming what is missing.
const (
	identityDeclared   = "declared"
	laneIdentityPrefix = "pe2e-"
	armEndpoint        = "https://management.azure.com"
	graphEndpoint      = "https://graph.microsoft.com/v1.0"
	authorizationAPI   = "api-version=2022-04-01"
)

// ProvisionIdentity implements provider.IdentityProvisioner.
func (h *Harness) ProvisionIdentity(ctx context.Context, tc *provider.KindTestContext, spec string) (string, func(), error) {
	if spec != identityDeclared {
		return "", nil, errors.Errorf("unknown Azure identity %q (supported: %q)", spec, identityDeclared)
	}
	groups, err := provider.DeclaredGroups(ctx, tc)
	if err != nil {
		return "", nil, err
	}
	manifest, err := permissions.Load(tc.RepoRoot, "azure", tc.Kind)
	if err != nil {
		return "", nil, err
	}
	actions, dataActions := roleActions(manifest, groups)
	name := laneIdentityName(tc)
	api := &azureAPI{cred: h.cred, http: &http.Client{Timeout: 60 * time.Second}}

	// Each step removes one object the lane created, newest first. A step
	// that fails leaves that object behind, and the lane fails naming it.
	type undoStep struct {
		what string
		run  func() error
	}
	var undo []undoStep
	cleanup := func() {
		var left []string
		for i := len(undo) - 1; i >= 0; i-- {
			if err := undo[i].run(); err != nil && !isNotFound(err) {
				left = append(left, fmt.Sprintf("%s: %v", undo[i].what, err))
			}
		}
		reportLeftovers(tc, left)
	}
	app, err := api.createApplication(ctx, name)
	if err != nil {
		return "", nil, err
	}
	undo = append(undo, undoStep{
		what: fmt.Sprintf("app registration %s (object %s) and its service principal", app.AppID, app.ObjectID),
		run: func() error {
			return api.send(context.Background(), graphEndpoint, http.MethodDelete, "/applications/"+app.ObjectID, nil, nil)
		},
	})
	principalID, err := api.createServicePrincipal(ctx, app.AppID)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	secret, err := api.addPassword(ctx, app.ObjectID)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	scope := "/subscriptions/" + h.subscriptionID
	roleID := deterministicGUID(name + "/role")
	if err := api.putRoleDefinition(ctx, scope, roleID, name, actions, dataActions); err != nil {
		cleanup()
		return "", nil, err
	}
	undo = append(undo, undoStep{
		what: "role definition " + scope + "/providers/Microsoft.Authorization/roleDefinitions/" + roleID,
		run:  func() error { return api.deleteRoleDefinition(context.Background(), scope, roleID) },
	})
	assignmentID := deterministicGUID(name + "/assignment")
	if err := api.assignRole(ctx, scope, assignmentID, roleID, principalID); err != nil {
		cleanup()
		return "", nil, err
	}
	undo = append(undo, undoStep{
		what: "role assignment " + scope + "/providers/Microsoft.Authorization/roleAssignments/" + assignmentID,
		run:  func() error { return api.deleteRoleAssignment(context.Background(), scope, assignmentID) },
	})

	tenantID := os.Getenv("ARM_TENANT_ID")
	if err := awaitServicePrincipal(ctx, tenantID, app.AppID, secret, h.subscriptionID); err != nil {
		cleanup()
		return "", nil, err
	}
	path, err := writeProviderConfig(map[string]string{
		"clientId": app.AppID, "clientSecret": secret, "tenantId": tenantID, "subscriptionId": h.subscriptionID,
	})
	if err != nil {
		cleanup()
		return "", nil, err
	}
	h.grants.Record(tc, groups)
	return path, func() { os.RemoveAll(filepath.Dir(path)); cleanup() }, nil
}

// isNotFound reports a delete refused because the object is already gone,
// which leaves nothing behind.
func isNotFound(err error) bool {
	return strings.Contains(err.Error(), ": 404 ")
}

// reportLeftovers fails the lane when its identity cleanup left objects in
// the tenant or subscription, naming each with its id. The cleanup runs
// inside the lane's test, so Errorf marks the lane failed.
func reportLeftovers(tc *provider.KindTestContext, left []string) {
	if len(left) == 0 {
		return
	}
	msg := "  [identity] the lane's identity was not fully removed; left behind:\n    - " + strings.Join(left, "\n    - ")
	if tc.T == nil {
		fmt.Fprintln(os.Stderr, msg)
		return
	}
	tc.T.Errorf("%s", msg)
}

// HeldPermissionRefused implements provider.GrantPropagationJudge: a new role
// assignment takes up to several minutes to reach every resource provider,
// so a refusal of an action the lane's role holds is retried.
func (h *Harness) HeldPermissionRefused(tc *provider.KindTestContext, deployErr error) (string, bool) {
	// Microsoft Entra answers from several servers; one the lane's new
	// secret has not reached refuses it (AADSTS7000215) even a minute after
	// others accepted it. The refusal comes before anything is created, so
	// the step runs again; it names no permission, so nothing is recorded
	// as refused.
	if strings.Contains(deployErr.Error(), "AADSTS7000215") {
		return "", true
	}
	for _, f := range failure.Explain(deployErr.Error()) {
		if f.Refusal == nil || f.Refusal.Permission == "" {
			continue
		}
		return f.Refusal.Permission, h.grants.Holds(tc, f.Refusal.Permission)
	}
	return "", false
}

// roleActions reads the held groups' actions and data actions from the
// manifest itself, which lists the two apart in each group.
func roleActions(manifest *permissionsv1.CatalogKindPermissions, groups []permissions.Group) (actions, dataActions []string) {
	held := map[string]bool{}
	for _, g := range groups {
		held[g.Key] = true
	}
	seen := map[string]bool{}
	add := func(list *[]string, values []string) {
		for _, v := range values {
			if !seen[v] {
				seen[v] = true
				*list = append(*list, v)
			}
		}
	}
	for _, g := range manifest.GetSpec().GetAzure().GetGroups() {
		if held[g.GetPurpose()] {
			add(&actions, g.GetActions())
			add(&dataActions, g.GetDataActions())
		}
	}
	return actions, dataActions
}

func laneIdentityName(tc *provider.KindTestContext) string {
	sum := sha256.Sum256([]byte(tc.RunID + "/" + tc.Kind + "/" + tc.ManifestPath + "/" + tc.Engine))
	return laneIdentityPrefix + hex.EncodeToString(sum[:])[:16]
}

// deterministicGUID is a stable GUID for a name, as role definitions and
// assignments are addressed by GUID.
func deterministicGUID(name string) string {
	sum := sha256.Sum256([]byte(name))
	h := hex.EncodeToString(sum[:16])
	return h[0:8] + "-" + h[8:12] + "-4" + h[13:16] + "-8" + h[17:20] + "-" + h[20:32]
}

// awaitServicePrincipal waits until Entra issues the new secret a token: an
// app registration reaches the token service within a minute.
func awaitServicePrincipal(ctx context.Context, tenantID, clientID, secret, subscriptionID string) error {
	// Microsoft Entra answers from several servers, and one the new secret
	// has not reached yet refuses it (AADSTS7000215) after another accepted
	// it. The secret counts as accepted only after several fresh sign-ins
	// in a row succeed; each attempt builds its own credential, because a
	// credential caches the token it got and would never ask again.
	const needed = 3
	deadline := time.Now().Add(3 * time.Minute)
	accepted := 0
	for {
		cred, err := azidentity.NewClientSecretCredential(tenantID, clientID, secret, nil)
		if err != nil {
			return err
		}
		_, err = cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{armEndpoint + "/.default"}})
		if err == nil {
			accepted++
			if accepted >= needed {
				// The role assignment spreads a little after the token works.
				time.Sleep(30 * time.Second)
				return nil
			}
			time.Sleep(5 * time.Second)
			continue
		}
		accepted = 0
		if time.Now().After(deadline) {
			return errors.Wrap(err, "the lane app's secret never yielded a token")
		}
		time.Sleep(10 * time.Second)
	}
}

func writeProviderConfig(values map[string]string) (string, error) {
	dir, err := os.MkdirTemp("", "planton-e2e-azure-identity-")
	if err != nil {
		return "", err
	}
	body, _ := json.Marshal(values)
	path := filepath.Join(dir, "provider-config.yaml")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

// azureAPI calls ARM and Microsoft Graph as the harness's own identity.
type azureAPI struct {
	cred *azidentity.DefaultAzureCredential
	http *http.Client
}

type application struct {
	ObjectID        string `json:"id"`
	AppID           string `json:"appId"`
	CreatedDateTime string `json:"createdDateTime"`
}

func (a *azureAPI) createApplication(ctx context.Context, name string) (*application, error) {
	app := &application{}
	err := a.send(ctx, graphEndpoint, http.MethodPost, "/applications", map[string]string{"displayName": name}, app)
	if err != nil && strings.Contains(err.Error(), " 403 ") {
		return nil, errors.Wrap(err, "the harness's identity cannot register an application in Entra; prove Azure kinds as an identity holding Application Developer (or Application.ReadWrite.All)")
	}
	return app, errors.Wrap(err, "registering the lane's application")
}

func (a *azureAPI) createServicePrincipal(ctx context.Context, appID string) (string, error) {
	var sp struct {
		ID string `json:"id"`
	}
	err := a.send(ctx, graphEndpoint, http.MethodPost, "/servicePrincipals", map[string]string{"appId": appID}, &sp)
	return sp.ID, errors.Wrap(err, "creating the lane's service principal")
}

func (a *azureAPI) addPassword(ctx context.Context, objectID string) (string, error) {
	var created struct {
		SecretText string `json:"secretText"`
	}
	body := map[string]interface{}{"passwordCredential": map[string]string{
		"displayName": "e2e lane", "endDateTime": time.Now().Add(6 * time.Hour).UTC().Format(time.RFC3339),
	}}
	err := a.send(ctx, graphEndpoint, http.MethodPost, "/applications/"+objectID+"/addPassword", body, &created)
	return created.SecretText, errors.Wrap(err, "adding the lane app's secret")
}

func (a *azureAPI) putRoleDefinition(ctx context.Context, scope, roleID, name string, actions, dataActions []string) error {
	body := map[string]interface{}{"properties": map[string]interface{}{
		"roleName":         name,
		"description":      "An e2e lane's declared identity: exactly a kind's permission manifest.",
		"type":             "CustomRole",
		"permissions":      []map[string]interface{}{{"actions": actions, "dataActions": dataActions}},
		"assignableScopes": []string{scope},
	}}
	err := a.send(ctx, armEndpoint, http.MethodPut, scope+"/providers/Microsoft.Authorization/roleDefinitions/"+roleID+"?"+authorizationAPI, body, nil)
	return errors.Wrap(err, "writing the lane's role definition")
}

// assignRole assigns the role, retrying while Entra's new service principal
// is not yet known to ARM (PrincipalNotFound).
func (a *azureAPI) assignRole(ctx context.Context, scope, assignmentID, roleID, principalID string) error {
	body := map[string]interface{}{"properties": map[string]string{
		"roleDefinitionId": scope + "/providers/Microsoft.Authorization/roleDefinitions/" + roleID,
		"principalId":      principalID,
		"principalType":    "ServicePrincipal",
	}}
	var err error
	for attempt := 0; attempt < 8; attempt++ {
		err = a.send(ctx, armEndpoint, http.MethodPut, scope+"/providers/Microsoft.Authorization/roleAssignments/"+assignmentID+"?"+authorizationAPI, body, nil)
		if err == nil || !strings.Contains(err.Error(), "PrincipalNotFound") {
			break
		}
		time.Sleep(15 * time.Second)
	}
	return errors.Wrap(err, "assigning the lane's role")
}

func (a *azureAPI) deleteRoleDefinition(ctx context.Context, scope, roleID string) error {
	return a.send(ctx, armEndpoint, http.MethodDelete, scope+"/providers/Microsoft.Authorization/roleDefinitions/"+roleID+"?"+authorizationAPI, nil, nil)
}

func (a *azureAPI) deleteRoleAssignment(ctx context.Context, scope, assignmentID string) error {
	return a.send(ctx, armEndpoint, http.MethodDelete, scope+"/providers/Microsoft.Authorization/roleAssignments/"+assignmentID+"?"+authorizationAPI, nil, nil)
}

func (a *azureAPI) send(ctx context.Context, endpoint, method, path string, body, out interface{}) error {
	token, err := a.cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{endpoint + "/.default"}})
	if strings.HasPrefix(endpoint, graphEndpoint) {
		token, err = a.cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{"https://graph.microsoft.com/.default"}})
	}
	if err != nil {
		return errors.Wrap(err, "getting a token for "+endpoint)
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.http.Do(req)
	if err != nil {
		return errors.Wrapf(err, "%s %s", method, path)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %d %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// laneIdentityMaxAge is how long a lane's identity can legitimately live: a
// prove run's whole go test timeout is 10 hours. Only older identities are
// leftovers, since several test processes (a prover, a compile check, a
// second session) can share one subscription at once.
const laneIdentityMaxAge = 12 * time.Hour

// leftover reports whether an identity created at the given RFC 3339 time
// is older than any live lane could be. An unreadable time is never a
// leftover.
func leftover(created string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, created)
	return err == nil && now.Sub(at) > laneIdentityMaxAge
}

// CleanLaneIdentities removes the lane apps and roles killed runs left:
// those older than laneIdentityMaxAge. A younger one may belong to a lane
// another test process is running now.
func (h *Harness) CleanLaneIdentities(ctx context.Context) error {
	api := &azureAPI{cred: h.cred, http: &http.Client{Timeout: 60 * time.Second}}
	var apps struct {
		Value []application `json:"value"`
	}
	filter := "/applications?$filter=startswith(displayName,'" + laneIdentityPrefix + "')"
	if err := api.send(ctx, graphEndpoint, http.MethodGet, filter, nil, &apps); err != nil {
		return errors.Wrap(err, "listing lane applications")
	}
	now := time.Now()
	for _, app := range apps.Value {
		if !leftover(app.CreatedDateTime, now) {
			continue
		}
		fmt.Printf("  [azure] removing lane application %s left by an earlier run\n", app.AppID)
		_ = api.send(ctx, graphEndpoint, http.MethodDelete, "/applications/"+app.ObjectID, nil, nil)
	}
	scope := "/subscriptions/" + h.subscriptionID
	var roles struct {
		Value []struct {
			Name       string `json:"name"`
			Properties struct {
				RoleName  string `json:"roleName"`
				CreatedOn string `json:"createdOn"`
			} `json:"properties"`
		} `json:"value"`
	}
	if err := api.send(ctx, armEndpoint, http.MethodGet, scope+"/providers/Microsoft.Authorization/roleDefinitions?$filter=type+eq+'CustomRole'&"+authorizationAPI, nil, &roles); err != nil {
		return errors.Wrap(err, "listing lane roles")
	}
	for _, role := range roles.Value {
		if !strings.HasPrefix(role.Properties.RoleName, laneIdentityPrefix) || !leftover(role.Properties.CreatedOn, now) {
			continue
		}
		fmt.Printf("  [azure] removing lane role %s left by an earlier run\n", role.Properties.RoleName)
		_ = api.deleteRoleDefinition(ctx, scope, role.Name)
	}
	return nil
}
