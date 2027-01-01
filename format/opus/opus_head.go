package opus

// https://www.rfc-editor.org/rfc/rfc7845#section-5.1
// https://opus-codec.org/docs/opus_in_isobmff.html section 4.3.2

import (
	"bytes"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

var opusHeadPrefix = []byte("OpusHead")

const mapFamilyAmbisonicsDemixing = 3

// https://www.iana.org/assignments/opus-channel-mapping-families
var mapFamilyMap = scalar.UintMap{
	0:                           {Sym: "mono_stereo", Description: "Mono, L/R stereo"},
	1:                           {Sym: "surround", Description: "1-8 channel surround"},
	2:                           {Sym: "ambisonics", Description: "Ambisonics as individual channels"},
	mapFamilyAmbisonicsDemixing: {Sym: "ambisonics_demixing", Description: "Ambisonics with demixing matrix"},
	255:                         {Sym: "discrete", Description: "Discrete channels"},
}

func init() {
	interp.RegisterFormat(
		format.Opus_Head,
		&decode.Format{
			Description: "Opus identification header",
			DecodeFn:    opusHeadDecode,
		})
}

func opusHeadDecode(d *decode.D) any {
	// the dOps box in mp4 has the same fields but no prefix and is in big endian
	if d.BitsLeft() >= 8*8 && bytes.Equal(d.PeekBytes(8), opusHeadPrefix) {
		d.Endian = decode.LittleEndian
		d.FieldUTF8("prefix", 8)
	}
	d.FieldU8("version")
	channelCount := d.FieldU8("channel_count")
	d.FieldU16("pre_skip")
	d.FieldU32("sample_rate")
	d.FieldQ("output_gain", 7, 8, scalar.FltDescription("dB"))
	mapFamily := d.FieldU8("map_family", mapFamilyMap)
	streamCount := uint64(1)
	if mapFamily != 0 {
		streamCount = d.FieldU8("stream_count")
		coupledCount := d.FieldU8("coupled_count")
		if mapFamily == mapFamilyAmbisonicsDemixing {
			// https://www.rfc-editor.org/rfc/rfc8486#section-3.2
			d.FieldArray("demixing_matrix", func(d *decode.D) {
				for range streamCount + coupledCount {
					d.FieldArray("column", func(d *decode.D) {
						for range channelCount {
							d.FieldQ("coefficient", 0, 15)
						}
					})
				}
			})
		} else {
			d.FieldArray("channel_mappings", func(d *decode.D) {
				for range channelCount {
					d.FieldU8("channel_mapping")
				}
			})
		}
	}

	return format.Opus_Head_Out{StreamCount: int(streamCount)}
}
