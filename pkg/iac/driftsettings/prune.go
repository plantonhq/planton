package driftsettings

import "github.com/plantonhq/planton/pkg/iac/tofu/providerschema"

// PruneComputed returns a copy of a resource's value without the attributes its provider alone
// sets (providerschema.Attribute.ComputedOnly), at every depth the schema describes: nested
// attributes and nested blocks, single, list, set or map. A key the schema doesn't name is kept,
// so a value whose shape the schema doesn't describe is compared whole and drift is never hidden
// by a schema that is out of step. A nil block keeps everything.
func PruneComputed(value interface{}, block *providerschema.Block) interface{} {
	if block == nil {
		return value
	}
	object, ok := value.(map[string]interface{})
	if !ok {
		return value
	}
	pruned := make(map[string]interface{}, len(object))
	for key, child := range object {
		if attribute, ok := block.Attributes[key]; ok && attribute != nil {
			if attribute.ComputedOnly() {
				continue
			}
			if nested := attribute.NestedType; nested != nil {
				child = pruneNested(child, nested.NestingMode, &providerschema.Block{Attributes: nested.Attributes})
			}
		} else if blockType, ok := block.BlockTypes[key]; ok && blockType != nil {
			child = pruneNested(child, blockType.NestingMode, &blockType.Block)
		}
		pruned[key] = child
	}
	return pruned
}

// pruneNested prunes a nested value by how it nests: one object (single, group), a list or set of
// objects, or a map of objects.
func pruneNested(value interface{}, nestingMode string, block *providerschema.Block) interface{} {
	switch nestingMode {
	case "list", "set":
		items, ok := value.([]interface{})
		if !ok {
			return value
		}
		pruned := make([]interface{}, len(items))
		for i, item := range items {
			pruned[i] = PruneComputed(item, block)
		}
		return pruned
	case "map":
		entries, ok := value.(map[string]interface{})
		if !ok {
			return value
		}
		pruned := make(map[string]interface{}, len(entries))
		for key, entry := range entries {
			pruned[key] = PruneComputed(entry, block)
		}
		return pruned
	default:
		return PruneComputed(value, block)
	}
}
