package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestToRoman(t *testing.T) {
	cases := []struct {
		name    string
		in      int
		want    string
		wantErr error
	}{
		{"minimum", 1, "I", nil},
		{"subtractive four", 4, "IV", nil},
		{"subtractive nine", 9, "IX", nil},
		{"forty", 40, "XL", nil},
		{"year 1987", 1987, "MCMLXXXVII", nil},
		{"upper bound", 3999, "MMMCMXCIX", nil},
		{"zero rejected", 0, "", ErrOutOfRange},
		{"negative rejected", -3, "", ErrOutOfRange},
		{"too large", 4000, "", ErrOutOfRange},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ToRoman(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ToRoman(%d) error = %v, want %v", tc.in, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("ToRoman(%d) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFromRoman(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    int
		wantErr error
	}{
		{"simple", "X", 10, nil},
		{"subtractive", "MCMXC", 1990, nil},
		{"lowercase accepted", "mcmlxxxvii", 1987, nil},
		{"padded", "  XLII  ", 42, nil},
		{"empty", "", 0, ErrInvalidNumeral},
		{"repeated ones", "IIII", 0, ErrInvalidNumeral},
		{"bad pair", "VX", 0, ErrInvalidNumeral},
		{"unknown letter", "MCMA", 0, ErrInvalidNumeral},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FromRoman(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("FromRoman(%q) error = %v, want %v", tc.in, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("FromRoman(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantValue string
		wantTo    string
		wantErr   error
	}{
		{"flag after value", []string{"1987", "--to", "roman"}, "1987", "roman", nil},
		{"flag before value", []string{"--to", "int", "MCMLXXXVII"}, "MCMLXXXVII", "int", nil},
		{"equals form", []string{"42", "--to=int"}, "42", "int", nil},
		{"default target", []string{"42"}, "42", "roman", nil},
		{"help", []string{"--help"}, "", "", errHelp},
		{"missing value", []string{"--to", "int"}, "", "", errUsage},
		{"unknown flag", []string{"--fast", "42"}, "", "", errUsage},
		{"two values", []string{"1", "2"}, "", "", errUsage},
		{"bad target", []string{"42", "--to", "hex"}, "", "", errUsage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value, to, err := parseArgs(tc.args)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("parseArgs(%v) error = %v, want %v", tc.args, err, tc.wantErr)
			}
			if value != tc.wantValue || to != tc.wantTo {
				t.Fatalf("parseArgs(%v) = (%q, %q), want (%q, %q)", tc.args, value, to, tc.wantValue, tc.wantTo)
			}
		})
	}
}

func TestRun(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"to roman", []string{"1987", "--to", "roman"}, 0, "MCMLXXXVII\n", ""},
		{"to int", []string{"MCMLXXXVII", "--to", "int"}, 0, "1987\n", ""},
		{"help", []string{"--help"}, 0, usageText, ""},
		{"usage error", []string{}, 2, "", "missing value"},
		{"bad number", []string{"12x"}, 1, "", "not an integer"},
		{"out of range", []string{"4000"}, 1, "", "outside"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run(tc.args, &out, &errBuf)
			if code != tc.wantCode {
				t.Fatalf("run(%v) code = %d, want %d", tc.args, code, tc.wantCode)
			}
			if out.String() != tc.wantOut {
				t.Fatalf("run(%v) stdout = %q, want %q", tc.args, out.String(), tc.wantOut)
			}
			if !strings.Contains(errBuf.String(), tc.wantErr) {
				t.Fatalf("run(%v) stderr = %q, want substring %q", tc.args, errBuf.String(), tc.wantErr)
			}
		})
	}
}
