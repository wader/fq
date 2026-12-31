// Code below generated from decode_gen.go.tmpl
package decode

import (
	"fmt"
	"math/big"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/scalar"
	"golang.org/x/text/encoding"
)

// Type Any

// TryFieldAnyScalarFn tries to add a field, calls scalar functions and returns actual value as a Any
func (d *D) TryFieldAnyScalarFn(name string, fn func(d *D) (scalar.Any, error), sms ...scalar.AnyMapper) (any, error) {
	v, err := d.TryFieldScalarAnyFn(name, func(d *D) (scalar.Any, error) { return fn(d) }, sms...)
	if err != nil {
		return nil, err
	}
	return v.Actual, err
}

// FieldAnyScalarFn adds a field, calls scalar functions and returns actual value as a Any
func (d *D) FieldAnyScalarFn(name string, fn func(d *D) scalar.Any, sms ...scalar.AnyMapper) any {
	v, err := d.TryFieldScalarAnyFn(name, func(d *D) (scalar.Any, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldAny")
	}
	return v.Actual
}

// FieldAnyFn adds a field, calls any decode function and returns actual value as a Any
func (d *D) FieldAnyFn(name string, fn func(d *D) any, sms ...scalar.AnyMapper) any {
	return d.FieldAnyScalarFn(name, func(d *D) scalar.Any { return scalar.Any{Actual: fn(d)} }, sms...)
}

// TryFieldAnyFn tries to add a field, calls any decode function and returns actual value as a Any
func (d *D) TryFieldAnyFn(name string, fn func(d *D) (any, error), sms ...scalar.AnyMapper) (any, error) {
	return d.TryFieldAnyScalarFn(name, func(d *D) (scalar.Any, error) {
		v, err := fn(d)
		return scalar.Any{Actual: v}, err
	}, sms...)
}

// FieldScalarAnyFn tries to add a field, calls any decode function and returns scalar
func (d *D) FieldScalarAnyFn(name string, fn func(d *D) scalar.Any, sms ...scalar.AnyMapper) *scalar.Any {
	v, err := d.TryFieldScalarAnyFn(name, func(d *D) (scalar.Any, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarAny")
	}
	return v
}

func (d *D) FieldSynAny(name string, a any, sms ...scalar.AnyMapper) {
	v, err := d.tryFieldScalarAnyFn(name, func(d *D) (scalar.Any, error) {
		return scalar.Any{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynAny")
	}
	_ = v
}

// TryFieldScalarAnyFn tries to add a field, calls any decode function and returns scalar
func (d *D) TryFieldScalarAnyFn(name string, fn func(d *D) (scalar.Any, error), sms ...scalar.AnyMapper) (*scalar.Any, error) {
	return d.tryFieldScalarAnyFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarAnyFn(name string, fn func(d *D) (scalar.Any, error), flags Flags, sms ...scalar.AnyMapper) (*scalar.Any, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapAny(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.Any{}, err
	}
	sr, ok := v.V.(*scalar.Any)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type BigInt

// TryFieldBigIntScalarFn tries to add a field, calls scalar functions and returns actual value as a BigInt
func (d *D) TryFieldBigIntScalarFn(name string, fn func(d *D) (scalar.BigInt, error), sms ...scalar.BigIntMapper) (*big.Int, error) {
	v, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) { return fn(d) }, sms...)
	if err != nil {
		return nil, err
	}
	return v.Actual, err
}

// FieldBigIntScalarFn adds a field, calls scalar functions and returns actual value as a BigInt
func (d *D) FieldBigIntScalarFn(name string, fn func(d *D) scalar.BigInt, sms ...scalar.BigIntMapper) *big.Int {
	v, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldBigInt")
	}
	return v.Actual
}

// FieldBigIntFn adds a field, calls *big.Int decode function and returns actual value as a BigInt
func (d *D) FieldBigIntFn(name string, fn func(d *D) *big.Int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldBigIntScalarFn(name, func(d *D) scalar.BigInt { return scalar.BigInt{Actual: fn(d)} }, sms...)
}

// TryFieldBigIntFn tries to add a field, calls *big.Int decode function and returns actual value as a BigInt
func (d *D) TryFieldBigIntFn(name string, fn func(d *D) (*big.Int, error), sms ...scalar.BigIntMapper) (*big.Int, error) {
	return d.TryFieldBigIntScalarFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := fn(d)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
}

// FieldScalarBigIntFn tries to add a field, calls *big.Int decode function and returns scalar
func (d *D) FieldScalarBigIntFn(name string, fn func(d *D) scalar.BigInt, sms ...scalar.BigIntMapper) *scalar.BigInt {
	v, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarBigInt")
	}
	return v
}

func (d *D) FieldSynBigInt(name string, a *big.Int, sms ...scalar.BigIntMapper) {
	v, err := d.tryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		return scalar.BigInt{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynBigInt")
	}
	_ = v
}

// TryFieldScalarBigIntFn tries to add a field, calls *big.Int decode function and returns scalar
func (d *D) TryFieldScalarBigIntFn(name string, fn func(d *D) (scalar.BigInt, error), sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	return d.tryFieldScalarBigIntFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarBigIntFn(name string, fn func(d *D) (scalar.BigInt, error), flags Flags, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapBigInt(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.BigInt{}, err
	}
	sr, ok := v.V.(*scalar.BigInt)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type BitBuf

// TryFieldBitBufScalarFn tries to add a field, calls scalar functions and returns actual value as a BitBuf
func (d *D) TryFieldBitBufScalarFn(name string, fn func(d *D) (scalar.BitBuf, error), sms ...scalar.BitBufMapper) (bitio.ReaderAtSeeker, error) {
	v, err := d.TryFieldScalarBitBufFn(name, func(d *D) (scalar.BitBuf, error) { return fn(d) }, sms...)
	if err != nil {
		return nil, err
	}
	return v.Actual, err
}

// FieldBitBufScalarFn adds a field, calls scalar functions and returns actual value as a BitBuf
func (d *D) FieldBitBufScalarFn(name string, fn func(d *D) scalar.BitBuf, sms ...scalar.BitBufMapper) bitio.ReaderAtSeeker {
	v, err := d.TryFieldScalarBitBufFn(name, func(d *D) (scalar.BitBuf, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldBitBuf")
	}
	return v.Actual
}

// FieldBitBufFn adds a field, calls bitio.ReaderAtSeeker decode function and returns actual value as a BitBuf
func (d *D) FieldBitBufFn(name string, fn func(d *D) bitio.ReaderAtSeeker, sms ...scalar.BitBufMapper) bitio.ReaderAtSeeker {
	return d.FieldBitBufScalarFn(name, func(d *D) scalar.BitBuf { return scalar.BitBuf{Actual: fn(d)} }, sms...)
}

// TryFieldBitBufFn tries to add a field, calls bitio.ReaderAtSeeker decode function and returns actual value as a BitBuf
func (d *D) TryFieldBitBufFn(name string, fn func(d *D) (bitio.ReaderAtSeeker, error), sms ...scalar.BitBufMapper) (bitio.ReaderAtSeeker, error) {
	return d.TryFieldBitBufScalarFn(name, func(d *D) (scalar.BitBuf, error) {
		v, err := fn(d)
		return scalar.BitBuf{Actual: v}, err
	}, sms...)
}

// FieldScalarBitBufFn tries to add a field, calls bitio.ReaderAtSeeker decode function and returns scalar
func (d *D) FieldScalarBitBufFn(name string, fn func(d *D) scalar.BitBuf, sms ...scalar.BitBufMapper) *scalar.BitBuf {
	v, err := d.TryFieldScalarBitBufFn(name, func(d *D) (scalar.BitBuf, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarBitBuf")
	}
	return v
}

func (d *D) FieldSynBitBuf(name string, a bitio.ReaderAtSeeker, sms ...scalar.BitBufMapper) {
	v, err := d.tryFieldScalarBitBufFn(name, func(d *D) (scalar.BitBuf, error) {
		return scalar.BitBuf{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynBitBuf")
	}
	_ = v
}

// TryFieldScalarBitBufFn tries to add a field, calls bitio.ReaderAtSeeker decode function and returns scalar
func (d *D) TryFieldScalarBitBufFn(name string, fn func(d *D) (scalar.BitBuf, error), sms ...scalar.BitBufMapper) (*scalar.BitBuf, error) {
	return d.tryFieldScalarBitBufFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarBitBufFn(name string, fn func(d *D) (scalar.BitBuf, error), flags Flags, sms ...scalar.BitBufMapper) (*scalar.BitBuf, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapBitBuf(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.BitBuf{}, err
	}
	sr, ok := v.V.(*scalar.BitBuf)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type Bool

// TryFieldBoolScalarFn tries to add a field, calls scalar functions and returns actual value as a Bool
func (d *D) TryFieldBoolScalarFn(name string, fn func(d *D) (scalar.Bool, error), sms ...scalar.BoolMapper) (bool, error) {
	v, err := d.TryFieldScalarBoolFn(name, func(d *D) (scalar.Bool, error) { return fn(d) }, sms...)
	if err != nil {
		return false, err
	}
	return v.Actual, err
}

// FieldBoolScalarFn adds a field, calls scalar functions and returns actual value as a Bool
func (d *D) FieldBoolScalarFn(name string, fn func(d *D) scalar.Bool, sms ...scalar.BoolMapper) bool {
	v, err := d.TryFieldScalarBoolFn(name, func(d *D) (scalar.Bool, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldBool")
	}
	return v.Actual
}

// FieldBoolFn adds a field, calls bool decode function and returns actual value as a Bool
func (d *D) FieldBoolFn(name string, fn func(d *D) bool, sms ...scalar.BoolMapper) bool {
	return d.FieldBoolScalarFn(name, func(d *D) scalar.Bool { return scalar.Bool{Actual: fn(d)} }, sms...)
}

// TryFieldBoolFn tries to add a field, calls bool decode function and returns actual value as a Bool
func (d *D) TryFieldBoolFn(name string, fn func(d *D) (bool, error), sms ...scalar.BoolMapper) (bool, error) {
	return d.TryFieldBoolScalarFn(name, func(d *D) (scalar.Bool, error) {
		v, err := fn(d)
		return scalar.Bool{Actual: v}, err
	}, sms...)
}

// FieldScalarBoolFn tries to add a field, calls bool decode function and returns scalar
func (d *D) FieldScalarBoolFn(name string, fn func(d *D) scalar.Bool, sms ...scalar.BoolMapper) *scalar.Bool {
	v, err := d.TryFieldScalarBoolFn(name, func(d *D) (scalar.Bool, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarBool")
	}
	return v
}

func (d *D) FieldSynBool(name string, a bool, sms ...scalar.BoolMapper) {
	v, err := d.tryFieldScalarBoolFn(name, func(d *D) (scalar.Bool, error) {
		return scalar.Bool{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynBool")
	}
	_ = v
}

// TryFieldScalarBoolFn tries to add a field, calls bool decode function and returns scalar
func (d *D) TryFieldScalarBoolFn(name string, fn func(d *D) (scalar.Bool, error), sms ...scalar.BoolMapper) (*scalar.Bool, error) {
	return d.tryFieldScalarBoolFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarBoolFn(name string, fn func(d *D) (scalar.Bool, error), flags Flags, sms ...scalar.BoolMapper) (*scalar.Bool, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapBool(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.Bool{}, err
	}
	sr, ok := v.V.(*scalar.Bool)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type Flt

// TryFieldFltScalarFn tries to add a field, calls scalar functions and returns actual value as a Flt
func (d *D) TryFieldFltScalarFn(name string, fn func(d *D) (scalar.Flt, error), sms ...scalar.FltMapper) (float64, error) {
	v, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) { return fn(d) }, sms...)
	if err != nil {
		return 0, err
	}
	return v.Actual, err
}

// FieldFltScalarFn adds a field, calls scalar functions and returns actual value as a Flt
func (d *D) FieldFltScalarFn(name string, fn func(d *D) scalar.Flt, sms ...scalar.FltMapper) float64 {
	v, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldFlt")
	}
	return v.Actual
}

// FieldFltFn adds a field, calls float64 decode function and returns actual value as a Flt
func (d *D) FieldFltFn(name string, fn func(d *D) float64, sms ...scalar.FltMapper) float64 {
	return d.FieldFltScalarFn(name, func(d *D) scalar.Flt { return scalar.Flt{Actual: fn(d)} }, sms...)
}

// TryFieldFltFn tries to add a field, calls float64 decode function and returns actual value as a Flt
func (d *D) TryFieldFltFn(name string, fn func(d *D) (float64, error), sms ...scalar.FltMapper) (float64, error) {
	return d.TryFieldFltScalarFn(name, func(d *D) (scalar.Flt, error) {
		v, err := fn(d)
		return scalar.Flt{Actual: v}, err
	}, sms...)
}

// FieldScalarFltFn tries to add a field, calls float64 decode function and returns scalar
func (d *D) FieldScalarFltFn(name string, fn func(d *D) scalar.Flt, sms ...scalar.FltMapper) *scalar.Flt {
	v, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarFlt")
	}
	return v
}

func (d *D) FieldSynFlt(name string, a float64, sms ...scalar.FltMapper) {
	v, err := d.tryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		return scalar.Flt{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynFlt")
	}
	_ = v
}

// TryFieldScalarFltFn tries to add a field, calls float64 decode function and returns scalar
func (d *D) TryFieldScalarFltFn(name string, fn func(d *D) (scalar.Flt, error), sms ...scalar.FltMapper) (*scalar.Flt, error) {
	return d.tryFieldScalarFltFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarFltFn(name string, fn func(d *D) (scalar.Flt, error), flags Flags, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapFlt(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.Flt{}, err
	}
	sr, ok := v.V.(*scalar.Flt)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type Sint

// TryFieldSintScalarFn tries to add a field, calls scalar functions and returns actual value as a Sint
func (d *D) TryFieldSintScalarFn(name string, fn func(d *D) (scalar.Sint, error), sms ...scalar.SintMapper) (int64, error) {
	v, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) { return fn(d) }, sms...)
	if err != nil {
		return 0, err
	}
	return v.Actual, err
}

// FieldSintScalarFn adds a field, calls scalar functions and returns actual value as a Sint
func (d *D) FieldSintScalarFn(name string, fn func(d *D) scalar.Sint, sms ...scalar.SintMapper) int64 {
	v, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSint")
	}
	return v.Actual
}

// FieldSintFn adds a field, calls int64 decode function and returns actual value as a Sint
func (d *D) FieldSintFn(name string, fn func(d *D) int64, sms ...scalar.SintMapper) int64 {
	return d.FieldSintScalarFn(name, func(d *D) scalar.Sint { return scalar.Sint{Actual: fn(d)} }, sms...)
}

// TryFieldSintFn tries to add a field, calls int64 decode function and returns actual value as a Sint
func (d *D) TryFieldSintFn(name string, fn func(d *D) (int64, error), sms ...scalar.SintMapper) (int64, error) {
	return d.TryFieldSintScalarFn(name, func(d *D) (scalar.Sint, error) {
		v, err := fn(d)
		return scalar.Sint{Actual: v}, err
	}, sms...)
}

// FieldScalarSintFn tries to add a field, calls int64 decode function and returns scalar
func (d *D) FieldScalarSintFn(name string, fn func(d *D) scalar.Sint, sms ...scalar.SintMapper) *scalar.Sint {
	v, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarSint")
	}
	return v
}

func (d *D) FieldSynSint(name string, a int64, sms ...scalar.SintMapper) {
	v, err := d.tryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		return scalar.Sint{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynSint")
	}
	_ = v
}

// TryFieldScalarSintFn tries to add a field, calls int64 decode function and returns scalar
func (d *D) TryFieldScalarSintFn(name string, fn func(d *D) (scalar.Sint, error), sms ...scalar.SintMapper) (*scalar.Sint, error) {
	return d.tryFieldScalarSintFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarSintFn(name string, fn func(d *D) (scalar.Sint, error), flags Flags, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapSint(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.Sint{}, err
	}
	sr, ok := v.V.(*scalar.Sint)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type Str

// TryFieldStrScalarFn tries to add a field, calls scalar functions and returns actual value as a Str
func (d *D) TryFieldStrScalarFn(name string, fn func(d *D) (scalar.Str, error), sms ...scalar.StrMapper) (string, error) {
	v, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) { return fn(d) }, sms...)
	if err != nil {
		return "", err
	}
	return v.Actual, err
}

// FieldStrScalarFn adds a field, calls scalar functions and returns actual value as a Str
func (d *D) FieldStrScalarFn(name string, fn func(d *D) scalar.Str, sms ...scalar.StrMapper) string {
	v, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldStr")
	}
	return v.Actual
}

// FieldStrFn adds a field, calls string decode function and returns actual value as a Str
func (d *D) FieldStrFn(name string, fn func(d *D) string, sms ...scalar.StrMapper) string {
	return d.FieldStrScalarFn(name, func(d *D) scalar.Str { return scalar.Str{Actual: fn(d)} }, sms...)
}

// TryFieldStrFn tries to add a field, calls string decode function and returns actual value as a Str
func (d *D) TryFieldStrFn(name string, fn func(d *D) (string, error), sms ...scalar.StrMapper) (string, error) {
	return d.TryFieldStrScalarFn(name, func(d *D) (scalar.Str, error) {
		v, err := fn(d)
		return scalar.Str{Actual: v}, err
	}, sms...)
}

// FieldScalarStrFn tries to add a field, calls string decode function and returns scalar
func (d *D) FieldScalarStrFn(name string, fn func(d *D) scalar.Str, sms ...scalar.StrMapper) *scalar.Str {
	v, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarStr")
	}
	return v
}

func (d *D) FieldSynStr(name string, a string, sms ...scalar.StrMapper) {
	v, err := d.tryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		return scalar.Str{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynStr")
	}
	_ = v
}

// TryFieldScalarStrFn tries to add a field, calls string decode function and returns scalar
func (d *D) TryFieldScalarStrFn(name string, fn func(d *D) (scalar.Str, error), sms ...scalar.StrMapper) (*scalar.Str, error) {
	return d.tryFieldScalarStrFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarStrFn(name string, fn func(d *D) (scalar.Str, error), flags Flags, sms ...scalar.StrMapper) (*scalar.Str, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapStr(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.Str{}, err
	}
	sr, ok := v.V.(*scalar.Str)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Type Uint

// TryFieldUintScalarFn tries to add a field, calls scalar functions and returns actual value as a Uint
func (d *D) TryFieldUintScalarFn(name string, fn func(d *D) (scalar.Uint, error), sms ...scalar.UintMapper) (uint64, error) {
	v, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) { return fn(d) }, sms...)
	if err != nil {
		return 0, err
	}
	return v.Actual, err
}

// FieldUintScalarFn adds a field, calls scalar functions and returns actual value as a Uint
func (d *D) FieldUintScalarFn(name string, fn func(d *D) scalar.Uint, sms ...scalar.UintMapper) uint64 {
	v, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldUint")
	}
	return v.Actual
}

// FieldUintFn adds a field, calls uint64 decode function and returns actual value as a Uint
func (d *D) FieldUintFn(name string, fn func(d *D) uint64, sms ...scalar.UintMapper) uint64 {
	return d.FieldUintScalarFn(name, func(d *D) scalar.Uint { return scalar.Uint{Actual: fn(d)} }, sms...)
}

// TryFieldUintFn tries to add a field, calls uint64 decode function and returns actual value as a Uint
func (d *D) TryFieldUintFn(name string, fn func(d *D) (uint64, error), sms ...scalar.UintMapper) (uint64, error) {
	return d.TryFieldUintScalarFn(name, func(d *D) (scalar.Uint, error) {
		v, err := fn(d)
		return scalar.Uint{Actual: v}, err
	}, sms...)
}

// FieldScalarUintFn tries to add a field, calls uint64 decode function and returns scalar
func (d *D) FieldScalarUintFn(name string, fn func(d *D) scalar.Uint, sms ...scalar.UintMapper) *scalar.Uint {
	v, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) { return fn(d), nil }, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldScalarUint")
	}
	return v
}

func (d *D) FieldSynUint(name string, a uint64, sms ...scalar.UintMapper) {
	v, err := d.tryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		return scalar.Uint{Actual: a}, nil
	}, FlagSynthetic, sms...)
	if err != nil {
		d.IOPanic(err, name, "FieldSynUint")
	}
	_ = v
}

// TryFieldScalarUintFn tries to add a field, calls uint64 decode function and returns scalar
func (d *D) TryFieldScalarUintFn(name string, fn func(d *D) (scalar.Uint, error), sms ...scalar.UintMapper) (*scalar.Uint, error) {
	return d.tryFieldScalarUintFn(name, fn, 0, sms...)
}

func (d *D) tryFieldScalarUintFn(name string, fn func(d *D) (scalar.Uint, error), flags Flags, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	v, err := d.TryFieldSyn(name, func() (*Value, error) {
		s, err := fn(d)
		if err != nil {
			return &Value{V: &s, Flags: flags}, err
		}
		for _, sm := range sms {
			s, err = sm.MapUint(s)
			if err != nil {
				return &Value{V: &s, Flags: flags}, err
			}
		}
		return &Value{V: &s, Flags: flags}, nil
	})
	if err != nil {
		return &scalar.Uint{}, err
	}
	sr, ok := v.V.(*scalar.Uint)
	if !ok {
		panic("not a scalar value")
	}
	return sr, nil
}

// Require/Assert/Validate BigInt

func requireBigInt(name string, s scalar.BigInt, desc bool, fail bool, vs ...*big.Int) (scalar.BigInt, error) {
	a := s.Actual
	for _, b := range vs {
		if a.Cmp(b) == 0 {
			if desc {
				s.Description = "valid"
			}
			return s, nil
		}
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s BigInt", name)
	}
	return s, nil
}

// BigIntRequire that actual value is one of given *big.Int values
func (d *D) BigIntRequire(vs ...*big.Int) scalar.BigIntMapper {
	return scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) { return requireBigInt("require", s, false, true, vs...) })
}

// BigIntAssert validate and asserts that actual value is one of given *big.Int values
func (d *D) BigIntAssert(vs ...*big.Int) scalar.BigIntMapper {
	return scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) {
		return requireBigInt("assert", s, true, !d.Options.Force, vs...)
	})
}

