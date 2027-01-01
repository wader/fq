package safetensors

// https://huggingface.co/docs/safetensors/en/index

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/wader/fq/format"
	"github.com/wader/fq/internal/mapstruct"
	"github.com/wader/fq/internal/mathx"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

var jsonFormat decode.Group

type TensorInfo struct {
	Dtype       string `mapstruct:"dtype"`
	Shape       []int  `mapstruct:"shape"`
	DataOffsets []int  `mapstruct:"data_offsets"`
}

type SafeTensorsHeader struct {
	Tensors  map[string]TensorInfo `mapstruct:",remain"`
	Metadata map[string]any        `mapstruct:"__metadata__"`
}

func init() {
	interp.RegisterFormat(
		format.SAFETENSORS,
		&decode.Format{
			Description: "SafeTensors",
			DecodeFn:    decodeSafeTensors,
			Dependencies: []decode.Dependency{
				{Groups: []*decode.Group{format.JSON}, Out: &jsonFormat},
			},
		})
}

func parseHeader(dv *decode.Value) (*SafeTensorsHeader, error) {
	actualVal, ok := dv.V.(*scalar.Any)
	if !ok {
		return nil, fmt.Errorf("expected scalar.Any, got %T", dv.V)
	}

	headerMap, ok := actualVal.Actual.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected map[string]any, got %T", actualVal.Actual)
	}

	var header SafeTensorsHeader
	if err := mapstruct.ToStruct(headerMap, &header); err != nil {
		return nil, fmt.Errorf("failed to parse header: %w", err)
	}

	return &header, nil
}

// https://en.wikipedia.org/wiki/Bfloat16_floating-point_format
// https://en.wikipedia.org/wiki/Single-precision_floating-point_format
// float32:  1 sign bit, 8 exponent bits, 23 fraction bits
// bfloat16: 1 sign bit, 8 exponent bits, 7 fraction bits
// To convert bfloat16 to float32, we can shift the bits to the left by 16.
func bfloat16_bits_to_float(bits uint16) float32 {
	return math.Float32frombits(uint32(bits) << 16)
}

// float8 e4m3 ("fn" variant, as in PyTorch's float8_e4m3fn): 1 sign bit,
// 4 exponent bits with bias 7 and 3 fraction bits. There are no infinities,
// all exponent and fraction bits set is NaN.
func float8e4m3_bits_to_float(bits uint8) float64 {
	exp := int((bits >> 3) & 0xf)
	frac := float64(bits & 0x7)
	var v float64
	switch {
	case exp == 0xf && frac == 0x7:
		return math.NaN()
	case exp == 0:
		v = math.Ldexp(frac/8, -6)
	default:
		v = math.Ldexp(1+frac/8, exp-7)
	}
	if bits&0x80 != 0 {
		return -v
	}
	return v
}

// float8 e5m2 is the upper byte of a float16: 1 sign bit, 5 exponent bits and
// 2 fraction bits.
func float8e5m2_bits_to_float(bits uint8) float64 {
	return float64(mathx.Float16(uint16(bits) << 8).Float32())
}

var dataDecoders = map[string]func(d *decode.D, name string){
	"F64": func(d *decode.D, name string) { d.FieldF64(name) },
	"F32": func(d *decode.D, name string) { d.FieldF32(name) },
	"F16": func(d *decode.D, name string) { d.FieldF16(name) },
	"BF16": func(d *decode.D, name string) {
		d.FieldFltFn(name, func(d *decode.D) float64 {
			return float64(bfloat16_bits_to_float(uint16(d.U16())))
		})
	},
	"F8_E4M3": func(d *decode.D, name string) {
		d.FieldFltFn(name, func(d *decode.D) float64 {
			return float8e4m3_bits_to_float(uint8(d.U8()))
		})
	},
	"F8_E5M2": func(d *decode.D, name string) {
		d.FieldFltFn(name, func(d *decode.D) float64 {
			return float8e5m2_bits_to_float(uint8(d.U8()))
		})
	},
	"I64":  func(d *decode.D, name string) { d.FieldS64(name) },
	"I32":  func(d *decode.D, name string) { d.FieldS32(name) },
	"I16":  func(d *decode.D, name string) { d.FieldS16(name) },
	"I8":   func(d *decode.D, name string) { d.FieldS8(name) },
	"U64":  func(d *decode.D, name string) { d.FieldU64(name) },
	"U32":  func(d *decode.D, name string) { d.FieldU32(name) },
	"U16":  func(d *decode.D, name string) { d.FieldU16(name) },
	"U8":   func(d *decode.D, name string) { d.FieldU8(name) },
	"BOOL": func(d *decode.D, name string) { d.FieldBool(name) },
}

func decodeSafeTensors(d *decode.D) any {
	d.Endian = decode.LittleEndian

	headerSize := d.FieldU64("header_size")

	var dv *decode.Value

	d.LimitedFn(8*int64(headerSize), func(d *decode.D) {
		dv, _ = d.FieldFormat("header", &jsonFormat, nil)
	})

	d.FieldStruct("tensors", func(d *decode.D) {
		header, err := parseHeader(dv)
		if err != nil {
			d.Fatalf("failed to parse header: %v", err)
			return
		}

		// Get tensor names and sort them for deterministic output
		tensorNames := slices.Sorted(maps.Keys(header.Tensors))

		for _, tensorName := range tensorNames {
			tensorInfo := header.Tensors[tensorName]

			decoder, exists := dataDecoders[tensorInfo.Dtype]
			if !exists {
				d.Fatalf("unsupported dtype: %s", tensorInfo.Dtype)
				continue
			}

			if len(tensorInfo.DataOffsets) < 2 {
				d.Fatalf("invalid data_offsets for tensor %s: %v", tensorName, tensorInfo.DataOffsets)
				continue
			}

			begin := tensorInfo.DataOffsets[0]

			d.FieldStruct(tensorName, func(d *decode.D) {
				d.FieldArray("shape", func(d *decode.D) {
					for _, s := range tensorInfo.Shape {
						d.FieldSynSint("dim", int64(s))
					}
				})

				d.SeekAbs(8*(8+int64(headerSize)+int64(begin)), func(d *decode.D) {
					// A tensor with shape [] is a scalar, one value
					if len(tensorInfo.Shape) == 0 {
						decoder(d, "data")
						return
					}

					var reshape func(d *decode.D, i int)
					reshape = func(d *decode.D, i int) {
						d.FieldArray("data", func(d *decode.D) {
							if i == len(tensorInfo.Shape)-1 {
								for range tensorInfo.Shape[i] {
									decoder(d, "x")
								}
							} else {
								for range tensorInfo.Shape[i] {
									reshape(d, i+1)
								}
							}
						})
					}
					reshape(d, 0)
				})

			})
		}
	})

	return nil
}
