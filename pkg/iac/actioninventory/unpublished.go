package actioninventory

import (
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// UnpublishedFileName is the authored list of actions a cloud checks although
// its own published list of operations does not name them: AWS actions AWS
// refuses by name that its service reference doesn't list, and Azure
// operations Azure documents and enforces that its provider operations don't
// list. The published list is the gate's source of truth for which actions
// exist, so an action missing from it reads as invented; these are the
// exceptions, each carrying the evidence that the cloud checks it.
const UnpublishedFileName = "unpublished.yaml"

// Unpublished is the authored list.
type Unpublished struct {
	Aws   []UnpublishedAction      `yaml:"aws"`
	Azure []UnpublishedAzureAction `yaml:"azure"`
}

// UnpublishedAzureAction is one Azure operation Azure enforces without listing
// it in its provider operations.
type UnpublishedAzureAction struct {
	// Action is the operation, namespace first, e.g.
	// "Microsoft.DocumentDB/locations/restorableDatabaseAccounts/restorableSqlDatabases/read".
	Action string `yaml:"action"`
	// Evidence is where Azure documents it and what a role without it met,
	// with the date seen: the proof that Azure checks it.
	Evidence string `yaml:"evidence"`
}

// UnpublishedAction is one action AWS checks without publishing it.
type UnpublishedAction struct {
	// Action is the action, e.g. "apigateway:TagResource".
	Action string `yaml:"action"`
	// Refusal is AWS's refusal naming the action, with the date it was seen:
	// the evidence that AWS checks it.
	Refusal string `yaml:"refusal"`
	// ResourceTypes are the service reference's resource types the refusals
	// named the action on (by the reference's own names), so the
	// resource-type snapshot can say which grants cover it.
	ResourceTypes []string `yaml:"resource_types"`
}

// LoadUnpublished reads and strictly parses the authored list: entries
// sorted and unique by action, each with the refusal that proves it.
func LoadUnpublished(dir string) (*Unpublished, error) {
	raw, err := os.ReadFile(path.Join(dir, UnpublishedFileName))
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(string(raw)))
	decoder.KnownFields(true)
	list := &Unpublished{}
	if err := decoder.Decode(list); err != nil {
		return nil, fmt.Errorf("parse %s: %w", UnpublishedFileName, err)
	}
	for i, entry := range list.Aws {
		if entry.Action == "" || strings.TrimSpace(entry.Refusal) == "" || len(entry.ResourceTypes) == 0 {
			return nil, fmt.Errorf("%s: aws entry %d needs an action, the refusal that names it, and the resource types it was refused on", UnpublishedFileName, i)
		}
		if i > 0 && list.Aws[i-1].Action >= entry.Action {
			return nil, fmt.Errorf("%s: aws entries not sorted or duplicated at %q", UnpublishedFileName, entry.Action)
		}
	}
	for i, entry := range list.Azure {
		if !strings.Contains(entry.Action, "/") || strings.TrimSpace(entry.Evidence) == "" {
			return nil, fmt.Errorf("%s: azure entry %d needs an operation, namespace first, and the evidence that Azure checks it", UnpublishedFileName, i)
		}
		if i > 0 && list.Azure[i-1].Action >= entry.Action {
			return nil, fmt.Errorf("%s: azure entries not sorted or duplicated at %q", UnpublishedFileName, entry.Action)
		}
	}
	return list, nil
}

// AzureActionsIn returns the unpublished operations of one Azure namespace,
// without the namespace (as an Inventory service's Actions hold them), so a
// gate matches a wildcard against the published and unpublished operations
// together.
func (u *Unpublished) AzureActionsIn(namespace string) []string {
	var out []string
	prefix := strings.ToLower(namespace) + "/"
	for _, entry := range u.Azure {
		if strings.HasPrefix(strings.ToLower(entry.Action), prefix) {
			out = append(out, entry.Action[len(prefix):])
		}
	}
	return out
}

// Has reports whether AWS checks an action its reference does not publish.
// Azure's unpublished operations are read through AzureActionsIn.
func (u *Unpublished) Has(action string) bool {
	for _, entry := range u.Aws {
		if entry.Action == action {
			return true
		}
	}
	return false
}

// ResourceTypesByService returns, per service prefix, each unpublished
// action's name and the resource types it applies to.
func (u *Unpublished) ResourceTypesByService() map[string]map[string][]string {
	out := map[string]map[string][]string{}
	for _, entry := range u.Aws {
		prefix, name, ok := strings.Cut(entry.Action, ":")
		if !ok {
			continue
		}
		if out[prefix] == nil {
			out[prefix] = map[string][]string{}
		}
		out[prefix][name] = entry.ResourceTypes
	}
	return out
}
