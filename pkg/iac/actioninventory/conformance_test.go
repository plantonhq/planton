package actioninventory

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// repoRoot resolves the repository root from this file's location so the
// gate always reads the live tree it ships in.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller path")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(thisFile))))
}

func packageDir(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller path")
	}
	return filepath.Dir(thisFile)
}

// TestAwsActionsExist is the gate: every AWS action every committed runner
// permissions manifest names must exist in the provider's own inventory
// snapshot. Exact names must match a published spelling (case-insensitive,
// IAM's evaluation semantics); wildcard patterns must match at least one
// published action -- a pattern matching nothing is a fabricated
// permission wearing a wildcard. Providers without an inventory arm
// (kubernetes) are exempt HERE deliberately: their structural validation
// lives in pkg/iac/permissions, and their existence arms join this gate
// when their machine-readable inventories are proven. Azure's arm is
// TestAzureActionsExist and GCP's is TestGcpPermissionsExist below.
func TestAwsActionsExist(t *testing.T) {
	root := repoRoot(t)
	inv, err := LoadAws(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}

	dependents, err := LoadDependents(packageDir(t))
	if err != nil {
		t.Fatalf("loading %s: %v", DependentFileName, err)
	}
	checkedOnStar, err := LoadCheckedOnStar(packageDir(t))
	if err != nil {
		t.Fatalf("loading %s: %v", CheckedOnStarFileName, err)
	}
	unpublished, err := LoadUnpublished(packageDir(t))
	if err != nil {
		t.Fatalf("loading %s: %v", UnpublishedFileName, err)
	}

	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}

	referenced := map[string]bool{}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			// What AWS also checks, on Resource "*", while an action this manifest grants runs
			// (dependent.yaml): those may be granted on "*" even where they scope on their own.
			var granted []string
			for _, statement := range manifest.GetSpec().GetAws().GetStatements() {
				granted = append(granted, statement.GetActions()...)
			}
			dependentHere := dependents.DependentsOf(granted)
			for _, statement := range manifest.GetSpec().GetAws().GetStatements() {
				// The scopability census for this statement: one
				// non-scopable action anywhere in it decides the whole
				// statement's resource shape (IAM evaluates every action
				// against the same Resource list).
				nonScopableAction := ""
				scopableAction := ""
				allResolved := true
				for _, action := range statement.GetActions() {
					prefix, name, found := strings.Cut(action, ":")
					if !found {
						t.Errorf("%s/%s: action %q has no service prefix", provider, kind, action)
						allResolved = false
						continue
					}
					referenced[prefix] = true
					svc := inv.Lookup(prefix)
					if svc == nil {
						t.Errorf("%s/%s: action %q names service %q which the inventory snapshot does not cover -- run `make generate-action-inventory`", provider, kind, action, prefix)
						allResolved = false
						continue
					}
					if unpublished.Has(action) {
						// AWS checks it by name without publishing it; the
						// authored list carries the refusal that proves it.
						continue
					}
					total := MatchAction(svc.Actions, name)
					if total == 0 {
						t.Errorf("%s/%s: action %q does not exist in AWS's service reference for %q -- the name is invented or misspelled", provider, kind, action, prefix)
						allResolved = false
						continue
					}
					nonScopable := MatchAction(svc.NonScopableActions, name)
					if nonScopable > 0 && nonScopableAction == "" {
						nonScopableAction = action
					}
					if total > nonScopable && scopableAction == "" && !dependentHere[action] && !checkedOnStar.Has(action) {
						scopableAction = action
					}
				}
				// The scopability gate. AWS's reference declares, per
				// action, the resource types an ARN can name; an action
				// declaring NONE is evaluated against Resource "*" only,
				// so a statement carrying one must grant exactly "*" --
				// an ARN-scoped grant reads tighter than required and
				// silently DENIES at runtime, the quiet failure mode a
				// least-privilege catalog must make impossible. The
				// converse holds too: a "*" statement whose actions all
				// scope is wider than required -- split the statement and
				// scope what scopes (the manifests' own sibling-split
				// idiom).
				resources := statement.GetResources()
				starOnly := len(resources) == 1 && resources[0] == "*"
				if nonScopableAction != "" && !starOnly {
					t.Errorf("%s/%s: statement %q grants %s, which AWS's reference lists NO resource types for -- IAM evaluates it against Resource \"*\" only, so this statement's resources %v never match and the grant denies at runtime; make the resources exactly [\"*\"] (moving scopable siblings to their own scoped statement)", provider, kind, statement.GetSid(), nonScopableAction, resources)
				}
				if starOnly && allResolved && nonScopableAction == "" && scopableAction != "" {
					t.Errorf("%s/%s: statement %q grants Resource \"*\" but every action in it (e.g. %s) supports resource-level scoping -- scope the statement to the resources the module manages; only a dependent action AWS checks on \"*\" while an action this manifest grants runs (%s) may stay on \"*\"", provider, kind, statement.GetSid(), scopableAction, DependentFileName)
				}
			}
		}
	}

	// The privileged list may draw a line through a service no kind uses
	// (sts): the fetcher covers it, so its actions are proven to exist.
	privileged, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatalf("loading %s: %v", PrivilegedFileName, err)
	}
	if aws := privileged.For("aws"); aws != nil {
		for _, list := range [][]string{aws.UsesIdentity, aws.GrantsAccess} {
			for _, action := range list {
				prefix, _, _ := strings.Cut(action, ":")
				referenced[prefix] = true
			}
		}
	}

	// Dead weight is rejected like the price books' dead prices: a
	// snapshot service neither a manifest nor the privileged list references
	// bloats every refresh for nothing -- the fetcher scopes to referenced
	// services, so a stale extra means the manifests moved and the snapshot
	// did not.
	for _, svc := range inv.Services {
		if !referenced[svc.Prefix] {
			t.Errorf("inventory covers service %q which no permissions manifest references -- run `make generate-action-inventory`", svc.Prefix)
		}
	}
}

// TestAzureActionsExist is the Azure arm of the gate: every ARM operation
// every committed permissions manifest names must exist in ARM's own
// provider-operations inventory -- ON ITS OWN PLANE. Azure role
// definitions separate management-plane `actions` from data-plane
// `dataActions`, the permissions schema mirrors the split, and the
// snapshot records each plane; an operation that exists only on the other
// plane is a modeling error the gate names distinctly, because a role
// definition carrying it would silently grant nothing.
func TestAzureActionsExist(t *testing.T) {
	root := repoRoot(t)
	inv, err := LoadAzure(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}

	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}

	referenced := map[string]bool{}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			for _, group := range manifest.GetSpec().GetAzure().GetGroups() {
				checkAzurePlane(t, inv, referenced, provider, kind, "actions", group.GetActions(), false)
				checkAzurePlane(t, inv, referenced, provider, kind, "data_actions", group.GetDataActions(), true)
			}
		}
	}

	// The dead-weight rule, as on the AWS arm: a snapshot namespace no
	// manifest references means the manifests moved and the snapshot did
	// not.
	for _, svc := range inv.Services {
		if !referenced[svc.Prefix] {
			t.Errorf("inventory covers namespace %q which no permissions manifest references -- run `make generate-action-inventory`", svc.Prefix)
		}
	}
}

// TestGcpPermissionsExist is the GCP arm of the gate: every dotted IAM
// permission every committed permissions manifest names must exist in
// GCP's own testable-permissions inventory. The snapshot keys permissions
// by their service segment (the part before the first dot); a permission
// whose service the snapshot lacks names the refresh command, and a name
// the service never defined is called out as invented -- the structural
// regex in pkg/iac/permissions would happily accept
// "container.clusters.frobnicate"; this gate is what makes that class of
// wrong impossible.
func TestGcpPermissionsExist(t *testing.T) {
	root := repoRoot(t)
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}

	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}

	referenced := map[string]bool{}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			for _, group := range manifest.GetSpec().GetGcp().GetGroups() {
				for _, permission := range group.GetPermissions() {
					service, name, found := strings.Cut(permission, ".")
					if !found {
						t.Errorf("%s/%s: gcp permission %q has no service segment", provider, kind, permission)
						continue
					}
					referenced[service] = true
					published := inv.ServiceActions(service)
					if published == nil {
						t.Errorf("%s/%s: permission %q names service %q which the inventory snapshot does not cover -- run `make generate-action-inventory`", provider, kind, permission, service)
						continue
					}
					// Exact, case included: unlike IAM action names, a GCP
					// permission is matched by its exact spelling -- a custom
					// role refuses "securitycenter.BigQueryExports.create" and
					// testIamPermissions rejects it -- and GCP permissions
					// take no wildcards.
					if !containsExact(published, name) {
						t.Errorf("%s/%s: permission %q does not exist in GCP's IAM inventory for %q -- the name is invented or misspelled (GCP names are case-sensitive)", provider, kind, permission, service)
					}
				}
			}
		}
	}

	// The dead-weight rule, as on the AWS and Azure arms.
	for _, svc := range inv.Services {
		if !referenced[svc.Prefix] {
			t.Errorf("inventory covers service %q which no permissions manifest references -- run `make generate-action-inventory`", svc.Prefix)
		}
	}
}

