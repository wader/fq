package gz

// https://tools.ietf.org/html/rfc1952
// https://samtools.github.io/hts-specs/SAMv1.pdf (BGZF)
// https://github.com/cheusov/dictzip (random access)

import (
	"compress/flate"
	"hash/crc32"
	"io"
	"time"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
	"golang.org/x/text/encoding/charmap"
)

var probeGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.Gzip,
		&decode.Format{
			Description: "gzip compression",
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    gzipDecode,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.Probe}, Out: &probeGroup},
			},
		})
}

const deflateMethod = 8

var compressionMethodNames = scalar.UintMapSymStr{
	deflateMethod: "deflate",
}

var osNames = scalar.UintMapSymStr{
	0:  "fat",
	1:  "amiga",
	2:  "vms",
	3:  "unix",
	4:  "vm_cms",
	5:  "atari_tOS",
	6:  "hpfs",
	7:  "Mmcintosh",
	8:  "z_system",
	9:  "cpm",
	10: "tops_20",
	11: "ntfs",
	12: "qdos",
	13: "acorn_riscos",
}

var deflateExtraFlagsNames = scalar.UintMapSymStr{
	2: "slow",
	4: "fast",
}

const (
	extraFieldBGZF         = "BC"
	extraFieldRandomAccess = "RA"
)

var extraFieldNames = scalar.StrMapSymStr{
	"AP":                   "apollo",
	extraFieldBGZF:         "bgzf",
	extraFieldRandomAccess: "random_access",
}

func gzipDecodeExtraField(d *decode.D) {
	id := d.FieldStr("id", 2, charmap.ISO8859_1, extraFieldNames)
	length := d.FieldU16("length")
	d.FramedFn(int64(length)*8, func(d *decode.D) {
		switch {
		case id == extraFieldBGZF && length == 2:
			d.FieldU16("block_size", scalar.UintActualAdd(1))
		case id == extraFieldRandomAccess && length >= 6:
			d.FieldU16("version")
			d.FieldU16("chunk_length")
			chunkCount := d.FieldU16("chunk_count")
			d.FieldArray("chunk_sizes", func(d *decode.D) {
				for i := uint64(0); i < chunkCount && d.BitsLeft() >= 16; i++ {
					d.FieldU16("size")
				}
			})
		}
		if d.BitsLeft() > 0 {
			d.FieldRawLen("data", d.BitsLeft())
		}
	})
}

// gzipDecodeExtraFields decodes the subfields, each has a 2 byte id and a 2 byte length.
// Bytes that do not fit that structure end up in a raw field.
func gzipDecodeExtraFields(d *decode.D) {
	d.FieldArray("extra_fields", func(d *decode.D) {
		for d.BitsLeft() >= 4*8 {
			length := int64(d.PeekUintBits(32) & 0xffff)
			length = length>>8 | length&0xff<<8
			if (4+length)*8 > d.BitsLeft() {
				break
			}
			d.FieldStruct("extra_field", gzipDecodeExtraField)
		}
	})
	if d.BitsLeft() > 0 {
		d.FieldRawLen("extra_unknown", d.BitsLeft())
	}
}

func gzipDecodeMember(d *decode.D) bitio.ReaderAtSeeker {
	memberStart := d.Pos()
	d.FieldRawLen("identification", 2*8, d.AssertBitBuf([]byte("\x1f\x8b")))
	compressionMethod := d.FieldU8("compression_method", compressionMethodNames)
	hasHeaderCRC := false
	hasExtra := false
	hasName := false
	hasComment := false
	// flag bits are numbered from the least significant bit, bit 0 is FTEXT
	d.FieldStruct("flags", func(d *decode.D) {
		d.FieldU3("reserved")
		hasComment = d.FieldBool("comment")
		hasName = d.FieldBool("name")
		hasExtra = d.FieldBool("extra")
		hasHeaderCRC = d.FieldBool("header_crc")
		d.FieldBool("text")
	})
	d.FieldU32("mtime", scalar.UintActualUnixTimeDescription(time.Second, time.RFC3339))
	switch compressionMethod {
	case deflateMethod:
		d.FieldU8("extra_flags", deflateExtraFlagsNames)
	default:
		d.FieldU8("extra_flags")
	}
	d.FieldU8("os", osNames)
	if hasExtra {
		xLen := d.FieldU16("xlen")
		d.FramedFn(int64(xLen)*8, gzipDecodeExtraFields)
	}
	if hasName {
		d.FieldUTF8Null("name")
	}
	if hasComment {
		d.FieldUTF8Null("comment")
	}
	if hasHeaderCRC {
		// the two least significant bytes of the CRC32 of all header bytes before it
		headerCRC32W := crc32.NewIEEE()
		d.CopyBits(headerCRC32W, d.BitBufRange(memberStart, d.Pos()-memberStart))
		d.FieldU16("header_crc", d.UintValidate(uint64(headerCRC32W.Sum32()&0xffff)), scalar.UintHex)
	}

	var rFn func(r io.Reader) io.Reader
	switch compressionMethod {
	case deflateMethod:
		// bitio.NewIOReadSeeker implements io.ByteReader so that deflate don't do own
		// buffering and might read more than needed messing up knowing compressed size
		rFn = func(r io.Reader) io.Reader { return flate.NewReader(r) }
	}

	var uncompressedBR bitio.ReaderAtSeeker
	if rFn != nil {
		var readCompressedSize int64
		var err error
		readCompressedSize, uncompressedBR, err =
			d.FieldReaderRange("uncompressed", d.Pos(), d.BitsLeft(), rFn)
		if err != nil {
			d.IOPanic(err, "uncompressed", "FieldReaderRange")
		}
		d.FieldRawLen("compressed", readCompressedSize)
		crc32W := crc32.NewIEEE()
		// TODO: cleanup clone
		uncompressedSize := d.CopyBits(crc32W, d.CloneReadSeeker(uncompressedBR))
		d.FieldU32("crc32", d.UintValidateBytes(crc32W.Sum(nil)), scalar.UintHex)
		// size modulo 2^32
		d.FieldU32("isize", d.UintValidate(uint64(uncompressedSize)&0xffff_ffff))
	} else {
		d.Fatalf("unknown compression method %d", compressionMethod)
	}

	return uncompressedBR
}

func gzipDecode(d *decode.D) any {
	d.Endian = decode.LittleEndian

	var brs []bitio.ReadAtSeeker
	d.FieldArray("members", func(d *decode.D) {
		for !d.End() {
			var br bitio.ReadAtSeeker
			d.FieldStruct("member", func(d *decode.D) {
				br = gzipDecodeMember(d)
			})
			brs = append(brs, br)
		}
	})

	if len(brs) == 0 {
		d.Fatalf("no members found")
	}

	cbr, err := bitio.NewMultiReader(brs...)
	if err != nil {
		d.IOPanic(err, "members", "NewMultiReader")
	}
	dv, _, _ := d.TryFieldFormatBitBuf("uncompressed", cbr, &probeGroup, format.Probe_In{})
	if dv == nil {
		d.FieldRootBitBuf("uncompressed", cbr)
	}

	return nil
}