// BigIntValidate validates that actual value is one of given *big.Int values
func (d *D) BigIntValidate(vs ...*big.Int) scalar.BigIntMapper {
	return scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) { return requireBigInt("validate", s, true, false, vs...) })
}

// Require/Assert/ValidateRange BigInt

func requireRangeBigInt(name string, s scalar.BigInt, desc bool, fail bool, start, end *big.Int) (scalar.BigInt, error) {
	a := s.Actual
	if a.Cmp(start) >= 0 && a.Cmp(end) <= 0 {
		if desc {
			s.Description = "valid"
		}
		return s, nil
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s BigInt range %v-%v", name, start, end)
	}
	return s, nil
}

// BigIntRequireRange require that actual value is in range
func (d *D) BigIntRequireRange(start, end *big.Int) scalar.BigIntMapper {
	return scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) {
		return requireRangeBigInt("require", s, false, true, start, end)
	})
}

// BigIntAssertRange asserts that actual value is in range
func (d *D) BigIntAssertRange(start, end *big.Int) scalar.BigIntMapper {
	return scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) {
		return requireRangeBigInt("assert", s, true, !d.Options.Force, start, end)
	})
}

// BigIntValidateRange validates that actual value is in range
func (d *D) BigIntValidateRange(start, end *big.Int) scalar.BigIntMapper {
	return scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) {
		return requireRangeBigInt("validate", s, true, false, start, end)
	})
}

// Require/Assert/Validate Bool

func requireBool(name string, s scalar.Bool, desc bool, fail bool, vs ...bool) (scalar.Bool, error) {
	a := s.Actual
	for _, b := range vs {
		if a == b {
			if desc {
				s.Description = "valid"
			}
			return s, nil
		}
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Bool", name)
	}
	return s, nil
}

// BoolRequire that actual value is one of given bool values
func (d *D) BoolRequire(vs ...bool) scalar.BoolMapper {
	return scalar.BoolFn(func(s scalar.Bool) (scalar.Bool, error) { return requireBool("require", s, false, true, vs...) })
}

// BoolAssert validate and asserts that actual value is one of given bool values
func (d *D) BoolAssert(vs ...bool) scalar.BoolMapper {
	return scalar.BoolFn(func(s scalar.Bool) (scalar.Bool, error) {
		return requireBool("assert", s, true, !d.Options.Force, vs...)
	})
}

// BoolValidate validates that actual value is one of given bool values
func (d *D) BoolValidate(vs ...bool) scalar.BoolMapper {
	return scalar.BoolFn(func(s scalar.Bool) (scalar.Bool, error) { return requireBool("validate", s, true, false, vs...) })
}

// Require/Assert/Validate Flt

func requireFlt(name string, s scalar.Flt, desc bool, fail bool, vs ...float64) (scalar.Flt, error) {
	a := s.Actual
	for _, b := range vs {
		if a == b {
			if desc {
				s.Description = "valid"
			}
			return s, nil
		}
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Flt", name)
	}
	return s, nil
}

// FltRequire that actual value is one of given float64 values
func (d *D) FltRequire(vs ...float64) scalar.FltMapper {
	return scalar.FltFn(func(s scalar.Flt) (scalar.Flt, error) { return requireFlt("require", s, false, true, vs...) })
}

// FltAssert validate and asserts that actual value is one of given float64 values
func (d *D) FltAssert(vs ...float64) scalar.FltMapper {
	return scalar.FltFn(func(s scalar.Flt) (scalar.Flt, error) { return requireFlt("assert", s, true, !d.Options.Force, vs...) })
}

// FltValidate validates that actual value is one of given float64 values
func (d *D) FltValidate(vs ...float64) scalar.FltMapper {
	return scalar.FltFn(func(s scalar.Flt) (scalar.Flt, error) { return requireFlt("validate", s, true, false, vs...) })
}

// Require/Assert/ValidateRange Flt

func requireRangeFlt(name string, s scalar.Flt, desc bool, fail bool, start, end float64) (scalar.Flt, error) {
	a := s.Actual
	if a >= start && a <= end {
		if desc {
			s.Description = "valid"
		}
		return s, nil
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Flt range %v-%v", name, start, end)
	}
	return s, nil
}

// FltRequireRange require that actual value is in range
func (d *D) FltRequireRange(start, end float64) scalar.FltMapper {
	return scalar.FltFn(func(s scalar.Flt) (scalar.Flt, error) { return requireRangeFlt("require", s, false, true, start, end) })
}

// FltAssertRange asserts that actual value is in range
func (d *D) FltAssertRange(start, end float64) scalar.FltMapper {
	return scalar.FltFn(func(s scalar.Flt) (scalar.Flt, error) {
		return requireRangeFlt("assert", s, true, !d.Options.Force, start, end)
	})
}

// FltValidateRange validates that actual value is in range
func (d *D) FltValidateRange(start, end float64) scalar.FltMapper {
	return scalar.FltFn(func(s scalar.Flt) (scalar.Flt, error) { return requireRangeFlt("validate", s, true, false, start, end) })
}

// Require/Assert/Validate Sint

func requireSint(name string, s scalar.Sint, desc bool, fail bool, vs ...int64) (scalar.Sint, error) {
	a := s.Actual
	for _, b := range vs {
		if a == b {
			if desc {
				s.Description = "valid"
			}
			return s, nil
		}
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Sint", name)
	}
	return s, nil
}

// SintRequire that actual value is one of given int64 values
func (d *D) SintRequire(vs ...int64) scalar.SintMapper {
	return scalar.SintFn(func(s scalar.Sint) (scalar.Sint, error) { return requireSint("require", s, false, true, vs...) })
}

// SintAssert validate and asserts that actual value is one of given int64 values
func (d *D) SintAssert(vs ...int64) scalar.SintMapper {
	return scalar.SintFn(func(s scalar.Sint) (scalar.Sint, error) {
		return requireSint("assert", s, true, !d.Options.Force, vs...)
	})
}

// SintValidate validates that actual value is one of given int64 values
func (d *D) SintValidate(vs ...int64) scalar.SintMapper {
	return scalar.SintFn(func(s scalar.Sint) (scalar.Sint, error) { return requireSint("validate", s, true, false, vs...) })
}

// Require/Assert/ValidateRange Sint

func requireRangeSint(name string, s scalar.Sint, desc bool, fail bool, start, end int64) (scalar.Sint, error) {
	a := s.Actual
	if a >= start && a <= end {
		if desc {
			s.Description = "valid"
		}
		return s, nil
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Sint range %v-%v", name, start, end)
	}
	return s, nil
}

// SintRequireRange require that actual value is in range
func (d *D) SintRequireRange(start, end int64) scalar.SintMapper {
	return scalar.SintFn(func(s scalar.Sint) (scalar.Sint, error) {
		return requireRangeSint("require", s, false, true, start, end)
	})
}

// SintAssertRange asserts that actual value is in range
func (d *D) SintAssertRange(start, end int64) scalar.SintMapper {
	return scalar.SintFn(func(s scalar.Sint) (scalar.Sint, error) {
		return requireRangeSint("assert", s, true, !d.Options.Force, start, end)
	})
}

// SintValidateRange validates that actual value is in range
func (d *D) SintValidateRange(start, end int64) scalar.SintMapper {
	return scalar.SintFn(func(s scalar.Sint) (scalar.Sint, error) {
		return requireRangeSint("validate", s, true, false, start, end)
	})
}

// Require/Assert/Validate Str

func requireStr(name string, s scalar.Str, desc bool, fail bool, vs ...string) (scalar.Str, error) {
	a := s.Actual
	for _, b := range vs {
		if a == b {
			if desc {
				s.Description = "valid"
			}
			return s, nil
		}
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Str", name)
	}
	return s, nil
}

// StrRequire that actual value is one of given string values
func (d *D) StrRequire(vs ...string) scalar.StrMapper {
	return scalar.StrFn(func(s scalar.Str) (scalar.Str, error) { return requireStr("require", s, false, true, vs...) })
}

// StrAssert validate and asserts that actual value is one of given string values
func (d *D) StrAssert(vs ...string) scalar.StrMapper {
	return scalar.StrFn(func(s scalar.Str) (scalar.Str, error) { return requireStr("assert", s, true, !d.Options.Force, vs...) })
}

// StrValidate validates that actual value is one of given string values
func (d *D) StrValidate(vs ...string) scalar.StrMapper {
	return scalar.StrFn(func(s scalar.Str) (scalar.Str, error) { return requireStr("validate", s, true, false, vs...) })
}

// Require/Assert/ValidateRange Str

func requireRangeStr(name string, s scalar.Str, desc bool, fail bool, start, end string) (scalar.Str, error) {
	a := s.Actual
	if a >= start && a <= end {
		if desc {
			s.Description = "valid"
		}
		return s, nil
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Str range %v-%v", name, start, end)
	}
	return s, nil
}

// StrRequireRange require that actual value is in range
func (d *D) StrRequireRange(start, end string) scalar.StrMapper {
	return scalar.StrFn(func(s scalar.Str) (scalar.Str, error) { return requireRangeStr("require", s, false, true, start, end) })
}

// StrAssertRange asserts that actual value is in range
func (d *D) StrAssertRange(start, end string) scalar.StrMapper {
	return scalar.StrFn(func(s scalar.Str) (scalar.Str, error) {
		return requireRangeStr("assert", s, true, !d.Options.Force, start, end)
	})
}

// StrValidateRange validates that actual value is in range
func (d *D) StrValidateRange(start, end string) scalar.StrMapper {
	return scalar.StrFn(func(s scalar.Str) (scalar.Str, error) { return requireRangeStr("validate", s, true, false, start, end) })
}

// Require/Assert/Validate Uint

func requireUint(name string, s scalar.Uint, desc bool, fail bool, vs ...uint64) (scalar.Uint, error) {
	a := s.Actual
	for _, b := range vs {
		if a == b {
			if desc {
				s.Description = "valid"
			}
			return s, nil
		}
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Uint", name)
	}
	return s, nil
}

// UintRequire that actual value is one of given uint64 values
func (d *D) UintRequire(vs ...uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) { return requireUint("require", s, false, true, vs...) })
}

// UintAssert validate and asserts that actual value is one of given uint64 values
func (d *D) UintAssert(vs ...uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
		return requireUint("assert", s, true, !d.Options.Force, vs...)
	})
}

// UintValidate validates that actual value is one of given uint64 values
func (d *D) UintValidate(vs ...uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) { return requireUint("validate", s, true, false, vs...) })
}

// Require/Assert/ValidateRange Uint

func requireRangeUint(name string, s scalar.Uint, desc bool, fail bool, start, end uint64) (scalar.Uint, error) {
	a := s.Actual
	if a >= start && a <= end {
		if desc {
			s.Description = "valid"
		}
		return s, nil
	}
	if desc {
		s.Description = "invalid"
	}
	if fail {
		return s, fmt.Errorf("failed to %s Uint range %v-%v", name, start, end)
	}
	return s, nil
}

// UintRequireRange require that actual value is in range
func (d *D) UintRequireRange(start, end uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
		return requireRangeUint("require", s, false, true, start, end)
	})
}

// UintAssertRange asserts that actual value is in range
func (d *D) UintAssertRange(start, end uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
		return requireRangeUint("assert", s, true, !d.Options.Force, start, end)
	})
}

// UintValidateRange validates that actual value is in range
func (d *D) UintValidateRange(start, end uint64) scalar.UintMapper {
	return scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
		return requireRangeUint("validate", s, true, false, start, end)
	})
}

// Reader RawLen

// TryRawLen tries to read nBits raw bits
func (d *D) TryRawLen(nBits int64) (bitio.ReaderAtSeeker, error) { return d.tryBitBuf(nBits) }

// RawLen reads nBits raw bits
func (d *D) RawLen(nBits int64) bitio.ReaderAtSeeker {
	v, err := d.tryBitBuf(nBits)
	if err != nil {
		d.IOPanic(err, "", "RawLen")
	}
	return v
}

