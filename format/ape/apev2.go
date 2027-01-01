package ape

// http://wiki.hydrogenaud.io/index.php?title=APE_Tags_Header

import (
	"strings"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
)

var imageGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.Apev2,
		&decode.Format{
			Description: "APEv2 metadata tag",
			DecodeFn:    apev2Decode,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.Image}, Out: &imageGroup},
			},
		})
}

func apev2Decode(d *decode.D) any {
	d.Endian = decode.LittleEndian

	headerFooterFn := func(d *decode.D, name string) uint64 {
		var tagCount uint64
		d.FieldStruct(name, func(d *decode.D) {
			d.FieldUTF8("preamble", 8, d.StrAssert("APETAGEX"))
			d.FieldU32("version")
			d.FieldU32("tag_size")
			tagCount = d.FieldU32("item_count")
			d.FieldU32("flags")
			d.FieldRawLen("reserved", 64, d.BitBufIsZero())
		})
		return tagCount
	}

	tagCount := headerFooterFn(d, "header")
	if tagCount > 1000 {
		d.Fatalf("too many tags %d", tagCount)
	}

	d.FieldArray("tags", func(d *decode.D) {
		for i := uint64(0); i < tagCount; i++ {
			d.FieldStruct("tag", func(d *decode.D) {
				itemSize := d.FieldU32("item_size")
				var binaryItem bool
				d.FieldStruct("item_flags", func(d *decode.D) {
					d.FieldU5("unused0")
					d.FieldBool("external")
					binaryItem = d.FieldBool("binary")
					d.FieldBool("read_only")
					d.FieldU("unused1", 24)
				})
				keyLen := d.PeekFindByte(0, -1)
				key := d.FieldUTF8("key", int(keyLen))
				d.FieldU8("key_terminator")
				if binaryItem {
					d.FramedFn(int64(itemSize)*8, func(d *decode.D) {
						if strings.HasPrefix(strings.ToLower(key), "cover art") {
							// some writers leave out the filename, so first try if the value is an image,
							// otherwise it starts with a null terminated filename
							if dv, _, _ := d.TryFieldFormat("value", &imageGroup, nil); dv != nil {
								return
							}
							if n, _, err := d.TryPeekFind(8, 8, -1, func(v uint64) bool { return v == 0 }); err == nil && n >= 0 {
								d.FieldUTF8Null("filename")
							}
						}
						d.FieldFormatOrRaw("value", &imageGroup, nil)
					})
				} else {
					d.FieldUTF8("value", int(itemSize))
				}
			})
		}
	})

	// TODO: check footer flag
	headerFooterFn(d, "footer")

	return nil
}
