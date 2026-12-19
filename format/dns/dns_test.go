package dns

import (
	"context"
	"strings"
	"testing"

	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

func TestDNSChainedCompressionPointers(t *testing.T) {
	// DNS response packet:
	//   Header (12 bytes): id=0x1234, flags=0x8180, qd=1, an=2, ns=0, ar=0
	//   0x0c: Question name = "example.com" (07 "example" 03 "com" 00), QTYPE=A, QCLASS=IN
	//   0x1d: Answer 1 name = pointer -> 0x0c ("example.com"), A IN TTL=60 RD=1.2.3.4
	//   0x2d: Answer 2 name = "www" + pointer -> 0x1d (chained pointer -> 0x0c), A IN TTL=60 RD=5.6.7.8
	pkt := []byte{
		// Header (0x00..0x0b)
		0x12, 0x34, 0x81, 0x80,
		0x00, 0x01, // qd_count = 1
		0x00, 0x02, // an_count = 2
		0x00, 0x00, // ns_count = 0
		0x00, 0x00, // ar_count = 0
		// Question (0x0c..0x1c)
		0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e',
		0x03, 'c', 'o', 'm',
		0x00,
		0x00, 0x01, 0x00, 0x01,
		// Answer 1 (0x1d..0x2c): pointer to 0x0c
		0xc0, 0x0c,
		0x00, 0x01, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x3c,
		0x00, 0x04, 1, 2, 3, 4,
		// Answer 2 (0x2d..0x40): "www" + pointer to 0x1d (which points to 0x0c)
		0x03, 'w', 'w', 'w',
		0xc0, 0x1d,
		0x00, 0x01, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x3c,
		0x00, 0x04, 5, 6, 7, 8,
	}

	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: dnsUDPDecode}},
	}
	v, _, err := decode.Decode(context.Background(), bitio.NewBitReader(pkt, -1), group, decode.Options{
		IsRoot: true,
	})
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	root, ok := v.V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound root, got %T", v.V)
	}
	answers, ok := root.ByName["answers"].V.(*decode.Compound)
	if !ok || len(answers.Children) != 2 {
		t.Fatalf("expected 2 answers, got %#v", root.ByName["answers"])
	}
	ans2, ok := answers.Children[1].V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound answer[1], got %T", answers.Children[1].V)
	}
	nameField, ok := ans2.ByName["name"].V.(*decode.Compound)
	if !ok {
		t.Fatalf("expected *decode.Compound name, got %T", ans2.ByName["name"].V)
	}
	nameVal, ok := nameField.ByName["value"].V.(*scalar.Str)
	if !ok {
		t.Fatalf("expected *scalar.Str name.value, got %T", nameField.ByName["value"].V)
	}
	if nameVal.Actual != "www.example.com" {
		t.Fatalf("answer[1].name.value = %q, want %q", nameVal.Actual, "www.example.com")
	}
	addrVal, ok := ans2.ByName["address"].V.(*scalar.Str)
	if !ok || addrVal.Actual != "5.6.7.8" {
		t.Fatalf("answer[1].address = %#v, want %q", ans2.ByName["address"].V, "5.6.7.8")
	}
}

func TestDNSCompressionPointerLoop(t *testing.T) {
	// Question at offset 0x0c is a self-referencing pointer (0xc0 0x0c),
	// padded with extra bytes so an accidental 192-byte literal read would not hit EOF.
	pkt := make([]byte, 256)
	pkt[5] = 1 // qd_count = 1
	pkt[12] = 0xc0
	pkt[13] = 0x0c

	group := &decode.Group{
		Formats: []*decode.Format{{DecodeFn: dnsUDPDecode}},
	}
	_, _, err := decode.Decode(context.Background(), bitio.NewBitReader(pkt, -1), group, decode.Options{
		IsRoot: true,
	})
	if err == nil {
		t.Fatal("expected jump limit error, got nil")
	}
	if !strings.Contains(err.Error(), "more than 100 jumps") {
		t.Fatalf("expected max jump error, got: %v", err)
	}
}
