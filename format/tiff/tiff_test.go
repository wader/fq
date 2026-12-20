package tiff

import (
	"context"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
)

func appendIFDEntry(buf []byte, tag, typ uint16, count, valOff uint32) []byte {
	var e [12]byte
	binary.LittleEndian.PutUint16(e[0:2], tag)
	binary.LittleEndian.PutUint16(e[2:4], typ)
	binary.LittleEndian.PutUint32(e[4:8], count)
	binary.LittleEndian.PutUint32(e[8:12], valOff)
	return append(buf, e[:]...)
}

func buildTIFFHeader(firstIFD uint32) []byte {
	var hdr [8]byte
	hdr[0], hdr[1] = 'I', 'I'
	binary.LittleEndian.PutUint16(hdr[2:4], 42)
	binary.LittleEndian.PutUint32(hdr[4:8], firstIFD)
	return hdr[:]
}

func decodeTestTIFF(data []byte) error {
	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: tiffDecode}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(data, -1), group, decode.Options{
		IsRoot: true,
	})
	if err != nil {
		return err
	}
	if v != nil && v.Err != nil {
		return v.Err
	}
	return nil
}

func TestTIFFExifIFDCycle(t *testing.T) {
	// Header points to IFD at offset 8; IFD contains an ExifIFD entry pointing back to offset 8.
	buf := buildTIFFHeader(8)
	buf = binary.LittleEndian.AppendUint16(buf, 1) // 1 entry
	buf = appendIFDEntry(buf, ExifIFD, LONG, 1, 8)
	buf = binary.LittleEndian.AppendUint32(buf, 0) // next_ifd = 0

	err := decodeTestTIFF(buf)
	if err == nil {
		t.Fatal("expected IFD loop error, got nil")
	}
	if !strings.Contains(err.Error(), "ifd loop detected for 8") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTIFFGPSInfoMutualCycle(t *testing.T) {
	// IFD at offset 8 -> GPSInfo at offset 26 -> ExifIFD back to offset 8.
	buf := buildTIFFHeader(8)
	// IFD at offset 8 (2 + 12 + 4 = 18 bytes -> ends at offset 26)
	buf = binary.LittleEndian.AppendUint16(buf, 1)
	buf = appendIFDEntry(buf, GPSInfo, LONG, 1, 26)
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	// Sub-IFD at offset 26
	buf = binary.LittleEndian.AppendUint16(buf, 1)
	buf = appendIFDEntry(buf, ExifIFD, LONG, 1, 8)
	buf = binary.LittleEndian.AppendUint32(buf, 0)

	err := decodeTestTIFF(buf)
	if err == nil {
		t.Fatal("expected IFD loop error, got nil")
	}
	if !strings.Contains(err.Error(), "ifd loop detected for 8") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTIFFValidSubIFD(t *testing.T) {
	// Valid TIFF with IFD at offset 8 -> ExifIFD at offset 26 (empty sub-IFD).
	buf := buildTIFFHeader(8)
	buf = binary.LittleEndian.AppendUint16(buf, 1)
	buf = appendIFDEntry(buf, ExifIFD, LONG, 1, 26)
	buf = binary.LittleEndian.AppendUint32(buf, 0)
	// Empty Exif sub-IFD at offset 26
	buf = binary.LittleEndian.AppendUint16(buf, 0)
	buf = binary.LittleEndian.AppendUint32(buf, 0)

	if err := decodeTestTIFF(buf); err != nil {
		t.Fatalf("valid sub-IFD decode failed: %v", err)
	}
}
