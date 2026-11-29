package main

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

const ratePlaces = 8
const costPlaces = ratePlaces + 6
const maxRateWholePlaces = 12

var decimal = regexp.MustCompile("^[0-9]+(\\.[0-9]+)?$")

// fixedPoint keeps prices and totals exact, including sub-cent differences.
func fixedPoint(value string, places int) (*big.Int, error) {
	whole, fraction, _ := strings.Cut(value, ".")
	if !decimal.MatchString(value) || len(fraction) > places {
		return nil, fmt.Errorf("%q must be a nonnegative decimal with up to %d fractional digits", value, places)
	}
	if places == ratePlaces && len(whole) > maxRateWholePlaces {
		return nil, fmt.Errorf("%q must have at most %d digits before the decimal point", value, maxRateWholePlaces)
	}
	units, _ := new(big.Int).SetString(whole+fraction+strings.Repeat("0", places-len(fraction)), 10)
	return units, nil
}

func costString(units *big.Int) string {
	digits := new(big.Int).Abs(units).String()
	if len(digits) <= costPlaces {
		digits = strings.Repeat("0", costPlaces+1-len(digits)) + digits
	}
	point := len(digits) - costPlaces
	result := digits[:point]
	if fraction := strings.TrimRight(digits[point:], "0"); fraction != "" {
		result += "." + fraction
	}
	if units.Sign() < 0 {
		result = "-" + result
	}
	return result
}