// TestDigitalOceanScopesExist is the DigitalOcean arm of the gate: every
// token scope every committed permissions manifest names must exist in
// the provider's own published scope reference. Matching is EXACT string
// membership -- deliberately not MatchAction's IAM glob semantics,
// because DigitalOcean does not evaluate wildcards and borrowing IAM's
// matcher would claim semantics the provider does not have. The
// structural regex in pkg/iac/permissions would happily accept
// "droplet:frobnicate"; this gate is what makes that class of wrong
// impossible.
func TestDigitalOceanScopesExist(t *testing.T) {
	root := repoRoot(t)
	inv, err := LoadDigitalOcean(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}

	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}

	referenced := map[string]bool{}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			for _, group := range manifest.GetSpec().GetDigitalOcean().GetGroups() {
				for _, scope := range group.GetScopes() {
					prefix, action, found := strings.Cut(scope, ":")
					if !found {
						t.Errorf("%s/%s: scope %q has no resource prefix", provider, kind, scope)
						continue
					}
					referenced[prefix] = true
					published := inv.ServiceActions(prefix)
					if published == nil {
						t.Errorf("%s/%s: scope %q names resource %q which the inventory snapshot does not cover -- run `make generate-action-inventory`", provider, kind, scope, prefix)
						continue
					}
					if !containsExact(published, action) {
						t.Errorf("%s/%s: scope %q does not exist in DigitalOcean's scope reference for %q -- the name is invented or misspelled", provider, kind, scope, prefix)
					}
				}
			}
		}
	}

	// The dead-weight rule, as on every arm.
	for _, svc := range inv.Services {
		if !referenced[svc.Prefix] {
			t.Errorf("inventory covers resource %q which no permissions manifest references -- run `make generate-action-inventory`", svc.Prefix)
		}
	}
}

// auth0RefreshHint is the one command that refreshes the Auth0 snapshot
// alone; it needs the tenant credential the fetcher's Auth0 arm names.
const auth0RefreshHint = "run `make generate-action-inventory ARMS=auth0` with AUTH0_DOMAIN, AUTH0_CLIENT_ID, and AUTH0_CLIENT_SECRET set"

// TestAuth0ScopesExist is the Auth0 arm of the gate: every Management API
// scope every committed permissions manifest names must exist in the
// tenant's own Management API definition. An Auth0 scope is
// "verb:resource", so the snapshot is keyed by the resource and the verb
// is matched exactly -- Auth0 grants no wildcards. The structural regex in
// pkg/iac/permissions would accept "update:connection_options" (one letter
// short of the real resource); this gate refuses it, which is the
// difference between a manifest that installs and a grant Auth0 refuses on
// the first write.
func TestAuth0ScopesExist(t *testing.T) {
	root := repoRoot(t)
	inv, err := LoadAuth0(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}

	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}

	referenced := map[string]bool{}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			for _, group := range manifest.GetSpec().GetAuth0().GetGroups() {
				for _, scope := range group.GetScopes() {
					verb, resource, found := strings.Cut(scope, ":")
					if !found {
						t.Errorf("%s/%s: scope %q has no resource segment", provider, kind, scope)
						continue
					}
					referenced[resource] = true
					published := inv.ServiceActions(resource)
					if published == nil {
						t.Errorf("%s/%s: scope %q names resource %q, which the tenant's Management API definition does not list -- the resource is invented or misspelled (if Auth0 added it since the snapshot, %s)", provider, kind, scope, resource, auth0RefreshHint)
						continue
					}
					if !containsExact(published, verb) {
						t.Errorf("%s/%s: scope %q does not exist in the tenant's Management API definition (the verbs for %q are %s) -- the name is invented or misspelled", provider, kind, scope, resource, strings.Join(published, ", "))
					}
				}
			}
		}
	}

	// The dead-weight rule, as on every arm.
	for _, svc := range inv.Services {
		if !referenced[svc.Prefix] {
			t.Errorf("inventory covers resource %q which no permissions manifest references -- %s", svc.Prefix, auth0RefreshHint)
		}
	}
}

// TestCloudflareGroupsExist is the Cloudflare arm of the gate: every
// (permission-group name, scope) pair every committed permissions
// manifest names must exist in Cloudflare's own permission-group
// inventory. Names are matched exactly (they are not IAM-evaluated
// patterns), and the two failure classes are named distinctly: a name the
// provider never defined is invented, while a real name at the wrong
// scope is a modeling error -- a token policy carrying it would grant
// nothing at the intended level.
func TestCloudflareGroupsExist(t *testing.T) {
	root := repoRoot(t)
	inv, err := LoadCloudflare(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}

	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}

	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			for _, group := range manifest.GetSpec().GetCloudflare().GetGroups() {
				name, scope := group.GetName(), group.GetScope()
				if inv.HasGroup(name, scope) {
					continue
				}
				if published := inv.GroupScopes(name); len(published) > 0 {
					t.Errorf("%s/%s: permission group %q exists but not at scope %q (Cloudflare defines it at %v) -- a token policy carrying it here would grant nothing at the intended level", provider, kind, name, scope, published)
					continue
				}
				t.Errorf("%s/%s: permission group %q does not exist in Cloudflare's inventory -- the name is invented, misspelled, or renamed by the provider (run `make generate-action-inventory`)", provider, kind, name)
			}
		}
	}

	// No dead-weight rule: the snapshot is Cloudflare's whole inventory (the
	// fetcher keeps every group, as the AWS inventory keeps every action of a
	// service), because the platform's connection uses name groups no kind's
	// module needs (Account Analytics Read, Workers Tail Read) and its gate
	// proves them against this same snapshot.
}

// TestGcpPermissionReach holds every GCP permission group's reach to where
// Google authorizes it, never narrower than Google's own scope-typed
// inventory. A group's permissions share one reach. It equals the reach the
// snapshot records for each permission, and rises above a project-level
// inventory reach in exactly three machine-checked cases: the shape the group
// covers lives above the project (its condition names the scope, or the
// kind's resource never lives in a project), Google authorizes the
// permission above a project only, or the kind's one resource joins two
// projects, which only an organization grant reaches. A connection's project
// role can never hold an organization or billing permission, and a project
// role holding a permission Google checks on the organization never passes
// that check, so a wrong reach is a role that fails at creation or a check
// that asks the project about something it cannot answer for.
func TestGcpPermissionReach(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	forEachManifest(t, func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions) {
		for _, group := range manifest.GetSpec().GetGcp().GetGroups() {
			for _, problem := range gcpGroupReachProblems(inv, kind, group) {
				t.Errorf("%s/%s group %q: %s", provider, kind, group.GetPurpose(), problem)
			}
		}
	})
}

// gcpGroupReachProblems judges one group's reach against the inventory.
func gcpGroupReachProblems(inv *Inventory, kindDir string, group *permissionsv1.GcpPermissionGroup) []string {
	var problems []string
	declared := group.GetReach().String()
	if permissions.GcpRolesGrantedAboveAProject[group.GetPredefinedRole()] {
		// Only this role carries the permissions, and Google grants it
		// above a project only: the group is granted where the role is.
		if group.GetReach() == permissionsv1.PermissionReach_target {
			problems = append(problems, fmt.Sprintf("%s is granted above a project only, so the group's reach cannot be target", group.GetPredefinedRole()))
		}
		return problems
	}
	// Case 1: the shape lives above the project -- a condition naming the
	// scope, or a kind whose resource never lives in one.
	shapeReach, shapeAbove := permissions.GcpScopeConditionReach(group.GetCondition().GetSpecFieldSet())
	if !shapeAbove && permissions.GcpKindLivesAboveAProject(kindDir) {
		shapeReach, shapeAbove = permissionsv1.PermissionReach_organization, true
	}
	// Case 3: the kind's one resource joins two projects, and a connection's
	// project role reaches only one of them.
	joinsTwoProjects := permissions.GcpKindJoinsTwoProjects(kindDir)
	for _, permission := range group.GetPermissions() {
		reach, ok := inv.Reach(permission)
		if !ok {
			continue // the existence gate names it
		}
		if reach == declared {
			continue
		}
		if reach == permissionsv1.PermissionReach_target.String() {
			if shapeAbove && group.GetReach() == shapeReach {
				continue
			}
			// Case 2: Google authorizes the permission above a project only.
			if permissions.GcpPermissionsGrantedAboveAProject[permission] && group.GetReach() == permissionsv1.PermissionReach_organization {
				continue
			}
			if joinsTwoProjects && group.GetReach() == permissionsv1.PermissionReach_organization {
				continue
			}
		}
		problems = append(problems, fmt.Sprintf("%s is granted at %s, but the group's reach is %s -- split the group or correct its reach "+
			"(a reach rises above a project only for a shape above the project, named by a condition ending in organization_id, folder_id "+
			"or billing_account or by a kind on permissions.GcpKindsAboveAProject, for a permission on permissions.GcpPermissionsGrantedAboveAProject, "+
			"or for a kind on permissions.GcpKindsJoiningTwoProjects)",
			permission, reach, declared))
	}
	return problems
}

