package simple_interval_tree

import (
	"math"
	"sort"
	"testing"
)

const eps = 1e-9

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < eps
}

// sortIntervals returns a canonical ordering of intervals so tests can
// compare slices regardless of the order Query returns them in.
func sortIntervals(in []Interval) []Interval {
	out := make([]Interval, len(in))
	copy(out, in)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Low != out[j].Low {
			return out[i].Low < out[j].Low
		}
		return out[i].High < out[j].High
	})
	return out
}

func intervalsEqual(a, b []Interval) bool {
	if len(a) != len(b) {
		return false
	}
	sa := sortIntervals(a)
	sb := sortIntervals(b)
	for i := range sa {
		if !almostEqual(sa[i].Low, sb[i].Low) || !almostEqual(sa[i].High, sb[i].High) {
			return false
		}
	}
	return true
}

func TestIntervalContains(t *testing.T) {
	iv := Interval{Low: 1, High: 3}
	cases := []struct {
		p    float64
		want bool
	}{
		{0, false},
		{1, true},
		{2, true},
		{3, false}, // half-open: High is excluded
		{4, false},
	}
	for _, c := range cases {
		if got := iv.Contains(c.p); got != c.want {
			t.Errorf("Contains(%v) = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestEmptyTree(t *testing.T) {
	tree := New()
	tree.Build()
	if got := tree.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
	got := tree.Query(5)
	if len(got) != 0 {
		t.Fatalf("Query on empty tree returned %d intervals, want 0", len(got))
	}
}

func TestZeroValueTreeIsUsable(t *testing.T) {
	var tree Tree
	tree.Insert(Interval{Low: 0, High: 10})
	tree.Build()
	got := tree.Query(5)
	want := []Interval{{Low: 0, High: 10}}
	if !intervalsEqual(got, want) {
		t.Fatalf("Query(5) = %v, want %v", got, want)
	}
}

func TestSingleInterval(t *testing.T) {
	tree := New()
	tree.Insert(Interval{Low: 1, High: 5})
	tree.Build()

	if got := tree.Query(0); len(got) != 0 {
		t.Errorf("Query(0) = %v, want empty", got)
	}
	if got := tree.Query(1); !intervalsEqual(got, []Interval{{1, 5}}) {
		t.Errorf("Query(1) = %v, want [{1 5}]", got)
	}
	if got := tree.Query(3); !intervalsEqual(got, []Interval{{1, 5}}) {
		t.Errorf("Query(3) = %v, want [{1 5}]", got)
	}
	if got := tree.Query(5); len(got) != 0 {
		t.Errorf("Query(5) = %v, want empty (half-open)", got)
	}
}

func TestDisjointIntervals(t *testing.T) {
	tree := New()
	tree.Insert(Interval{Low: 0, High: 1})
	tree.Insert(Interval{Low: 2, High: 3})
	tree.Insert(Interval{Low: 4, High: 5})
	tree.Build()

	if got := tree.Query(0.5); !intervalsEqual(got, []Interval{{0, 1}}) {
		t.Errorf("Query(0.5) = %v, want [{0 1}]", got)
	}
	if got := tree.Query(2.5); !intervalsEqual(got, []Interval{{2, 3}}) {
		t.Errorf("Query(2.5) = %v, want [{2 3}]", got)
	}
	if got := tree.Query(1.5); len(got) != 0 {
		t.Errorf("Query(1.5) = %v, want empty", got)
	}
}

func TestNestedIntervals(t *testing.T) {
	tree := New()
	tree.Insert(Interval{Low: 0, High: 100})
	tree.Insert(Interval{Low: 10, High: 20})
	tree.Insert(Interval{Low: 15, High: 25})
	tree.Build()

	got := tree.Query(17)
	want := []Interval{{0, 100}, {10, 20}, {15, 25}}
	if !intervalsEqual(got, want) {
		t.Fatalf("Query(17) = %v, want %v", got, want)
	}

	got = tree.Query(22)
	want = []Interval{{0, 100}, {15, 25}}
	if !intervalsEqual(got, want) {
		t.Fatalf("Query(22) = %v, want %v", got, want)
	}
}

func TestOverlappingAtEndpoint(t *testing.T) {
	// [0,2) and [2,4) do not overlap; point 2 is in the second only.
	tree := New()
	tree.Insert(Interval{Low: 0, High: 2})
	tree.Insert(Interval{Low: 2, High: 4})
	tree.Build()

	if got := tree.Query(2); !intervalsEqual(got, []Interval{{2, 4}}) {
		t.Errorf("Query(2) = %v, want [{2 4}]", got)
	}
}

func TestEmptyIntervalsIgnored(t *testing.T) {
	tree := New()
	tree.Insert(Interval{Low: 5, High: 5}) // empty
	tree.Insert(Interval{Low: 7, High: 3}) // inverted
	tree.Insert(Interval{Low: 0, High: 10})
	tree.Build()

	if got := tree.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
	if got := tree.Query(5); !intervalsEqual(got, []Interval{{0, 10}}) {
		t.Errorf("Query(5) = %v, want [{0 10}]", got)
	}
}

func TestDuplicateIntervals(t *testing.T) {
	tree := New()
	iv := Interval{Low: 1, High: 4}
	tree.Insert(iv)
	tree.Insert(iv)
	tree.Build()

	got := tree.Query(2)
	if len(got) != 2 {
		t.Fatalf("Query(2) returned %d intervals, want 2", len(got))
	}
	for _, g := range got {
		if !almostEqual(g.Low, iv.Low) || !almostEqual(g.High, iv.High) {
			t.Errorf("got %v, want %v", g, iv)
		}
	}
}

func TestQueryBeforeBuildStillCorrect(t *testing.T) {
	tree := New()
	tree.Insert(Interval{Low: 0, High: 10})
	tree.Insert(Interval{Low: 5, High: 15})
	tree.Insert(Interval{Low: 20, High: 30})
	// Deliberately skip Build.

	got := tree.Query(7)
	want := []Interval{{0, 10}, {5, 15}}
	if !intervalsEqual(got, want) {
		t.Fatalf("Query(7) = %v, want %v", got, want)
	}
}

func TestQueryAtCenter(t *testing.T) {
	tree := New()
	tree.Insert(Interval{Low: 0, High: 10})
	tree.Insert(Interval{Low: 5, High: 15})
	tree.Insert(Interval{Low: 10, High: 20})
	tree.Build()

	// The root center is the low endpoint of the first inserted interval, 0.
	// Query exactly at an endpoint to exercise the boundary branches.
	got := tree.Query(0)
	want := []Interval{{0, 10}}
	if !intervalsEqual(got, want) {
		t.Fatalf("Query(0) = %v, want %v", got, want)
	}

	got = tree.Query(10)
	want = []Interval{{5, 15}, {10, 20}}
	if !intervalsEqual(got, want) {
		t.Fatalf("Query(10) = %v, want %v", got, want)
	}
}

func TestManyIntervals(t *testing.T) {
	tree := New()
	// A deterministic grid of intervals.
	for i := 0; i < 50; i++ {
		low := float64(i)
		high := low + float64(i%7+1)
		tree.Insert(Interval{Low: low, High: high})
	}
	tree.Build()

	// For each integer point, brute-force the expected answer and compare.
	for p := -1; p <= 55; p++ {
		var want []Interval
		for i := 0; i < 50; i++ {
			low := float64(i)
			high := low + float64(i%7+1)
			iv := Interval{Low: low, High: high}
			if iv.Contains(float64(p)) {
				want = append(want, iv)
			}
		}
		got := tree.Query(float64(p))
		if !intervalsEqual(got, want) {
			t.Fatalf("Query(%d) = %v, want %v", p, got, want)
		}
	}
}

func TestLenCountsAllIntervals(t *testing.T) {
	tree := New()
	for i := 0; i < 20; i++ {
		tree.Insert(Interval{Low: float64(i), High: float64(i + 3)})
	}
	tree.Build()
	if got := tree.Len(); got != 20 {
		t.Fatalf("Len() = %d, want 20", got)
	}
}
