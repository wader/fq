package schema_test

import (
	"testing"

	"github.com/wader/fq/format/avro/schema"
)

func TestFromSchemaStringNamed(t *testing.T) {
	testCases := []struct {
		name   string
		schema string
		err    string
	}{
		{
			name:   "union, array and map can end a recursion",
			schema: `{"type":"record","name":"A","fields":[{"name":"a","type":["null","A"]},{"name":"b","type":{"type":"array","items":"A"}},{"name":"c","type":{"type":"map","values":"A"}}]}`,
		},
		{
			name:   "same type in two fields",
			schema: `{"type":"record","name":"A","fields":[{"name":"a","type":{"type":"fixed","name":"F","size":2}},{"name":"b","type":"F"},{"name":"c","type":"F"}]}`,
		},
		{
			name:   "namespace",
			schema: `{"type":"record","name":"A","namespace":"x.y","fields":[{"name":"a","type":{"type":"enum","name":"E","symbols":["S"]}},{"name":"b","type":"x.y.E"}]}`,
		},
		{
			name:   "record in itself",
			schema: `{"type":"record","name":"A","fields":[{"name":"a","type":"A"}]}`,
			err:    "record A always contains itself",
		},
		{
			name:   "record in itself via other record",
			schema: `{"type":"record","name":"A","fields":[{"name":"b","type":{"type":"record","name":"B","fields":[{"name":"a","type":"A"}]}}]}`,
			err:    "record A always contains itself",
		},
		{
			name:   "unknown name",
			schema: `{"type":"record","name":"A","fields":[{"name":"a","type":"B"}]}`,
			err:    "failed parsing fields: failed parsing field a type: unknown type: B",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.name, func(t *testing.T) {
			_, err := schema.FromSchemaString(tC.schema)
			actual := ""
			if err != nil {
				actual = err.Error()
			}
			if actual != tC.err {
				t.Errorf("expected error %q, got %q", tC.err, actual)
			}
		})
	}
}