// reachGroup builds a GCP permission group for the reach fixtures below.
func reachGroup(reach permissionsv1.PermissionReach, condition string, perms ...string) *permissionsv1.GcpPermissionGroup {
	group := &permissionsv1.GcpPermissionGroup{Purpose: "Fixture", Permissions: perms, Reach: reach}
	if condition != "" {
		group.Condition = &permissionsv1.PermissionCondition{SpecFieldSet: condition}
	}
	return group
}

// A shape that lives above the project -- named by a condition ending in
// organization_id, folder_id or billing_account -- is granted where Google
// authorizes it, even though the inventory also lists the permissions on a
// project. Without that condition, or under one naming something else, the
// group stays at the inventory's reach.
func TestGcpReachRisesForAShapeAboveTheProject(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	tagKeys := []string{"resourcemanager.tagKeys.create", "resourcemanager.tagKeys.get", "resourcemanager.tagKeys.update", "resourcemanager.tagKeys.delete"}
	org := permissionsv1.PermissionReach_organization
	if problems := gcpGroupReachProblems(inv, "gcptagkey", reachGroup(org, "parent.organization_id", tagKeys...)); len(problems) != 0 {
		t.Errorf("an organization-owned tag key's group at organization was refused: %v", problems)
	}
	if problems := gcpGroupReachProblems(inv, "gcptagkey", reachGroup(org, "", tagKeys...)); len(problems) == 0 {
		t.Error("the same group with no condition was accepted at organization")
	}
	if problems := gcpGroupReachProblems(inv, "gcptagkey", reachGroup(org, "short_name", tagKeys...)); len(problems) == 0 {
		t.Error("the same group under a condition naming no scope was accepted at organization")
	}
}

// Permissions Google authorizes above a project only
// (permissions.GcpPermissionsGrantedAboveAProject) take their real reach
// with no condition.
func TestGcpReachRisesForPermissionsGrantedAboveAProject(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	group := reachGroup(permissionsv1.PermissionReach_organization, "",
		"compute.firewallPolicies.create", "compute.firewallPolicies.get", "compute.firewallPolicies.update",
		"compute.firewallPolicies.delete", "compute.firewallPolicies.use")
	if problems := gcpGroupReachProblems(inv, "gcpsharedvpchost", group); len(problems) != 0 {
		t.Errorf("hierarchical firewall policy permissions at organization were refused: %v", problems)
	}
}

// A reach never sits below the inventory's: a permission Google answers only
// above a project cannot be held by a project role, whatever the condition.
func TestGcpReachNeverFallsBelowTheInventory(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	if reach, ok := inv.Reach("resourcemanager.folders.get"); !ok || reach != "organization" {
		t.Fatalf("fixture premise: resourcemanager.folders.get is at %q in the inventory, want organization", reach)
	}
	for _, condition := range []string{"", "parent.folder_id"} {
		group := reachGroup(permissionsv1.PermissionReach_target, condition, "resourcemanager.folders.get")
		if problems := gcpGroupReachProblems(inv, "gcpfolder", group); len(problems) == 0 {
			t.Errorf("resourcemanager.folders.get at target (condition %q) was accepted", condition)
		}
	}
}

// A kind whose resource never lives in a project
// (permissions.GcpKindsAboveAProject) may grant any group above it: a
// folder's create-time tags come from an organization-owned key and bind on
// the folder. The same group in a project's manifest stays at target.
func TestGcpReachRisesForAKindThatNeverLivesInAProject(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	group := reachGroup(permissionsv1.PermissionReach_organization, "tags",
		"resourcemanager.tagValueBindings.create", "resourcemanager.hierarchyNodes.createTagBinding")
	if problems := gcpGroupReachProblems(inv, "gcpfolder", group); len(problems) != 0 {
		t.Errorf("GcpFolder's create-time tag group at organization was refused: %v", problems)
	}
	if problems := gcpGroupReachProblems(inv, "gcpproject", group); len(problems) == 0 {
		t.Error("the same group in GcpProject's manifest was accepted at organization")
	}
}

// A kind whose one resource joins two projects
// (permissions.GcpKindsJoiningTwoProjects) grants its project reads at the
// organization, the one grant that reaches both projects. The same group in a
// one-project kind's manifest stays at target.
func TestGcpReachRisesForAKindThatJoinsTwoProjects(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	group := reachGroup(permissionsv1.PermissionReach_organization, "",
		"resourcemanager.projects.get", "compute.projects.get", "compute.globalOperations.get")
	if problems := gcpGroupReachProblems(inv, "gcpsharedvpcserviceproject", group); len(problems) != 0 {
		t.Errorf("GcpSharedVpcServiceProject's project reads at organization were refused: %v", problems)
	}
	if problems := gcpGroupReachProblems(inv, "gcpsharedvpchost", group); len(problems) == 0 {
		t.Error("the same group in GcpSharedVpcHost's manifest, a one-project kind, was accepted at organization")
	}
}

// TestPermissionPrivilege holds every AWS statement's, GCP group's and
// Azure group's privilege to the authored privileged-permission list: an
// entry's privilege is the highest of its permissions'. A connection grants
// ordinary and identity-using entries by default and access-granting ones
// only when asked, so a wrong value either withholds what a kind needs or
// grants what nobody asked for.
func TestPermissionPrivilege(t *testing.T) {
	privileged, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatalf("loading privileged list: %v", err)
	}
	check := func(where, provider string, declared permissionsv1.PermissionPrivilege, permissions []string) {
		list := privileged.For(provider)
		if list == nil {
			t.Fatalf("%s: no privileged list for %s", PrivilegedFileName, provider)
		}
		if want := list.Of(permissions); declared.String() != want {
			t.Errorf("%s: privilege is %s, but its permissions make it %s (%s)", where, declared, want, PrivilegedFileName)
		}
	}
	forEachManifest(t, func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions) {
		spec := manifest.GetSpec()
		for _, statement := range spec.GetAws().GetStatements() {
			check(provider+"/"+kind+" "+statement.GetSid(), "aws", statement.GetPrivilege(), statement.GetActions())
		}
		for _, group := range spec.GetGcp().GetGroups() {
			check(provider+"/"+kind+" "+group.GetPurpose(), "gcp", group.GetPrivilege(), group.GetPermissions())
		}
		for _, group := range spec.GetAzure().GetGroups() {
			all := append(append([]string{}, group.GetActions()...), group.GetDataActions()...)
			check(provider+"/"+kind+" "+group.GetPurpose(), "azure", group.GetPrivilege(), all)
		}
	})
}

// TestGcpPredefinedRoles holds predefined_role to the cases a custom role
// cannot carry a group -- a permission Google publishes as unsupported in
// custom roles, or a billing-account reach -- and proves the named role
// holds every permission of the group, from the snapshot's record of it.
func TestGcpPredefinedRoles(t *testing.T) {
	inv, err := LoadGcp(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	named := map[string]bool{}
	forEachManifest(t, func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions) {
		for _, group := range manifest.GetSpec().GetGcp().GetGroups() {
			where := provider + "/" + kind + " group " + group.GetPurpose()
			needsRole := group.GetReach() == permissionsv1.PermissionReach_billing_account
			for _, permission := range group.GetPermissions() {
				needsRole = needsRole || inv.CustomRoleUnsupported(permission)
			}
			role := group.GetPredefinedRole()
			switch {
			case needsRole && role == "":
				t.Errorf("%s: a custom role cannot carry this group (a billing-account reach, or a permission Google does not support in custom roles) -- name its predefined_role", where)
				continue
			case !needsRole && role != "":
				t.Errorf("%s: names predefined_role %s, but a custom role carries every permission of the group -- a predefined role grants more than the catalog needs", where, role)
				continue
			case role == "":
				continue
			}
			named[role] = true
			record := inv.PredefinedRole(role)
			if record == nil {
				t.Errorf("%s: predefined_role %s is not in the snapshot -- run `make generate-action-inventory`", where, role)
				continue
			}
			for _, permission := range group.GetPermissions() {
				if !containsExact(record.Permissions, permission) {
					t.Errorf("%s: predefined_role %s does not hold %s", where, role, permission)
				}
			}
		}
	})
	for _, role := range inv.PredefinedRoles {
		if !named[role.Name] {
			t.Errorf("snapshot records predefined role %s which no manifest names -- run `make generate-action-inventory`", role.Name)
		}
	}
}

// TestPrivilegedPermissionsExist proves every name on the authored
// privileged list exists in its provider's inventory snapshot: a misspelled
// entry would silently classify nothing.
func TestPrivilegedPermissionsExist(t *testing.T) {
	privileged, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatalf("loading privileged list: %v", err)
	}
	loaders := map[string]func(string) (*Inventory, error){"aws": LoadAws, "azure": LoadAzure, "gcp": LoadGcp}
	for _, provider := range privileged.Providers {
		load, ok := loaders[provider.Provider]
		if !ok {
			t.Errorf("%s: provider %q has no inventory arm to check against", PrivilegedFileName, provider.Provider)
			continue
		}
		inv, err := load(packageDir(t))
		if err != nil {
			t.Fatalf("loading %s inventory: %v", provider.Provider, err)
		}
		for _, name := range append(append([]string{}, provider.UsesIdentity...), provider.GrantsAccess...) {
			separator := ":"
			switch provider.Provider {
			case "gcp":
				separator = "."
			case "azure":
				separator = "/"
			}
			service, action, found := strings.Cut(name, separator)
			svc := inv.Lookup(service)
			if !found || svc == nil {
				t.Errorf("%s: %s %q names a service the %s snapshot does not cover", PrivilegedFileName, provider.Provider, name, provider.Provider)
				continue
			}
			exists := containsExact(svc.Actions, action)
			if provider.Provider != "gcp" {
				exists = MatchAction(svc.Actions, action) > 0
			}
			if !exists {
				t.Errorf("%s: %s %q does not exist in the provider's inventory", PrivilegedFileName, provider.Provider, name)
			}
		}
	}
}