// TryFieldScalarRawLen tries to add a field and read nBits raw bits
func (d *D) TryFieldScalarRawLen(name string, nBits int64, sms ...scalar.BitBufMapper) (*scalar.BitBuf, error) {
	s, err := d.TryFieldScalarBitBufFn(name, func(d *D) (scalar.BitBuf, error) {
		v, err := d.tryBitBuf(nBits)
		return scalar.BitBuf{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarRawLen adds a field and reads nBits raw bits
func (d *D) FieldScalarRawLen(name string, nBits int64, sms ...scalar.BitBufMapper) *scalar.BitBuf {
	s, err := d.TryFieldScalarRawLen(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "RawLen")
	}
	return s
}

// TryFieldRawLen tries to add a field and read nBits raw bits
func (d *D) TryFieldRawLen(name string, nBits int64, sms ...scalar.BitBufMapper) (bitio.ReaderAtSeeker, error) {
	s, err := d.TryFieldScalarRawLen(name, nBits, sms...)
	return s.Actual, err
}

// FieldRawLen adds a field and reads nBits raw bits
func (d *D) FieldRawLen(name string, nBits int64, sms ...scalar.BitBufMapper) bitio.ReaderAtSeeker {
	return d.FieldScalarRawLen(name, nBits, sms...).Actual
}

// Reader Bool

// TryBool tries to read 1 bit boolean
func (d *D) TryBool() (bool, error) { return d.tryBool() }

// Bool reads 1 bit boolean
func (d *D) Bool() bool {
	v, err := d.tryBool()
	if err != nil {
		d.IOPanic(err, "", "Bool")
	}
	return v
}

// TryFieldScalarBool tries to add a field and read 1 bit boolean
func (d *D) TryFieldScalarBool(name string, sms ...scalar.BoolMapper) (*scalar.Bool, error) {
	s, err := d.TryFieldScalarBoolFn(name, func(d *D) (scalar.Bool, error) {
		v, err := d.tryBool()
		return scalar.Bool{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarBool adds a field and reads 1 bit boolean
func (d *D) FieldScalarBool(name string, sms ...scalar.BoolMapper) *scalar.Bool {
	s, err := d.TryFieldScalarBool(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "Bool")
	}
	return s
}

// TryFieldBool tries to add a field and read 1 bit boolean
func (d *D) TryFieldBool(name string, sms ...scalar.BoolMapper) (bool, error) {
	s, err := d.TryFieldScalarBool(name, sms...)
	return s.Actual, err
}

// FieldBool adds a field and reads 1 bit boolean
func (d *D) FieldBool(name string, sms ...scalar.BoolMapper) bool {
	return d.FieldScalarBool(name, sms...).Actual
}

// Reader U

// TryU tries to read nBits bits unsigned integer in current endian
func (d *D) TryU(nBits int) (uint64, error) { return d.tryUEndian(nBits, d.Endian) }

// U reads nBits bits unsigned integer in current endian
func (d *D) U(nBits int) uint64 {
	v, err := d.tryUEndian(nBits, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U")
	}
	return v
}

// TryFieldScalarU tries to add a field and read nBits bits unsigned integer in current endian
func (d *D) TryFieldScalarU(name string, nBits int, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(nBits, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU adds a field and reads nBits bits unsigned integer in current endian
func (d *D) FieldScalarU(name string, nBits int, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "U")
	}
	return s
}

// TryFieldU tries to add a field and read nBits bits unsigned integer in current endian
func (d *D) TryFieldU(name string, nBits int, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU(name, nBits, sms...)
	return s.Actual, err
}

// FieldU adds a field and reads nBits bits unsigned integer in current endian
func (d *D) FieldU(name string, nBits int, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU(name, nBits, sms...).Actual
}

// Reader UE

// TryUE tries to read nBits unsigned integer in specified endian
func (d *D) TryUE(nBits int, endian Endian) (uint64, error) { return d.tryUEndian(nBits, endian) }

// UE reads nBits unsigned integer in specified endian
func (d *D) UE(nBits int, endian Endian) uint64 {
	v, err := d.tryUEndian(nBits, endian)
	if err != nil {
		d.IOPanic(err, "", "UE")
	}
	return v
}

// TryFieldScalarUE tries to add a field and read nBits unsigned integer in specified endian
func (d *D) TryFieldScalarUE(name string, nBits int, endian Endian, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(nBits, endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUE adds a field and reads nBits unsigned integer in specified endian
func (d *D) FieldScalarUE(name string, nBits int, endian Endian, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarUE(name, nBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "UE")
	}
	return s
}

// TryFieldUE tries to add a field and read nBits unsigned integer in specified endian
func (d *D) TryFieldUE(name string, nBits int, endian Endian, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarUE(name, nBits, endian, sms...)
	return s.Actual, err
}

// FieldUE adds a field and reads nBits unsigned integer in specified endian
func (d *D) FieldUE(name string, nBits int, endian Endian, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarUE(name, nBits, endian, sms...).Actual
}

// Reader U1

// TryU1 tries to read 1 bit unsigned integer in current endian
func (d *D) TryU1() (uint64, error) { return d.tryUEndian(1, d.Endian) }

// U1 reads 1 bit unsigned integer in current endian
func (d *D) U1() uint64 {
	v, err := d.tryUEndian(1, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U1")
	}
	return v
}

// TryFieldScalarU1 tries to add a field and read 1 bit unsigned integer in current endian
func (d *D) TryFieldScalarU1(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(1, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU1 adds a field and reads 1 bit unsigned integer in current endian
func (d *D) FieldScalarU1(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU1(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U1")
	}
	return s
}

// TryFieldU1 tries to add a field and read 1 bit unsigned integer in current endian
func (d *D) TryFieldU1(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU1(name, sms...)
	return s.Actual, err
}

// FieldU1 adds a field and reads 1 bit unsigned integer in current endian
func (d *D) FieldU1(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU1(name, sms...).Actual
}

// Reader U2

// TryU2 tries to read 2 bit unsigned integer in current endian
func (d *D) TryU2() (uint64, error) { return d.tryUEndian(2, d.Endian) }

// U2 reads 2 bit unsigned integer in current endian
func (d *D) U2() uint64 {
	v, err := d.tryUEndian(2, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U2")
	}
	return v
}

// TryFieldScalarU2 tries to add a field and read 2 bit unsigned integer in current endian
func (d *D) TryFieldScalarU2(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(2, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU2 adds a field and reads 2 bit unsigned integer in current endian
func (d *D) FieldScalarU2(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU2(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U2")
	}
	return s
}

// TryFieldU2 tries to add a field and read 2 bit unsigned integer in current endian
func (d *D) TryFieldU2(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU2(name, sms...)
	return s.Actual, err
}

// FieldU2 adds a field and reads 2 bit unsigned integer in current endian
func (d *D) FieldU2(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU2(name, sms...).Actual
}

// Reader U3

// TryU3 tries to read 3 bit unsigned integer in current endian
func (d *D) TryU3() (uint64, error) { return d.tryUEndian(3, d.Endian) }

// U3 reads 3 bit unsigned integer in current endian
func (d *D) U3() uint64 {
	v, err := d.tryUEndian(3, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U3")
	}
	return v
}

// TryFieldScalarU3 tries to add a field and read 3 bit unsigned integer in current endian
func (d *D) TryFieldScalarU3(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(3, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU3 adds a field and reads 3 bit unsigned integer in current endian
func (d *D) FieldScalarU3(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU3(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U3")
	}
	return s
}

// TryFieldU3 tries to add a field and read 3 bit unsigned integer in current endian
func (d *D) TryFieldU3(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU3(name, sms...)
	return s.Actual, err
}

// FieldU3 adds a field and reads 3 bit unsigned integer in current endian
func (d *D) FieldU3(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU3(name, sms...).Actual
}

// Reader U4

// TryU4 tries to read 4 bit unsigned integer in current endian
func (d *D) TryU4() (uint64, error) { return d.tryUEndian(4, d.Endian) }

// U4 reads 4 bit unsigned integer in current endian
func (d *D) U4() uint64 {
	v, err := d.tryUEndian(4, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U4")
	}
	return v
}

// TryFieldScalarU4 tries to add a field and read 4 bit unsigned integer in current endian
func (d *D) TryFieldScalarU4(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(4, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU4 adds a field and reads 4 bit unsigned integer in current endian
func (d *D) FieldScalarU4(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU4(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U4")
	}
	return s
}

// TryFieldU4 tries to add a field and read 4 bit unsigned integer in current endian
func (d *D) TryFieldU4(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU4(name, sms...)
	return s.Actual, err
}

// FieldU4 adds a field and reads 4 bit unsigned integer in current endian
func (d *D) FieldU4(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU4(name, sms...).Actual
}

// Reader U5

// TryU5 tries to read 5 bit unsigned integer in current endian
func (d *D) TryU5() (uint64, error) { return d.tryUEndian(5, d.Endian) }

// U5 reads 5 bit unsigned integer in current endian
func (d *D) U5() uint64 {
	v, err := d.tryUEndian(5, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U5")
	}
	return v
}

// TryFieldScalarU5 tries to add a field and read 5 bit unsigned integer in current endian
func (d *D) TryFieldScalarU5(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(5, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU5 adds a field and reads 5 bit unsigned integer in current endian
func (d *D) FieldScalarU5(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU5(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U5")
	}
	return s
}

// TryFieldU5 tries to add a field and read 5 bit unsigned integer in current endian
func (d *D) TryFieldU5(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU5(name, sms...)
	return s.Actual, err
}

// FieldU5 adds a field and reads 5 bit unsigned integer in current endian
func (d *D) FieldU5(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU5(name, sms...).Actual
}

// Reader U6

// TryU6 tries to read 6 bit unsigned integer in current endian
func (d *D) TryU6() (uint64, error) { return d.tryUEndian(6, d.Endian) }

// U6 reads 6 bit unsigned integer in current endian
func (d *D) U6() uint64 {
	v, err := d.tryUEndian(6, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U6")
	}
	return v
}

// TryFieldScalarU6 tries to add a field and read 6 bit unsigned integer in current endian
func (d *D) TryFieldScalarU6(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(6, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU6 adds a field and reads 6 bit unsigned integer in current endian
func (d *D) FieldScalarU6(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU6(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U6")
	}
	return s
}

// TryFieldU6 tries to add a field and read 6 bit unsigned integer in current endian
func (d *D) TryFieldU6(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU6(name, sms...)
	return s.Actual, err
}

// FieldU6 adds a field and reads 6 bit unsigned integer in current endian
func (d *D) FieldU6(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU6(name, sms...).Actual
}

// Reader U7

// TryU7 tries to read 7 bit unsigned integer in current endian
func (d *D) TryU7() (uint64, error) { return d.tryUEndian(7, d.Endian) }

// U7 reads 7 bit unsigned integer in current endian
func (d *D) U7() uint64 {
	v, err := d.tryUEndian(7, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U7")
	}
	return v
}

// TryFieldScalarU7 tries to add a field and read 7 bit unsigned integer in current endian
func (d *D) TryFieldScalarU7(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(7, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU7 adds a field and reads 7 bit unsigned integer in current endian
func (d *D) FieldScalarU7(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU7(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U7")
	}
	return s
}

// TryFieldU7 tries to add a field and read 7 bit unsigned integer in current endian
func (d *D) TryFieldU7(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU7(name, sms...)
	return s.Actual, err
}

// FieldU7 adds a field and reads 7 bit unsigned integer in current endian
func (d *D) FieldU7(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU7(name, sms...).Actual
}

// Reader U8

// TryU8 tries to read 8 bit unsigned integer in current endian
func (d *D) TryU8() (uint64, error) { return d.tryUEndian(8, d.Endian) }

// U8 reads 8 bit unsigned integer in current endian
func (d *D) U8() uint64 {
	v, err := d.tryUEndian(8, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U8")
	}
	return v
}

// TryFieldScalarU8 tries to add a field and read 8 bit unsigned integer in current endian
func (d *D) TryFieldScalarU8(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(8, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU8 adds a field and reads 8 bit unsigned integer in current endian
func (d *D) FieldScalarU8(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU8(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U8")
	}
	return s
}

// TryFieldU8 tries to add a field and read 8 bit unsigned integer in current endian
func (d *D) TryFieldU8(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU8(name, sms...)
	return s.Actual, err
}

// FieldU8 adds a field and reads 8 bit unsigned integer in current endian
func (d *D) FieldU8(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU8(name, sms...).Actual
}

// Reader U16

// TryU16 tries to read 16 bit unsigned integer in current endian
func (d *D) TryU16() (uint64, error) { return d.tryUEndian(16, d.Endian) }

// U16 reads 16 bit unsigned integer in current endian
func (d *D) U16() uint64 {
	v, err := d.tryUEndian(16, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U16")
	}
	return v
}

// TryFieldScalarU16 tries to add a field and read 16 bit unsigned integer in current endian
func (d *D) TryFieldScalarU16(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(16, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU16 adds a field and reads 16 bit unsigned integer in current endian
func (d *D) FieldScalarU16(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU16(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U16")
	}
	return s
}

// TryFieldU16 tries to add a field and read 16 bit unsigned integer in current endian
func (d *D) TryFieldU16(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU16(name, sms...)
	return s.Actual, err
}

// FieldU16 adds a field and reads 16 bit unsigned integer in current endian
func (d *D) FieldU16(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU16(name, sms...).Actual
}

// Reader U24

// TryU24 tries to read 24 bit unsigned integer in current endian
func (d *D) TryU24() (uint64, error) { return d.tryUEndian(24, d.Endian) }

// U24 reads 24 bit unsigned integer in current endian
func (d *D) U24() uint64 {
	v, err := d.tryUEndian(24, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U24")
	}
	return v
}

// TryFieldScalarU24 tries to add a field and read 24 bit unsigned integer in current endian
func (d *D) TryFieldScalarU24(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(24, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU24 adds a field and reads 24 bit unsigned integer in current endian
func (d *D) FieldScalarU24(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU24(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U24")
	}
	return s
}

// TryFieldU24 tries to add a field and read 24 bit unsigned integer in current endian
func (d *D) TryFieldU24(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU24(name, sms...)
	return s.Actual, err
}

// FieldU24 adds a field and reads 24 bit unsigned integer in current endian
func (d *D) FieldU24(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU24(name, sms...).Actual
}

// Reader U32

// TryU32 tries to read 32 bit unsigned integer in current endian
func (d *D) TryU32() (uint64, error) { return d.tryUEndian(32, d.Endian) }

// U32 reads 32 bit unsigned integer in current endian
func (d *D) U32() uint64 {
	v, err := d.tryUEndian(32, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U32")
	}
	return v
}

// TryFieldScalarU32 tries to add a field and read 32 bit unsigned integer in current endian
func (d *D) TryFieldScalarU32(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(32, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU32 adds a field and reads 32 bit unsigned integer in current endian
func (d *D) FieldScalarU32(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU32(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U32")
	}
	return s
}

// TryFieldU32 tries to add a field and read 32 bit unsigned integer in current endian
func (d *D) TryFieldU32(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU32(name, sms...)
	return s.Actual, err
}

// FieldU32 adds a field and reads 32 bit unsigned integer in current endian
func (d *D) FieldU32(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU32(name, sms...).Actual
}

// Reader U64

// TryU64 tries to read 64 bit unsigned integer in current endian
func (d *D) TryU64() (uint64, error) { return d.tryUEndian(64, d.Endian) }

// U64 reads 64 bit unsigned integer in current endian
func (d *D) U64() uint64 {
	v, err := d.tryUEndian(64, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "U64")
	}
	return v
}

// TryFieldScalarU64 tries to add a field and read 64 bit unsigned integer in current endian
func (d *D) TryFieldScalarU64(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(64, d.Endian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU64 adds a field and reads 64 bit unsigned integer in current endian
func (d *D) FieldScalarU64(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU64(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U64")
	}
	return s
}

// TryFieldU64 tries to add a field and read 64 bit unsigned integer in current endian
func (d *D) TryFieldU64(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU64(name, sms...)
	return s.Actual, err
}

// FieldU64 adds a field and reads 64 bit unsigned integer in current endian
func (d *D) FieldU64(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU64(name, sms...).Actual
}

// Reader U8LE

// TryU8LE tries to read 8 bit unsigned integer in little-endian
func (d *D) TryU8LE() (uint64, error) { return d.tryUEndian(8, LittleEndian) }

// U8LE reads 8 bit unsigned integer in little-endian
func (d *D) U8LE() uint64 {
	v, err := d.tryUEndian(8, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "U8LE")
	}
	return v
}

// TryFieldScalarU8LE tries to add a field and read 8 bit unsigned integer in little-endian
func (d *D) TryFieldScalarU8LE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(8, LittleEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU8LE adds a field and reads 8 bit unsigned integer in little-endian
func (d *D) FieldScalarU8LE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU8LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U8LE")
	}
	return s
}

// TryFieldU8LE tries to add a field and read 8 bit unsigned integer in little-endian
func (d *D) TryFieldU8LE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU8LE(name, sms...)
	return s.Actual, err
}

// FieldU8LE adds a field and reads 8 bit unsigned integer in little-endian
func (d *D) FieldU8LE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU8LE(name, sms...).Actual
}

// Reader U16LE

// TryU16LE tries to read 16 bit unsigned integer in little-endian
func (d *D) TryU16LE() (uint64, error) { return d.tryUEndian(16, LittleEndian) }

// U16LE reads 16 bit unsigned integer in little-endian
func (d *D) U16LE() uint64 {
	v, err := d.tryUEndian(16, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "U16LE")
	}
	return v
}

// TryFieldScalarU16LE tries to add a field and read 16 bit unsigned integer in little-endian
func (d *D) TryFieldScalarU16LE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(16, LittleEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU16LE adds a field and reads 16 bit unsigned integer in little-endian
func (d *D) FieldScalarU16LE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU16LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U16LE")
	}
	return s
}

// TryFieldU16LE tries to add a field and read 16 bit unsigned integer in little-endian
func (d *D) TryFieldU16LE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU16LE(name, sms...)
	return s.Actual, err
}

// FieldU16LE adds a field and reads 16 bit unsigned integer in little-endian
func (d *D) FieldU16LE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU16LE(name, sms...).Actual
}

// Reader U24LE

// TryU24LE tries to read 24 bit unsigned integer in little-endian
func (d *D) TryU24LE() (uint64, error) { return d.tryUEndian(24, LittleEndian) }

// U24LE reads 24 bit unsigned integer in little-endian
func (d *D) U24LE() uint64 {
	v, err := d.tryUEndian(24, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "U24LE")
	}
	return v
}

// TryFieldScalarU24LE tries to add a field and read 24 bit unsigned integer in little-endian
func (d *D) TryFieldScalarU24LE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(24, LittleEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU24LE adds a field and reads 24 bit unsigned integer in little-endian
func (d *D) FieldScalarU24LE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU24LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U24LE")
	}
	return s
}

// TryFieldU24LE tries to add a field and read 24 bit unsigned integer in little-endian
func (d *D) TryFieldU24LE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU24LE(name, sms...)
	return s.Actual, err
}

// FieldU24LE adds a field and reads 24 bit unsigned integer in little-endian
func (d *D) FieldU24LE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU24LE(name, sms...).Actual
}

// Reader U32LE

// TryU32LE tries to read 32 bit unsigned integer in little-endian
func (d *D) TryU32LE() (uint64, error) { return d.tryUEndian(32, LittleEndian) }

// U32LE reads 32 bit unsigned integer in little-endian
func (d *D) U32LE() uint64 {
	v, err := d.tryUEndian(32, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "U32LE")
	}
	return v
}

// TryFieldScalarU32LE tries to add a field and read 32 bit unsigned integer in little-endian
func (d *D) TryFieldScalarU32LE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(32, LittleEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU32LE adds a field and reads 32 bit unsigned integer in little-endian
func (d *D) FieldScalarU32LE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU32LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U32LE")
	}
	return s
}

// TryFieldU32LE tries to add a field and read 32 bit unsigned integer in little-endian
func (d *D) TryFieldU32LE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU32LE(name, sms...)
	return s.Actual, err
}

// FieldU32LE adds a field and reads 32 bit unsigned integer in little-endian
func (d *D) FieldU32LE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU32LE(name, sms...).Actual
}

// Reader U64LE

// TryU64LE tries to read 64 bit unsigned integer in little-endian
func (d *D) TryU64LE() (uint64, error) { return d.tryUEndian(64, LittleEndian) }

// U64LE reads 64 bit unsigned integer in little-endian
func (d *D) U64LE() uint64 {
	v, err := d.tryUEndian(64, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "U64LE")
	}
	return v
}

// TryFieldScalarU64LE tries to add a field and read 64 bit unsigned integer in little-endian
func (d *D) TryFieldScalarU64LE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(64, LittleEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU64LE adds a field and reads 64 bit unsigned integer in little-endian
func (d *D) FieldScalarU64LE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU64LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U64LE")
	}
	return s
}

// TryFieldU64LE tries to add a field and read 64 bit unsigned integer in little-endian
func (d *D) TryFieldU64LE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU64LE(name, sms...)
	return s.Actual, err
}

// FieldU64LE adds a field and reads 64 bit unsigned integer in little-endian
func (d *D) FieldU64LE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU64LE(name, sms...).Actual
}

// Reader U8BE

// TryU8BE tries to read 8 bit unsigned integer in big-endian
func (d *D) TryU8BE() (uint64, error) { return d.tryUEndian(8, BigEndian) }

// U8BE reads 8 bit unsigned integer in big-endian
func (d *D) U8BE() uint64 {
	v, err := d.tryUEndian(8, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "U8BE")
	}
	return v
}

// TryFieldScalarU8BE tries to add a field and read 8 bit unsigned integer in big-endian
func (d *D) TryFieldScalarU8BE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(8, BigEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU8BE adds a field and reads 8 bit unsigned integer in big-endian
func (d *D) FieldScalarU8BE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU8BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U8BE")
	}
	return s
}

// TryFieldU8BE tries to add a field and read 8 bit unsigned integer in big-endian
func (d *D) TryFieldU8BE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU8BE(name, sms...)
	return s.Actual, err
}

// FieldU8BE adds a field and reads 8 bit unsigned integer in big-endian
func (d *D) FieldU8BE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU8BE(name, sms...).Actual
}

// Reader U16BE

// TryU16BE tries to read 16 bit unsigned integer in big-endian
func (d *D) TryU16BE() (uint64, error) { return d.tryUEndian(16, BigEndian) }

// U16BE reads 16 bit unsigned integer in big-endian
func (d *D) U16BE() uint64 {
	v, err := d.tryUEndian(16, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "U16BE")
	}
	return v
}

// TryFieldScalarU16BE tries to add a field and read 16 bit unsigned integer in big-endian
func (d *D) TryFieldScalarU16BE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(16, BigEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU16BE adds a field and reads 16 bit unsigned integer in big-endian
func (d *D) FieldScalarU16BE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU16BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U16BE")
	}
	return s
}

// TryFieldU16BE tries to add a field and read 16 bit unsigned integer in big-endian
func (d *D) TryFieldU16BE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU16BE(name, sms...)
	return s.Actual, err
}

// FieldU16BE adds a field and reads 16 bit unsigned integer in big-endian
func (d *D) FieldU16BE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU16BE(name, sms...).Actual
}

// Reader U24BE

// TryU24BE tries to read 24 bit unsigned integer in big-endian
func (d *D) TryU24BE() (uint64, error) { return d.tryUEndian(24, BigEndian) }

// U24BE reads 24 bit unsigned integer in big-endian
func (d *D) U24BE() uint64 {
	v, err := d.tryUEndian(24, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "U24BE")
	}
	return v
}

// TryFieldScalarU24BE tries to add a field and read 24 bit unsigned integer in big-endian
func (d *D) TryFieldScalarU24BE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(24, BigEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU24BE adds a field and reads 24 bit unsigned integer in big-endian
func (d *D) FieldScalarU24BE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU24BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U24BE")
	}
	return s
}

