package tar

// https://www.gnu.org/software/tar/manual/html_node/Standard.html
// TODO: extensions?

import (
	"bytes"
	"time"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

var probeGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.TAR,
		&decode.Format{
			Description: "Tar archive",
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    tarDecode,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.Probe}, Out: &probeGroup},
			},
		})
}

var unixTimeEpochDate = time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)

// GNU tar stores numbers that do not fit as octal digits in binary, called base-256.
// First bit is set and the rest is a big-endian two's complement number.
// https://www.gnu.org/software/tar/manual/html_node/Extensions.html
func isBase256(d *decode.D) bool { return d.PeekUintBits(1) == 1 }

func fieldBase256(d *decode.D, name string, nBytes int, sms ...scalar.SintMapper) int64 {
	return d.FieldSintFn(name, func(d *decode.D) int64 {
		nBits := min(nBytes*8-1, 64)
		d.SeekRel(int64(nBytes*8 - nBits))
		return d.S(nBits)
	}, sms...)
}

func fieldID(d *decode.D, name string) {
	if isBase256(d) {
		fieldBase256(d, name, 8)
	} else {
		d.FieldUTF8NullFixedLen(name, 8, scalar.TryStrSymParseUint(8))
	}
}

func fieldSize(d *decode.D) (int64, bool) {
	if isBase256(d) {
		size := fieldBase256(d, "size", 12)
		return size, size >= 0
	}
	size, ok := d.FieldScalarUTF8NullFixedLen("size", 12, scalar.TryStrSymParseUint(8)).TrySymUint()
	return int64(size), ok
}

func fieldMtime(d *decode.D) {
	if isBase256(d) {
		fieldBase256(d, "mtime", 12, scalar.SintActualUnixTimeDescription(time.Second, time.RFC3339))
		return
	}
	d.FieldUTF8NullFixedLen("mtime", 12, scalar.TryStrSymParseUint(8), scalar.StrFn(func(s scalar.Str) (scalar.Str, error) {
		// TODO: string might not be a number, move to scalar?
		if v, ok := s.TrySymUint(); ok {
			s.Description = unixTimeEpochDate.Add(time.Duration(v) * time.Second).Format(time.RFC3339)
		}
		return s, nil
	}))
}

func tarDecode(d *decode.D) any {
	const blockBytes = 512
	const blockBits = blockBytes * 8

	mapTrimSpaceNull := scalar.StrActualTrim(" \x00")
	blockPadding := func(d *decode.D) int64 {
		return (blockBits - (d.Pos() % blockBits)) % blockBits
	}

	// end marker is 512*2 zero bytes
	endMarker := [blockBytes * 2]byte{}
	var endMarkerStart int64
	var endMarkerEnd int64
	filesCount := 0

	d.FieldArray("files", func(d *decode.D) {
		for !d.End() {
			d.FieldStruct("file", func(d *decode.D) {
				d.FieldUTF8("name", 100, mapTrimSpaceNull)
				d.FieldUTF8NullFixedLen("mode", 8, scalar.TryStrSymParseUint(8))
				fieldID(d, "uid")
				fieldID(d, "gid")
				size, sizeOk := fieldSize(d)
				if !sizeOk {
					d.Fatalf("could not decode size")
				}
				size *= 8
				fieldMtime(d)
				d.FieldUTF8NullFixedLen("chksum", 8, scalar.TryStrSymParseUint(8))
				d.FieldUTF8("typeflag", 1, mapTrimSpaceNull)
				d.FieldUTF8("linkname", 100, mapTrimSpaceNull)
				d.FieldUTF8("magic", 6, mapTrimSpaceNull, d.StrAssert("ustar"))
				d.FieldUTF8NullFixedLen("version", 2, scalar.TryStrSymParseUint(8))
				d.FieldUTF8("uname", 32, mapTrimSpaceNull)
				d.FieldUTF8("gname", 32, mapTrimSpaceNull)
				d.FieldUTF8NullFixedLen("devmajor", 8, scalar.TryStrSymParseUint(8))
				d.FieldUTF8NullFixedLen("devminor", 8, scalar.TryStrSymParseUint(8))
				d.FieldUTF8("prefix", 155, mapTrimSpaceNull)
				d.FieldRawLen("header_block_padding", blockPadding(d), d.BitBufIsZero())

				d.FieldFormatOrRawLen("data", size, &probeGroup, format.Probe_In{})

				d.FieldRawLen("data_block_padding", blockPadding(d), d.BitBufIsZero())
			})
			filesCount++

			if d.BitsLeft() >= int64(len(endMarker))*8 && bytes.Equal(d.PeekBytes(len(endMarker)), endMarker[:]) {
				endMarkerStart = d.Pos()
				// consensus seems to be to allow more than 2 zero blocks at end
				d.SeekRel(int64(len(endMarker)) * 8)
				zeroBlock := [blockBytes]byte{}
				for d.BitsLeft() >= blockBytes*8 && bytes.Equal(d.PeekBytes(blockBytes), zeroBlock[:]) {
					d.SeekRel(int64(len(zeroBlock)) * 8)
				}
				endMarkerEnd = d.Pos()
				break
			}
		}
	})
	endMarkerSize := endMarkerEnd - endMarkerStart
	if endMarkerSize > 0 {
		d.RangeFn(endMarkerStart, endMarkerSize, func(d *decode.D) {
			d.FieldRawLen("end_marker", d.BitsLeft())
		})
	}

	if filesCount == 0 {
		d.Errorf("no files found")
	}

	return nil
}
