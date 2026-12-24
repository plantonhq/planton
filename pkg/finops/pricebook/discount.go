package pricebook

import (
	"math/big"

	"github.com/pkg/errors"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

// Discount is an automatic discount ready to apply: the program as the
// book declares it, and the share of the list price it takes off a
// resource that runs the whole period. Catalog estimates are whole months,
// so the whole period is the only share they need; the steps stay in the
// program for any reader that prices part of a period.
type Discount struct {
	Program *pricebookv1.AutomaticDiscount

	// Rate is the share of the list price taken off over the whole period,
	// e.g. 1/5 for a schedule of 100%, 86.67%, 73.33% and 60% by quarter.
	Rate *big.Rat
}

// DiscountOf returns the automatic discount the provider takes off an
// entry's price, or nil when its list price is what everyone pays.
func (b *Book) DiscountOf(entry *pricebookv1.PriceBookEntry) *Discount {
	return b.discounts[entry.GetAutomaticDiscount()]
}

// indexDiscounts reads the book's programs, refusing a schedule that does
// not describe one whole period, a program declared twice or cited by no
// entry, and an entry citing a program the book does not declare: each
// would be a discount applied or withheld by accident.
func (b *Book) indexDiscounts(spec *pricebookv1.PriceBookSpec) error {
	b.discounts = map[string]*Discount{}
	for _, program := range spec.GetAutomaticDiscounts() {
		if program.GetId() == "" || b.discounts[program.GetId()] != nil {
			return errors.Errorf("automatic discount %q is unnamed or declared more than once", program.GetId())
		}
		if program.GetName() == "" || program.GetPeriod() == "" || program.GetPriceSource() == "" || program.GetRetrievedOn() == "" {
			return errors.Errorf("automatic discount %q needs its name, period, price_source and retrieved_on", program.GetId())
		}
		rate, err := wholePeriodRate(program.GetSteps())
		if err != nil {
			return errors.Wrapf(err, "automatic discount %q", program.GetId())
		}
		b.discounts[program.GetId()] = &Discount{Program: program, Rate: rate}
	}
	cited := map[string]bool{}
	for _, entry := range b.entries {
		id := entry.GetAutomaticDiscount()
		if id == "" {
			continue
		}
		if b.discounts[id] == nil {
			return errors.Errorf("price %q names automatic discount %q, which the book does not declare", entry.GetName(), id)
		}
		cited[id] = true
	}
	for id := range b.discounts {
		if !cited[id] {
			return errors.Errorf("automatic discount %q reduces no price in the book", id)
		}
	}
	return nil
}

// wholePeriodRate is the share of the list price a schedule takes off a
// resource that runs the whole period: one less the multipliers weighted
// by how much of the period each step covers.
func wholePeriodRate(steps []*pricebookv1.AutomaticDiscountStep) (*big.Rat, error) {
	if len(steps) == 0 {
		return nil, errors.New("states no steps")
	}
	one := big.NewRat(1, 1)
	billed := new(big.Rat)
	for i, step := range steps {
		from, ok := new(big.Rat).SetString(step.GetFromShare())
		if !ok {
			return nil, errors.Errorf("step %d: from_share %q is not a decimal", i, step.GetFromShare())
		}
		multiplier, ok := new(big.Rat).SetString(step.GetPriceMultiplier())
		if !ok || multiplier.Sign() <= 0 || multiplier.Cmp(one) > 0 {
			return nil, errors.Errorf("step %d: price_multiplier %q is not above 0 and at most 1", i, step.GetPriceMultiplier())
		}
		if i == 0 && from.Sign() != 0 {
			return nil, errors.Errorf("the first step starts at %q, not at share 0", step.GetFromShare())
		}
		until := one
		if i+1 < len(steps) {
			next, ok := new(big.Rat).SetString(steps[i+1].GetFromShare())
			if !ok || next.Cmp(from) <= 0 || next.Cmp(one) >= 0 {
				return nil, errors.Errorf("step %d: from_share %q does not rise toward 1", i+1, steps[i+1].GetFromShare())
			}
			until = next
		}
		width := new(big.Rat).Sub(until, from)
		billed.Add(billed, width.Mul(width, multiplier))
	}
	return new(big.Rat).Sub(one, billed), nil
}
