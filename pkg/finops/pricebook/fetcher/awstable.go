package main

import (
	"strings"

	"github.com/pkg/errors"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/finops/pricebook"
)

// awsSelectors lists every AWS selector a book refreshes through: its
// entries' own, and each table's for every size in every region it lists.
func awsSelectors(book *pricebookv1.PriceBook) []*pricebookv1.AwsPriceSelector {
	var selectors []*pricebookv1.AwsPriceSelector
	for _, entry := range book.GetSpec().GetEntries() {
		for _, regional := range entry.GetPrices() {
			if selector := regional.GetAwsSelector(); selector != nil {
				selectors = append(selectors, selector)
			}
		}
	}
	for _, table := range book.GetSpec().GetTables() {
		if table.GetAwsSelector() == nil {
			continue
		}
		for _, region := range table.GetRegions() {
			for _, row := range table.GetRows() {
				selectors = append(selectors, pricebook.AwsRowSelector(table, row, region))
			}
		}
	}
	return selectors
}

// refreshAwsTable rewrites every row's price in each region the table
// lists, and returns how many it read. A size a region does not sell is
// left out of that region. A price the table already holds must still be
// there: one that AWS stopped listing is removed by hand, on purpose, and a
// size no region sells is a wrong selector.
func refreshAwsTable(offers map[awsDocument]*awsOffer, table *pricebookv1.PriceTable, today string) (int, error) {
	fetched := make([]map[string]string, len(table.GetRows()))
	for i := range fetched {
		fetched[i] = map[string]string{}
	}
	count := 0
	source := ""
	var gone []string
	for _, region := range table.GetRegions() {
		for i, row := range table.GetRows() {
			cell := &pricebookv1.RegionalPrice{Selector: &pricebookv1.RegionalPrice_AwsSelector{
				AwsSelector: pricebook.AwsRowSelector(table, row, region),
			}}
			err := refreshAwsPrice(offers, table.GetCurrency(), cell, today)
			if errors.Is(err, errNoProduct) {
				if _, held := row.GetPrices()[region.GetRegion()]; held {
					gone = append(gone, strings.TrimSpace(row.GetSize()+" "+region.GetRegion()))
				}
				continue
			}
			if err != nil {
				return 0, errors.Wrapf(err, "size %q in %s", row.GetSize(), region.GetRegion())
			}
			fetched[i][region.GetRegion()] = cell.GetListUnitPrice()
			// Every region is read from one version of the offer, so one
			// template names each region's own document.
			source = strings.Replace(cell.GetPriceSource(), "/"+region.GetRegion()+"/", "/{region}/", 1)
			count++
		}
	}
	if len(gone) > 0 {
		return 0, errors.Errorf("AWS no longer lists %d price(s) the table holds: %s", len(gone), strings.Join(gone, ", "))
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
		region.PriceSource, region.RetrievedOn = "", ""
	}
	table.PriceSource = source
	table.RetrievedOn = today
	return count, nil
}
