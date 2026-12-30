package decode

import (
	"fmt"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/scalar"
)

// BitField is a named part of an unsigned integer, see FieldBitFields
type BitField struct {
	// Name is the field name, empty for bits that are not used
	Name string
	// Bits is the size, zero is the same as one. One bit is decoded as a boolean and more as an unsigned integer.
	Bits int
	// Mapper is an optional mapper for a field with more than one bit
	Mapper scalar.UintMapper
}

// FieldBitFields reads an unsigned integer with nBits bits in current endian as one field per part and returns the
// integer. fields starts at the lowest bit, so it is the same for both endians. Bits not in fields, or without a name,
// are added as unused0, unused1 etc.
//
// The fields are added in the order they are read. In little endian the lowest byte is first, so a part that crosses
// a byte boundary might not be continuous. It is then added as name_part0, name_part1 etc and a synthetic field with
// the whole value.
func (d *D) FieldBitFields(nBits int, fields []BitField) uint64 {
	// within a byte the bit order is the same for both endians
	littleEndian := d.Endian == LittleEndian && nBits > 8
	if nBits < 1 || nBits > 64 || littleEndian && nBits%8 != 0 {
		d.Fatalf("can't decode bit fields of %d bits", nBits)
	}

	value := d.PeekUintBits(nBits)
	if littleEndian {
		value = bitio.ReverseBytes64(nBits, value)
	}

	const unused = -1
	owners := make([]int, nBits) // field index for each bit of the integer
	for bit := range owners {
		owners[bit] = unused
	}
	lows := make([]int, len(fields))   // lowest bit of each field
	widths := make([]int, len(fields)) // number of bits of each field that is part of the integer
	next := 0
	for i, f := range fields {
		lows[i] = next
		next += max(f.Bits, 1)
		widths[i] = max(min(next, nBits)-lows[i], 0)
		if f.Name == "" {
			continue
		}
		for bit := lows[i]; bit < lows[i]+widths[i]; bit++ {
			owners[bit] = i
		}
	}

	// readBit is which bit of the integer that is read at offset
	readBit := func(offset int) int {
		if littleEndian {
			return offset/8*8 + 7 - offset%8
		}
		return nBits - 1 - offset
	}

	unusedCount := 0
	partCounts := make([]int, len(fields))
	partBits := make([]int, len(fields))

	for offset := 0; offset < nBits; {
		bit := readBit(offset)
		owner := owners[bit]

		// a little endian field that is a number of whole bytes is continuous and can be read as is
		if owner != unused && littleEndian && lows[owner]%8 == 0 && widths[owner]%8 == 0 {
			f := fields[owner]
			d.FieldUE(f.Name, widths[owner], LittleEndian, f.mappers()...)
			offset += widths[owner]
			continue
		}

		// find how many bits can be read as one field. In little endian the bit after the lowest bit of a byte is the
		// highest bit of the next byte, not the next lower bit, so a field is split there.
		n := 1
		for offset+n < nBits {
			b := readBit(offset + n)
			if owners[b] != owner || owner != unused && b != bit-n {
				break
			}
			n++
		}

		switch {
		case owner == unused:
			d.FieldUE(fmt.Sprintf("unused%d", unusedCount), n, BigEndian)
			unusedCount++
		case n < widths[owner]:
			d.FieldUE(fmt.Sprintf("%s_part%d", fields[owner].Name, partCounts[owner]), n, BigEndian)
			partCounts[owner]++
		case n == 1:
			d.FieldBool(fields[owner].Name)
		default:
			d.FieldUE(fields[owner].Name, n, BigEndian, fields[owner].mappers()...)
		}
		offset += n

		if owner != unused && n < widths[owner] {
			partBits[owner] += n
			if partBits[owner] == widths[owner] {
				f := fields[owner]
				d.FieldSynUint(f.Name, value>>lows[owner]&(1<<widths[owner]-1), f.mappers()...)
			}
		}
	}

	return value
}

func (f BitField) mappers() []scalar.UintMapper {
	if f.Mapper == nil {
		return nil
	}
	return []scalar.UintMapper{f.Mapper}
}
