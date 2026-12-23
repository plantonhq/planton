// Azure half of the fetcher: refreshes prices carrying an azure_selector
// from the Azure Retail Prices API (prices.azure.com, public and
// unauthenticated). The fetcher composes an OData $filter from the
// selector, follows pagination, and requires the surviving rows to agree
// on exactly one price -- the API repeats a meter once per display region,
// so several rows carrying one identical price are that one price, while
// rows disagreeing on price or unit are a hard error, never a guess.
//
// A price table asks once per row and reads every region from the answer.
//
// Money discipline: the API types retailPrice as a JSON float, so every
// number is decoded as json.Number and kept as its raw decimal token --
// float64 never touches a price.
package main

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
)

// retailPricesBaseURL is the Azure Retail Prices API endpoint.
const retailPricesBaseURL = "https://prices.azure.com/api/retail/prices"

// retailPricesAPIVersion is pinned deliberately: from this version on the
// API matches filter values CASE-SENSITIVELY, which is what makes a
// selector deterministic instead of best-effort.
const retailPricesAPIVersion = "2023-01-01-preview"

// retailPriceItem is the slice of one Retail Prices API row the fetcher
// reads. Prices decode as json.Number (raw decimal tokens, never float64).
type retailPriceItem struct {
	CurrencyCode     string      `json:"currencyCode"`
	RetailPrice      json.Number `json:"retailPrice"`
	TierMinimumUnits json.Number `json:"tierMinimumUnits"`
	ArmRegionName    string      `json:"armRegionName"`
	MeterID          string      `json:"meterId"`
	MeterName        string      `json:"meterName"`
	ProductName      string      `json:"productName"`
	SkuName          string      `json:"skuName"`
	ArmSkuName       string      `json:"armSkuName"`
	ServiceName      string      `json:"serviceName"`
	UnitOfMeasure    string      `json:"unitOfMeasure"`
	Type             string      `json:"type"`
}

// retailPricesPage is one page of the Retail Prices API response.
type retailPricesPage struct {
	Items        []retailPriceItem `json:"Items"`
	NextPageLink string            `json:"NextPageLink"`
}

// azureFilter composes the OData $filter the selector describes. A meter_id
// anchors alone (plus priceType); otherwise every populated name field
// becomes an equality predicate, in a stable order so the recorded
// price_source is reproducible.
func azureFilter(selector *pricebookv1.AzurePriceSelector) string {
	priceType := selector.GetPriceType()
	if priceType == "" {
		priceType = "Consumption"
	}
	var parts []string
	if selector.GetMeterId() != "" {
		parts = append(parts, fmt.Sprintf("meterId eq '%s'", selector.GetMeterId()))
	} else {
		for _, predicate := range []struct{ field, value string }{
			{"serviceName", selector.GetServiceName()},
			{"armRegionName", selector.GetArmRegionName()},
			{"armSkuName", selector.GetArmSkuName()},
			{"meterName", selector.GetMeterName()},
			{"productName", selector.GetProductName()},
			{"skuName", selector.GetSkuName()},
		} {
			if predicate.value != "" {
				parts = append(parts, fmt.Sprintf("%s eq '%s'", predicate.field, predicate.value))
			}
		}
	}
	parts = append(parts, fmt.Sprintf("priceType eq '%s'", priceType))
	return strings.Join(parts, " and ")
}

// azureSourceURL is the refetchable citation recorded as price_source: the
// exact query, version-pinned, in readable (unencoded) form -- the same
// convention the book's hand-verified Azure entries already use.
func azureSourceURL(filter string) string {
	return fmt.Sprintf("%s?api-version=%s&currencyCode='USD'&$filter=%s",
		retailPricesBaseURL, retailPricesAPIVersion, filter)
}

// fetchAzurePrices runs one filter against the Retail Prices API and
// returns every row across all pages.
func fetchAzurePrices(client *http.Client, filter string) ([]retailPriceItem, error) {
	query := url.Values{}
	query.Set("api-version", retailPricesAPIVersion)
	query.Set("currencyCode", "'USD'")
	query.Set("$filter", filter)
	next := retailPricesBaseURL + "?" + query.Encode()

	var items []retailPriceItem
	for next != "" {
		page, err := getRetailPricesPage(client, next)
		if err != nil {
			return nil, err
		}
		items = append(items, page.Items...)
		next = page.NextPageLink
	}
	return items, nil
}

