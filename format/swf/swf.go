package swf

// https://open-flash.github.io/mirrors/swf-spec-19.pdf

import (
	"compress/zlib"
	"embed"
	"io"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

//go:embed swf.md
var swfFS embed.FS

var probeGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.SWF,
		&decode.Format{
			Description: "Adobe Flash SWF",
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    decodeSWF,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.Probe}, Out: &probeGroup},
			},
		})
	interp.RegisterFS(swfFS)
}

const (
	signatureUncompressed = "FWS"
	signatureZlib         = "CWS"
	signatureLZMA         = "ZWS"
)

var signatureDescriptions = scalar.StrMapDescription{
	signatureUncompressed: "Uncompressed",
	signatureZlib:         "zlib compressed",
	signatureLZMA:         "LZMA compressed",
}

const (
	tagEnd                = 0
	tagSetBackgroundColor = 9
	tagDefineBitsJPEG2    = 21
	tagDefineSprite       = 39
	tagFrameLabel         = 43
	tagExportAssets       = 56
	tagFileAttributes     = 69
	tagSymbolClass        = 76
	tagMetadata           = 77
	tagDefineBinaryData   = 87
)

var tagNames = scalar.UintMapSymStr{
	tagEnd:                "end",
	1:                     "show_frame",
	2:                     "define_shape",
	4:                     "place_object",
	5:                     "remove_object",
	6:                     "define_bits",
	7:                     "define_button",
	8:                     "jpeg_tables",
	tagSetBackgroundColor: "set_background_color",
	10:                    "define_font",
	11:                    "define_text",
	12:                    "do_action",
	13:                    "define_font_info",
	14:                    "define_sound",
	15:                    "start_sound",
	17:                    "define_button_sound",
	18:                    "sound_stream_head",
	19:                    "sound_stream_block",
	20:                    "define_bits_lossless",
	tagDefineBitsJPEG2:    "define_bits_jpeg2",
	22:                    "define_shape2",
	23:                    "define_button_cxform",
	24:                    "protect",
	26:                    "place_object2",
	28:                    "remove_object2",
	32:                    "define_shape3",
	33:                    "define_text2",
	34:                    "define_button2",
	35:                    "define_bits_jpeg3",
	36:                    "define_bits_lossless2",
	37:                    "define_edit_text",
	tagDefineSprite:       "define_sprite",
	tagFrameLabel:         "frame_label",
	45:                    "sound_stream_head2",
	46:                    "define_morph_shape",
	48:                    "define_font2",
	tagExportAssets:       "export_assets",
	57:                    "import_assets",
	58:                    "enable_debugger",
	59:                    "do_init_action",
	60:                    "define_video_stream",
	61:                    "video_frame",
	62:                    "define_font_info2",
	64:                    "enable_debugger2",
	65:                    "script_limits",
	66:                    "set_tab_index",
	tagFileAttributes:     "file_attributes",
	70:                    "place_object3",
	71:                    "import_assets2",
	73:                    "define_font_align_zones",
	74:                    "csm_text_settings",
	75:                    "define_font3",
	tagSymbolClass:        "symbol_class",
	tagMetadata:           "metadata",
	78:                    "define_scaling_grid",
	82:                    "do_abc",
	83:                    "define_shape4",
	84:                    "define_morph_shape2",
	86:                    "define_scene_and_frame_label_data",
	tagDefineBinaryData:   "define_binary_data",
	88:                    "define_font_name",
	89:                    "start_sound2",
	90:                    "define_bits_jpeg4",
	91:                    "define_font4",
	93:                    "enable_telemetry",
}

// coordinates are in twips, 1/20 of a pixel
func decodeRect(d *decode.D) {
	// bit values are big-endian, unlike the rest of the file
	d.Endian = decode.BigEndian
	nBits := int(d.FieldU5("nbits"))
	d.FieldS("x_min", nBits)
	d.FieldS("x_max", nBits)
	d.FieldS("y_min", nBits)
	d.FieldS("y_max", nBits)
	if n := d.ByteAlignBits(); n > 0 {
		d.FieldU("padding", n)
	}
}

