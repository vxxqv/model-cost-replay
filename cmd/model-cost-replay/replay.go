package main

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

type costs struct {
	Baseline      string `json:"baseline"`
	Candidate     string `json:"candidate"`
	UsageChange   string `json:"usage_change_at_old_prices"`
	PricingChange string `json:"pricing_change_at_candidate_usage"`
	TotalChange   string `json:"total_change"`
}

type caseResult struct {
	Case           string `json:"case"`
	BaselineCalls  int    `json:"baseline_calls"`
	CandidateCalls int    `json:"candidate_calls"`
	costs
}

type report struct {
	Format     string            `json:"format"`
	Currency   string            `json:"currency"`
	InputSHA   map[string]string `json:"input_sha256"`
	Totals     costs             `json:"totals"`
	Cases      []caseResult      `json:"cases"`
	Violations []string          `json:"violations"`
}

type comparison struct {
	baseline    *big.Int
	atOldPrices *big.Int
	candidate   *big.Int
}

func newComparison() comparison {
	return comparison{new(big.Int), new(big.Int), new(big.Int)}
}

func (result comparison) values() costs {
	return costs{
		Baseline:      costString(result.baseline),
		Candidate:     costString(result.candidate),
		UsageChange:   costString(new(big.Int).Sub(result.atOldPrices, result.baseline)),
		PricingChange: costString(new(big.Int).Sub(result.candidate, result.atOldPrices)),
		TotalChange:   costString(new(big.Int).Sub(result.candidate, result.baseline)),
	}
}

func priceUsage(items []usage, card prices) (*big.Int, error) {
	total := new(big.Int)
	for _, item := range items {
		rates, exists := card.models[item.Model]
		if !exists {
			return nil, fmt.Errorf("case %q uses %q, which has no rate in this snapshot", item.Case, item.Model)
		}
		for index, quantity := range item.tokens() {
			cost := new(big.Int).Mul(rates[index], big.NewInt(quantity))
			total.Add(total, cost)
		}
	}
	return total, nil
}

func missingCases(baseline, candidate map[string][]usage) []string {
	missing := []string{}
	for key := range baseline {
		if _, ok := candidate[key]; !ok {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	return missing
}

func replay(baseline, candidate map[string][]usage, old, current prices) (report, comparison, error) {
	out := report{Format: "model-cost-replay-v1", Currency: old.currency, Violations: []string{}}
	totals := newComparison()
	if current.currency != old.currency {
		return out, totals, fmt.Errorf("price snapshot currencies differ: %s and %s", old.currency, current.currency)
	}
	if missing := missingCases(baseline, candidate); len(missing) != 0 {
		return out, totals, fmt.Errorf("missing candidate cases: %s", strings.Join(missing, ", "))
	}
	if missing := missingCases(candidate, baseline); len(missing) != 0 {
		return out, totals, fmt.Errorf("new candidate cases: %s", strings.Join(missing, ", "))
	}
	ordered := make([]string, 0, len(baseline))
	for key := range baseline {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)
	for _, key := range ordered {
		original, err := priceUsage(baseline[key], old)
		if err != nil {
			return out, totals, fmt.Errorf("baseline at baseline prices: %w", err)
		}
		repriced, err := priceUsage(candidate[key], old)
		if err != nil {
			return out, totals, fmt.Errorf("candidate at baseline prices: %w", err)
		}
		latest, err := priceUsage(candidate[key], current)
		if err != nil {
			return out, totals, fmt.Errorf("candidate at current prices: %w", err)
		}
		totals.baseline.Add(totals.baseline, original)
		totals.atOldPrices.Add(totals.atOldPrices, repriced)
		totals.candidate.Add(totals.candidate, latest)
		result := comparison{original, repriced, latest}
		out.Cases = append(out.Cases, caseResult{key, len(baseline[key]), len(candidate[key]), result.values()})
	}
	out.Totals = totals.values()
	return out, totals, nil
}
