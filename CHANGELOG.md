# Changelog

## 0.1.2

- Read UTF-8 price cards and usage logs saved with a leading byte-order mark.
- Keep the original input bytes in the receipt hashes.

## 0.1.1

- See the [0.1.1 release](https://github.com/vxxqv/model-cost-replay/releases/tag/v0.1.1) for the previous patch.

# Model Cost Replay changelog

## 0.1.1

- Accept the exact amounts printed in reports as budget and maximum-increase caps.

## 0.1.0

- Compare paired usage logs at two explicit rate snapshots.
- Separate usage and tariff changes and report each case with input hashes.
- Price cache reads and writes separately and enforce optional cost limits.
- Ship tested standalone binaries with local example files.
