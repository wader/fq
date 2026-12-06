package ebml

import "testing"

func TestFindParentIDUnknownStart(t *testing.T) {
	// start id not in map must not panic
	if _, ok := FindParentID(map[ID]Element{}, 0x4281, 0x1a45dfa3); ok {
		t.Fatal("expected not found")
	}
}
