package ranges_test

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/wader/fq/pkg/ranges"
)

func rangeFromString(s string) ranges.Range {
	ps := strings.Split(s, ":")
	start, _ := strconv.Atoi(ps[0])
	l, _ := strconv.Atoi(ps[1])
	return ranges.Range{Start: int64(start), Len: int64(l)}
}

func sliceFromString(s string) []ranges.Range {
	rr := []ranges.Range{}
	for _, p := range strings.Split(s, " ") {
		if p == "" {
			continue
		}
		rr = append(rr, rangeFromString(p))
	}
	return rr
}

func TestRangeGaps(t *testing.T) {
	testCases := []struct {
		total    string
		ranges   string
		expected string
	}{
		{"0:0", "", ""},
		{"0:1", "", "0:1"},
		{"0:10", "", "0:10"},

		{"0:10", "0:10", ""},
		{"0:10", "0:0", "0:10"},

		{"0:10", "1:9", "0:1"},
		{"0:10", "0:9", "9:1"},

		{"0:10", "1:1 8:1", "0:1 2:6 9:1"},
		{"0:10", "1:1 2:5 8:1", "0:1 9:1"},
		{"0:10", "1:1 2:8 8:2", "0:1"},
		{"0:10", "0:4 2:8 8:2", ""},

		// handle empty ranges
		{"0:12", "4:4 8:0", "0:4 8:4"},
		{"0:12", "0:0 4:4", "0:4 8:4"},
		{"0:12", "0:0 4:4 8:0", "0:4 8:4"},
		{"0:12", "0:0 0:0 4:4 8:0 8:0", "0:4 8:4"},
		{"0:12", "8:0", "0:12"},

		// no gaps fast path, total already covered
		{"0:10", "0:20", ""},
		{"0:10", "0:10 2:2 20:5", ""},
		{"0:10", "5:5 0:5", ""},
		{"0:10", "2:4 0:3 6:4", ""},

		// gaps limited by total
		{"0:10", "0:2 20:5", "2:8"},
		{"0:10", "0:2 3:5 50:1", "8:2"},
	}

	gapsFns := []struct {
		name string
		fn   func(total ranges.Range, rr []ranges.Range) []ranges.Range
	}{
		{"GapsBuilder", func(total ranges.Range, rr []ranges.Range) []ranges.Range {
			var b ranges.GapsBuilder
			for _, r := range rr {
				b.Add(r)
			}
			return b.Gaps(total)
		}},
		// reverse order exercises the deferred sort and merge
		{"GapsBuilderReverse", func(total ranges.Range, rr []ranges.Range) []ranges.Range {
			var b ranges.GapsBuilder
			for i := len(rr) - 1; i >= 0; i-- {
				b.Add(rr[i])
			}
			return b.Gaps(total)
		}},
	}

	for _, gapsFn := range gapsFns {
		for _, tC := range testCases {
			t.Run(fmt.Sprintf("%s_%s_%s_%s", gapsFn.name, tC.total, tC.ranges, tC.expected), func(t *testing.T) {
				actual := gapsFn.fn(rangeFromString(tC.total), sliceFromString(tC.ranges))
				if !reflect.DeepEqual(sliceFromString(tC.expected), actual) {
					t.Errorf("expected %s, got %v", tC.expected, actual)
				}
			})
		}
	}
}
