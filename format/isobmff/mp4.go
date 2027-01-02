package isobmff

// Tries to decode mp4 and quicktime mov
// Uses naming from ISOBMFF when possible
// ISO/IEC 14496-12
// Quicktime file format https://developer.apple.com/standards/qtff-2001.pdf
// FLAC in ISOBMFF https://github.com/xiph/flac/blob/master/doc/isoflac.txt
// vp9 in ISOBMFF https://www.webmproject.org/vp9/mp4/
// https://developer.apple.com/library/archive/documentation/QuickTime/QTFF/Metadata/Metadata.html#//apple_ref/doc/uid/TP40000939-CH1-SW43

// TODO: validate structure better? trak/stco etc
// TODO: keep track of structure somehow to detect errors
// TODO: ISO-14496 says mp4 mdat can begin and end with original header/trailer (no used?)
// TODO: split into mov and mp4 decoder?
// TODO: split into mp4_box decoder? needs complex in/out args?
// TODO: better probe, find first 2 boxes, should be free,ftyp or mdat?

import (
	"cmp"
	"embed"
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
)

//go:embed mp4.jq
//go:embed mp4.md
var mp4FS embed.FS

var mp4AACFrameGroup decode.Group
var mp4AV1CCRGroup decode.Group
var mp4AV1FrameGroup decode.Group
var mp4AVCAUGroup decode.Group
var mp4AVCDCRGroup decode.Group
var mp4FLACFrameGroup decode.Group
var mp4FLACMetadatablocksGroup decode.Group
var mp4HEVCAUGroup decode.Group
var mp4HEVCDCRGroup decode.Group
var mp4ICCProfileGroup decode.Group
var mp4ID3v2Group decode.Group
var mp4ImageGroup decode.Group
var mp4JP2CGroup decode.Group
var mp4JPEGGroup decode.Group
var mp4MP3FrameGroup decode.Group
var mp4MPEGESGroup decode.Group
var mp4MPEGPESPacketSampleGroup decode.Group
var mp4OpusHeadGroup decode.Group
var mp4OpusPacketFrameGroup decode.Group
var mp4PNGGroup decode.Group
var mp4ProResFrameGroup decode.Group
var mp4ProtobufWidevineGroup decode.Group
var mp4PSSHPlayreadyGroup decode.Group
var mp4VorbisPacketGroup decode.Group
var mp4VP9FrameGroup decode.Group
var mp4VPXCCRGroup decode.Group

func init() {
	interp.RegisterFormat(
		format.MP4,
		&decode.Format{
			Description: "ISOBMFF, QuickTime and similar",
			Groups: []*decode.Group{
				format.Probe,
				format.Image, // avif
			},
			DecodeFn: mp4Decode,
			DefaultInArg: format.MP4_In{
				DecodeSamples:  true,
				AllowTruncated: false,
			},
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.AAC_Frame}, Out: &mp4AACFrameGroup},
				{Groups: []*decode.Group{format.AV1_CCR}, Out: &mp4AV1CCRGroup},
				{Groups: []*decode.Group{format.AV1_Frame}, Out: &mp4AV1FrameGroup},
				{Groups: []*decode.Group{format.AVC_AU}, Out: &mp4AVCAUGroup},
				{Groups: []*decode.Group{format.AVC_DCR}, Out: &mp4AVCDCRGroup},
				{Groups: []*decode.Group{format.FLAC_Frame}, Out: &mp4FLACFrameGroup},
				{Groups: []*decode.Group{format.FLAC_Metadatablocks}, Out: &mp4FLACMetadatablocksGroup},
				{Groups: []*decode.Group{format.HEVC_AU}, Out: &mp4HEVCAUGroup},
				{Groups: []*decode.Group{format.HEVC_DCR}, Out: &mp4HEVCDCRGroup},
				{Groups: []*decode.Group{format.ICC_Profile}, Out: &mp4ICCProfileGroup},
				{Groups: []*decode.Group{format.ID3v2}, Out: &mp4ID3v2Group},
				{Groups: []*decode.Group{format.Image}, Out: &mp4ImageGroup},
				{Groups: []*decode.Group{format.JP2C}, Out: &mp4JP2CGroup},
				{Groups: []*decode.Group{format.JPEG}, Out: &mp4JPEGGroup},
				{Groups: []*decode.Group{format.MP3_Frame}, Out: &mp4MP3FrameGroup},
				{Groups: []*decode.Group{format.MPEG_ES}, Out: &mp4MPEGESGroup},
				{Groups: []*decode.Group{format.MPEG_PES_Packet}, Out: &mp4MPEGPESPacketSampleGroup},
				{Groups: []*decode.Group{format.Opus_Head}, Out: &mp4OpusHeadGroup},
				{Groups: []*decode.Group{format.Opus_Packet}, Out: &mp4OpusPacketFrameGroup},
				{Groups: []*decode.Group{format.PNG}, Out: &mp4PNGGroup},
				{Groups: []*decode.Group{format.Prores_Frame}, Out: &mp4ProResFrameGroup},
				{Groups: []*decode.Group{format.ProtobufWidevine}, Out: &mp4ProtobufWidevineGroup},
				{Groups: []*decode.Group{format.PSSH_Playready}, Out: &mp4PSSHPlayreadyGroup},
				{Groups: []*decode.Group{format.Vorbis_Packet}, Out: &mp4VorbisPacketGroup},
				{Groups: []*decode.Group{format.VP9_Frame}, Out: &mp4VP9FrameGroup},
				{Groups: []*decode.Group{format.VPX_CCR}, Out: &mp4VPXCCRGroup},
			},
		})
	interp.RegisterFS(mp4FS)
}

