// Package providerschema reads what OpenTofu says about the providers a module uses:
// `tofu providers schema -json`, run in an initialized module. Each resource type's block names
// its attributes and nested blocks, and whether each is required, optional or computed -- the
// provider's own word on which values a person sets and which the cloud fills in.
//
// Two readers use it: the provider-parity distiller, which measures what a kind exposes against
// what the provider can configure, and the drift rule (package driftsettings), which leaves out a
// value only the provider computes. The output is large (tens of megabytes for a module that also
// loads AWS), so a resource type's block is decoded only when it is asked for.
package providerschema

import (
	"encoding/json"
	"strings"
	"sync"

	"github.com/pkg/errors"
)

// Schemas is one `tofu providers schema -json` output, keyed by provider address
// ("registry.opentofu.org/cloudflare/cloudflare"), the same address a plan names as a resource's
// provider_name.
type Schemas struct {
	FormatVersion   string               `json:"format_version"`
	ProviderSchemas map[string]*Provider `json:"provider_schemas"`
}

// Provider is one provider's schema: its own configuration block and its resource types, each
// kept undecoded until asked for.
type Provider struct {
	Provider        ResourceSchema             `json:"provider"`
	ResourceSchemas map[string]json.RawMessage `json:"resource_schemas"`

	mu      sync.Mutex
	decoded map[string]*Block
}

// ResourceSchema wraps a block, as the output nests it.
type ResourceSchema struct {
	Block Block `json:"block"`
}

// Block is a resource's (or a nested block's) attributes and nested blocks.
type Block struct {
	Attributes map[string]*Attribute `json:"attributes"`
	BlockTypes map[string]*BlockType `json:"block_types"`
	Deprecated bool                  `json:"deprecated"`
}

// Attribute is one argument or value of a block. NestedType is the plugin framework's nested
// attribute: a structured value described by child attributes instead of a type expression.
type Attribute struct {
	Type       json.RawMessage `json:"type"`
	NestedType *NestedType     `json:"nested_type"`
	Required   bool            `json:"required"`
	Optional   bool            `json:"optional"`
	Computed   bool            `json:"computed"`
	Sensitive  bool            `json:"sensitive"`
	Deprecated bool            `json:"deprecated"`
}

// ComputedOnly reports whether only the provider sets the value: computed, and neither required
// nor optional, so no configuration can name it.
func (a *Attribute) ComputedOnly() bool {
	return a.Computed && !a.Optional && !a.Required
}

// NestedType is a nested attribute's children and how they nest: single, list, set or map.
type NestedType struct {
	Attributes  map[string]*Attribute `json:"attributes"`
	NestingMode string                `json:"nesting_mode"`
}

// BlockType is a nested block and how it nests: single, group, list, set or map.
type BlockType struct {
	NestingMode string `json:"nesting_mode"`
	Block       Block  `json:"block"`
}

// Decode reads a `tofu providers schema -json` output.
func Decode(data []byte) (*Schemas, error) {
	var schemas Schemas
	if err := json.Unmarshal(data, &schemas); err != nil {
		return nil, errors.Wrap(err, "failed to read the providers' schema")
	}
	return &schemas, nil
}

// Provider is the provider at the exact address a plan names; nil when the output holds none.
func (s *Schemas) Provider(address string) *Provider {
	return s.ProviderSchemas[address]
}

// ForSource is the provider whose address ends in source ("cloudflare/cloudflare"), whatever
// registry host the engine wrote; nil when none does.
func (s *Schemas) ForSource(source string) *Provider {
	for address, provider := range s.ProviderSchemas {
		if strings.HasSuffix(address, "/"+source) {
			return provider
		}
	}
	return nil
}

// Resource is a resource type's block; nil, with no error, when the provider has no such type.
func (p *Provider) Resource(resourceType string) (*Block, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if block, ok := p.decoded[resourceType]; ok {
		return block, nil
	}
	raw, ok := p.ResourceSchemas[resourceType]
	if !ok {
		return nil, nil
	}
	var schema ResourceSchema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, errors.Wrapf(err, "failed to read the schema of %s", resourceType)
	}
	if p.decoded == nil {
		p.decoded = map[string]*Block{}
	}
	p.decoded[resourceType] = &schema.Block
	return &schema.Block, nil
}

// ResourceTypes are the provider's resource type names, in no order.
func (p *Provider) ResourceTypes() []string {
	names := make([]string, 0, len(p.ResourceSchemas))
	for name := range p.ResourceSchemas {
		names = append(names, name)
	}
	return names
}