// forEachManifest loads every committed permissions manifest.
func forEachManifest(t *testing.T, visit func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions)) {
	t.Helper()
	root := repoRoot(t)
	discovered, err := permissions.Discover(root)
	if err != nil {
		t.Fatalf("discovering permissions manifests: %v", err)
	}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(root, provider, kind)
			if err != nil {
				t.Fatalf("loading %s/%s: %v", provider, kind, err)
			}
			visit(provider, kind, manifest)
		}
	}
}

// containsExact reports exact string membership -- the matching semantics
// of providers that do not evaluate wildcards.
func containsExact(published []string, name string) bool {
	for _, entry := range published {
		if entry == name {
			return true
		}
	}
	return false
}

// checkAzurePlane holds one manifest field's operations to its plane of
// the namespace inventory, naming a wrong-plane operation distinctly from
// a nonexistent one.
func checkAzurePlane(t *testing.T, inv *Inventory, referenced map[string]bool, provider, kind, plane string, operations []string, dataPlane bool) {
	t.Helper()
	for _, operation := range operations {
		namespace, name, found := strings.Cut(operation, "/")
		if !found {
			t.Errorf("%s/%s: azure %s entry %q has no namespace segment", provider, kind, plane, operation)
			continue
		}
		referenced[namespace] = true
		svc := inv.Lookup(namespace)
		if svc == nil {
			t.Errorf("%s/%s: %s entry %q names namespace %q which the inventory snapshot does not cover -- run `make generate-action-inventory`", provider, kind, plane, operation, namespace)
			continue
		}
		own, other := svc.Actions, svc.DataActions
		if dataPlane {
			own, other = svc.DataActions, svc.Actions
		}
		if MatchAction(own, name) > 0 {
			continue
		}
		if MatchAction(other, name) > 0 {
			t.Errorf("%s/%s: %s entry %q exists on the OTHER plane -- a role definition carrying it here would grant nothing; move it to the right field", provider, kind, plane, operation)
			continue
		}
		t.Errorf("%s/%s: %s entry %q does not exist in ARM's provider operations for %q -- the name is invented or misspelled", provider, kind, plane, operation, namespace)
	}
}

// TestMatchAction pins the matching semantics the gate stands on.
func TestMatchAction(t *testing.T) {
	published := []string{"CreateFunction", "DeleteFunction", "GetFunction", "GetFunctionConfiguration", "ListFunctions", "TagResource"}
	cases := []struct {
		name    string
		matches int
	}{
		{"CreateFunction", 1},
		{"createfunction", 1}, // IAM evaluates action names case-insensitively
		{"Get*", 2},           // wildcard expands against published names
		{"GetFunction?onfiguration", 1},
		{"*", 6},
		{"List*", 1},
		{"DeleteFunctionScalingConfig", 0}, // the invented-name class the gate exists for
		{"Create*Url", 0},                  // a wildcard matching nothing is still a fabrication
	}
	for _, c := range cases {
		if got := MatchAction(published, c.name); got != c.matches {
			t.Errorf("MatchAction(%q) = %d, want %d", c.name, got, c.matches)
		}
	}
}

// TestRenderLoadRoundTrip proves the renderer and the strict loader agree:
// what Render writes, LoadAws accepts, byte-stably.
func TestRenderLoadRoundTrip(t *testing.T) {
	inv := &Inventory{
		Provider: "aws",
		Services: []Service{
			{
				Prefix:             "lambda",
				SourceURL:          "https://servicereference.us-east-1.amazonaws.com/v1/lambda/lambda.json",
				SourceModified:     "2026-08-01",
				RetrievedOn:        "2026-08-15",
				Actions:            []string{"CreateFunction", "DeleteFunction", "ListFunctions"},
				NonScopableActions: []string{"ListFunctions"},
			},
			{
				Prefix:         "s3",
				SourceURL:      "https://servicereference.us-east-1.amazonaws.com/v1/s3/s3.json",
				SourceModified: "2026-08-02",
				RetrievedOn:    "2026-08-15",
				Actions:        []string{"GetObject", "PutObject"},
			},
		},
	}
	dir := t.TempDir()
	rendered := Render(inv)
	if err := writeFile(t, filepath.Join(dir, AwsFileName), rendered); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadAws(dir)
	if err != nil {
		t.Fatalf("round-trip load: %v", err)
	}
	if Render(loaded) != rendered {
		t.Error("render -> load -> render is not byte-stable")
	}
}

// TestLoadAwsRefusals pins the loader's structural invariants: unsorted or
// duplicated content refuses loudly rather than letting gate results
// depend on snapshot ordering accidents.
func TestLoadAwsRefusals(t *testing.T) {
	base := func() *Inventory {
		return &Inventory{
			Provider: "aws",
			Services: []Service{{
				Prefix:         "lambda",
				SourceURL:      "https://example.invalid/lambda.json",
				SourceModified: "2026-08-01",
				RetrievedOn:    "2026-08-15",
				Actions:        []string{"CreateFunction", "DeleteFunction"},
			}},
		}
	}
	cases := []struct {
		name    string
		mutate  func(*Inventory)
		wantErr string
	}{
		{"wrong provider", func(i *Inventory) { i.Provider = "gcp" }, "provider"},
		{"unsorted actions", func(i *Inventory) { i.Services[0].Actions = []string{"DeleteFunction", "CreateFunction"} }, "not sorted"},
		{"duplicate action", func(i *Inventory) { i.Services[0].Actions = []string{"CreateFunction", "CreateFunction"} }, "duplicates"},
		{"empty actions", func(i *Inventory) { i.Services[0].Actions = nil }, "no actions"},
		{"missing provenance", func(i *Inventory) { i.Services[0].RetrievedOn = "" }, "required"},
		{"non-scopable entry not published", func(i *Inventory) { i.Services[0].NonScopableActions = []string{"FrobnicateFunction"} }, "not in actions"},
		{"unsorted non-scopable actions", func(i *Inventory) {
			i.Services[0].NonScopableActions = []string{"DeleteFunction", "CreateFunction"}
		}, "not sorted"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := base()
			c.mutate(inv)
			dir := t.TempDir()
			// Render sorts, so unsorted/duplicate cases write raw YAML to
			// exercise the loader against genuinely malformed bytes.
			raw := renderRaw(inv)
			if err := writeFile(t, filepath.Join(dir, AwsFileName), raw); err != nil {
				t.Fatal(err)
			}
			_, err := LoadAws(dir)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("LoadAws error = %v, want it to contain %q", err, c.wantErr)
			}
		})
	}
}

// TestLoadGcpScopeAndRoleRefusals pins the GCP snapshot's scope, custom-role
// and predefined-role invariants: a subset entry must be a published
// action, a permission has one reach, and roles are sorted and non-empty.
func TestLoadGcpScopeAndRoleRefusals(t *testing.T) {
	base := func() *Inventory {
		return &Inventory{
			Provider: "gcp",
			Services: []Service{{
				Prefix:      "billing",
				SourceURL:   "https://example.invalid/query",
				RetrievedOn: "2026-10-19",
				Actions:     []string{"budgets.create", "resourceAssociations.create"},
			}},
		}
	}
	cases := []struct {
		name    string
		mutate  func(*Inventory)
		wantErr string
	}{
		{"organization entry not published", func(i *Inventory) { i.Services[0].OrganizationActions = []string{"accounts.close"} }, "not in actions"},
		{"billing entry not published", func(i *Inventory) { i.Services[0].BillingAccountActions = []string{"accounts.close"} }, "not in actions"},
		{"unsupported entry not published", func(i *Inventory) { i.Services[0].CustomRoleUnsupportedActions = []string{"accounts.close"} }, "not in actions"},
		{"two reaches for one permission", func(i *Inventory) {
			i.Services[0].OrganizationActions = []string{"budgets.create"}
			i.Services[0].BillingAccountActions = []string{"budgets.create"}
		}, "is in both"},
		{"role without permissions", func(i *Inventory) {
			i.PredefinedRoles = []PredefinedRole{{Name: "roles/billing.user"}}
		}, "required"},
		{"roles unsorted", func(i *Inventory) {
			i.PredefinedRoles = []PredefinedRole{
				{Name: "roles/billing.user", Permissions: []string{"billing.resourceAssociations.create"}},
				{Name: "roles/billing.costsManager", Permissions: []string{"billing.budgets.create"}},
			}
		}, "not sorted"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := base()
			c.mutate(inv)
			dir := t.TempDir()
			if err := writeFile(t, filepath.Join(dir, GcpFileName), renderRaw(inv)); err != nil {
				t.Fatal(err)
			}
			_, err := LoadGcp(dir)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("LoadGcp error = %v, want it to contain %q", err, c.wantErr)
			}
		})
	}
}

