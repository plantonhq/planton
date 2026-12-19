package actioninventory

import (
	"fmt"
	"os"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// CheckedOnStarFileName is the authored list of AWS actions AWS checks against
// Resource "*" although its service reference lists resource types for them:
// create calls whose own resource has no ARN until they return. Written by
// hand, each with its evidence, because the reference does not say which of an
// action's resource types are its own and which are only ones it may name.
const CheckedOnStarFileName = "checked-on-star.yaml"

// CheckedOnStar is the authored list.
type CheckedOnStar struct {
	Aws []CheckedOnStarAction `yaml:"aws"`
}

// CheckedOnStarAction is one action AWS authorizes on "*".
type CheckedOnStarAction struct {
	// Action is the action, e.g. "bedrock:CreateGuardrail".
	Action string `yaml:"action"`
	// Why says what AWS checks and the evidence.
	Why string `yaml:"why"`
	// Source is the AWS page that grants it on "*".
	Source string `yaml:"source"`
}

// LoadCheckedOnStar reads and strictly parses the authored list: entries
// sorted and unique by action, each with its evidence and source.
func LoadCheckedOnStar(dir string) (*CheckedOnStar, error) {
	raw, err := os.ReadFile(path.Join(dir, CheckedOnStarFileName))
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(string(raw)))
	decoder.KnownFields(true)
	list := &CheckedOnStar{}
	if err := decoder.Decode(list); err != nil {
		return nil, fmt.Errorf("parse %s: %w", CheckedOnStarFileName, err)
	}
	for i, entry := range list.Aws {
		if entry.Action == "" || strings.TrimSpace(entry.Why) == "" || entry.Source == "" {
			return nil, fmt.Errorf("%s: aws entry %d needs an action, why AWS checks it on \"*\", and the source", CheckedOnStarFileName, i)
		}
		if i > 0 && list.Aws[i-1].Action >= entry.Action {
			return nil, fmt.Errorf("%s: aws entries not sorted or duplicated at %q", CheckedOnStarFileName, entry.Action)
		}
	}
	return list, nil
}

// Has reports whether AWS checks an action against Resource "*".
func (c *CheckedOnStar) Has(action string) bool {
	for _, entry := range c.Aws {
		if entry.Action == action {
			return true
		}
	}
	return false
}
