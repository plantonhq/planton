package main

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

type answers func(url string) (int, string)

func (a answers) RoundTrip(request *http.Request) (*http.Response, error) {
	status, body := a(request.URL.String())
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
}

func item(region, price, tier string) retailPriceItem {
	return retailPriceItem{
		CurrencyCode: "USD", ArmRegionName: region, UnitOfMeasure: "1 Hour",
		RetailPrice: json.Number(price), TierMinimumUnits: json.Number(tier),
	}
}

func TestRowPricesReadEveryRegionOrRefuse(t *testing.T) {
	first := &pricebookv1.AzurePriceSelector{}
	perSecond := item("francesouth", "0.00003", "0")
	perSecond.UnitOfMeasure = "1 Second"
	for name, test := range map[string]struct {
		items    []retailPriceItem
		selector *pricebookv1.AzurePriceSelector
		want     map[string]string
		problem  string
	}{
		"each region its own":       {[]retailPriceItem{item("eastus", "0.10", "0"), item("westeurope", "0.12", "0")}, first, map[string]string{"eastus": "0.1", "westeurope": "0.12"}, ""},
		"a repeated price is one":   {[]retailPriceItem{item("eastus", "0.1", "0"), item("eastus", "0.10", "0.0")}, first, map[string]string{"eastus": "0.1"}, ""},
		"disagreeing prices":        {[]retailPriceItem{item("eastus", "0.1", "0"), item("eastus", "0.2", "0")}, first, nil, "disagreeing"},
		"unnamed tiers":             {[]retailPriceItem{item("eastus", "0", "0"), item("eastus", "0.2", "5")}, first, nil, "tier_minimum_units"},
		"a named tier":              {[]retailPriceItem{item("eastus", "0", "0"), item("eastus", "0.2", "5")}, &pricebookv1.AzurePriceSelector{TierMinimumUnits: "5"}, map[string]string{"eastus": "0.2"}, ""},
		"global with government":    {[]retailPriceItem{item("Global", "0.045", "0"), item("US Gov", "0.0562", "0")}, first, map[string]string{"global": "0.045", "usgovarizona": "0.0562", "usgovtexas": "0.0562", "usgovvirginia": "0.0562"}, ""},
		"government pays the same":  {[]retailPriceItem{item("", "0.5", "0"), item("US Gov", "0.5", "0")}, first, map[string]string{"global": "0.5"}, ""},
		"tiny prices stay exact":    {[]retailPriceItem{item("eastus", "0.00000249", "0")}, first, map[string]string{"eastus": "0.00000249"}, ""},
		"a billing zone":            {[]retailPriceItem{item("US Gov Zone 1", "545", "0"), item("Zone 1", "436", "0")}, first, map[string]string{"us-gov-zone-1": "545", "zone-1": "436"}, ""},
		"global, zoned in the API":  {[]retailPriceItem{item("", "0.5", "0"), item("Zone 1", "0.5", "0"), item("US Gov Zone 1", "0.63", "0")}, first, map[string]string{"global": "0.5", "usgovarizona": "0.63", "usgovtexas": "0.63", "usgovvirginia": "0.63"}, ""},
		"a global placeholder":      {[]retailPriceItem{item("Global", "0", "0"), item("eastus", "38", "0"), item("westus", "38", "0")}, first, map[string]string{"eastus": "38", "westus": "38"}, ""},
		"global beside a site":      {[]retailPriceItem{item("Global", "0.025", "0"), item("attatlanta1", "0.03", "0"), item("US Gov", "0.031", "0")}, first, map[string]string{"global": "0.025", "attatlanta1": "0.03", "usgovarizona": "0.031", "usgovtexas": "0.031", "usgovvirginia": "0.031"}, ""},
		"global beside regions":     {[]retailPriceItem{item("Global", "0.03", "0"), item("eastus", "0.03", "0")}, first, map[string]string{"eastus": "0.03"}, ""},
		"government not listed":     {[]retailPriceItem{item("Global", "0.1", "0")}, first, nil, "none for usgovarizona"},
		"zero in one region":        {[]retailPriceItem{item("eastus", "1", "0"), item("westus", "0", "0")}, first, map[string]string{"eastus": "1"}, ""},
		"a region without the tier": {[]retailPriceItem{item("eastus", "0", "0"), item("eastus", "0.5", "10"), item("indonesiacentral", "0.6", "0")}, &pricebookv1.AzurePriceSelector{TierMinimumUnits: "10"}, map[string]string{"eastus": "0.5"}, ""},
		"another unit elsewhere":    {[]retailPriceItem{item("eastus", "0.1", "0"), perSecond}, first, nil, "unit_of_measure"},
		"another unit left out":     {[]retailPriceItem{item("eastus", "0.1", "0"), perSecond}, &pricebookv1.AzurePriceSelector{UnitOfMeasure: "1 Hour"}, map[string]string{"eastus": "0.1"}, ""},
		"nothing":                   {nil, first, nil, "no prices"},
	} {
		got, err := rowPrices(test.items, test.selector, "USD")
		if test.problem != "" {
			if err == nil || !strings.Contains(err.Error(), test.problem) {
				t.Errorf("%s: got %v, %v, want an error saying %q", name, got, err, test.problem)
			}
			continue
		}
		if err != nil || !maps.Equal(got, test.want) {
			t.Errorf("%s: got %v, %v, want %v", name, got, err, test.want)
		}
	}
}

func sizes(selector string, regions string) *pricebookv1.PriceBook {
	book := &pricebookv1.PriceBook{}
	document := `{apiVersion: finops.planton.dev/v1, kind: PriceBook, metadata: {name: azure}, spec: {tables: [{
name: vm, service_name: VM, pricing_unit: hours, currency: USD, size_attribute: vm_size, attributes: {os: LINUX},
` + selector + regions + `rows: [{size: small, meter_name: S}, {size: large, meter_name: "L 1"}]}]}}`
	if err := protobufyaml.LoadYamlBytes([]byte(document), book); err != nil {
		panic(err)
	}
	return book
}

