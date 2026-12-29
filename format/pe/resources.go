package pe

import (
	"fmt"

	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

const (
	resourceTypeString   = 6
	resourceTypeVersion  = 16
	resourceTypeManifest = 24
)

var resourceTypeNames = scalar.UintMapSymStr{
	1:                    "cursor",
	2:                    "bitmap",
	3:                    "icon",
	4:                    "menu",
	5:                    "dialog",
	resourceTypeString:   "string",
	7:                    "font_directory",
	8:                    "font",
	9:                    "accelerator",
	10:                   "rcdata",
	11:                   "message_table",
	12:                   "group_cursor",
	14:                   "group_icon",
	resourceTypeVersion:  "version",
	17:                   "dialog_include",
	19:                   "plug_play",
	20:                   "vxd",
	21:                   "animated_cursor",
	22:                   "animated_icon",
	23:                   "html",
	resourceTypeManifest: "manifest",
}

const (
	// highest bit tells if an entry has a name or is a directory
	resourceHighBit = 1 << 31

	resourceDirectoryBits = 16 * 8
	resourceEntryBits     = 8 * 8
)

// Resources are a tree of directories, normally type, name and language
func decodeResourceTable(d *decode.D, c *coff, _ directory, end int64) {
	r := resources{c: c, start: d.Pos(), end: end, seen: map[int64]bool{}}
	d.FieldStruct("resource_table", func(d *decode.D) {
		r.decodeDirectory(d, 0, 0)
	})
}

type resources struct {
	c     *coff
	start int64
	end   int64
	seen  map[int64]bool // directories can refer to each other
}

func (r *resources) decodeDirectory(d *decode.D, level int, typ uint64) {
	r.seen[d.Pos()] = true

	d.FieldU32("characteristics")
	d.FieldU32("time_date_stamp", timestampMapper)
	d.FieldU16("major_version")
	d.FieldU16("minor_version")
	numberOfNames := d.FieldU16("number_of_name_entries")
	numberOfIDs := d.FieldU16("number_of_id_entries")
	d.FieldArray("entries", func(d *decode.D) {
		for i := uint64(0); i < numberOfNames+numberOfIDs && d.Pos()+resourceEntryBits <= r.end; i++ {
			d.FieldStruct("entry", func(d *decode.D) {
				typ := typ
				var id int64
				d.SeekRel(0, func(d *decode.D) { id = int64(d.U32()) })
				if id&resourceHighBit != 0 {
					offset := int64(d.FieldU32("name_offset", scalar.UintHex)) &^ resourceHighBit
					if pos := r.start + offset*8; pos+16 <= r.end {
						d.SeekAbs(pos, func(d *decode.D) {
							d.FieldStrFn("name", readCountedUTF16)
						})
					}
				} else if level == 0 {
					typ = d.FieldU32("id", resourceTypeNames)
				} else {
					d.FieldU32("id")
				}

				v := int64(d.FieldU32("offset", scalar.UintHex))
				pos := r.start + (v&^resourceHighBit)*8
				if pos+resourceDirectoryBits > r.end || r.seen[pos] {
					return
				}
				d.SeekAbs(pos, func(d *decode.D) {
					if v&resourceHighBit != 0 {
						d.FieldStruct("directory", func(d *decode.D) { r.decodeDirectory(d, level+1, typ) })
					} else {
						d.FieldStruct("data_entry", func(d *decode.D) { r.decodeDataEntry(d, typ) })
					}
				})
			})
		}
	})
}

func (r *resources) decodeDataEntry(d *decode.D, typ uint64) {
	rva := int64(d.FieldU32("data_rva", scalar.UintHex))
	size := int64(d.FieldU32("size"))
	d.FieldU32("code_page")
	d.FieldU32("reserved")
	if size == 0 {
		return
	}
	r.c.atRVA(d, rva, func(d *decode.D, end int64) {
		if d.Pos()+size*8 > end {
			return
		}
		d.RangeFn(d.Pos(), size*8, func(d *decode.D) {
			switch typ {
			case resourceTypeString:
				d.FieldArray("strings", decodeStringTable)
			case resourceTypeVersion:
				d.FieldStruct("version_info", func(d *decode.D) { decodeVersionBlock(d, d.Pos()) })
			case resourceTypeManifest:
				d.FieldUTF8("manifest", int(size))
			default:
				d.FieldRawLen("data", d.BitsLeft())
			}
		})
	})
}

// decodeStringTable decodes a block of 16 strings, a string that is not used is empty
func decodeStringTable(d *decode.D) {
	for i := 0; i < 16 && d.BitsLeft() >= 16; i++ {
		d.FieldStrFn("string", readCountedUTF16)
	}
}

// readCountedUTF16 reads a string that starts with its length in characters
func readCountedUTF16(d *decode.D) string {
	n := int64(d.U16())
	return d.UTF16LE(int(min(n, d.BitsLeft()/16) * 2))
}

const (
	versionBlockHeaderBits = 3 * 16
	versionFixedInfoSize   = 52 // bytes
	versionTypeText        = 1
)

// decodeVersionBlock decodes version information, a tree of blocks with a key, an optional value and children.
// start is the start of all blocks and is what values and children are aligned to.
func decodeVersionBlock(d *decode.D, start int64) {
	align := func(d *decode.D, name string) {
		if n := min((32-(d.Pos()-start)%32)%32, d.BitsLeft()); n > 0 {
			d.FieldRawLen(name, n)
		}
	}

	blockStart := d.Pos()
	length := int64(d.FieldU16("length")) * 8
	valueLength := int64(d.FieldU16("value_length"))
	typ := d.FieldU16("type", scalar.UintMapSymStr{0: "binary", versionTypeText: "text"})
	if length < versionBlockHeaderBits || blockStart+length > d.Len() {
		return
	}

	d.FramedFn(length-versionBlockHeaderBits, func(d *decode.D) {
		key := d.FieldUTF16LENull("key")
		align(d, "key_padding")

		switch {
		case valueLength == 0 || d.End():
		case key == "VS_VERSION_INFO" && valueLength == versionFixedInfoSize:
			d.FieldStruct("value", decodeVersionFixedInfo)
		case key == "Translation":
			d.FieldArray("value", func(d *decode.D) {
				for range valueLength / 4 {
					d.FieldStruct("translation", func(d *decode.D) {
						d.FieldU16("language", scalar.UintHex)
						d.FieldU16("code_page")
					})
				}
			})
		case typ == versionTypeText:
			// length should be in characters but some compilers use bytes, a string has no children so use what is left
			d.FieldStrFn("value", func(d *decode.D) string {
				s := d.UTF16LE(int(d.BitsLeft() / 16 * 2))
				for i, r := range s {
					if r == 0 {
						return s[:i]
					}
				}
				return s
			})
			return
		default:
			d.FieldRawLen("value", min(valueLength*8, d.BitsLeft()))
		}
		align(d, "value_padding")

		if d.BitsLeft() < versionBlockHeaderBits {
			return
		}
		d.FieldArray("children", func(d *decode.D) {
			for d.BitsLeft() >= versionBlockHeaderBits {
				d.FieldStruct("block", func(d *decode.D) {
					decodeVersionBlock(d, start)
				})
				if n := min((32-(d.Pos()-start)%32)%32, d.BitsLeft()); n > 0 {
					d.SeekRel(n)
				}
			}
		})
	})
}

func decodeVersionFixedInfo(d *decode.D) {
	version := func(d *decode.D) string {
		minor, major, private, build := d.U16(), d.U16(), d.U16(), d.U16()
		return fmt.Sprintf("%d.%d.%d.%d", major, minor, build, private)
	}

	d.FieldU32("signature", scalar.UintHex)
	d.FieldU16("struct_minor_version")
	d.FieldU16("struct_major_version")
	d.FieldStrFn("file_version", version)
	d.FieldStrFn("product_version", version)
	d.FieldU32("file_flags_mask", scalar.UintHex)
	flags(d, "file_flags",
		"debug", "prerelease", "patched", "private_build", "info_inferred", "special_build", "", "",
		"", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "",
		"", "", "", "", "", "", "", "",
	)
	d.FieldU32("file_os", versionFileOSNames, scalar.UintHex)
	d.FieldU32("file_type", versionFileTypeNames)
	d.FieldU32("file_subtype")
	d.FieldU32("file_date_high")
	d.FieldU32("file_date_low")
}
