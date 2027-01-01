package opus

// https://tools.ietf.org/html/rfc7845
// https://tools.ietf.org/html/rfc6716#section-3

import (
	"bytes"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
)

var vorbisComment decode.Group
var opusHead decode.Group

func init() {
	interp.RegisterFormat(
		format.Opus_Packet,
		&decode.Format{
			Description: "Opus packet",
			DecodeFn:    opusDecode,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.Vorbis_Comment}, Out: &vorbisComment},
				{Groups: []*decode.Group{format.Opus_Head}, Out: &opusHead},
			},
		})
}

func opusDecode(d *decode.D) any {
	d.Endian = decode.LittleEndian

	opi := format.Opus_Packet_In{StreamCount: 1}
	d.ArgAs(&opi)

	var prefix []byte
	if d.BitsLeft() >= 8*8 {
		prefix = d.PeekBytes(8)
	}
	switch {
	case bytes.Equal(prefix, opusHeadPrefix):
		d.FieldSynStr("type", "head")
		opusHeadOut, ok := d.Format(&opusHead, nil).(format.Opus_Head_Out)
		if !ok {
			panic("expected OpusHeadOut")
		}
		return format.Opus_Packet_Out(opusHeadOut)
	case bytes.Equal(prefix, []byte("OpusTags")):
		d.FieldSynStr("type", "tags")
		d.FieldUTF8("prefix", 8)
		d.FieldFormat("comment", &vorbisComment, nil)
	default:
		d.FieldSynStr("type", "audio")
		if opi.StreamCount > 1 {
			// all streams except the last are self-delimited
			d.FieldArray("streams", func(d *decode.D) {
				for i := range opi.StreamCount {
					d.FieldStruct("stream", func(d *decode.D) {
						decodeFrames(d, i < opi.StreamCount-1)
					})
				}
			})
		} else {
			decodeFrames(d, false)
		}
	}

	return nil
}

var tocConfigurations = map[uint64]struct {
	mode      string
	bandwidth string
	frameSize float64
}{
	0:  {"silk_only", "nb", 10},
	1:  {"silk_only", "nb", 20},
	2:  {"silk_only", "nb", 40},
	3:  {"silk_only", "nb", 60},
	4:  {"silk_only", "mb", 10},
	5:  {"silk_only", "mb", 20},
	6:  {"silk_only", "mb", 40},
	7:  {"silk_only", "mb", 60},
	8:  {"silk_only", "wb", 10},
	9:  {"silk_only", "wb", 20},
	10: {"silk_only", "wb", 40},
	11: {"silk_only", "wb", 60},
	12: {"hybrid", "swb", 10},
	13: {"hybrid", "swb", 20},
	14: {"hybrid", "fb", 10},
	15: {"hybrid", "fb", 20},
	16: {"celt_only", "nb", 2.5},
	17: {"celt_only", "nb", 5},
	18: {"celt_only", "nb", 10},
	19: {"celt_only", "nb", 20},
	20: {"celt_only", "wb", 2.5},
	21: {"celt_only", "wb", 5},
	22: {"celt_only", "wb", 10},
	23: {"celt_only", "wb", 20},
	24: {"celt_only", "swb", 2.5},
	25: {"celt_only", "swb", 5},
	26: {"celt_only", "swb", 10},
	27: {"celt_only", "swb", 20},
	28: {"celt_only", "fb", 2.5},
	29: {"celt_only", "fb", 5},
	30: {"celt_only", "fb", 10},
	31: {"celt_only", "fb", 20},
}

const (
	framesOne = iota
	framesTwoEqual
	framesTwoDifferent
	framesArbitrary
)

var framesPerPacketConfigs = map[uint64]struct {
	frames uint64
	mode   string
}{
	framesOne:          {1, "1 frame"},
	framesTwoEqual:     {2, "2 frames, equal size"},
	framesTwoDifferent: {2, "2 frames, different size"},
	framesArbitrary:    {0, "arbitrary number of frames"},
}

func decodeTOC(d *decode.D) uint64 {
	var framesPerPacket uint64
	d.FieldStruct("toc", func(d *decode.D) {
		d.FieldStruct("config", func(d *decode.D) {
			n := d.FieldU5("config")
			config := tocConfigurations[n]
			d.FieldSynStr("mode", config.mode)
			d.FieldSynStr("bandwidth", config.bandwidth)
			d.FieldSynFlt("frame_size", config.frameSize)
		})
		d.FieldBool("stereo")
		d.FieldStruct("frames_per_packet", func(d *decode.D) {
			framesPerPacket = d.FieldU2("config")
			config := framesPerPacketConfigs[framesPerPacket]
			d.FieldSynUint("frames", config.frames)
			d.FieldSynStr("mode", config.mode)
		})
	})
	return framesPerPacket
}

// https://www.rfc-editor.org/rfc/rfc6716#section-3.2.1
func decodeFrameLength(d *decode.D) uint64 {
	n := d.U8()
	if n >= 252 {
		n += d.U8() * 4
	}
	return n
}

// https://www.rfc-editor.org/rfc/rfc6716#section-3.2.5
func decodePaddingLength(d *decode.D) uint64 {
	length := uint64(0)
	for {
		n := d.U8()
		if n < 255 {
			return length + n
		}
		// 255 is 254 bytes of padding and one more length byte
		length += 254
	}
}

// decodeFrames decodes the packet of one stream. A self-delimited one also has the
// length that is otherwise given by the end of the packet.
// https://www.rfc-editor.org/rfc/rfc6716#section-3.2
// https://www.rfc-editor.org/rfc/rfc6716#appendix-B
func decodeFrames(d *decode.D, selfDelimited bool) {
	frameCount := uint64(1)
	equalSize := true
	paddingLength := uint64(0)

	switch decodeTOC(d) {
	case framesOne:
	case framesTwoEqual:
		frameCount = 2
	case framesTwoDifferent:
		frameCount = 2
		equalSize = false
	case framesArbitrary:
		equalSize = !d.FieldBool("vbr")
		hasPadding := d.FieldBool("has_padding")
		frameCount = d.FieldU6("frame_count", d.UintAssertRange(1, 48))
		if hasPadding {
			paddingLength = d.FieldUintFn("padding_length", decodePaddingLength)
		}
	}

	// lengths that are in the packet, the rest is given by what is left
	lengthCount := frameCount - 1
	if equalSize {
		lengthCount = 0
	}
	if selfDelimited {
		lengthCount++
	}
	var lengths []uint64
	lengthsSum := uint64(0)
	if lengthCount > 0 {
		d.FieldArray("frame_lengths", func(d *decode.D) {
			for range lengthCount {
				n := d.FieldUintFn("frame_length", decodeFrameLength)
				lengths = append(lengths, n)
				lengthsSum += n
			}
		})
	}

	if !selfDelimited {
		left := uint64(d.BitsLeft() / 8)
		if paddingLength+lengthsSum > left {
			d.Fatalf("padding and frames are %d bytes but only %d are left", paddingLength+lengthsSum, left)
		}
		left -= paddingLength + lengthsSum
		if equalSize {
			if left%frameCount != 0 {
				d.Fatalf("%d bytes can't be divided into %d frames of equal size", left, frameCount)
			}
			left /= frameCount
		}
		lengths = append(lengths, left)
	}

	d.FieldArray("frames", func(d *decode.D) {
		for i := range frameCount {
			length := lengths[0]
			if !equalSize {
				length = lengths[i]
			}
			d.FieldRawLen("frame", int64(length)*8)
		}
	})
	if paddingLength > 0 {
		d.FieldRawLen("padding", int64(paddingLength)*8)
	}
}
