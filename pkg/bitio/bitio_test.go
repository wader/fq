package bitio_test

import (
	"errors"
	"io"
	"testing"

	"github.com/wader/fq/pkg/bitio"
)

func TestReadFullCountOnEOF(t *testing.T) {
	t.Run("zero bits available", func(t *testing.T) {
		r := bitio.NewBitReader([]byte{}, 0)
		buf := make([]byte, 2)
		n, err := bitio.ReadFull(r, buf, 16)
		if !errors.Is(err, io.EOF) || n != 0 {
			t.Fatalf("expected (0, io.EOF), got (%d, %v)", n, err)
		}
	})

	t.Run("partial bits available byte path", func(t *testing.T) {
		r := bitio.NewBitReader([]byte{0xab}, 8)
		buf := make([]byte, 3)
		n, err := bitio.ReadFull(r, buf, 24)
		if !errors.Is(err, io.EOF) || n != 8 {
			t.Fatalf("expected (8, io.EOF), got (%d, %v)", n, err)
		}
	})

	t.Run("partial bits available sub-byte path", func(t *testing.T) {
		r := bitio.NewBitReader([]byte{0xa0}, 4)
		buf := make([]byte, 1)
		n, err := bitio.ReadFull(r, buf, 6)
		if !errors.Is(err, io.EOF) || n != 4 {
			t.Fatalf("expected (4, io.EOF), got (%d, %v)", n, err)
		}
	})

	t.Run("ReadAtFull past EOF", func(t *testing.T) {
		r := bitio.NewBitReader([]byte{0xab}, 8)
		buf := make([]byte, 2)
		n, err := bitio.ReadAtFull(r, buf, 16, 16)
		if !errors.Is(err, io.EOF) || n != 0 {
			t.Fatalf("expected (0, io.EOF), got (%d, %v)", n, err)
		}
	})
}

func TestMultiReaderNegativeOffsetNonEmpty(t *testing.T) {
	for _, count := range []int{1, 10} {
		mr, _, err := createMultiReader(count, 4)
		if err != nil {
			t.Fatalf("createMultiReader(%d): %v", count, err)
		}
		buf := make([]byte, 1)
		n, err := mr.ReadBitsAt(buf, 8, -1)
		if !errors.Is(err, io.EOF) || n != 0 {
			t.Fatalf("count=%d: expected (0, io.EOF) for negative offset, got (%d, %v)", count, n, err)
		}
	}
}

func TestBufferBitsAfterRead(t *testing.T) {
	var b bitio.Buffer
	in, inBits := bitio.BytesFromBitString("1011001111001010")
	if _, err := b.WriteBits(in, inBits); err != nil {
		t.Fatalf("WriteBits: %v", err)
	}
	tmp := make([]byte, 1)
	if n, err := b.ReadBits(tmp, 4); err != nil || n != 4 {
		t.Fatalf("ReadBits: n=%d err=%v", n, err)
	}
	buf, nBits := b.Bits()
	if nBits != 12 {
		t.Fatalf("expected 12 unread bits, got %d", nBits)
	}
	if got := bitio.BitStringFromBytes(buf, nBits); got != "001111001010" {
		t.Fatalf("expected unread bits 001111001010, got %s", got)
	}
}

func TestSectionReaderCloneReadAtSeeker(t *testing.T) {
	sr := bitio.NewBitReader([]byte{0xab, 0xcd}, 16)
	if _, err := sr.SeekBits(8, io.SeekStart); err != nil {
		t.Fatalf("SeekBits: %v", err)
	}
	cloned, err := bitio.CloneReadAtSeeker(sr)
	if err != nil {
		t.Fatalf("CloneReadAtSeeker failed: %v", err)
	}
	buf := make([]byte, 1)
	n, err := cloned.ReadBitsAt(buf, 8, 0)
	if err != nil || n != 8 || buf[0] != 0xab {
		t.Fatalf("expected (8, nil, 0xab), got (%d, %v, 0x%x)", n, err, buf[0])
	}
}
