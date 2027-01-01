package dns

import (
	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
)

func init() {
	interp.RegisterFormat(
		format.DNS_TCP,
		&decode.Format{
			Description: "DNS packet (TCP)",
			ProbeOrder:  format.ProbeOrderBinFuzzy, // after tls, can also be on port 53
			Groups:      []*decode.Group{format.TCP_Stream},
			DecodeFn:    dnsTCPDecode,
		})
}

func dnsTCPDecode(d *decode.D) any {
	var tsi format.TCP_Stream_In
	if d.ArgAs(&tsi) {
		tsi.MustIsPort(d.Fatalf, format.TCPPortDomain)
	}
	return dnsDecode(d, true, false)
}
