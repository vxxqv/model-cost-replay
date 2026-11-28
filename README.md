# Model Cost Replay

[![CI](https://github.com/vxxqv/model-cost-replay/actions/workflows/ci.yml/badge.svg)](https://github.com/vxxqv/model-cost-replay/actions/workflows/ci.yml)

**Did the new run get more expensive because it used more tokens, or because rates changed?** Model Cost Replay answers that from two matched usage logs and two saved rate sheets. Use it to protect a model or prompt update with a cost limit in CI.

- Replay input, cache reads, cache writes and output at exact decimal rates.
- Compare the same case IDs, even when the number of calls per case changes.
- Set a budget or maximum increase. Export case-level results to JSON with input file hashes.

## Try the example

Download and extract a binary from the [latest release](https://github.com/vxxqv/model-cost-replay/releases/latest). Run from the extracted folder. On Windows, use `.\model-cost-replay.exe`. If you have Go, build from source with `go build ./cmd/model-cost-replay`.

```sh
./model-cost-replay --baseline examples/baseline.jsonl --candidate examples/candidate.jsonl --baseline-prices examples/prices-before.json --candidate-prices examples/prices-after.json
```

```text
2 paired cases · USD
Baseline          0.0135
Candidate         0.019725
Usage change      0.00495
Price change      0.001275
Total change      0.006225
```

Add `--budget 0.018` to make this example fail, or `--json` to read the breakdown by case. The sample uses fictional rates. Supply your own rate sheets and normalized token counts.

[Input and report format](docs/format.md) · [CI integration](docs/ci.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)

If the check catches a real cost surprise, share a sanitized reproduction in [Issues](https://github.com/vxxqv/model-cost-replay/issues).
