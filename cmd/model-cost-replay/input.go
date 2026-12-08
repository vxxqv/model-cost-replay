package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strings"
)

var identifier = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:/@-]{0,159}$")
var currencyCode = regexp.MustCompile("^[A-Z]{3}$")
var buckets = [...]string{"input", "cache_read", "cache_write", "output"}

type usage struct {
	Case       string `json:"case"`
	Model      string `json:"model"`
	Input      *int64 `json:"input_tokens"`
	CacheRead  *int64 `json:"cache_read_tokens"`
	CacheWrite *int64 `json:"cache_write_tokens"`
	Output     *int64 `json:"output_tokens"`
}

func (row usage) tokens() [4]int64 {
	return [4]int64{*row.Input - *row.CacheRead - *row.CacheWrite, *row.CacheRead, *row.CacheWrite, *row.Output}
}

type prices struct {
	currency string
	models   map[string][4]*big.Int
}

func strictDecode(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	return nil
}

func readPrices(data []byte) (prices, error) {
	var card struct {
		Currency string `json:"currency"`
		Models   []struct {
			Name  string            `json:"model"`
			Rates map[string]string `json:"rates"`
		} `json:"models"`
	}
	if err := strictDecode(bytes.TrimPrefix(data, []byte("\uFEFF")), &card); err != nil {
		return prices{}, err
	}
	if !currencyCode.MatchString(card.Currency) || len(card.Models) == 0 {
		return prices{}, fmt.Errorf("expected a three-letter currency and at least one model")
	}
	parsed := prices{currency: card.Currency, models: make(map[string][4]*big.Int)}
	for _, entry := range card.Models {
		if !identifier.MatchString(entry.Name) {
			return prices{}, fmt.Errorf("invalid model name %q", entry.Name)
		}
		if _, exists := parsed.models[entry.Name]; exists {
			return prices{}, fmt.Errorf("duplicate model %q", entry.Name)
		}
		if len(entry.Rates) != len(buckets) {
			return prices{}, fmt.Errorf("model %q needs input, cache_read, cache_write and output rates", entry.Name)
		}
		var rates [4]*big.Int
		for index, bucket := range buckets {
			value, err := fixedPoint(entry.Rates[bucket], ratePlaces)
			if err != nil {
				return prices{}, fmt.Errorf("model %q rate %s: %w", entry.Name, bucket, err)
			}
			rates[index] = value
		}
		parsed.models[entry.Name] = rates
	}
	return parsed, nil
}

func readUsage(data []byte) (map[string][]usage, error) {
	rows := make(map[string][]usage)
	scanner := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, []byte("\uFEFF"))))
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		row, err := parseUsage([]byte(text))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		rows[row.Case] = append(rows[row.Case], row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("expected at least one usage row")
	}
	return rows, nil
}

func parseUsage(data []byte) (usage, error) {
	var row usage
	if err := strictDecode(data, &row); err != nil {
		return usage{}, err
	}
	if !identifier.MatchString(row.Case) || !identifier.MatchString(row.Model) {
		return usage{}, fmt.Errorf("case and model must be nonempty identifiers")
	}
	for _, tokens := range []*int64{row.Input, row.CacheRead, row.CacheWrite, row.Output} {
		if tokens == nil || *tokens < 0 || *tokens > 1_000_000_000_000 {
			return usage{}, fmt.Errorf("all four token counts must be integers from zero to 1 trillion")
		}
	}
	if *row.CacheRead+*row.CacheWrite > *row.Input {
		return usage{}, fmt.Errorf("cached input exceeds total input")
	}
	return row, nil
}
