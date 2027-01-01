package flac

// TODO: 24 bit picture length truncate warning

import (
	"fmt"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

var flacStreaminfoFormat decode.Group
var flacPicture decode.Group
var vorbisCommentFormat decode.Group

func init() {
	interp.RegisterFormat(
		format.FLAC_Metadatablock,
		&decode.Format{
			Description: "FLAC metadatablock",
			DecodeFn:    metadatablockDecode,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.FLAC_Streaminfo}, Out: &flacStreaminfoFormat},
				{Groups: []*decode.Group{format.FLAC_Picture}, Out: &flacPicture},
				{Groups: []*decode.Group{format.Vorbis_Comment}, Out: &vorbisCommentFormat},
			},
		})
}

const (
	MetadataBlockStreaminfo    = 0
	MetadataBlockPadding       = 1
	MetadataBlockApplication   = 2
	MetadataBlockSeektable     = 3
	MetadataBlockVorbisComment = 4
	MetadataBlockCuesheet      = 5
	MetadataBlockPicture       = 6
)

var metadataBlockNames = scalar.UintMapSymStr{
	MetadataBlockStreaminfo:    "streaminfo",
	MetadataBlockPadding:       "padding",
	MetadataBlockApplication:   "application",
	MetadataBlockSeektable:     "seektable",
	MetadataBlockVorbisComment: "vorbis_comment",
	MetadataBlockCuesheet:      "cuesheet",
	MetadataBlockPicture:       "picture",
}

// https://www.rfc-editor.org/rfc/rfc9639.html#name-cuesheet
func cuesheetDecode(d *decode.D) {
	d.FieldUTF8NullFixedLen("media_catalog_number", 128)
	d.FieldU64("lead_in_samples")
	d.FieldBool("cdda")
	d.FieldRawLen("reserved", 7+258*8, d.BitBufIsZero())
	trackCount := d.FieldU8("track_count")
	d.FieldArray("tracks", func(d *decode.D) {
		for range trackCount {
			d.FieldStruct("track", func(d *decode.D) {
				d.FieldU64("offset")
				d.FieldU8("number", scalar.UintMapDescription{
					170: "Lead-out (CD-DA)",
					255: "Lead-out",
				})
				d.FieldUTF8NullFixedLen("isrc", 12)
				d.FieldU1("type", scalar.UintMapSymStr{
					0: "audio",
					1: "non_audio",
				})
				d.FieldBool("pre_emphasis")
				d.FieldRawLen("reserved", 6+13*8, d.BitBufIsZero())
				indexCount := d.FieldU8("index_count")
				d.FieldArray("indexes", func(d *decode.D) {
					for range indexCount {
						d.FieldStruct("index", func(d *decode.D) {
							d.FieldU64("offset", scalar.UintDescription("Relative to track offset"))
							d.FieldU8("number")
							d.FieldRawLen("reserved", 3*8, d.BitBufIsZero())
						})
					}
				})
			})
		}
	})
}

func metadatablockDecode(d *decode.D) any {
	var hasStreamInfo bool
	var streamInfo format.FLAC_Stream_Info

	isLastBlock := d.FieldBool("last_block")
	typ := d.FieldU7("type", metadataBlockNames)
	length := d.FieldU24("length")

	switch typ {
	case MetadataBlockStreaminfo:
		flacStreaminfoOut, ok := d.Format(&flacStreaminfoFormat, nil).(format.FLAC_Streaminfo_Out)
		if !ok {
			panic(fmt.Sprintf("expected FlacStreaminfoOut, got %#+v", flacStreaminfoOut))
		}
		hasStreamInfo = true
		streamInfo = flacStreaminfoOut.StreamInfo
	case MetadataBlockVorbisComment:
		d.FieldFormatLen("comment", int64(length*8), &vorbisCommentFormat, nil)
	case MetadataBlockPicture:
		d.FieldFormatLen("picture", int64(length*8), &flacPicture, nil)
	case MetadataBlockSeektable:
		seektableCount := length / 18
		d.FieldArray("seekpoints", func(d *decode.D) {
			for i := uint64(0); i < seektableCount; i++ {
				d.FieldStruct("seekpoint", func(d *decode.D) {
					d.FieldU64("sample_number", scalar.UintMap{
						0xffff_ffff_ffff_ffff: {Description: "Placeholder"},
					})
					d.FieldU64("offset")
					d.FieldU16("number_of_samples")
				})
			}
		})
	case MetadataBlockCuesheet:
		d.FramedFn(int64(length*8), cuesheetDecode)
	case MetadataBlockApplication:
		d.FieldUTF8("id", 4)
		d.FieldRawLen("data", int64((length-4)*8))
	default:
		d.FieldRawLen("data", int64(length*8))
	}

	return format.FLAC_Metadatablock_Out{
		IsLastBlock:   isLastBlock,
		HasStreamInfo: hasStreamInfo,
		StreamInfo:    streamInfo,
	}
}
