## Added

- `bill`: `tax.prices_include` accepts `TAXES`: each price includes every tax of its line, except retained and informative taxes, all on the same base. A Croatian menu price with 25% VAT and 3% PP is divided by 1.28, and one with 13% VAT only by 1.13. With the currency rounding rule, lines with the same taxes share running sums, so the bases and amounts match a till that takes the taxes out of the summed prices. Older GOBL versions read `TAXES` without an error, but if they recalculate, they treat the prices as net.
- `tax`: rule `GOBL-TAX-CATEGORYDEF-05` refuses a category with the code `TAXES`, so that the value can never be confused with a category.
