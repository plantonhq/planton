//go:build !codegen
// +build !codegen

package providerparity

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pkg/errors"

	"github.com/plantonhq/planton/pkg/iac/tofu/providerlocks"
)

// DefaultSchemaDir is repo-root-relative (where the CLI runs). Tests read the
// directory by its bare name because `go test` runs with the package directory
// as cwd. The artifacts are loaded from the repo tree, NOT go:embed-ded: they
// are repo-audit data that grows with every provider program, and embedding
// them would carry megabytes into the customer-facing binary for data only
// repo gates read.
const DefaultSchemaDir = "pkg/providerparity/schemas"

// Schema is the committed, distilled description of ONE Terraform provider at
// ONE pinned version -- the provider describing itself via
// `providers schema -json`, reduced to what parity accounting reads: resource
// names and their configurable argument surface. Descriptions are dropped
// (the design floor for modeling a field remains the provider source at the
// pin); data sources are out of scope (parity accounting is over resources).
type Schema struct {
	// Provider is the registry short name and artifact identity, e.g.
	// "google", "google-beta". Loaders key on this field, never on filenames.
	Provider string `json:"provider"`
	// Source is the full registry address, e.g. "hashicorp/google".
	Source string `json:"source"`
	// Version is the exact resolved release the artifact was distilled from,
	// e.g. "6.55.0" -- the named pin parity is declared against.
	Version string `json:"version"`
	// ProviderConfig is the provider's own configuration block: the arguments
	// a `provider "<name>" {}` block accepts (assume_role, default_tags,
	// endpoints, ...). The provider-config accounting reads it the same way
	// depth accounting reads resource blocks. Named ProviderConfig because
	// Provider (above) is the artifact's identity field.
	ProviderConfig *Block `json:"providerConfig,omitempty"`
	// Resources maps resource type (e.g. "google_storage_bucket") to its
	// root configuration block.
	Resources map[string]*Block `json:"resources"`
}

// Block is one configuration block: its direct attributes plus nested blocks.
type Block struct {
	Attributes map[string]*Attribute   `json:"attributes,omitempty"`
	Blocks     map[string]*NestedBlock `json:"blocks,omitempty"`
	Deprecated bool                    `json:"deprecated,omitempty"`
}

// Attribute is one provider argument. Computed-only attributes (Computed set,
// neither Required nor Optional) are provider outputs, not configuration --
// they are kept in the artifact for output-parity work but excluded from the
// configurable surface.
//
// An attribute carries exactly one of Type and NestedType. The Terraform
// plugin framework describes a structured argument as a NESTED ATTRIBUTE
// (`nested_type`: child attributes plus a nesting mode) where the older SDK
// used a nested block; Cloudflare's and Stripe's providers use it almost
// everywhere. An attribute whose Type is an object (or a list, set or map of
// objects) is structured too. Both shapes are configuration a kind must
// account for leaf by leaf, exactly like a nested block's attributes.
type Attribute struct {
	// Type is the provider's own type expression, passed through verbatim
	// (a JSON string like "string" or an array like ["list","string"]).
	Type json.RawMessage `json:"type,omitempty"`
	// NestedType holds a nested attribute's children; nil for a typed one.
	NestedType *NestedAttributes `json:"nestedType,omitempty"`
	Required   bool              `json:"required,omitempty"`
	Optional   bool              `json:"optional,omitempty"`
	Computed   bool              `json:"computed,omitempty"`
	Sensitive  bool              `json:"sensitive,omitempty"`
	Deprecated bool              `json:"deprecated,omitempty"`
}

// NestedAttributes is a nested attribute's children and its nesting mode
// ("single", "list", "set", "map").
type NestedAttributes struct {
	NestingMode string                `json:"nestingMode,omitempty"`
	Attributes  map[string]*Attribute `json:"attributes,omitempty"`
}

// NestedBlock is a named nested configuration block and its nesting mode
// ("single", "list", "set", "map").
type NestedBlock struct {
	NestingMode string `json:"nestingMode,omitempty"`
	Block       *Block `json:"block,omitempty"`
}

// Arg is one configurable argument flattened to a dotted path, e.g.
// "lifecycle_rule.condition.age". The unit the total-accounting check
// matches, maps, or requires an exclusion for.
type Arg struct {
	Path       string
	Required   bool
	Sensitive  bool
	Deprecated bool // set on the attribute itself or inherited from a deprecated enclosing block
	// IntOrString marks a Kubernetes IntOrString leaf (a number or a name;
	// the Kubernetes lane only).
	IntOrString bool
}

