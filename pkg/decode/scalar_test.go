package decode

import (
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/scalar"
)

func TestBitBufIsZeroOverBufferSize(t *testing.T) {
	t.Run("non-zero byte after 32KB", func(t *testing.T) {
		buf := make([]byte, 32*1024+16)
		buf[32*1024] = 0x01
		s := scalar.BitBuf{Actual: bitio.NewBitReader(buf, -1)}

		got, err := bitBufIsZero(s, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Description != "all not zero" {
			t.Fatalf("expected description %q, got %q", "all not zero", got.Description)
		}

		got, err = bitBufIsZero(s, true)
		if err == nil {
			t.Fatalf("expected validation error, got nil (description=%q)", got.Description)
		}
	})

	t.Run("non-zero trailing partial byte after 32KB", func(t *testing.T) {
		buf := make([]byte, 32*1024+1)
		buf[32*1024] = 0x80
		s := scalar.BitBuf{Actual: bitio.NewBitReader(buf, 32*1024*8+4)}

		got, err := bitBufIsZero(s, true)
		if err == nil {
			t.Fatalf("expected validation error, got nil (description=%q)", got.Description)
		}
	})

	t.Run("all zero over 32KB", func(t *testing.T) {
		buf := make([]byte, 32*1024+16)
		s := scalar.BitBuf{Actual: bitio.NewBitReader(buf, -1)}

		got, err := bitBufIsZero(s, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Description != "all zero" {
			t.Fatalf("expected description %q, got %q", "all zero", got.Description)
		}
	})
}