// TestRenderLoadRoundTripGcp proves the renderer writes the scope lists and
// predefined roles the strict loader reads back unchanged, and that Reach,
// CustomRoleUnsupported and PredefinedRole answer from them.
func TestRenderLoadRoundTripGcp(t *testing.T) {
	inv := &Inventory{
		Provider: "gcp",
		Services: []Service{{
			Prefix:                       "billing",
			SourceURL:                    "https://example.invalid/query",
			RetrievedOn:                  "2026-10-19",
			Actions:                      []string{"budgets.create", "resourceAssociations.create"},
			BillingAccountActions:        []string{"budgets.create", "resourceAssociations.create"},
			CustomRoleUnsupportedActions: []string{"budgets.create"},
		}, {
			Prefix:              "resourcemanager",
			SourceURL:           "https://example.invalid/query",
			RetrievedOn:         "2026-10-19",
			Actions:             []string{"folders.create", "projects.get"},
			OrganizationActions: []string{"folders.create"},
		}},
		PredefinedRoles: []PredefinedRole{{Name: "roles/billing.user", Permissions: []string{"billing.resourceAssociations.create"}}},
	}
	dir := t.TempDir()
	if err := writeFile(t, filepath.Join(dir, GcpFileName), Render(inv)); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGcp(dir)
	if err != nil {
		t.Fatalf("LoadGcp: %v", err)
	}
	for permission, want := range map[string]string{
		"billing.budgets.create":         "billing_account",
		"resourcemanager.folders.create": "organization",
		"resourcemanager.projects.get":   "target",
	} {
		if got, ok := loaded.Reach(permission); !ok || got != want {
			t.Errorf("Reach(%s) = %q, %v; want %q", permission, got, ok, want)
		}
	}
	if _, ok := loaded.Reach("billing.budgets.frobnicate"); ok {
		t.Error("Reach of an unpublished permission must report not found")
	}
	if !loaded.CustomRoleUnsupported("billing.budgets.create") || loaded.CustomRoleUnsupported("billing.resourceAssociations.create") {
		t.Error("CustomRoleUnsupported does not answer from custom_role_unsupported_actions")
	}
	if role := loaded.PredefinedRole("roles/billing.user"); role == nil || role.Permissions[0] != "billing.resourceAssociations.create" {
		t.Errorf("PredefinedRole = %+v", role)
	}
}

// TestPrivilegedOf pins how an entry's privilege is derived: the highest
// of its permissions', with IAM's case-insensitive wildcard semantics on
// AWS and Azure and exact names on GCP.
func TestPrivilegedOf(t *testing.T) {
	list, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		provider    string
		permissions []string
		want        string
	}{
		{"gcp", []string{"run.services.create"}, PrivilegeOrdinary},
		{"gcp", []string{"run.services.create", "iam.serviceAccounts.actAs"}, PrivilegeUsesIdentity},
		{"gcp", []string{"iam.serviceAccounts.actAs", "resourcemanager.projects.setIamPolicy"}, PrivilegeGrantsAccess},
		{"gcp", []string{"secretmanager.secrets.setIamPolicy"}, PrivilegeOrdinary},
		{"gcp", []string{"IAM.serviceAccounts.actAs"}, PrivilegeOrdinary},
		{"aws", []string{"iam:passrole"}, PrivilegeUsesIdentity},
		{"aws", []string{"iam:Put*"}, PrivilegeGrantsAccess},
		{"aws", []string{"s3:PutBucketPolicy"}, PrivilegeOrdinary},
		{"azure", []string{"Microsoft.Authorization/roleAssignments/write"}, PrivilegeGrantsAccess},
	}
	for _, c := range cases {
		if got := list.For(c.provider).Of(c.permissions); got != c.want {
			t.Errorf("%s %v: privilege %s, want %s", c.provider, c.permissions, got, c.want)
		}
	}
}

// TestLoadPrivilegedRefusals pins the authored list's invariants.
func TestLoadPrivilegedRefusals(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{"unsorted providers", "providers:\n  - provider: gcp\n    uses_identity: []\n    grants_access: []\n  - provider: aws\n    uses_identity: []\n    grants_access: []\n", "not sorted"},
		{"on both lists", "providers:\n  - provider: aws\n    uses_identity: [iam:PassRole]\n    grants_access: [iam:PassRole]\n", "both lists"},
		{"unsorted list", "providers:\n  - provider: aws\n    uses_identity: []\n    grants_access: [iam:PutRolePolicy, iam:CreateRole]\n", "not sorted"},
		{"unknown field", "providers:\n  - provider: aws\n    grants: []\n", "not found"},
		{"limitable off grants_access", "providers:\n  - provider: aws\n    uses_identity: []\n    grants_access: [iam:CreateRole]\n    limitable: [iam:AttachRolePolicy]\n", "not on grants_access"},
		{"unsorted limitable", "providers:\n  - provider: aws\n    uses_identity: []\n    grants_access: [iam:AttachRolePolicy, iam:CreateRole]\n    limitable: [iam:CreateRole, iam:AttachRolePolicy]\n", "not sorted"},
		{"fenceable off grants_access", "providers:\n  - provider: aws\n    uses_identity: []\n    grants_access: [iam:CreateRole]\n    fenceable: [iam:PutRolePolicy]\n", "not on grants_access"},
		{"duplicate fenceable", "providers:\n  - provider: aws\n    uses_identity: []\n    grants_access: [iam:PutRolePolicy]\n    fenceable: [iam:PutRolePolicy, iam:PutRolePolicy]\n", "duplicates"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := writeFile(t, filepath.Join(dir, PrivilegedFileName), c.raw); err != nil {
				t.Fatal(err)
			}
			_, err := LoadPrivileged(dir)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("LoadPrivileged error = %v, want it to contain %q", err, c.wantErr)
			}
		})
	}
}

// TestRenderLoadRoundTripAzure proves the renderer and the strict loader
// agree on the Azure shape too: split planes, no source_modified (ARM
// publishes none), byte-stably.
func TestRenderLoadRoundTripAzure(t *testing.T) {
	inv := &Inventory{
		Provider: "azure",
		Services: []Service{
			{
				Prefix:      "Microsoft.Network",
				SourceURL:   "https://management.azure.com/providers/Microsoft.Authorization/providerOperations/Microsoft.Network?api-version=2022-04-01&$expand=resourceTypes",
				RetrievedOn: "2026-08-16",
				Actions:     []string{"dnsZones/read", "dnsZones/write"},
			},
			{
				Prefix:      "Microsoft.Storage",
				SourceURL:   "https://management.azure.com/providers/Microsoft.Authorization/providerOperations/Microsoft.Storage?api-version=2022-04-01&$expand=resourceTypes",
				RetrievedOn: "2026-08-16",
				Actions:     []string{"storageAccounts/read"},
				DataActions: []string{"storageAccounts/blobServices/containers/blobs/read"},
			},
		},
	}
	dir := t.TempDir()
	rendered := Render(inv)
	if err := writeFile(t, filepath.Join(dir, AzureFileName), rendered); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadAzure(dir)
	if err != nil {
		t.Fatalf("round-trip load: %v", err)
	}
	if Render(loaded) != rendered {
		t.Error("render -> load -> render is not byte-stable")
	}
}

// TestLoadAzureRefusals pins the Azure loader's structural invariants,
// including the plane lists' own ordering rules and the
// at-least-one-plane requirement.
func TestLoadAzureRefusals(t *testing.T) {
	base := func() *Inventory {
		return &Inventory{
			Provider: "azure",
			Services: []Service{{
				Prefix:      "Microsoft.Network",
				SourceURL:   "https://example.invalid/providerOperations",
				RetrievedOn: "2026-08-16",
				Actions:     []string{"dnsZones/read", "dnsZones/write"},
				DataActions: []string{"someService/data/read"},
			}},
		}
	}
	cases := []struct {
		name    string
		mutate  func(*Inventory)
		wantErr string
	}{
		{"wrong provider", func(i *Inventory) { i.Provider = "aws" }, "provider"},
		{"unsorted data actions", func(i *Inventory) { i.Services[0].DataActions = []string{"b/read", "a/read"} }, "not sorted"},
		{"duplicate data action", func(i *Inventory) { i.Services[0].DataActions = []string{"a/read", "a/read"} }, "duplicates"},
		{"both planes empty", func(i *Inventory) { i.Services[0].Actions = nil; i.Services[0].DataActions = nil }, "no actions"},
		{"missing provenance", func(i *Inventory) { i.Services[0].RetrievedOn = "" }, "required"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := base()
			c.mutate(inv)
			dir := t.TempDir()
			raw := renderRaw(inv)
			if err := writeFile(t, filepath.Join(dir, AzureFileName), raw); err != nil {
				t.Fatal(err)
			}
			_, err := LoadAzure(dir)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("LoadAzure error = %v, want it to contain %q", err, c.wantErr)
			}
		})
	}
}

