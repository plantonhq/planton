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

func TestGcpCatalogRegion(t *testing.T) {
	for region, want := range map[string]string{
		"US": "us", "EU": "europe", "ASIA": "asia", "NAM4": "nam4", "us-central1": "us-central1", "global": "global",
	} {
		if got := gcpCatalogRegion(region); got != want {
			t.Errorf("gcpCatalogRegion(%q) = %q, want %q", region, got, want)
		}
	}
}
