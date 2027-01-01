package decode_test

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
)

// peekFindRef is a one value at a time version of TryPeekFind
func peekFindRef(b []byte, bLen int64, start int64, nBits int, seekBits int64, maxLen int64, endian decode.Endian, fn func(v uint64) bool) (int64, uint64, bool) {
	for count := int64(0); maxLen <= 0 || count < maxLen; count += seekBits {
		if start+count+int64(nBits) > bLen {
			return -1, 0, false
		}
		v := bitio.Read64(b, start+count, int64(nBits))
		if endian == decode.LittleEndian {
			v = bitio.ReverseBytes64(nBits, v)
		}
		if fn(v) {
			return count, v, true
		}
	}
	return -1, 0, true
}

func TestTryPeekFind(t *testing.T) {
	rng := rand.New(rand.NewSource(1)) //nolint:gosec
	b := make([]byte, 20000)
	for i := range b {
		b[i] = byte(rng.Intn(4))
	}
	bLen := int64(len(b))*8 - 3

	for _, nBits := range []int{3, 8, 13, 16, 24, 32, 63} {
		for _, seekBits := range []int64{1, 8, 13, 24} {
			for _, start := range []int64{0, 3, 8, 100, bLen - 200, bLen} {
				for _, maxLen := range []int64{-1, 50, 5000} {
					for _, endian := range []decode.Endian{decode.BigEndian, decode.LittleEndian} {
						for _, at := range []int64{-1, 0, 29, 300, 5000, bLen - start - int64(nBits)} {
							// all ones is not in b, so the search reaches the end
							target := uint64(1)<<nBits - 1
							if at >= 0 {
								// find the value at offset at, or the first one before it
								at -= at % seekBits
								if start+at+int64(nBits) > bLen {
									continue
								}
								target = bitio.Read64(b, start+at, int64(nBits))
								if endian == decode.LittleEndian {
									target = bitio.ReverseBytes64(nBits, target)
								}
							}
							fn := func(v uint64) bool { return v == target }

							name := fmt.Sprintf("%d_%d_%d_%d_%v_%d", nBits, seekBits, start, maxLen, endian, at)
							wantCount, wantV, wantOK := peekFindRef(b, bLen, start, nBits, seekBits, maxLen, endian, fn)

							_, _, err := decode.Decode(
								context.Background(),
								bitio.NewBitReader(b, bLen),
								decode.FormatFn(func(d *decode.D) any {
									d.Endian = endian
									d.SeekAbs(start)
									count, v, err := d.TryPeekFind(nBits, seekBits, maxLen, fn)
									if (err == nil) != wantOK || count != wantCount || v != wantV {
										t.Errorf("%s: got %d %x %v, want %d %x ok=%v", name, count, v, err, wantCount, wantV, wantOK)
									}
									if d.Pos() != start {
										t.Errorf("%s: got pos %d, want %d", name, d.Pos(), start)
									}
									return nil
								}),
								decode.Options{IsRoot: true},
							)
							if err != nil {
								t.Fatalf("%s: %s", name, err)
							}
						}
					}
				}
			}
		}
	}
}