// ConfigurableArgs flattens a block's configurable surface (Required or
// Optional attributes; computed-only excluded) into sorted dotted paths,
// descending nested blocks, nested attributes and object-typed attributes
// alike, so a setting is a leaf whatever shape the provider declares it in.
// A collection's elements carry no index or key in the path
// ("rules.action", never "rules.0.action"), matching how the spec census
// walks repeated and map fields. prefix is empty for a resource's root block.
func (b *Block) ConfigurableArgs(prefix string) []Arg {
	var args []Arg
	b.collectArgs(prefix, b.Deprecated, &args)
	sort.Slice(args, func(i, j int) bool { return args[i].Path < args[j].Path })
	return args
}

func joinPath(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

func (b *Block) collectArgs(prefix string, deprecated bool, out *[]Arg) {
	collectAttributeArgs(b.Attributes, prefix, deprecated, false, out)
	for name, nb := range b.Blocks {
		if nb.Block == nil {
			continue
		}
		path := joinPath(prefix, name)
		dep := deprecated || nb.Block.Deprecated
		before := len(*out)
		nb.Block.collectArgs(path, dep, out)
		if len(*out) == before {
			// A block with nothing configurable inside is a presence flag
			// (Google's `pubsub_wrapper {}`): declaring it is the whole
			// setting, so it is one leaf, as an empty message is in the
			// spec census.
			*out = append(*out, Arg{Path: path, Deprecated: dep})
		}
	}
}

// collectAttributeArgs emits each configurable attribute as a leaf, or, when
// it is structured and has configurable children, descends into the children
// instead: the children are the settings, and a parent the accounting could
// match as one opaque leaf would hide every one of them. A structured
// attribute whose children are all computed stays a leaf -- setting it at all
// is the configuration. Computed-only attributes are outputs and are skipped
// with their whole subtree. Deprecation and sensitivity flow down.
func collectAttributeArgs(attrs map[string]*Attribute, prefix string, deprecated, sensitive bool, out *[]Arg) {
	for name, a := range attrs {
		if !a.Required && !a.Optional {
			continue // computed-only: an output, not configuration
		}
		path := joinPath(prefix, name)
		dep := deprecated || a.Deprecated
		sens := sensitive || a.Sensitive
		if children := a.Children(); hasConfigurable(children) {
			collectAttributeArgs(children, path, dep, sens, out)
			continue
		}
		*out = append(*out, Arg{
			Path:        path,
			Required:    a.Required,
			Sensitive:   sens,
			Deprecated:  dep,
			IntOrString: string(a.Type) == `"`+intOrStringType+`"`,
		})
	}
}

func hasConfigurable(attrs map[string]*Attribute) bool {
	for _, a := range attrs {
		if a.Required || a.Optional {
			return true
		}
	}
	return false
}

// Children returns a structured attribute's child attributes: a nested
// attribute's own children, or the fields of an object type expression
// (`["object",{...}]`, optionally wrapped once in list, set or map). An
// object type's fields inherit the parent's configurability: a field named in
// the object's optional-attribute list (the type expression's third element)
// is optional, every other field is as required as its parent. Returns nil
// for a scalar or a collection of scalars.
func (a *Attribute) Children() map[string]*Attribute {
	if a.NestedType != nil {
		return a.NestedType.Attributes
	}
	return objectFields(a.Type, a.Required)
}

func objectFields(typ json.RawMessage, required bool) map[string]*Attribute {
	var expr []json.RawMessage
	if len(typ) == 0 || json.Unmarshal(typ, &expr) != nil || len(expr) < 2 {
		return nil
	}
	var kind string
	if json.Unmarshal(expr[0], &kind) != nil {
		return nil
	}
	switch kind {
	case "list", "set", "map":
		return objectFields(expr[1], required)
	case "object":
	default:
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(expr[1], &fields) != nil {
		return nil
	}
	optional := map[string]bool{}
	if len(expr) > 2 {
		var names []string
		if json.Unmarshal(expr[2], &names) == nil {
			for _, n := range names {
				optional[n] = true
			}
		}
	}
	children := make(map[string]*Attribute, len(fields))
	for name, ft := range fields {
		opt := optional[name] || !required
		children[name] = &Attribute{Type: ft, Required: !opt, Optional: opt}
	}
	return children
}

// ConfigurableArgCount is the size of the non-deprecated configurable
// surface -- the denominator-side unit of depth parity.
func (b *Block) ConfigurableArgCount() int {
	n := 0
	for _, a := range b.ConfigurableArgs("") {
		if !a.Deprecated {
			n++
		}
	}
	return n
}

// LockedVersion returns the release a dependency lock names for a provider
// source address ("hashicorp/google"). Lock addresses are registry-qualified
// ("registry.opentofu.org/hashicorp/google"), so the match is on the trailing
// source. The canonical lock is the one place the catalog records which
// release every OpenTofu module runs, which makes it the only valid answer to
// "which version is parity measured at".
func LockedVersion(lock providerlocks.Lock, source string) (string, bool) {
	for address, locked := range lock {
		if address == source || strings.HasSuffix(address, "/"+source) {
			return locked.Version, true
		}
	}
	return "", false
}

// LoadSchemas reads every artifact in dir and returns them keyed by provider
// name. Artifact identity comes from the content's `provider` field, never
// from the filename (filenames carry the version for humans and diffs).
// Exactly one artifact per provider: a second one means a stale artifact
// survived a pin bump, which would make "the pin" ambiguous -- fail loudly.
func LoadSchemas(dir string) (map[string]*Schema, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "reading schema dir %s", dir)
	}
	schemas := map[string]*Schema{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json.gz") {
			continue
		}
		s, err := ReadSchemaFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		if prev, ok := schemas[s.Provider]; ok {
			return nil, errors.Errorf(
				"two schema artifacts for provider %q in %s (versions %s and %s) -- remove the stale one; the pin must be unambiguous",
				s.Provider, dir, prev.Version, s.Version)
		}
		schemas[s.Provider] = s
	}
	return schemas, nil
}

