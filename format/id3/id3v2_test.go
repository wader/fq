package id3

import (
	"bytes"
	"context"
	"io"
	"testing"
	"testing/iotest"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func TestUnsyncReaderAcrossReadBoundaries(t *testing.T) {
	input := []byte{0x01, 0xff, 0x00, 0xab, 0xff, 0x00, 0x00, 0xff, 0xff, 0x00, 0x42}
	want := []byte{0x01, 0xff, 0xab, 0xff, 0x00, 0xff, 0xff, 0x42}

	t.Run("one byte reads", func(t *testing.T) {
		r := &unsyncReader{Reader: iotest.OneByteReader(bytes.NewReader(input))}
		got, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("ReadAll failed: %v", err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("got %x, want %x", got, want)
		}
	})

	t.Run("split exactly between 0xff and 0x00", func(t *testing.T) {
		r := &unsyncReader{Reader: io.MultiReader(
			bytes.NewReader([]byte{0x12, 0xff}),
			bytes.NewReader([]byte{0x00, 0x34}),
		)}
		got, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("ReadAll failed: %v", err)
		}
		wantSplit := []byte{0x12, 0xff, 0x34}
		if !bytes.Equal(got, wantSplit) {
			t.Fatalf("got %x, want %x", got, wantSplit)
		}
	})
}

func TestID3v2UnsyncFrameAcross32KBBoundary(t *testing.T) {
	// Construct an ID3v2.4 tag with a single PRIV frame whose unsynchronized
	// payload places 0xff at byte 32767 and 0x00 at byte 32768 (the 32KB io.Copy
	// buffer boundary used by NewBitBufFromReader).
	const boundary = 32 * 1024
	owner := []byte("test\x00")
	padLen := boundary - len(owner) - 1
	frameData := make([]byte, 0, boundary+2)
	frameData = append(frameData, owner...)
	frameData = append(frameData, bytes.Repeat([]byte{'A'}, padLen)...)
	frameData = append(frameData, 0xff, 0x00, 0xab)

	encodeSyncsafe := func(n int) [4]byte {
		return [4]byte{
			byte((n >> 21) & 0x7f),
			byte((n >> 14) & 0x7f),
			byte((n >> 7) & 0x7f),
			byte(n & 0x7f),
		}
	}

	frameSize := encodeSyncsafe(len(frameData))
	tagBodyLen := 10 + len(frameData)
	tagSize := encodeSyncsafe(tagBodyLen)

	var tag bytes.Buffer
	tag.WriteString("ID3")
	tag.Write([]byte{0x04, 0x00, 0x00}) // v2.4.0, no tag-level flags
	tag.Write(tagSize[:])
	tag.WriteString("PRIV")
	tag.Write(frameSize[:])
	tag.Write([]byte{0x00, 0x02}) // frame format flag: unsynchronization (bit 1)
	tag.Write(frameData)

	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: id3v2Decode}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(tag.Bytes(), -1), group, decode.Options{
		IsRoot: true,
	})
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	root, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound root, got %T", v.V)
	}
	frames, ok := root.ByName["frames"].V.(*decode.Compound)
	if !ok || len(frames.Children) != 1 {
		t.Fatalf("expected 1 frame, got %#v", root.ByName["frames"])
	}
	frame, ok := frames.Children[0].V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound frame, got %T", frames.Children[0].V)
	}
	unsync, ok := frame.ByName["unsync"].V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound unsync, got %T", frame.ByName["unsync"])
	}
	dataVal, ok := unsync.ByName["data"].V.(*scalar.BitBuf)
	if !ok {
		t.Fatalf("expected *scalar.BitBuf data, got %T", unsync.ByName["data"].V)
	}
	gotData, err := io.ReadAll(bitio.NewIOReader(dataVal.Actual))
	if err != nil {
		t.Fatalf("read unsync data: %v", err)
	}
	// Expect the 0x00 after 0xff at the 32KB boundary to be stripped.
	wantLen := padLen + 2
	if len(gotData) != wantLen {
		t.Fatalf("unsync data len = %d, want %d (tail=%x)", len(gotData), wantLen, gotData[len(gotData)-3:])
	}
	if gotData[len(gotData)-2] != 0xff || gotData[len(gotData)-1] != 0xab {
		t.Fatalf("unsync data tail = %x, want ffab", gotData[len(gotData)-2:])
	}
}
