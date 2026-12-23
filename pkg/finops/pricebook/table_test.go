package pricebook

import (
	"strings"
	"testing"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// TestRowSlugs pins the names rows read as. Every reader of a price book
// writes the same ones, so a reader in another language tests against this
// list.
func TestRowSlugs(t *testing.T) {
	table := &pricebookv1.PriceTable{Name: "vm-linux"}
	for size, want := range map[string]string{
		"Standard_D4s_v5":       "vm-linux-standard-d4s-v5",
		"Standard_NC24ads_A100": "vm-linux-standard-nc24ads-a100",
		"db.r6g.large":          "vm-linux-db-r6g-large",
		"0.5":                   "vm-linux-0-5",
		"P10":                   "vm-linux-p10",
		"  Two -- Words (v2)  ": "vm-linux-two-words-v2",
		"\u00c9t\u00e9 1":       "vm-linux-t-1",
	} {
		if got := RowSlug(table, &pricebookv1.PriceTableRow{Size: size}); got != want {
			t.Errorf("RowSlug(%q) = %q, want %q", size, got, want)
		}
	}
}

func diskTable() *pricebookv1.PriceTable {
	return &pricebookv1.PriceTable{
		Name: "disk", ServiceName: "Storage", PricingUnit: "disk-months", Currency: "USD",
		Attributes: map[string]string{"redundancy": "LRS"}, SizeAttribute: "tier",
		PriceSource: "https://prices.example/{region}?sku={size}&product={product_name}&meter={meter_name}",
		RetrievedOn: "2026-01-01",
		Regions:     []*pricebookv1.PriceTableRegion{{Region: "west", PriceSource: "https://west.example/{size}", RetrievedOn: "2026-01-02"}},
		Rows: []*pricebookv1.PriceTableRow{
			{Size: "P10", ProductName: "Premium", MeterName: "P10 LRS", Prices: map[string]string{"west": "20", "east": "19.71"}},
			{Size: "P15", Prices: map[string]string{"east": "38"}},
		},
	}
}

func TestATableRowReadsAsAnEntry(t *testing.T) {
	book, err := NewBook(&pricebookv1.PriceBookSpec{Tables: []*pricebookv1.PriceTable{diskTable()}})
	if err != nil {
		t.Fatal(err)
	}
	entry := book.Lookup("Storage", "disk-months", "USD", map[string]string{"redundancy": "LRS", "tier": "P10"})
	if entry == nil || entry != book.Entry("disk-p10") {
		t.Fatalf("the row is not found by both its lookup identity and its slug: %v", entry)
	}
	if book.TableOf("disk-p10") != "disk" {
		t.Errorf("TableOf: got %q", book.TableOf("disk-p10"))
	}
	east, west := PriceIn(entry, "east"), PriceIn(entry, "west")
	if east.GetListUnitPrice() != "19.71" || east.GetRetrievedOn() != "2026-01-01" ||
		east.GetPriceSource() != "https://prices.example/east?sku=P10&product=Premium&meter=P10 LRS" {
		t.Errorf("east: %v", east)
	}
	if west.GetListUnitPrice() != "20" || west.GetRetrievedOn() != "2026-01-02" || west.GetPriceSource() != "https://west.example/P10" {
		t.Errorf("west keeps its own source and date: %v", west)
	}
	if PriceIn(book.Entry("disk-p15"), "west") != nil {
		t.Error("a region that does not sell a size has no price")
	}
	if book.Lookup("Storage", "disk-months", "USD", map[string]string{"tier": "P10"}) != nil {
		t.Error("a lookup naming less than the row's whole identity must find nothing")
	}
}

func TestABookRefusesTwoPricesForOneThing(t *testing.T) {
	entry := &pricebookv1.PriceBookEntry{
		Name: "own-name", ServiceName: "Storage", PricingUnit: "disk-months", Currency: "USD",
		Attributes: map[string]string{"redundancy": "LRS", "tier": "P10"},
	}
	_, err := NewBook(&pricebookv1.PriceBookSpec{Entries: []*pricebookv1.PriceBookEntry{entry}, Tables: []*pricebookv1.PriceTable{diskTable()}})
	if err == nil || !strings.Contains(err.Error(), "identity") {
		t.Errorf("one identity on an entry and a row: got %v", err)
	}
	entry.Name, entry.Attributes = "disk-p10", nil
	_, err = NewBook(&pricebookv1.PriceBookSpec{Entries: []*pricebookv1.PriceBookEntry{entry}, Tables: []*pricebookv1.PriceTable{diskTable()}})
	if err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Errorf("one slug on an entry and a row: got %v", err)
	}
}

func TestRowSelectors(t *testing.T) {
	table := &pricebookv1.PriceTable{Selector: &pricebookv1.PriceTable_AwsSelector{AwsSelector: &pricebookv1.AwsPriceSelector{
		OfferCode: "AmazonEC2", UsageType: "BoxUsage:{size}", Operation: "RunInstances",
	}}}
	row := &pricebookv1.PriceTableRow{Size: "m6i.large"}
	selector := AwsRowSelector(table, row, &pricebookv1.PriceTableRegion{Region: "eu-west-1", UsageTypePrefix: "EU-"})
	if selector.GetUsageType() != "EU-BoxUsage:m6i.large" || selector.GetRegionCode() != "eu-west-1" || selector.GetOperation() != "RunInstances" {
		t.Errorf("aws: %v", selector)
	}
	if table.GetAwsSelector().GetUsageType() != "BoxUsage:{size}" {
		t.Error("filling a row's selector changed the table's")
	}
}

func TestAProductSoldInOneSizeKeepsTheTablesName(t *testing.T) {
	book, err := NewBook(&pricebookv1.PriceBookSpec{Tables: []*pricebookv1.PriceTable{{
		Name: "nat-gateway-hours", Rows: []*pricebookv1.PriceTableRow{{Prices: map[string]string{"global": "0.045", "usgovvirginia": "0.0562"}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	entry := book.Entry("nat-gateway-hours")
	if entry == nil || len(entry.GetAttributes()) != 0 {
		t.Fatalf("got %v", entry)
	}
	for region, want := range map[string]string{"eastus": "0.045", "usgovvirginia": "0.0562"} {
		if got := PriceIn(entry, region).GetListUnitPrice(); got != want {
			t.Errorf("%s: got %s, want %s -- a region's own price wins over the global one", region, got, want)
		}
	}
}
