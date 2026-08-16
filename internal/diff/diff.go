// Package diff says how two snapshots differ.
//
// A path in both snapshots with the same fingerprint and the same modification
// time is unchanged; the same fingerprint with a different time is touched; a
// different fingerprint is changed. A fingerprint that left one path and turned up
// at another is a move, and a move is reported instead of the added and removed
// pair it would otherwise look like.
package diff

import (
	"sort"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/tree"
)

// Item is one difference.
type Item struct {
	// Change says what kind of difference this is.
	Change model.Change
	// Path is the path in the newer snapshot, or the old path for a removal.
	Path string
	// Was is where the contents used to sit, for a move.
	Was string
	// OldSize is the size before, and NewSize the size after.
	OldSize int64
	// NewSize is the size after.
	NewSize int64
}

// Delta is how much bigger the path got.
func (i Item) Delta() int64 {
	return i.NewSize - i.OldSize
}

// Report is one whole comparison.
type Report struct {
	// OldRoot and NewRoot are the roots the two snapshots were taken under.
	OldRoot string
	// NewRoot is the root the newer snapshot was taken under.
	NewRoot string
	// Items is every difference, in listing order within each kind.
	Items []Item
	// Same is how many paths both snapshots hold unchanged.
	Same int
	// OldCount and NewCount are how many entries each snapshot holds.
	OldCount int
	// NewCount is how many entries the newer snapshot holds.
	NewCount int
}

// Of compares two snapshots.
func Of(old, fresh *tree.Tree) (Report, error) {
	if old == nil || fresh == nil {
		return Report{}, errs.New(errs.CodeUsage, "a comparison needs two snapshots")
	}
	out := Report{
		OldRoot:  old.Root,
		NewRoot:  fresh.Root,
		OldCount: old.Count(),
		NewCount: fresh.Count(),
	}

	oldByPath := byPath(old)
	newByPath := byPath(fresh)

	var added, removed []string
	for _, e := range fresh.Entries() {
		if _, both := oldByPath[e.Path]; !both {
			added = append(added, e.Path)
		}
	}
	for _, e := range old.Entries() {
		if _, both := newByPath[e.Path]; !both {
			removed = append(removed, e.Path)
		}
	}

	// A fingerprint that left one path and turned up at another is a move.
	movedFrom := map[string]string{}
	takenUp := map[string]bool{}
	for _, gone := range removed {
		was := oldByPath[gone]
		if !was.IsFile() {
			continue
		}
		for _, fresh := range added {
			if takenUp[fresh] {
				continue
			}
			now := newByPath[fresh]
			if now.IsFile() && now.Digest == was.Digest {
				movedFrom[fresh] = gone
				takenUp[fresh] = true
				break
			}
		}
	}
	movedAway := map[string]bool{}
	for _, gone := range movedFrom {
		movedAway[gone] = true
	}

	for _, p := range pathx.Sort(added) {
		if was, moved := movedFrom[p]; moved {
			out.Items = append(out.Items, Item{
				Change:  model.ChangeMoved,
				Path:    p,
				Was:     was,
				OldSize: oldByPath[was].Size,
				NewSize: newByPath[p].Size,
			})
			continue
		}
		out.Items = append(out.Items, Item{
			Change: model.ChangeAdded, Path: p, NewSize: newByPath[p].Size,
		})
	}
	for _, p := range pathx.Sort(removed) {
		if movedAway[p] {
			continue
		}
		out.Items = append(out.Items, Item{
			Change: model.ChangeRemoved, Path: p, OldSize: oldByPath[p].Size,
		})
	}

	var both []string
	for p := range newByPath {
		if _, ok := oldByPath[p]; ok {
			both = append(both, p)
		}
	}
	for _, p := range pathx.Sort(both) {
		was, now := oldByPath[p], newByPath[p]
		switch {
		case was.Digest != now.Digest || was.Size != now.Size:
			out.Items = append(out.Items, Item{
				Change: model.ChangeContent, Path: p, OldSize: was.Size, NewSize: now.Size,
			})
		case !was.ModAt.Equal(now.ModAt):
			out.Items = append(out.Items, Item{
				Change: model.ChangeTouched, Path: p, OldSize: was.Size, NewSize: now.Size,
			})
		default:
			out.Same++
		}
	}

	sort.SliceStable(out.Items, func(i, j int) bool {
		ri, rj := rank(out.Items[i].Change), rank(out.Items[j].Change)
		if ri != rj {
			return ri < rj
		}
		return false
	})
	return out, nil
}

// byPath indexes a snapshot by path.
func byPath(t *tree.Tree) map[string]model.Entry {
	out := map[string]model.Entry{}
	for _, e := range t.Entries() {
		out[e.Path] = e
	}
	return out
}

// rank is the order a report lists the kinds of change in.
func rank(c model.Change) int {
	for at, one := range model.Changes() {
		if one == c {
			return at
		}
	}
	return len(model.Changes())
}

// Count is how many differences of one kind the report holds.
func (r Report) Count(c model.Change) int {
	n := 0
	for _, item := range r.Items {
		if item.Change == c {
			n++
		}
	}
	return n
}

// Total is how many differences the report holds.
func (r Report) Total() int {
	return len(r.Items)
}

// Quiet reports whether the two snapshots are the same.
func (r Report) Quiet() bool {
	return len(r.Items) == 0
}

// Paths lists the paths a kind of change touched, in listing order.
func (r Report) Paths(c model.Change) []string {
	out := make([]string, 0, len(r.Items))
	for _, item := range r.Items {
		if item.Change == c {
			out = append(out, item.Path)
		}
	}
	return out
}

// Grew is how many bytes the newer snapshot gained over the older one.
func (r Report) Grew() int64 {
	var n int64
	for _, item := range r.Items {
		n += item.Delta()
	}
	return n
}

// Lines tallies the report by kind, in the order a report lists them.
func (r Report) Lines() []string {
	out := make([]string, 0, len(model.Changes()))
	for _, c := range model.Changes() {
		if n := r.Count(c); n > 0 {
			out = append(out, string(c)+" "+itoa(n))
		}
	}
	return out
}

// itoa is a tiny helper so this package needs no formatting import.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
