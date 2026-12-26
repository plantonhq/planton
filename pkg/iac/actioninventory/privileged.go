package actioninventory

import (
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// PrivilegedFileName is the authored list of privileged permissions inside
// this package's directory. Unlike the snapshots beside it, it is written
// by hand: no provider publishes which of its permissions let a principal
// act as another identity or grant access across an account, so the line
// is drawn here, once, and every reader takes it from here.
const PrivilegedFileName = "privileged.yaml"

// The privilege values, spelled as the permissions schema's
// PermissionPrivilege enum spells them.
const (
	PrivilegeOrdinary     = "ordinary"
	PrivilegeUsesIdentity = "uses_identity"
	PrivilegeGrantsAccess = "grants_access"
)

// Privileged is the authored privileged-permission list for every provider
// whose manifests carry a privilege.
type Privileged struct {
	Providers []PrivilegedProvider `yaml:"providers"`
}

// PrivilegedProvider is one provider's privileged permissions, in the
// provider's own exact spelling.
type PrivilegedProvider struct {
	// Provider is the catalog provider directory name (e.g. "gcp").
	Provider string `yaml:"provider"`
	// UsesIdentity lets a resource run as an identity that already exists.
	UsesIdentity []string `yaml:"uses_identity"`
	// GrantsAccess changes who holds power over the whole account.
	GrantsAccess []string `yaml:"grants_access"`
	// Limitable is the part of GrantsAccess the provider's cloud can hold to
	// a list of roles: an entry that carries assigned_roles may hold only
	// these access-granting permissions.
	Limitable []string `yaml:"limitable"`
	// Fenceable is the part of GrantsAccess the provider's cloud can hold to
	// the cluster add-on fence: an entry that carries cluster_addon_fence may
	// hold only these access-granting permissions.
	Fenceable []string `yaml:"fenceable"`
}

// LoadPrivileged reads and strictly parses the authored list and enforces
// its invariants: providers sorted and unique, each list sorted and
// unique, no permission on both uses_identity and grants_access, and every
// limitable and fenceable permission also on grants_access.
func LoadPrivileged(dir string) (*Privileged, error) {
	raw, err := os.ReadFile(path.Join(dir, PrivilegedFileName))
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(string(raw)))
	decoder.KnownFields(true)
	list := &Privileged{}
	if err := decoder.Decode(list); err != nil {
		return nil, fmt.Errorf("parse %s: %w", PrivilegedFileName, err)
	}
	for i, provider := range list.Providers {
		if provider.Provider == "" {
			return nil, fmt.Errorf("%s: provider %d has no name", PrivilegedFileName, i)
		}
		if i > 0 && list.Providers[i-1].Provider >= provider.Provider {
			return nil, fmt.Errorf("%s: providers not sorted or duplicated at %q", PrivilegedFileName, provider.Provider)
		}
		if err := checkActionList(PrivilegedFileName, provider.Provider, "uses_identity", provider.UsesIdentity); err != nil {
			return nil, err
		}
		if err := checkActionList(PrivilegedFileName, provider.Provider, "grants_access", provider.GrantsAccess); err != nil {
			return nil, err
		}
		if err := checkActionList(PrivilegedFileName, provider.Provider, "limitable", provider.Limitable); err != nil {
			return nil, err
		}
		if err := checkActionList(PrivilegedFileName, provider.Provider, "fenceable", provider.Fenceable); err != nil {
			return nil, err
		}
		for _, permission := range provider.UsesIdentity {
			if containsString(provider.GrantsAccess, permission) {
				return nil, fmt.Errorf("%s: %s permission %q is on both lists", PrivilegedFileName, provider.Provider, permission)
			}
		}
		for _, permission := range provider.Limitable {
			if !containsString(provider.GrantsAccess, permission) {
				return nil, fmt.Errorf("%s: %s limitable permission %q is not on grants_access -- only a power that grants access can be limited to a list of roles", PrivilegedFileName, provider.Provider, permission)
			}
		}
		for _, permission := range provider.Fenceable {
			if !containsString(provider.GrantsAccess, permission) {
				return nil, fmt.Errorf("%s: %s fenceable permission %q is not on grants_access -- only a power that grants access needs the cluster add-on fence", PrivilegedFileName, provider.Provider, permission)
			}
		}
	}
	return list, nil
}