func getRetailPricesPage(client *http.Client, pageURL string) (*retailPricesPage, error) {
	response, err := client.Get(pageURL)
	// The API throttles and asks for a pause; anything else is an error.
	for wait := 5 * time.Second; err == nil && response.StatusCode == http.StatusTooManyRequests && wait <= 40*time.Second; wait *= 2 {
		response.Body.Close()
		time.Sleep(wait)
		response, err = client.Get(pageURL)
	}
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return nil, errors.Errorf("GET %s: %s: %s", pageURL, response.Status, strings.TrimSpace(string(body)))
	}
	decoder := json.NewDecoder(response.Body)
	decoder.UseNumber()
	page := &retailPricesPage{}
	if err := decoder.Decode(page); err != nil {
		return nil, errors.Wrapf(err, "decoding %s", pageURL)
	}
	return page, nil
}

// refreshAzurePrice rewrites one regional price's figure, source, and date from its
// selector's matches in the Retail Prices API.
func refreshAzurePrice(client *http.Client, currency string, regional *pricebookv1.RegionalPrice, today string) error {
	selector := regional.GetAzureSelector()
	filter := azureFilter(selector)

	items, err := fetchAzurePrices(client, filter)
	if err != nil {
		return err
	}
	price, err := agreedPrice(items, selector, currency)
	if err != nil {
		return errors.Wrapf(err, "filter %q", filter)
	}

	regional.ListUnitPrice = price
	regional.PriceSource = azureSourceURL(filter)
	regional.RetrievedOn = today
	return nil
}

// errTierNotSold says the rows matched, but none at the tier or unit the
// selector names.
var errTierNotSold = errors.New("matches no prices")

// agreedPrice returns the one price the rows of a single region agree on.
func agreedPrice(items []retailPriceItem, selector *pricebookv1.AzurePriceSelector, currency string) (string, error) {
	// Tier discipline: a tiered meter must name the tier it prices; an
	// untiered meter must not need to.
	var survivors []retailPriceItem
	tiers := map[string]bool{}
	for _, item := range items {
		if selector.GetUnitOfMeasure() != "" && item.UnitOfMeasure != selector.GetUnitOfMeasure() {
			continue
		}
		tier := trimDecimal(item.TierMinimumUnits.String())
		tiers[tier] = true
		if selector.GetTierMinimumUnits() != "" && tier != trimDecimal(selector.GetTierMinimumUnits()) {
			continue
		}
		survivors = append(survivors, item)
	}
	if selector.GetTierMinimumUnits() == "" && len(tiers) > 1 {
		return "", errors.Errorf("matches %d tiers %v -- disambiguate with tier_minimum_units", len(tiers), keys(tiers))
	}
	if len(survivors) == 0 {
		return "", errTierNotSold
	}

	// Agreement discipline: the API repeats one meter across display
	// regions; identical rows are one price, disagreeing rows are a bug in
	// the selector.
	price := ""
	unit := ""
	for _, item := range survivors {
		if item.CurrencyCode != currency {
			return "", errors.Errorf("matched a %s price, entry is %s", item.CurrencyCode, currency)
		}
		itemPrice := trimDecimal(item.RetailPrice.String())
		if !decimalPattern.MatchString(itemPrice) {
			return "", errors.Errorf("fetched price %q is not a plain decimal", item.RetailPrice.String())
		}
		if price == "" {
			price, unit = itemPrice, item.UnitOfMeasure
			continue
		}
		if itemPrice != price || item.UnitOfMeasure != unit {
			return "", errors.Errorf("matches disagreeing prices (%s per %q vs %s per %q) -- tighten the selector",
				price, unit, itemPrice, item.UnitOfMeasure)
		}
	}
	return price, nil
}

// azureFirstRegion tells a product priced by region from a global one:
// whatever Azure prices by region, it prices here.
const azureFirstRegion = "eastus"

// azureGovernment is what the API's "US Gov" label covers: the regions a
// government-cloud price of a globally sold meter applies in.
var azureGovernment = []string{"usgovarizona", "usgovtexas", "usgovvirginia"}

