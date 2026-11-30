package ranges

import (
	"cmp"
	"fmt"
	"slices"
)

type Range struct {
	Start int64
	Len   int64
}

func (r Range) Stop() int64 { return r.Start + r.Len }

func (r Range) String() string { return fmt.Sprintf("%d:%d", r.Start, r.Len) }

func (r Range) IsZero() bool { return r.Start == 0 && r.Len == 0 }

func MinMax(a, b Range) Range {
	minStart := min(a.Start, b.Start)
	maxStop := max(a.Stop(), b.Stop())
	return Range{Start: minStart, Len: maxStop - minStart}
}

type GapsBuilder struct {
	runs       []Range // merged and ordered while ranges are added in order
	outOfOrder bool    // out of order range seen, merging is deferred to Gaps
}

func (b *GapsBuilder) Add(r Range) {
	if r.Len == 0 {
		return
	}
	if b.outOfOrder {
		b.runs = append(b.runs, r)
		return
	}
	if n := len(b.runs); n > 0 {
		last := &b.runs[n-1]
		if r.Start >= last.Start {
			// in order, merge into the last run or append a new one
			if r.Start <= last.Stop()+1 {
				if r.Stop() > last.Stop() {
					last.Len = r.Stop() - last.Start
				}
			} else {
				b.runs = append(b.runs, r)
			}
			return
		}
		// out of order, defer merging to Gaps
		b.outOfOrder = true
	}
	b.runs = append(b.runs, r)
}

// Gaps returns the gaps between the added ranges limited by the total range.
func (b *GapsBuilder) Gaps(total Range) []Range {
	if total.Len == 0 {
		return []Range{}
	}
	if b.outOfOrder {
		slices.SortFunc(b.runs, func(a, b Range) int { return cmp.Compare(a.Start, b.Start) })
		// merge runs in place, the write index never passes the read index
		j := 0
		for i := 1; i < len(b.runs); i++ {
			if r := b.runs[i]; r.Start <= b.runs[j].Stop()+1 {
				if r.Stop() > b.runs[j].Stop() {
					b.runs[j].Len = r.Stop() - b.runs[j].Start
				}
			} else {
				j++
				b.runs[j] = r
			}
		}
		b.runs = b.runs[:j+1]
	}
	if len(b.runs) == 0 {
		return []Range{total}
	}

	// runs are ordered and non-adjacent so gaps between them are
	// never zero, gaps are limited by the total range
	gaps := make([]Range, 0, len(b.runs)+1)
	if b.runs[0].Start != total.Start {
		gaps = append(gaps, Range{Start: 0, Len: b.runs[0].Start})
	}
	for i := range len(b.runs) - 1 {
		if stop := b.runs[i].Stop(); stop < total.Stop() {
			end := min(b.runs[i+1].Start, total.Stop())
			gaps = append(gaps, Range{Start: stop, Len: end - stop})
		}
	}
	if stop := b.runs[len(b.runs)-1].Stop(); stop < total.Stop() {
		gaps = append(gaps, Range{Start: stop, Len: total.Stop() - stop})
	}
	return gaps
}
