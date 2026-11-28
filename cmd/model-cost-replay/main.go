package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
)

func readFile(path string, digests map[string]string, key string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(data)
	digests[key] = hex.EncodeToString(digest[:])
	return bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), nil
}

func readInput[T any](path, key string, digests map[string]string, parse func([]byte) (T, error)) (T, error) {
	var empty T
	data, err := readFile(path, digests, key)
	if err != nil {
		return empty, err
	}
	value, err := parse(data)
	if err != nil {
		return empty, fmt.Errorf("%s (%s): %w", key, path, err)
	}
	return value, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("model-cost-replay", flag.ContinueOnError)
	flags.SetOutput(stderr)
	baselinePath := flags.String("baseline", "", "baseline usage JSONL")
	candidatePath := flags.String("candidate", "", "candidate usage JSONL")
	oldPath := flags.String("baseline-prices", "", "baseline price snapshot JSON")
	newPath := flags.String("candidate-prices", "", "candidate price snapshot JSON")
	budget := flags.String("budget", "", "maximum candidate cost in the snapshot currency")
	increase := flags.String("max-increase", "", "maximum increase in the snapshot currency")
	jsonOutput := flags.Bool("json", false, "write the full JSON report")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *baselinePath == "" || *candidatePath == "" || *oldPath == "" || *newPath == "" || flags.NArg() != 0 {
		fmt.Fprintln(stderr, "Supply --baseline, --candidate, --baseline-prices and --candidate-prices. See --help.")
		return 2
	}
	digests := make(map[string]string)
	baseline, err := readInput(*baselinePath, "baseline", digests, readUsage)
	if err != nil {
		return inputError(stderr, err)
	}
	candidate, err := readInput(*candidatePath, "candidate", digests, readUsage)
	if err != nil {
		return inputError(stderr, err)
	}
	old, err := readInput(*oldPath, "baseline_prices", digests, readPrices)
	if err != nil {
		return inputError(stderr, err)
	}
	current, err := readInput(*newPath, "candidate_prices", digests, readPrices)
	if err != nil {
		return inputError(stderr, err)
	}
	result, totals, err := replay(baseline, candidate, old, current)
	if err != nil {
		return inputError(stderr, err)
	}
	result.InputSHA = digests
	change := new(big.Int).Sub(totals.candidate, totals.baseline)
	for _, gate := range []struct {
		name string
		cap  string
		cost *big.Int
	}{{"budget", *budget, totals.candidate}, {"max-increase", *increase, change}} {
		if gate.cap == "" {
			continue
		}
		limit, err := fixedPoint(gate.cap, costPlaces)
		if err != nil {
			return inputError(stderr, fmt.Errorf("--%s: %w", gate.name, err))
		}
		if gate.cost.Cmp(limit) > 0 {
			result.Violations = append(result.Violations, "--"+gate.name+" "+gate.cap+" exceeded by "+costString(new(big.Int).Sub(gate.cost, limit)))
		}
	}
	if *jsonOutput {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(result); err != nil {
			return inputError(stderr, err)
		}
	} else {
		fmt.Fprintf(stdout, "%d paired cases · %s\nBaseline          %s\nCandidate         %s\nUsage change      %s\nPrice change      %s\nTotal change      %s\n",
			len(result.Cases), result.Currency, result.Totals.Baseline, result.Totals.Candidate,
			result.Totals.UsageChange, result.Totals.PricingChange, result.Totals.TotalChange)
		for _, violation := range result.Violations {
			fmt.Fprintln(stdout, "FAIL "+violation)
		}
	}
	if len(result.Violations) > 0 {
		return 1
	}
	return 0
}

func inputError(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, err)
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
