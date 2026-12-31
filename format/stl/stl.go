package stl

// see https://www.fabbers.com/tech/STL_Format
// see https://paulbourke.net/dataformats/stl/

import (
	"embed"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
)

//go:embed stl.md
var stlFS embed.FS

func init() {
	interp.RegisterFormat(
		format.STL,
		&decode.Format{
			Description: "Standard Tessellation Language",
			DecodeFn:    decodeSTL,
		})
	interp.RegisterFS(stlFS)
}

const (
	headerLength = 80
	facetLength  = 50
)

func decodeVector(d *decode.D) {
	d.FieldF32("x")
	d.FieldF32("y")
	d.FieldF32("z")
}

func decodeFacet(d *decode.D, fixedSize bool) {
	d.FieldStruct("normal", decodeVector)
	d.FieldStructNArray("vertices", "vertex", 3, decodeVector)
	// In fixed-size files this field itself may store a color (VisCAM/SolidView
	// and Materialise Magics); no additional bytes follow the facet.
	attributeByteCount := d.FieldU16("attribute_byte_count")
	if attributeByteCount > 0 && !fixedSize {
		d.FieldRawLen("attribute", int64(attributeByteCount)*8)
	}
}

func decodeSTLModel(d *decode.D) {
	// TODO support color of Materialise Magics
	d.FieldUTF8NullFixedLen("header", headerLength)

	numFacets := d.FieldU32("num_facets")
	bitsLeft, err := d.TryBitsLeft()
	fixedSize := err == nil && bitsLeft == int64(numFacets)*facetLength*8
	d.FieldStructNArray("facets", "facet", int64(numFacets), func(d *decode.D) {
		decodeFacet(d, fixedSize)
	})
}

func decodeSTL(d *decode.D) any {
	d.Endian = decode.LittleEndian

	decodeSTLModel(d)

	return nil
}