// LoadSchema returns dir's artifact for one provider, failing plainly when it
// is absent (the artifact is committed; absence means the distiller was never
// run for this provider or the tree is incomplete).
func LoadSchema(dir, provider string) (*Schema, error) {
	schemas, err := LoadSchemas(dir)
	if err != nil {
		return nil, err
	}
	s, ok := schemas[provider]
	if !ok {
		return nil, errors.Errorf(
			"no schema artifact for provider %q in %s -- run `make generate-provider-schemas`",
			provider, dir)
	}
	return s, nil
}

// ReadSchemaFile decodes one gzipped JSON artifact.
func ReadSchemaFile(path string) (*Schema, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.Wrapf(err, "opening schema artifact %s", path)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, errors.Wrapf(err, "schema artifact %s is not valid gzip", path)
	}
	defer zr.Close()
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, errors.Wrapf(err, "decompressing schema artifact %s", path)
	}
	var s Schema
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, errors.Wrapf(err, "schema artifact %s is not valid JSON", path)
	}
	if s.Provider == "" || s.Version == "" {
		return nil, errors.Errorf("schema artifact %s carries no provider/version identity", path)
	}
	return &s, nil
}

// WriteSchemaFile writes s to dir as <provider>-<version>.json.gz, first
// removing any existing artifact with the same provider identity so a pin
// bump replaces the artifact instead of accumulating versions. Output is
// deterministic (encoding/json sorts map keys; gzip header left empty), so
// re-distilling an unchanged pin produces a byte-identical file.
func WriteSchemaFile(dir string, s *Schema) (string, error) {
	existing, err := LoadSchemas(dir)
	if err != nil && !os.IsNotExist(errors.Cause(err)) {
		return "", err
	}
	if prev, ok := existing[s.Provider]; ok {
		stale := filepath.Join(dir, prev.Provider+"-"+prev.Version+".json.gz")
		if err := os.Remove(stale); err != nil && !os.IsNotExist(err) {
			return "", errors.Wrapf(err, "removing stale artifact %s", stale)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", errors.Wrapf(err, "creating schema dir %s", dir)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return "", errors.Wrap(err, "encoding schema")
	}
	path := filepath.Join(dir, s.Provider+"-"+s.Version+".json.gz")
	f, err := os.Create(path)
	if err != nil {
		return "", errors.Wrapf(err, "creating %s", path)
	}
	zw := gzip.NewWriter(f)
	if _, err := zw.Write(raw); err != nil {
		f.Close()
		return "", errors.Wrapf(err, "writing %s", path)
	}
	if err := zw.Close(); err != nil {
		f.Close()
		return "", errors.Wrapf(err, "finalizing %s", path)
	}
	return path, f.Close()
}