// TestRenderLoadRoundTripGroups proves the group-shape renderer and its
// strict loader agree: what RenderGroups writes, LoadCloudflare accepts,
// byte-stably -- including names whose ": " would change meaning emitted
// unquoted (the yamlemit contract).
func TestRenderLoadRoundTripGroups(t *testing.T) {
	inv := &GroupInventory{
		Provider:    "cloudflare",
		SourceURL:   "https://api.cloudflare.com/client/v4/accounts/{account_id}/tokens/permission_groups",
		RetrievedOn: "2026-08-22",
		Groups: []PermissionGroup{
			{ID: "1ba6ab4cacdb454b913bbb93e1b8cb8c", Name: "Access: Apps and Policies Read", Scopes: []string{"com.cloudflare.api.account"}},
			{ID: "82e64a83756745bbbb1c9c2701bf816b", Name: "DNS Read", Scopes: []string{"com.cloudflare.api.account.zone"}},
			{ID: "4755a26eedb94da69e1066d98aa820be", Name: "DNS Write", Scopes: []string{"com.cloudflare.api.account.zone"}},
		},
	}
	dir := t.TempDir()
	rendered := RenderGroups(inv)
	if err := writeFile(t, filepath.Join(dir, CloudflareFileName), rendered); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadCloudflare(dir)
	if err != nil {
		t.Fatalf("round-trip load: %v", err)
	}
	if RenderGroups(loaded) != rendered {
		t.Error("render -> load -> render is not byte-stable")
	}
	if !loaded.HasGroup("Access: Apps and Policies Read", "com.cloudflare.api.account") {
		t.Error("the quoted colon-carrying name did not survive the round trip")
	}
}

// TestLoadCloudflareRefusals pins the group loader's structural
// invariants: unsorted or duplicated content refuses loudly rather than
// letting gate results depend on snapshot ordering accidents.
func TestLoadCloudflareRefusals(t *testing.T) {
	base := func() *GroupInventory {
		return &GroupInventory{
			Provider:    "cloudflare",
			SourceURL:   "https://example.invalid/permission_groups",
			RetrievedOn: "2026-08-22",
			Groups: []PermissionGroup{
				{ID: "aaa", Name: "DNS Read", Scopes: []string{"com.cloudflare.api.account.zone"}},
				{ID: "bbb", Name: "DNS Write", Scopes: []string{"com.cloudflare.api.account.zone"}},
			},
		}
	}
	cases := []struct {
		name    string
		mutate  func(*GroupInventory)
		wantErr string
	}{
		{"wrong provider", func(i *GroupInventory) { i.Provider = "aws" }, "provider"},
		{"missing provenance", func(i *GroupInventory) { i.RetrievedOn = "" }, "required"},
		{"no groups", func(i *GroupInventory) { i.Groups = nil }, "no groups"},
		{"duplicate id", func(i *GroupInventory) { i.Groups[1].ID = "aaa" }, "duplicate group id"},
		{"unsorted groups", func(i *GroupInventory) { i.Groups[0], i.Groups[1] = i.Groups[1], i.Groups[0] }, "not sorted"},
		{"empty scopes", func(i *GroupInventory) { i.Groups[0].Scopes = nil }, "no scopes"},
		{"unsorted scopes", func(i *GroupInventory) {
			i.Groups[0].Scopes = []string{"com.cloudflare.api.account.zone", "com.cloudflare.api.account"}
		}, "not sorted"},
		{"duplicate scope", func(i *GroupInventory) {
			i.Groups[0].Scopes = []string{"com.cloudflare.api.account", "com.cloudflare.api.account"}
		}, "duplicates scope"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv := base()
			c.mutate(inv)
			dir := t.TempDir()
			// Render sorts, so unsorted/duplicate cases write raw YAML to
			// exercise the loader against genuinely malformed bytes.
			raw := renderGroupsRaw(inv)
			if err := writeFile(t, filepath.Join(dir, CloudflareFileName), raw); err != nil {
				t.Fatal(err)
			}
			_, err := LoadCloudflare(dir)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("LoadCloudflare error = %v, want it to contain %q", err, c.wantErr)
			}
		})
	}
}

// TestLoadDigitalOceanRefusals pins the DigitalOcean loader's identity
// invariant on the shared Service shape (the structural invariants
// themselves are pinned by the AWS and Azure refusal suites -- one loader
// serves all three).
func TestLoadDigitalOceanRefusals(t *testing.T) {
	inv := &Inventory{
		Provider: "aws",
		Services: []Service{{
			Prefix:      "database",
			SourceURL:   "https://example.invalid/scopes",
			RetrievedOn: "2026-08-22",
			Actions:     []string{"create", "read"},
		}},
	}
	dir := t.TempDir()
	if err := writeFile(t, filepath.Join(dir, DigitalOceanFileName), renderRaw(inv)); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDigitalOcean(dir); err == nil || !strings.Contains(err.Error(), "provider") {
		t.Errorf("LoadDigitalOcean error = %v, want a provider identity refusal", err)
	}
}

// TestLoadAuth0Refusals pins the Auth0 loader's identity invariant on the
// shared Service shape: a DigitalOcean snapshot saved under Auth0's name
// has the same prefix-and-verbs look and must still be refused.
func TestLoadAuth0Refusals(t *testing.T) {
	inv := &Inventory{
		Provider: "digitalocean",
		Services: []Service{{
			Prefix:      "connections",
			SourceURL:   "https://example.invalid/definition",
			RetrievedOn: "2026-09-23",
			Actions:     []string{"create", "read"},
		}},
	}
	dir := t.TempDir()
	if err := writeFile(t, filepath.Join(dir, Auth0FileName), renderRaw(inv)); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAuth0(dir); err == nil || !strings.Contains(err.Error(), "provider") {
		t.Errorf("LoadAuth0 error = %v, want a provider identity refusal", err)
	}
}

// renderGroupsRaw writes a group inventory verbatim, WITHOUT
// RenderGroups's sorting, so refusal tests can present genuinely
// malformed snapshots. Quoting rides the same yamlemit rules as the real
// renderer.
func renderGroupsRaw(inv *GroupInventory) string {
	var b strings.Builder
	b.WriteString("provider: " + inv.Provider + "\n")
	b.WriteString("source_url: " + inv.SourceURL + "\n")
	if inv.RetrievedOn != "" {
		b.WriteString("retrieved_on: \"" + inv.RetrievedOn + "\"\n")
	}
	if len(inv.Groups) == 0 {
		b.WriteString("groups: []\n")
		return b.String()
	}
	b.WriteString("groups:\n")
	for _, group := range inv.Groups {
		b.WriteString("  - id: " + group.ID + "\n")
		b.WriteString("    name: \"" + group.Name + "\"\n")
		if len(group.Scopes) == 0 {
			b.WriteString("    scopes: []\n")
			continue
		}
		b.WriteString("    scopes:\n")
		for _, scope := range group.Scopes {
			b.WriteString("      - " + scope + "\n")
		}
	}
	return b.String()
}

// renderRaw writes an inventory verbatim, WITHOUT Render's sorting, so
// refusal tests can present genuinely malformed snapshots.
func renderRaw(inv *Inventory) string {
	var b strings.Builder
	b.WriteString("provider: " + inv.Provider + "\n")
	b.WriteString("services:\n")
	for _, svc := range inv.Services {
		b.WriteString("  - prefix: " + svc.Prefix + "\n")
		b.WriteString("    source_url: " + svc.SourceURL + "\n")
		if svc.SourceModified != "" {
			b.WriteString("    source_modified: \"" + svc.SourceModified + "\"\n")
		}
		b.WriteString("    retrieved_on: \"" + svc.RetrievedOn + "\"\n")
		if len(svc.Actions) == 0 && len(svc.DataActions) == 0 {
			b.WriteString("    actions: []\n")
			continue
		}
		if len(svc.Actions) > 0 {
			b.WriteString("    actions:\n")
			for _, action := range svc.Actions {
				b.WriteString("      - " + action + "\n")
			}
		}
		if len(svc.NonScopableActions) > 0 {
			b.WriteString("    non_scopable_actions:\n")
			for _, action := range svc.NonScopableActions {
				b.WriteString("      - " + action + "\n")
			}
		}
		for _, list := range []struct {
			key     string
			actions []string
		}{
			{"data_actions", svc.DataActions},
			{"organization_actions", svc.OrganizationActions},
			{"billing_account_actions", svc.BillingAccountActions},
			{"custom_role_unsupported_actions", svc.CustomRoleUnsupportedActions},
		} {
			if len(list.actions) > 0 {
				b.WriteString("    " + list.key + ":\n")
				for _, action := range list.actions {
					b.WriteString("      - " + action + "\n")
				}
			}
		}
	}
	if len(inv.PredefinedRoles) > 0 {
		b.WriteString("predefined_roles:\n")
		for _, role := range inv.PredefinedRoles {
			b.WriteString("  - name: " + role.Name + "\n")
			if len(role.Permissions) == 0 {
				b.WriteString("    permissions: []\n")
				continue
			}
			b.WriteString("    permissions:\n")
			for _, permission := range role.Permissions {
				b.WriteString("      - " + permission + "\n")
			}
		}
	}
	return b.String()
}

