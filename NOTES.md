# Notes on the converter

## Numeral system

The classical notation uses seven symbols and six subtractive pairs. Greedy
decomposition over those thirteen value/token pairs reproduces the canonical
form for every integer in 1..3999, so no lookup table beyond the pairs is
needed.

## Validation strategy

Parsing is greedy over the same table; the result is then re-encoded and
compared with the normalized input. A mismatch means the input was not
canonical (for example IIII, VX, or IC), so it is rejected rather than
silently repaired. Lowercase input and surrounding whitespace are normalized
before the comparison.

## Complexity

Both directions run in O(number of symbols emitted), bounded by the value
range. Memory use is proportional to the output length.

## Testing

Table tests live in roman_test.go. Each case names the edge it covers, so a
failure points at the rule rather than at an opaque value.
