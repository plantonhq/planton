//go:build !codegen
// +build !codegen

package providerparity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/plantonhq/planton/pkg/iac/tofu/providerlocks"
)

// fixtureSchema exercises every distillation shape: required/optional/
// computed-only/sensitive/deprecated attributes, nested blocks (including a
// deprecated one whose args must inherit deprecation), and a deprecated
// resource.
func fixtureSchema() *Schema {
	return &Schema{
		Provider: "google",
		Source:   "hashicorp/google",
		Version:  "6.50.0",
		Resources: map[string]*Block{
			"google_storage_bucket": {
				Attributes: map[string]*Attribute{
					"name":      {Type: json.RawMessage(`"string"`), Required: true},
					"location":  {Type: json.RawMessage(`"string"`), Optional: true},
					"self_link": {Type: json.RawMessage(`"string"`), Computed: true},
					"secret":    {Type: json.RawMessage(`"string"`), Optional: true, Sensitive: true},
					"old_knob":  {Type: json.RawMessage(`"string"`), Optional: true, Deprecated: true},
				},
				Blocks: map[string]*NestedBlock{
					"lifecycle_rule": {
						NestingMode: "list",
						Block: &Block{
							Attributes: map[string]*Attribute{"age": {Optional: true}},
							Blocks: map[string]*NestedBlock{
								"condition": {
									NestingMode: "single",
									Block: &Block{
										Attributes: map[string]*Attribute{"prefix": {Optional: true}},
									},
								},
							},
						},
					},
					"legacy_block": {
						NestingMode: "list",
						Block: &Block{
							Deprecated: true,
							Attributes: map[string]*Attribute{"value": {Optional: true}},
						},
					},
				},
			},
			"google_legacy_thing": {
				Deprecated: true,
				Attributes: map[string]*Attribute{"name": {Required: true}},
			},
		},
	}
}

func TestConfigurableArgs(t *testing.T) {
	bucket := fixtureSchema().Resources["google_storage_bucket"]

	args := bucket.ConfigurableArgs("")
	byPath := map[string]Arg{}
	for _, a := range args {
		byPath[a.Path] = a
	}

	want := map[string]Arg{
		"name":                            {Path: "name", Required: true},
		"location":                        {Path: "location"},
		"secret":                          {Path: "secret", Sensitive: true},
		"old_knob":                        {Path: "old_knob", Deprecated: true},
		"lifecycle_rule.age":              {Path: "lifecycle_rule.age"},
		"lifecycle_rule.condition.prefix": {Path: "lifecycle_rule.condition.prefix"},
		// legacy_block is a deprecated block: its args inherit deprecation.
		"legacy_block.value": {Path: "legacy_block.value", Deprecated: true},
	}
	if len(byPath) != len(want) {
		t.Fatalf("args = %v, want exactly %d paths (computed-only self_link must be excluded)", byPath, len(want))
	}
	for path, w := range want {
		if byPath[path] != w {
			t.Errorf("arg %s = %+v, want %+v", path, byPath[path], w)
		}
	}

	// Non-deprecated configurable count: name, location, secret, the two
	// lifecycle args -- old_knob and legacy_block.value are deprecated.
	if got := bucket.ConfigurableArgCount(); got != 5 {
		t.Errorf("ConfigurableArgCount = %d, want 5", got)
	}
}

