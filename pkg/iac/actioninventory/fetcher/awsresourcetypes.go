package main

import (
	"fmt"
	"github.com/plantonhq/planton/pkg/iac/actioninventory"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/plantonhq/planton/pkg/iac/actioninventory/awsresourcetypes"
	"github.com/plantonhq/planton/pkg/iac/permissions"
)

// refreshAwsResourceTypes rewrites the AWS resource-type snapshot
// (pkg/iac/actioninventory/awsresourcetypes/aws-resource-types.yaml): for
// every AWS action a committed permissions manifest names, the resource
// types the service reference says it applies to, and each type's ARN
// formats. It is its own arm because it reads only the public service
// reference, while the AWS arm also reads managed policies through a
// signed-in AWS CLI: refreshing what needs no credential never waits on one
// that does.
func refreshAwsResourceTypes(repoRoot string) error {
	referenced, err := referencedAwsActions(repoRoot)
	if err != nil {
		return err
	}
	if len(referenced) == 0 {
		return fmt.Errorf("no AWS actions found in any permissions manifest -- nothing to record")
	}

	unpublished, err := actioninventory.LoadUnpublished(filepath.Join(repoRoot, "pkg", "iac", "actioninventory"))
	if err != nil {
		return err
	}
	unpublishedBy := unpublished.ResourceTypesByService()

	client := &http.Client{Timeout: 60 * time.Second}
	index, err := fetchIndex(client)
	if err != nil {
		return err
	}

	prefixes := make([]string, 0, len(referenced))
	for prefix := range referenced {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)

	today := time.Now().UTC().Format("2006-01-02")
	snapshot := &awsresourcetypes.Snapshot{}
	for _, prefix := range prefixes {
		entry, ok := index[prefix]
		if !ok {
			return fmt.Errorf("service prefix %q (used by a permissions manifest) does not exist in the AWS service reference -- the prefix itself is wrong", prefix)
		}
		svc, err := fetchServiceResourceTypes(client, entry.URL, referenced[prefix], unpublishedBy[prefix])
		if err != nil {
			return fmt.Errorf("service %q: %w", prefix, err)
		}
		svc.Prefix = prefix
		svc.SourceURL = entry.URL
		svc.SourceModified = time.Unix(entry.Modified, 0).UTC().Format("2006-01-02")
		svc.RetrievedOn = today
		snapshot.Services = append(snapshot.Services, svc)
	}

	rendered := awsresourcetypes.Render(snapshot)
	if _, err := awsresourcetypes.Parse([]byte(rendered)); err != nil {
		return fmt.Errorf("the refreshed snapshot does not hold its own invariants: %w", err)
	}
	out := filepath.Join(repoRoot, "pkg", "iac", "actioninventory", "awsresourcetypes", awsresourcetypes.FileName)
	if err := os.WriteFile(out, []byte(rendered), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote the resource types of %d service(s) to %s\n", len(snapshot.Services), out)
	return nil
}

// fetchServiceResourceTypes reads one service's reference document and
// keeps the actions the manifests name (each a name or an IAM wildcard
// pattern, matched case-insensitively), the resource types those actions
// apply to, and each type's ARN formats.
func fetchServiceResourceTypes(client *http.Client, url string, names []string, unpublished map[string][]string) (awsresourcetypes.Service, error) {
	var doc struct {
		Actions []struct {
			Name      string `json:"Name"`
			Resources []struct {
				Name string `json:"Name"`
			} `json:"Resources"`
		} `json:"Actions"`
		Resources []struct {
			Name       string   `json:"Name"`
			ARNFormats []string `json:"ARNFormats"`
		} `json:"Resources"`
	}
	if err := getJSON(client, url, &doc); err != nil {
		return awsresourcetypes.Service{}, err
	}
	formats := map[string][]string{}
	for _, resource := range doc.Resources {
		formats[resource.Name] = resource.ARNFormats
	}

	kept := map[string]bool{}
	actionsOf := map[string]map[string]bool{}
	for _, name := range names {
		matched := false
		for _, action := range doc.Actions {
			if !nameMatches(name, action.Name) {
				continue
			}
			matched = true
			kept[action.Name] = true
			for _, resource := range action.Resources {
				if len(formats[resource.Name]) == 0 {
					return awsresourcetypes.Service{}, fmt.Errorf("action %s names resource type %q, which the reference gives no ARN format", action.Name, resource.Name)
				}
				if actionsOf[resource.Name] == nil {
					actionsOf[resource.Name] = map[string]bool{}
				}
				actionsOf[resource.Name][action.Name] = true
			}
		}
		if !matched {
			// An action AWS checks without publishing it applies to the
			// resource types its refusals named (unpublished.yaml).
			resourceTypes, listed := unpublished[name]
			if !listed {
				return awsresourcetypes.Service{}, fmt.Errorf("a permissions manifest names %q, which the reference does not publish and unpublished.yaml does not list -- the action inventory's gate refuses it too", name)
			}
			kept[name] = true
			for _, resource := range resourceTypes {
				if len(formats[resource]) == 0 {
					return awsresourcetypes.Service{}, fmt.Errorf("unpublished.yaml gives %s resource type %q, which the reference gives no ARN format", name, resource)
				}
				if actionsOf[resource] == nil {
					actionsOf[resource] = map[string]bool{}
				}
				actionsOf[resource][name] = true
			}
		}
	}

	svc := awsresourcetypes.Service{Actions: sortedKeys(kept)}
	for _, name := range sortedKeys(boolKeys(actionsOf)) {
		arnFormats := append([]string(nil), formats[name]...)
		sort.Strings(arnFormats)
		svc.ResourceTypes = append(svc.ResourceTypes, awsresourcetypes.ResourceType{
			Name:       name,
			ArnFormats: dedupe(arnFormats),
			Actions:    sortedKeys(actionsOf[name]),
		})
	}
	return svc, nil
}

// referencedAwsActions collects every AWS action name (or IAM wildcard
// pattern) the committed permissions manifests name, by service prefix.
func referencedAwsActions(repoRoot string) (map[string][]string, error) {
	discovered, err := permissions.Discover(repoRoot)
	if err != nil {
		return nil, err
	}
	sets := map[string]map[string]bool{}
	for provider, kinds := range discovered {
		for _, kind := range kinds {
			manifest, err := permissions.Load(repoRoot, provider, kind)
			if err != nil {
				return nil, err
			}
			for _, statement := range manifest.GetSpec().GetAws().GetStatements() {
				for _, action := range statement.GetActions() {
					prefix, name, found := strings.Cut(action, ":")
					if !found {
						return nil, fmt.Errorf("%s/%s: action %q has no service prefix", provider, kind, action)
					}
					prefix = strings.ToLower(prefix)
					if sets[prefix] == nil {
						sets[prefix] = map[string]bool{}
					}
					sets[prefix][name] = true
				}
			}
		}
	}
	referenced := make(map[string][]string, len(sets))
	for prefix, names := range sets {
		referenced[prefix] = sortedKeys(names)
	}
	return referenced, nil
}

// nameMatches is IAM's action-name match: case-insensitive, "*" any run,
// "?" any one character. Action names hold no "/", so path.Match's glob is
// IAM's.
func nameMatches(pattern, action string) bool {
	matched, err := path.Match(strings.ToLower(pattern), strings.ToLower(action))
	return err == nil && matched
}

func boolKeys[V any](m map[string]V) map[string]bool {
	keys := make(map[string]bool, len(m))
	for key := range m {
		keys[key] = true
	}
	return keys
}

func dedupe(sorted []string) []string {
	out := sorted[:0]
	for i, value := range sorted {
		if i == 0 || sorted[i-1] != value {
			out = append(out, value)
		}
	}
	return out
}
