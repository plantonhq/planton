// Command fetcher entrypoint: walks every price book, refreshes the
// prices that carry a machine selector, and rewrites the refreshed books
// in their canonical form (preserving each book's leading comment header).
// See fetch.go for the selection contract.
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
	"github.com/plantonhq/planton/pkg/yamlemit"
)

func main() {
	repoRoot, err := os.Getwd()
	if err != nil {
		fatal(err)
	}

	only := flag.String("provider", "", "refresh this provider's book alone (aws, azure, gcp)")
	flag.Parse()

	providers, err := pricebook.Discover(repoRoot)
	if err != nil {
		fatal(err)
	}
	if *only != "" {
		if !slices.Contains(providers, *only) {
			fatal(fmt.Errorf("no price book for provider %q", *only))
		}
		providers = []string{*only}
	}

	client := newClient()
	today := time.Now().Format("2006-01-02")
	// The GCP catalog authenticates and caches lazily: books without GCP
	// selectors never demand a credential.
	var catalog *gcpCatalog
	refreshed := 0
	var problems []string

	for _, provider := range providers {
		book, err := pricebook.Load(repoRoot, provider)
		if err != nil {
			fatal(err)
		}

		offers := readAwsOffers(client, awsSelectors(book))
		touched := false
		for _, entry := range book.GetSpec().GetEntries() {
			for _, regional := range entry.GetPrices() {
				var refreshErr error
				switch {
				case regional.GetAwsSelector() != nil:
					refreshErr = refreshAwsPrice(offers, entry.GetCurrency(), regional, today)
				case regional.GetAzureSelector() != nil:
					refreshErr = refreshAzurePrice(client, entry.GetCurrency(), regional, today)
				case regional.GetGcpSelector() != nil:
					if catalog == nil {
						catalog, err = newGcpCatalog(client)
						if err != nil {
							fatal(err)
						}
					}
					refreshErr = refreshGcpPrice(catalog, entry.GetCurrency(), regional, today)
				default:
					continue
				}
				if refreshErr != nil {
					problems = append(problems, fmt.Sprintf("%s price book entry %q in %s: %v",
						provider, entry.GetName(), regional.GetRegion(), refreshErr))
					continue
				}
				touched = true
				refreshed++
			}
		}

		for _, table := range book.GetSpec().GetTables() {
			var count int
			var err error
			switch {
			case table.GetAzureSelector() != nil:
				count, err = refreshAzureTable(client, table, today)
			case table.GetAwsSelector() != nil:
				count, err = refreshAwsTable(offers, table, today)
			default:
				continue
			}
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s price table %q: %v", provider, table.GetName(), err))
				continue
			}
			touched = true
			refreshed += count
		}

		if !touched {
			continue
		}
		path := pricebook.Path(repoRoot, provider)
		header, err := readHeader(path)
		if err != nil {
			fatal(err)
		}
		if err := os.WriteFile(path, []byte(renderBook(header, book)), 0644); err != nil {
			fatal(err)
		}
	}

	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "%d price(s) could not be refreshed -- fix the selectors:\n", len(problems))
		for _, problem := range problems {
			fmt.Fprintf(os.Stderr, "  - %s\n", problem)
		}
		os.Exit(1)
	}
	fmt.Printf("refreshed %d price(s)\n", refreshed)
}

// readHeader returns a book's leading comment block, which the fetcher
// preserves verbatim -- the header is authored prose, not generated data.
func readHeader(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var header strings.Builder
	for _, line := range strings.SplitAfter(string(content), "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		header.WriteString(line)
	}
	return header.String(), nil
}

