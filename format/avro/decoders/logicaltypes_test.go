package decoders

import (
	"testing"
	"time"
	_ "time/tzdata" // Provide zone data on systems without a zoneinfo database.

	"github.com/wader/fq/pkg/scalar"
)

func TestDateMapperDaylightSaving(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })

	got, err := (DateMapper{}).MapSint(scalar.Sint{Actual: 181})
	if err != nil {
		t.Fatal(err)
	}
	if got.Sym != "1970-07-01" {
		t.Fatalf("date 181 = %v, want 1970-07-01", got.Sym)
	}
}
