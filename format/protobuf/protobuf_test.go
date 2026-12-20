package protobuf

import (
	"context"
	"os"
	"testing"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func TestProtobufSignedAndNestedMessage(t *testing.T) {
	msg, err := os.ReadFile("testdata/signed_and_nested")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	schema := format.Protobuf_In{
		Message: format.ProtoBufMessage{
			1: {Name: "i32", Type: format.ProtoBufTypeInt32},
			2: {Name: "i64", Type: format.ProtoBufTypeInt64},
			3: {Name: "s32", Type: format.ProtoBufTypeSInt32},
			4: {Name: "s64", Type: format.ProtoBufTypeSInt64},
			5: {
				Name: "sub",
				Type: format.ProtoBufTypeMessage,
				Message: format.ProtoBufMessage{
					1: {Name: "label", Type: format.ProtoBufTypeString},
					2: {Name: "delta", Type: format.ProtoBufTypeSInt32},
				},
			},
			6: {Name: "after", Type: format.ProtoBufTypeInt32},
		},
	}

	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: protobufDecode}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(msg, -1), group, decode.Options{
		IsRoot: true,
		InArg:  schema,
	})
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	root, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound root, got %T", v.V)
	}
	fields, ok := root.ByName["fields"].V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound fields, got %T", root.ByName["fields"].V)
	}
	if len(fields.Children) != 6 {
		t.Fatalf("expected 6 outer fields, got %d", len(fields.Children))
	}

	wantSint := map[int]int64{
		0: 101,
		1: 42,
		2: -1,
		3: 42,
		5: 7,
	}
	for idx, want := range wantSint {
		f, ok := fields.Children[idx].V.(*decode.Compound)
		if !ok {
			t.Fatalf("field[%d]: expected *decode.Compound, got %T", idx, fields.Children[idx].V)
		}
		val, ok := f.ByName["value"].V.(*scalar.Sint)
		if !ok {
			t.Fatalf("field[%d]: expected *scalar.Sint value, got %T", idx, f.ByName["value"].V)
		}
		if val.Actual != want {
			t.Errorf("field[%d]: got %d, want %d", idx, val.Actual, want)
		}
	}

	subField, ok := fields.Children[4].V.(*decode.Compound)
	if !ok {
		t.Fatalf("sub field: expected *decode.Compound, got %T", fields.Children[4].V)
	}
	subFields, ok := subField.ByName["fields"].V.(*decode.Compound)
	if !ok {
		t.Fatalf("sub fields: expected *decode.Compound, got %T", subField.ByName["fields"].V)
	}
	if len(subFields.Children) != 2 {
		t.Fatalf("expected 2 nested fields, got %d", len(subFields.Children))
	}

	sub0, ok := subFields.Children[0].V.(*decode.Compound)
	if !ok {
		t.Fatalf("sub[0]: expected *decode.Compound, got %T", subFields.Children[0].V)
	}
	sub0Val, ok := sub0.ByName["value"].V.(*scalar.Str)
	if !ok || sub0Val.Actual != "hi" {
		t.Errorf("sub[0].value: got %#v, want %q", sub0.ByName["value"].V, "hi")
	}

	sub1, ok := subFields.Children[1].V.(*decode.Compound)
	if !ok {
		t.Fatalf("sub[1]: expected *decode.Compound, got %T", subFields.Children[1].V)
	}
	sub1Val, ok := sub1.ByName["value"].V.(*scalar.Sint)
	if !ok || sub1Val.Actual != -2 {
		t.Errorf("sub[1].value: got %#v, want -2", sub1.ByName["value"].V)
	}
}