// rowPrices reads one row's price in every region from one query's rows. A
// meter Azure sells at one price is labelled "Global" (or carries no
// region), with "US Gov" beside it for the government regions. Without that
// second price the refresh stops: the commercial price must never answer
// for a government region.
//
// A product priced by region can carry a "Global" row too, some of them
// placeholders at zero. It is not a price for the regions Azure leaves out,
// so it is dropped and those regions stay unpriced. A global product may
// list a few operator sites ("attatlanta1") beside its global price.
//
// A region labelled as a billing zone ("Zone 1") is keyed "zone-1".
func rowPrices(items []retailPriceItem, selector *pricebookv1.AzurePriceSelector, currency string) (map[string]string, error) {
	hasGlobal, soldByRegion := false, false
	for _, item := range items {
		hasGlobal = hasGlobal || isGlobalLabel(item.ArmRegionName)
		soldByRegion = soldByRegion || item.ArmRegionName == azureFirstRegion
	}

	byRegion := map[string][]retailPriceItem{}
	unit := selector.GetUnitOfMeasure()
	for _, item := range items {
		if soldByRegion && isGlobalLabel(item.ArmRegionName) {
			continue
		}
		if unit == "" {
			unit = item.UnitOfMeasure
		}
		if item.UnitOfMeasure != unit {
			if selector.GetUnitOfMeasure() != "" {
				continue
			}
			return nil, errors.Errorf("is priced per %q in some regions and per %q in others -- name the unit_of_measure", unit, item.UnitOfMeasure)
		}
		switch label := item.ArmRegionName; {
		case isGlobalLabel(label):
			byRegion[pricebook.GlobalRegion] = append(byRegion[pricebook.GlobalRegion], item)
		case label == "US Gov", hasGlobal && label == "US Gov Zone 1":
			for _, region := range azureGovernment {
				byRegion[region] = append(byRegion[region], item)
			}
		default:
			region := strings.ReplaceAll(strings.ToLower(label), " ", "-")
			byRegion[region] = append(byRegion[region], item)
		}
	}
	prices := map[string]string{}
	for region, rows := range byRegion {
		price, err := agreedPrice(rows, selector, currency)
		if stderrors.Is(err, errTierNotSold) {
			// This region's list has no such tier or unit. It stays
			// unpriced: another tier's price would be a guess.
			continue
		}
		if err != nil {
			return nil, errors.Wrapf(err, "in %s", region)
		}
		if strings.Trim(price, "0.") == "" {
			// The list carries zeros for things it does not sell there.
			continue
		}
		prices[region] = price
	}
	if len(prices) == 0 {
		return nil, errors.New("matches no prices")
	}
	if global := prices[pricebook.GlobalRegion]; global != "" {
		for region, price := range prices {
			if region != pricebook.GlobalRegion && price == global {
				delete(prices, region)
			}
		}
		for _, region := range azureGovernment {
			if len(byRegion[region]) == 0 {
				return nil, errors.Errorf("has a global price and none for %s, which the global one would answer for", region)
			}
		}
	}
	return prices, nil
}

func isGlobalLabel(region string) bool {
	return region == "" || region == "Global"
}

// azureReaders is how many queries run at once. The API is public and
// throttles; at this pace a whole book of 2,000 sizes takes a few minutes.
const azureReaders = 16

// refreshAzureTable rewrites every row's prices, one query per row for
// every region at once, and returns how many it read. A table is refreshed
// whole or not at all, so its one date is true of every price.
func refreshAzureTable(client *http.Client, table *pricebookv1.PriceTable, today string) (int, error) {
	rows := table.GetRows()
	fetched := make([]map[string]string, len(rows))
	problems := make([]error, len(rows))
	next := make(chan int)
	var readers sync.WaitGroup
	for range azureReaders {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for i := range next {
				selector := pricebook.AzureRowSelector(table, rows[i])
				filter := azureFilter(selector)
				items, err := fetchAzurePrices(client, filter)
				if err == nil {
					fetched[i], err = rowPrices(items, selector, table.GetCurrency())
				}
				problems[i] = errors.Wrapf(err, "size %q: filter %q", rows[i].GetSize(), filter)
			}
		}()
	}
	for i := range rows {
		next <- i
	}
	close(next)
	readers.Wait()

	if err := stderrors.Join(problems...); err != nil {
		return 0, err
	}
	count := 0
	for i, row := range rows {
		row.Prices = fetched[i]
		count += len(fetched[i])
	}
	cited := proto.Clone(table.GetAzureSelector()).(*pricebookv1.AzurePriceSelector)
	// The source answers for the price it sits beside. Where the API's own
	// region label is not the region a price is read for, it leaves the
	// region out and returns every row of the meter.
	cited.ArmRegionName = "{region}"
	for _, prices := range fetched {
		for region := range prices {
			if region == pricebook.GlobalRegion || strings.Contains(region, "-") {
				cited.ArmRegionName = ""
			}
		}
	}
	table.PriceSource = azureSourceURL(azureFilter(cited))
	table.RetrievedOn = today
	return count, nil
}

func keys(set map[string]bool) []string {
	var out []string
	for k := range set {
		out = append(out, k)
	}
	return out
}