func writeFile(t *testing.T, path, content string) error {
	t.Helper()
	return os.WriteFile(path, []byte(content), 0o644)
}

// assignedRolesEntry is one manifest entry's access-granting facts, read
// the same way for every provider.
type assignedRolesEntry struct {
	provider    string
	where       string
	privilege   permissionsv1.PermissionPrivilege
	permissions []string
	assigned    *permissionsv1.AssignedRoles
}

func forEachAssignedRolesEntry(t *testing.T, visit func(entry assignedRolesEntry)) {
	t.Helper()
	forEachManifest(t, func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions) {
		spec := manifest.GetSpec()
		for _, statement := range spec.GetAws().GetStatements() {
			visit(assignedRolesEntry{"aws", provider + "/" + kind + " " + statement.GetSid(), statement.GetPrivilege(), statement.GetActions(), statement.GetAssignedRoles()})
		}
		for _, group := range spec.GetGcp().GetGroups() {
			visit(assignedRolesEntry{"gcp", provider + "/" + kind + " " + group.GetPurpose(), group.GetPrivilege(), group.GetPermissions(), group.GetAssignedRoles()})
		}
		for _, group := range spec.GetAzure().GetGroups() {
			all := append(append([]string{}, group.GetActions()...), group.GetDataActions()...)
			visit(assignedRolesEntry{"azure", provider + "/" + kind + " " + group.GetPurpose(), group.GetPrivilege(), all, group.GetAssignedRoles()})
		}
	})
}

// TestAssignedRolesHoldOnlyLimitablePermissions is the one-way rule: an
// entry carrying assigned_roles says a connection can hold its
// access-granting permissions to a list of roles, so every grants_access
// permission in it must be one its cloud can limit (privileged.yaml's
// limitable line). An entry claiming it otherwise would let a connection
// grant a power whole while its screens said "only these roles". An entry
// without the field is never limited, which is always safe. The roles the
// entry's module always assigns must be on the assignable list (a kind whose
// fixed role no list may hold could never deploy under one), and the actions
// a connection's boundary must allow its roles (fixed_boundary_actions) must
// exist and be ordinary, on whichever AWS statement declares them.
func TestAssignedRolesHoldOnlyLimitablePermissions(t *testing.T) {
	privileged, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatalf("loading privileged list: %v", err)
	}
	list, err := LoadAssignableRoles(repoRoot(t))
	if err != nil {
		t.Fatalf("loading assignable roles: %v", err)
	}
	listed := map[string]map[string]bool{}
	for provider, roles := range AssignableRolesByProvider(list) {
		listed[provider] = map[string]bool{}
		for _, role := range roles {
			// AWS and GCP name a fixed role by id (ARN, roles/...); Azure
			// by its built-in name, the way its manifests name roles.
			listed[provider][role.GetId()] = true
			listed[provider][role.GetName()] = true
		}
	}
	aws, err := LoadAws(packageDir(t))
	if err != nil {
		t.Fatalf("loading aws inventory: %v", err)
	}
	forEachAssignedRolesEntry(t, func(entry assignedRolesEntry) {
		if entry.assigned == nil {
			return
		}
		lines := privileged.For(entry.provider)
		if entry.privilege != permissionsv1.PermissionPrivilege_grants_access {
			t.Errorf("%s: carries assigned_roles but its privilege is %s -- the field limits access-granting permissions, and this entry grants no access", entry.where, entry.privilege)
		}
		if unlimitable := lines.Unlimitable(entry.permissions); len(unlimitable) > 0 {
			t.Errorf("%s: carries assigned_roles, but %v grant access in a way %s cannot limit to a list of roles (not on the limitable line of %s) -- split them into an entry without the field", entry.where, unlimitable, entry.provider, PrivilegedFileName)
		}
		for _, role := range entry.assigned.GetFixedRoles() {
			if !listed[entry.provider][role] {
				t.Errorf("%s: fixed role %s is not on the %s assignable roles list (%s) -- no connection could ever allow what this kind always assigns", entry.where, role, entry.provider, AssignableRolesPath("."))
			}
		}
	})
	forEachManifest(t, func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions) {
		for _, statement := range manifest.GetSpec().GetAws().GetStatements() {
			where := provider + "/" + kind + " " + statement.GetSid()
			boundaryActions := statement.GetFixedBoundaryActions()
			for _, action := range boundaryActions {
				prefix, name, _ := strings.Cut(action, ":")
				if MatchAction(aws.ServiceActions(prefix), name) == 0 {
					t.Errorf("%s: fixed boundary action %s does not exist in the AWS inventory snapshot", where, action)
				}
			}
			if held := privileged.For("aws").Holds(boundaryActions, nil); len(boundaryActions) > 0 && len(held) > 0 {
				t.Errorf("%s: fixed boundary actions hold %v, which grant access or act as another identity -- a connection's boundary must never allow them", where, held)
			}
		}
	})
}

// TestClusterAddonFenceHoldsOnlyFenceablePermissions is the fence's one-way
// rule, assigned_roles' twin: an entry carrying cluster_addon_fence says a
// connection can hold its access-granting permissions inside the fence its
// cloud enforces, so every grants_access permission in it must be one its
// cloud can hold there (privileged.yaml's fenceable line). An entry claiming
// it otherwise would let a connection grant a power whole while its screens
// said "only inside the fence". The fence's AWS boundary is the most a fenced
// role can ever do, so each boundary statement's actions -- a deny's too, or
// it would deny nothing -- must exist in the inventory snapshot, and none may
// grant access or act as another identity.
func TestClusterAddonFenceHoldsOnlyFenceablePermissions(t *testing.T) {
	privileged, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatalf("loading privileged list: %v", err)
	}
	aws, err := LoadAws(packageDir(t))
	if err != nil {
		t.Fatalf("loading aws inventory: %v", err)
	}
	type fencedEntry struct {
		provider    string
		where       string
		privilege   permissionsv1.PermissionPrivilege
		permissions []string
	}
	var fenced []fencedEntry
	forEachManifest(t, func(provider, kind string, manifest *permissionsv1.CatalogKindPermissions) {
		spec := manifest.GetSpec()
		for _, statement := range spec.GetAws().GetStatements() {
			fence := statement.GetClusterAddonFence()
			if fence == nil {
				continue
			}
			where := provider + "/" + kind + " " + statement.GetSid()
			fenced = append(fenced, fencedEntry{"aws", where, statement.GetPrivilege(), statement.GetActions()})
			for _, boundary := range fence.GetBoundaryStatements() {
				boundaryWhere := where + " boundary " + boundary.GetSid()
				for _, action := range boundary.GetActions() {
					prefix, name, _ := strings.Cut(action, ":")
					if MatchAction(aws.ServiceActions(prefix), name) == 0 {
						t.Errorf("%s: action %s does not exist in the AWS inventory snapshot", boundaryWhere, action)
					}
				}
				if held := privileged.For("aws").Holds(boundary.GetActions(), nil); len(held) > 0 {
					t.Errorf("%s: holds %v, which grant access or act as another identity -- the add-on boundary must never reach them", boundaryWhere, held)
				}
			}
		}
		for _, group := range spec.GetAzure().GetGroups() {
			if group.GetClusterAddonFence() == nil {
				continue
			}
			all := append(append([]string{}, group.GetActions()...), group.GetDataActions()...)
			fenced = append(fenced, fencedEntry{"azure", provider + "/" + kind + " " + group.GetPurpose(), group.GetPrivilege(), all})
		}
		for _, group := range spec.GetGcp().GetGroups() {
			if group.GetClusterAddonFence() == nil {
				continue
			}
			fenced = append(fenced, fencedEntry{"gcp", provider + "/" + kind + " " + group.GetPurpose(), group.GetPrivilege(), group.GetPermissions()})
		}
	})
	if len(fenced) == 0 {
		t.Fatal("no manifest entry carries cluster_addon_fence -- the gate would prove nothing")
	}
	for _, entry := range fenced {
		if entry.privilege != permissionsv1.PermissionPrivilege_grants_access {
			t.Errorf("%s: carries cluster_addon_fence but its privilege is %s -- the field fences access-granting permissions, and this entry grants no access", entry.where, entry.privilege)
		}
		if unfenceable := privileged.For(entry.provider).Unfenceable(entry.permissions); len(unfenceable) > 0 {
			t.Errorf("%s: carries cluster_addon_fence, but %v grant access in a way %s cannot hold to the fence (not on the fenceable line of %s) -- split them into an entry without the field", entry.where, unfenceable, entry.provider, PrivilegedFileName)
		}
	}
}

