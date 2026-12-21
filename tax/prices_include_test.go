package tax_test

import (
	"testing"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/es"
	"github.com/invopop/gobl/regimes/hr"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// With prices_include TAXES, a price includes every tax of its line, such as
// a Croatian menu price with VAT and, on drinks, the consumption tax (PP): a
// drink at 30.00 with 25% VAT and 3% PP has a base of 30.00 / 1.28 = 23.44.
func TestTotalCalculatorPricesIncludeTaxes(t *testing.T) {
	date := cal.MakeDate(2026, 7, 9)
	zero := currency.EUR.Def().Zero()
	calculate := func(t *testing.T, country string, rounding cbc.Key, lines ...tax.TaxableLine) (*tax.Total, error) {
		t.Helper()
		tc := &tax.TotalCalculator{
			Country:  "HR",
			Currency: currency.EUR,
			Rounding: rounding,
			Date:     date,
			Lines:    lines,
			Includes: tax.PricesIncludeTaxes,
		}
		if country != "" {
			tc.Country = l10n.TaxCountryCode(country)
		}
		tot := new(tax.Total)
		err := tc.Calculate(tot)
		tot.Round(zero)
		return tot, err
	}
	vat25 := &tax.Combo{Category: tax.CategoryVAT, Percent: num.NewPercentage(250, 3)}
	vat13 := &tax.Combo{Category: tax.CategoryVAT, Percent: num.NewPercentage(130, 3)}
	pp3 := &tax.Combo{Category: hr.TaxCategoryPP, Percent: num.NewPercentage(3, 2)}
	line := func(cents int64, combos ...*tax.Combo) tax.TaxableLine {
		set := make(tax.Set, len(combos))
		for i, c := range combos {
			cc := *c
			set[i] = &cc
		}
		return &taxableLine{taxes: set, amount: num.MakeAmount(cents, 2)}
	}
	rate := func(t *testing.T, tot *tax.Total, cat cbc.Code, percent string) *tax.RateTotal {
		t.Helper()
		ct := tot.Category(cat)
		require.NotNil(t, ct, "category %s", cat)
		for _, rt := range ct.Rates {
			if rt.Percent != nil && rt.Percent.String() == percent {
				return rt
			}
		}
		require.Fail(t, "rate not found", "%s %s", cat, percent)
		return nil
	}
	// The till takes each tax out of the summed menu prices; the precise
	// rule rounds the 25% base of 13.90625 on its own, to 13.91.
	drinksBase := map[cbc.Key]string{
		tax.RoundingRuleCurrency: "13.90",
		tax.RoundingRulePrecise:  "13.91",
	}
	// The precise rule also rounds the sum of the taxes on its own.
	taxSum := map[cbc.Key]string{
		tax.RoundingRuleCurrency: "7.95",
		tax.RoundingRulePrecise:  "7.94",
	}

	for _, rounding := range []cbc.Key{tax.RoundingRuleCurrency, tax.RoundingRulePrecise} {
		t.Run("one line with two taxes, "+rounding.String(), func(t *testing.T) {
			tot, err := calculate(t, "", rounding, line(3000, vat25, pp3))
			require.NoError(t, err)
			assert.Equal(t, "23.44", rate(t, tot, tax.CategoryVAT, "25.0%").Base.String())
			assert.Equal(t, "5.86", rate(t, tot, tax.CategoryVAT, "25.0%").Amount.String())
			assert.Equal(t, "0.70", rate(t, tot, hr.TaxCategoryPP, "3%").Amount.String())
			assert.Equal(t, "6.56", tot.Sum.String())
		})

		t.Run("the restaurant receipt, "+rounding.String(), func(t *testing.T) {
			// drinks and the cover charge with VAT and PP, food with VAT
			// only. The receipt shows VAT 25% 3.48 and PP 0.42 on a base of
			// 13.90, and VAT 13% 4.05 on 31.15.
			tot, err := calculate(t, "", rounding,
				line(420, vat25, pp3),
				line(460, pp3, vat25), // the order of the taxes does not matter
				line(1290, vat13),
				line(610, vat13),
				line(420, vat13),
				line(100, vat25, pp3),
				line(1200, vat13),
				line(800, vat25, pp3),
			)
			require.NoError(t, err)
			drinks := rate(t, tot, tax.CategoryVAT, "25.0%")
			pp := rate(t, tot, hr.TaxCategoryPP, "3%")
			food := rate(t, tot, tax.CategoryVAT, "13.0%")
			assert.Equal(t, drinksBase[rounding], drinks.Base.String())
			assert.Equal(t, "3.48", drinks.Amount.String())
			assert.Equal(t, drinksBase[rounding], pp.Base.String())
			assert.Equal(t, "0.42", pp.Amount.String())
			assert.Equal(t, "31.15", food.Base.String())
			assert.Equal(t, "4.05", food.Amount.String())
			assert.Equal(t, taxSum[rounding], tot.Sum.String())
		})

		t.Run("an exempt line includes nothing, "+rounding.String(), func(t *testing.T) {
			exempt := &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt}
			tot, err := calculate(t, "", rounding, line(1000, exempt))
			require.NoError(t, err)
			assert.Equal(t, "10.00", tot.Categories[0].Rates[0].Base.String())
			assert.Equal(t, "0.00", tot.Sum.String())
		})

		t.Run("a retained tax is not part of the price, "+rounding.String(), func(t *testing.T) {
			tot, err := calculate(t, "ES", rounding, &taxableLine{
				taxes: tax.Set{
					{Category: tax.CategoryVAT, Percent: num.NewPercentage(21, 2)},
					{Category: es.TaxCategoryIRPF, Percent: num.NewPercentage(15, 2)},
				},
				amount: num.MakeAmount(12100, 2),
			})
			require.NoError(t, err)
			assert.Equal(t, "100.00", rate(t, tot, tax.CategoryVAT, "21%").Base.String())
			assert.Equal(t, "21.00", rate(t, tot, tax.CategoryVAT, "21%").Amount.String())
			assert.Equal(t, "100.00", rate(t, tot, es.TaxCategoryIRPF, "15%").Base.String())
			assert.Equal(t, "15.00", tot.Retained.String())
		})
	}
}

func TestTotalIncludedAmount(t *testing.T) {
	tot := &tax.Total{
		Categories: []*tax.CategoryTotal{
			{Code: tax.CategoryVAT, Amount: num.MakeAmount(348, 2)},
			{Code: hr.TaxCategoryPP, Amount: num.MakeAmount(42, 2)},
			{Code: es.TaxCategoryIRPF, Amount: num.MakeAmount(150, 2), Retained: true},
		},
	}
	assert.Equal(t, "3.90", tot.IncludedAmount(tax.PricesIncludeTaxes).String())
	assert.Equal(t, "3.48", tot.IncludedAmount(tax.CategoryVAT).String())
	assert.Nil(t, tot.IncludedAmount(tax.CategoryGST))
	assert.Nil(t, tot.IncludedAmount(cbc.CodeEmpty))
}

func TestCategoryDefCodeNotTaxes(t *testing.T) {
	c := baseCategoryDef()
	c.Code = tax.PricesIncludeTaxes
	assert.ErrorContains(t, rules.Validate(c), "[GOBL-TAX-CATEGORYDEF-05] ($.code) category def code cannot be TAXES")
}
