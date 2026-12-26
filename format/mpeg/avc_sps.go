package mpeg

import (
	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

func init() {
	interp.RegisterFormat(
		format.AVC_SPS,
		&decode.Format{
			Description: "H.264/AVC Sequence Parameter Set",
			DecodeFn:    avcSPSDecode,
		})
}

var avcVideoFormatMap = scalar.UintMapSymStr{
	0: "component",
	1: "pal",
	2: "ntsc",
	3: "secam",
	4: "mac",
	5: "unspecified",
	6: "reserved",
	7: "reserved",
}

var avcAspectRatioIdcMap = scalar.UintMapSymStr{
	0:  "unspecified",
	1:  "1:1",
	2:  "12:11",
	3:  "10:11",
	4:  "16:11",
	5:  "40:33",
	6:  "24:11",
	7:  "20:11",
	8:  "32:11",
	9:  "80:33",
	10: "18:11",
	11: "15:11",
	12: "64:33",
	13: "160:99",
	14: "4:3",
	15: "3:2",
	16: "2:1",
}

var chromaFormatMap = scalar.UintMapSymStr{
	0: "monochrome",
	1: "4:2:0",
	2: "4:2:2",
	3: "4:4:4",
}

type avcHdrParametersOut struct {
	cpbCnt                       uint64
	initialCpbRemovalDelayLength uint64
	cpbRemovalDelayLength        uint64
	dpbOutputDelayLength         uint64
	timeOffsetLength             uint64
}

func avcHdrParameters(d *decode.D) avcHdrParametersOut {
	cpbCnt := d.FieldUintFn("cpb_cnt", uEV, scalar.UintActualAdd(1))
	d.FieldU4("bit_rate_scale")
	d.FieldU4("cpb_size_scale")
	d.FieldArray("sched_sels", func(d *decode.D) {
		for i := uint64(0); i < cpbCnt; i++ {
			d.FieldStruct("sched_sel", func(d *decode.D) {
				d.FieldUintFn("bit_rate_value", uEV, scalar.UintActualAdd(1))
				d.FieldUintFn("cpb_size_value", uEV, scalar.UintActualAdd(1))
				d.FieldBool("cbr_flag")
			})
		}
	})
	var ahdo avcHdrParametersOut
	ahdo.cpbCnt = cpbCnt
	ahdo.initialCpbRemovalDelayLength = d.FieldU5("initial_cpb_removal_delay_length", scalar.UintActualAdd(1))
	ahdo.cpbRemovalDelayLength = d.FieldU5("cpb_removal_delay_length", scalar.UintActualAdd(1))
	ahdo.dpbOutputDelayLength = d.FieldU5("dpb_output_delay_length", scalar.UintActualAdd(1))
	ahdo.timeOffsetLength = d.FieldU5("time_offset_length")

	return ahdo
}

type avcVuiParametersOut struct {
	ahdo                    avcHdrParametersOut
	nalHrdParametersPresent bool
	vclHrdParametersPresent bool
}

func avcVuiParameters(d *decode.D) avcVuiParametersOut {
	aspectRatioInfoPresentFlag := d.FieldBool("aspect_ratio_info_present_flag")
	if aspectRatioInfoPresentFlag {
		aspectRatioIdc := d.FieldU8("aspect_ratio_idc", avcAspectRatioIdcMap)
		const extendedSAR = 255
		if aspectRatioIdc == extendedSAR {
			d.FieldU16("width")
			d.FieldU16("height")
		}
	}
	overscanInfoPresentFlag := d.FieldBool("overscan_info_present_flag")
	if overscanInfoPresentFlag {
		d.FieldBool("overscan_appropriate_flag")
	}
	videoSignalTypePresentFlag := d.FieldBool("video_signal_type_present_flag")
	if videoSignalTypePresentFlag {
		d.FieldU3("video_format", avcVideoFormatMap)
		d.FieldBool("video_full_range_flag")
		colourDescriptionPresentFlag := d.FieldBool("colour_description_present_flag")
		if colourDescriptionPresentFlag {
			d.FieldU8("colour_primaries", format.ISO_23091_2_ColourPrimariesMap)
			d.FieldU8("transfer_characteristics", format.ISO_23091_2_TransferCharacteristicMap)
			d.FieldU8("matrix_coefficients", format.ISO_23091_2_MatrixCoefficients)
		}
	}
	chromaLocInfoPresentFlag := d.FieldBool("chroma_loc_info_present_flag")
	if chromaLocInfoPresentFlag {
		d.FieldUintFn("chroma_sample_loc_type_top_field", uEV)
		d.FieldUintFn("chroma_sample_loc_type_bottom_field", uEV)
	}

	timingInfoPresentFlag := d.FieldBool("timing_info_present_flag")

	if timingInfoPresentFlag {
		d.FieldU32("num_units_in_tick")
		d.FieldU32("time_scale")
		d.FieldBool("fixed_frame_rate_flag")
	}
	var avpo avcVuiParametersOut
	nalHrdParametersPresentFlag := d.FieldBool("nal_hrd_parameters_present_flag")
	if nalHrdParametersPresentFlag {
		avpo.nalHrdParametersPresent = true
		d.FieldStruct("nal_hrd_parameters", func(d *decode.D) {
			avpo.ahdo = avcHdrParameters(d)
		})
	}
	// NOTE: spec is a bit unclear what delay length fields to pick if both nal and vcl hdr are present
	// ffmpeg seems to pick the last (vcl), mediainfo the first (hdr)
	// let's do same as ffmpeg
	vclHrdParametersPresentFlag := d.FieldBool("vcl_hrd_parameters_present_flag")
	if vclHrdParametersPresentFlag {
		avpo.vclHrdParametersPresent = true
		d.FieldStruct("vcl_hrd_parameters", func(d *decode.D) {
			avpo.ahdo = avcHdrParameters(d)
		})
	}
	if nalHrdParametersPresentFlag || vclHrdParametersPresentFlag {
		d.FieldBool("low_delay_hrd_flag")
	}
	d.FieldBool("pic_struct_present_flag")
	bitstreamRestrictionFlag := d.FieldBool("bitstream_restriction_flag")
	if bitstreamRestrictionFlag {
		d.FieldBool("motion_vectors_over_pic_boundaries_flag")
		d.FieldUintFn("max_bytes_per_pic_denom", uEV)
		d.FieldUintFn("max_bits_per_mb_denom", uEV)
		d.FieldUintFn("log2_max_mv_length_horizontal", uEV)
		d.FieldUintFn("log2_max_mv_length_vertical", uEV)
		d.FieldUintFn("max_num_reorder_frames", uEV)
		d.FieldUintFn("max_dec_frame_buffering", uEV)
	}

	return avpo
}

// 7.3.2.1.1.1 Scaling list syntax
func avcScalingLists(d *decode.D, name string, numLists int) {
	d.FieldArray(name, func(d *decode.D) {
		for i := range numLists {
			d.FieldStruct("scaling_list", func(d *decode.D) {
				if !d.FieldBool("present_flag") {
					return
				}
				// first 6 are 4x4 lists, rest are 8x8
				size := 16
				if i >= 6 {
					size = 64
				}
				d.FieldArray("delta_scales", func(d *decode.D) {
					scale := int64(8)
					for range size {
						scale = (scale + d.FieldSintFn("delta_scale", sEV)) & 0xff
						// zero means rest of the list is not coded, first entry
						// zero means use the default list
						if scale == 0 {
							break
						}
					}
				})
			})
		}
	})
}

func avcSPSDecode(d *decode.D) any {
	// 4:2:0 is inferred when not present
	chromaFormatIdc := uint64(1)
	separateColourPlaneFlag := false
	var log2MaxFrameNum uint64

	profileIdc := d.FieldU8("profile_idc", avcProfileNames)
	d.FieldBool("constraint_set0_flag")
	d.FieldBool("constraint_set1_flag")
	d.FieldBool("constraint_set2_flag")
	d.FieldBool("constraint_set3_flag")
	d.FieldBool("constraint_set4_flag")
	d.FieldBool("constraint_set5_flag")
	d.FieldU2("reserved_zero_2bits")
	d.FieldU8("level_idc", avcLevelNames)
	d.FieldUintFn("seq_parameter_set_id", uEV)

	switch profileIdc {
	// TODO: ffmpeg has some more (legacy values?)
	case 100, 110, 122, 244, 44, 83, 86, 118, 128, 138, 139, 134, 135:
		chromaFormatIdc = d.FieldUintFn("chroma_format_idc", uEV, chromaFormatMap)
		if chromaFormatIdc == 3 {
			separateColourPlaneFlag = d.FieldBool("separate_colour_plane_flag")
		}

		d.FieldUintFn("bit_depth_luma", uEV, scalar.UintActualAdd(8))
		d.FieldUintFn("bit_depth_chroma", uEV, scalar.UintActualAdd(8))
		d.FieldBool("qpprime_y_zero_transform_bypass_flag")
		seqScalingMatrixPresentFlag := d.FieldBool("seq_scaling_matrix_present_flag")
		if seqScalingMatrixPresentFlag {
			numScalingLists := 8
			if chromaFormatIdc == 3 {
				numScalingLists = 12
			}
			avcScalingLists(d, "seq_scaling_lists", numScalingLists)
		}
	}

	log2MaxFrameNum = d.FieldUintFn("log2_max_frame_num", uEV, scalar.UintActualAdd(4))

	picOrderCntType := d.FieldUintFn("pic_order_cnt_type", uEV)
	var log2MaxPicOrderCntLsb uint64
	var deltaPicOrderAlwaysZeroFlag bool
	switch picOrderCntType {
	case 0:
		log2MaxPicOrderCntLsb = d.FieldUintFn("log2_max_pic_order_cnt_lsb", uEV, scalar.UintActualAdd(4))
	case 1:
		deltaPicOrderAlwaysZeroFlag = d.FieldBool("delta_pic_order_always_zero_flag")
		d.FieldSintFn("offset_for_non_ref_pic", sEV)
		d.FieldSintFn("offset_for_top_to_bottom_field", sEV)
		numRefFramesInPicOrderCntCycle := d.FieldUintFn("num_ref_frames_in_pic_order_cnt_cycle", uEV)
		d.FieldArray("offset_for_ref_frames", func(d *decode.D) {
			for i := uint64(0); i < numRefFramesInPicOrderCntCycle; i++ {
				d.FieldSintFn("offset_for_ref_frame", sEV)
			}
		})
	}

	d.FieldUintFn("max_num_ref_frames", uEV)
	d.FieldBool("gaps_in_frame_num_value_allowed_flag")
	d.FieldUintFn("pic_width_in_mbs", uEV, scalar.UintActualAdd(1))
	d.FieldUintFn("pic_height_in_map_units", uEV, scalar.UintActualAdd(1))
	frameMbsOnlyFlag := d.FieldBool("frame_mbs_only_flag")
	if !frameMbsOnlyFlag {
		d.FieldBool("mb_adaptive_frame_field_flag")
	}
	d.FieldBool("direct_8x8_inference_flag")
	frameCroppingFlag := d.FieldBool("frame_cropping_flag")
	if frameCroppingFlag {
		d.FieldUintFn("frame_crop_left_offset", uEV)
		d.FieldUintFn("frame_crop_right_offset", uEV)
		d.FieldUintFn("frame_crop_top_offset", uEV)
		d.FieldUintFn("frame_crop_bottom_offset", uEV)
	}
	vuiParametersPresentFlag := d.FieldBool("vui_parameters_present_flag")
	var avpo avcVuiParametersOut
	if vuiParametersPresentFlag {
		d.FieldStruct("vui_parameters", func(d *decode.D) {
			avpo = avcVuiParameters(d)
		})
	}

	d.FieldRawLen("trailing_bits", d.BitsLeft())

	return format.AVC_SPS_Out{
		AVC_SPS_Info: format.AVC_SPS_Info{
			ChromaFormatIdc:              chromaFormatIdc,
			SeparateColourPlaneFlag:      separateColourPlaneFlag,
			Log2MaxFrameNum:              log2MaxFrameNum,
			FrameMbsOnlyFlag:             frameMbsOnlyFlag,
			PicOrderCntType:              picOrderCntType,
			Log2MaxPicOrderCntLsb:        log2MaxPicOrderCntLsb,
			DeltaPicOrderAlwaysZeroFlag:  deltaPicOrderAlwaysZeroFlag,
			NalHrdParametersPresent:      avpo.nalHrdParametersPresent,
			VclHrdParametersPresent:      avpo.vclHrdParametersPresent,
			CpbCnt:                       avpo.ahdo.cpbCnt,
			InitialCpbRemovalDelayLength: avpo.ahdo.initialCpbRemovalDelayLength,
			CpbRemovalDelayLength:        avpo.ahdo.cpbRemovalDelayLength,
			DpbOutputDelayLength:         avpo.ahdo.dpbOutputDelayLength,
			TimeOffsetLength:             avpo.ahdo.timeOffsetLength,
		},
	}
}
