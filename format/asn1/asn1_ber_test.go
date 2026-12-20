package asn1

import (
	"context"
	"math"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func decodeTestASN1(t *testing.T, data []byte) *decode.Compound {
	t.Helper()
	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: decodeASN1BER}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(data, -1), group, decode.Options{
		IsRoot: true,
	})
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	root, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound, got %T", v.V)
	}
	return root
}

func mustUint(t *testing.T, v *decode.Value) uint64 {
	t.Helper()
	u, ok := v.V.(*scalar.Uint)
	if !ok {
		t.Fatalf("expected *scalar.Uint, got %T", v.V)
	}
	return u.Actual
}

func TestASN1HighTagNumber(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want uint64
	}{
		{
			name: "tag_31",
			// Context-specific primitive tag 31 (0x9f 0x1f), length 1, value 0x00.
			data: []byte{0x9f, 0x1f, 0x01, 0x00},
			want: 31,
		},
		{
			name: "tag_200",
			// Application primitive tag 200 (0x5f 0x81 0x48), length 1, value 0x00.
			data: []byte{0x5f, 0x81, 0x48, 0x01, 0x00},
			want: 200,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := decodeTestASN1(t, tc.data)
			tagVal, ok := root.ByName["tag"].V.(*scalar.Uint)
			if !ok {
				t.Fatalf("expected *scalar.Uint tag, got %T", root.ByName["tag"].V)
			}
			if tagVal.Actual != tc.want {
				t.Fatalf("tag = %d, want %d", tagVal.Actual, tc.want)
			}
		})
	}
}

func TestASN1ObjectIdentifierLargeFirstSubidentifier(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want []uint64
	}{
		{
			name: "oid_2_40",
			// 2*40 + 40 = 120 (0x78)
			data: []byte{0x06, 0x01, 0x78},
			want: []uint64{2, 40},
		},
		{
			name: "oid_2_999_3",
			// 2*40 + 999 = 1079 = (0x08 << 7) | 0x37 -> 0x88 0x37, followed by 0x03
			data: []byte{0x06, 0x03, 0x88, 0x37, 0x03},
			want: []uint64{2, 999, 3},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := decodeTestASN1(t, tc.data)
			val, ok := root.ByName["value"].V.(*decode.Compound)
			if !ok {
				t.Fatalf("expected *decode.Compound value, got %T", root.ByName["value"].V)
			}
			if len(val.Children) != len(tc.want) {
				got := make([]uint64, len(val.Children))
				for i, c := range val.Children {
					got[i] = mustUint(t, c)
				}
				t.Fatalf("oid = %v, want %v", got, tc.want)
			}
			for i, w := range tc.want {
				got := mustUint(t, val.Children[i])
				if got != w {
					t.Fatalf("oid[%d] = %d, want %d", i, got, w)
				}
			}
		})
	}
}

func TestASN1RealMinusZero(t *testing.T) {
	// Universal REAL (0x09), length 1, special value MINUS-ZERO (0x43 = 0b0100_0011).
	root := decodeTestASN1(t, []byte{0x09, 0x01, 0x43})
	val, ok := root.ByName["value"].V.(*scalar.Flt)
	if !ok {
		t.Fatalf("expected *scalar.Flt value, got %T", root.ByName["value"].V)
	}
	if val.Actual != 0 || !math.Signbit(val.Actual) {
		t.Fatalf("value = %v (signbit=%v), want -0.0", val.Actual, math.Signbit(val.Actual))
	}
}