// TestConfigurableArgs_StructuredAttributes proves the two attribute shapes
// that carry structured configuration are walked leaf by leaf like nested
// blocks: a plugin-framework nested attribute (nested_type) and an
// object-typed attribute (an object, or a list/set/map of objects). A child
// that is computed-only is skipped; a structured attribute whose children are
// all computed stays one leaf (setting it is the configuration); deprecation
// and sensitivity flow down; and an object type's optional-attribute list
// decides which fields are optional. A block with nothing configurable
// inside is one leaf: declaring it is the setting.
func TestConfigurableArgs_StructuredAttributes(t *testing.T) {
	block := &Block{Attributes: map[string]*Attribute{
		"config": {Optional: true, Sensitive: true, NestedType: &NestedAttributes{
			NestingMode: "single",
			Attributes: map[string]*Attribute{
				"force_authn": {Type: json.RawMessage(`"bool"`), Optional: true},
				"issuer":      {Type: json.RawMessage(`"string"`), Computed: true},
				"scopes": {Optional: true, NestedType: &NestedAttributes{
					NestingMode: "list",
					Attributes: map[string]*Attribute{
						"name": {Type: json.RawMessage(`"string"`), Required: true},
					},
				}},
			},
		}},
		"legacy": {Optional: true, Deprecated: true, NestedType: &NestedAttributes{
			NestingMode: "single",
			Attributes:  map[string]*Attribute{"value": {Type: json.RawMessage(`"string"`), Optional: true}},
		}},
		"status": {Optional: true, NestedType: &NestedAttributes{
			NestingMode: "single",
			Attributes:  map[string]*Attribute{"state": {Type: json.RawMessage(`"string"`), Computed: true}},
		}},
		"outputs": {Computed: true, NestedType: &NestedAttributes{
			NestingMode: "single",
			Attributes:  map[string]*Attribute{"url": {Type: json.RawMessage(`"string"`), Optional: true}},
		}},
		"ingress": {Required: true, Type: json.RawMessage(
			`["set",["object",{"from_port":"number","description":"string"},["description"]]]`)},
		"tags": {Optional: true, Type: json.RawMessage(`["map","string"]`)},
	}, Blocks: map[string]*NestedBlock{
		// A block with nothing configurable inside is a presence flag.
		"no_wrapper": {NestingMode: "list", Block: &Block{}},
	}}

	got := map[string]Arg{}
	for _, a := range block.ConfigurableArgs("") {
		got[a.Path] = a
	}
	want := map[string]Arg{
		"config.force_authn":  {Path: "config.force_authn", Sensitive: true},
		"config.scopes.name":  {Path: "config.scopes.name", Required: true, Sensitive: true},
		"legacy.value":        {Path: "legacy.value", Deprecated: true},
		"status":              {Path: "status"},
		"ingress.from_port":   {Path: "ingress.from_port", Required: true},
		"ingress.description": {Path: "ingress.description"},
		"tags":                {Path: "tags"},
		"no_wrapper":          {Path: "no_wrapper"},
	}
	if len(got) != len(want) {
		t.Fatalf("args = %v, want exactly %v (computed children and computed-only parents are outputs)", got, want)
	}
	for path, w := range want {
		if got[path] != w {
			t.Errorf("arg %s = %+v, want %+v", path, got[path], w)
		}
	}
}

func TestSchemaFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := fixtureSchema()

	path1, err := WriteSchemaFile(dir, s)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	loaded, err := LoadSchema(dir, "google")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Version != s.Version || loaded.Source != s.Source || len(loaded.Resources) != len(s.Resources) {
		t.Fatalf("round trip lost identity: %+v", loaded)
	}
	if loaded.Resources["google_storage_bucket"].ConfigurableArgCount() != 5 {
		t.Error("round trip lost block structure")
	}

	// Determinism: rewriting the identical schema is byte-identical.
	before, _ := os.ReadFile(path1)
	if _, err := WriteSchemaFile(dir, s); err != nil {
		t.Fatalf("rewrite: %v", err)
	}
	after, _ := os.ReadFile(path1)
	if string(before) != string(after) {
		t.Error("regenerating an unchanged schema is not byte-identical")
	}

	// A pin bump replaces the artifact instead of accumulating versions.
	bumped := fixtureSchema()
	bumped.Version = "7.0.0"
	path2, err := WriteSchemaFile(dir, bumped)
	if err != nil {
		t.Fatalf("write bumped: %v", err)
	}
	if _, err := os.Stat(path1); !os.IsNotExist(err) {
		t.Errorf("stale artifact %s survived the pin bump", path1)
	}
	loaded, err = LoadSchema(dir, "google")
	if err != nil {
		t.Fatalf("load after bump: %v", err)
	}
	if loaded.Version != "7.0.0" {
		t.Errorf("loaded version = %s, want 7.0.0 (from %s)", loaded.Version, path2)
	}
}

