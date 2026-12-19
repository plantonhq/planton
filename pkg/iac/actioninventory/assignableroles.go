package actioninventory

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	assignablerolesv1 "github.com/plantonhq/planton/iac/assignableroles/v1"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// AssignableRolesPath is the authored list of roles a connection may let
// Planton assign, per cloud. It lives with the catalog's other central
// documents because the catalog bundle carries it to the platform, which
// reads the roles, their ids and their sentences from the release it deploys
// with; the proof that every role on it is safe lives here, beside the
// privileged list it is proven against.
func AssignableRolesPath(repoRoot string) string {
	return filepath.Join(repoRoot, "catalog", "_permissions", "assignable-roles.yaml")
}

var (
	// azureRoleDefinitionID is a built-in role definition's id: a GUID,
	// identical in every tenant.
	azureRoleDefinitionID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// awsManagedPolicyARN is an AWS managed policy's ARN; customer-managed
	// policies (an account id in place of "aws") are never assignable.
	awsManagedPolicyARN = regexp.MustCompile(`^arn:aws:iam::aws:policy/([A-Za-z0-9_+=,.@-]+/)*[A-Za-z0-9_+=,.@-]+$`)
	// gcpPredefinedRole is a predefined role's name; custom roles
	// (projects/.../roles/..., organizations/.../roles/...) are never
	// assignable.
	gcpPredefinedRole = regexp.MustCompile(`^roles/[A-Za-z0-9_.]+$`)
)

// LoadAssignableRoles reads and strictly parses the authored list and
// enforces its invariants: every role carries a name, an id in its cloud's
// own form and a sentence; each cloud's roles are sorted by name and unique
// by name and by id; an AWS id is the managed policy's ARN ending in its
// name; a GCP id is the role's resource name (roles/...) and its name the
// role's title; and no role carries contents, nor the list AWS's privileged
// lines, which are only ever joined at build time.
func LoadAssignableRoles(repoRoot string) (*assignablerolesv1.AssignableRoles, error) {
	path := AssignableRolesPath(repoRoot)
	list := &assignablerolesv1.AssignableRoles{}
	if err := protobufyaml.Load(path, list); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if list.GetKind() != "AssignableRoles" {
		return nil, fmt.Errorf("%s: kind is %q, want AssignableRoles", path, list.GetKind())
	}
	if list.GetSpec().GetAwsPrivileged() != nil {
		return nil, fmt.Errorf("%s: sets aws_privileged, which is never authored -- the catalog bundle joins it from %s (AssignableRolesWithContents)", path, PrivilegedFileName)
	}
	for provider, roles := range AssignableRolesByProvider(list) {
		names := map[string]bool{}
		ids := map[string]bool{}
		for i, role := range roles {
			where := fmt.Sprintf("%s: %s role %d (%q)", path, provider, i, role.GetName())
			if role.GetName() == "" || role.GetId() == "" || strings.TrimSpace(role.GetSentence()) == "" {
				return nil, fmt.Errorf("%s: name, id, and sentence are all required", where)
			}
			if names[role.GetName()] || ids[role.GetId()] {
				return nil, fmt.Errorf("%s: listed twice", where)
			}
			if role.GetContents() != nil {
				return nil, fmt.Errorf("%s: sets contents, which are never authored -- the catalog bundle joins them from the inventory snapshot (AssignableRolesWithContents)", where)
			}
			names[role.GetName()] = true
			ids[role.GetId()] = true
			if i > 0 && roles[i-1].GetName() > role.GetName() {
				return nil, fmt.Errorf("%s: %s roles not sorted by name", path, provider)
			}
			switch provider {
			case "azure":
				if !azureRoleDefinitionID.MatchString(role.GetId()) {
					return nil, fmt.Errorf("%s: id %q is not a built-in role definition GUID (lowercase)", where, role.GetId())
				}
			case "aws":
				if !awsManagedPolicyARN.MatchString(role.GetId()) || !strings.HasSuffix(role.GetId(), "/"+role.GetName()) {
					return nil, fmt.Errorf("%s: id %q is not the AWS managed policy ARN of %s", where, role.GetId(), role.GetName())
				}
			case "gcp":
				// GCP's name is the role's title, which the fetcher proves
				// against Google's roles.get; the id is its resource name.
				if !gcpPredefinedRole.MatchString(role.GetId()) || gcpPredefinedRole.MatchString(role.GetName()) {
					return nil, fmt.Errorf("%s: id %q is not a predefined role's resource name (roles/<name>), or name %q is not the role's title", where, role.GetId(), role.GetName())
				}
			}
		}
	}
	return list, nil
}