// TryFieldU24BE tries to add a field and read 24 bit unsigned integer in big-endian
func (d *D) TryFieldU24BE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU24BE(name, sms...)
	return s.Actual, err
}

// FieldU24BE adds a field and reads 24 bit unsigned integer in big-endian
func (d *D) FieldU24BE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU24BE(name, sms...).Actual
}

// Reader U32BE

// TryU32BE tries to read 32 bit unsigned integer in big-endian
func (d *D) TryU32BE() (uint64, error) { return d.tryUEndian(32, BigEndian) }

// U32BE reads 32 bit unsigned integer in big-endian
func (d *D) U32BE() uint64 {
	v, err := d.tryUEndian(32, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "U32BE")
	}
	return v
}

// TryFieldScalarU32BE tries to add a field and read 32 bit unsigned integer in big-endian
func (d *D) TryFieldScalarU32BE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(32, BigEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU32BE adds a field and reads 32 bit unsigned integer in big-endian
func (d *D) FieldScalarU32BE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU32BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U32BE")
	}
	return s
}

// TryFieldU32BE tries to add a field and read 32 bit unsigned integer in big-endian
func (d *D) TryFieldU32BE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU32BE(name, sms...)
	return s.Actual, err
}

// FieldU32BE adds a field and reads 32 bit unsigned integer in big-endian
func (d *D) FieldU32BE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU32BE(name, sms...).Actual
}

// Reader U64BE

// TryU64BE tries to read 64 bit unsigned integer in big-endian
func (d *D) TryU64BE() (uint64, error) { return d.tryUEndian(64, BigEndian) }

// U64BE reads 64 bit unsigned integer in big-endian
func (d *D) U64BE() uint64 {
	v, err := d.tryUEndian(64, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "U64BE")
	}
	return v
}

// TryFieldScalarU64BE tries to add a field and read 64 bit unsigned integer in big-endian
func (d *D) TryFieldScalarU64BE(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUEndian(64, BigEndian)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarU64BE adds a field and reads 64 bit unsigned integer in big-endian
func (d *D) FieldScalarU64BE(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarU64BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "U64BE")
	}
	return s
}

// TryFieldU64BE tries to add a field and read 64 bit unsigned integer in big-endian
func (d *D) TryFieldU64BE(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarU64BE(name, sms...)
	return s.Actual, err
}

// FieldU64BE adds a field and reads 64 bit unsigned integer in big-endian
func (d *D) FieldU64BE(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarU64BE(name, sms...).Actual
}

// Reader S

// TryS tries to read nBits bits signed integer in current endian
func (d *D) TryS(nBits int) (int64, error) { return d.trySEndian(nBits, d.Endian) }

// S reads nBits bits signed integer in current endian
func (d *D) S(nBits int) int64 {
	v, err := d.trySEndian(nBits, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S")
	}
	return v
}

// TryFieldScalarS tries to add a field and read nBits bits signed integer in current endian
func (d *D) TryFieldScalarS(name string, nBits int, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(nBits, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS adds a field and reads nBits bits signed integer in current endian
func (d *D) FieldScalarS(name string, nBits int, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "S")
	}
	return s
}

// TryFieldS tries to add a field and read nBits bits signed integer in current endian
func (d *D) TryFieldS(name string, nBits int, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS(name, nBits, sms...)
	return s.Actual, err
}

// FieldS adds a field and reads nBits bits signed integer in current endian
func (d *D) FieldS(name string, nBits int, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS(name, nBits, sms...).Actual
}

// Reader SE

// TrySE tries to read nBits signed integer in specified endian
func (d *D) TrySE(nBits int, endian Endian) (int64, error) { return d.trySEndian(nBits, endian) }

// SE reads nBits signed integer in specified endian
func (d *D) SE(nBits int, endian Endian) int64 {
	v, err := d.trySEndian(nBits, endian)
	if err != nil {
		d.IOPanic(err, "", "SE")
	}
	return v
}

