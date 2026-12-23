package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	estimatemodelv1 "github.com/plantonhq/planton/finops/catalogkindcostestimatemodel/v1"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/finops/costderivation"
	"github.com/plantonhq/planton/pkg/finops/costestimator"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
	"github.com/plantonhq/planton/pkg/protobufyaml"
	"google.golang.org/protobuf/reflect/protoreflect"
	"gopkg.in/yaml.v3"
)

// configuration is one entry of testdata/configurations.yaml, which says what
// each field means.
type configuration struct {
	Name           string         `yaml:"name"`
	Kind           string         `yaml:"kind"`
	Spec           map[string]any `yaml:"spec"`
	ParentRegion   string         `yaml:"parent_region"`
	ParentSpec     map[string]any `yaml:"parent_spec"`
	Parents        map[string]any `yaml:"parents"`
	Region         string         `yaml:"region"`
	Lines          []string       `yaml:"lines"`
	Rates          []string       `yaml:"rates"`
	Refused        string         `yaml:"refused"`
	MaximumUnknown bool           `yaml:"maximum_unknown"`
	LeftOutNow     []string       `yaml:"left_out_now"`
}

// parent is what the entry states of one linked resource, and whether that
// resource is at hand. A nil spec at hand is the one the rules state for
// presets.
func (c configuration) parent(link string) (spec any, atHand bool) {
	if len(c.Parents) > 0 {
		spec, atHand = c.Parents[link]
		return spec, atHand
	}
	if len(c.ParentSpec) > 0 {
		return c.ParentSpec, true
	}
	return nil, c.ParentRegion != ""
}

func loadConfigurations(t *testing.T) []configuration {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "configurations.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var out []configuration
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestConfigurations prices what presets do not show: other regions,
// sizes and parents, growth without a cap, and what must be refused.
func TestConfigurations(t *testing.T) {
	root := repoRoot(t)
	books := map[string]*pricebook.Book{}
	for _, c := range loadConfigurations(t) {
		t.Run(c.Name, func(t *testing.T) {
			provider := catalogkindreflect.ProviderDirName(catalogkindreflect.GetProvider(catalogkindreflect.KindFromString(c.Kind)))
			if books[provider] == nil {
				books[provider] = loadBook(t, root, provider)
			}
			preset, refusal := priceConfiguration(t, root, books[provider], c)
			if c.Refused != "" {
				if refusal == nil {
					t.Fatalf("priced at %v, want a refusal naming %q", describeLines(preset), c.Refused)
				}
				if !strings.Contains(refusal.Reason, c.Refused) {
					t.Errorf("refused with %q, want it to name %q", refusal.Reason, c.Refused)
				}
				return
			}
			if refusal != nil {
				t.Fatalf("refused: %s", refusal.Reason)
			}
			if preset.GetRegionAssumption() != c.Region {
				t.Errorf("priced in %q, want %q", preset.GetRegionAssumption(), c.Region)
			}
			if got, want := strings.Join(describeLines(preset), "\n"), strings.Join(c.Lines, "\n"); got != want {
				t.Errorf("lines:\n%s\nwant:\n%s", got, want)
			}
			for _, want := range c.Rates {
				if !slices.ContainsFunc(preset.GetRates(), func(rate *estimatemodelv1.RateLine) bool { return rate.GetPrice() == want }) {
					t.Errorf("rates %v lack %q", preset.GetRates(), want)
				}
			}
			if got := preset.GetAtMostUnknownReason() != ""; got != c.MaximumUnknown {
				t.Errorf("maximum unknown = %v (%q), want %v", got, preset.GetAtMostUnknownReason(), c.MaximumUnknown)
			}
			if !slices.Equal(preset.GetLeftOutNow(), c.LeftOutNow) {
				t.Errorf("left out now %q, want %q", preset.GetLeftOutNow(), c.LeftOutNow)
			}
		})
	}
}

func loadBook(t *testing.T, root, provider string) *pricebook.Book {
	t.Helper()
	loaded, err := pricebook.Load(root, provider)
	if err != nil {
		t.Fatal(err)
	}
	book, err := pricebook.NewBook(loaded.GetSpec())
	if err != nil {
		t.Fatal(err)
	}
	return book
}

func priceConfiguration(t *testing.T, root string, book *pricebook.Book, c configuration) (*estimatemodelv1.PresetEstimateModel, *costestimator.Refusal) {
	t.Helper()
	derivation, err := costderivation.Load(root, c.Kind)
	if err != nil {
		t.Fatal(err)
	}
	links, err := costderivation.PresetLinks(derivation.GetSpec())
	if err != nil {
		t.Fatal(err)
	}
	for name := range c.Parents {
		if links[name] == nil {
			t.Fatalf("parents states %q, which is no link of %s", name, c.Kind)
		}
	}
	for name, parent := range links {
		stated, atHand := c.parent(name)
		if !atHand {
			delete(links, name)
			continue
		}
		if stated != nil {
			document, err := yaml.Marshal(stated)
			if err != nil {
				t.Fatal(err)
			}
			if err := protobufyaml.LoadYamlBytes(document, parent.Interface()); err != nil {
				t.Fatal(err)
			}
		}
		if c.ParentRegion == "" {
			continue
		}
		region := parent.Descriptor().Fields().ByName("region")
		if region == nil {
			region = parent.Descriptor().Fields().ByName("location")
		}
		parent.Set(region, protoreflect.ValueOfString(c.ParentRegion))
	}
	manifest, err := catalogkindreflect.NewInstance(catalogkindreflect.KindFromString(c.Kind))
	if err != nil {
		t.Fatal(err)
	}
	document, err := yaml.Marshal(map[string]any{"spec": c.Spec})
	if err != nil {
		t.Fatal(err)
	}
	if err := protobufyaml.LoadYamlBytes(document, manifest); err != nil {
		t.Fatal(err)
	}
	preset, refusal, err := costestimator.Evaluate(manifest, derivation.GetSpec(), book, links)
	if err != nil {
		t.Fatal(err)
	}
	return preset, refusal
}

func describeLines(preset *estimatemodelv1.PresetEstimateModel) []string {
	var out []string
	for _, line := range preset.GetQuantityLines() {
		text := line.GetPrice()
		if line.GetPricingQuantity() != "" {
			text += " x " + line.GetPricingQuantity()
		}
		if line.GetAtMostQuantity() != "" {
			text += " up to " + line.GetAtMostQuantity()
		}
		if line.GetAtMostPrice() != "" {
			text += " at " + line.GetAtMostPrice()
		}
		out = append(out, text)
	}
	return out
}
