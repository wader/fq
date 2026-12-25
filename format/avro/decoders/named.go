package decoders

import (
	"errors"

	"github.com/wader/fq/format/avro/schema"
	"github.com/wader/fq/pkg/decode"
)

func decodeNamedFn(s schema.SimplifiedSchema) (DecodeFn, error) {
	if s.Named == nil {
		return nil, errors.New("named reference must have a schema")
	}

	// A named schema can refer to itself so its decoder is created when first used.
	var decodeFn DecodeFn
	return func(name string, d *decode.D) any {
		if decodeFn == nil {
			var err error
			if decodeFn, err = DecodeFnForSchema(*s.Named); err != nil {
				d.Fatalf("failed getting decodeFn for %s: %v", s.Named.Name, err)
			}
		}
		return decodeFn(name, d)
	}, nil
}