// TryFieldScalarSE tries to add a field and read nBits signed integer in specified endian
func (d *D) TryFieldScalarSE(name string, nBits int, endian Endian, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(nBits, endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarSE adds a field and reads nBits signed integer in specified endian
func (d *D) FieldScalarSE(name string, nBits int, endian Endian, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarSE(name, nBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "SE")
	}
	return s
}

// TryFieldSE tries to add a field and read nBits signed integer in specified endian
func (d *D) TryFieldSE(name string, nBits int, endian Endian, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarSE(name, nBits, endian, sms...)
	return s.Actual, err
}

// FieldSE adds a field and reads nBits signed integer in specified endian
func (d *D) FieldSE(name string, nBits int, endian Endian, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarSE(name, nBits, endian, sms...).Actual
}

// Reader S1

// TryS1 tries to read 1 bit signed integer in current endian
func (d *D) TryS1() (int64, error) { return d.trySEndian(1, d.Endian) }

// S1 reads 1 bit signed integer in current endian
func (d *D) S1() int64 {
	v, err := d.trySEndian(1, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S1")
	}
	return v
}

// TryFieldScalarS1 tries to add a field and read 1 bit signed integer in current endian
func (d *D) TryFieldScalarS1(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(1, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS1 adds a field and reads 1 bit signed integer in current endian
func (d *D) FieldScalarS1(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS1(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S1")
	}
	return s
}

// TryFieldS1 tries to add a field and read 1 bit signed integer in current endian
func (d *D) TryFieldS1(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS1(name, sms...)
	return s.Actual, err
}

// FieldS1 adds a field and reads 1 bit signed integer in current endian
func (d *D) FieldS1(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS1(name, sms...).Actual
}

// Reader S2

// TryS2 tries to read 2 bit signed integer in current endian
func (d *D) TryS2() (int64, error) { return d.trySEndian(2, d.Endian) }

// S2 reads 2 bit signed integer in current endian
func (d *D) S2() int64 {
	v, err := d.trySEndian(2, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S2")
	}
	return v
}

// TryFieldScalarS2 tries to add a field and read 2 bit signed integer in current endian
func (d *D) TryFieldScalarS2(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(2, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS2 adds a field and reads 2 bit signed integer in current endian
func (d *D) FieldScalarS2(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS2(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S2")
	}
	return s
}

// TryFieldS2 tries to add a field and read 2 bit signed integer in current endian
func (d *D) TryFieldS2(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS2(name, sms...)
	return s.Actual, err
}

// FieldS2 adds a field and reads 2 bit signed integer in current endian
func (d *D) FieldS2(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS2(name, sms...).Actual
}

// Reader S3

// TryS3 tries to read 3 bit signed integer in current endian
func (d *D) TryS3() (int64, error) { return d.trySEndian(3, d.Endian) }

// S3 reads 3 bit signed integer in current endian
func (d *D) S3() int64 {
	v, err := d.trySEndian(3, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S3")
	}
	return v
}

// TryFieldScalarS3 tries to add a field and read 3 bit signed integer in current endian
func (d *D) TryFieldScalarS3(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(3, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS3 adds a field and reads 3 bit signed integer in current endian
func (d *D) FieldScalarS3(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS3(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S3")
	}
	return s
}

// TryFieldS3 tries to add a field and read 3 bit signed integer in current endian
func (d *D) TryFieldS3(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS3(name, sms...)
	return s.Actual, err
}

// FieldS3 adds a field and reads 3 bit signed integer in current endian
func (d *D) FieldS3(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS3(name, sms...).Actual
}

// Reader S4

// TryS4 tries to read 4 bit signed integer in current endian
func (d *D) TryS4() (int64, error) { return d.trySEndian(4, d.Endian) }

// S4 reads 4 bit signed integer in current endian
func (d *D) S4() int64 {
	v, err := d.trySEndian(4, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S4")
	}
	return v
}

// TryFieldScalarS4 tries to add a field and read 4 bit signed integer in current endian
func (d *D) TryFieldScalarS4(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(4, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS4 adds a field and reads 4 bit signed integer in current endian
func (d *D) FieldScalarS4(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS4(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S4")
	}
	return s
}

// TryFieldS4 tries to add a field and read 4 bit signed integer in current endian
func (d *D) TryFieldS4(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS4(name, sms...)
	return s.Actual, err
}

// FieldS4 adds a field and reads 4 bit signed integer in current endian
func (d *D) FieldS4(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS4(name, sms...).Actual
}

// Reader S5

// TryS5 tries to read 5 bit signed integer in current endian
func (d *D) TryS5() (int64, error) { return d.trySEndian(5, d.Endian) }

// S5 reads 5 bit signed integer in current endian
func (d *D) S5() int64 {
	v, err := d.trySEndian(5, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S5")
	}
	return v
}

// TryFieldScalarS5 tries to add a field and read 5 bit signed integer in current endian
func (d *D) TryFieldScalarS5(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(5, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS5 adds a field and reads 5 bit signed integer in current endian
func (d *D) FieldScalarS5(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS5(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S5")
	}
	return s
}

// TryFieldS5 tries to add a field and read 5 bit signed integer in current endian
func (d *D) TryFieldS5(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS5(name, sms...)
	return s.Actual, err
}

// FieldS5 adds a field and reads 5 bit signed integer in current endian
func (d *D) FieldS5(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS5(name, sms...).Actual
}

// Reader S6

// TryS6 tries to read 6 bit signed integer in current endian
func (d *D) TryS6() (int64, error) { return d.trySEndian(6, d.Endian) }

// S6 reads 6 bit signed integer in current endian
func (d *D) S6() int64 {
	v, err := d.trySEndian(6, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S6")
	}
	return v
}

// TryFieldScalarS6 tries to add a field and read 6 bit signed integer in current endian
func (d *D) TryFieldScalarS6(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(6, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS6 adds a field and reads 6 bit signed integer in current endian
func (d *D) FieldScalarS6(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS6(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S6")
	}
	return s
}

// TryFieldS6 tries to add a field and read 6 bit signed integer in current endian
func (d *D) TryFieldS6(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS6(name, sms...)
	return s.Actual, err
}

// FieldS6 adds a field and reads 6 bit signed integer in current endian
func (d *D) FieldS6(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS6(name, sms...).Actual
}

// Reader S7

// TryS7 tries to read 7 bit signed integer in current endian
func (d *D) TryS7() (int64, error) { return d.trySEndian(7, d.Endian) }

// S7 reads 7 bit signed integer in current endian
func (d *D) S7() int64 {
	v, err := d.trySEndian(7, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S7")
	}
	return v
}

// TryFieldScalarS7 tries to add a field and read 7 bit signed integer in current endian
func (d *D) TryFieldScalarS7(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(7, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS7 adds a field and reads 7 bit signed integer in current endian
func (d *D) FieldScalarS7(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS7(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S7")
	}
	return s
}

// TryFieldS7 tries to add a field and read 7 bit signed integer in current endian
func (d *D) TryFieldS7(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS7(name, sms...)
	return s.Actual, err
}

// FieldS7 adds a field and reads 7 bit signed integer in current endian
func (d *D) FieldS7(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS7(name, sms...).Actual
}

// Reader S8

// TryS8 tries to read 8 bit signed integer in current endian
func (d *D) TryS8() (int64, error) { return d.trySEndian(8, d.Endian) }

// S8 reads 8 bit signed integer in current endian
func (d *D) S8() int64 {
	v, err := d.trySEndian(8, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S8")
	}
	return v
}

// TryFieldScalarS8 tries to add a field and read 8 bit signed integer in current endian
func (d *D) TryFieldScalarS8(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(8, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS8 adds a field and reads 8 bit signed integer in current endian
func (d *D) FieldScalarS8(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS8(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S8")
	}
	return s
}

// TryFieldS8 tries to add a field and read 8 bit signed integer in current endian
func (d *D) TryFieldS8(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS8(name, sms...)
	return s.Actual, err
}

// FieldS8 adds a field and reads 8 bit signed integer in current endian
func (d *D) FieldS8(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS8(name, sms...).Actual
}

// Reader S16

// TryS16 tries to read 16 bit signed integer in current endian
func (d *D) TryS16() (int64, error) { return d.trySEndian(16, d.Endian) }

// S16 reads 16 bit signed integer in current endian
func (d *D) S16() int64 {
	v, err := d.trySEndian(16, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S16")
	}
	return v
}

// TryFieldScalarS16 tries to add a field and read 16 bit signed integer in current endian
func (d *D) TryFieldScalarS16(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(16, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS16 adds a field and reads 16 bit signed integer in current endian
func (d *D) FieldScalarS16(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS16(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S16")
	}
	return s
}

// TryFieldS16 tries to add a field and read 16 bit signed integer in current endian
func (d *D) TryFieldS16(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS16(name, sms...)
	return s.Actual, err
}

// FieldS16 adds a field and reads 16 bit signed integer in current endian
func (d *D) FieldS16(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS16(name, sms...).Actual
}

// Reader S24

// TryS24 tries to read 24 bit signed integer in current endian
func (d *D) TryS24() (int64, error) { return d.trySEndian(24, d.Endian) }

// S24 reads 24 bit signed integer in current endian
func (d *D) S24() int64 {
	v, err := d.trySEndian(24, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S24")
	}
	return v
}

// TryFieldScalarS24 tries to add a field and read 24 bit signed integer in current endian
func (d *D) TryFieldScalarS24(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(24, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS24 adds a field and reads 24 bit signed integer in current endian
func (d *D) FieldScalarS24(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS24(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S24")
	}
	return s
}

// TryFieldS24 tries to add a field and read 24 bit signed integer in current endian
func (d *D) TryFieldS24(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS24(name, sms...)
	return s.Actual, err
}

// FieldS24 adds a field and reads 24 bit signed integer in current endian
func (d *D) FieldS24(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS24(name, sms...).Actual
}

// Reader S32

// TryS32 tries to read 32 bit signed integer in current endian
func (d *D) TryS32() (int64, error) { return d.trySEndian(32, d.Endian) }

// S32 reads 32 bit signed integer in current endian
func (d *D) S32() int64 {
	v, err := d.trySEndian(32, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S32")
	}
	return v
}

// TryFieldScalarS32 tries to add a field and read 32 bit signed integer in current endian
func (d *D) TryFieldScalarS32(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(32, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS32 adds a field and reads 32 bit signed integer in current endian
func (d *D) FieldScalarS32(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS32(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S32")
	}
	return s
}

// TryFieldS32 tries to add a field and read 32 bit signed integer in current endian
func (d *D) TryFieldS32(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS32(name, sms...)
	return s.Actual, err
}

// FieldS32 adds a field and reads 32 bit signed integer in current endian
func (d *D) FieldS32(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS32(name, sms...).Actual
}

// Reader S64

// TryS64 tries to read 64 bit signed integer in current endian
func (d *D) TryS64() (int64, error) { return d.trySEndian(64, d.Endian) }

// S64 reads 64 bit signed integer in current endian
func (d *D) S64() int64 {
	v, err := d.trySEndian(64, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "S64")
	}
	return v
}

// TryFieldScalarS64 tries to add a field and read 64 bit signed integer in current endian
func (d *D) TryFieldScalarS64(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(64, d.Endian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS64 adds a field and reads 64 bit signed integer in current endian
func (d *D) FieldScalarS64(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS64(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S64")
	}
	return s
}

// TryFieldS64 tries to add a field and read 64 bit signed integer in current endian
func (d *D) TryFieldS64(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS64(name, sms...)
	return s.Actual, err
}

// FieldS64 adds a field and reads 64 bit signed integer in current endian
func (d *D) FieldS64(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS64(name, sms...).Actual
}

// Reader S8LE

// TryS8LE tries to read 8 bit signed integer in little-endian
func (d *D) TryS8LE() (int64, error) { return d.trySEndian(8, LittleEndian) }

// S8LE reads 8 bit signed integer in little-endian
func (d *D) S8LE() int64 {
	v, err := d.trySEndian(8, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "S8LE")
	}
	return v
}

// TryFieldScalarS8LE tries to add a field and read 8 bit signed integer in little-endian
func (d *D) TryFieldScalarS8LE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(8, LittleEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS8LE adds a field and reads 8 bit signed integer in little-endian
func (d *D) FieldScalarS8LE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS8LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S8LE")
	}
	return s
}

// TryFieldS8LE tries to add a field and read 8 bit signed integer in little-endian
func (d *D) TryFieldS8LE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS8LE(name, sms...)
	return s.Actual, err
}

// FieldS8LE adds a field and reads 8 bit signed integer in little-endian
func (d *D) FieldS8LE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS8LE(name, sms...).Actual
}

// Reader S16LE

// TryS16LE tries to read 16 bit signed integer in little-endian
func (d *D) TryS16LE() (int64, error) { return d.trySEndian(16, LittleEndian) }

// S16LE reads 16 bit signed integer in little-endian
func (d *D) S16LE() int64 {
	v, err := d.trySEndian(16, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "S16LE")
	}
	return v
}

// TryFieldScalarS16LE tries to add a field and read 16 bit signed integer in little-endian
func (d *D) TryFieldScalarS16LE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(16, LittleEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS16LE adds a field and reads 16 bit signed integer in little-endian
func (d *D) FieldScalarS16LE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS16LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S16LE")
	}
	return s
}

// TryFieldS16LE tries to add a field and read 16 bit signed integer in little-endian
func (d *D) TryFieldS16LE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS16LE(name, sms...)
	return s.Actual, err
}

// FieldS16LE adds a field and reads 16 bit signed integer in little-endian
func (d *D) FieldS16LE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS16LE(name, sms...).Actual
}

// Reader S24LE

// TryS24LE tries to read 24 bit signed integer in little-endian
func (d *D) TryS24LE() (int64, error) { return d.trySEndian(24, LittleEndian) }

// S24LE reads 24 bit signed integer in little-endian
func (d *D) S24LE() int64 {
	v, err := d.trySEndian(24, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "S24LE")
	}
	return v
}

// TryFieldScalarS24LE tries to add a field and read 24 bit signed integer in little-endian
func (d *D) TryFieldScalarS24LE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(24, LittleEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS24LE adds a field and reads 24 bit signed integer in little-endian
func (d *D) FieldScalarS24LE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS24LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S24LE")
	}
	return s
}

// TryFieldS24LE tries to add a field and read 24 bit signed integer in little-endian
func (d *D) TryFieldS24LE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS24LE(name, sms...)
	return s.Actual, err
}

// FieldS24LE adds a field and reads 24 bit signed integer in little-endian
func (d *D) FieldS24LE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS24LE(name, sms...).Actual
}

// Reader S32LE

// TryS32LE tries to read 32 bit signed integer in little-endian
func (d *D) TryS32LE() (int64, error) { return d.trySEndian(32, LittleEndian) }

// S32LE reads 32 bit signed integer in little-endian
func (d *D) S32LE() int64 {
	v, err := d.trySEndian(32, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "S32LE")
	}
	return v
}

// TryFieldScalarS32LE tries to add a field and read 32 bit signed integer in little-endian
func (d *D) TryFieldScalarS32LE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(32, LittleEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS32LE adds a field and reads 32 bit signed integer in little-endian
func (d *D) FieldScalarS32LE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS32LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S32LE")
	}
	return s
}

// TryFieldS32LE tries to add a field and read 32 bit signed integer in little-endian
func (d *D) TryFieldS32LE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS32LE(name, sms...)
	return s.Actual, err
}

// FieldS32LE adds a field and reads 32 bit signed integer in little-endian
func (d *D) FieldS32LE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS32LE(name, sms...).Actual
}

// Reader S64LE

// TryS64LE tries to read 64 bit signed integer in little-endian
func (d *D) TryS64LE() (int64, error) { return d.trySEndian(64, LittleEndian) }

// S64LE reads 64 bit signed integer in little-endian
func (d *D) S64LE() int64 {
	v, err := d.trySEndian(64, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "S64LE")
	}
	return v
}

// TryFieldScalarS64LE tries to add a field and read 64 bit signed integer in little-endian
func (d *D) TryFieldScalarS64LE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(64, LittleEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS64LE adds a field and reads 64 bit signed integer in little-endian
func (d *D) FieldScalarS64LE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS64LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S64LE")
	}
	return s
}

// TryFieldS64LE tries to add a field and read 64 bit signed integer in little-endian
func (d *D) TryFieldS64LE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS64LE(name, sms...)
	return s.Actual, err
}

// FieldS64LE adds a field and reads 64 bit signed integer in little-endian
func (d *D) FieldS64LE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS64LE(name, sms...).Actual
}

// Reader S8BE

// TryS8BE tries to read 8 bit signed integer in big-endian
func (d *D) TryS8BE() (int64, error) { return d.trySEndian(8, BigEndian) }

// S8BE reads 8 bit signed integer in big-endian
func (d *D) S8BE() int64 {
	v, err := d.trySEndian(8, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "S8BE")
	}
	return v
}

// TryFieldScalarS8BE tries to add a field and read 8 bit signed integer in big-endian
func (d *D) TryFieldScalarS8BE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(8, BigEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS8BE adds a field and reads 8 bit signed integer in big-endian
func (d *D) FieldScalarS8BE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS8BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S8BE")
	}
	return s
}

// TryFieldS8BE tries to add a field and read 8 bit signed integer in big-endian
func (d *D) TryFieldS8BE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS8BE(name, sms...)
	return s.Actual, err
}

// FieldS8BE adds a field and reads 8 bit signed integer in big-endian
func (d *D) FieldS8BE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS8BE(name, sms...).Actual
}

// Reader S16BE

// TryS16BE tries to read 16 bit signed integer in big-endian
func (d *D) TryS16BE() (int64, error) { return d.trySEndian(16, BigEndian) }

// S16BE reads 16 bit signed integer in big-endian
func (d *D) S16BE() int64 {
	v, err := d.trySEndian(16, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "S16BE")
	}
	return v
}

// TryFieldScalarS16BE tries to add a field and read 16 bit signed integer in big-endian
func (d *D) TryFieldScalarS16BE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(16, BigEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS16BE adds a field and reads 16 bit signed integer in big-endian
func (d *D) FieldScalarS16BE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS16BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S16BE")
	}
	return s
}

// TryFieldS16BE tries to add a field and read 16 bit signed integer in big-endian
func (d *D) TryFieldS16BE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS16BE(name, sms...)
	return s.Actual, err
}

// FieldS16BE adds a field and reads 16 bit signed integer in big-endian
func (d *D) FieldS16BE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS16BE(name, sms...).Actual
}

// Reader S24BE

// TryS24BE tries to read 24 bit signed integer in big-endian
func (d *D) TryS24BE() (int64, error) { return d.trySEndian(24, BigEndian) }

// S24BE reads 24 bit signed integer in big-endian
func (d *D) S24BE() int64 {
	v, err := d.trySEndian(24, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "S24BE")
	}
	return v
}

// TryFieldScalarS24BE tries to add a field and read 24 bit signed integer in big-endian
func (d *D) TryFieldScalarS24BE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(24, BigEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS24BE adds a field and reads 24 bit signed integer in big-endian
func (d *D) FieldScalarS24BE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS24BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S24BE")
	}
	return s
}

// TryFieldS24BE tries to add a field and read 24 bit signed integer in big-endian
func (d *D) TryFieldS24BE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS24BE(name, sms...)
	return s.Actual, err
}

// FieldS24BE adds a field and reads 24 bit signed integer in big-endian
func (d *D) FieldS24BE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS24BE(name, sms...).Actual
}

// Reader S32BE

// TryS32BE tries to read 32 bit signed integer in big-endian
func (d *D) TryS32BE() (int64, error) { return d.trySEndian(32, BigEndian) }

// S32BE reads 32 bit signed integer in big-endian
func (d *D) S32BE() int64 {
	v, err := d.trySEndian(32, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "S32BE")
	}
	return v
}

// TryFieldScalarS32BE tries to add a field and read 32 bit signed integer in big-endian
func (d *D) TryFieldScalarS32BE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(32, BigEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS32BE adds a field and reads 32 bit signed integer in big-endian
func (d *D) FieldScalarS32BE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS32BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S32BE")
	}
	return s
}

// TryFieldS32BE tries to add a field and read 32 bit signed integer in big-endian
func (d *D) TryFieldS32BE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS32BE(name, sms...)
	return s.Actual, err
}

// FieldS32BE adds a field and reads 32 bit signed integer in big-endian
func (d *D) FieldS32BE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS32BE(name, sms...).Actual
}

// Reader S64BE

// TryS64BE tries to read 64 bit signed integer in big-endian
func (d *D) TryS64BE() (int64, error) { return d.trySEndian(64, BigEndian) }

// S64BE reads 64 bit signed integer in big-endian
func (d *D) S64BE() int64 {
	v, err := d.trySEndian(64, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "S64BE")
	}
	return v
}

// TryFieldScalarS64BE tries to add a field and read 64 bit signed integer in big-endian
func (d *D) TryFieldScalarS64BE(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySEndian(64, BigEndian)
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarS64BE adds a field and reads 64 bit signed integer in big-endian
func (d *D) FieldScalarS64BE(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarS64BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "S64BE")
	}
	return s
}

// TryFieldS64BE tries to add a field and read 64 bit signed integer in big-endian
func (d *D) TryFieldS64BE(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarS64BE(name, sms...)
	return s.Actual, err
}

// FieldS64BE adds a field and reads 64 bit signed integer in big-endian
func (d *D) FieldS64BE(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarS64BE(name, sms...).Actual
}

// Reader UBigInt

// TryUBigInt tries to read nBits bits signed integer in current endian
func (d *D) TryUBigInt(nBits int) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, d.Endian, false)
}

// UBigInt reads nBits bits signed integer in current endian
func (d *D) UBigInt(nBits int) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, d.Endian, false)
	if err != nil {
		d.IOPanic(err, "", "UBigInt")
	}
	return v
}

// TryFieldScalarUBigInt tries to add a field and read nBits bits signed integer in current endian
func (d *D) TryFieldScalarUBigInt(name string, nBits int, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, d.Endian, false)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUBigInt adds a field and reads nBits bits signed integer in current endian
func (d *D) FieldScalarUBigInt(name string, nBits int, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarUBigInt(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "UBigInt")
	}
	return s
}

// TryFieldUBigInt tries to add a field and read nBits bits signed integer in current endian
func (d *D) TryFieldUBigInt(name string, nBits int, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarUBigInt(name, nBits, sms...)
	return s.Actual, err
}

// FieldUBigInt adds a field and reads nBits bits signed integer in current endian
func (d *D) FieldUBigInt(name string, nBits int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarUBigInt(name, nBits, sms...).Actual
}

// Reader UBigIntE

// TryUBigIntE tries to read nBits signed integer in specified endian
func (d *D) TryUBigIntE(nBits int, endian Endian) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, endian, false)
}

// UBigIntE reads nBits signed integer in specified endian
func (d *D) UBigIntE(nBits int, endian Endian) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, endian, false)
	if err != nil {
		d.IOPanic(err, "", "UBigIntE")
	}
	return v
}

// TryFieldScalarUBigIntE tries to add a field and read nBits signed integer in specified endian
func (d *D) TryFieldScalarUBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, endian, false)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUBigIntE adds a field and reads nBits signed integer in specified endian
func (d *D) FieldScalarUBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarUBigIntE(name, nBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "UBigIntE")
	}
	return s
}

// TryFieldUBigIntE tries to add a field and read nBits signed integer in specified endian
func (d *D) TryFieldUBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarUBigIntE(name, nBits, endian, sms...)
	return s.Actual, err
}

// FieldUBigIntE adds a field and reads nBits signed integer in specified endian
func (d *D) FieldUBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarUBigIntE(name, nBits, endian, sms...).Actual
}

// Reader UBigIntLE

// TryUBigIntLE tries to read nBits bit signed integer in little-endian
func (d *D) TryUBigIntLE(nBits int) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, LittleEndian, false)
}

// UBigIntLE reads nBits bit signed integer in little-endian
func (d *D) UBigIntLE(nBits int) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, LittleEndian, false)
	if err != nil {
		d.IOPanic(err, "", "UBigIntLE")
	}
	return v
}

