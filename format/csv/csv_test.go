package csv

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
)

func BenchmarkDecodeCSV(b *testing.B) {
	for _, cols := range []int{3, 32} {
		b.Run(fmt.Sprintf("%dcols", cols), func(b *testing.B) {
			row := append(bytes.Repeat([]byte("field,"), cols-1), "last\n"...)
			data := bytes.Repeat(row, 1000)
			group := decode.FormatFn(decodeCSV)
			opts := decode.Options{IsRoot: true, InArg: format.CSV_In{Comma: ",", Comment: "#"}}
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := decode.Decode(b.Context(), bitio.NewBitReader(data, -1), group, opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
