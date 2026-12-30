package decode_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func decodeBitFields(t *testing.T, b []byte, endian decode.Endian, nBits int, fields []decode.BitField) (uint64, []*decode.Value) {
	t.Helper()
	var value uint64
	v, _, err := decode.Decode(
		context.Background(),
		bitio.NewBitReader(b, -1),
		decode.FormatFn(func(d *decode.D) any {
			d.Endian = endian
			value = d.FieldBitFields(nBits, fields)
			return nil
		}),
		decode.Options{IsRoot: true},
	)
	if err != nil {
		t.Fatal(err)
	}
	c, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected a compound, got %T", v.V)
	}
	return value, c.Children
}

func toScalar(t *testing.T, v *decode.Value) scalar.Scalarable {
	t.Helper()
	s, ok := v.V.(scalar.Scalarable)
	if !ok {
		t.Fatalf("%s: expected a scalar, got %T", v.Name, v.V)
	}
	return s
}

func TestFieldBitFields(t *testing.T) {
	fields := []decode.BitField{
		{Name: "a"},
		{Name: "b", Bits: 2, Mapper: scalar.UintMapSymStr{2: "two"}},
		{Bits: 3},
		{Name: "c", Bits: 4},
		{Name: "d"},
	}
	for _, tC := range []struct {
		name     string
		endian   decode.Endian
		b        []byte
		expected string
	}{
		// 0b000001_0110_000_10_1
		{"big", decode.BigEndian, []byte{0b0000_0101, 0b1000_0101}, "unused0:5=0 d:1=true c:4=6 unused1:3=0 b:2=2(two) a:1=true"},
		{"little", decode.LittleEndian, []byte{0b1000_0101, 0b0000_0101}, "c_part0:2=2 unused0:3=0 b:2=2(two) a:1=true unused1:5=0 d:1=true c_part1:2=1 c:0=6"},
	} {
		t.Run(tC.name, func(t *testing.T) {
			value, children := decodeBitFields(t, tC.b, tC.endian, 16, fields)
			if value != 0b0000_0101_1000_0101 {
				t.Errorf("value %#b", value)
			}
			var actual []string
			for _, c := range children {
				s := toScalar(t, c)
				sym := ""
				if s.ScalarSym() != nil {
					sym = fmt.Sprintf("(%v)", s.ScalarSym())
				}
				actual = append(actual, fmt.Sprintf("%s:%d=%v%s", c.Name, c.Range.Len, s.ScalarActual(), sym))
			}
			if actual := strings.Join(actual, " "); actual != tC.expected {
				t.Errorf("expected %s\n     got %s", tC.expected, actual)
			}
		})
	}
}

// Each field has the bits a shift and mask of the whole integer gives, and all bits are read once
func TestFieldBitFieldsRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1)) //nolint:gosec
	for range 20000 {
		nBits := 8 << r.Intn(4)
		expected := r.Uint64() >> (64 - nBits)
		b := make([]byte, 8)
		var endian decode.Endian = decode.BigEndian
		if r.Intn(2) == 0 {
			endian = decode.LittleEndian
			binary.LittleEndian.PutUint64(b, expected)
			b = b[:nBits/8]
		} else {
			binary.BigEndian.PutUint64(b, expected)
			b = b[8-nBits/8:]
		}

		var fields []decode.BitField
		values := map[string]any{}
		for low := 0; low < nBits; {
			f := decode.BitField{Bits: 1 + r.Intn(min(20, nBits-low))}
			v := expected >> low & (1<<f.Bits - 1)
			if r.Intn(4) > 0 {
				f.Name = fmt.Sprintf("f%d", len(fields))
				values[f.Name] = v
				if f.Bits == 1 {
					values[f.Name] = v == 1
				}
			}
			fields = append(fields, f)
			low += f.Bits
		}

		value, children := decodeBitFields(t, b, endian, nBits, fields)
		if value != expected {
			t.Fatalf("%v %v: expected %#x got %#x", endian, fields, expected, value)
		}
		var pos int64
		for _, c := range children {
			if c.Range.Start != pos {
				t.Fatalf("%v %v: %s at %d, expected %d", endian, fields, c.Name, c.Range.Start, pos)
			}
			if !strings.HasPrefix(c.Name, "f") || strings.Contains(c.Name, "_part") {
				// unused bits and the parts of a split field are the bits at their position
				var bits uint64
				for i := pos; i < pos+c.Range.Len; i++ {
					bits = bits<<1 | uint64(b[i/8]>>(7-i%8)&1)
				}
				if actual := toScalar(t, c).ScalarActual(); actual != bits {
					t.Fatalf("%v %v: %s expected %v got %v", endian, fields, c.Name, bits, actual)
				}
				pos += c.Range.Len
				continue
			}
			pos += c.Range.Len
			if actual := toScalar(t, c).ScalarActual(); !reflect.DeepEqual(actual, values[c.Name]) {
				t.Fatalf("%v %v: %s expected %v got %v", endian, fields, c.Name, values[c.Name], actual)
			}
			delete(values, c.Name)
		}
		if pos != int64(nBits) || len(values) != 0 {
			t.Fatalf("%v %v: read %d bits, missing %v", endian, fields, pos, values)
		}
	}
}