// TestAssignableRolesAreProvenSafe is the proof behind Access Granting's
// list: every role a connection may let Planton assign is read from the
// snapshot of its contents as the cloud publishes them, and refused if it
// holds any permission on the grants_access or uses_identity line -- a role
// that could give anyone more access, or let its holder act as another
// identity (Planton's own included), can never be on the list. Azure's
// notActions are subtracted and wildcards match the way each cloud matches
// them. The snapshot must hold exactly the listed roles, under the names the
// list gives them.
func TestAssignableRolesAreProvenSafe(t *testing.T) {
	privileged, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatalf("loading privileged list: %v", err)
	}
	list, err := LoadAssignableRoles(repoRoot(t))
	if err != nil {
		t.Fatalf("loading assignable roles: %v", err)
	}
	loaders := map[string]func(string) (*Inventory, error){"aws": LoadAws, "azure": LoadAzure, "gcp": LoadGcp}
	for provider, roles := range AssignableRolesByProvider(list) {
		inv, err := loaders[provider](packageDir(t))
		if err != nil {
			t.Fatalf("loading %s inventory: %v", provider, err)
		}
		lines := privileged.For(provider)
		ids := map[string]bool{}
		for _, role := range roles {
			ids[role.GetId()] = true
			contents := inv.AssignableRole(role.GetId())
			if contents == nil {
				t.Errorf("%s role %s (%s) has no snapshot of its contents -- run `make generate-action-inventory ARMS=%s`", provider, role.GetName(), role.GetId(), provider)
				continue
			}
			if contents.Name != role.GetName() {
				t.Errorf("%s role %s: the snapshot names it %q -- the id points at a different role than the list describes", provider, role.GetId(), contents.Name)
			}
			if held := lines.Holds(contents.Actions, contents.NotActions); len(held) > 0 {
				t.Errorf("%s role %s holds %v -- it can grant access or act as another identity, so it can never be on the list", provider, role.GetName(), held)
			}
		}
		for _, contents := range inv.AssignableRoles {
			if !ids[contents.ID] {
				t.Errorf("the %s snapshot records assignable role %s which the list does not name -- run `make generate-action-inventory ARMS=%s`", provider, contents.ID, provider)
			}
		}
	}
}

// TestPrivilegedLimitsAndHolds pins how the one-way rules and the proof read
// the lines: a pattern is unlimitable (unfenceable) when it covers any
// grants_access permission off the limitable (fenceable) line; a role holds a
// listed permission when an allowed pattern covers it and no excluded pattern
// does.
func TestPrivilegedLimitsAndHolds(t *testing.T) {
	list, err := LoadPrivileged(packageDir(t))
	if err != nil {
		t.Fatal(err)
	}
	unlimitable := []struct {
		provider    string
		permissions []string
		want        int
	}{
		{"azure", []string{"Microsoft.Authorization/roleAssignments/write", "Microsoft.Authorization/roleAssignments/delete"}, 0},
		{"azure", []string{"Microsoft.Authorization/roleDefinitions/write"}, 1},
		{"azure", []string{"Microsoft.Authorization/*"}, 1},
		{"aws", []string{"iam:CreateRole", "iam:AttachRolePolicy", "iam:UpdateAssumeRolePolicy", "iam:GetRole"}, 0},
		{"aws", []string{"iam:PutRolePolicy"}, 1},
		{"aws", []string{"iam:PutRolePermissionsBoundary"}, 0},
		{"aws", []string{"iam:DeleteRolePermissionsBoundary"}, 1},
		{"gcp", []string{"resourcemanager.projects.setIamPolicy"}, 0},
		{"gcp", []string{"iam.serviceAccounts.setIamPolicy"}, 1},
	}
	for _, c := range unlimitable {
		if got := list.For(c.provider).Unlimitable(c.permissions); len(got) != c.want {
			t.Errorf("%s %v: unlimitable %v, want %d", c.provider, c.permissions, got, c.want)
		}
	}
	unfenceable := []struct {
		provider    string
		permissions []string
		want        int
	}{
		{"aws", []string{"iam:PutRolePolicy", "iam:GetRolePolicy"}, 0},
		{"aws", []string{"iam:Put*"}, 1},
		{"aws", []string{"iam:CreateRole"}, 1},
		{"azure", []string{"Microsoft.ManagedIdentity/userAssignedIdentities/federatedIdentityCredentials/write", "Microsoft.ManagedIdentity/userAssignedIdentities/federatedIdentityCredentials/read"}, 0},
		{"azure", []string{"Microsoft.Authorization/roleDefinitions/write"}, 1},
		{"gcp", []string{"iam.serviceAccounts.setIamPolicy"}, 1},
	}
	for _, c := range unfenceable {
		if got := list.For(c.provider).Unfenceable(c.permissions); len(got) != c.want {
			t.Errorf("%s %v: unfenceable %v, want %d", c.provider, c.permissions, got, c.want)
		}
	}
	holds := []struct {
		provider          string
		allowed, excluded []string
		want              bool
	}{
		{"azure", []string{"*"}, nil, true},
		{"azure", []string{"*"}, []string{"Microsoft.Authorization/*/Write", "Microsoft.Authorization/*/Delete", "Microsoft.ManagedIdentity/userAssignedIdentities/*"}, false},
		{"azure", []string{"Microsoft.Authorization/*/read", "Microsoft.Network/*"}, nil, false},
		{"azure", []string{"microsoft.authorization/roleassignments/*"}, nil, true},
		{"aws", []string{"iam:*"}, nil, true},
		{"aws", []string{"iam:PassRole"}, nil, true},
		{"aws", []string{"iam:CreateServiceLinkedRole", "ec2:*"}, nil, false},
		{"gcp", []string{"iam.serviceAccounts.actAs"}, nil, true},
		{"gcp", []string{"resourcemanager.projects.get", "logging.logEntries.create"}, nil, false},
	}
	for _, c := range holds {
		if got := list.For(c.provider).Holds(c.allowed, c.excluded); (len(got) > 0) != c.want {
			t.Errorf("%s allowed %v excluded %v: holds %v, want any=%t", c.provider, c.allowed, c.excluded, got, c.want)
		}
	}
}

// TestRenderLoadRoundTripAssignableRoles proves the renderer and the strict
// loader agree on the assignable-role contents, quoting an Azure wildcard
// action YAML would otherwise misread.
func TestRenderLoadRoundTripAssignableRoles(t *testing.T) {
	inv := &Inventory{
		Provider: "azure",
		Services: []Service{{
			Prefix:      "Microsoft.Network",
			SourceURL:   "https://management.azure.com/providers/Microsoft.Authorization/providerOperations/Microsoft.Network?api-version=2022-04-01&$expand=resourceTypes",
			RetrievedOn: "2026-12-04",
			Actions:     []string{"virtualNetworks/subnets/join/action"},
		}},
		AssignableRoles: []AssignableRoleContents{{
			ID:          "4d97b98b-1d4f-4787-a291-c67834d212e7",
			Name:        "Network Contributor",
			SourceURL:   "https://management.azure.com/providers/Microsoft.Authorization/roleDefinitions/4d97b98b-1d4f-4787-a291-c67834d212e7?api-version=2022-04-01",
			RetrievedOn: "2026-12-04",
			Actions:     []string{"*/read", "Microsoft.Network/*"},
			NotActions:  []string{"Microsoft.Authorization/*/Write"},
		}},
	}
	dir := t.TempDir()
	rendered := Render(inv)
	if err := writeFile(t, filepath.Join(dir, AzureFileName), rendered); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadAzure(dir)
	if err != nil {
		t.Fatalf("round-trip load: %v", err)
	}
	if Render(loaded) != rendered {
		t.Error("render -> load -> render is not byte-stable")
	}
	if got := loaded.AssignableRole("4d97b98b-1d4f-4787-a291-c67834d212e7"); got == nil || got.Actions[0] != "*/read" {
		t.Errorf("the wildcard action did not survive the round trip: %+v", got)
	}
}

// Every entry of the dependent-action list names actions AWS's own reference
// defines: an invented parent or dependent would widen the wildcard gate for nothing.
func TestDependentActionsExist(t *testing.T) {
	inv, err := LoadAws(packageDir(t))
	if err != nil {
		t.Fatalf("loading inventory: %v", err)
	}
	dependents, err := LoadDependents(packageDir(t))
	if err != nil {
		t.Fatalf("loading %s: %v", DependentFileName, err)
	}
	for _, entry := range dependents.Aws {
		for _, action := range append([]string{entry.Action}, entry.Dependents...) {
			prefix, name, _ := strings.Cut(action, ":")
			svc := inv.Lookup(prefix)
			if svc == nil || MatchAction(svc.Actions, name) == 0 {
				t.Errorf("%s: %s (under %s) is not an action in AWS's service reference", DependentFileName, action, entry.Action)
			}
		}
	}
}

// Azure's unpublished operations are matched without their namespace, as an
// Inventory service's Actions hold them, so a use's wildcard matches them.
func TestAzureUnpublishedOperationsMatchAWildcard(t *testing.T) {
	list, err := LoadUnpublished(".")
	if err != nil {
		t.Fatalf("loading %s: %v", UnpublishedFileName, err)
	}
	actions := list.AzureActionsIn("Microsoft.DocumentDB")
	if MatchAction(actions, "locations/restorableDatabaseAccounts/*/read") != 2 {
		t.Fatalf("the restorable feeds' wildcard read matches %v", actions)
	}
	if len(list.AzureActionsIn("Microsoft.Storage")) != 0 {
		t.Fatal("a namespace without unpublished operations has none")
	}
}
