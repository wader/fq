package png

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
)

func appendPNGChunk(buf *bytes.Buffer, typ string, data []byte) {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(data)))
	buf.Write(lenBuf[:])
	buf.WriteString(typ)
	buf.Write(data)

	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte(typ))
	_, _ = crc.Write(data)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc.Sum32())
	buf.Write(crcBuf[:])
}

func buildAPNGWithFdAT(frameData []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("\x89PNG\r\n\x1a\n")

	fdat := make([]byte, 4+len(frameData))
	binary.BigEndian.PutUint32(fdat[:4], 1)
	copy(fdat[4:], frameData)
	appendPNGChunk(&buf, "fdAT", fdat)
	appendPNGChunk(&buf, "IEND", nil)

	return buf.Bytes()
}

func TestPNGFdATDataLength(t *testing.T) {
	testCases := []struct {
		name      string
		frameData []byte
	}{
		{name: "empty frame data", frameData: []byte{}},
		{name: "short frame data under 4 bytes", frameData: []byte{0xde, 0xad}},
		{name: "frame data over 4 bytes", frameData: []byte{1, 2, 3, 4, 5, 6}},
	}

	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: pngDecode}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			raw := buildAPNGWithFdAT(tc.frameData)
			v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(raw, -1), group, decode.Options{
				FillGaps: true,
				IsRoot:   true,
			})
			if err != nil {
				t.Fatalf("decode failed: %v", err)
			}

			root, ok := v.V.(*decode.Compound)
			if !ok {
				t.Fatalf("expected *decode.Compound root, got %T", v.V)
			}
			for _, child := range root.Children {
				if child.Flags.IsGap() {
					t.Fatalf("unexpected gap field %s covering %s", child.Name, child.Range)
				}
			}

			chunksVal := root.ByName["chunks"]
			chunks, ok := chunksVal.V.(*decode.Compound)
			if !ok {
				t.Fatalf("expected *decode.Compound chunks, got %T", chunksVal.V)
			}
			fdatChunk, ok := chunks.Children[0].V.(*decode.Compound)
			if !ok {
				t.Fatalf("expected *decode.Compound fdAT chunk, got %T", chunks.Children[0].V)
			}
			dataField := fdatChunk.ByName["data"]
			if dataField == nil {
				t.Fatal("missing data field in fdAT chunk")
			}
			wantBits := int64(len(tc.frameData)) * 8
			if dataField.Range.Len != wantBits {
				t.Fatalf("fdAT data length = %d bits, want %d bits", dataField.Range.Len, wantBits)
			}
		})
	}
}
