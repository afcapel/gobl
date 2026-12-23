## Added

- `tax`: `included` flag on combos, indicating that the tax is already included
  in the amounts it applies to. Supports multiple categories per line and mixing
  lines with and without taxes included.
- `tax`: `included` flag on rate totals, set when the tax was included in all of
  the amounts of the base. Included and additional taxes with the same rate share
  a single rate total, without the flag.
- `num`: `Percentage.Add` method.

## Changed

- `bill`: `prices_include` now has the same effect as the `included` flag on
  every tax with the same category. The flag is left out of those taxes, so
  documents that use `prices_include` do not change.
- `bill`: `totals.tax_included` is the sum of all included taxes, and is no
  longer set when there are only exempt taxes.

## Deprecated

- `bill`: `tax.prices_include`, use the `included` flag of each tax instead.
