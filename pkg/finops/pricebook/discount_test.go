package pricebook

import (
	"math/big"
	"strings"
	"testing"

	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
)

func schedule(shares ...string) []*pricebookv1.AutomaticDiscountStep {
	var steps []*pricebookv1.AutomaticDiscountStep
	for i := 0; i < len(shares); i += 2 {
		steps = append(steps, &pricebookv1.AutomaticDiscountStep{FromShare: shares[i], PriceMultiplier: shares[i+1]})
	}
	return steps
}

func discountedBook(steps []*pricebookv1.AutomaticDiscountStep, cited string) *pricebookv1.PriceBookSpec {
	return &pricebookv1.PriceBookSpec{
		AutomaticDiscounts: []*pricebookv1.AutomaticDiscount{{
			Id: "sustained", Name: "Google's sustained-use discount", Period: "calendar month",
			Steps: steps, PriceSource: "https://example.com", RetrievedOn: "2026-12-24",
		}},
		Entries: []*pricebookv1.PriceBookEntry{
			{Name: "n2-instance-core", AutomaticDiscount: cited},
			{Name: "e2-instance-core"},
		},
	}
}

// Google's two published schedules come to the discounts its page states
// for a machine that runs the whole month.
func TestAWholeMonthEarnsTheWholeSchedule(t *testing.T) {
	for _, c := range []struct {
		name  string
		steps []*pricebookv1.AutomaticDiscountStep
		want  *big.Rat
	}{
		{"n1", schedule("0", "1", "0.25", "0.8", "0.5", "0.6", "0.75", "0.4"), big.NewRat(3, 10)},
		{"n2", schedule("0", "1", "0.25", "0.8667", "0.5", "0.7333", "0.75", "0.6"), big.NewRat(1, 5)},
		{"flat", schedule("0", "0.9"), big.NewRat(1, 10)},
	} {
		book, err := NewBook(discountedBook(c.steps, "sustained"))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := book.DiscountOf(book.Entry("n2-instance-core"))
		if got == nil || got.Rate.Cmp(c.want) != 0 {
			t.Errorf("%s: whole-month discount %v, want %v", c.name, got, c.want.FloatString(4))
		}
		if book.DiscountOf(book.Entry("e2-instance-core")) != nil {
			t.Errorf("%s: a price that names no discount carries one", c.name)
		}
	}
}

func TestABookRefusesADiscountItCannotApply(t *testing.T) {
	for _, c := range []struct {
		name, want string
		spec       *pricebookv1.PriceBookSpec
	}{
		{"cited by nothing", "reduces no price", discountedBook(schedule("0", "0.8"), "")},
		{"not declared", "does not declare", discountedBook(schedule("0", "0.8"), "committed")},
		{"starts late", "not at share 0", discountedBook(schedule("0.25", "0.8"), "sustained")},
		{"shares fall", "does not rise", discountedBook(schedule("0", "1", "0.5", "0.8", "0.25", "0.6"), "sustained")},
		{"raises the price", "at most 1", discountedBook(schedule("0", "1.2"), "sustained")},
		{"no steps", "no steps", discountedBook(nil, "sustained")},
	} {
		_, err := NewBook(c.spec)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error naming %q", c.name, err, c.want)
		}
	}
}