// TryFieldScalarUBigIntLE tries to add a field and read nBits bit signed integer in little-endian
func (d *D) TryFieldScalarUBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, LittleEndian, false)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUBigIntLE adds a field and reads nBits bit signed integer in little-endian
func (d *D) FieldScalarUBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarUBigIntLE(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "UBigIntLE")
	}
	return s
}

// TryFieldUBigIntLE tries to add a field and read nBits bit signed integer in little-endian
func (d *D) TryFieldUBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarUBigIntLE(name, nBits, sms...)
	return s.Actual, err
}

// FieldUBigIntLE adds a field and reads nBits bit signed integer in little-endian
func (d *D) FieldUBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarUBigIntLE(name, nBits, sms...).Actual
}

// Reader UBigIntBE

// TryUBigIntBE tries to read nBits bit signed integer in big-endian
func (d *D) TryUBigIntBE(nBits int) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, BigEndian, false)
}

// UBigIntBE reads nBits bit signed integer in big-endian
func (d *D) UBigIntBE(nBits int) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, BigEndian, false)
	if err != nil {
		d.IOPanic(err, "", "UBigIntBE")
	}
	return v
}

// TryFieldScalarUBigIntBE tries to add a field and read nBits bit signed integer in big-endian
func (d *D) TryFieldScalarUBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, BigEndian, false)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUBigIntBE adds a field and reads nBits bit signed integer in big-endian
func (d *D) FieldScalarUBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarUBigIntBE(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "UBigIntBE")
	}
	return s
}

// TryFieldUBigIntBE tries to add a field and read nBits bit signed integer in big-endian
func (d *D) TryFieldUBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarUBigIntBE(name, nBits, sms...)
	return s.Actual, err
}

// FieldUBigIntBE adds a field and reads nBits bit signed integer in big-endian
func (d *D) FieldUBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarUBigIntBE(name, nBits, sms...).Actual
}

// Reader SBigInt

// TrySBigInt tries to read nBits bits signed integer in current endian
func (d *D) TrySBigInt(nBits int) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, d.Endian, true)
}

// SBigInt reads nBits bits signed integer in current endian
func (d *D) SBigInt(nBits int) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, d.Endian, true)
	if err != nil {
		d.IOPanic(err, "", "SBigInt")
	}
	return v
}

// TryFieldScalarSBigInt tries to add a field and read nBits bits signed integer in current endian
func (d *D) TryFieldScalarSBigInt(name string, nBits int, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, d.Endian, true)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarSBigInt adds a field and reads nBits bits signed integer in current endian
func (d *D) FieldScalarSBigInt(name string, nBits int, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarSBigInt(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "SBigInt")
	}
	return s
}

// TryFieldSBigInt tries to add a field and read nBits bits signed integer in current endian
func (d *D) TryFieldSBigInt(name string, nBits int, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarSBigInt(name, nBits, sms...)
	return s.Actual, err
}

// FieldSBigInt adds a field and reads nBits bits signed integer in current endian
func (d *D) FieldSBigInt(name string, nBits int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarSBigInt(name, nBits, sms...).Actual
}

// Reader SBigIntE

// TrySBigIntE tries to read nBits signed integer in specified endian
func (d *D) TrySBigIntE(nBits int, endian Endian) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, endian, true)
}

// SBigIntE reads nBits signed integer in specified endian
func (d *D) SBigIntE(nBits int, endian Endian) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, endian, true)
	if err != nil {
		d.IOPanic(err, "", "SBigIntE")
	}
	return v
}

// TryFieldScalarSBigIntE tries to add a field and read nBits signed integer in specified endian
func (d *D) TryFieldScalarSBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, endian, true)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarSBigIntE adds a field and reads nBits signed integer in specified endian
func (d *D) FieldScalarSBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarSBigIntE(name, nBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "SBigIntE")
	}
	return s
}

// TryFieldSBigIntE tries to add a field and read nBits signed integer in specified endian
func (d *D) TryFieldSBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarSBigIntE(name, nBits, endian, sms...)
	return s.Actual, err
}

// FieldSBigIntE adds a field and reads nBits signed integer in specified endian
func (d *D) FieldSBigIntE(name string, nBits int, endian Endian, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarSBigIntE(name, nBits, endian, sms...).Actual
}

// Reader SBigIntLE

// TrySBigIntLE tries to read nBits bit signed integer in little-endian
func (d *D) TrySBigIntLE(nBits int) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, LittleEndian, true)
}

// SBigIntLE reads nBits bit signed integer in little-endian
func (d *D) SBigIntLE(nBits int) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, LittleEndian, true)
	if err != nil {
		d.IOPanic(err, "", "SBigIntLE")
	}
	return v
}

// TryFieldScalarSBigIntLE tries to add a field and read nBits bit signed integer in little-endian
func (d *D) TryFieldScalarSBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, LittleEndian, true)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarSBigIntLE adds a field and reads nBits bit signed integer in little-endian
func (d *D) FieldScalarSBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarSBigIntLE(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "SBigIntLE")
	}
	return s
}

// TryFieldSBigIntLE tries to add a field and read nBits bit signed integer in little-endian
func (d *D) TryFieldSBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarSBigIntLE(name, nBits, sms...)
	return s.Actual, err
}

// FieldSBigIntLE adds a field and reads nBits bit signed integer in little-endian
func (d *D) FieldSBigIntLE(name string, nBits int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarSBigIntLE(name, nBits, sms...).Actual
}

// Reader SBigIntBE

// TrySBigIntBE tries to read nBits bit signed integer in big-endian
func (d *D) TrySBigIntBE(nBits int) (*big.Int, error) {
	return d.tryBigIntEndianSign(nBits, BigEndian, true)
}

// SBigIntBE reads nBits bit signed integer in big-endian
func (d *D) SBigIntBE(nBits int) *big.Int {
	v, err := d.tryBigIntEndianSign(nBits, BigEndian, true)
	if err != nil {
		d.IOPanic(err, "", "SBigIntBE")
	}
	return v
}

// TryFieldScalarSBigIntBE tries to add a field and read nBits bit signed integer in big-endian
func (d *D) TryFieldScalarSBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) (*scalar.BigInt, error) {
	s, err := d.TryFieldScalarBigIntFn(name, func(d *D) (scalar.BigInt, error) {
		v, err := d.tryBigIntEndianSign(nBits, BigEndian, true)
		return scalar.BigInt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarSBigIntBE adds a field and reads nBits bit signed integer in big-endian
func (d *D) FieldScalarSBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) *scalar.BigInt {
	s, err := d.TryFieldScalarSBigIntBE(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "SBigIntBE")
	}
	return s
}

// TryFieldSBigIntBE tries to add a field and read nBits bit signed integer in big-endian
func (d *D) TryFieldSBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) (*big.Int, error) {
	s, err := d.TryFieldScalarSBigIntBE(name, nBits, sms...)
	return s.Actual, err
}

// FieldSBigIntBE adds a field and reads nBits bit signed integer in big-endian
func (d *D) FieldSBigIntBE(name string, nBits int, sms ...scalar.BigIntMapper) *big.Int {
	return d.FieldScalarSBigIntBE(name, nBits, sms...).Actual
}

// Reader F

// TryF tries to read nBit IEEE 754 float in current endian
func (d *D) TryF(nBits int) (float64, error) { return d.tryFEndian(nBits, d.Endian) }

// F reads nBit IEEE 754 float in current endian
func (d *D) F(nBits int) float64 {
	v, err := d.tryFEndian(nBits, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "F")
	}
	return v
}

// TryFieldScalarF tries to add a field and read nBit IEEE 754 float in current endian
func (d *D) TryFieldScalarF(name string, nBits int, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(nBits, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF adds a field and reads nBit IEEE 754 float in current endian
func (d *D) FieldScalarF(name string, nBits int, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF(name, nBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "F")
	}
	return s
}

// TryFieldF tries to add a field and read nBit IEEE 754 float in current endian
func (d *D) TryFieldF(name string, nBits int, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF(name, nBits, sms...)
	return s.Actual, err
}

// FieldF adds a field and reads nBit IEEE 754 float in current endian
func (d *D) FieldF(name string, nBits int, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF(name, nBits, sms...).Actual
}

// Reader FE

// TryFE tries to read nBit IEEE 754 float in specified endian
func (d *D) TryFE(nBits int, endian Endian) (float64, error) { return d.tryFEndian(nBits, endian) }

// FE reads nBit IEEE 754 float in specified endian
func (d *D) FE(nBits int, endian Endian) float64 {
	v, err := d.tryFEndian(nBits, endian)
	if err != nil {
		d.IOPanic(err, "", "FE")
	}
	return v
}

// TryFieldScalarFE tries to add a field and read nBit IEEE 754 float in specified endian
func (d *D) TryFieldScalarFE(name string, nBits int, endian Endian, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(nBits, endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarFE adds a field and reads nBit IEEE 754 float in specified endian
func (d *D) FieldScalarFE(name string, nBits int, endian Endian, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarFE(name, nBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "FE")
	}
	return s
}

// TryFieldFE tries to add a field and read nBit IEEE 754 float in specified endian
func (d *D) TryFieldFE(name string, nBits int, endian Endian, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarFE(name, nBits, endian, sms...)
	return s.Actual, err
}

// FieldFE adds a field and reads nBit IEEE 754 float in specified endian
func (d *D) FieldFE(name string, nBits int, endian Endian, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarFE(name, nBits, endian, sms...).Actual
}

// Reader F16

// TryF16 tries to read 16 bit IEEE 754 float in current endian
func (d *D) TryF16() (float64, error) { return d.tryFEndian(16, d.Endian) }

// F16 reads 16 bit IEEE 754 float in current endian
func (d *D) F16() float64 {
	v, err := d.tryFEndian(16, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "F16")
	}
	return v
}

// TryFieldScalarF16 tries to add a field and read 16 bit IEEE 754 float in current endian
func (d *D) TryFieldScalarF16(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(16, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF16 adds a field and reads 16 bit IEEE 754 float in current endian
func (d *D) FieldScalarF16(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF16(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F16")
	}
	return s
}

// TryFieldF16 tries to add a field and read 16 bit IEEE 754 float in current endian
func (d *D) TryFieldF16(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF16(name, sms...)
	return s.Actual, err
}

// FieldF16 adds a field and reads 16 bit IEEE 754 float in current endian
func (d *D) FieldF16(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF16(name, sms...).Actual
}

// Reader F32

// TryF32 tries to read 32 bit IEEE 754 float in current endian
func (d *D) TryF32() (float64, error) { return d.tryFEndian(32, d.Endian) }

// F32 reads 32 bit IEEE 754 float in current endian
func (d *D) F32() float64 {
	v, err := d.tryFEndian(32, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "F32")
	}
	return v
}

// TryFieldScalarF32 tries to add a field and read 32 bit IEEE 754 float in current endian
func (d *D) TryFieldScalarF32(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(32, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF32 adds a field and reads 32 bit IEEE 754 float in current endian
func (d *D) FieldScalarF32(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF32(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F32")
	}
	return s
}

// TryFieldF32 tries to add a field and read 32 bit IEEE 754 float in current endian
func (d *D) TryFieldF32(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF32(name, sms...)
	return s.Actual, err
}

// FieldF32 adds a field and reads 32 bit IEEE 754 float in current endian
func (d *D) FieldF32(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF32(name, sms...).Actual
}

// Reader F64

// TryF64 tries to read 64 bit IEEE 754 float in current endian
func (d *D) TryF64() (float64, error) { return d.tryFEndian(64, d.Endian) }

// F64 reads 64 bit IEEE 754 float in current endian
func (d *D) F64() float64 {
	v, err := d.tryFEndian(64, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "F64")
	}
	return v
}

// TryFieldScalarF64 tries to add a field and read 64 bit IEEE 754 float in current endian
func (d *D) TryFieldScalarF64(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(64, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF64 adds a field and reads 64 bit IEEE 754 float in current endian
func (d *D) FieldScalarF64(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF64(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F64")
	}
	return s
}

// TryFieldF64 tries to add a field and read 64 bit IEEE 754 float in current endian
func (d *D) TryFieldF64(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF64(name, sms...)
	return s.Actual, err
}

// FieldF64 adds a field and reads 64 bit IEEE 754 float in current endian
func (d *D) FieldF64(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF64(name, sms...).Actual
}

// Reader F80

// TryF80 tries to read 80 bit IEEE 754 float in current endian
func (d *D) TryF80() (float64, error) { return d.tryFEndian(80, d.Endian) }

// F80 reads 80 bit IEEE 754 float in current endian
func (d *D) F80() float64 {
	v, err := d.tryFEndian(80, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "F80")
	}
	return v
}

// TryFieldScalarF80 tries to add a field and read 80 bit IEEE 754 float in current endian
func (d *D) TryFieldScalarF80(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(80, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF80 adds a field and reads 80 bit IEEE 754 float in current endian
func (d *D) FieldScalarF80(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF80(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F80")
	}
	return s
}

// TryFieldF80 tries to add a field and read 80 bit IEEE 754 float in current endian
func (d *D) TryFieldF80(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF80(name, sms...)
	return s.Actual, err
}

// FieldF80 adds a field and reads 80 bit IEEE 754 float in current endian
func (d *D) FieldF80(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF80(name, sms...).Actual
}

// Reader F16LE

// TryF16LE tries to read 16 bit IEEE 754 float in little-endian
func (d *D) TryF16LE() (float64, error) { return d.tryFEndian(16, LittleEndian) }

// F16LE reads 16 bit IEEE 754 float in little-endian
func (d *D) F16LE() float64 {
	v, err := d.tryFEndian(16, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "F16LE")
	}
	return v
}

// TryFieldScalarF16LE tries to add a field and read 16 bit IEEE 754 float in little-endian
func (d *D) TryFieldScalarF16LE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(16, LittleEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF16LE adds a field and reads 16 bit IEEE 754 float in little-endian
func (d *D) FieldScalarF16LE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF16LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F16LE")
	}
	return s
}

// TryFieldF16LE tries to add a field and read 16 bit IEEE 754 float in little-endian
func (d *D) TryFieldF16LE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF16LE(name, sms...)
	return s.Actual, err
}

// FieldF16LE adds a field and reads 16 bit IEEE 754 float in little-endian
func (d *D) FieldF16LE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF16LE(name, sms...).Actual
}

// Reader F32LE

// TryF32LE tries to read 32 bit IEEE 754 float in little-endian
func (d *D) TryF32LE() (float64, error) { return d.tryFEndian(32, LittleEndian) }

// F32LE reads 32 bit IEEE 754 float in little-endian
func (d *D) F32LE() float64 {
	v, err := d.tryFEndian(32, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "F32LE")
	}
	return v
}

// TryFieldScalarF32LE tries to add a field and read 32 bit IEEE 754 float in little-endian
func (d *D) TryFieldScalarF32LE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(32, LittleEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF32LE adds a field and reads 32 bit IEEE 754 float in little-endian
func (d *D) FieldScalarF32LE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF32LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F32LE")
	}
	return s
}

// TryFieldF32LE tries to add a field and read 32 bit IEEE 754 float in little-endian
func (d *D) TryFieldF32LE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF32LE(name, sms...)
	return s.Actual, err
}

// FieldF32LE adds a field and reads 32 bit IEEE 754 float in little-endian
func (d *D) FieldF32LE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF32LE(name, sms...).Actual
}

// Reader F64LE

// TryF64LE tries to read 64 bit IEEE 754 float in little-endian
func (d *D) TryF64LE() (float64, error) { return d.tryFEndian(64, LittleEndian) }

// F64LE reads 64 bit IEEE 754 float in little-endian
func (d *D) F64LE() float64 {
	v, err := d.tryFEndian(64, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "F64LE")
	}
	return v
}

// TryFieldScalarF64LE tries to add a field and read 64 bit IEEE 754 float in little-endian
func (d *D) TryFieldScalarF64LE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(64, LittleEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF64LE adds a field and reads 64 bit IEEE 754 float in little-endian
func (d *D) FieldScalarF64LE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF64LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F64LE")
	}
	return s
}

// TryFieldF64LE tries to add a field and read 64 bit IEEE 754 float in little-endian
func (d *D) TryFieldF64LE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF64LE(name, sms...)
	return s.Actual, err
}

// FieldF64LE adds a field and reads 64 bit IEEE 754 float in little-endian
func (d *D) FieldF64LE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF64LE(name, sms...).Actual
}

// Reader F80LE

// TryF80LE tries to read 80 bit IEEE 754 float in little-endian
func (d *D) TryF80LE() (float64, error) { return d.tryFEndian(80, LittleEndian) }

// F80LE reads 80 bit IEEE 754 float in little-endian
func (d *D) F80LE() float64 {
	v, err := d.tryFEndian(80, LittleEndian)
	if err != nil {
		d.IOPanic(err, "", "F80LE")
	}
	return v
}

// TryFieldScalarF80LE tries to add a field and read 80 bit IEEE 754 float in little-endian
func (d *D) TryFieldScalarF80LE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(80, LittleEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF80LE adds a field and reads 80 bit IEEE 754 float in little-endian
func (d *D) FieldScalarF80LE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF80LE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F80LE")
	}
	return s
}

