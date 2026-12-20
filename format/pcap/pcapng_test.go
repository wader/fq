package pcap

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
)

func buildPcapngBlock(bo binary.ByteOrder, blockType uint32, body []byte) []byte {
	totalLen := uint32(12 + len(body))
	buf := make([]byte, totalLen)
	bo.PutUint32(buf[0:4], blockType)
	bo.PutUint32(buf[4:8], totalLen)
	copy(buf[8:8+len(body)], body)
	bo.PutUint32(buf[8+len(body):totalLen], totalLen)
	return buf
}

func buildPcapngSHB(bo binary.ByteOrder, sectionLen int64) []byte {
	body := make([]byte, 16)
	bo.PutUint32(body[0:4], ngBigEndian) // 0x1a2b3c4d written in section's byte order
	bo.PutUint16(body[4:6], 1)           // major
	bo.PutUint16(body[6:8], 0)           // minor
	bo.PutUint64(body[8:16], uint64(sectionLen))
	return buildPcapngBlock(bo, blockTypeSectionHeader, body)
}

func buildPcapngIDB(bo binary.ByteOrder, linkType uint16) []byte {
	body := make([]byte, 8)
	bo.PutUint16(body[0:2], linkType)
	bo.PutUint16(body[2:4], 0)
	bo.PutUint32(body[4:8], 65535)
	return buildPcapngBlock(bo, blockTypeInterfaceDescription, body)
}

func decodeTestPcapng(t *testing.T, data []byte) *decode.Compound {
	t.Helper()
	group := &decode.Group{
		Formats: []*decode.Format{{
			DecodeFn:  decodePcapng,
			RootArray: true,
		}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(data, -1), group, decode.Options{
		IsRoot: true,
	})
	if err != nil {
		t.Fatalf("decodePcapng failed: %v", err)
	}
	root, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound, got %T", v.V)
	}
	return root
}

func mustCompound(t *testing.T, v *decode.Value) *decode.Compound {
	t.Helper()
	c, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound, got %T", v.V)
	}
	return c
}

func TestPcapngExplicitSectionLengthExcludesSHB(t *testing.T) {
	// PCAPNG 4.1: section_length excludes the Section Header Block itself.
	// 28-byte SHB with section_length = 20, followed by a 20-byte IDB.
	idb := buildPcapngIDB(binary.LittleEndian, 1)
	shb := buildPcapngSHB(binary.LittleEndian, int64(len(idb)))
	var data []byte
	data = append(data, shb...)
	data = append(data, idb...)

	root := decodeTestPcapng(t, data)
	if len(root.Children) != 1 {
		t.Fatalf("sections = %d, want 1", len(root.Children))
	}
	sec0 := mustCompound(t, root.Children[0])
	blocks := mustCompound(t, sec0.ByName["blocks"])
	if len(blocks.Children) != 2 {
		t.Fatalf("section[0].blocks = %d, want 2 (SHB + IDB)", len(blocks.Children))
	}
}

func TestPcapngMultiSectionUnspecifiedLength(t *testing.T) {
	// Two concatenated sections with section_length = -1 (unspecified),
	// Section 1 in little-endian and Section 2 in big-endian.
	var data []byte
	data = append(data, buildPcapngSHB(binary.LittleEndian, -1)...)
	data = append(data, buildPcapngIDB(binary.LittleEndian, 1)...)
	data = append(data, buildPcapngSHB(binary.BigEndian, -1)...)
	data = append(data, buildPcapngIDB(binary.BigEndian, 101)...)

	root := decodeTestPcapng(t, data)
	if len(root.Children) != 2 {
		t.Fatalf("sections = %d, want 2", len(root.Children))
	}
	for i := range 2 {
		sec := mustCompound(t, root.Children[i])
		blocks := mustCompound(t, sec.ByName["blocks"])
		if len(blocks.Children) != 2 {
			t.Fatalf("section[%d].blocks = %d, want 2", i, len(blocks.Children))
		}
	}
}

func TestPcapngEmptyBodyBlock(t *testing.T) {
	// Valid 12-byte block (minimum PCAPNG block size: 4-byte type + 4-byte len + 0 body + 4-byte footer len).
	var data []byte
	data = append(data, buildPcapngSHB(binary.LittleEndian, -1)...)
	data = append(data, buildPcapngBlock(binary.LittleEndian, 0x00000bad, nil)...)

	root := decodeTestPcapng(t, data)
	if len(root.Children) != 1 {
		t.Fatalf("sections = %d, want 1", len(root.Children))
	}
	sec0 := mustCompound(t, root.Children[0])
	blocks := mustCompound(t, sec0.ByName["blocks"])
	if len(blocks.Children) != 2 {
		t.Fatalf("section[0].blocks = %d, want 2", len(blocks.Children))
	}
}