// renderBook renders a price book in its canonical form: schema field
// order, decimals and dates quoted, empty fields omitted.
func renderBook(header string, book *pricebookv1.PriceBook) string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("apiVersion: finops.planton.dev/v1\n")
	b.WriteString("kind: PriceBook\n")
	b.WriteString("metadata:\n")
	yamlemit.WriteKV(&b, 2, "name", book.GetMetadata().GetName(), false)
	b.WriteString("spec:\n")
	// Automatic discounts are hand-authored from the provider's published
	// schedule, never fetched -- a refresh rewrites the whole book, so they
	// and every entry's automatic_discount are written back as read.
	writeAutomaticDiscounts(&b, book.GetSpec().GetAutomaticDiscounts())
	if len(book.GetSpec().GetEntries()) > 0 {
		b.WriteString("  entries:\n")
	}
	for _, entry := range book.GetSpec().GetEntries() {
		yamlemit.WriteKV(&b, 4, "- name", entry.GetName(), false)
		yamlemit.WriteKV(&b, 6, "service_name", entry.GetServiceName(), false)
		yamlemit.WriteKV(&b, 6, "pricing_unit", entry.GetPricingUnit(), false)
		yamlemit.WriteKV(&b, 6, "currency", entry.GetCurrency(), false)
		// Attributes are hand-authored lookup identity, never fetched --
		// but a refresh rewrites the whole book, so dropping them here
		// would silently destroy every value-keyed price. Sorted keys keep
		// the rendering deterministic.
		writeAttributes(&b, entry.GetAttributes())
		writeSet(&b, 6, "automatic_discount", entry.GetAutomaticDiscount())
		// A platform reader is hand-authored, never fetched, and written back as read.
		if reader := entry.GetPlatformReader(); reader != "" {
			yamlemit.WriteKV(&b, 6, "platform_reader", reader, true)
		}
		b.WriteString("      prices:\n")
		for _, regional := range entry.GetPrices() {
			yamlemit.WriteKV(&b, 8, "- region", regional.GetRegion(), false)
			yamlemit.WriteKV(&b, 10, "list_unit_price", regional.GetListUnitPrice(), true)
			yamlemit.WriteKV(&b, 10, "price_source", regional.GetPriceSource(), strings.Contains(regional.GetPriceSource(), " "))
			yamlemit.WriteKV(&b, 10, "retrieved_on", regional.GetRetrievedOn(), true)
			writeAwsSelector(&b, 10, regional.GetAwsSelector())
			writeAzureSelector(&b, 10, regional.GetAzureSelector())
			if selector := regional.GetGcpSelector(); selector != nil {
				b.WriteString("          gcp_selector:\n")
				yamlemit.WriteKV(&b, 12, "service_id", selector.GetServiceId(), false)
				yamlemit.WriteKV(&b, 12, "sku_id", selector.GetSkuId(), false)
				if selector.GetStartUsageAmount() != "" {
					yamlemit.WriteKV(&b, 12, "start_usage_amount", selector.GetStartUsageAmount(), true)
				}
			}
		}
	}
	if len(book.GetSpec().GetTables()) > 0 {
		b.WriteString("  tables:\n")
	}
	for _, table := range book.GetSpec().GetTables() {
		writeTable(&b, table)
	}
	return b.String()
}

// writeAutomaticDiscounts renders the book's automatic discounts, each
// step on one line.
func writeAutomaticDiscounts(b *strings.Builder, discounts []*pricebookv1.AutomaticDiscount) {
	if len(discounts) == 0 {
		return
	}
	b.WriteString("  automatic_discounts:\n")
	for _, discount := range discounts {
		yamlemit.WriteKV(b, 4, "- id", discount.GetId(), false)
		yamlemit.WriteKV(b, 6, "name", discount.GetName(), false)
		yamlemit.WriteKV(b, 6, "period", discount.GetPeriod(), false)
		yamlemit.WriteKV(b, 6, "scope", discount.GetScope(), false)
		b.WriteString("      steps:\n")
		for _, step := range discount.GetSteps() {
			b.WriteString("        - {from_share: " + yamlemit.Quote(step.GetFromShare()) + ", price_multiplier: " + yamlemit.Quote(step.GetPriceMultiplier()) + "}\n")
		}
		yamlemit.WriteKV(b, 6, "price_source", discount.GetPriceSource(), strings.Contains(discount.GetPriceSource(), " "))
		yamlemit.WriteKV(b, 6, "retrieved_on", discount.GetRetrievedOn(), true)
	}
}

