# roman-convert

A command line converter between integers and Roman numerals, built with the
Go standard library only. The valid domain is 1..3999, the range the classical
notation can express without extension bars.

## Quick start

```
git clone https://github.com/bartudiqnova/roman-convert
cd roman-convert
go run . 1987 --to roman
```

## Synopsis

```
roman <value> [--to roman|int]
```

The value may appear before or after the flag; both orders parse the same.

## Flags

| Flag | Values | Default | Effect |
| --- | --- | --- | --- |
| `--to` | `roman`, `int` | `roman` | Selects the conversion direction |
| `-h`, `--help` | none | none | Prints usage and exits with 0 |

The `--to=value` form is accepted as well.

## Examples

```
$ go run . 1987 --to roman
MCMLXXXVII

$ go run . MCMLXXXVII --to int
1987

$ go run . 4000
to roman: 4000: value outside 1..3999

$ go run . IIII --to int
from roman: "IIII": invalid roman numeral
```

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Conversion succeeded, or help was printed |
| 1 | The input parsed but could not be converted |
| 2 | Usage error: missing value, unknown flag, unsupported `--to` |

## Validation

Lowercase input and surrounding whitespace are normalized before parsing.
Non-canonical forms such as `IIII`, `VX`, or `IC` are rejected rather than
repaired, and integers outside 1..3999 are refused in both directions.

## Tests

```
go test ./...
```

The table tests in `roman_test.go` name the rule each case covers, so a
failure points at the rule instead of a bare value.

## License

MIT. See `LICENSE`.
