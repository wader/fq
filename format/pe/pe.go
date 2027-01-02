package pe

// https://learn.microsoft.com/en-us/windows/win32/debug/pe-format
// https://learn.microsoft.com/en-us/windows/win32/menu/version-information
// https://github.com/dotnet/runtime/blob/main/docs/design/specs/Ecma-335-Augments.md
// https://bytepointer.com/articles/the_microsoft_rich_header.htm

import (
	"embed"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

//go:embed pe.md
//go:embed coff.md
var peFS embed.FS

var asn1BERGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.PE,
		&decode.Format{
			Description: "Portable Executable",
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    peDecode,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.ASN1_BER}, Out: &asn1BERGroup},
			},
		})
	interp.RegisterFormat(
		format.COFF,
		&decode.Format{
			Description: "Common Object File Format",
			DecodeFn:    coffDecode,
		})
	interp.RegisterFS(peFS)
}

const (
	msDOSMagic      = 0x5a4d     // MZ
	msDOSHeaderSize = 64         // bytes
	peSignature     = 0x00004550 // PE\0\0
)

func peDecode(d *decode.D) any {
	d.Endian = decode.LittleEndian

	var peOffset int64
	d.FieldStruct("ms_dos_stub", func(d *decode.D) {
		peOffset = decodeMSDOSStub(d)
	})

	d.SeekAbs(peOffset)
	d.FieldU32("signature", d.UintAssert(peSignature), scalar.UintHex)

	var c coff
	decodeCOFFHeader(d, &c)
	if c.sizeOfOptionalHeader > 0 {
		d.FieldStruct("optional_header", func(d *decode.D) {
			d.FramedFn(c.sizeOfOptionalHeader*8, func(d *decode.D) {
				decodeOptionalHeader(d, &c)
			})
		})
	}
	decodeCOFFSections(d, &c)
	decodeDirectories(d, &c)
	decodeOverlay(d, &c)

	return nil
}

// decodeMSDOSStub decodes everything before the PE signature and returns the position of the signature
func decodeMSDOSStub(d *decode.D) int64 {
	d.FieldU16("e_magic", d.UintAssert(msDOSMagic), scalar.UintHex, scalar.UintDescription("Magic number"))
	d.FieldU16("e_cblp", scalar.UintDescription("Bytes on last page of file"))
	d.FieldU16("e_cp", scalar.UintDescription("Pages in file"))
	d.FieldU16("e_crlc", scalar.UintDescription("Relocations"))
	d.FieldU16("e_cparhdr", scalar.UintDescription("Size of header in paragraphs"))
	d.FieldU16("e_minalloc", scalar.UintDescription("Minimum extra paragraphs needed"))
	d.FieldU16("e_maxalloc", scalar.UintDescription("Maximum extra paragraphs needed"))
	d.FieldU16("e_ss", scalar.UintHex, scalar.UintDescription("Initial (relative) SS value"))
	d.FieldU16("e_sp", scalar.UintHex, scalar.UintDescription("Initial SP value"))
	d.FieldU16("e_csum", scalar.UintHex, scalar.UintDescription("Checksum"))
	d.FieldU16("e_ip", scalar.UintHex, scalar.UintDescription("Initial IP value"))
	d.FieldU16("e_cs", scalar.UintHex, scalar.UintDescription("Initial (relative) CS value"))
	d.FieldU16("e_lfarlc", scalar.UintHex, scalar.UintDescription("File address of relocation table"))
	d.FieldU16("e_ovno", scalar.UintDescription("Overlay number"))
	d.FieldRawLen("e_res", 4*16, scalar.BitBufDescription("Reserved"))
	d.FieldU16("e_oemid", scalar.UintDescription("OEM identifier"))
	d.FieldU16("e_oeminfo", scalar.UintDescription("OEM information"))
	d.FieldRawLen("e_res2", 10*16, scalar.BitBufDescription("Reserved"))
	peOffset := int64(d.FieldU32("e_lfanew", scalar.UintHex, scalar.UintDescription("File address of PE header")))

	// small hand made files can have the PE header inside the MS-DOS header
	if peOffset > msDOSHeaderSize {
		d.FramedFn((peOffset-msDOSHeaderSize)*8, func(d *decode.D) {
			richStart, richEnd, richKey, ok := findRichHeader(d)
			if !ok {
				d.FieldRawLen("program", d.BitsLeft())
				return
			}
			if richStart > d.Pos() {
				d.FieldRawLen("program", richStart-d.Pos())
			}
			d.FieldStruct("rich_header", func(d *decode.D) {
				decodeRichHeader(d, richEnd, richKey)
			})
			if d.NotEnd() {
				d.FieldRawLen("padding", d.BitsLeft())
			}
		})
	}

	return peOffset * 8
}

const (
	richStartMagic = 0x536e6144 // DanS
	richEndMagic   = 0x68636952 // Rich
)

// findRichHeader looks for the header that Microsoft's linker puts between the MS-DOS program and the PE header. It ends
// with "Rich" and a key. All values before that are xored with the key and the first one is then "DanS".
func findRichHeader(d *decode.D) (start int64, end int64, key uint64, ok bool) {
	pos := d.Pos()
	words := make([]uint64, d.BitsLeft()/32)
	d.SeekAbs(pos, func(d *decode.D) {
		for i := range words {
			words[i] = d.U32()
		}
	})

	for e := len(words) - 2; e > 0; e-- {
		if words[e] != richEndMagic {
			continue
		}
		key := words[e+1]
		for s := e - 1; s >= 0; s-- {
			if words[s]^key == richStartMagic {
				return pos + int64(s)*32, pos + int64(e)*32, key, true
			}
		}
	}

	return 0, 0, 0, false
}

// xorSym keeps the stored value and uses the decrypted one as symbolic value
func xorSym(key uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
		s.Sym = s.Actual ^ key
		s.DisplayFormat = scalar.NumberHex
		return s, nil
	})
}

func decodeRichHeader(d *decode.D, end int64, key uint64) {
	d.FieldU32("start_magic", scalar.UintHex, scalar.UintSym("DanS"))
	d.FieldArray("padding", func(d *decode.D) {
		for i := 0; i < 3 && d.Pos() < end; i++ {
			d.FieldU32("value", xorSym(key))
		}
	})
	d.FieldArray("entries", func(d *decode.D) {
		for d.Pos()+64 <= end {
			d.FieldStruct("entry", func(d *decode.D) {
				d.FieldU16("build", xorSym(key&0xffff))
				d.FieldU16("product_id", xorSym(key>>16))
				d.FieldU32("count", xorSym(key))
			})
		}
	})
	d.SeekAbs(end)
	d.FieldU32("end_magic", scalar.UintHex, scalar.UintSym("Rich"))
	d.FieldU32("key", scalar.UintHex)
}

// decodeOverlay adds what is stored after all known parts, ex the archive of a self extracting executable
func decodeOverlay(d *decode.D, c *coff) {
	start := c.end
	end := d.Len() / 8
	if c.certificates.address > 0 && c.certificates.address >= start && c.certificates.address < end {
		end = c.certificates.address
	}
	if start <= 0 || start >= end {
		return
	}
	d.RangeFn(start*8, (end-start)*8, func(d *decode.D) {
		d.FieldRawLen("overlay", d.BitsLeft())
	})
}
