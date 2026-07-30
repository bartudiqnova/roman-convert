package main

import (
	"errors"
	"fmt"
	"strings"
)

// The classical Roman system represents 1..3999 without extension bars, so
// both conversion directions treat that span as the valid domain.
const (
	MinValue = 1
	MaxValue = 3999
)

var (
	// ErrOutOfRange reports an integer outside [MinValue, MaxValue].
	ErrOutOfRange = errors.New("value outside 1..3999")
	// ErrInvalidNumeral reports a string that is not a canonical numeral.
	ErrInvalidNumeral = errors.New("invalid roman numeral")
)

// symbol pairs a decimal value with its numeral token. The slice is ordered
// from largest to smallest so the greedy pass stays a single loop.
type symbol struct {
	value   int
	numeral string
}

var symbols = []symbol{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

// ToRoman converts n to its canonical Roman numeral.
func ToRoman(n int) (string, error) {
	if n < MinValue || n > MaxValue {
		return "", fmt.Errorf("to roman: %d: %w", n, ErrOutOfRange)
	}
	var b strings.Builder
	for _, sym := range symbols {
		for n >= sym.value {
			b.WriteString(sym.numeral)
			n -= sym.value
		}
	}
	return b.String(), nil
}

// FromRoman parses a Roman numeral, accepting lowercase and surrounding
// whitespace. The parse is greedy over the same table, then verified by
// re-encoding: a mismatch means the input was not canonical, so forms such
// as "IIII" or "VX" are rejected instead of silently repaired.
func FromRoman(input string) (int, error) {
	s := strings.ToUpper(strings.TrimSpace(input))
	if s == "" {
		return 0, fmt.Errorf("from roman: empty input: %w", ErrInvalidNumeral)
	}
	total := 0
	rest := s
	for _, sym := range symbols {
		for strings.HasPrefix(rest, sym.numeral) {
			total += sym.value
			rest = rest[len(sym.numeral):]
		}
	}
	if rest != "" || total < MinValue || total > MaxValue {
		return 0, fmt.Errorf("from roman: %q: %w", input, ErrInvalidNumeral)
	}
	canonical, err := ToRoman(total)
	if err != nil || canonical != s {
		return 0, fmt.Errorf("from roman: %q: %w", input, ErrInvalidNumeral)
	}
	return total, nil
}
