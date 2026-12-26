package mpeg

// ISO/IEC 14496-15, 5.3.3.1.2 Syntax

import (
	"fmt"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
)

var avcNALUFormat decode.Group

func init() {
	interp.RegisterFormat(
		format.AVC_AU,
		&decode.Format{
			Description: "H.264/AVC Access Unit",
			DecodeFn:    avcAUDecode,
			DefaultInArg: format.AVC_AU_In{
				LengthSize: 0,
				AVC_SPS_Info: format.AVC_SPS_Info{
					SeparateColourPlaneFlag:      false,
					Log2MaxFrameNum:              4,
					FrameMbsOnlyFlag:             true,
					PicOrderCntType:              0,
					Log2MaxPicOrderCntLsb:        4,
					NalHrdParametersPresent:      false,
					VclHrdParametersPresent:      false,
					InitialCpbRemovalDelayLength: 0,
					CpbRemovalDelayLength:        0,
					DpbOutputDelayLength:         0,
					TimeOffsetLength:             0,
				},
				AVC_PPS_Info: format.AVC_PPS_Info{
					BottomFieldPicOrderInFramePresentFlag: false,
				},
			},
			RootArray: true,
			RootName:  "access_unit",
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.AVC_NALU}, Out: &avcNALUFormat},
			},
		})
}

// in arg for next nalu, has info from the last sps and pps
func avcNALUNextInArg(v any) any {
	no, ok := v.(format.AVC_NALU_Out)
	if !ok {
		panic(fmt.Sprintf("expected AVC_NALU_Out got %#+v", v))
	}
	return format.AVC_NALU_In(no)
}

func avcAUDecode(d *decode.D) any {
	var ai format.AVC_AU_In
	d.ArgAs(&ai)

	var inArg any = format.AVC_NALU_In{
		AVC_SPS_Info: ai.AVC_SPS_Info,
		AVC_PPS_Info: ai.AVC_PPS_Info,
	}

	if ai.LengthSize == 0 {
		// TODO: is annexb the correct name?
		annexBDecode(d, avcNALUFormat, inArg, avcNALUNextInArg)
		return nil
	}

	for d.NotEnd() {
		d.FieldStruct("nalu", func(d *decode.D) {
			l := int64(d.FieldU("length", int(ai.LengthSize)*8)) * 8
			_, v := d.FieldFormatLen("nalu", l, &avcNALUFormat, inArg)
			inArg = avcNALUNextInArg(v)
		})
	}

	return nil
}
