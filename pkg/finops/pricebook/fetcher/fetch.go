// Package main (the price-book fetcher) refreshes every regional price
// that carries a machine selector from its provider's public price API:
// the AWS Price List bulk API (this file), the Azure Retail Prices API
// (azure.go), and the GCP Cloud Billing Catalog API (gcp.go). For each
// refreshed price it rewrites the unit price, the price_source (a citation
// that can be fetched again -- AWS pins the offer's VERSIONED document URL,
// Azure records the version-pinned filter query, GCP records the service's
// SKU collection), and the retrieval date. Prices without a selector --
// and whole books without any -- are left untouched: they are refreshed by
// hand.
//
// Selection is deterministic or dead: a selector that matches zero or
// several products, price dimensions, tiers, or rates is a hard error,
// never a guess. Free-tier $0 dimensions sit beside the standard rate in
// every provider's catalog, and list-price semantics never net free tiers
// out: an AWS price sold in tiers reads the first tier that costs anything,
// and Azure and GCP selectors name their tier (tier_minimum_units,
// start_usage_amount).
//
// Run through `make generate-price-book`. Requires network access; CI never
// fetches -- the lint lane validates the committed snapshot. An unchanged
// upstream price rewrites a byte-identical book (apart from retrieved_on,
// which honestly records the re-verification date).
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// priceListBaseURL is the AWS Price List bulk API host. The offer files
// are public and unauthenticated; the regional files are small (tens of KB
// to tens of MB) where the all-region files can be enormous. EC2 is the
// exception: its regional files run to hundreds of MB and are streamed.
const priceListBaseURL = "https://pricing.us-east-1.amazonaws.com"

var decimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// offerIndex is the per-offer version index at
// /offers/v1.0/aws/<offer>/index.json.
type offerIndex struct {
	CurrentVersion string `json:"currentVersion"`
}

// offerFile is the slice of an offer document the fetcher reads: the two
// attributes a selector names, and the on-demand prices.
type offerFile struct {
	Products map[string]struct {
		Attributes struct {
			UsageType string `json:"usagetype"`
			Operation string `json:"operation"`
		} `json:"attributes"`
	} `json:"products"`
	Terms struct {
		OnDemand map[string]map[string]struct {
			PriceDimensions map[string]priceDimension `json:"priceDimensions"`
		} `json:"OnDemand"`
	} `json:"terms"`
}

type priceDimension struct {
	Description  string            `json:"description"`
	BeginRange   string            `json:"beginRange"`
	PricePerUnit map[string]string `json:"pricePerUnit"`
}

// awsMeter is what a selector matches a product by.
type awsMeter struct{ usageType, operation string }

// awsDocument names one offer document: an offer in one region, or the
// whole offer for globalRegionCode.
type awsDocument struct{ offerCode, regionCode string }

// awsOffer holds the meters one document was read for, and the versioned
// URL it was read from (the price_source every price it answers will cite).
// Each meter keeps its products apart, by SKU, so that two matching one
// selector are seen as two.
type awsOffer struct {
	versionedURL string
	products     map[awsMeter]map[string][]priceDimension
	// err is why the document could not be read; every price that needs it
	// reports it.
	err error
}

// globalRegionCode in a selector means the SKU is priced globally. Globally
// priced SKUs (Route 53 hosted zones) appear only in the offer-level price
// document, never in the regional slices, so the fetcher reads the whole
// offer for them.
const globalRegionCode = "global"

// documentsAtOnce bounds how many offer documents are read together. One
// can run to hundreds of MB.
const documentsAtOnce = 4

// readAwsOffers reads every document the selectors need, once each, and
// keeps only the meters they name: a whole region of a large offer holds
// many times more than any book prices.
func readAwsOffers(client *http.Client, selectors []*pricebookv1.AwsPriceSelector) map[awsDocument]*awsOffer {
	wanted := map[awsDocument]map[awsMeter]bool{}
	versions := map[string]string{}
	failures := map[string]error{}
	for _, selector := range selectors {
		offerCode := selector.GetOfferCode()
		document := awsDocument{offerCode, selector.GetRegionCode()}
		if wanted[document] == nil {
			wanted[document] = map[awsMeter]bool{}
		}
		wanted[document][awsMeter{selector.GetUsageType(), selector.GetOperation()}] = true
		if _, asked := versions[offerCode]; !asked {
			versions[offerCode], failures[offerCode] = currentVersion(client, offerCode)
		}
	}

	offers := map[awsDocument]*awsOffer{}
	var lock sync.Mutex
	var reading sync.WaitGroup
	slots := make(chan struct{}, documentsAtOnce)
	for document, meters := range wanted {
		reading.Add(1)
		go func() {
			defer reading.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			offer := &awsOffer{err: failures[document.offerCode]}
			if offer.err == nil {
				offer = readAwsOffer(client, document, versions[document.offerCode], meters)
			}
			lock.Lock()
			defer lock.Unlock()
			offers[document] = offer
		}()
	}
	reading.Wait()
	return offers
}

