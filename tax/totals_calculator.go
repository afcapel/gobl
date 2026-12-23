package tax

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
)

// TotalCalculator defines the base structure with the available
// data for calculating tax totals from TaxableLines.
type TotalCalculator struct {
	Country  l10n.TaxCountryCode
	Rounding cbc.Key
	Currency currency.Code
	Date     cal.Date
	Lines    []TaxableLine
	// Includes treats every combo with the category as included, without
	// setting the included flag in the results.
	Includes cbc.Code

	zero     num.Amount
	included *num.Amount
}

// TaxableLine defines what we expect from a line in order to subsequently calculate
// the taxes that need to be added or retained.
type TaxableLine interface {
	GetTaxes() Set
	GetTotal() num.Amount
}

// Calculate the totals according to the rounding rule, either using the
// currency's precision for every step, or maintaining precision until
// the final sums.
func (tc *TotalCalculator) Calculate(t *Total) error {
	tc.zero = tc.Currency.Def().Zero()

	// reset
	t.Categories = make([]*CategoryTotal, 0)
	t.Sum = tc.zero
	t.Retained = nil

	// get simplified list of lines
	taxLines := mapTaxLines(tc.Lines)
	if err := tc.prepareCombos(taxLines); err != nil {
		return err
	}

	if tc.Rounding == RoundingRuleCurrency {
		tc.calculateCurrencyTotals(t, taxLines)
	} else {
		tc.calculatePreciseTotals(t, taxLines)
	}

	// Included and non-included taxes at the same rate are calculated
	// apart, but reported as a single rate: the merge hides which part
	// of the amount was included, so keep that sum first.
	tc.included = t.included()
	t.mergeIncludedRates()
	tc.clearImpliedFlags(t, taxLines)
	return nil
}

// Included provides the sum of the tax amounts that were included in the
// line totals during the last calculation, or nil if there were none.
func (tc *TotalCalculator) Included() *num.Amount {
	return tc.included
}

// clearImpliedFlags removes the included flag from the taxes of the category
// that Includes already covers. Earlier versions of GOBL don't know the flag:
// writing it in documents that don't need it would change their digest, and
// those versions would then refuse them.
func (tc *TotalCalculator) clearImpliedFlags(t *Total, taxLines []*taxLine) {
	if tc.Includes.IsEmpty() {
		return
	}
	for _, tl := range taxLines {
		for _, c := range tl.taxes {
			if c.Category == tc.Includes {
				c.Included = false
			}
		}
	}
	if ct := t.Category(tc.Includes); ct != nil {
		for _, rt := range ct.Rates {
			rt.Included = false
		}
	}
}

// prepareCombos ensures the tax combos of every line have been calculated
// using the country and date, and that those included in the line totals
// are supported.
func (tc *TotalCalculator) prepareCombos(taxLines []*taxLine) error {
	for _, tl := range taxLines {
		for _, combo := range tl.taxes {
			if err := combo.calculate(tc.Country, tc.Date); err != nil {
				return err
			}
			include := combo.Category == tc.Includes
			if include && combo.Percent != nil {
				combo.Included = true
			}
			if include || combo.Included {
				if err := checkIncludedCombo(combo); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// checkIncludedCombo ensures the combo's category can be used for
// taxes included in prices.
func checkIncludedCombo(c *Combo) error {
	if c.retained {
		return ErrInvalidPricesInclude.WithMessage("cannot include retained category '%s'", c.Category.String())
	}
	if c.informative {
		return ErrInvalidPricesInclude.WithMessage("cannot include informative category '%s'", c.Category.String())
	}
	return nil
}

// taxLine is used to replace
type taxLine struct {
	total num.Amount
	taxes Set
}

func mapTaxLines(lines []TaxableLine) []*taxLine {
	tls := make([]*taxLine, len(lines))
	for i, v := range lines {
		tls[i] = &taxLine{
			total: v.GetTotal(),
			taxes: v.GetTaxes(),
		}
	}
	return tls
}
