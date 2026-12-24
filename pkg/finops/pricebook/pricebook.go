// Package pricebook loads and validates the per-provider price books --
// the catalog/_pricing/pricebook/<provider>.yaml documents pinning every
// unit price the catalog's cost estimates cite (each with source URL and
// retrieval date). Estimate models reference entries by slug and never
// restate a price, so a price exists in exactly one place; the estimate
// generator joins the two and additionally rejects book entries no model
// references. Enrollment is the file's presence: every discovered book is
// held to this package's conformance gate, with no allowlist to keep in
// sync.
package pricebook

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/pkg/errors"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// Dir is the price books' home, relative to the repo root. Prices live
// centrally rather than beside kinds because one SKU's price serves
// many kinds and churns on the provider's cadence -- one tree to
// refresh, no touch on the kinds.
const Dir = "catalog/_pricing/pricebook"

// GlobalRegion is the region value of prices the provider prices
// identically everywhere (management fees, globally priced network SKUs).
const GlobalRegion = "global"

// PriceIn returns an entry's price for a region: the region's own, or the
// global one where it has none. nil means the book has not verified a price there, and the
// caller refuses -- another region's price would look right and be wrong.
func PriceIn(entry *pricebookv1.PriceBookEntry, region string) *pricebookv1.RegionalPrice {
	var global *pricebookv1.RegionalPrice
	for _, price := range entry.GetPrices() {
		switch price.GetRegion() {
		case region:
			return price
		case GlobalRegion:
			global = price
		}
	}
	return global
}

// Regions lists the regions an entry is priced in, in book order.
func Regions(entry *pricebookv1.PriceBookEntry) []string {
	var regions []string
	for _, price := range entry.GetPrices() {
		regions = append(regions, price.GetRegion())
	}
	return regions
}

// Path is a provider's price book location. The filename is the
// provider's identity (the provider directory name under catalog/).
func Path(repoRoot, provider string) string {
	return filepath.Join(repoRoot, Dir, provider+".yaml")
}

// Discover returns the providers that ship a price book, sorted.
func Discover(repoRoot string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(repoRoot, Dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	var providers []string
	for _, m := range matches {
		providers = append(providers, strings.TrimSuffix(filepath.Base(m), ".yaml"))
	}
	sort.Strings(providers)
	return providers, nil
}

// Load reads and strictly parses a provider's price book.
func Load(repoRoot, provider string) (*pricebookv1.PriceBook, error) {
	book := &pricebookv1.PriceBook{}
	if err := protobufyaml.Load(Path(repoRoot, provider), book); err != nil {
		return nil, errors.Wrapf(err, "loading price book for %s", provider)
	}
	return book, nil
}

// Book is a provider's prices ready to be read: every entry and every
// table row, by slug and by lookup identity.
type Book struct {
	entries    []*pricebookv1.PriceBookEntry
	bySlug     map[string]*pricebookv1.PriceBookEntry
	byIdentity map[string]*pricebookv1.PriceBookEntry
	tableOf    map[string]string
	discounts  map[string]*Discount
}

// NewBook indexes a price book. Two entries or rows wearing one slug or
// one lookup identity are an error: whichever were read would be a guess.
func NewBook(spec *pricebookv1.PriceBookSpec) (*Book, error) {
	book := &Book{
		bySlug:     map[string]*pricebookv1.PriceBookEntry{},
		byIdentity: map[string]*pricebookv1.PriceBookEntry{},
		tableOf:    map[string]string{},
	}
	for _, entry := range spec.GetEntries() {
		if err := book.add(entry); err != nil {
			return nil, err
		}
	}
	for _, table := range spec.GetTables() {
		for _, entry := range TableEntries(table) {
			if err := book.add(entry); err != nil {
				return nil, errors.Wrapf(err, "table %q", table.GetName())
			}
			book.tableOf[entry.GetName()] = table.GetName()
		}
	}
	if err := book.indexDiscounts(spec); err != nil {
		return nil, err
	}
	return book, nil
}

func (b *Book) add(entry *pricebookv1.PriceBookEntry) error {
	if b.bySlug[entry.GetName()] != nil {
		return errors.Errorf("price %q is declared more than once", entry.GetName())
	}
	b.bySlug[entry.GetName()] = entry
	b.entries = append(b.entries, entry)
	if len(entry.GetAttributes()) == 0 {
		return nil
	}
	key := identity(entry.GetServiceName(), entry.GetPricingUnit(), entry.GetCurrency(), entry.GetAttributes())
	if holder := b.byIdentity[key]; holder != nil {
		return errors.Errorf("prices %q and %q wear the same lookup identity", holder.GetName(), entry.GetName())
	}
	b.byIdentity[key] = entry
	return nil
}

// Entry returns the price a slug names, or nil.
func (b *Book) Entry(slug string) *pricebookv1.PriceBookEntry {
	return b.bySlug[slug]
}

// Lookup returns the one price wearing exactly these attributes, or nil.
func (b *Book) Lookup(service, unit, currency string, attributes map[string]string) *pricebookv1.PriceBookEntry {
	return b.byIdentity[identity(service, unit, currency, attributes)]
}

// Entries lists every entry and table row, in book order.
func (b *Book) Entries() []*pricebookv1.PriceBookEntry {
	return b.entries
}

// TableOf names the table a slug's row belongs to, or "" for an entry.
func (b *Book) TableOf(slug string) string {
	return b.tableOf[slug]
}

func identity(service, unit, currency string, attributes map[string]string) string {
	keys := make([]string, 0, len(attributes))
	for key := range attributes {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := []string{service, unit, currency}
	for _, key := range keys {
		parts = append(parts, key, attributes[key])
	}
	return strings.Join(parts, "\x00")
}

// Read loads and indexes a provider's price book. A missing book is not
// an error -- providers without priced estimates simply have none -- so
// callers get an empty book and their own "no price" answers stay precise.
func Read(repoRoot, provider string) (*Book, error) {
	providers, err := Discover(repoRoot)
	if err != nil {
		return nil, err
	}
	for _, p := range providers {
		if p != provider {
			continue
		}
		document, err := Load(repoRoot, provider)
		if err != nil {
			return nil, err
		}
		return NewBook(document.GetSpec())
	}
	return NewBook(nil)
}
