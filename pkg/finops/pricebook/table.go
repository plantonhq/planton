package pricebook

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// TableEntries reads a price table's rows as entries, by the rules
// PriceTable states. A price carries no selector: a table is refreshed
// whole, through TableSelector.
func TableEntries(table *pricebookv1.PriceTable) []*pricebookv1.PriceBookEntry {
	overrides := map[string]*pricebookv1.PriceTableRegion{}
	for _, region := range table.GetRegions() {
		overrides[region.GetRegion()] = region
	}
	entries := make([]*pricebookv1.PriceBookEntry, 0, len(table.GetRows()))
	for _, row := range table.GetRows() {
		attributes := map[string]string{}
		if table.GetSizeAttribute() != "" {
			attributes[table.GetSizeAttribute()] = row.GetSize()
		}
		for key, value := range table.GetAttributes() {
			attributes[key] = value
		}
		entry := &pricebookv1.PriceBookEntry{
			Name:        RowSlug(table, row),
			ServiceName: table.GetServiceName(),
			PricingUnit: table.GetPricingUnit(),
			Currency:    table.GetCurrency(),
			Attributes:  attributes,
		}
		for _, region := range SortedRegions(row) {
			source, date := table.GetPriceSource(), table.GetRetrievedOn()
			if own := overrides[region]; own != nil {
				if own.GetPriceSource() != "" {
					source = own.GetPriceSource()
				}
				if own.GetRetrievedOn() != "" {
					date = own.GetRetrievedOn()
				}
			}
			entry.Prices = append(entry.Prices, &pricebookv1.RegionalPrice{
				Region:        region,
				ListUnitPrice: row.GetPrices()[region],
				PriceSource:   fill(source, row, region),
				RetrievedOn:   date,
			})
		}
		entries = append(entries, entry)
	}
	return entries
}

// SortedRegions lists the regions a row prices, in alphabetical order.
func SortedRegions(row *pricebookv1.PriceTableRow) []string {
	regions := make([]string, 0, len(row.GetPrices()))
	for region := range row.GetPrices() {
		regions = append(regions, region)
	}
	sort.Strings(regions)
	return regions
}

// RowSlug is the entry name a row reads as.
func RowSlug(table *pricebookv1.PriceTable, row *pricebookv1.PriceTableRow) string {
	var b strings.Builder
	b.WriteString(table.GetName())
	pending := true
	for _, r := range strings.ToLower(row.GetSize()) {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			pending = true
			continue
		}
		if pending {
			b.WriteByte('-')
			pending = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// AzureRowSelector is the table's selector for one row, every region at
// once.
func AzureRowSelector(table *pricebookv1.PriceTable, row *pricebookv1.PriceTableRow) *pricebookv1.AzurePriceSelector {
	selector := proto.Clone(table.GetAzureSelector()).(*pricebookv1.AzurePriceSelector)
	for _, field := range []*string{
		&selector.ServiceName, &selector.ArmSkuName, &selector.MeterName, &selector.ProductName, &selector.SkuName,
	} {
		*field = fill(*field, row, "")
	}
	return selector
}

// AwsRowSelector is the table's selector for one row in one region.
func AwsRowSelector(table *pricebookv1.PriceTable, row *pricebookv1.PriceTableRow, region *pricebookv1.PriceTableRegion) *pricebookv1.AwsPriceSelector {
	selector := proto.Clone(table.GetAwsSelector()).(*pricebookv1.AwsPriceSelector)
	selector.RegionCode = region.GetRegion()
	selector.UsageType = region.GetUsageTypePrefix() + fill(selector.GetUsageType(), row, region.GetRegion())
	selector.Operation = fill(selector.GetOperation(), row, region.GetRegion())
	selector.DescriptionContains = fill(selector.GetDescriptionContains(), row, region.GetRegion())
	return selector
}

func fill(template string, row *pricebookv1.PriceTableRow, region string) string {
	return strings.NewReplacer(
		"{size}", row.GetSize(),
		"{product_name}", row.GetProductName(),
		"{meter_name}", row.GetMeterName(),
		"{region}", region,
	).Replace(template)
}
