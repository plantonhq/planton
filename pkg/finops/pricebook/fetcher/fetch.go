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
	"time"

	"github.com/pkg/errors"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// priceListBaseURL is the AWS Price List bulk API host. The offer files
// are public and unauthenticated; the regional files are small (tens of
// KB) where the all-region files can be enormous. EC2 is the exception: its
// regional files run to hundreds of MB and are streamed (streamEc2Offer).
const priceListBaseURL = "https://pricing.us-east-1.amazonaws.com"

var decimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// offerIndex is the per-offer version index at
// /offers/v1.0/aws/<offer>/index.json.
type offerIndex struct {
	CurrentVersion string `json:"currentVersion"`
}

// offerFile is the slice of a regional offer document the fetcher reads:
// product attributes for selection, on-demand price dimensions for the
// price.
type offerFile struct {
	Products map[string]offerProduct `json:"products"`
	Terms    struct {
		OnDemand map[string]map[string]offerTerm `json:"OnDemand"`
	} `json:"terms"`
}

type offerProduct struct {
	Attributes map[string]string `json:"attributes"`
}

type offerTerm struct {
	PriceDimensions map[string]priceDimension `json:"priceDimensions"`
}

type priceDimension struct {
	Description  string            `json:"description"`
	BeginRange   string            `json:"beginRange"`
	PricePerUnit map[string]string `json:"pricePerUnit"`
}

// regionalOffer is one downloaded regional offer document plus the
// versioned URL it was read from (the price_source every entry it prices
// will cite).
type regionalOffer struct {
	file         *offerFile
	versionedURL string
}

// globalRegionCode in a selector means the SKU is priced globally. Globally
// priced SKUs (Route 53 hosted zones) appear only in the offer-level price
// document, never in the regional slices, so the fetcher reads the whole
// offer for them.
const globalRegionCode = "global"

// fetchOffer resolves an offer's current version and downloads its
// versioned price document -- the regional slice for regional SKUs, the
// offer-level document for globally priced ones.
func fetchOffer(client *http.Client, offerCode, regionCode string) (*regionalOffer, error) {
	indexURL := fmt.Sprintf("%s/offers/v1.0/aws/%s/index.json", priceListBaseURL, offerCode)
	var index offerIndex
	if err := getJSON(client, indexURL, &index); err != nil {
		return nil, errors.Wrapf(err, "resolving current version of offer %s", offerCode)
	}
	if index.CurrentVersion == "" {
		return nil, errors.Errorf("offer %s version index carries no currentVersion", offerCode)
	}

	if offerCode == ec2OfferCode && regionCode != globalRegionCode {
		versionedURL := fmt.Sprintf("%s/offers/v1.0/aws/%s/%s/%s/index.csv",
			priceListBaseURL, offerCode, index.CurrentVersion, regionCode)
		file, err := streamEc2Offer(client, versionedURL)
		if err != nil {
			return nil, errors.Wrapf(err, "streaming offer %s %s for %s", offerCode, index.CurrentVersion, regionCode)
		}
		return &regionalOffer{file: file, versionedURL: versionedURL}, nil
	}

	versionedURL := fmt.Sprintf("%s/offers/v1.0/aws/%s/%s/%s/index.json",
		priceListBaseURL, offerCode, index.CurrentVersion, regionCode)
	if regionCode == globalRegionCode {
		versionedURL = fmt.Sprintf("%s/offers/v1.0/aws/%s/%s/index.json",
			priceListBaseURL, offerCode, index.CurrentVersion)
	}
	var file offerFile
	if err := getJSON(client, versionedURL, &file); err != nil {
		return nil, errors.Wrapf(err, "downloading offer %s %s for %s", offerCode, index.CurrentVersion, regionCode)
	}
	return &regionalOffer{file: &file, versionedURL: versionedURL}, nil
}

// errNoProduct says the region's offer carries nothing the selector
// matches. For one price that is a wrong selector; for a size in one of a
// table's regions it can simply be unsold there.
var errNoProduct = errors.New("matches no product")

