package pricebook

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

var (
	decimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	datePattern    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	slugPattern    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// TestPriceBookConformance holds every price book to its contract, offline:
//
//  1. The document parses strictly, names its provider (metadata.name
//     equals the filename), and the provider exists under catalog/.
//  2. Entry slugs are well-formed and unique within the book -- estimate
//     models reference entries by slug, so a duplicate would make a
//     reference ambiguous.
//  3. Every entry carries the full price identity: service_name,
//     pricing_unit, currency, and at least one price. Every price carries
//     its region (a region code or "global"), a plain decimal unit price,
//     a source URL, and a YYYY-MM-DD retrieval date: a price without a
//     source and date is a rumor, not a fact. Regions are unique within an
//     entry. An entry's name
//     never ends in one of its regions: rules name the SKU for every region.
//  4. A price's selector, when present, matches the book's own provider
//     (an aws_selector belongs only in the aws book, and so on -- the
//     oneof already guarantees at most one selector per price) and is
//     complete enough to re-fetch deterministically: AWS needs offer code,
//     region code, and usage type; Azure needs a meter identity (a meter
//     ID, or a service plus at least one meter-identifying name filter);
//     GCP needs the service ID and SKU ID.
//  5. An entry's attributes, when present, carry non-empty keys and
//     values, and no two entries wear the same lookup identity
//     (service_name, pricing_unit, currency, attributes) -- a
//     value-keyed lookup must resolve to exactly one entry, so a
//     duplicate identity would turn every match into an ambiguity
//     refusal.
//  6. A table carries its size attribute, its source and date, and a
//     selector of the book's provider when it has one; no size repeats.
//     Its rows are held to everything above, as the entries they read as.
//  7. The file stays under maxBookBytes, so every reader can load it.
//
// Whether entries are actually referenced (and agree with kind cost
// profiles on units) is the estimate generator's cross-artifact check --
// this gate keeps each book internally sound.
func TestPriceBookConformance(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "catalog")); err != nil {
		t.Skip("catalog source tree not present (bazel sandbox); runs under go test and the lint.catalog-data lane")
	}

	providers, err := Discover(root)
	if err != nil {
		t.Fatalf("discovering price books: %v", err)
	}
	if len(providers) == 0 {
		t.Skip("no price books authored yet")
	}

	for _, provider := range providers {
		provider := provider
		t.Run(provider, func(t *testing.T) {
			book, err := Load(root, provider)
			if err != nil {
				t.Fatalf("price book: %v", err)
			}
			if book.GetKind() != "PriceBook" {
				t.Fatalf("kind is %q, want PriceBook", book.GetKind())
			}
			if book.GetMetadata().GetName() != provider {
				t.Errorf("metadata.name is %q, want %q (the filename is the provider's identity)",
					book.GetMetadata().GetName(), provider)
			}
			if _, err := os.Stat(filepath.Join(root, "catalog", provider)); err != nil {
				t.Errorf("price book names provider %q, which exists nowhere under catalog/", provider)
			}
			if info, err := os.Stat(Path(root, provider)); err != nil {
				t.Fatal(err)
			} else if info.Size() > maxBookBytes {
				t.Errorf("the book is %d bytes, over the %d every reader can load", info.Size(), maxBookBytes)
			}
			entries := book.GetSpec().GetEntries()
			for _, table := range book.GetSpec().GetTables() {
				checkTable(t, provider, table)
				entries = append(entries, TableEntries(table)...)
			}
			if len(entries) == 0 {
				t.Fatal("price book declares no prices")
			}

			seen := map[string]bool{}
			identities := map[string]string{}
			for _, entry := range entries {
				name := entry.GetName()
				if !slugPattern.MatchString(name) {
					t.Errorf("entry name %q is not a lowercase hyphenated slug", name)
				}
				if seen[name] {
					t.Errorf("entry %q declared more than once -- estimate models reference entries by slug", name)
				}
				seen[name] = true

				if strings.TrimSpace(entry.GetServiceName()) == "" {
					t.Errorf("entry %q has no service_name", name)
				}
				if strings.TrimSpace(entry.GetPricingUnit()) == "" {
					t.Errorf("entry %q has no pricing_unit", name)
				}
				if strings.TrimSpace(entry.GetCurrency()) == "" {
					t.Errorf("entry %q has no currency", name)
				}
				if len(entry.GetPrices()) == 0 {
					t.Errorf("entry %q has no prices", name)
				}
				regions := map[string]bool{}
				for _, price := range entry.GetPrices() {
					region := price.GetRegion()
					if regions[region] {
						t.Errorf("entry %q prices region %q more than once", name, region)
					}
					regions[region] = true
					if region != "" && strings.HasSuffix(name, "-"+region) {
						t.Errorf("entry %q is named after its region -- name the SKU and keep the region on the price, so every rule covers every region", name)
					}
					checkRegionalPrice(t, provider, name, price)
				}

				if attributes := entry.GetAttributes(); len(attributes) > 0 {
					keys := make([]string, 0, len(attributes))
					for key, value := range attributes {
						if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
							t.Errorf("entry %q has an attribute with an empty key or value", name)
						}
						keys = append(keys, key)
					}
					sort.Strings(keys)
					identity := entry.GetServiceName() + "|" + entry.GetPricingUnit() + "|" + entry.GetCurrency()
					for _, key := range keys {
						identity += "|" + key + "=" + attributes[key]
					}
					if holder, taken := identities[identity]; taken {
						t.Errorf("entries %q and %q wear the same lookup identity -- a value-keyed lookup could never resolve between them", holder, name)
					}
					identities[identity] = name
				}
			}
		})
	}
}

