package decoders

import (
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

const intMask = 0b0111_1111
const intFlag = 0b1000_0000

// VarZigZag reads a variable length zigzag long from the current position in decoder
func VarZigZag(d *decode.D) int64 {
	var value uint64
	var shift uint
	for d.NotEnd() {
		b := byte(d.U8())
		// After nine seven-bit groups only the top bit of the long remains.
		if shift == 63 && b > 1 {
			d.Fatalf("long exceeds 64 bits")
		}
		value |= uint64(b&intMask) << shift
		if b&intFlag == 0 {
			return int64(value>>1) ^ -int64(value&1)
		}
		shift += 7
	}
	d.Fatalf("unexpected end of data")
	return 0
}

func decodeLongFn(sms ...scalar.SintMapper) (DecodeFn, error) {
	// Int and long values are written using variable-length zig-zag coding.
	return func(name string, d *decode.D) any {
		return d.FieldSintFn(name, VarZigZag, sms...)
	}, nil
}