func currentVersion(client *http.Client, offerCode string) (string, error) {
	var index offerIndex
	if err := getJSON(client, fmt.Sprintf("%s/offers/v1.0/aws/%s/index.json", priceListBaseURL, offerCode), &index); err != nil {
		return "", errors.Wrapf(err, "resolving current version of offer %s", offerCode)
	}
	if index.CurrentVersion == "" {
		return "", errors.Errorf("offer %s version index carries no currentVersion", offerCode)
	}
	return index.CurrentVersion, nil
}

// awsDocumentURL is the versioned address of an offer document. EC2's
// regional documents are read in their CSV form, which can be streamed.
func awsDocumentURL(offerCode, version, regionCode string) string {
	base := fmt.Sprintf("%s/offers/v1.0/aws/%s/%s", priceListBaseURL, offerCode, version)
	switch {
	case regionCode == globalRegionCode:
		return base + "/index.json"
	case offerCode == ec2OfferCode:
		return base + "/" + regionCode + "/index.csv"
	}
	return base + "/" + regionCode + "/index.json"
}

func readAwsOffer(client *http.Client, document awsDocument, version string, meters map[awsMeter]bool) *awsOffer {
	offer := &awsOffer{
		versionedURL: awsDocumentURL(document.offerCode, version, document.regionCode),
		products:     map[awsMeter]map[string][]priceDimension{},
	}
	if strings.HasSuffix(offer.versionedURL, ".csv") {
		offer.err = offer.stream(client, meters)
		return offer
	}
	var file offerFile
	if err := getJSON(client, offer.versionedURL, &file); err != nil {
		offer.err = errors.Wrapf(err, "downloading offer %s %s for %s", document.offerCode, version, document.regionCode)
		return offer
	}
	for sku, product := range file.Products {
		meter := awsMeter{product.Attributes.UsageType, product.Attributes.Operation}
		if !meters[meter] {
			continue
		}
		offer.add(meter, sku)
		for _, term := range file.Terms.OnDemand[sku] {
			for _, dimension := range term.PriceDimensions {
				offer.add(meter, sku, dimension)
			}
		}
	}
	return offer
}

func (o *awsOffer) add(meter awsMeter, sku string, dimensions ...priceDimension) {
	if o.products[meter] == nil {
		o.products[meter] = map[string][]priceDimension{}
	}
	o.products[meter][sku] = append(o.products[meter][sku], dimensions...)
}

// errNoProduct says the region's offer carries nothing the selector
// matches. For one price that is a wrong selector; for a size in one of a
// table's regions it can simply be unsold there.
var errNoProduct = errors.New("matches no product")

// refreshAwsPrice rewrites one regional price's figure, source, and date from its
// selector's match in the regional offer document.
func refreshAwsPrice(offers map[awsDocument]*awsOffer, currency string, regional *pricebookv1.RegionalPrice, today string) error {
	selector := regional.GetAwsSelector()
	offer := offers[awsDocument{selector.GetOfferCode(), selector.GetRegionCode()}]
	if offer == nil {
		return errors.Errorf("offer %s was never read for %s", selector.GetOfferCode(), selector.GetRegionCode())
	}
	if offer.err != nil {
		return offer.err
	}

	products := offer.products[awsMeter{selector.GetUsageType(), selector.GetOperation()}]
	if len(products) == 0 {
		return errors.Wrapf(errNoProduct, "selector (usagetype %q, operation %q)", selector.GetUsageType(), selector.GetOperation())
	}
	if len(products) != 1 {
		return errors.Errorf("selector (usagetype %q, operation %q) matches %d products, want exactly 1",
			selector.GetUsageType(), selector.GetOperation(), len(products))
	}

	var dimensions []priceDimension
	for _, product := range products {
		for _, dimension := range product {
			if selector.GetDescriptionContains() != "" &&
				!strings.Contains(dimension.Description, selector.GetDescriptionContains()) {
				continue
			}
			if _, ok := dimension.PricePerUnit[currency]; !ok {
				return errors.Errorf("price dimension %q carries no %s price", dimension.Description, currency)
			}
			dimensions = append(dimensions, dimension)
		}
	}
	dimension, err := listPriceDimension(dimensions, currency)
	if err != nil {
		return err
	}

	price := trimDecimal(dimension.PricePerUnit[currency])
	if !decimalPattern.MatchString(price) {
		return errors.Errorf("fetched price %q is not a plain decimal", dimension.PricePerUnit[currency])
	}

	regional.ListUnitPrice = price
	regional.PriceSource = offer.versionedURL
	regional.RetrievedOn = today
	return nil
}