// For returns one provider's lists, or nil when the provider carries no
// privilege.
func (p *Privileged) For(provider string) *PrivilegedProvider {
	for i := range p.Providers {
		if p.Providers[i].Provider == provider {
			return &p.Providers[i]
		}
	}
	return nil
}

// Of returns the privilege of a set of permissions: the highest of theirs.
// AWS and Azure evaluate action names case-insensitively and a manifest
// action may be a wildcard pattern, so a pattern covering a listed
// permission carries its privilege; GCP permission names are exact.
func (p *PrivilegedProvider) Of(permissions []string) string {
	privilege := PrivilegeOrdinary
	for _, permission := range permissions {
		if p.matches(p.GrantsAccess, permission) {
			return PrivilegeGrantsAccess
		}
		if p.matches(p.UsesIdentity, permission) {
			privilege = PrivilegeUsesIdentity
		}
	}
	return privilege
}

// Unlimitable returns the permissions of a set that grant access and that
// the provider's cloud cannot hold to a list of roles -- the ones an entry
// carrying assigned_roles may never hold. A permission is matched the way Of
// matches it: a pattern covering a listed grants_access permission counts
// as that permission, and is limitable only when every grants_access
// permission it covers is.
func (p *PrivilegedProvider) Unlimitable(permissions []string) []string {
	return p.outside(p.Limitable, permissions)
}

// Unfenceable returns the permissions of a set that grant access and that
// the provider's cloud cannot hold to the cluster add-on fence -- the ones an
// entry carrying cluster_addon_fence may never hold. Matching is Unlimitable's:
// a pattern is fenceable only when every grants_access permission it covers
// is.
func (p *PrivilegedProvider) Unfenceable(permissions []string) []string {
	return p.outside(p.Fenceable, permissions)
}

// outside returns the permissions of a set that cover a grants_access
// permission missing from line.
func (p *PrivilegedProvider) outside(line, permissions []string) []string {
	var found []string
	for _, permission := range permissions {
		for _, granted := range p.GrantsAccess {
			if !p.matches([]string{granted}, permission) {
				continue
			}
			if !containsString(line, granted) {
				found = append(found, permission)
				break
			}
		}
	}
	return found
}

// Holds returns the provider's grants_access and uses_identity
// permissions a role holds, given what the role allows and what it excludes
// (an Azure role's notActions; nothing elsewhere). A permission is held when
// some allowed pattern covers it and no excluded pattern does. Matching is
// the provider's own: case-insensitive with "*" and "?" wildcards on AWS and
// Azure, so "iam:*" or "Microsoft.Authorization/*" holds every listed
// permission it covers; exact names on GCP.
func (p *PrivilegedProvider) Holds(allowed, excluded []string) []string {
	var held []string
	for _, permission := range append(append([]string{}, p.GrantsAccess...), p.UsesIdentity...) {
		granted := false
		for _, pattern := range allowed {
			if p.patternCovers(pattern, permission) {
				granted = true
				break
			}
		}
		for _, pattern := range excluded {
			if granted && p.patternCovers(pattern, permission) {
				granted = false
			}
		}
		if granted {
			held = append(held, permission)
		}
	}
	return held
}

// patternCovers reports whether one of a role's action patterns covers a
// listed permission, in the provider's matching semantics.
func (p *PrivilegedProvider) patternCovers(pattern, permission string) bool {
	if p.Provider == "gcp" {
		return pattern == permission
	}
	return globMatch(strings.ToLower(pattern), strings.ToLower(permission))
}

func (p *PrivilegedProvider) matches(listed []string, permission string) bool {
	if p.Provider == "gcp" {
		return containsString(listed, permission)
	}
	pattern := strings.ToLower(permission)
	for _, name := range listed {
		if globMatch(pattern, strings.ToLower(name)) {
			return true
		}
	}
	return false
}