// maxBookBytes is under the 10,000,000 characters the platform's YAML
// reader accepts in one pricing document.
const maxBookBytes = 8_000_000

func checkTable(t *testing.T, provider string, table *pricebookv1.PriceTable) {
	t.Helper()
	name := table.GetName()
	if !slugPattern.MatchString(name) {
		t.Errorf("table name %q is not a lowercase hyphenated slug", name)
	}
	if table.GetAttributes()[table.GetSizeAttribute()] != "" {
		t.Errorf("table %q: size_attribute is already fixed in attributes", name)
	}
	if len(table.GetRows()) == 0 {
		t.Errorf("table %q has no rows", name)
	}
	for _, row := range table.GetRows() {
		if (row.GetSize() == "") != (table.GetSizeAttribute() == "") {
			t.Errorf("table %q: every row names a size exactly when the table names a size_attribute", name)
		}
	}
	if table.GetSizeAttribute() == "" && len(table.GetRows()) > 1 {
		t.Errorf("table %q has several rows and no size_attribute to tell them apart", name)
	}
	if table.GetAwsSelector() != nil && provider != "aws" || table.GetAzureSelector() != nil && provider != "azure" {
		t.Errorf("table %q carries another provider's selector", name)
	}
	if table.GetAwsSelector() != nil && len(table.GetRegions()) == 0 {
		t.Errorf("table %q: an aws_selector needs the regions it reads", name)
	}
	regions := map[string]bool{}
	for _, region := range table.GetRegions() {
		if region.GetRegion() == "" || regions[region.GetRegion()] {
			t.Errorf("table %q: region %q is empty or listed twice", name, region.GetRegion())
		}
		regions[region.GetRegion()] = true
	}
}

// checkRegionalPrice verifies one region's price: its figure, its source,
// and a selector complete enough to read it again.
func checkRegionalPrice(t *testing.T, provider, name string, price *pricebookv1.RegionalPrice) {
	t.Helper()
	where := fmt.Sprintf("entry %q price for %q", name, price.GetRegion())
	if strings.TrimSpace(price.GetRegion()) == "" {
		t.Errorf("entry %q has a price with no region -- pin the region code, or %q for region-independent prices", name, GlobalRegion)
	}
	if !decimalPattern.MatchString(price.GetListUnitPrice()) {
		t.Errorf("%s: list_unit_price %q is not a plain decimal string (money is never a YAML float)", where, price.GetListUnitPrice())
	}
	if strings.TrimSpace(price.GetPriceSource()) == "" {
		t.Errorf("%s has no price_source", where)
	}
	if !datePattern.MatchString(price.GetRetrievedOn()) {
		t.Errorf("%s: retrieved_on %q is not a YYYY-MM-DD date -- a dated price is a fact, an undated price is a rumor", where, price.GetRetrievedOn())
	}

	if selector := price.GetAwsSelector(); selector != nil {
		if provider != "aws" {
			t.Errorf("%s carries an aws_selector in the %q book", where, provider)
		}
		if strings.TrimSpace(selector.GetOfferCode()) == "" {
			t.Errorf("%s aws_selector has no offer_code", where)
		}
		if strings.TrimSpace(selector.GetRegionCode()) == "" {
			t.Errorf("%s aws_selector has no region_code", where)
		}
		if strings.TrimSpace(selector.GetUsageType()) == "" {
			t.Errorf("%s aws_selector has no usage_type", where)
		}
	}

	if selector := price.GetAzureSelector(); selector != nil {
		if provider != "azure" {
			t.Errorf("%s carries an azure_selector in the %q book", where, provider)
		}
		hasMeterIdentity := strings.TrimSpace(selector.GetMeterId()) != "" ||
			strings.TrimSpace(selector.GetArmSkuName()) != "" ||
			strings.TrimSpace(selector.GetMeterName()) != "" ||
			strings.TrimSpace(selector.GetProductName()) != ""
		if !hasMeterIdentity {
			t.Errorf("%s azure_selector identifies no meter -- set meter_id, or arm_sku_name/meter_name/product_name", where)
		}
		if strings.TrimSpace(selector.GetMeterId()) == "" && strings.TrimSpace(selector.GetServiceName()) == "" {
			t.Errorf("%s azure_selector filters by name without a service_name -- name filters only isolate within a service", where)
		}
	}

	if selector := price.GetGcpSelector(); selector != nil {
		if provider != "gcp" {
			t.Errorf("%s carries a gcp_selector in the %q book", where, provider)
		}
		if strings.TrimSpace(selector.GetServiceId()) == "" {
			t.Errorf("%s gcp_selector has no service_id", where)
		}
		if strings.TrimSpace(selector.GetSkuId()) == "" {
			t.Errorf("%s gcp_selector has no sku_id", where)
		}
	}
}

// repoRoot walks up from this test file to the directory containing go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(thisFile)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found walking up from test file")
		}
		dir = parent
	}
}