// writeTable renders a price table, each row's prices on one line: a
// refresh then changes one line per size whose price moved.
func writeTable(b *strings.Builder, table *pricebookv1.PriceTable) {
	yamlemit.WriteKV(b, 4, "- name", table.GetName(), false)
	yamlemit.WriteKV(b, 6, "service_name", table.GetServiceName(), false)
	yamlemit.WriteKV(b, 6, "pricing_unit", table.GetPricingUnit(), false)
	yamlemit.WriteKV(b, 6, "currency", table.GetCurrency(), false)
	writeAttributes(b, table.GetAttributes())
	writeSet(b, 6, "size_attribute", table.GetSizeAttribute())
	yamlemit.WriteKV(b, 6, "price_source", table.GetPriceSource(), true)
	yamlemit.WriteKV(b, 6, "retrieved_on", table.GetRetrievedOn(), true)
	writeAwsSelector(b, 6, table.GetAwsSelector())
	writeAzureSelector(b, 6, table.GetAzureSelector())
	if len(table.GetRegions()) > 0 {
		b.WriteString("      regions:\n")
	}
	for _, region := range table.GetRegions() {
		yamlemit.WriteKV(b, 8, "- region", region.GetRegion(), false)
		if region.GetPriceSource() != "" {
			yamlemit.WriteKV(b, 10, "price_source", region.GetPriceSource(), true)
		}
		if region.GetRetrievedOn() != "" {
			yamlemit.WriteKV(b, 10, "retrieved_on", region.GetRetrievedOn(), true)
		}
		writeSet(b, 10, "usage_type_prefix", region.GetUsageTypePrefix())
	}
	b.WriteString("      rows:\n")
	for _, row := range table.GetRows() {
		first := "        - "
		for _, field := range []struct{ key, value string }{
			{"size", row.GetSize()}, {"product_name", row.GetProductName()}, {"meter_name", row.GetMeterName()},
		} {
			if field.value != "" {
				b.WriteString(first + field.key + ": " + yamlemit.Quote(field.value) + "\n")
				first = "          "
			}
		}
		var cells []string
		for _, region := range pricebook.SortedRegions(row) {
			cells = append(cells, region+": "+yamlemit.Quote(row.GetPrices()[region]))
		}
		b.WriteString(first + "prices: {" + strings.Join(cells, ", ") + "}\n")
	}
}

func writeSet(b *strings.Builder, indent int, key, value string) {
	if value != "" {
		yamlemit.WriteKV(b, indent, key, value, false)
	}
}

func writeAttributes(b *strings.Builder, attributes map[string]string) {
	if len(attributes) == 0 {
		return
	}
	b.WriteString("      attributes:\n")
	keys := make([]string, 0, len(attributes))
	for key := range attributes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		yamlemit.WriteKV(b, 8, key, attributes[key], false)
	}
}

func writeAwsSelector(b *strings.Builder, indent int, selector *pricebookv1.AwsPriceSelector) {
	if selector == nil {
		return
	}
	b.WriteString(strings.Repeat(" ", indent) + "aws_selector:\n")
	yamlemit.WriteKV(b, indent+2, "offer_code", selector.GetOfferCode(), false)
	writeSet(b, indent+2, "region_code", selector.GetRegionCode())
	yamlemit.WriteKV(b, indent+2, "usage_type", selector.GetUsageType(), false)
	writeSet(b, indent+2, "operation", selector.GetOperation())
	writeSet(b, indent+2, "description_contains", selector.GetDescriptionContains())
}

func writeAzureSelector(b *strings.Builder, indent int, selector *pricebookv1.AzurePriceSelector) {
	if selector == nil {
		return
	}
	b.WriteString(strings.Repeat(" ", indent) + "azure_selector:\n")
	writeSet(b, indent+2, "service_name", selector.GetServiceName())
	writeSet(b, indent+2, "arm_region_name", selector.GetArmRegionName())
	writeSet(b, indent+2, "arm_sku_name", selector.GetArmSkuName())
	writeSet(b, indent+2, "meter_name", selector.GetMeterName())
	writeSet(b, indent+2, "product_name", selector.GetProductName())
	writeSet(b, indent+2, "sku_name", selector.GetSkuName())
	writeSet(b, indent+2, "price_type", selector.GetPriceType())
	if selector.GetTierMinimumUnits() != "" {
		yamlemit.WriteKV(b, indent+2, "tier_minimum_units", selector.GetTierMinimumUnits(), true)
	}
	writeSet(b, indent+2, "meter_id", selector.GetMeterId())
	writeSet(b, indent+2, "unit_of_measure", selector.GetUnitOfMeasure())
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "price-book fetcher:", err)
	os.Exit(1)
}
