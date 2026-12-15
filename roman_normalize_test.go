package main

import (
	"errors"
	"testing"
)

func TestFromRomanNormalizesInput(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{"lowercase", "mcmlxxxvii", 1987},
		{"surrounding spaces", "  XLII  ", 42},
		{"tabs and newline", "\tXIV\n", 14},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FromRoman(tc.in)
			if err != nil {
				t.Fatalf("FromRoman(%q) error = %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("FromRoman(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestFromRomanRejectsNonCanonical(t *testing.T) {
	for _, in := range []string{"IIII", "VX", "IC", "MMMM"} {
		if _, err := FromRoman(in); !errors.Is(err, ErrInvalidNumeral) {
			t.Fatalf("FromRoman(%q) error = %v, want ErrInvalidNumeral", in, err)
		}
	}
}
