# Usage, prices and reports

## Usage JSON Lines

Supply one object per model call. Each object includes `case`, `model`,
`input_tokens`, `cache_read_tokens`, `cache_write_tokens` and `output_tokens`.
Repeated case IDs group multiple calls. The compared datasets must contain the
same case IDs. Exact duplicate rows count as additional calls, so deduplicate
exports upstream when providers repeat usage records.

Input tokens include both cache buckets. Normalize provider exports before
running the CLI if they report regular and cached inputs separately. For each
call, ordinary input is total input less cache reads and cache writes. A missing
count is an input error. Supply zero when a cache category was absent.

## Price snapshots

Use a three-letter currency and a list of models with four rates. See
[the example](../examples/prices-before.json). Rates are decimal strings per
million tokens. The baseline snapshot must cover models in both runs, and the
candidate snapshot must cover candidate models. Both must use the same currency.
Record the invoice tariff, region, currency and pricing date alongside each file
so the comparison can be repeated. The model key can include a tariff identifier.

The report first prices both runs at baseline rates. The difference is the usage
change. It then reprices the candidate at candidate rates. The new difference
is the price change. The two changes sum exactly to the total change. Costs
cover the four token categories, so separately billed image, tool or request
fees are outside the estimate.

The source conventions for [GenAI usage](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-metrics.md)
and [cache-aware costing](https://langfuse.com/docs/observability/features/token-and-cost-tracking)
describe why the four categories need distinct rates.

## Results and CI

The text summary prints the currency and exact totals. `--json` also includes
each case, call counts, SHA-256 hashes of all inputs and any budget violations.
Monetary values are decimal strings. Rates accept up to eight fractional digits.
Use the full reported precision of up to fourteen fractional digits with
`--budget` and `--max-increase`. A cost equal to its cap passes. The CLI
returns 0 for success, 1 for an exceeded cap and 2 for invalid input or an
unreadable file.
