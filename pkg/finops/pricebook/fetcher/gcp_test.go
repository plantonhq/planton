package main

import (
	"encoding/json"
	"strings"
	"testing"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// storageSku is a Cloud Storage SKU as the Catalog API serves it, trimmed
// to the fields the fetcher reads.
const storageSku = `{
  "skuId": "0000-TEST-0001",
  "description": "Standard Storage Europe Multi-region",
  "serviceRegions": ["europe"],
  "pricingInfo": [{"pricingExpression": {"usageUnit": "GiBy.mo", "tieredRates": [
    {"startUsageAmount": 0, "unitPrice": {"currencyCode": "USD", "units": "0", "nanos": 26000000}}
  ]}}]
}`

func refreshOne(t *testing.T, region string) (*pricebookv1.RegionalPrice, error) {
	t.Helper()
	var sku gcpSku
	decoder := json.NewDecoder(strings.NewReader(storageSku))
	decoder.UseNumber()
	if err := decoder.Decode(&sku); err != nil {
		t.Fatal(err)
	}
	catalog := &gcpCatalog{skus: map[string][]gcpSku{"TEST": {sku}}}
	regional := &pricebookv1.RegionalPrice{
		Region: region,
		Selector: &pricebookv1.RegionalPrice_GcpSelector{
			GcpSelector: &pricebookv1.GcpPriceSelector{ServiceId: "TEST", SkuId: "0000-TEST-0001"},
		},
	}
	return regional, refreshGcpPrice(catalog, "USD", regional, "2026-01-02")
}

// A bucket's location says EU where the Catalog API says europe. The price
// refreshes, and the book keeps the manifest's spelling.
func TestRefreshGcpPriceReadsMultiRegionSpelling(t *testing.T) {
	regional, err := refreshOne(t, "EU")
	if err != nil {
		t.Fatal(err)
	}
	if regional.GetListUnitPrice() != "0.026" || regional.GetRegion() != "EU" {
		t.Fatalf("got %s in %s, want 0.026 in EU", regional.GetListUnitPrice(), regional.GetRegion())
	}
}

// A SKU that does not serve the region is an error, never another region's
// price.
func TestRefreshGcpPriceRejectsAnotherRegion(t *testing.T) {
	if _, err := refreshOne(t, "US"); err == nil {
		t.Fatal("a SKU serving only europe priced US")
	}
}

// Some SKUs say "global" and keep their real regions in the geoTaxonomy.
// Each is the price of those regions only, never of the whole world.
func TestGcpSkuServes(t *testing.T) {
	sku := func(kind string, served, regions []string) *gcpSku {
		s := &gcpSku{ServiceRegions: served}
		s.GeoTaxonomy.Type, s.GeoTaxonomy.Regions = kind, regions
		return s
	}
	global := []string{"global"}
	bigtable := sku("MULTI_REGIONAL", global, []string{"asia-east1", "us-central1"})
	firestore := sku("MULTI_REGIONAL", global, []string{"us-central1", "us-central2", "us-east1"})
	everywhere := sku("GLOBAL", []string{"us-central1", "us-east1"}, nil)
	for _, test := range []struct {
		name   string
		sku    *gcpSku
		region string
		want   bool
	}{
		{"a region it lists", bigtable, "us-central1", true},
		{"a region it does not list", bigtable, "asia-south1", false},
		{"the multi-region it spans", firestore, "nam5", true},
		{"another multi-region", firestore, "nam7", false},
		{"one price sold everywhere", everywhere, "global", true},
	} {
		if got := test.sku.serves(test.region); got != test.want {
			t.Errorf("%s: serves(%q) = %v, want %v", test.name, test.region, got, test.want)
		}
	}
}

func TestGcpCatalogRegion(t *testing.T) {
	for region, want := range map[string]string{
		"US": "us", "EU": "europe", "ASIA": "asia", "NAM4": "nam4", "us-central1": "us-central1", "global": "global",
	} {
		if got := gcpCatalogRegion(region); got != want {
			t.Errorf("gcpCatalogRegion(%q) = %q, want %q", region, got, want)
		}
	}
}
