package mathx

import (
	"encoding/hex"
	"math"
	"testing"
)

func float80FromHex(t *testing.T, s string) Float80 {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return NewFloat80FromBytes(b)
}

func TestFloat80Float64(t *testing.T) {
	testCases := []struct {
		in     string
		expect float64
	}{
		{"400EAC44000000000000", 44100},
		{"3FFF8000000000000000", 1},
		{"BFFF8000000000000000", -1},
		{"00000000000000000000", 0},
		{"80000000000000000000", math.Copysign(0, -1)},
		// too large for float64
		{"7FFE8000000000000000", math.Inf(1)},
		{"FFFE8000000000000000", math.Inf(-1)},
		{"44008000000000000000", math.Inf(1)},
		// too small for normal float64
		{"00018000000000000000", 0},
		{"80018000000000000000", math.Copysign(0, -1)},
		{"3BCD8000000000000000", 0x1p-1074},
		{"BBCD8000000000000000", -0x1p-1074},
		// inf and nan, nan keeps sign and truncated payload with quiet bit set
		{"7FFF8000000000000000", math.Inf(1)},
		{"FFFF8000000000000000", math.Inf(-1)},
		{"7FFFC000000000000000", math.Float64frombits(0x7FF8000000000000)},
		{"FFFFC000000000000000", math.Float64frombits(0xFFF8000000000000)},
		{"7FFFC000000000000800", math.Float64frombits(0x7FF8000000000001)},
		{"FFFFDEADBEEF12345800", math.Float64frombits(0xFFFBD5B7DDE2468B)},
		{"7FFFA000000000000000", math.Float64frombits(0x7FFC000000000000)},
		{"7FFF8000000000000001", math.Float64frombits(0x7FF8000000000000)},
	}
	for _, tc := range testCases {
		actual := float80FromHex(t, tc.in).Float64()
		if math.Float64bits(actual) != math.Float64bits(tc.expect) {
			t.Errorf("%s: expected %v (0x%016X), got %v (0x%016X)",
				tc.in, tc.expect, math.Float64bits(tc.expect), actual, math.Float64bits(actual))
		}
	}
}

// Tests below are from https://github.com/mewspring/mewmew-l/blob/master/internal/float80/float80_test.go
// (public domain, unlicense) adapted for fq.

func TestFloat80FromString(t *testing.T) {
	golden := []struct {
		in   string
		want float64
	}{
		{in: "7FFF8000000000000000", want: math.Inf(1)},                              // inf
		{in: "FFFF8000000000000000", want: math.Inf(-1)},                             // -inf
		{in: "7FFFC000000000000000", want: math.Float64frombits(0x7FF8000000000000)}, // NaN
		{in: "FFFFC000000000000000", want: math.Float64frombits(0xFFF8000000000000)}, // -NaN
		{in: "4000ADF85458A2BB4800", want: math.E},
		{in: "C000ADF85458A2BB4800", want: -math.E},
		{in: "4000C90FDAA22168C000", want: math.Pi},
		{in: "C000C90FDAA22168C000", want: -math.Pi},
		{in: "3FFFB504F333F9DE6800", want: math.Sqrt2},
		{in: "BFFFB504F333F9DE6800", want: -math.Sqrt2},
		{in: "3FFFB8AA3B295C17F000", want: math.Log2E},
		{in: "BFFFB8AA3B295C17F000", want: -math.Log2E},
		{in: "3FFEB17217F7D1CF7800", want: math.Ln2},
		{in: "BFFEB17217F7D1CF7800", want: -math.Ln2},
		{in: "00000000000000000000", want: 0.0},
		{in: "80000000000000000000", want: math.Copysign(0.0, -1)}, // -0.0
		{in: "3FFF8000000000000000", want: 1},
		{in: "BFFF8000000000000000", want: -1},
		{in: "40008000000000000000", want: 2},
		{in: "C0008000000000000000", want: -2},
		{in: "4000C000000000000000", want: 3},
		{in: "C000C000000000000000", want: -3},
		{in: "3FFE8000000000000000", want: 0.5},
		{in: "BFFE8000000000000000", want: -0.5},
		{in: "3FFD8000000000000000", want: 0.25},
		{in: "BFFD8000000000000000", want: -0.25},
		{in: "3FFC8000000000000000", want: 0.125},
		{in: "BFFC8000000000000000", want: -0.125},
		{in: "3FFBFBE76C8B43958000", want: 0.123},
		{in: "BFFBFBE76C8B43958000", want: -0.123},
		{in: "3FFDAAAA3AD18D25F000", want: 0.33333},
		{in: "BFFDAAAA3AD18D25F000", want: -0.33333},
	}
	for i, g := range golden {
		got := float80FromHex(t, g.in).Float64()
		wbits, gbits := math.Float64bits(g.want), math.Float64bits(got)
		if wbits != gbits {
			t.Errorf("i=%d: mismatch; expected %v, got %v (bits: expected 0x%016X, got 0x%016X)", i, g.want, got, wbits, gbits)
		}
	}
}

func TestFloat80FromFloat64RoundTrip(t *testing.T) {
	golden := []float64{
		math.Inf(1),                   // inf
		math.Inf(-1),                  // -inf
		math.NaN(),                    // NaN
		math.Copysign(math.NaN(), -1), // -NaN
		math.E,
		-math.E,
		math.Pi,
		-math.Pi,
		math.Sqrt2,
		-math.Sqrt2,
		math.Log2E,
		-math.Log2E,
		math.Ln2,
		-math.Ln2,
		0.0,
		math.Copysign(0.0, -1), // -0.0
		1,
		-1,
		2,
		-2,
		3,
		-3,
		0.5,
		-0.5,
		0.25,
		-0.25,
		0.125,
		-0.125,
		0.123,
		-0.123,
		0.33333,
		-0.33333,
	}
	for i, want := range golden {
		got := NewFloat80FromFloat64(want).Float64()
		wbits, gbits := math.Float64bits(want), math.Float64bits(got)
		if wbits != gbits {
			t.Errorf("i=%d: mismatch; expected %v, got %v (bits: expected 0x%016X, got 0x%016X)", i, want, got, wbits, gbits)
		}
	}
}