type sampleDescription struct {
	dataFormat          string
	originalFormat      string
	protected           bool // has a sinf box
	defaultNotEncrypted bool // from tenc
}

// encrypted is true if samples are encrypted by default. sinf boxes can be in any order so
// should be used after all boxes have been decoded.
func (sd sampleDescription) encrypted() bool {
	return sd.protected && !sd.defaultNotEncrypted
}

type stscEntry struct {
	firstChunk      int
	samplesPerChunk int
}

type stszEntry struct {
	size  int64
	count int
}

type tkhdBox struct {
	trackID int
}

type hdlrBox struct {
	subType string
}

type stsdBox struct {
	sampleDescriptions []sampleDescription
	numAudioChannels   uint64
}

type stscBox struct {
	entries []stscEntry
}

type stszBox struct {
	entries []stszEntry
}

type stcoBox struct {
	entries []int64
}

type drefBox struct {
	url string
}

type tencBox struct {
	defaultIVSize int
}

// Fragmented MP4 boxes
type tfhdBox struct {
	trackID                       int
	baseDataOffsetPresent         bool
	baseDataOffset                int64
	defaultSampleSize             int64
	defaultSampleDescriptionIndex int
}

type trunBox struct {
	dataOffset  int64
	sampleSizes []int64
}

type sencBox struct {
	entries []struct{}
}

type moofBox struct {
	offset int64
}

type ftypBox struct {
	majorBrand string
}

type avcCBox struct {
	formatInArg format.AVC_AU_In
}

type hvcCBox struct {
	formatInArg format.HEVC_AU_In
}

type dfLaBox struct {
	formatInArg format.FLAC_Frame_In
}

type dOpsBox struct {
	formatInArg format.Opus_Packet_In
}

type esdsBox struct {
	formatInArg format.AAC_Frame_In
	objectType  int
}

type frmaBox struct {
	originalFormat string
}

type trackCollected struct {
	trackID int
	trak    *box
	order   int
	trafs   []*box
}

func stblFindFormatInArg(n *box) any {
	if v := findData[*avcCBox](n, ">>avcC"); v != nil {
		return v.formatInArg
	}
	if v := findData[*hvcCBox](n, ">>hvcC"); v != nil {
		return v.formatInArg
	}
	if v := findData[*dfLaBox](n, ">>dfLa"); v != nil {
		return v.formatInArg
	}
	if v := findData[*dOpsBox](n, ">>dOps"); v != nil {
		return v.formatInArg
	}
	if v := findData[*esdsBox](n, ">>esds"); v != nil {
		return v.formatInArg
	}
	return nil
}

func stblFindObjectType(n *box) int {
	if v := findData[*esdsBox](n, ">>esds"); v != nil {
		return v.objectType
	}
	return 0
}

// currentSampleDescription is the sample description being decoded, nil if not inside a stsd box
func currentSampleDescription(n *box) *sampleDescription {
	sb := findData[*stsdBox](n, "<<stsd")
	if sb == nil || len(sb.sampleDescriptions) == 0 {
		return nil
	}
	return &sb.sampleDescriptions[len(sb.sampleDescriptions)-1]
}