func TestLoadSchemasRejectsAmbiguousPin(t *testing.T) {
	dir := t.TempDir()
	s := fixtureSchema()
	if _, err := WriteSchemaFile(dir, s); err != nil {
		t.Fatal(err)
	}
	// Simulate a stale artifact surviving a pin bump (e.g. hand-copied).
	bumped := fixtureSchema()
	bumped.Version = "7.0.0"
	tmp := t.TempDir()
	stale, err := WriteSchemaFile(tmp, bumped)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(stale)
	if err := os.WriteFile(filepath.Join(dir, filepath.Base(stale)), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSchemas(dir); err == nil {
		t.Error("two artifacts for one provider must fail loudly, got nil error")
	}
}

// TestCommittedArtifacts guards the real committed schemas: loadable, one per
// provider, carrying identity and a non-trivial resource surface. Skipped in
// sandboxes without the source tree (bazel), like the anatomy gate.
func TestCommittedArtifacts(t *testing.T) {
	if _, err := os.Stat("schemas"); err != nil {
		t.Skip("schemas dir not present (bazel sandbox); runs under go test")
	}
	schemas, err := LoadSchemas("schemas")
	if err != nil {
		t.Fatalf("committed artifacts unreadable: %v", err)
	}
	if len(schemas) == 0 {
		t.Fatal("no committed schema artifacts")
	}
	for name, s := range schemas {
		if s.Version == "" || s.Source == "" {
			t.Errorf("%s: missing identity: %+v", name, s)
		}
		// The floor catches a truncated or garbage artifact (a distiller
		// failure writes a near-empty file), so it sits well below the
		// smallest real provider surface: hyperscalers register hundreds to
		// thousands of resources, while the smaller IaaS providers
		// (DigitalOcean, Hetzner Cloud) legitimately register only tens.
		if len(s.Resources) < 10 {
			t.Errorf("%s: only %d resources -- even the smallest real provider registers tens; the artifact is truncated", name, len(s.Resources))
		}
		// The provider block is part of the parity surface: every provider
		// takes at least its credential there, so an artifact whose block is
		// absent or has no configurable argument was distilled by a build that
		// silently dropped it -- the regression this guard exists to catch.
		// The floor is one, not "a handful": a provider can be that small
		// (stripe/stripe takes exactly api_key and stripe_account), and the
		// provider-config accounting judges every argument of an enrolled
		// provider in both directions, so a count adds nothing past non-empty.
		if s.ProviderConfig == nil {
			t.Errorf("%s: artifact carries no provider block -- regenerate with the current distiller", name)
			continue
		}
		if len(s.ProviderConfig.ConfigurableArgs("")) == 0 {
			t.Errorf("%s: provider block carries no configurable argument -- the block was dropped; regenerate with the current distiller", name)
		}
		// Every configurable attribute declares its shape: a type
		// expression or nested children. One with neither was distilled by
		// a build that dropped a schema shape, and its children would be
		// invisible to depth accounting -- the blind spot this guards.
		for resource, block := range s.Resources {
			if path := untypedAttribute(block, ""); path != "" {
				t.Errorf("%s: %s.%s carries neither a type nor nested attributes -- regenerate with the current distiller", name, resource, path)
			}
		}
	}
}

func untypedAttribute(b *Block, prefix string) string {
	if p := untypedIn(b.Attributes, prefix); p != "" {
		return p
	}
	for name, nb := range b.Blocks {
		if nb.Block == nil {
			continue
		}
		if p := untypedAttribute(nb.Block, joinPath(prefix, name)); p != "" {
			return p
		}
	}
	return ""
}

func untypedIn(attrs map[string]*Attribute, prefix string) string {
	for name, a := range attrs {
		path := joinPath(prefix, name)
		if a.NestedType != nil {
			if p := untypedIn(a.NestedType.Attributes, path); p != "" {
				return p
			}
			continue
		}
		if (a.Required || a.Optional) && len(a.Type) == 0 {
			return path
		}
	}
	return ""
}

// TestCommittedArtifactsMatchCanonicalLock holds every committed schema to the
// release the OpenTofu modules actually run. Parity measured at any other
// version describes a provider nobody deploys with: an argument the running
// release renamed passes the gate while every apply fails, and one it added
// stays invisible. A lock sweep that moves a provider therefore moves its
// artifact in the same change (`make generate-provider-schemas`), and the
// parity failures that follow are the migration work list.
func TestCommittedArtifactsMatchCanonicalLock(t *testing.T) {
	lockPath := filepath.Join("..", "..", providerlocks.CanonicalLockPath)
	if _, err := os.Stat("schemas"); err != nil {
		t.Skip("schemas dir not present (bazel sandbox); runs under go test")
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Skip("canonical lock not present (bazel sandbox); runs under go test")
	}
	lock, err := providerlocks.ReadLock(lockPath)
	if err != nil {
		t.Fatalf("reading the canonical lock: %v", err)
	}
	schemas, err := LoadSchemas("schemas")
	if err != nil {
		t.Fatalf("committed artifacts unreadable: %v", err)
	}
	for name, s := range schemas {
		locked, ok := LockedVersion(lock, s.Source)
		if !ok {
			t.Errorf("%s: %s locks no provider %q -- parity measures a provider no module runs", name, providerlocks.CanonicalLockPath, s.Source)
			continue
		}
		if s.Version != locked {
			t.Errorf("%s: artifact is %s but every module runs %s -- run `make generate-provider-schemas` and work the parity findings it surfaces", name, s.Version, locked)
		}
	}
}
