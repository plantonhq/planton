package main

import (
	"net/http"

	"github.com/pkg/errors"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
)

// refreshAwsTable rewrites every row's price in each region the table
// lists, and returns how many it read. A size a region does not sell is
// left out of that region; a size no region sells is a wrong selector.
func refreshAwsTable(client *http.Client, offers map[string]*regionalOffer, table *pricebookv1.PriceTable, today string) (int, error) {
	fetched := make([]map[string]string, len(table.GetRows()))
	for i := range fetched {
		fetched[i] = map[string]string{}
	}
	sources := map[string]string{}
	count := 0
	for _, region := range table.GetRegions() {
		for i, row := range table.GetRows() {
			cell := &pricebookv1.RegionalPrice{Selector: &pricebookv1.RegionalPrice_AwsSelector{
				AwsSelector: pricebook.AwsRowSelector(table, row, region),
			}}
			err := refreshAwsPrice(client, offers, table.GetCurrency(), cell, today)
			if errors.Is(err, errNoProduct) {
				continue
			}
			if err != nil {
				return 0, errors.Wrapf(err, "size %q in %s", row.GetSize(), region.GetRegion())
			}
			fetched[i][region.GetRegion()] = cell.GetListUnitPrice()
			sources[region.GetRegion()] = cell.GetPriceSource()
			count++
		}
	}
	for i, row := range table.GetRows() {
		if len(fetched[i]) == 0 {
			return 0, errors.Errorf("size %q matches no product in any region", row.GetSize())
		}
	}
	for i, row := range table.GetRows() {
		row.Prices = fetched[i]
	}
	for _, region := range table.GetRegions() {
		region.PriceSource = sources[region.GetRegion()]
	}
	table.RetrievedOn = today
	return count, nil
}
