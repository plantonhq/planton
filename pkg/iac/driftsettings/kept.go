package driftsettings

import (
	"bytes"
	"encoding/json"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/iac/tofu/providerschema"
)

// A setting the module may leave to the cloud is an attribute the provider marks optional and
// computed: when the module leaves it unset, the provider keeps whatever the cloud holds (a VM's
// ephemeral external address, which Google releases when the VM stops). The cloud may change
// such a value at any time and a deploy keeps the cloud's value, so the change is never drift: no
// apply would put it back. When a deploy would change it, the module declares it, and the change
// is drift like any other.
//
// An ordinary plan of the same input answers the question (Planned): the refresh-only plan finds
// what changed, and the ordinary plan says, attribute by attribute, whether a deploy would change
// it. A reader asks the ordinary plan only when a change touches such an attribute
// (TouchesLeftToTheCloud), and one that can't ask it keeps every change.

// Planned is what an ordinary plan would do to one resource: its value as the cloud holds it now
// (the plan's "before"), its value after a deploy ("after"), and the parts of "after" a deploy
// only learns when it applies ("after_unknown").
type Planned struct {
	Before       interface{}
	After        interface{}
	AfterUnknown interface{}
}

// PlannedChanges reads an ordinary plan's resource_changes (`tofu show -json`) by resource
// address, numbers kept in the engine's own digits.
func PlannedChanges(planJSON []byte) (map[string]Planned, error) {
	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Before       interface{} `json:"before"`
				After        interface{} `json:"after"`
				AfterUnknown interface{} `json:"after_unknown"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	decoder := json.NewDecoder(bytes.NewReader(planJSON))
	decoder.UseNumber()
	if err := decoder.Decode(&plan); err != nil {
		return nil, errors.Wrap(err, "failed to read the ordinary plan")
	}
	planned := make(map[string]Planned, len(plan.ResourceChanges))
	for _, change := range plan.ResourceChanges {
		planned[change.Address] = Planned{Before: change.Change.Before, After: change.Change.After, AfterUnknown: change.Change.AfterUnknown}
	}
	return planned, nil
}

// TouchesLeftToTheCloud reports whether before and after differ in an attribute the module may
// leave to the cloud, at any depth the schema describes outside a set. A nil block touches
// nothing.
func TouchesLeftToTheCloud(before, after interface{}, block *providerschema.Block) bool {
	touched := false
	walkLeftToTheCloud(before, after, nil, block, func(key string, b, a map[string]interface{}, _ *Planned) {
		if !SameSetting(b[key], a[key]) {
			touched = true
		}
	})
	return touched
}

// PruneKeptByDeploy returns copies of a drifted resource's two values without each attribute the
// module leaves to the cloud that a deploy would keep as the cloud holds it: optional and
// computed, the same in the ordinary plan's before and after, and known before the plan applies.
// It descends single blocks, lists and maps of objects but never a set, whose items have no
// stable place to match, so an attribute inside a set is always kept. A nil block keeps
// everything.
func PruneKeptByDeploy(before, after interface{}, planned Planned, block *providerschema.Block) (interface{}, interface{}) {
	before, after = copyValue(before), copyValue(after)
	walkLeftToTheCloud(before, after, &planned, block, func(key string, b, a map[string]interface{}, p *Planned) {
		if keptByDeploy(key, p) {
			delete(b, key)
			delete(a, key)
		}
	})
	return before, after
}

// keptByDeploy reports whether the ordinary plan, at this level, leaves key as the cloud holds it.
func keptByDeploy(key string, p *Planned) bool {
	if p == nil {
		return false
	}
	if unknown, _ := p.AfterUnknown.(map[string]interface{}); unknown != nil && !IsUnset(unknown[key]) && unknown[key] != false {
		return false
	}
	pb, _ := p.Before.(map[string]interface{})
	pa, _ := p.After.(map[string]interface{})
	if pb == nil || pa == nil {
		return false
	}
	return SameSetting(pb[key], pa[key])
}

// walkLeftToTheCloud calls visit for every optional and computed attribute of before or after,
// following the schema through nested attributes and blocks that nest one object, a list or a
// map, never a set. planned, when given, is followed down the same path and handed to visit at
// each level; it is nil where the plan holds nothing at that place.
func walkLeftToTheCloud(before, after interface{}, planned *Planned, block *providerschema.Block, visit func(key string, b, a map[string]interface{}, p *Planned)) {
	b, _ := before.(map[string]interface{})
	a, _ := after.(map[string]interface{})
	if block == nil || (b == nil && a == nil) {
		return
	}
	if b == nil {
		b = map[string]interface{}{}
	}
	if a == nil {
		a = map[string]interface{}{}
	}
	for _, key := range unionKeys(b, a) {
		var nestingMode string
		var child *providerschema.Block
		if attribute, ok := block.Attributes[key]; ok && attribute != nil {
			if attribute.Optional && attribute.Computed {
				visit(key, b, a, planned)
				continue
			}
			if attribute.NestedType == nil {
				continue
			}
			nestingMode, child = attribute.NestedType.NestingMode, &providerschema.Block{Attributes: attribute.NestedType.Attributes}
		} else if blockType, ok := block.BlockTypes[key]; ok && blockType != nil {
			nestingMode, child = blockType.NestingMode, &blockType.Block
		} else {
			continue
		}
		inner := planned.at(func(v interface{}) interface{} { return keyOf(v, key) })
		switch nestingMode {
		case "set":
		case "list":
			bl, _ := b[key].([]interface{})
			al, _ := a[key].([]interface{})
			for i := 0; i < max(len(bl), len(al)); i++ {
				walkLeftToTheCloud(itemOf(bl, i), itemOf(al, i), inner.at(func(v interface{}) interface{} { return itemOf(v, i) }), child, visit)
			}
		case "map":
			bm, _ := b[key].(map[string]interface{})
			am, _ := a[key].(map[string]interface{})
			for _, entry := range unionKeys(bm, am) {
				walkLeftToTheCloud(bm[entry], am[entry], inner.at(func(v interface{}) interface{} { return keyOf(v, entry) }), child, visit)
			}
		default:
			walkLeftToTheCloud(b[key], a[key], inner, child, visit)
		}
	}
}

// at follows a step down each of the plan's three values; nil stays nil.
func (p *Planned) at(step func(interface{}) interface{}) *Planned {
	if p == nil {
		return nil
	}
	return &Planned{Before: step(p.Before), After: step(p.After), AfterUnknown: step(p.AfterUnknown)}
}

func keyOf(v interface{}, key string) interface{} {
	m, _ := v.(map[string]interface{})
	return m[key]
}

func itemOf(v interface{}, i int) interface{} {
	items, _ := v.([]interface{})
	if i < len(items) {
		return items[i]
	}
	return nil
}

func unionKeys(a, b map[string]interface{}) []string {
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// copyValue copies the objects and lists of a decoded JSON value, so pruning one never changes
// the value it was read from.
func copyValue(v interface{}) interface{} {
	switch value := v.(type) {
	case map[string]interface{}:
		copied := make(map[string]interface{}, len(value))
		for k, child := range value {
			copied[k] = copyValue(child)
		}
		return copied
	case []interface{}:
		copied := make([]interface{}, len(value))
		for i, child := range value {
			copied[i] = copyValue(child)
		}
		return copied
	}
	return v
}
