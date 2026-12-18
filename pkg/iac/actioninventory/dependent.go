package actioninventory

import (
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// DependentFileName is the authored list of AWS dependent actions inside this
// package's directory: what AWS checks, against Resource "*", while another
// action runs. AWS's machine-readable service reference does not publish
// them, so they are written by hand, each citing the page that states it.
const DependentFileName = "dependent.yaml"

// Dependents is the authored dependent-action list.
type Dependents struct {
	Aws []DependentAction `yaml:"aws"`
}

// DependentAction is one AWS action and the actions AWS also checks while it runs.
type DependentAction struct {
	// Action is the action that is called, e.g. "ecr:CreateRepositoryCreationTemplate".
	Action string `yaml:"action"`
	// Dependents are the actions AWS also checks, against Resource "*".
	Dependents []string `yaml:"dependents"`
	// Source is the AWS page that lists them.
	Source string `yaml:"source"`
}

// LoadDependents reads and strictly parses the authored list: entries sorted
// and unique by action, each naming its dependents (sorted, unique) and its source.
func LoadDependents(dir string) (*Dependents, error) {
	raw, err := os.ReadFile(path.Join(dir, DependentFileName))
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(string(raw)))
	decoder.KnownFields(true)
	list := &Dependents{}
	if err := decoder.Decode(list); err != nil {
		return nil, fmt.Errorf("parse %s: %w", DependentFileName, err)
	}
	for i, entry := range list.Aws {
		if entry.Action == "" || entry.Source == "" {
			return nil, fmt.Errorf("%s: aws entry %d needs an action and the source that lists its dependents", DependentFileName, i)
		}
		if i > 0 && list.Aws[i-1].Action >= entry.Action {
			return nil, fmt.Errorf("%s: aws entries not sorted or duplicated at %q", DependentFileName, entry.Action)
		}
		if len(entry.Dependents) == 0 {
			return nil, fmt.Errorf("%s: %s names no dependents", DependentFileName, entry.Action)
		}
		if err := checkActionList(DependentFileName, "aws", entry.Action, entry.Dependents); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// DependentsOf is every action that depends on one of the given actions: the
// actions a principal granted those may also be granted on Resource "*".
func (d *Dependents) DependentsOf(granted []string) map[string]bool {
	out := map[string]bool{}
	for _, entry := range d.Aws {
		if !containsString(granted, entry.Action) {
			continue
		}
		for _, dependent := range entry.Dependents {
			out[dependent] = true
		}
	}
	return out
}
