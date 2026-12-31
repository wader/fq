package kdl

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseKDL(t *testing.T) {
	in := "package name=\"hello\" {\n    dep \"fq\"\n    dep \"gojq\" optional=#true\n}\n"
	p := &parser{src: []byte(in)}
	got := groupChildren(p.nodes())
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"name":"hello"`, `"fq"`, `"gojq"`, `"optional":true`} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %s in %s", want, s)
		}
	}
}
