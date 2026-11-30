# simple_interval_tree

An interval tree that stores half-open intervals `[Low, High)` and answers
stabbing queries: given a point, it returns every interval that contains it.

```go
package main

import (
	"fmt"

	simple_interval_tree "github.com/example/simple_interval_tree"
)

func main() {
	tree := simple_interval_tree.New()
	tree.Insert(simple_interval_tree.Interval{Low: 0, High: 10})
	tree.Insert(simple_interval_tree.Interval{Low: 5, High: 15})
	tree.Insert(simple_interval_tree.Interval{Low: 20, High: 30})
	tree.Build()

	for _, iv := range tree.Query(7) {
		fmt.Printf("[%g, %g)\n", iv.Low, iv.High)
	}
	// Output:
	// [0, 10)
	// [5, 15)
}
```

## Why this exists

The naive way to answer "which intervals contain this point?" is to scan every
interval. That is fine for a handful of intervals and painful for a hundred
thousand. A centered interval tree cuts the scan down to the intervals that can
possibly match, which is what you want when the same set of intervals is queried
repeatedly against different points.

The trade-off is a two-phase API. `Insert` is cheap and leaves the internal
sorting lists unsorted; `Build` sorts them once. Queries are correct either way,
but the pruning that makes them fast only kicks in after `Build`. If you build a
tree once and query it many times you pay the sort cost once. If you interleave
inserts and queries you should call `Build` after each batch, or accept the
slower scan of unsorted lists.

## The awkward edge

Intervals are half-open: `[Low, High)`. A point equal to `High` is not
contained, so `[0, 2)` and `[2, 4)` do not overlap. If you were expecting closed
intervals, add one to your high endpoints before inserting. Intervals with
`Low >= High` are silently ignored, because an empty or inverted interval can
never contain a point and storing it would only slow queries down.

## API

- `type Interval struct { Low, High float64 }` — a half-open interval.
- `func (iv Interval) Contains(p float64) bool` — reports whether `p` is in `iv`.
- `type Tree struct{ ... }` — the tree. The zero value is an empty, usable tree.
- `func New() *Tree` — returns an empty tree.
- `func (t *Tree) Insert(iv Interval)` — adds an interval; ignores empty or inverted ones.
- `func (t *Tree) Build()` — sorts internal lists so queries prune effectively.
- `func (t *Tree) Query(p float64) []Interval` — returns all intervals containing `p`.
- `func (t *Tree) Len() int` — returns the number of stored intervals.
