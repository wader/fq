package dconf

// GVariant serialization format
// https://docs.gtk.org/glib/struct.Variant.html

import (
	"bytes"
	"fmt"

	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

// same limit as glib G_VARIANT_MAX_RECURSION_DEPTH
const gvMaxDepth = 128

type gvType struct {
	sig       string
	kind      byte      // type char, '(' for tuple and '{' for dict entry
	elem      *gvType   // array and maybe element type
	members   []*gvType // tuple and dict entry member types
	align     int64     // alignment in bytes
	fixedSize int64     // 0 if variable size
}

// size of fixed size basic types, also their alignment
var gvBasicFixed = map[byte]int64{
	'b': 1, 'y': 1,
	'n': 2, 'q': 2,
	'i': 4, 'u': 4, 'h': 4,
	'x': 8, 't': 8, 'd': 8,
}

func gvIsBasic(c byte) bool {
	_, ok := gvBasicFixed[c]
	return ok || c == 's' || c == 'o' || c == 'g'
}

func alignUp(n int64, align int64) int64 {
	return (n + align - 1) / align * align
}

// gvParseType parses one definite type from the start of s and returns it and
// the number of bytes used.
func gvParseType(s string, depth int) (*gvType, int, error) {
	if depth > gvMaxDepth {
		return nil, 0, fmt.Errorf("type nested too deep")
	}
	if len(s) == 0 {
		return nil, 0, fmt.Errorf("unexpected end of type string")
	}

	c := s[0]
	t := &gvType{kind: c}
	n := 1

	switch {
	case gvIsBasic(c):
		t.align = 1
		if size, ok := gvBasicFixed[c]; ok {
			t.align = size
			t.fixedSize = size
		}
	case c == 'v':
		t.align = 8
	case c == 'a' || c == 'm':
		elem, en, err := gvParseType(s[1:], depth+1)
		if err != nil {
			return nil, 0, err
		}
		t.elem = elem
		t.align = elem.align
		n += en
	case c == '(' || c == '{':
		closeC := byte(')')
		if c == '{' {
			closeC = '}'
		}
		for {
			if n >= len(s) {
				return nil, 0, fmt.Errorf("unterminated %c in type string", c)
			}
			if s[n] == closeC {
				n++
				break
			}
			m, mn, err := gvParseType(s[n:], depth+1)
			if err != nil {
				return nil, 0, err
			}
			t.members = append(t.members, m)
			n += mn
		}
		if c == '{' && (len(t.members) != 2 || !gvIsBasic(t.members[0].kind)) {
			return nil, 0, fmt.Errorf("dict entry must have a basic key type and one value type")
		}

		t.align = 1
		fixed := true
		var off int64
		for _, m := range t.members {
			t.align = max(t.align, m.align)
			if m.fixedSize == 0 {
				fixed = false
				continue
			}
			off = alignUp(off, m.align) + m.fixedSize
		}
		if fixed {
			t.fixedSize = alignUp(off, t.align)
			if t.fixedSize == 0 {
				// unit tuple "()" is serialized as one zero byte
				t.fixedSize = 1
			}
		}
	default:
		return nil, 0, fmt.Errorf("invalid type character %q", c)
	}

	t.sig = s[:n]
	return t, n, nil
}

// gvParseSingleType parses a type string that must be exactly one definite type.
func gvParseSingleType(s string) (*gvType, error) {
	t, n, err := gvParseType(s, 0)
	if err != nil {
		return nil, err
	}
	if n != len(s) {
		return nil, fmt.Errorf("trailing data in type string %q", s)
	}
	return t, nil
}

// gvOffsetSize is the size of framing offsets for a container of size n
func gvOffsetSize(n int64) int64 {
	switch {
	case n == 0:
		return 0
	case n <= 0xff:
		return 1
	case n <= 0xffff:
		return 2
	case n <= 0xffffffff:
		return 4
	default:
		return 8
	}
}

// uintAt reads an unsigned integer of size bytes at an absolute byte offset
// using current endian without adding a field.
func uintAt(d *decode.D, pos int64, size int64) uint64 {
	var v uint64
	d.RangeFn(pos*8, size*8, func(d *decode.D) {
		v = d.U(int(size * 8))
	})
	return v
}

func fieldOffset(d *decode.D, name string, size int64) {
	d.FieldU(name, int(size*8))
}

// gvDecodeValue decodes a serialized GVariant of type t in absolute byte range
// [start, end) and adds it as a field named name to d.
func gvDecodeValue(d *decode.D, name string, t *gvType, start int64, end int64, depth int) {
	if depth > gvMaxDepth {
		d.Fatalf("%s: value nested too deep", name)
	}
	size := end - start
	if t.fixedSize != 0 && size != t.fixedSize {
		d.Fatalf("%s: type %q has size %d but serialized size is %d", name, t.sig, t.fixedSize, size)
	}

	d.RangeFn(start*8, size*8, func(d *decode.D) {
		switch t.kind {
		case 'b':
			d.FieldU8(name, scalar.UintMapSymBool{0: false, 1: true})
		case 'y':
			d.FieldU8(name)
		case 'n':
			d.FieldS16(name)
		case 'q':
			d.FieldU16(name)
		case 'i', 'h':
			d.FieldS32(name)
		case 'u':
			d.FieldU32(name)
		case 'x':
			d.FieldS64(name)
		case 't':
			d.FieldU64(name)
		case 'd':
			d.FieldF64(name)
		case 's', 'o', 'g':
			d.FieldUTF8NullFixedLen(name, int(size))
		case 'v':
			d.FieldStruct(name, func(d *decode.D) { gvDecodeVariant(d, start, end, depth) })
		case 'm':
			d.FieldStruct(name, func(d *decode.D) { gvDecodeMaybe(d, t, start, end, depth) })
		case 'a':
			d.FieldStruct(name, func(d *decode.D) { gvDecodeArray(d, t, start, end, depth) })
		case '(', '{':
			d.FieldStruct(name, func(d *decode.D) { gvDecodeTuple(d, t, start, end, depth) })
		default:
			d.Fatalf("%s: unknown type %q", name, t.sig)
		}
	})
}

// gvDecodeVariant decodes child value, zero separator and type string
func gvDecodeVariant(d *decode.D, start int64, end int64, depth int) {
	bs := d.BytesRange(start*8, int(end-start))
	sep := bytes.LastIndexByte(bs, 0)
	if sep == -1 {
		d.Fatalf("variant has no type separator")
	}
	sig := string(bs[sep+1:])
	t, err := gvParseSingleType(sig)
	if err != nil {
		d.Fatalf("variant type: %s", err)
	}

	gvDecodeValue(d, "value", t, start, start+int64(sep), depth+1)
	d.RangeFn((start+int64(sep))*8, (end-start-int64(sep))*8, func(d *decode.D) {
		d.FieldU8("separator", d.UintValidate(0))
		d.FieldUTF8("type", len(sig))
	})
}

// gvDecodeMaybe decodes nothing as an empty struct and just as a struct with a value
func gvDecodeMaybe(d *decode.D, t *gvType, start int64, end int64, depth int) {
	size := end - start
	if size == 0 {
		return
	}
	if t.elem.fixedSize != 0 {
		gvDecodeValue(d, "value", t.elem, start, end, depth+1)
		return
	}
	// variable size child is followed by a zero byte
	gvDecodeValue(d, "value", t.elem, start, end-1, depth+1)
	d.RangeFn((end-1)*8, 8, func(d *decode.D) {
		d.FieldU8("separator", d.UintValidate(0))
	})
}

// gvFieldPadding adds alignment padding in absolute byte range [start, end) if not empty
func gvFieldPadding(d *decode.D, name string, start int64, end int64) {
	if end <= start {
		return
	}
	d.RangeFn(start*8, (end-start)*8, func(d *decode.D) {
		d.FieldRawLen(name, d.BitsLeft(), d.BitBufIsZero())
	})
}

// gvFieldElement adds an array element or tuple member as a struct with the
// value and the alignment padding up to padEnd. Dict entries are the struct
// themselves with key, value and padding fields.
func gvFieldElement(d *decode.D, name string, t *gvType, start int64, end int64, padEnd int64, depth int) {
	d.FieldStruct(name, func(d *decode.D) {
		if t.kind == '{' {
			if depth > gvMaxDepth {
				d.Fatalf("%s: value nested too deep", name)
			}
			gvDecodeTuple(d, t, start, end, depth)
		} else {
			gvDecodeValue(d, "value", t, start, end, depth)
		}
		gvFieldPadding(d, "padding", end, padEnd)
	})
}

// gvDecodeArray decodes an array, dictionaries (array of dict entries) use
// "entries" instead of "elements" so that they can be told apart also when empty.
// Elements are structs with a value and the alignment padding after it.
func gvDecodeArray(d *decode.D, t *gvType, start int64, end int64, depth int) {
	size := end - start
	elemsName, elemName := "elements", "element"
	if t.elem.kind == '{' {
		elemsName, elemName = "entries", "entry"
	}

	if t.elem.fixedSize != 0 {
		if size%t.elem.fixedSize != 0 {
			d.Fatalf("array size %d not a multiple of element size %d", size, t.elem.fixedSize)
		}
		d.FieldArray(elemsName, func(d *decode.D) {
			for p := start; p < end; p += t.elem.fixedSize {
				gvFieldElement(d, elemName, t.elem, p, p+t.elem.fixedSize, p+t.elem.fixedSize, depth+1)
			}
		})
		return
	}

	if size == 0 {
		d.FieldArray(elemsName, func(d *decode.D) {})
		return
	}

	osize := gvOffsetSize(size)
	offsetsStart := int64(uintAt(d, end-osize, osize))
	if offsetsStart > size || (size-offsetsStart)%osize != 0 {
		d.Fatalf("invalid array framing offset %d for size %d", offsetsStart, size)
	}
	n := (size - offsetsStart) / osize

	type elem struct{ start, end int64 }
	elems := make([]elem, n)
	pos := int64(0)
	for i := range n {
		elemStart := alignUp(pos, t.elem.align)
		elemEnd := int64(uintAt(d, start+offsetsStart+i*osize, osize))
		if elemStart > elemEnd || elemEnd > offsetsStart {
			d.Fatalf("invalid array element %d range %d-%d", i, elemStart, elemEnd)
		}
		elems[i] = elem{elemStart, elemEnd}
		pos = elemEnd
	}
	if pos != offsetsStart {
		d.Fatalf("array elements end at %d but framing offsets start at %d", pos, offsetsStart)
	}
	d.FieldArray(elemsName, func(d *decode.D) {
		for i, e := range elems {
			// padding up to the next element
			padEnd := e.end
			if i+1 < len(elems) {
				padEnd = elems[i+1].start
			}
			gvFieldElement(d, elemName, t.elem, start+e.start, start+e.end, start+padEnd, depth+1)
		}
	})
	d.FieldArray("framing_offsets", func(d *decode.D) {
		d.RangeFn((start+offsetsStart)*8, (size-offsetsStart)*8, func(d *decode.D) {
			for range n {
				fieldOffset(d, "offset", osize)
			}
		})
	})
}

// gvDecodeTuple decodes tuple members, as "members" with structs with a value and the
// alignment padding after it, or a dict entry as "key", "key_padding", "value" and "padding"
func gvDecodeTuple(d *decode.D, t *gvType, start int64, end int64, depth int) {
	size := end - start
	osize := gvOffsetSize(size)

	// unit tuple
	if len(t.members) == 0 {
		d.FieldArray("members", func(d *decode.D) {})
		d.FieldU8("unit", d.UintValidate(0))
		return
	}

	type member struct {
		t                  *gvType
		start, end, padEnd int64
	}
	var members []member
	// framing offsets are read from the end of the container backwards
	offsetsEnd := size
	pos := int64(0)
	for i, m := range t.members {
		mStart := alignUp(pos, m.align)
		var mEnd int64
		switch {
		case m.fixedSize != 0:
			mEnd = mStart + m.fixedSize
		case i == len(t.members)-1:
			mEnd = offsetsEnd
		default:
			offsetsEnd -= osize
			if offsetsEnd < 0 {
				d.Fatalf("tuple framing offsets out of range")
			}
			mEnd = int64(uintAt(d, start+offsetsEnd, osize))
		}
		if mStart > mEnd || mEnd > offsetsEnd {
			d.Fatalf("invalid tuple member %d range %d-%d", i, mStart, mEnd)
		}
		if i > 0 {
			// padding after the previous member
			members[i-1].padEnd = start + mStart
		}
		members = append(members, member{t: m, start: start + mStart, end: start + mEnd, padEnd: start + mEnd})
		pos = mEnd
	}
	// trailing padding of fixed size tuples
	members[len(members)-1].padEnd = start + offsetsEnd

	if t.kind == '{' {
		key, value := members[0], members[1]
		gvDecodeValue(d, "key", key.t, key.start, key.end, depth+1)
		gvFieldPadding(d, "key_padding", key.end, key.padEnd)
		gvDecodeValue(d, "value", value.t, value.start, value.end, depth+1)
		gvFieldPadding(d, "padding", value.end, value.padEnd)
	} else {
		d.FieldArray("members", func(d *decode.D) {
			for _, m := range members {
				gvFieldElement(d, "member", m.t, m.start, m.end, m.padEnd, depth+1)
			}
		})
	}
	if offsetsEnd < size {
		d.FieldArray("framing_offsets", func(d *decode.D) {
			d.RangeFn((start+offsetsEnd)*8, (size-offsetsEnd)*8, func(d *decode.D) {
				for d.BitsLeft() > 0 {
					fieldOffset(d, "offset", osize)
				}
			})
		})
	}
}