// TryFieldF80LE tries to add a field and read 80 bit IEEE 754 float in little-endian
func (d *D) TryFieldF80LE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF80LE(name, sms...)
	return s.Actual, err
}

// FieldF80LE adds a field and reads 80 bit IEEE 754 float in little-endian
func (d *D) FieldF80LE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF80LE(name, sms...).Actual
}

// Reader F16BE

// TryF16BE tries to read 16 bit IEEE 754 float in big-endian
func (d *D) TryF16BE() (float64, error) { return d.tryFEndian(16, BigEndian) }

// F16BE reads 16 bit IEEE 754 float in big-endian
func (d *D) F16BE() float64 {
	v, err := d.tryFEndian(16, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "F16BE")
	}
	return v
}

// TryFieldScalarF16BE tries to add a field and read 16 bit IEEE 754 float in big-endian
func (d *D) TryFieldScalarF16BE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(16, BigEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF16BE adds a field and reads 16 bit IEEE 754 float in big-endian
func (d *D) FieldScalarF16BE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF16BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F16BE")
	}
	return s
}

// TryFieldF16BE tries to add a field and read 16 bit IEEE 754 float in big-endian
func (d *D) TryFieldF16BE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF16BE(name, sms...)
	return s.Actual, err
}

// FieldF16BE adds a field and reads 16 bit IEEE 754 float in big-endian
func (d *D) FieldF16BE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF16BE(name, sms...).Actual
}

// Reader F32BE

// TryF32BE tries to read 32 bit IEEE 754 float in big-endian
func (d *D) TryF32BE() (float64, error) { return d.tryFEndian(32, BigEndian) }

// F32BE reads 32 bit IEEE 754 float in big-endian
func (d *D) F32BE() float64 {
	v, err := d.tryFEndian(32, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "F32BE")
	}
	return v
}

// TryFieldScalarF32BE tries to add a field and read 32 bit IEEE 754 float in big-endian
func (d *D) TryFieldScalarF32BE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(32, BigEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF32BE adds a field and reads 32 bit IEEE 754 float in big-endian
func (d *D) FieldScalarF32BE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF32BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F32BE")
	}
	return s
}

// TryFieldF32BE tries to add a field and read 32 bit IEEE 754 float in big-endian
func (d *D) TryFieldF32BE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF32BE(name, sms...)
	return s.Actual, err
}

// FieldF32BE adds a field and reads 32 bit IEEE 754 float in big-endian
func (d *D) FieldF32BE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF32BE(name, sms...).Actual
}

// Reader F64BE

// TryF64BE tries to read 64 bit IEEE 754 float in big-endian
func (d *D) TryF64BE() (float64, error) { return d.tryFEndian(64, BigEndian) }

// F64BE reads 64 bit IEEE 754 float in big-endian
func (d *D) F64BE() float64 {
	v, err := d.tryFEndian(64, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "F64BE")
	}
	return v
}

// TryFieldScalarF64BE tries to add a field and read 64 bit IEEE 754 float in big-endian
func (d *D) TryFieldScalarF64BE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(64, BigEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF64BE adds a field and reads 64 bit IEEE 754 float in big-endian
func (d *D) FieldScalarF64BE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF64BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F64BE")
	}
	return s
}

// TryFieldF64BE tries to add a field and read 64 bit IEEE 754 float in big-endian
func (d *D) TryFieldF64BE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF64BE(name, sms...)
	return s.Actual, err
}

// FieldF64BE adds a field and reads 64 bit IEEE 754 float in big-endian
func (d *D) FieldF64BE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF64BE(name, sms...).Actual
}

// Reader F80BE

// TryF80BE tries to read 80 bit IEEE 754 float in big-endian
func (d *D) TryF80BE() (float64, error) { return d.tryFEndian(80, BigEndian) }

// F80BE reads 80 bit IEEE 754 float in big-endian
func (d *D) F80BE() float64 {
	v, err := d.tryFEndian(80, BigEndian)
	if err != nil {
		d.IOPanic(err, "", "F80BE")
	}
	return v
}

// TryFieldScalarF80BE tries to add a field and read 80 bit IEEE 754 float in big-endian
func (d *D) TryFieldScalarF80BE(name string, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryFEndian(80, BigEndian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarF80BE adds a field and reads 80 bit IEEE 754 float in big-endian
func (d *D) FieldScalarF80BE(name string, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarF80BE(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "F80BE")
	}
	return s
}

// TryFieldF80BE tries to add a field and read 80 bit IEEE 754 float in big-endian
func (d *D) TryFieldF80BE(name string, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarF80BE(name, sms...)
	return s.Actual, err
}

// FieldF80BE adds a field and reads 80 bit IEEE 754 float in big-endian
func (d *D) FieldF80BE(name string, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarF80BE(name, sms...).Actual
}

// Reader UQ

// TryUQ tries to read intBits.fracBits unsigned fixed-point number in current endian
func (d *D) TryUQ(intBits int, fracBits int) (float64, error) {
	return d.tryUQEndian(intBits, fracBits, d.Endian)
}

// UQ reads intBits.fracBits unsigned fixed-point number in current endian
func (d *D) UQ(intBits int, fracBits int) float64 {
	v, err := d.tryUQEndian(intBits, fracBits, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "UQ")
	}
	return v
}

// TryFieldScalarUQ tries to add a field and read intBits.fracBits unsigned fixed-point number in current endian
func (d *D) TryFieldScalarUQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryUQEndian(intBits, fracBits, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUQ adds a field and reads intBits.fracBits unsigned fixed-point number in current endian
func (d *D) FieldScalarUQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarUQ(name, intBits, fracBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "UQ")
	}
	return s
}

// TryFieldUQ tries to add a field and read intBits.fracBits unsigned fixed-point number in current endian
func (d *D) TryFieldUQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarUQ(name, intBits, fracBits, sms...)
	return s.Actual, err
}

// FieldUQ adds a field and reads intBits.fracBits unsigned fixed-point number in current endian
func (d *D) FieldUQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarUQ(name, intBits, fracBits, sms...).Actual
}

// Reader UQE

// TryUQE tries to read intBits.fracBits unsigned fixed-point number in specified endian
func (d *D) TryUQE(intBits int, fracBits int, endian Endian) (float64, error) {
	return d.tryUQEndian(intBits, fracBits, endian)
}

// UQE reads intBits.fracBits unsigned fixed-point number in specified endian
func (d *D) UQE(intBits int, fracBits int, endian Endian) float64 {
	v, err := d.tryUQEndian(intBits, fracBits, endian)
	if err != nil {
		d.IOPanic(err, "", "UQE")
	}
	return v
}

// TryFieldScalarUQE tries to add a field and read intBits.fracBits unsigned fixed-point number in specified endian
func (d *D) TryFieldScalarUQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryUQEndian(intBits, fracBits, endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUQE adds a field and reads intBits.fracBits unsigned fixed-point number in specified endian
func (d *D) FieldScalarUQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarUQE(name, intBits, fracBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "UQE")
	}
	return s
}

// TryFieldUQE tries to add a field and read intBits.fracBits unsigned fixed-point number in specified endian
func (d *D) TryFieldUQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarUQE(name, intBits, fracBits, endian, sms...)
	return s.Actual, err
}

// FieldUQE adds a field and reads intBits.fracBits unsigned fixed-point number in specified endian
func (d *D) FieldUQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarUQE(name, intBits, fracBits, endian, sms...).Actual
}

// Reader Q

// TryQ tries to read intBits.fracBits signed fixed-point number in current endian
func (d *D) TryQ(intBits int, fracBits int) (float64, error) {
	return d.tryQEndian(intBits, fracBits, d.Endian)
}

// Q reads intBits.fracBits signed fixed-point number in current endian
func (d *D) Q(intBits int, fracBits int) float64 {
	v, err := d.tryQEndian(intBits, fracBits, d.Endian)
	if err != nil {
		d.IOPanic(err, "", "Q")
	}
	return v
}

// TryFieldScalarQ tries to add a field and read intBits.fracBits signed fixed-point number in current endian
func (d *D) TryFieldScalarQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryQEndian(intBits, fracBits, d.Endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarQ adds a field and reads intBits.fracBits signed fixed-point number in current endian
func (d *D) FieldScalarQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarQ(name, intBits, fracBits, sms...)
	if err != nil {
		d.IOPanic(err, name, "Q")
	}
	return s
}

// TryFieldQ tries to add a field and read intBits.fracBits signed fixed-point number in current endian
func (d *D) TryFieldQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarQ(name, intBits, fracBits, sms...)
	return s.Actual, err
}

// FieldQ adds a field and reads intBits.fracBits signed fixed-point number in current endian
func (d *D) FieldQ(name string, intBits int, fracBits int, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarQ(name, intBits, fracBits, sms...).Actual
}

// Reader QE

// TryQE tries to read intBits.fracBits signed fixed-point number in specified endian
func (d *D) TryQE(intBits int, fracBits int, endian Endian) (float64, error) {
	return d.tryQEndian(intBits, fracBits, endian)
}

// QE reads intBits.fracBits signed fixed-point number in specified endian
func (d *D) QE(intBits int, fracBits int, endian Endian) float64 {
	v, err := d.tryQEndian(intBits, fracBits, endian)
	if err != nil {
		d.IOPanic(err, "", "QE")
	}
	return v
}

