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

var gvBasicFixed = map[byte]struct{ size int64 }{
	'b': {1}, 'y': {1},
	'n': {2}, 'q': {2},
	'i': {4}, 'u': {4}, 'h': {4},
	'x': {8}, 't': {8}, 'd': {8},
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
		if f, ok := gvBasicFixed[c]; ok {
			t.align = f.size
			t.fixedSize = f.size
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

type gvRange struct{ start, end int64 }

func gvDecodePadding(d *decode.D, paddings []gvRange) {
	if len(paddings) == 0 {
		return
	}
	d.FieldArray("padding", func(d *decode.D) {
		for _, p := range paddings {
			d.RangeFn(p.start*8, (p.end-p.start)*8, func(d *decode.D) {
				d.FieldRawLen("padding", d.BitsLeft())
			})
		}
	})
}

// gvDecodeArray decodes an array, dictionaries (array of dict entries) use
// "entries" instead of "elements" so that they can be told apart also when empty.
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
				gvDecodeValue(d, elemName, t.elem, p, p+t.elem.fixedSize, depth+1)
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

	var paddings []gvRange
	d.FieldArray(elemsName, func(d *decode.D) {
		pos := int64(0)
		for i := range n {
			elemStart := alignUp(pos, t.elem.align)
			elemEnd := int64(uintAt(d, start+offsetsStart+i*osize, osize))
			if elemStart > elemEnd || elemEnd > offsetsStart {
				d.Fatalf("invalid array element %d range %d-%d", i, elemStart, elemEnd)
			}
			if elemStart > pos {
				paddings = append(paddings, gvRange{start + pos, start + elemStart})
			}
			gvDecodeValue(d, elemName, t.elem, start+elemStart, start+elemEnd, depth+1)
			pos = elemEnd
		}
		if pos != offsetsStart {
			d.Fatalf("array elements end at %d but framing offsets start at %d", pos, offsetsStart)
		}
	})
	gvDecodePadding(d, paddings)
	d.FieldArray("framing_offsets", func(d *decode.D) {
		d.RangeFn((start+offsetsStart)*8, (size-offsetsStart)*8, func(d *decode.D) {
			for range n {
				fieldOffset(d, "offset", osize)
			}
		})
	})
}

// gvDecodeTuple decodes tuple members, as "members", or a dict entry as "key" and "value"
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
		t          *gvType
		start, end int64
	}
	var members []member
	var paddings []gvRange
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
		if mStart > pos {
			paddings = append(paddings, gvRange{start + pos, start + mStart})
		}
		members = append(members, member{t: m, start: start + mStart, end: start + mEnd})
		pos = mEnd
	}
	// trailing padding of fixed size tuples
	if pos < offsetsEnd {
		paddings = append(paddings, gvRange{start + pos, start + offsetsEnd})
	}

	if t.kind == '{' {
		gvDecodeValue(d, "key", members[0].t, members[0].start, members[0].end, depth+1)
		gvDecodeValue(d, "value", members[1].t, members[1].start, members[1].end, depth+1)
	} else {
		d.FieldArray("members", func(d *decode.D) {
			for _, m := range members {
				gvDecodeValue(d, "member", m.t, m.start, m.end, depth+1)
			}
		})
	}
	gvDecodePadding(d, paddings)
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
