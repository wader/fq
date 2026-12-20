package inet

import (
	"context"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func buildIPv6Packet(nextHeader byte, payload []byte) []byte {
	var hdr [40]byte
	hdr[0] = 0x60 // version 6
	hdr[4] = byte(len(payload) >> 8)
	hdr[5] = byte(len(payload))
	hdr[6] = nextHeader
	hdr[7] = 64 // hop limit
	hdr[23] = 1 // ::1
	hdr[39] = 2 // ::2
	return append(hdr[:], payload...)
}

func mustCompound(t *testing.T, v *decode.Value) *decode.Compound {
	t.Helper()
	c, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound, got %T", v.V)
	}
	return c
}

func decodeTestIPv6(t *testing.T, pkt []byte) *decode.Compound {
	t.Helper()
	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: decodeIPv6}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(pkt, -1), group, decode.Options{
		IsRoot: true,
	})
	if err != nil {
		t.Fatalf("decodeIPv6 failed: %v", err)
	}
	root, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound, got %T", v.V)
	}
	return root
}

func TestIPv6ExtensionHeaderLengthIn8OctetUnits(t *testing.T) {
	// Hop-by-Hop extension header with Hdr Ext Len = 1 -> (1 + 1) * 8 = 16 bytes total:
	//   next_header = 59 (No Next Header), length = 1, followed by 14 bytes of PadN (0x01, 0x0c, 12 zeros).
	// Followed by a 4-byte payload {0xde, 0xad, 0xbe, 0xef}.
	ext := []byte{
		59, 1,
		0x01, 0x0c, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	}
	appPayload := []byte{0xde, 0xad, 0xbe, 0xef}
	pkt := buildIPv6Packet(nextHeaderHopByHop, append(ext, appPayload...))

	root := decodeTestIPv6(t, pkt)

	exts := mustCompound(t, root.ByName["extensions"])
	if len(exts.Children) != 1 {
		t.Fatalf("expected 1 extension, got %d", len(exts.Children))
	}
	// Extension header must span 16 bytes (128 bits), not 9 bytes.
	if got := exts.Children[0].Range.Len; got != 16*8 {
		t.Fatalf("extension bit length = %d, want %d", got, 16*8)
	}

	payloadField := root.ByName["payload"]
	if got := payloadField.Range.Len; got != int64(len(appPayload))*8 {
		t.Fatalf("payload bit length = %d, want %d", got, len(appPayload)*8)
	}
	bb, ok := payloadField.V.(*scalar.BitBuf)
	if !ok {
		t.Fatalf("expected *scalar.BitBuf payload, got %T", payloadField.V)
	}
	gotPayload := make([]byte, len(appPayload))
	if _, err := bb.Actual.ReadBitsAt(gotPayload, int64(len(appPayload))*8, 0); err != nil {
		t.Fatalf("read payload: %v", err)
	}
	for i, b := range appPayload {
		if gotPayload[i] != b {
			t.Fatalf("payload = %x, want %x", gotPayload, appPayload)
		}
	}
}

func TestIPv6HopByHopPad1Option(t *testing.T) {
	// 8-byte Hop-by-Hop header (Hdr Ext Len = 0 -> 6 option bytes):
	//   Pad1 (0x00) + Router Alert (0x05, len=2, 0x00 0x00) + Pad1 (0x00)
	// Total option bytes = 1 + 4 + 1 = 6.
	ext := []byte{
		59, 0,
		0x00,                   // Pad1 (1 byte, no length/data)
		0x05, 0x02, 0x00, 0x00, // Router Alert (4 bytes)
		0x00, // trailing Pad1 (1 byte)
	}
	pkt := buildIPv6Packet(nextHeaderHopByHop, ext)

	root := decodeTestIPv6(t, pkt)

	exts := mustCompound(t, root.ByName["extensions"])
	ext0 := mustCompound(t, exts.Children[0])
	opts := mustCompound(t, ext0.ByName["options"])
	if len(opts.Children) != 3 {
		t.Fatalf("expected 3 hop-by-hop options (Pad1, Router Alert, Pad1), got %d", len(opts.Children))
	}
	wantTypes := []uint64{0x00, 0x05, 0x00}
	for i, wt := range wantTypes {
		opt := mustCompound(t, opts.Children[i])
		typ, ok := opt.ByName["type"].V.(*scalar.Uint)
		if !ok {
			t.Fatalf("option[%d].type: expected *scalar.Uint, got %T", i, opt.ByName["type"].V)
		}
		if typ.Actual != wt {
			t.Fatalf("option[%d].type = 0x%02x, want 0x%02x", i, typ.Actual, wt)
		}
	}
}

func TestIPv6AuthenticationHeaderLengthIn4OctetUnits(t *testing.T) {
	// RFC 4302 2.2: Authentication Header payload length is in 32-bit words minus 2.
	// length = 2 -> (2 + 2) * 4 = 16 bytes total (14 bytes after next_header + length).
	var ext [16]byte
	ext[0] = 59 // No Next Header
	ext[1] = 2  // (2 + 2) * 4 = 16 bytes
	appPayload := []byte{0x11, 0x22}
	pkt := buildIPv6Packet(nextHeaderAuthentication, append(ext[:], appPayload...))

	root := decodeTestIPv6(t, pkt)
	exts := mustCompound(t, root.ByName["extensions"])
	if got := exts.Children[0].Range.Len; got != 16*8 {
		t.Fatalf("AH extension bit length = %d, want %d", got, 16*8)
	}
	if got := root.ByName["payload"].Range.Len; got != int64(len(appPayload))*8 {
		t.Fatalf("payload bit length = %d, want %d", got, len(appPayload)*8)
	}
}