// TryFieldScalarQE tries to add a field and read intBits.fracBits signed fixed-point number in specified endian
func (d *D) TryFieldScalarQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) (*scalar.Flt, error) {
	s, err := d.TryFieldScalarFltFn(name, func(d *D) (scalar.Flt, error) {
		v, err := d.tryQEndian(intBits, fracBits, endian)
		return scalar.Flt{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarQE adds a field and reads intBits.fracBits signed fixed-point number in specified endian
func (d *D) FieldScalarQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) *scalar.Flt {
	s, err := d.TryFieldScalarQE(name, intBits, fracBits, endian, sms...)
	if err != nil {
		d.IOPanic(err, name, "QE")
	}
	return s
}

// TryFieldQE tries to add a field and read intBits.fracBits signed fixed-point number in specified endian
func (d *D) TryFieldQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) (float64, error) {
	s, err := d.TryFieldScalarQE(name, intBits, fracBits, endian, sms...)
	return s.Actual, err
}

// FieldQE adds a field and reads intBits.fracBits signed fixed-point number in specified endian
func (d *D) FieldQE(name string, intBits int, fracBits int, endian Endian, sms ...scalar.FltMapper) float64 {
	return d.FieldScalarQE(name, intBits, fracBits, endian, sms...).Actual
}

// Reader Unary

// TryUnary tries to read unary integer using ov as "one" value
func (d *D) TryUnary(ov uint64) (uint64, error) { return d.tryUnary(ov) }

// Unary reads unary integer using ov as "one" value
func (d *D) Unary(ov uint64) uint64 {
	v, err := d.tryUnary(ov)
	if err != nil {
		d.IOPanic(err, "", "Unary")
	}
	return v
}

// TryFieldScalarUnary tries to add a field and read unary integer using ov as "one" value
func (d *D) TryFieldScalarUnary(name string, ov uint64, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryUnary(ov)
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUnary adds a field and reads unary integer using ov as "one" value
func (d *D) FieldScalarUnary(name string, ov uint64, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarUnary(name, ov, sms...)
	if err != nil {
		d.IOPanic(err, name, "Unary")
	}
	return s
}

// TryFieldUnary tries to add a field and read unary integer using ov as "one" value
func (d *D) TryFieldUnary(name string, ov uint64, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarUnary(name, ov, sms...)
	return s.Actual, err
}

// FieldUnary adds a field and reads unary integer using ov as "one" value
func (d *D) FieldUnary(name string, ov uint64, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarUnary(name, ov, sms...).Actual
}

// Reader ULEB128

// TryULEB128 tries to read unsigned LEB128 integer
func (d *D) TryULEB128() (uint64, error) { return d.tryULEB128() }

// ULEB128 reads unsigned LEB128 integer
func (d *D) ULEB128() uint64 {
	v, err := d.tryULEB128()
	if err != nil {
		d.IOPanic(err, "", "ULEB128")
	}
	return v
}

// TryFieldScalarULEB128 tries to add a field and read unsigned LEB128 integer
func (d *D) TryFieldScalarULEB128(name string, sms ...scalar.UintMapper) (*scalar.Uint, error) {
	s, err := d.TryFieldScalarUintFn(name, func(d *D) (scalar.Uint, error) {
		v, err := d.tryULEB128()
		return scalar.Uint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarULEB128 adds a field and reads unsigned LEB128 integer
func (d *D) FieldScalarULEB128(name string, sms ...scalar.UintMapper) *scalar.Uint {
	s, err := d.TryFieldScalarULEB128(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "ULEB128")
	}
	return s
}

// TryFieldULEB128 tries to add a field and read unsigned LEB128 integer
func (d *D) TryFieldULEB128(name string, sms ...scalar.UintMapper) (uint64, error) {
	s, err := d.TryFieldScalarULEB128(name, sms...)
	return s.Actual, err
}

// FieldULEB128 adds a field and reads unsigned LEB128 integer
func (d *D) FieldULEB128(name string, sms ...scalar.UintMapper) uint64 {
	return d.FieldScalarULEB128(name, sms...).Actual
}

// Reader SLEB128

// TrySLEB128 tries to read signed LEB128 integer
func (d *D) TrySLEB128() (int64, error) { return d.trySLEB128() }

// SLEB128 reads signed LEB128 integer
func (d *D) SLEB128() int64 {
	v, err := d.trySLEB128()
	if err != nil {
		d.IOPanic(err, "", "SLEB128")
	}
	return v
}

// TryFieldScalarSLEB128 tries to add a field and read signed LEB128 integer
func (d *D) TryFieldScalarSLEB128(name string, sms ...scalar.SintMapper) (*scalar.Sint, error) {
	s, err := d.TryFieldScalarSintFn(name, func(d *D) (scalar.Sint, error) {
		v, err := d.trySLEB128()
		return scalar.Sint{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarSLEB128 adds a field and reads signed LEB128 integer
func (d *D) FieldScalarSLEB128(name string, sms ...scalar.SintMapper) *scalar.Sint {
	s, err := d.TryFieldScalarSLEB128(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "SLEB128")
	}
	return s
}

// TryFieldSLEB128 tries to add a field and read signed LEB128 integer
func (d *D) TryFieldSLEB128(name string, sms ...scalar.SintMapper) (int64, error) {
	s, err := d.TryFieldScalarSLEB128(name, sms...)
	return s.Actual, err
}

// FieldSLEB128 adds a field and reads signed LEB128 integer
func (d *D) FieldSLEB128(name string, sms ...scalar.SintMapper) int64 {
	return d.FieldScalarSLEB128(name, sms...).Actual
}

// Reader UTF8

// TryUTF8 tries to read nBytes bytes UTF8 string
func (d *D) TryUTF8(nBytes int) (string, error) { return d.tryText(nBytes, UTF8BOM) }

// UTF8 reads nBytes bytes UTF8 string
func (d *D) UTF8(nBytes int) string {
	v, err := d.tryText(nBytes, UTF8BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF8")
	}
	return v
}

// TryFieldScalarUTF8 tries to add a field and read nBytes bytes UTF8 string
func (d *D) TryFieldScalarUTF8(name string, nBytes int, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryText(nBytes, UTF8BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF8 adds a field and reads nBytes bytes UTF8 string
func (d *D) FieldScalarUTF8(name string, nBytes int, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF8(name, nBytes, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF8")
	}
	return s
}

// TryFieldUTF8 tries to add a field and read nBytes bytes UTF8 string
func (d *D) TryFieldUTF8(name string, nBytes int, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF8(name, nBytes, sms...)
	return s.Actual, err
}

// FieldUTF8 adds a field and reads nBytes bytes UTF8 string
func (d *D) FieldUTF8(name string, nBytes int, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF8(name, nBytes, sms...).Actual
}

// Reader UTF16

// TryUTF16 tries to read nBytes bytes UTF16 string, default big-endian and accepts BOM
func (d *D) TryUTF16(nBytes int) (string, error) { return d.tryText(nBytes, UTF16BOM) }

// UTF16 reads nBytes bytes UTF16 string, default big-endian and accepts BOM
func (d *D) UTF16(nBytes int) string {
	v, err := d.tryText(nBytes, UTF16BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF16")
	}
	return v
}

// TryFieldScalarUTF16 tries to add a field and read nBytes bytes UTF16 string, default big-endian and accepts BOM
func (d *D) TryFieldScalarUTF16(name string, nBytes int, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryText(nBytes, UTF16BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF16 adds a field and reads nBytes bytes UTF16 string, default big-endian and accepts BOM
func (d *D) FieldScalarUTF16(name string, nBytes int, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF16(name, nBytes, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF16")
	}
	return s
}

// TryFieldUTF16 tries to add a field and read nBytes bytes UTF16 string, default big-endian and accepts BOM
func (d *D) TryFieldUTF16(name string, nBytes int, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF16(name, nBytes, sms...)
	return s.Actual, err
}

// FieldUTF16 adds a field and reads nBytes bytes UTF16 string, default big-endian and accepts BOM
func (d *D) FieldUTF16(name string, nBytes int, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF16(name, nBytes, sms...).Actual
}

// Reader UTF16LE

// TryUTF16LE tries to read nBytes bytes UTF16 little-endian string
func (d *D) TryUTF16LE(nBytes int) (string, error) { return d.tryText(nBytes, UTF16LE) }

// UTF16LE reads nBytes bytes UTF16 little-endian string
func (d *D) UTF16LE(nBytes int) string {
	v, err := d.tryText(nBytes, UTF16LE)
	if err != nil {
		d.IOPanic(err, "", "UTF16LE")
	}
	return v
}

// TryFieldScalarUTF16LE tries to add a field and read nBytes bytes UTF16 little-endian string
func (d *D) TryFieldScalarUTF16LE(name string, nBytes int, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryText(nBytes, UTF16LE)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF16LE adds a field and reads nBytes bytes UTF16 little-endian string
func (d *D) FieldScalarUTF16LE(name string, nBytes int, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF16LE(name, nBytes, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF16LE")
	}
	return s
}

// TryFieldUTF16LE tries to add a field and read nBytes bytes UTF16 little-endian string
func (d *D) TryFieldUTF16LE(name string, nBytes int, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF16LE(name, nBytes, sms...)
	return s.Actual, err
}

// FieldUTF16LE adds a field and reads nBytes bytes UTF16 little-endian string
func (d *D) FieldUTF16LE(name string, nBytes int, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF16LE(name, nBytes, sms...).Actual
}

// Reader UTF16BE

// TryUTF16BE tries to read nBytes bytes UTF16 big-endian string
func (d *D) TryUTF16BE(nBytes int) (string, error) { return d.tryText(nBytes, UTF16BE) }

// UTF16BE reads nBytes bytes UTF16 big-endian string
func (d *D) UTF16BE(nBytes int) string {
	v, err := d.tryText(nBytes, UTF16BE)
	if err != nil {
		d.IOPanic(err, "", "UTF16BE")
	}
	return v
}

// TryFieldScalarUTF16BE tries to add a field and read nBytes bytes UTF16 big-endian string
func (d *D) TryFieldScalarUTF16BE(name string, nBytes int, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryText(nBytes, UTF16BE)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF16BE adds a field and reads nBytes bytes UTF16 big-endian string
func (d *D) FieldScalarUTF16BE(name string, nBytes int, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF16BE(name, nBytes, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF16BE")
	}
	return s
}

// TryFieldUTF16BE tries to add a field and read nBytes bytes UTF16 big-endian string
func (d *D) TryFieldUTF16BE(name string, nBytes int, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF16BE(name, nBytes, sms...)
	return s.Actual, err
}

// FieldUTF16BE adds a field and reads nBytes bytes UTF16 big-endian string
func (d *D) FieldUTF16BE(name string, nBytes int, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF16BE(name, nBytes, sms...).Actual
}

// Reader UTF8ShortString

// TryUTF8ShortString tries to read one byte length fixed UTF8 string
func (d *D) TryUTF8ShortString() (string, error) { return d.tryTextLenPrefixed(1, -1, UTF8BOM) }

// UTF8ShortString reads one byte length fixed UTF8 string
func (d *D) UTF8ShortString() string {
	v, err := d.tryTextLenPrefixed(1, -1, UTF8BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF8ShortString")
	}
	return v
}

// TryFieldScalarUTF8ShortString tries to add a field and read one byte length fixed UTF8 string
func (d *D) TryFieldScalarUTF8ShortString(name string, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextLenPrefixed(1, -1, UTF8BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF8ShortString adds a field and reads one byte length fixed UTF8 string
func (d *D) FieldScalarUTF8ShortString(name string, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF8ShortString(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF8ShortString")
	}
	return s
}

// TryFieldUTF8ShortString tries to add a field and read one byte length fixed UTF8 string
func (d *D) TryFieldUTF8ShortString(name string, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF8ShortString(name, sms...)
	return s.Actual, err
}

// FieldUTF8ShortString adds a field and reads one byte length fixed UTF8 string
func (d *D) FieldUTF8ShortString(name string, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF8ShortString(name, sms...).Actual
}

// Reader UTF8ShortStringFixedLen

// TryUTF8ShortStringFixedLen tries to read fixedBytes bytes long one byte length prefixed UTF8 string
func (d *D) TryUTF8ShortStringFixedLen(fixedBytes int) (string, error) {
	return d.tryTextLenPrefixed(1, fixedBytes, UTF8BOM)
}

// UTF8ShortStringFixedLen reads fixedBytes bytes long one byte length prefixed UTF8 string
func (d *D) UTF8ShortStringFixedLen(fixedBytes int) string {
	v, err := d.tryTextLenPrefixed(1, fixedBytes, UTF8BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF8ShortStringFixedLen")
	}
	return v
}

// TryFieldScalarUTF8ShortStringFixedLen tries to add a field and read fixedBytes bytes long one byte length prefixed UTF8 string
func (d *D) TryFieldScalarUTF8ShortStringFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextLenPrefixed(1, fixedBytes, UTF8BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF8ShortStringFixedLen adds a field and reads fixedBytes bytes long one byte length prefixed UTF8 string
func (d *D) FieldScalarUTF8ShortStringFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF8ShortStringFixedLen(name, fixedBytes, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF8ShortStringFixedLen")
	}
	return s
}

// TryFieldUTF8ShortStringFixedLen tries to add a field and read fixedBytes bytes long one byte length prefixed UTF8 string
func (d *D) TryFieldUTF8ShortStringFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF8ShortStringFixedLen(name, fixedBytes, sms...)
	return s.Actual, err
}

// FieldUTF8ShortStringFixedLen adds a field and reads fixedBytes bytes long one byte length prefixed UTF8 string
func (d *D) FieldUTF8ShortStringFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF8ShortStringFixedLen(name, fixedBytes, sms...).Actual
}

// Reader UTF8Null

// TryUTF8Null tries to read null terminated UTF8 string
func (d *D) TryUTF8Null() (string, error) { return d.tryTextNull(1, UTF8BOM) }

// UTF8Null reads null terminated UTF8 string
func (d *D) UTF8Null() string {
	v, err := d.tryTextNull(1, UTF8BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF8Null")
	}
	return v
}

// TryFieldScalarUTF8Null tries to add a field and read null terminated UTF8 string
func (d *D) TryFieldScalarUTF8Null(name string, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNull(1, UTF8BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF8Null adds a field and reads null terminated UTF8 string
func (d *D) FieldScalarUTF8Null(name string, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF8Null(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF8Null")
	}
	return s
}

// TryFieldUTF8Null tries to add a field and read null terminated UTF8 string
func (d *D) TryFieldUTF8Null(name string, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF8Null(name, sms...)
	return s.Actual, err
}

// FieldUTF8Null adds a field and reads null terminated UTF8 string
func (d *D) FieldUTF8Null(name string, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF8Null(name, sms...).Actual
}

// Reader UTF16Null

// TryUTF16Null tries to read null terminated UTF16 string, default big-endian and accepts BOM
func (d *D) TryUTF16Null() (string, error) { return d.tryTextNull(2, UTF16BOM) }

// UTF16Null reads null terminated UTF16 string, default big-endian and accepts BOM
func (d *D) UTF16Null() string {
	v, err := d.tryTextNull(2, UTF16BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF16Null")
	}
	return v
}

// TryFieldScalarUTF16Null tries to add a field and read null terminated UTF16 string, default big-endian and accepts BOM
func (d *D) TryFieldScalarUTF16Null(name string, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNull(2, UTF16BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF16Null adds a field and reads null terminated UTF16 string, default big-endian and accepts BOM
func (d *D) FieldScalarUTF16Null(name string, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF16Null(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF16Null")
	}
	return s
}

// TryFieldUTF16Null tries to add a field and read null terminated UTF16 string, default big-endian and accepts BOM
func (d *D) TryFieldUTF16Null(name string, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF16Null(name, sms...)
	return s.Actual, err
}

// FieldUTF16Null adds a field and reads null terminated UTF16 string, default big-endian and accepts BOM
func (d *D) FieldUTF16Null(name string, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF16Null(name, sms...).Actual
}

// Reader UTF16LENull

// TryUTF16LENull tries to read null terminated UTF16LE string
func (d *D) TryUTF16LENull() (string, error) { return d.tryTextNull(2, UTF16LE) }

// UTF16LENull reads null terminated UTF16LE string
func (d *D) UTF16LENull() string {
	v, err := d.tryTextNull(2, UTF16LE)
	if err != nil {
		d.IOPanic(err, "", "UTF16LENull")
	}
	return v
}

// TryFieldScalarUTF16LENull tries to add a field and read null terminated UTF16LE string
func (d *D) TryFieldScalarUTF16LENull(name string, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNull(2, UTF16LE)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF16LENull adds a field and reads null terminated UTF16LE string
func (d *D) FieldScalarUTF16LENull(name string, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF16LENull(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF16LENull")
	}
	return s
}

// TryFieldUTF16LENull tries to add a field and read null terminated UTF16LE string
func (d *D) TryFieldUTF16LENull(name string, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF16LENull(name, sms...)
	return s.Actual, err
}

// FieldUTF16LENull adds a field and reads null terminated UTF16LE string
func (d *D) FieldUTF16LENull(name string, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF16LENull(name, sms...).Actual
}

// Reader UTF16BENull

// TryUTF16BENull tries to read null terminated UTF16BE string
func (d *D) TryUTF16BENull() (string, error) { return d.tryTextNull(2, UTF16BE) }

// UTF16BENull reads null terminated UTF16BE string
func (d *D) UTF16BENull() string {
	v, err := d.tryTextNull(2, UTF16BE)
	if err != nil {
		d.IOPanic(err, "", "UTF16BENull")
	}
	return v
}

// TryFieldScalarUTF16BENull tries to add a field and read null terminated UTF16BE string
func (d *D) TryFieldScalarUTF16BENull(name string, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNull(2, UTF16BE)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF16BENull adds a field and reads null terminated UTF16BE string
func (d *D) FieldScalarUTF16BENull(name string, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF16BENull(name, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF16BENull")
	}
	return s
}

// TryFieldUTF16BENull tries to add a field and read null terminated UTF16BE string
func (d *D) TryFieldUTF16BENull(name string, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF16BENull(name, sms...)
	return s.Actual, err
}

// FieldUTF16BENull adds a field and reads null terminated UTF16BE string
func (d *D) FieldUTF16BENull(name string, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF16BENull(name, sms...).Actual
}

// Reader UTF8NullFixedLen

// TryUTF8NullFixedLen tries to read fixedBytes bytes long null terminated UTF8 string
func (d *D) TryUTF8NullFixedLen(fixedBytes int) (string, error) {
	return d.tryTextNullLen(fixedBytes, UTF8BOM)
}

// UTF8NullFixedLen reads fixedBytes bytes long null terminated UTF8 string
func (d *D) UTF8NullFixedLen(fixedBytes int) string {
	v, err := d.tryTextNullLen(fixedBytes, UTF8BOM)
	if err != nil {
		d.IOPanic(err, "", "UTF8NullFixedLen")
	}
	return v
}

// TryFieldScalarUTF8NullFixedLen tries to add a field and read fixedBytes bytes long null terminated UTF8 string
func (d *D) TryFieldScalarUTF8NullFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNullLen(fixedBytes, UTF8BOM)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarUTF8NullFixedLen adds a field and reads fixedBytes bytes long null terminated UTF8 string
func (d *D) FieldScalarUTF8NullFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarUTF8NullFixedLen(name, fixedBytes, sms...)
	if err != nil {
		d.IOPanic(err, name, "UTF8NullFixedLen")
	}
	return s
}

// TryFieldUTF8NullFixedLen tries to add a field and read fixedBytes bytes long null terminated UTF8 string
func (d *D) TryFieldUTF8NullFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarUTF8NullFixedLen(name, fixedBytes, sms...)
	return s.Actual, err
}

// FieldUTF8NullFixedLen adds a field and reads fixedBytes bytes long null terminated UTF8 string
func (d *D) FieldUTF8NullFixedLen(name string, fixedBytes int, sms ...scalar.StrMapper) string {
	return d.FieldScalarUTF8NullFixedLen(name, fixedBytes, sms...).Actual
}

// Reader Str

// TryStr tries to read nBytes bytes using encoding e
func (d *D) TryStr(nBytes int, e encoding.Encoding) (string, error) { return d.tryText(nBytes, e) }

// Str reads nBytes bytes using encoding e
func (d *D) Str(nBytes int, e encoding.Encoding) string {
	v, err := d.tryText(nBytes, e)
	if err != nil {
		d.IOPanic(err, "", "Str")
	}
	return v
}

// TryFieldScalarStr tries to add a field and read nBytes bytes using encoding e
func (d *D) TryFieldScalarStr(name string, nBytes int, e encoding.Encoding, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryText(nBytes, e)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarStr adds a field and reads nBytes bytes using encoding e
func (d *D) FieldScalarStr(name string, nBytes int, e encoding.Encoding, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarStr(name, nBytes, e, sms...)
	if err != nil {
		d.IOPanic(err, name, "Str")
	}
	return s
}

// TryFieldStr tries to add a field and read nBytes bytes using encoding e
func (d *D) TryFieldStr(name string, nBytes int, e encoding.Encoding, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarStr(name, nBytes, e, sms...)
	return s.Actual, err
}

// FieldStr adds a field and reads nBytes bytes using encoding e
func (d *D) FieldStr(name string, nBytes int, e encoding.Encoding, sms ...scalar.StrMapper) string {
	return d.FieldScalarStr(name, nBytes, e, sms...).Actual
}

// Reader StrNull

// TryStrNull tries to read null terminated string using encoding e
func (d *D) TryStrNull(e encoding.Encoding) (string, error) { return d.tryTextNull(1, e) }

// StrNull reads null terminated string using encoding e
func (d *D) StrNull(e encoding.Encoding) string {
	v, err := d.tryTextNull(1, e)
	if err != nil {
		d.IOPanic(err, "", "StrNull")
	}
	return v
}

// TryFieldScalarStrNull tries to add a field and read null terminated string using encoding e
func (d *D) TryFieldScalarStrNull(name string, e encoding.Encoding, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNull(1, e)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarStrNull adds a field and reads null terminated string using encoding e
func (d *D) FieldScalarStrNull(name string, e encoding.Encoding, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarStrNull(name, e, sms...)
	if err != nil {
		d.IOPanic(err, name, "StrNull")
	}
	return s
}

// TryFieldStrNull tries to add a field and read null terminated string using encoding e
func (d *D) TryFieldStrNull(name string, e encoding.Encoding, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarStrNull(name, e, sms...)
	return s.Actual, err
}

// FieldStrNull adds a field and reads null terminated string using encoding e
func (d *D) FieldStrNull(name string, e encoding.Encoding, sms ...scalar.StrMapper) string {
	return d.FieldScalarStrNull(name, e, sms...).Actual
}

// Reader StrNullFixedLen

// TryStrNullFixedLen tries to read fixedBytes bytes long null terminated string using encoding e
func (d *D) TryStrNullFixedLen(fixedBytes int, e encoding.Encoding) (string, error) {
	return d.tryTextNullLen(fixedBytes, e)
}

// StrNullFixedLen reads fixedBytes bytes long null terminated string using encoding e
func (d *D) StrNullFixedLen(fixedBytes int, e encoding.Encoding) string {
	v, err := d.tryTextNullLen(fixedBytes, e)
	if err != nil {
		d.IOPanic(err, "", "StrNullFixedLen")
	}
	return v
}

// TryFieldScalarStrNullFixedLen tries to add a field and read fixedBytes bytes long null terminated string using encoding e
func (d *D) TryFieldScalarStrNullFixedLen(name string, fixedBytes int, e encoding.Encoding, sms ...scalar.StrMapper) (*scalar.Str, error) {
	s, err := d.TryFieldScalarStrFn(name, func(d *D) (scalar.Str, error) {
		v, err := d.tryTextNullLen(fixedBytes, e)
		return scalar.Str{Actual: v}, err
	}, sms...)
	if err != nil {
		return nil, err
	}
	return s, err
}

// FieldScalarStrNullFixedLen adds a field and reads fixedBytes bytes long null terminated string using encoding e
func (d *D) FieldScalarStrNullFixedLen(name string, fixedBytes int, e encoding.Encoding, sms ...scalar.StrMapper) *scalar.Str {
	s, err := d.TryFieldScalarStrNullFixedLen(name, fixedBytes, e, sms...)
	if err != nil {
		d.IOPanic(err, name, "StrNullFixedLen")
	}
	return s
}

// TryFieldStrNullFixedLen tries to add a field and read fixedBytes bytes long null terminated string using encoding e
func (d *D) TryFieldStrNullFixedLen(name string, fixedBytes int, e encoding.Encoding, sms ...scalar.StrMapper) (string, error) {
	s, err := d.TryFieldScalarStrNullFixedLen(name, fixedBytes, e, sms...)
	return s.Actual, err
}

// FieldStrNullFixedLen adds a field and reads fixedBytes bytes long null terminated string using encoding e
func (d *D) FieldStrNullFixedLen(name string, fixedBytes int, e encoding.Encoding, sms ...scalar.StrMapper) string {
	return d.FieldScalarStrNullFixedLen(name, fixedBytes, e, sms...).Actual
}
