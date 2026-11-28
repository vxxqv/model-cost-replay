# Gate a model change in CI

Keep a baseline usage export and dated rate sheet beside the evaluation cases.
Run the evaluator on the same cases for each candidate. If rates are unchanged,
supply the same sheet for both price flags.

```sh
go build -o model-cost-replay ./cmd/model-cost-replay
./model-cost-replay --baseline examples/baseline.jsonl --candidate examples/candidate.jsonl --baseline-prices examples/prices-before.json --candidate-prices examples/prices-after.json --max-increase 0.007 --json > cost-report.json
```

This example allows up to 0.007 USD more across the paired cohort. Use the
report’s case rows to locate increases. Keep the report as a CI artifact even
when the cost gate fails.
