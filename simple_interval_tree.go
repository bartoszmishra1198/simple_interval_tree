// Package simple_interval_tree provides an interval tree that stores intervals
// indexed by their endpoints and answers stabbing queries: given a point, it
// returns every interval that contains that point.
//
// The tree is a centered interval tree. Each node holds a center value and
// three groups of intervals: those entirely to the left of the center, those
// entirely to the right, and those spanning the center. The spanning intervals
// are stored sorted by their low endpoint (ascending) and by their high
// endpoint (descending), which lets a stabbing query walk them in order and
// stop as soon as the intervals can no longer contain the query point.
//
// Intervals are half-open: [Low, High). An interval contains a point p when
// Low <= p < High. This choice makes adjacent intervals disjoint and is the
// convention used throughout the library.
package simple_interval_tree

import "sort"

// Interval is a half-open interval [Low, High).
//
// Low and High are float64 so that callers can use the same type for
// continuous and discrete domains without surprises from integer division.
type Interval struct {
	Low  float64
	High float64
}

// Contains reports whether the interval contains p.
//
// The interval is half-open, so p == High is not contained. This keeps
// adjacent intervals from overlapping at their shared endpoint.
func (iv Interval) Contains(p float64) bool {
	return iv.Low <= p && p < iv.High
}

// node is a single node of the interval tree.
//
// left holds intervals with High <= center, right holds intervals with
// Low >= center, and spanning holds intervals with Low < center <= High.
// spanning is kept in two orders so queries can prune early.
type node struct {
	center    float64
	left      *node
	right     *node
	byLow     []Interval // spanning intervals sorted by Low ascending
	byHigh    []Interval // spanning intervals sorted by High descending
}

// Tree is an interval tree. The zero value is an empty tree ready for use.
type Tree struct {
	root *node
}

// New returns an empty tree.
//
// The constructor exists so callers do not have to remember that the zero
// value is usable; it also gives a place to hang future options.
func New() *Tree {
	return &Tree{}
}

// Insert adds iv to the tree.
//
// Intervals with Low >= High are ignored: an empty or inverted interval can
// never contain a point, so storing it would only slow down queries. The
// method is safe to call on a nil *Tree? No: like the rest of the API, it
// requires a non-nil receiver. Use New or a zero-value Tree.
func (t *Tree) Insert(iv Interval) {
	if iv.Low >= iv.High {
		return
	}
	t.root = insert(t.root, iv)
}

// insert places iv into the subtree rooted at n and returns the new root.
func insert(n *node, iv Interval) *node {
	if n == nil {
		return &node{
			center: iv.Low,
			byLow:  []Interval{iv},
			byHigh: []Interval{iv},
		}
	}
	switch {
	case iv.High <= n.center:
		n.left = insert(n.left, iv)
	case iv.Low >= n.center:
		n.right = insert(n.right, iv)
	default:
		n.byLow = append(n.byLow, iv)
		n.byHigh = append(n.byHigh, iv)
	}
	return n
}

// build sorts the spanning lists of every node in the subtree rooted at n.
// It must be called after a batch of inserts and before any query.
func build(n *node) {
	if n == nil {
		return
	}
	sort.Slice(n.byLow, func(i, j int) bool { return n.byLow[i].Low < n.byLow[j].Low })
	sort.Slice(n.byHigh, func(i, j int) bool { return n.byHigh[i].High > n.byHigh[j].High })
	build(n.left)
	build(n.right)
}

// Build sorts the internal lists so queries can run in O(log n + k) time.
//
// Inserts are O(log n) each but leave the spanning lists unsorted, so a tree
// that has been mutated since the last Build must be rebuilt before querying.
// A tree built once and then queried many times pays the sort cost once.
func (t *Tree) Build() {
	build(t.root)
}

// Query returns every interval in the tree that contains p.
//
// The result is a fresh slice; the caller owns it. Order is not specified.
// Query is safe to call on a tree that has never been built: it will still
// return correct results, but the pruning based on the sorted spanning lists
// is only effective after Build.
func (t *Tree) Query(p float64) []Interval {
	var out []Interval
	query(t.root, p, &out)
	if out == nil {
		return []Interval{}
	}
	return out
}

// query walks the subtree rooted at n, appending matches to out.
func query(n *node, p float64, out *[]Interval) {
	if n == nil {
		return
	}
	if p < n.center {
		// p is left of the center: only left subtree and spanning intervals
		// with Low <= p can contain p. byLow is sorted ascending, so we can
		// stop at the first Low > p.
		for _, iv := range n.byLow {
			if iv.Low > p {
				break
			}
			if iv.Contains(p) {
				*out = append(*out, iv)
			}
		}
		query(n.left, p, out)
	} else {
		// p >= n.center: only right subtree and spanning intervals with
		// High > p can contain p. byHigh is sorted descending, so we can
		// stop at the first High <= p.
		for _, iv := range n.byHigh {
			if iv.High <= p {
				break
			}
			if iv.Contains(p) {
				*out = append(*out, iv)
			}
		}
		query(n.right, p, out)
	}
}

// Len returns the number of intervals stored in the tree.
//
// It walks the whole tree, so it is O(n); it exists mainly for tests and
// diagnostics rather than for hot paths.
func (t *Tree) Len() int {
	return count(t.root)
}

func count(n *node) int {
	if n == nil {
		return 0
	}
	return len(n.byLow) + count(n.left) + count(n.right)
}