// findTenc finds track encryption for current box in a trak or traf, nil if not found
func findTenc(ctx *decodeContext) *tencBox {
	if tc := findData[*tencBox](ctx.current, "<<trak/>>tenc"); tc != nil {
		return tc
	}
	tfhd := findData[*tfhdBox](ctx.current, "<<traf/tfhd")
	if tfhd == nil {
		return nil
	}
	for trak := range ctx.root.findAll("moov/trak") {
		if tkhd := findData[*tkhdBox](trak, "tkhd"); tkhd != nil && tkhd.trackID == tfhd.trackID {
			return findData[*tencBox](trak, ">>tenc")
		}
	}
	return nil
}

// guessSencIVSize finds the iv size that makes the senc entries use all of the data, 0 if none does
func guessSencIVSize(bs []byte, sampleCount uint64, hasSubSamples bool) int {
	for _, ivSize := range []int{8, 16} {
		pos := 0
		for i := uint64(0); i < sampleCount && pos <= len(bs); i++ {
			pos += ivSize
			if hasSubSamples {
				if pos+2 > len(bs) {
					pos = len(bs) + 1
					break
				}
				pos += 2 + int(binary.BigEndian.Uint16(bs[pos:]))*6
			}
		}
		if pos == len(bs) {
			return ivSize
		}
	}
	return 0
}

func findMajorBrand(root *box) string {
	if fb := findData[*ftypBox](root, "ftyp"); fb != nil {
		return fb.majorBrand
	}
	if fb := findData[*ftypBox](root, "styp"); fb != nil {
		return fb.majorBrand
	}
	return ""
}

type trafData struct {
	moofOffset int64
	tfhd       *tfhdBox
	truns      []*trunBox
	sencs      []*sencBox
}

func trafSampleData(tn *box) *trafData {
	td := &trafData{}
	if mb := findData[*moofBox](tn, "<moof"); mb != nil {
		td.moofOffset = mb.offset
	}
	if tb := findData[*tfhdBox](tn, "tfhd"); tb != nil {
		td.tfhd = tb
	}
	td.truns = slices.Collect(findAllData[*trunBox](tn, "trun"))
	td.sencs = slices.Collect(findAllData[*sencBox](tn, "senc"))
	return td
}

