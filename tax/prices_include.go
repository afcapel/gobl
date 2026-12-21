package tax

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
)

// PricesIncludeTaxes is the prices_include value that says that each price
// includes every tax of its line, except retained and informative taxes,
// which are never part of a price. A Croatian menu price, for example,
// includes VAT and, on drinks, the consumption tax (PP). It is not a
// category code: no category may use it.
const PricesIncludeTaxes cbc.Code = "TAXES"

// pricesIncludeCombo reports whether a price that includes the given code
// includes the combo's tax.
func pricesIncludeCombo(includes cbc.Code, c *Combo) bool {
	if includes == PricesIncludeTaxes {
		return !c.retained && !c.informative
	}
	return c.Category == includes
}

// pricesIncludeCategory reports whether a price that includes the given code
// includes the category's taxes.
func pricesIncludeCategory(includes cbc.Code, ct *CategoryTotal) bool {
	if includes == PricesIncludeTaxes {
		return !ct.Retained && !ct.Informative
	}
	return ct.Code == includes
}

// IncludedPercent adds up the percents of the combos that a price including
// the given code includes. It returns nil when no combo with a percent is
// included.
func (s Set) IncludedPercent(includes cbc.Code) *num.Percentage {
	var combos []*Combo
	for _, c := range s {
		if c.Percent != nil && pricesIncludeCombo(includes, c) {
			combos = append(combos, c)
		}
	}
	if len(combos) == 0 {
		return nil
	}
	sum := percentSum(combos)
	return &sum
}

// percentSum adds up the percents of combos that all have one. They apply to
// the same base, so a price that includes them is that base times one plus
// their sum.
func percentSum(combos []*Combo) num.Percentage {
	sum := *combos[0].Percent
	for _, c := range combos[1:] {
		sum = addPercentages(sum, *c.Percent)
	}
	return sum
}

// IncludedAmount adds up the amounts of the categories that prices including
// the given code include, or returns nil when there are none.
func (t *Total) IncludedAmount(includes cbc.Code) *num.Amount {
	if t == nil || includes.IsEmpty() {
		return nil
	}
	var sum *num.Amount
	for _, ct := range t.Categories {
		if !pricesIncludeCategory(includes, ct) {
			continue
		}
		a := ct.Amount
		if sum != nil {
			a = sum.Add(a)
		}
		sum = &a
	}
	return sum
}

// addPercentages adds two percentages without losing the precision of
// either of them.
func addPercentages(a, b num.Percentage) num.Percentage {
	sum := a.Base().MatchPrecision(b.Base()).Add(b.Base())
	return num.MakePercentage(sum.Value(), sum.Exp())
}
