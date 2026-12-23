package main

import (
	"io"
	"net/http"
	"strings"
	"testing"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// priceList serves canned AWS price list documents by URL suffix.
type priceList map[string]string

func (p priceList) RoundTrip(request *http.Request) (*http.Response, error) {
	for suffix, body := range p {
		if strings.HasSuffix(request.URL.Path, suffix) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
		}
	}
	return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: http.NoBody, Request: request}, nil
}

func refresh(t *testing.T, list priceList, selector *pricebookv1.AwsPriceSelector) (*pricebookv1.RegionalPrice, error) {
	t.Helper()
	regional := &pricebookv1.RegionalPrice{
		Region:   selector.GetRegionCode(),
		Selector: &pricebookv1.RegionalPrice_AwsSelector{AwsSelector: selector},
	}
	offers := readAwsOffers(&http.Client{Transport: list}, []*pricebookv1.AwsPriceSelector{selector})
	err := refreshAwsPrice(offers, "USD", regional, "2026-01-02")
	return regional, err
}

func wantPrice(t *testing.T, regional *pricebookv1.RegionalPrice, err error, price string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if regional.GetListUnitPrice() != price {
		t.Errorf("price is %q, want %q", regional.GetListUnitPrice(), price)
	}
}

func wantError(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), contains) {
		t.Errorf("error is %v, want one saying %q", err, contains)
	}
}

const version = `{"currentVersion": "20260101"}`

func queueOffer(products, terms string) priceList {
	return priceList{
		"/AmazonQueue/index.json":                    version,
		"/AmazonQueue/20260101/eu-west-1/index.json": `{"products": {` + products + `}, "terms": {"OnDemand": {` + terms + `}}}`,
	}
}

func TestRefreshAwsPrice(t *testing.T) {
	selector := func() *pricebookv1.AwsPriceSelector {
		return &pricebookv1.AwsPriceSelector{OfferCode: "AmazonQueue", RegionCode: "eu-west-1", UsageType: "EU-Requests"}
	}
	product := func(sku string) string { return `"` + sku + `": {"attributes": {"usagetype": "EU-Requests"}}` }
	tier := func(code, begin, price string) string {
		return `"` + code + `": {"description": "tier ` + code + `", "beginRange": "` + begin + `", "pricePerUnit": {"USD": "` + price + `"}}`
	}
	terms := func(tiers ...string) string {
		return `"A": {"A.T": {"priceDimensions": {` + strings.Join(tiers, ",") + `}}}`
	}

	t.Run("one price", func(t *testing.T) {
		regional, err := refresh(t, queueOffer(product("A"), terms(tier("1", "0", "0.0040000000"))), selector())
		wantPrice(t, regional, err, "0.004")
		if want := priceListBaseURL + "/offers/v1.0/aws/AmazonQueue/20260101/eu-west-1/index.json"; regional.GetPriceSource() != want {
			t.Errorf("source is %q, want %q", regional.GetPriceSource(), want)
		}
	})
	t.Run("a free allowance and a volume discount leave the first paid tier", func(t *testing.T) {
		regional, err := refresh(t, queueOffer(product("A"), terms(
			tier("3", "1000", "0.2"), tier("1", "0", "0.0000000000"), tier("2", "25", "0.3"))), selector())
		wantPrice(t, regional, err, "0.3")
	})
	t.Run("two tiers starting together are ambiguous", func(t *testing.T) {
		_, err := refresh(t, queueOffer(product("A"), terms(tier("1", "0", "0.2"), tier("2", "0", "0.3"))), selector())
		wantError(t, err, "no single first paid tier")
	})
	t.Run("several free dimensions are never read as a price", func(t *testing.T) {
		_, err := refresh(t, queueOffer(product("A"), terms(tier("1", "0", "0"), tier("2", "5", "0"))), selector())
		wantError(t, err, "no single first paid tier")
	})
	t.Run("two products match", func(t *testing.T) {
		_, err := refresh(t, queueOffer(product("A")+","+product("B"), terms(tier("1", "0", "0.2"))), selector())
		wantError(t, err, "matches 2 products")
	})
	t.Run("a region AWS does not sell in", func(t *testing.T) {
		elsewhere := selector()
		elsewhere.RegionCode = "mx-central-1"
		_, err := refresh(t, queueOffer(product("A"), terms(tier("1", "0", "0.2"))), elsewhere)
		wantError(t, err, "404")
	})
}

func TestEc2IsStreamed(t *testing.T) {
	const header = `"FormatVersion","v1.0"
"OfferCode","AmazonEC2"
"SKU","OfferTermCode","RateCode","TermType","PriceDescription","StartingRange","Unit","PricePerUnit","Currency","usageType","operation"
`
	const rows = `"S1","T","S1.T.1","OnDemand","$0.1 per Linux, large","0","Hrs","0.1000000000","USD","EU-BoxUsage:m7i.large","RunInstances"
"S2","T","S2.T.1","OnDemand","$0.2 per Windows","0","Hrs","0.2","USD","EU-BoxUsage:m7i.large","RunInstances:0002"
"S1","R","S1.R.1","Reserved","upfront","0","Quantity","500","USD","EU-BoxUsage:m7i.large","RunInstances"
"S3","T","S3.T.1","OnDemand","dedicated","0","Hrs","0.3","USD","EU-DedicatedUsage:m7i.large","RunInstances"
"S4","T","S4.T.1","OnDemand","nat","0","Hrs","0.048","USD","EU-NatGateway-Hours","NatGateway"
`
	list := priceList{"/AmazonEC2/index.json": version, "/AmazonEC2/20260101/eu-west-1/index.csv": header + rows}
	selector := func(usageType, operation string) *pricebookv1.AwsPriceSelector {
		return &pricebookv1.AwsPriceSelector{OfferCode: "AmazonEC2", RegionCode: "eu-west-1", UsageType: usageType, Operation: operation}
	}

	regional, err := refresh(t, list, selector("EU-BoxUsage:m7i.large", "RunInstances"))
	wantPrice(t, regional, err, "0.1")
	regional, err = refresh(t, list, selector("EU-NatGateway-Hours", "NatGateway"))
	wantPrice(t, regional, err, "0.048")
	if !strings.HasSuffix(regional.GetPriceSource(), "/20260101/eu-west-1/index.csv") {
		t.Errorf("source %q is not the versioned document that was read", regional.GetPriceSource())
	}
	_, err = refresh(t, list, selector("EU-BoxUsage:m7i.xlarge", "RunInstances"))
	wantError(t, err, "matches no product")

	broken := priceList{"/AmazonEC2/index.json": version, "/AmazonEC2/20260101/eu-west-1/index.csv": `"SKU","TermType"` + "\n"}
	_, err = refresh(t, broken, selector("EU-NatGateway-Hours", "NatGateway"))
	wantError(t, err, "carries no")
}
