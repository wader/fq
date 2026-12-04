package mathx

import (
	"math"
	"testing"
)

func TestFloat80Float64(t *testing.T) {
	testCases := []struct {
		b      []byte
		expect float64
	}{
		{[]byte{0x40, 0x0e, 0xac, 0x44, 0, 0, 0, 0, 0, 0}, 44100},
		{[]byte{0x3f, 0xff, 0x80, 0, 0, 0, 0, 0, 0, 0}, 1},
		{[]byte{0xbf, 0xff, 0x80, 0, 0, 0, 0, 0, 0, 0}, -1},
		{[]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 0},
		// too large for float64
		{[]byte{0x7f, 0xfe, 0x80, 0, 0, 0, 0, 0, 0, 0}, math.Inf(1)},
		{[]byte{0xff, 0xfe, 0x80, 0, 0, 0, 0, 0, 0, 0}, math.Inf(-1)},
		{[]byte{0x44, 0x00, 0x80, 0, 0, 0, 0, 0, 0, 0}, math.Inf(1)},
		// too small for normal float64
		{[]byte{0x00, 0x01, 0x80, 0, 0, 0, 0, 0, 0, 0}, 0},
		{[]byte{0x3b, 0xcd, 0x80, 0, 0, 0, 0, 0, 0, 0}, 0x1p-1074},
		// inf and nan
		{[]byte{0x7f, 0xff, 0x80, 0, 0, 0, 0, 0, 0, 0}, math.Inf(1)},
		{[]byte{0xff, 0xff, 0x80, 0, 0, 0, 0, 0, 0, 0}, math.Inf(-1)},
		{[]byte{0x7f, 0xff, 0xc0, 0, 0, 0, 0, 0, 0, 0}, math.NaN()},
		{[]byte{0x7f, 0xff, 0x80, 0, 0, 0, 0, 0, 0, 1}, math.NaN()},
	}
	for _, tc := range testCases {
		actual := NewFloat80FromBytes(tc.b).Float64()
		if math.IsNaN(tc.expect) {
			if !math.IsNaN(actual) {
				t.Errorf("%x: expected NaN, got %v", tc.b, actual)
			}
			continue
		}
		if actual != tc.expect {
			t.Errorf("%x: expected %v, got %v", tc.b, tc.expect, actual)
		}
	}
}