// TestAzureTableRefresh reads two pages for one size and one for the other,
// and proves the rendered table loads back to what was fetched.
func TestAzureTableRefresh(t *testing.T) {
	book := sizes(`azure_selector: {service_name: VM, arm_sku_name: "{size}", meter_name: "{meter_name}"}, `, "")
	table := book.GetSpec().GetTables()[0]
	row := func(region, price string) string {
		return `{"currencyCode":"USD","unitOfMeasure":"1 Hour","tierMinimumUnits":0.0,"armRegionName":"` + region + `","retailPrice":` + price + `}`
	}
	client := &http.Client{Transport: answers(func(url string) (int, string) {
		switch {
		case url == "https://page.two/":
			return 200, `{"Items":[` + row("westus", "0.2") + `]}`
		case strings.Contains(url, "small"):
			return 200, `{"Items":[` + row("eastus", "0.1") + `],"NextPageLink":"https://page.two/"}`
		}
		return 200, `{"Items":[` + row("eastus", "0.4") + `]}`
	})}
	count, err := refreshAzureTable(client, table, "2026-01-01")
	if err != nil || count != 3 {
		t.Fatalf("got %d, %v, want 3 prices", count, err)
	}
	if source := table.GetPriceSource(); !strings.HasSuffix(source, "serviceName eq 'VM' and armRegionName eq '{region}' and armSkuName eq '{size}' and meterName eq '{meter_name}' and priceType eq 'Consumption'") {
		t.Errorf("price_source: %s", source)
	}
	rendered := renderBook("", book)
	if !strings.Contains(rendered, `prices: {eastus: "0.1", westus: "0.2"}`) {
		t.Errorf("rendered:\n%s", rendered)
	}
	again := &pricebookv1.PriceBook{}
	if err := protobufyaml.LoadYamlBytes([]byte(rendered), again); err != nil {
		t.Fatal(err)
	}
	if renderBook("", again) != rendered {
		t.Error("a rendered table does not load back to itself")
	}
}

func TestATableIsRefreshedWholeOrNotAtAll(t *testing.T) {
	table := sizes(`azure_selector: {service_name: VM, arm_sku_name: "{size}"}, `, "").GetSpec().GetTables()[0]
	table.Rows[0].Prices = map[string]string{"eastus": "9"}
	client := &http.Client{Transport: answers(func(url string) (int, string) {
		if strings.Contains(url, "large") {
			return 200, `{"Items":[]}`
		}
		return 200, `{"Items":[{"currencyCode":"USD","armRegionName":"eastus","retailPrice":0.1,"tierMinimumUnits":0}]}`
	})}
	if _, err := refreshAzureTable(client, table, "2026-01-01"); err == nil || !strings.Contains(err.Error(), "large") {
		t.Errorf("want an error naming the size, got %v", err)
	}
	if table.GetRows()[0].GetPrices()["eastus"] != "9" || table.GetRetrievedOn() != "" {
		t.Error("a failed refresh changed the table")
	}
}

func TestAwsTableRefresh(t *testing.T) {
	book := sizes(`aws_selector: {offer_code: EC2, usage_type: "Box:{size}"}, `,
		`regions: [{region: us-east-1}, {region: eu-west-1, usage_type_prefix: "EU-"}], `)
	table := book.GetSpec().GetTables()[0]
	offer := func(usages ...string) string {
		products, terms := []string{}, []string{}
		for _, usage := range usages {
			products = append(products, `"`+usage+`":{"attributes":{"usagetype":"`+usage+`"}}`)
			terms = append(terms, `"`+usage+`":{"t":{"priceDimensions":{"d":{"pricePerUnit":{"USD":"0.500"}}}}}`)
		}
		return `{"products":{` + strings.Join(products, ",") + `},"terms":{"OnDemand":{` + strings.Join(terms, ",") + `}}}`
	}
	client := &http.Client{Transport: answers(func(url string) (int, string) {
		switch {
		case strings.Contains(url, "/v7/us-east-1/"):
			return 200, offer("Box:small", "Box:large")
		case strings.Contains(url, "/v7/eu-west-1/"):
			return 200, offer("EU-Box:small")
		}
		return 200, `{"currentVersion":"v7"}`
	})}
	refresh := func() (int, error) {
		return refreshAwsTable(readAwsOffers(client, awsSelectors(book)), table, "2026-01-01")
	}

	count, err := refresh()
	if err != nil || count != 3 {
		t.Fatalf("got %d, %v, want 3 prices", count, err)
	}
	if !maps.Equal(table.GetRows()[1].GetPrices(), map[string]string{"us-east-1": "0.5"}) {
		t.Errorf("a size a region does not sell has no price there: %v", table.GetRows()[1].GetPrices())
	}
	for _, price := range pricebook.TableEntries(table)[0].GetPrices() {
		if !strings.HasSuffix(price.GetPriceSource(), "/v7/"+price.GetRegion()+"/index.json") {
			t.Errorf("%s cites %s, not its own document", price.GetRegion(), price.GetPriceSource())
		}
	}

	table.Rows[1].Prices["eu-west-1"] = "0.4"
	if _, err := refresh(); err == nil || !strings.Contains(err.Error(), "large eu-west-1") {
		t.Errorf("a price AWS stopped listing must be named, got %v", err)
	}
	if table.GetRows()[1].GetPrices()["eu-west-1"] != "0.4" {
		t.Error("a failed refresh changed the table")
	}
}
