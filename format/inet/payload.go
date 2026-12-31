package inet

import (
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

// fieldPayload decodes payload using group or as raw bits if group is nil or fails to decode.
// If nBits is more than what is left the packet is truncated, eg by the snapshot length used
// when capturing, and payload is what is left and gets a description.
func fieldPayload(d *decode.D, nBits int64, group *decode.Group, inArg any) {
	const name = "payload"
	truncated := nBits > d.BitsLeft()
	nBits = min(nBits, d.BitsLeft())

	if group != nil {
		if dv, _, _ := d.TryFieldFormatLen(name, nBits, group, inArg); dv != nil {
			if c, ok := dv.V.(*decode.Compound); ok && truncated {
				c.Description = "truncated"
			}
			return
		}
	}

	var sms []scalar.BitBufMapper
	if truncated {
		sms = append(sms, scalar.BitBufDescription("truncated"))
	}
	d.FieldRawLen(name, nBits, sms...)
}