func decodeSymbols(d *decode.D) {
	count := d.FieldU16("count")
	d.FieldArray("symbols", func(d *decode.D) {
		for range count {
			d.FieldStruct("symbol", func(d *decode.D) {
				d.FieldU16("character_id")
				d.FieldUTF8Null("name")
			})
		}
	})
}

func decodeTags(d *decode.D) {
	d.FieldArray("tags", func(d *decode.D) {
		for !d.End() {
			var code uint64
			d.FieldStruct("tag", func(d *decode.D) {
				// little-endian uint16 with code in the 10 high bits and length in the 6 low bits
				codeAndLength := d.FieldU16("code_and_length", scalar.UintHex)
				code = codeAndLength >> 6
				length := int64(codeAndLength & 0x3f)
				d.FieldSynUint("code", code, tagNames)
				if length == 0x3f {
					length = d.FieldS32("length")
					if length < 0 {
						d.Fatalf("negative tag length %d", length)
					}
				} else {
					d.FieldSynSint("length", length)
				}
				if length > 0 {
					d.FramedFn(length*8, func(d *decode.D) { decodeTagData(d, code) })
				}
			})
			if code == tagEnd {
				break
			}
		}
	})
}

func decodeTagData(d *decode.D, code uint64) {
	switch code {
	case tagSetBackgroundColor:
		d.FieldU8("red")
		d.FieldU8("green")
		d.FieldU8("blue")
	case tagDefineBitsJPEG2:
		d.FieldU16("character_id")
		d.FieldFormatOrRawLen("data", d.BitsLeft(), &probeGroup, format.Probe_In{})
	case tagDefineSprite:
		d.FieldU16("sprite_id")
		d.FieldU16("frame_count")
		decodeTags(d)
	case tagFrameLabel:
		d.FieldUTF8Null("name")
	case tagExportAssets, tagSymbolClass:
		decodeSymbols(d)
	case tagFileAttributes:
		d.FieldU1("reserved0")
		d.FieldBool("use_direct_blit")
		d.FieldBool("use_gpu")
		d.FieldBool("has_metadata")
		d.FieldBool("action_script3")
		d.FieldU2("reserved1")
		d.FieldBool("use_network")
		d.FieldU24("reserved2")
	case tagMetadata:
		d.FieldUTF8Null("metadata")
	case tagDefineBinaryData:
		d.FieldU16("character_id")
		d.FieldU32("reserved")
		d.FieldFormatOrRawLen("data", d.BitsLeft(), &probeGroup, format.Probe_In{})
	default:
		d.FieldRawLen("data", d.BitsLeft())
	}
	if d.BitsLeft() > 0 {
		d.FieldRawLen("unknown", d.BitsLeft())
	}
}

func decodeBody(d *decode.D) {
	d.Endian = decode.LittleEndian
	d.FieldStruct("frame_size", decodeRect)
	d.FieldFP16("frame_rate")
	d.FieldU16("frame_count")
	decodeTags(d)
}

func decodeSWF(d *decode.D) any {
	d.Endian = decode.LittleEndian

	signature := d.FieldUTF8("signature", 3, d.StrAssert(signatureUncompressed, signatureZlib, signatureLZMA), signatureDescriptions)
	d.FieldU8("version")
	// length of the whole file when uncompressed, including this header
	d.FieldU32("file_length")

	switch signature {
	case signatureUncompressed:
		d.FieldStruct("body", decodeBody)
	case signatureZlib:
		readCompressedSize, _, _, _ := d.FieldReaderRangeFormat("body", d.Pos(), d.BitsLeft(),
			func(r io.Reader) io.Reader {
				zr, err := zlib.NewReader(r)
				if err != nil {
					d.IOPanic(err, "body", "zlib.NewReader")
				}
				return zr
			},
			decode.FormatFn(func(d *decode.D) any {
				decodeBody(d)
				return nil
			}), nil)
		d.FieldRawLen("compressed", readCompressedSize)
	case signatureLZMA:
		compressedLength := d.FieldU32("compressed_length")
		d.FieldRawLen("lzma_properties", 5*8)
		// TODO: uncompress, there is no LZMA decoder in the go standard library
		d.FieldRawLen("compressed", int64(compressedLength)*8)
	}

	return nil
}
