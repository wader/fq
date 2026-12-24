package wad

// https://doomwiki.org/wiki/WAD

import (
	"embed"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

//go:embed wad.md
var wadFS embed.FS

var probeGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.WAD,
		&decode.Format{
			Description: "Doom WAD archive",
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    decodeWAD,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.Probe}, Out: &probeGroup},
			},
		})
	interp.RegisterFS(wadFS)
}

const lumpEntrySize = 16

var identificationDescriptions = scalar.StrMapDescription{
	"IWAD": "Internal WAD",
	"PWAD": "Patch WAD",
}

func decodeWAD(d *decode.D) any {
	d.Endian = decode.LittleEndian

	var numLumps, directoryOffset int64
	d.FieldStruct("header", func(d *decode.D) {
		d.FieldUTF8("identification", 4, d.StrAssert("IWAD", "PWAD"), identificationDescriptions)
		numLumps = d.FieldS32("num_lumps", d.SintAssertRange(0, d.Len()/8/lumpEntrySize))
		directoryOffset = d.FieldS32("directory_offset", scalar.SintHex)
	})

	d.SeekAbs(directoryOffset * 8)
	d.FieldArray("lumps", func(d *decode.D) {
		for range numLumps {
			d.FieldStruct("lump", func(d *decode.D) {
				offset := d.FieldS32("offset", scalar.SintHex)
				size := d.FieldS32("size")
				d.FieldUTF8NullFixedLen("name", 8)
				// size is zero for markers (F_START, E1M1 etc) and offset is then arbitrary
				if size > 0 {
					d.RangeFn(offset*8, size*8, func(d *decode.D) {
						d.FieldFormatOrRawLen("data", d.BitsLeft(), &probeGroup, format.Probe_In{})
					})
				}
			})
		}
	})

	return nil
}
