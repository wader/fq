package bplist

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func buildBplist(objects [][]byte, topObject uint64) []byte {
	var buf []byte
	buf = append(buf, "bplist00"...)
	offsets := make([]byte, len(objects))
	for i, obj := range objects {
		offsets[i] = byte(len(buf))
		buf = append(buf, obj...)
	}
	offsetTableStart := uint64(len(buf))
	buf = append(buf, offsets...)

	var trailer [32]byte
	trailer[6] = 1 // offset_table_offset_size
	trailer[7] = 1 // object_reference_size
	binary.BigEndian.PutUint64(trailer[8:16], uint64(len(objects)))
	binary.BigEndian.PutUint64(trailer[16:24], topObject)
	binary.BigEndian.PutUint64(trailer[24:32], offsetTableStart)
	buf = append(buf, trailer[:]...)
	return buf
}

func decodeTestBplist(data []byte) (*decode.Value, error) {
	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: bplistDecode}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(data, -1), group, decode.Options{
		IsRoot: true,
	})
	return v, err
}

func mustCompound(t *testing.T, v *decode.Value) *decode.Compound {
	t.Helper()
	c, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound, got %T", v.V)
	}
	return c
}

func TestBplistOffsetTableBoundsCheck(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{
			name: "zero_objects",
			data: buildBplist(nil, 0),
		},
		{
			name: "array_ref_equal_to_object_count",
			// Single object at index 0 is a 1-element array referencing index 1 (== len(offset_table)).
			data: buildBplist([][]byte{{0xa1, 0x01}}, 0),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("bplistDecode panicked on out-of-bounds object index: %v", r)
				}
			}()
			v, err := decodeTestBplist(tc.data)
			if err == nil && (v == nil || v.Err == nil) {
				t.Fatalf("expected decode error for %s, got nil", tc.name)
			}
		})
	}
}

func TestBplistTopObjectOffset(t *testing.T) {
	// Object 0 is "other", object 1 is "root", and trailer specifies topObject = 1.
	data := buildBplist([][]byte{
		append([]byte{0x55}, "other"...),
		append([]byte{0x54}, "root"...),
	}, 1)

	v, err := decodeTestBplist(data)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	root := mustCompound(t, v)
	objects := mustCompound(t, root.ByName["objects"])
	val, ok := objects.ByName["value"].V.(*scalar.Str)
	if !ok {
		t.Fatalf("expected *scalar.Str for objects.value, got %T", objects.ByName["value"].V)
	}
	if val.Actual != "root" {
		t.Fatalf("objects.value = %q, want %q", val.Actual, "root")
	}
}

func TestBplistUIDByteLength(t *testing.T) {
	// Array of two UIDs:
	//   0x82 -> 3-byte unsigned UID (0x010203 = 66051)
	//   0x83 -> 4-byte unsigned UID (0x80000001 = 2147483649)
	data := buildBplist([][]byte{
		{0xa2, 0x01, 0x02},
		{0x82, 0x01, 0x02, 0x03},
		{0x83, 0x80, 0x00, 0x00, 0x01},
	}, 0)

	v, err := decodeTestBplist(data)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	root := mustCompound(t, v)
	objects := mustCompound(t, root.ByName["objects"])
	entries := mustCompound(t, objects.ByName["entries"])
	if len(entries.Children) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries.Children))
	}

	want := []struct {
		size  uint64
		value uint64
	}{
		{size: 3, value: 0x010203},
		{size: 4, value: 0x80000001},
	}
	for i, w := range want {
		entry := mustCompound(t, entries.Children[i])
		sizeVal, ok := entry.ByName["size"].V.(*scalar.Uint)
		if !ok || sizeVal.Actual != w.size {
			t.Fatalf("entry[%d].size = %#v, want %d", i, entry.ByName["size"], w.size)
		}
		val, ok := entry.ByName["value"].V.(*scalar.Uint)
		if !ok || val.Actual != w.value {
			t.Fatalf("entry[%d].value = %#v, want 0x%x", i, entry.ByName["value"], w.value)
		}
	}
}
