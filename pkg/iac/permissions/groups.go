package permissions

import (
	"sort"
	"strings"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
)

// Group is one entry of a kind's permission manifest, whatever its provider:
// an AWS statement, a GCP, Azure, Cloudflare, DigitalOcean, Auth0 or Stripe
// group, a DigitalOcean Spaces grant, or a Kubernetes rule. A proof records
// which groups its identity held by Key; the verdict, the prover and the
// provenance writer all read a manifest through this one view, so they agree
// on what a group is.
type Group struct {
	// Key names the group within its kind: an AWS statement's sid, a group's
	// purpose, a Kubernetes rule's "<api groups>/<resources>:<verbs>".
	Key string
	// Permissions are the group's actions, permissions, scopes or verbs,
	// each as the identity is granted it.
	Permissions []string
	Provenance  permissionsv1.Provenance
	// Condition is the spec field that turns the group on; nil when every
	// deployment needs it.
	Condition *permissionsv1.PermissionCondition
	// Reach is where the group is granted; target for providers whose
	// manifests carry no reach.
	Reach permissionsv1.PermissionReach
}

// Groups lists a manifest's groups in manifest order.
func Groups(manifest *permissionsv1.CatalogKindPermissions) []Group {
	spec := manifest.GetSpec()
	var groups []Group
	for _, s := range spec.GetAws().GetStatements() {
		groups = append(groups, Group{s.GetSid(), s.GetActions(), s.GetProvenance(), s.GetCondition(), reachOrTarget(s.GetReach())})
	}
	for _, g := range spec.GetGcp().GetGroups() {
		groups = append(groups, Group{g.GetPurpose(), g.GetPermissions(), g.GetProvenance(), g.GetCondition(), reachOrTarget(g.GetReach())})
	}
	for _, g := range spec.GetAzure().GetGroups() {
		perms := append(append([]string{}, g.GetActions()...), g.GetDataActions()...)
		groups = append(groups, Group{g.GetPurpose(), perms, g.GetProvenance(), g.GetCondition(), permissionsv1.PermissionReach_target})
	}
	for _, r := range spec.GetKubernetes().GetRules() {
		groups = append(groups, Group{KubernetesRuleKey(r), kubernetesRulePermissions(r), r.GetProvenance(), r.GetCondition(), permissionsv1.PermissionReach_target})
	}
	for _, g := range spec.GetCloudflare().GetGroups() {
		groups = append(groups, Group{g.GetPurpose(), []string{g.GetName() + "@" + g.GetScope()}, g.GetProvenance(), g.GetCondition(), permissionsv1.PermissionReach_target})
	}
	for _, g := range spec.GetDigitalOcean().GetGroups() {
		groups = append(groups, Group{g.GetPurpose(), g.GetScopes(), g.GetProvenance(), g.GetCondition(), permissionsv1.PermissionReach_target})
	}
	for _, g := range spec.GetDigitalOcean().GetSpacesGrants() {
		groups = append(groups, Group{g.GetPurpose(), []string{g.GetPermission()}, g.GetProvenance(), g.GetCondition(), permissionsv1.PermissionReach_target})
	}
	for _, g := range spec.GetAuth0().GetGroups() {
		groups = append(groups, Group{g.GetPurpose(), g.GetScopes(), g.GetProvenance(), g.GetCondition(), permissionsv1.PermissionReach_target})
	}
	for _, g := range spec.GetStripe().GetGroups() {
		var perms []string
		for _, p := range g.GetPermissions() {
			perms = append(perms, p.GetResource()+":"+p.GetAccess())
		}
		groups = append(groups, Group{g.GetPurpose(), perms, g.GetProvenance(), g.GetCondition(), permissionsv1.PermissionReach_target})
	}
	return groups
}

// KubernetesRuleKey names a Kubernetes rule, which carries no name of its
// own: its API groups, resources and verbs, each sorted and comma-joined, as
// "<api groups>/<resources>:<verbs>" (the core group is "").
func KubernetesRuleKey(rule *permissionsv1.KubernetesRule) string {
	return KubernetesRuleKeyOf(rule.GetApiGroups(), rule.GetResources(), rule.GetVerbs())
}

// KubernetesRuleKeyOf is KubernetesRuleKey from a rule's three lists, for a
// reader that holds them as plain strings (a YAML node walker).
func KubernetesRuleKeyOf(apiGroups, resources, verbs []string) string {
	return sortedJoin(apiGroups) + "/" + sortedJoin(resources) + ":" + sortedJoin(verbs)
}

func kubernetesRulePermissions(rule *permissionsv1.KubernetesRule) []string {
	var perms []string
	for _, group := range rule.GetApiGroups() {
		for _, resource := range rule.GetResources() {
			for _, verb := range rule.GetVerbs() {
				perms = append(perms, group+"/"+resource+":"+verb)
			}
		}
	}
	return perms
}

func sortedJoin(values []string) string {
	sorted := append([]string{}, values...)
	sort.Strings(sorted)
	return strings.Join(sorted, ",")
}

func reachOrTarget(reach permissionsv1.PermissionReach) permissionsv1.PermissionReach {
	if reach == permissionsv1.PermissionReach_permission_reach_unspecified {
		return permissionsv1.PermissionReach_target
	}
	return reach
}

// HeldGroups is the groups an identity built from the manifest holds for a
// deployment whose acts set the given specs: every group with no condition,
// plus each conditional group whose spec field some act sets
// (ConditionNeeded, the rule the platform's runner policy reads). It is what
// a declared lane grants, and what its proof records as held.
func HeldGroups(manifest *permissionsv1.CatalogKindPermissions, specs []map[string]interface{}) []Group {
	var held []Group
	for _, g := range Groups(manifest) {
		if ConditionNeeded(g.Condition.GetSpecFieldSet(), specs) {
			held = append(held, g)
		}
	}
	return held
}