// refreshAwsPrice rewrites one regional price's figure, source, and date from its
// selector's match in the (cached) regional offer document.
func refreshAwsPrice(client *http.Client, offers map[string]*regionalOffer, currency string, regional *pricebookv1.RegionalPrice, today string) error {
	selector := regional.GetAwsSelector()
	offerKey := selector.GetOfferCode() + "/" + selector.GetRegionCode()
	offer, ok := offers[offerKey]
	if !ok {
		fetched, err := fetchOffer(client, selector.GetOfferCode(), selector.GetRegionCode())
		if err != nil {
			return err
		}
		offers[offerKey] = fetched
		offer = fetched
	}

	var matched []string
	for sku, product := range offer.file.Products {
		if product.Attributes["usagetype"] != selector.GetUsageType() {
			continue
		}
		if product.Attributes["operation"] != selector.GetOperation() {
			continue
		}
		matched = append(matched, sku)
	}
	if len(matched) == 0 {
		return errors.Wrapf(errNoProduct, "selector (usagetype %q, operation %q)", selector.GetUsageType(), selector.GetOperation())
	}
	if len(matched) != 1 {
		return errors.Errorf("selector (usagetype %q, operation %q) matches %d products, want exactly 1",
			selector.GetUsageType(), selector.GetOperation(), len(matched))
	}

	var dimensions []priceDimension
	for _, term := range offer.file.Terms.OnDemand[matched[0]] {
		for _, dimension := range term.PriceDimensions {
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

// ec2Meters are the usage types the streamed read keeps: On-Demand machines
// on shared hardware, volumes, and NAT gateways (which AWS sells under EC2).
// A selector outside them matches nothing and fails loudly.
var ec2Meters = regexp.MustCompile(`(^|-)(BoxUsage|EBS:|NatGateway)`)

// streamEc2Offer reads a regional EC2 offer's CSV form row by row, keeping
// only the on-demand prices of ec2Meters.
func streamEc2Offer(client *http.Client, url string) (*offerFile, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errors.Errorf("GET %s: %s", url, response.Status)
	}

	reader := csv.NewReader(response.Body)
	reader.FieldsPerRecord = -1 // a few metadata rows precede the header
	reader.ReuseRecord = true

	names := []string{"SKU", "OfferTermCode", "RateCode", "TermType", "PriceDescription",
		"StartingRange", "PricePerUnit", "Currency", "usageType", "operation"}
	column := map[string]int{}
	file := &offerFile{Products: map[string]offerProduct{}}
	file.Terms.OnDemand = map[string]map[string]offerTerm{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.Wrapf(err, "reading %s", url)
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
					return nil, errors.Errorf("%s carries no %q column", url, name)
				}
			}
			continue
		}
		// The record's memory is reused, so whatever is kept is copied.
		field := func(name string) string { return strings.Clone(record[column[name]]) }
		if record[column["TermType"]] != "OnDemand" || !ec2Meters.MatchString(record[column["usageType"]]) {
			continue
		}
		sku, term := field("SKU"), field("OfferTermCode")
		file.Products[sku] = offerProduct{Attributes: map[string]string{
			"usagetype": field("usageType"), "operation": field("operation"),
		}}
		if file.Terms.OnDemand[sku] == nil {
			file.Terms.OnDemand[sku] = map[string]offerTerm{}
		}
		if file.Terms.OnDemand[sku][term].PriceDimensions == nil {
			file.Terms.OnDemand[sku][term] = offerTerm{PriceDimensions: map[string]priceDimension{}}
		}
		file.Terms.OnDemand[sku][term].PriceDimensions[field("RateCode")] = priceDimension{
			Description:  field("PriceDescription"),
			BeginRange:   field("StartingRange"),
			PricePerUnit: map[string]string{field("Currency"): field("PricePerUnit")},
		}
	}
	if len(column) == 0 {
		return nil, errors.Errorf("%s carries no header row", url)
	}
	return file, nil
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