// listPriceDimension picks the dimension that states the list price. AWS
// sells many SKUs in tiers (a free allowance, then a rate, then cheaper
// rates at volume); the list price is the first tier that costs anything.
// Two tiers starting at the same usage are ambiguous, and an error.
func listPriceDimension(dimensions []priceDimension, currency string) (*priceDimension, error) {
	if len(dimensions) == 1 {
		return &dimensions[0], nil
	}
	var first *priceDimension
	var firstBegin *big.Rat
	ambiguous := false
	var descriptions []string
	for i := range dimensions {
		dimension := &dimensions[i]
		descriptions = append(descriptions, dimension.Description)
		price, ok := new(big.Rat).SetString(dimension.PricePerUnit[currency])
		if !ok {
			return nil, errors.Errorf("price dimension %q carries price %q, not a decimal",
				dimension.Description, dimension.PricePerUnit[currency])
		}
		if price.Sign() == 0 {
			continue
		}
		begin, ok := new(big.Rat).SetString(dimension.BeginRange)
		if !ok {
			return nil, errors.Errorf("price dimension %q starts at %q, not a decimal",
				dimension.Description, dimension.BeginRange)
		}
		switch {
		case first == nil || begin.Cmp(firstBegin) < 0:
			first, firstBegin, ambiguous = dimension, begin, false
		case begin.Cmp(firstBegin) == 0:
			ambiguous = true
		}
	}
	if first == nil || ambiguous {
		return nil, errors.Errorf("selector matches %d price dimensions %q and no single first paid tier -- disambiguate with description_contains",
			len(dimensions), descriptions)
	}
	return first, nil
}

// ec2OfferCode names the one offer too large to load whole: AWS lists every
// instance size against every operating system, tenancy and reservation.
const ec2OfferCode = "AmazonEC2"

// stream reads a regional EC2 document's CSV form row by row, keeping only
// the on-demand prices of the meters asked for.
func (o *awsOffer) stream(client *http.Client, meters map[awsMeter]bool) error {
	url := o.versionedURL
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.Errorf("GET %s: %s", url, response.Status)
	}

	reader := csv.NewReader(response.Body)
	reader.FieldsPerRecord = -1 // a few metadata rows precede the header
	reader.ReuseRecord = true

	names := []string{"SKU", "TermType", "PriceDescription", "StartingRange", "PricePerUnit", "Currency", "usageType", "operation"}
	column := map[string]int{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.Wrapf(err, "reading %s", url)
		}
		if len(column) == 0 {
			if record[0] != "SKU" {
				continue
			}
			for i, name := range record {
				column[name] = i
			}
			for _, name := range names {
				if _, ok := column[name]; !ok {
					return errors.Errorf("%s carries no %q column", url, name)
				}
			}
			continue
		}
		if record[column["TermType"]] != "OnDemand" ||
			!meters[awsMeter{record[column["usageType"]], record[column["operation"]]}] {
			continue
		}
		// The record's memory is reused, so whatever is kept is copied.
		field := func(name string) string { return strings.Clone(record[column[name]]) }
		o.add(awsMeter{field("usageType"), field("operation")}, field("SKU"), priceDimension{
			Description:  field("PriceDescription"),
			BeginRange:   field("StartingRange"),
			PricePerUnit: map[string]string{field("Currency"): field("PricePerUnit")},
		})
	}
	if len(column) == 0 {
		return errors.Errorf("%s carries no header row", url)
	}
	return nil
}

// trimDecimal drops the bulk API's zero-padding ("0.0225000000" ->
// "0.0225") without ever rounding.
func trimDecimal(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

func getJSON(client *http.Client, url string, out any) error {
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.Errorf("GET %s: %s", url, response.Status)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

// newClient bounds the wait for an answer tightly and the whole read
// loosely: a regional EC2 offer is hundreds of MB.
func newClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 60 * time.Second
	return &http.Client{Transport: transport, Timeout: 15 * time.Minute}
}