func mp4Tracks(d *decode.D, mi format.MP4_In, traks, moofs []*box) {
	var tracksCollected []*trackCollected
	tracksCollectedSeen := map[int]*trackCollected{}

	// TODO: error on dup id or mixing fragmend and non-fragmented?

	for i, tn := range traks {
		trackID := 0
		if tb := findData[*tkhdBox](tn, "tkhd"); tb != nil {
			trackID = tb.trackID
		}
		tc := &trackCollected{
			trackID: trackID,
			order:   i,
			trak:    tn,
		}
		tracksCollectedSeen[trackID] = tc
		tracksCollected = append(tracksCollected, tc)
	}

	for _, moof := range moofs {
		for traf := range moof.findAll("traf") {
			trackID := 0
			if tb := findData[*tfhdBox](traf, "tfhd"); tb != nil {
				trackID = tb.trackID
			}
			tc, ok := tracksCollectedSeen[trackID]
			if !ok {
				tc = &trackCollected{
					trackID: trackID,
					order:   len(tracksCollected),
				}
				tracksCollectedSeen[trackID] = tc
				tracksCollected = append(tracksCollected, tc)
			}
			tc.trafs = append(tc.trafs, traf)
		}
	}

	slices.SortStableFunc(tracksCollected, func(a, b *trackCollected) int {
		if r := cmp.Compare(a.trackID, b.trackID); r != 0 {
			return r
		}
		return cmp.Compare(a.order, b.order)
	})

	d.FieldArray("tracks", func(d *decode.D) {
		for _, tc := range tracksCollected {
			decodeSampleRange := func(d *decode.D, objectType int, decodeSample bool, dataFormat string, name string, firstBit int64, nBits int64, inArg any) {
				d.RangeFn(firstBit, nBits, func(d *decode.D) {
					if !decodeSample {
						d.FieldRawLen(name, d.BitsLeft())
						return
					}

					switch {
					case dataFormat == "fLaC":
						d.FieldFormatLen(name, nBits, &mp4FLACFrameGroup, inArg)
					case dataFormat == "Opus":
						d.FieldFormatOrRawLen(name, nBits, &mp4OpusPacketFrameGroup, inArg)
					case dataFormat == "vp09":
						d.FieldFormatLen(name, nBits, &mp4VP9FrameGroup, inArg)
					case dataFormat == "avc1":
						d.FieldFormatLen(name, nBits, &mp4AVCAUGroup, inArg)
					case dataFormat == "hev1",
						dataFormat == "hvc1":
						d.FieldFormatLen(name, nBits, &mp4HEVCAUGroup, inArg)
					case dataFormat == "av01":
						d.FieldFormatLen(name, nBits, &mp4AV1FrameGroup, inArg)
					case dataFormat == "mp4a" && objectType == format.MPEGObjectTypeMP3:
						d.FieldFormatLen(name, nBits, &mp4MP3FrameGroup, inArg)
					case dataFormat == "mp4a" && objectType == format.MPEGObjectTypeAAC:
						d.FieldFormatLen(name, nBits, &mp4AACFrameGroup, inArg)
					case dataFormat == "mp4a" && objectType == format.MPEGObjectTypeVORBIS:
						d.FieldFormatLen(name, nBits, &mp4VorbisPacketGroup, inArg)
					case dataFormat == "mp4v" && objectType == format.MPEGObjectTypeMPEG2VideoMain:
						d.FieldFormatLen(name, nBits, &mp4MPEGPESPacketSampleGroup, inArg)
					case dataFormat == "mp4v" && objectType == format.MPEGObjectTypeMJPEG:
						d.FieldFormatLen(name, nBits, &mp4JPEGGroup, inArg)
					case dataFormat == "mp4v" && objectType == format.MPEGObjectTypePNG:
						d.FieldFormatLen(name, nBits, &mp4PNGGroup, inArg)
					case dataFormat == "jpeg":
						d.FieldFormatLen(name, nBits, &mp4JPEGGroup, inArg)
					case dataFormat == "apch",
						dataFormat == "apcn",
						dataFormat == "scpa",
						dataFormat == "apco",
						dataFormat == "ap4h":
						d.FieldFormatLen(name, nBits, &mp4ProResFrameGroup, inArg)
					default:
						d.FieldRawLen(name, d.BitsLeft())
					}
				})
			}

			d.FieldStruct("track", func(d *decode.D) {
				tn := tc.trak

				d.FieldSynUint("id", uint64(tc.trackID))

				var stblBox *box
				if tn != nil {
					stblBox = tn.find("mdia/minf/stbl")
				}

				trackSDDataFormat := "unknown"
				trackSDEncrypted := false
				sampleDescriptions := []sampleDescription(nil)
				var formatInArg any
				objectType := 0
				if stblBox != nil {
					if sb := findData[*stsdBox](stblBox, "stsd"); sb != nil {
						sampleDescriptions = sb.sampleDescriptions
					}
					formatInArg = stblFindFormatInArg(stblBox)
					objectType = stblFindObjectType(stblBox)
				}

				if len(sampleDescriptions) > 0 {
					sd := sampleDescriptions[0]
					trackSDDataFormat = sd.dataFormat
					trackSDEncrypted = sd.encrypted()
					if sd.originalFormat != "" {
						trackSDDataFormat = sd.originalFormat
					}
				}
				d.FieldSynStr("data_format", trackSDDataFormat, dataFormatNames)

				if db := findData[*drefBox](tn, "minf/dinf/dref"); db != nil && db.url != "" {
					d.FieldSynStr("data_reference_url", db.url)
					return
				}

				switch trackSDDataFormat {
				case "lpcm",
					"ipcm",
					"raw ",
					"twos",
					"sowt",
					"in24",
					"in32",
					"fl23",
					"fl64",
					"alaw",
					"ulaw":
					// TODO: treat raw samples format differently, a bit too much to have one field per sample.
					// maybe in some future fq could have smart array fields
					return
				}

				if mi.SkipSamples {
					return
				}

				d.FieldArray("samples", func(d *decode.D) {
					stsz := findData[*stszBox](stblBox, "stsz")
					if stsz == nil {
						stsz = findData[*stszBox](stblBox, "stz2")
					}
					stsc := findData[*stscBox](stblBox, "stsc")
					stco := findData[*stcoBox](stblBox, "stco")
					if stco == nil {
						stco = findData[*stcoBox](stblBox, "co64")
					}

					if stblBox != nil && stsz != nil && stsc != nil && stco != nil {
						stszEntries := stsz.entries
						stscEntries := stsc.entries
						stcoEntries := stco.entries

						if len(stszEntries) > 0 && len(stscEntries) > 0 && len(stcoEntries) > 0 {
							stszIndex := 0
							stszEntryNr := 0
							sampleNr := 0
							stscIndex := 0
							stscEntryNr := 0
							stcoIndex := 0

							stszEntry := stszEntries[stszIndex]
							stscEntry := stscEntries[stscIndex]
							sampleOffset := stcoEntries[stcoIndex]

							logStrFn := func() string {
								return fmt.Sprintf("%d: %s: nr=%d: stsz[%d/%d] nr=%d %#v stsc[%d/%d] nr=%d %#v stco[%d/%d]=%d \n",
									tc.trackID,
									trackSDDataFormat,
									sampleNr,
									stszIndex, len(stszEntries), stszEntryNr, stszEntry,
									stscIndex, len(stscEntries), stscEntryNr, stscEntry,
									stcoIndex, len(stcoEntries), sampleOffset,
								)
							}

							for stszIndex < len(stszEntries) {
								if stszEntryNr >= stszEntry.count {
									stszIndex++
									if stszIndex >= len(stszEntries) {
										break
									}

									stszEntry = stszEntries[stszIndex]
									stszEntryNr = 0
								}

								if stscEntryNr >= stscEntry.samplesPerChunk {
									stscEntryNr = 0
									stcoIndex++
									if stcoIndex >= len(stcoEntries) {
										d.Fatalf("outside stco: %s", logStrFn())
									}
									sampleOffset = stcoEntries[stcoIndex]

									if stscIndex < len(stscEntries)-1 && stcoIndex >= stscEntries[stscIndex+1].firstChunk-1 {
										stscIndex++
										if stscIndex >= len(stscEntries) {
											d.Fatalf("outside stsc: %s", logStrFn())
										}
										stscEntry = stscEntries[stscIndex]
									}
								}

								decodeSampleRange(d, objectType, mi.DecodeSamples && !trackSDEncrypted, trackSDDataFormat, "sample", sampleOffset*8, stszEntry.size*8, formatInArg)

								sampleOffset += stszEntry.size
								stscEntryNr++
								stszEntryNr++
								sampleNr++
							}
						}
					}

					sampleNr := 0

					for _, traf := range tc.trafs {
						td := trafSampleData(traf)
						for trunNr, tr := range td.truns {
							var sencEntries []struct{}
							if trunNr < len(td.sencs) {
								sencEntries = td.sencs[trunNr].entries
							}
							// ISO 14496-12 8.8.7: base offset for sample data
							// if base_data_offset_present: use base_data_offset from tfhd
							// if default_base_is_moof (or no flag): use moof offset
							var sampleOffset int64
							if td.tfhd != nil && td.tfhd.baseDataOffsetPresent {
								sampleOffset = td.tfhd.baseDataOffset + tr.dataOffset
							} else {
								sampleOffset = td.moofOffset + tr.dataOffset
							}

							for trunSampleNr, sz := range tr.sampleSizes {
								dataFormat := trackSDDataFormat
								encrypted := trackSDEncrypted
								if td.tfhd != nil && td.tfhd.defaultSampleDescriptionIndex != 0 && td.tfhd.defaultSampleDescriptionIndex-1 < len(sampleDescriptions) {
									sd := sampleDescriptions[td.tfhd.defaultSampleDescriptionIndex-1]
									dataFormat = sd.dataFormat
									encrypted = sd.encrypted()
									if sd.originalFormat != "" {
										dataFormat = sd.originalFormat
									}
								}

								decodeSample := mi.DecodeSamples && !encrypted
								if trunSampleNr < len(sencEntries) {
									// TODO: encrypted
									decodeSample = false
								}

								decodeSampleRange(d, objectType, decodeSample, dataFormat, "sample", sampleOffset*8, sz*8, formatInArg)

								sampleOffset += sz
								sampleNr++
							}
						}
					}
				})
			})
		}
	})
}

func mp4Decode(d *decode.D) any {
	var mi format.MP4_In
	d.ArgAs(&mi)

	ctx := isobmffDecode(d, mi.AllowTruncated, []string{
		"isom", // iso media (mp4ish)
		"isml",
		"qt",   // quicktime mov
		"jp2",  // JPEG 2000
		"mp41", // MP4 v1
		"mp42", // MP4 v2
		"msdh", // media segment general format (CMAF)
		"msix", // media segment indexed format (CMAF)
		"iso5", // ISO file format (used in CMAF)
		"iso6", // ISO file format (used in CMAF)
	})

	traks := slices.Collect(ctx.root.findAll("moov/trak"))
	moofs := slices.Collect(ctx.root.findAll("moof"))
	if len(traks) > 0 || len(moofs) > 0 {
		mp4Tracks(d, mi, traks, moofs)
	}

	return nil
}