// AssignableRolesByProvider returns the list's roles keyed by the catalog
// provider directory name each cloud's manifests live under.
func AssignableRolesByProvider(list *assignablerolesv1.AssignableRoles) map[string][]*assignablerolesv1.AssignableRole {
	return map[string][]*assignablerolesv1.AssignableRole{
		"azure": list.GetSpec().GetAzure(),
		"aws":   list.GetSpec().GetAws(),
		"gcp":   list.GetSpec().GetGcp(),
	}
}

// InventoryDir is where the committed inventory snapshots live in a
// repository checkout.
func InventoryDir(repoRoot string) string {
	return filepath.Join(repoRoot, "pkg", "iac", "actioninventory")
}

// AssignableRolesWithContents is the authored list with AWS's privileged
// lines joined from privileged.yaml and every role's contents joined from the
// inventory snapshots -- the same contents the
// proof (TestAssignableRolesAreProvenSafe) reads, so what the catalog
// bundle ships is exactly what was proven safe. A role the snapshot does not
// hold, or holds under a different name, is refused: the list and the
// snapshot disagree, and `make generate-action-inventory ARMS=<cloud>` is the
// fix. AWS actions are kept as the policy writes them (wildcards
// unexpanded), because the proof matches patterns with IAM's own semantics
// and a permissions boundary built from them must allow exactly what the
// policy allows.
func AssignableRolesWithContents(repoRoot string) (*assignablerolesv1.AssignableRoles, error) {
	list, err := LoadAssignableRoles(repoRoot)
	if err != nil {
		return nil, err
	}
	dir := InventoryDir(repoRoot)
	privileged, err := LoadPrivileged(dir)
	if err != nil {
		return nil, err
	}
	aws := privileged.For("aws")
	if aws == nil {
		return nil, fmt.Errorf("%s draws no lines for aws -- the platform refuses a customer's own policy by them", PrivilegedFileName)
	}
	list.GetSpec().AwsPrivileged = &assignablerolesv1.PrivilegedLines{
		UsesIdentity: append([]string(nil), aws.UsesIdentity...),
		GrantsAccess: append([]string(nil), aws.GrantsAccess...),
	}
	loaders := map[string]func(string) (*Inventory, error){"aws": LoadAws, "azure": LoadAzure, "gcp": LoadGcp}
	for provider, roles := range AssignableRolesByProvider(list) {
		if len(roles) == 0 {
			continue
		}
		inv, err := loaders[provider](dir)
		if err != nil {
			return nil, fmt.Errorf("loading the %s inventory snapshot: %w", provider, err)
		}
		for _, role := range roles {
			contents := inv.AssignableRole(role.GetId())
			if contents == nil {
				return nil, fmt.Errorf("%s role %s (%s) has no snapshot of its contents -- run `make generate-action-inventory ARMS=%s`", provider, role.GetName(), role.GetId(), provider)
			}
			if contents.Name != role.GetName() {
				return nil, fmt.Errorf("%s role %s: the snapshot names it %q -- the list and the snapshot disagree; run `make generate-action-inventory ARMS=%s`", provider, role.GetId(), contents.Name, provider)
			}
			role.Contents = &assignablerolesv1.AssignableRoleContents{
				Actions:        append([]string(nil), contents.Actions...),
				NotActions:     append([]string(nil), contents.NotActions...),
				SourceUrl:      contents.SourceURL,
				Version:        contents.Version,
				RetrievedOn:    contents.RetrievedOn,
				DataActions:    append([]string(nil), contents.DataActions...),
				NotDataActions: append([]string(nil), contents.NotDataActions...),
			}
		}
	}
	return list, nil
}
