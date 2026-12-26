package interp_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/interp"
)

func TestBinaryToGoJQ(t *testing.T) {
	for _, tc := range []struct {
		start, end int
		want       string
	}{
		{0, 0, ""},
		{0, 8, "\xab"},
		{4, 12, "\xbc"},
		{4, 15, "\xbc\xc0"},
		{0, 3, "\xa0"},
	} {
		v, err := interp.NewBinaryFromBitReader(bitio.NewBitReader([]byte{0xab, 0xcd}, -1), 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		part, ok := v.JQValueSlice(tc.start, tc.end).(interp.Binary)
		if !ok {
			t.Fatal("expected a binary slice")
		}
		for range 2 {
			if got := part.JQValueToGoJQ(); got != tc.want {
				t.Fatalf("[%d:%d]: got %q, want %q", tc.start, tc.end, got, tc.want)
			}
		}
	}
}

func TestBinaryToGoJQSplitByte(t *testing.T) {
	r, err := bitio.NewMultiReader(bitio.NewBitReader([]byte{0xa0}, 3), bitio.NewBitReader([]byte{0x38}, 5))
	if err != nil {
		t.Fatal(err)
	}
	v, err := interp.NewBinaryFromBitReader(r, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.JQValueToGoJQ(); got != "\xa7" {
		t.Fatalf("got %q, want 0xa7", got)
	}
}

type failingBits struct{ bitio.ReaderAtSeeker }

func (failingBits) ReadBitsAt([]byte, int64, int64) (int64, error) { return 0, io.ErrUnexpectedEOF }

func TestBinaryToGoJQReadError(t *testing.T) {
	v, err := interp.NewBinaryFromBitReader(failingBits{bitio.NewBitReader([]byte{0}, -1)}, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := v.JQValueToGoJQ().(error)
	if !ok || !errors.Is(got, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, want unexpected EOF", got)
	}
}

func BenchmarkBinaryToGoJQ(b *testing.B) {
	for _, size := range []int{1, 64, 512, 4096} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			data := bytes.Repeat([]byte{0xab}, size)
			v, err := interp.NewBinaryFromBitReader(bitio.NewBitReader(data, -1), 8, 0)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(size))
			for b.Loop() {
				v.JQValueToGoJQ()
			}
		})
	}
}
