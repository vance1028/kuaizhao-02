// Package tree holds one snapshot: a root, when it was taken, and the entries in it.
//
// The entries live in one slice, kept in the order every listing prints them.
// Taking an entry out means shifting the tail one place towards the front and then
// shortening the slice by one: the shift alone only overwrites the hole, it leaves
// the last entry sitting in the slice twice and leaves the count exactly where it
// was. The shortening is what makes the removal real.
package tree

import (
	"sort"
	"time"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
)

// Tree is one snapshot of a directory.
type Tree struct {
	// Root is the name the snapshot was taken under.
	Root string
	// TakenAt is when the snapshot was taken.
	TakenAt time.Time

	entries []model.Entry
}

// New builds an empty snapshot.
func New(root string, takenAt time.Time) *Tree {
	return &Tree{Root: pathx.Norm(root), TakenAt: takenAt}
}

// Put records an entry, replacing any entry already at that path.
func (t *Tree) Put(e model.Entry) error {
	e.Path = pathx.Norm(e.Path)
	if err := e.Fit(); err != nil {
		return errs.Wrap(errs.CodeUsage, err, "record an entry")
	}
	if at := t.indexOf(e.Path); at >= 0 {
		t.entries[at] = e
		return nil
	}
	t.entries = append(t.entries, e)
	t.sort()
	return nil
}

// Drop takes one entry out.
//
// The tail is shifted one place towards the front and the slice is then shortened
// by one, so the entry really is gone and the count really does fall.
func (t *Tree) Drop(path string) bool {
	at := t.indexOf(pathx.Norm(path))
	if at < 0 {
		return false
	}
	copy(t.entries[at:], t.entries[at+1:])
	t.entries = t.entries[:len(t.entries)-1]
	return true
}

// DropAll takes several entries out and reports how many really went.
func (t *Tree) DropAll(paths []string) int {
	n := 0
	for _, p := range paths {
		if t.Drop(p) {
			n++
		}
	}
	return n
}

// DropUnder takes out a directory and everything inside it.
func (t *Tree) DropUnder(dir string) int {
	var doomed []string
	for _, e := range t.entries {
		if pathx.Under(e.Path, dir) {
			doomed = append(doomed, e.Path)
		}
	}
	return t.DropAll(doomed)
}

// indexOf finds an entry's place, or -1.
func (t *Tree) indexOf(path string) int {
	for i := range t.entries {
		if t.entries[i].Path == path {
			return i
		}
	}
	return -1
}

// sort puts the entries in the order every listing prints them.
func (t *Tree) sort() {
	sort.Slice(t.entries, func(i, j int) bool {
		di, dj := pathx.Depth(t.entries[i].Path), pathx.Depth(t.entries[j].Path)
		if di != dj {
			return di < dj
		}
		return t.entries[i].Path < t.entries[j].Path
	})
}

// Count is how many entries the snapshot holds.
func (t *Tree) Count() int {
	return len(t.entries)
}

// Entries hands back a copy of the entries.
func (t *Tree) Entries() []model.Entry {
	out := make([]model.Entry, len(t.entries))
	copy(out, t.entries)
	return out
}

// Paths lists the paths in the snapshot.
func (t *Tree) Paths() []string {
	out := make([]string, 0, len(t.entries))
	for _, e := range t.entries {
		out = append(out, e.Path)
	}
	return out
}

// Find looks one entry up.
func (t *Tree) Find(path string) (model.Entry, error) {
	at := t.indexOf(pathx.Norm(path))
	if at < 0 {
		return model.Entry{}, errs.New(errs.CodeNotFound, "%s is not in the snapshot", path)
	}
	return t.entries[at], nil
}

// Has reports whether a path is in the snapshot.
func (t *Tree) Has(path string) bool {
	return t.indexOf(pathx.Norm(path)) >= 0
}

// Files is how many of the entries are plain files.
func (t *Tree) Files() int {
	n := 0
	for _, e := range t.entries {
		if e.IsFile() {
			n++
		}
	}
	return n
}

// Dirs is how many of the entries are directories.
func (t *Tree) Dirs() int {
	return t.Count() - t.Files()
}

// Bytes is the files' sizes added up.
func (t *Tree) Bytes() int64 {
	var n int64
	for _, e := range t.entries {
		n += e.Size
	}
	return n
}

// Newest is the latest modification time in the snapshot.
func (t *Tree) Newest() time.Time {
	var out time.Time
	for _, e := range t.entries {
		if e.ModAt.After(out) {
			out = e.ModAt
		}
	}
	return out
}

// Oldest is the earliest modification time in the snapshot.
func (t *Tree) Oldest() time.Time {
	var out time.Time
	for _, e := range t.entries {
		if out.IsZero() || e.ModAt.Before(out) {
			out = e.ModAt
		}
	}
	return out
}

// Deepest is the greatest depth in the snapshot.
func (t *Tree) Deepest() int {
	deepest := 0
	for _, e := range t.entries {
		if d := pathx.Depth(e.Path); d > deepest {
			deepest = d
		}
	}
	return deepest
}

// Select hands back the entries a test accepts, in listing order.
func (t *Tree) Select(keep func(model.Entry) bool) []model.Entry {
	out := make([]model.Entry, 0, len(t.entries))
	for _, e := range t.entries {
		if keep == nil || keep(e) {
			out = append(out, e)
		}
	}
	return out
}

// Clone hands back a snapshot with the same entries in it.
func (t *Tree) Clone() *Tree {
	out := New(t.Root, t.TakenAt)
	out.entries = make([]model.Entry, len(t.entries))
	copy(out.entries, t.entries)
	return out
}

// Duplicated returns the digests that more than one file carries, and the paths
// that carry them.
func (t *Tree) Duplicated() map[string][]string {
	byDigest := map[string][]string{}
	for _, e := range t.entries {
		if !e.IsFile() {
			continue
		}
		byDigest[e.Digest] = append(byDigest[e.Digest], e.Path)
	}
	for digest, paths := range byDigest {
		if len(paths) < 2 {
			delete(byDigest, digest)
		}
	}
	return byDigest
}

// Digests hands back one path per digest, the first in listing order.
func (t *Tree) Digests() map[string]string {
	out := map[string]string{}
	for _, e := range t.entries {
		if !e.IsFile() {
			continue
		}
		if _, seen := out[e.Digest]; !seen {
			out[e.Digest] = e.Path
		}
	}
	return out
}

// Fit checks the snapshot over: every entry fit to record, no path twice, and
// every entry's parent directory present.
func (t *Tree) Fit() error {
	seen := map[string]bool{}
	var found []error
	for _, e := range t.entries {
		if err := e.Fit(); err != nil {
			found = append(found, err)
			continue
		}
		if seen[e.Path] {
			found = append(found,
				errs.New(errs.CodeBadManifest, "%s is in the snapshot twice", e.Path))
			continue
		}
		seen[e.Path] = true
	}
	for _, e := range t.entries {
		parent := pathx.Parent(e.Path)
		if parent == "." {
			continue
		}
		if !seen[parent] {
			found = append(found,
				errs.New(errs.CodeBadManifest, "%s sits under %s, which is not in the snapshot",
					e.Path, parent))
		}
	}
	return errs.Gather("check the snapshot over", found)
}
