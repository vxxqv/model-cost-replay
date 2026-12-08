package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func examples() []string {
	path := func(name string) string { return filepath.Join("..", "..", "examples", name) }
	return []string{
		"--baseline", path("baseline.jsonl"), "--candidate", path("candidate.jsonl"),
		"--baseline-prices", path("prices-before.json"), "--candidate-prices", path("prices-after.json"),
	}
}

func TestReplaySeparatesUsageAndPrices(t *testing.T) {
	var output, errors bytes.Buffer
	if code := run(append(examples(), "--json"), &output, &errors); code != 0 {
		t.Fatalf("exit %d: %s", code, &errors)
	}
	var receipt report
	if err := json.Unmarshal(output.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	want := costs{"0.0135", "0.019725", "0.00495", "0.001275", "0.006225"}
	if receipt.Totals != want || receipt.Currency != "USD" || len(receipt.Cases) != 2 {
		t.Fatalf("unexpected report %+v", receipt)
	}
	if len(receipt.InputSHA) != 4 || len(receipt.InputSHA["baseline"]) != 64 {
		t.Fatal("missing input fingerprints")
	}
	if receipt.Cases[0].Case != "retrieval" || receipt.Cases[0].Baseline != "0.0095" {
		t.Fatalf("cached tokens were not priced separately: %+v", receipt.Cases[0])
	}
}

func TestBudgetAndIncreaseGates(t *testing.T) {
	for _, tc := range []struct {
		flag, amount string
		exit         int
	}{{"--budget", "0.019725", 0}, {"--budget", "0.018", 1},
		{"--max-increase", "0.006", 1}, {"--max-increase", "0.006225", 0},
		{"--budget", "-1", 2}} {
		t.Run(tc.flag+tc.amount, func(t *testing.T) {
			var output, errors bytes.Buffer
			exit := run(append(examples(), tc.flag, tc.amount), &output, &errors)
			if exit != tc.exit {
				t.Fatalf("exit %d, want %d: %s %s", exit, tc.exit, &output, &errors)
			}
			if exit == 1 && !strings.Contains(output.String(), "FAIL "+tc.flag) {
				t.Fatalf("missing gate diagnosis: %s", &output)
			}
		})
	}
}

func TestGatesAcceptExactReportedCosts(t *testing.T) {
	for _, tc := range []struct {
		name, rate, tokens, exact, below string
	}{
		{"fractional", "0.00000001", "2", "0.00000000000002", "0.00000000000001"},
		{"large", "999999999999", "1000000000000", "999999999999000000", "999999999998999999.99999999999999"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			folder := t.TempDir()
			write := func(name, content string) string {
				t.Helper()
				path := filepath.Join(folder, name)
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
				return path
			}
			const row = `{"case":"x","model":"m","input_tokens":%s,"cache_read_tokens":0,"cache_write_tokens":0,"output_tokens":0}`
			baseline := write("baseline.jsonl", fmt.Sprintf(row, "0"))
			candidate := write("candidate.jsonl", fmt.Sprintf(row, tc.tokens))
			price := write("prices.json", fmt.Sprintf(`{"currency":"USD","models":[{"model":"m","rates":{"input":"%s","cache_read":"0","cache_write":"0","output":"0"}}]}`, tc.rate))
			args := []string{"--baseline", baseline, "--candidate", candidate, "--baseline-prices", price, "--candidate-prices", price, "--json"}
			for _, gate := range []string{"--budget", "--max-increase"} {
				for _, test := range []struct {
					amount string
					want   int
				}{{tc.exact, 0}, {tc.below, 1}, {"0.000000000000001", 2}} {
					var stdout, stderr bytes.Buffer
					if code := run(append(args, gate, test.amount), &stdout, &stderr); code != test.want {
						t.Fatalf("%s %s: exit %d, want %d: %s %s", gate, test.amount, code, test.want, &stdout, &stderr)
					}
					if test.want == 2 {
						continue
					}
					var result report
					if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
						t.Fatal(err)
					}
					if result.Totals.Candidate != tc.exact || result.Totals.TotalChange != tc.exact || len(result.Violations) != test.want {
						t.Fatalf("%s %s: unexpected report %+v", gate, test.amount, result)
					}
				}
			}
		})
	}
}

func TestRowsRequireCompleteCompatibleTokenBuckets(t *testing.T) {
	for _, line := range []string{
		`{"case":"x","model":"m","input_tokens":8,"cache_read_tokens":9,"cache_write_tokens":0,"output_tokens":0}`,
		`{"case":"x","model":"m","input_tokens":8,"cache_read_tokens":0,"output_tokens":0}`,
		`{"case":"x","model":"m","input_tokens":8,"cache_read_tokens":0,"cache_write_tokens":0,"output_tokens":-1}`,
	} {
		if _, err := readUsage([]byte(line)); err == nil {
			t.Fatalf("accepted invalid input: %s", line)
		}
	}
}

func TestReplayRequiresPairedCasesAndPriceCoverage(t *testing.T) {
	baseline := map[string][]usage{"x": {}}
	card := prices{currency: "USD"}
	if _, _, err := replay(baseline, map[string][]usage{"y": {}}, card, card); err == nil {
		t.Fatal("compared unmatched cohort")
	}
	candidate := map[string][]usage{"x": {{Case: "x", Model: "unknown"}}}
	if _, _, err := replay(baseline, candidate, card, card); err == nil || !strings.Contains(err.Error(), "candidate at baseline prices") {
		t.Fatalf("unexpected missing price result: %v", err)
	}
	if _, _, err := replay(baseline, baseline, card, prices{currency: "GBP"}); err == nil {
		t.Fatal("treated currencies as interchangeable")
	}
}

func TestCLIInputError(t *testing.T) {
	if code := run(nil, io.Discard, io.Discard); code != 2 {
		t.Fatalf("missing arguments exited %d", code)
	}
}

func TestUTF8BOMAtStartOfInputFiles(t *testing.T) {
	const row = `{"case":"x","model":"m","input_tokens":8,"cache_read_tokens":0,"cache_write_tokens":0,"output_tokens":3}`
	const card = `{"currency":"USD","models":[{"model":"m","rates":{"input":"1","cache_read":"2","cache_write":"3","output":"4"}}]}`
	rows, usageErr := readUsage([]byte("\uFEFF" + row + "\n"))
	if usageErr != nil || len(rows["x"]) != 1 || rows["x"][0].tokens() != [4]int64{8, 0, 0, 3} {
		t.Fatalf("usage with an initial UTF-8 BOM: %v %v", rows, usageErr)
	}
	prices, pricesErr := readPrices([]byte("\uFEFF" + card))
	if pricesErr != nil || prices.currency != "USD" || len(prices.models) != 1 {
		t.Fatalf("prices with an initial UTF-8 BOM: %v %v", prices, pricesErr)
	}
	if _, err := readUsage([]byte(row + "\n\uFEFF" + row)); err == nil {
		t.Fatal("accepted a BOM inside the usage file")
	}
}
