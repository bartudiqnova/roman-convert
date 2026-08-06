package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `usage: roman <value> [--to roman|int]

Convert between integers and Roman numerals.

  roman 1987 --to roman      prints MCMLXXXVII
  roman MCMLXXXVII --to int  prints 1987
`

var (
	errHelp  = errors.New("help requested")
	errUsage = errors.New("usage")
)

// parseArgs walks the argument list by hand so the value may sit before or
// after the --to flag. It returns the raw value and the target format.
func parseArgs(args []string) (string, string, error) {
	to := "roman"
	value := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return "", "", errHelp
		case arg == "--to" || arg == "-to":
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("%w: --to needs a value", errUsage)
			}
			i++
			to = args[i]
		case strings.HasPrefix(arg, "--to="):
			to = strings.TrimPrefix(arg, "--to=")
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("%w: unknown flag %q", errUsage, arg)
		default:
			if value != "" {
				return "", "", fmt.Errorf("%w: expected exactly one value", errUsage)
			}
			value = arg
		}
	}
	if value == "" {
		return "", "", fmt.Errorf("%w: missing value", errUsage)
	}
	if to != "roman" && to != "int" {
		return "", "", fmt.Errorf("%w: --to accepts roman or int", errUsage)
	}
	return value, to, nil
}

// convert applies the requested direction and returns the printable result.
func convert(value, to string) (string, error) {
	switch to {
	case "roman":
		n, err := strconv.Atoi(value)
		if err != nil {
			return "", fmt.Errorf("convert: %q is not an integer", value)
		}
		return ToRoman(n)
	case "int":
		n, err := FromRoman(value)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(n), nil
	}
	return "", fmt.Errorf("convert: unsupported target %q", to)
}

// run executes one CLI invocation and reports the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	value, to, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "%v\n\n%s", err, usageText)
		return 2
	}
	out, err := convert(value, to)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
