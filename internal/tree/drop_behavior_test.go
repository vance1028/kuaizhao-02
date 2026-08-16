package tree_test

import (
	"fmt"
	"testing"

	"kuaizhao/internal/model"
	"kuaizhao/internal/tree"
)

// built makes a small snapshot with the named files in it.
func built(t *testing.T, names ...string) *tree.Tree {
	t.Helper()
	out := tree.New("demo", model.At(2026, 8, 16, 15, 0))
	for at, name := range names {
		e := model.Entry{
			Path:   name,
			Kind:   model.KindFile,
			Size:   int64(100 * (at + 1)),
			ModAt:  model.At(2026, 8, 10+at%5, 9, 0),
			Digest: fmt.Sprintf("%012d", at+1),
		}
		if err := out.Put(e); err != nil {
			t.Fatalf("put %s: %v", name, err)
		}
	}
	return out
}

// TestDropReallyTakesTheEntryOut is the plain statement of what taking an entry
// out promises: the snapshot holds one fewer entry afterwards and the entry is
// gone.
func TestDropReallyTakesTheEntryOut(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md", "d.md", "e.md")

	if !snap.Drop("c.md") {
		t.Fatal("dropping c.md reported nothing was dropped")
	}
	if got := snap.Count(); got != 4 {
		t.Errorf("the snapshot holds %d entry(s), want 4: a removal has to shorten the slice, not just fill the hole",
			got)
	}
	if snap.Has("c.md") {
		t.Error("c.md is still in the snapshot")
	}
	want := []string{"a.md", "b.md", "d.md", "e.md"}
	got := snap.Paths()
	if len(got) != len(want) {
		t.Fatalf("the snapshot holds %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("place %d holds %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestDropLeavesNoEntryTwice(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md", "d.md", "e.md")
	snap.Drop("b.md")

	seen := map[string]int{}
	for _, p := range snap.Paths() {
		seen[p]++
	}
	for p, n := range seen {
		if n > 1 {
			t.Errorf("%s is in the snapshot %d times", p, n)
		}
	}
	if n := seen["e.md"]; n != 1 {
		t.Errorf("the last entry e.md is in the snapshot %d time(s), want 1", n)
	}
}

func TestDropFromEveryPlace(t *testing.T) {
	names := []string{"a.md", "b.md", "c.md", "d.md", "e.md"}
	for at, doomed := range names {
		snap := built(t, names...)
		if !snap.Drop(doomed) {
			t.Fatalf("dropping %s reported nothing was dropped", doomed)
		}
		if got := snap.Count(); got != 4 {
			t.Errorf("after dropping %s (place %d) the snapshot holds %d entry(s), want 4",
				doomed, at+1, got)
		}
		for _, p := range snap.Paths() {
			if p == doomed {
				t.Errorf("after dropping %s it is still there", doomed)
			}
		}
	}
}

func TestDropOneAfterAnother(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md", "d.md", "e.md", "f.md")
	for at, doomed := range []string{"a.md", "c.md", "e.md"} {
		if !snap.Drop(doomed) {
			t.Fatalf("dropping %s reported nothing was dropped", doomed)
		}
		want := 6 - (at + 1)
		if got := snap.Count(); got != want {
			t.Errorf("after %d removal(s) the snapshot holds %d entry(s), want %d",
				at+1, got, want)
		}
	}
	want := []string{"b.md", "d.md", "f.md"}
	got := snap.Paths()
	if len(got) != len(want) {
		t.Fatalf("the snapshot holds %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("place %d holds %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestDropAllReportsWhatWent(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md", "d.md", "e.md")
	went := snap.DropAll([]string{"a.md", "c.md", "zz.md"})
	if went != 2 {
		t.Errorf("DropAll reported %d removal(s), want 2", went)
	}
	if got := snap.Count(); got != 3 {
		t.Errorf("the snapshot holds %d entry(s), want 3", got)
	}
}

func TestDropKeepsTheSizesHonest(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md")
	before := snap.Bytes()
	if before != 100+200+300 {
		t.Fatalf("the snapshot holds %d byte(s), want 600", before)
	}
	snap.Drop("a.md")
	if got := snap.Bytes(); got != 500 {
		t.Errorf("after dropping a 100 byte file the snapshot holds %d byte(s), want 500", got)
	}
}

func TestDropEverything(t *testing.T) {
	names := []string{"a.md", "b.md", "c.md", "d.md"}
	snap := built(t, names...)
	if went := snap.DropAll(names); went != 4 {
		t.Errorf("DropAll reported %d removal(s), want 4", went)
	}
	if got := snap.Count(); got != 0 {
		t.Errorf("the snapshot holds %d entry(s), want 0", got)
	}
	if got := snap.Paths(); len(got) != 0 {
		t.Errorf("the snapshot still lists %v", got)
	}
}

func TestDropTheOnlyEntry(t *testing.T) {
	snap := built(t, "only.md")
	if !snap.Drop("only.md") {
		t.Fatal("dropping the only entry reported nothing was dropped")
	}
	if got := snap.Count(); got != 0 {
		t.Errorf("the snapshot holds %d entry(s), want 0", got)
	}
}

func TestDropTheLastEntry(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md")
	if !snap.Drop("c.md") {
		t.Fatal("dropping the last entry reported nothing was dropped")
	}
	if got := snap.Count(); got != 2 {
		t.Errorf("the snapshot holds %d entry(s), want 2", got)
	}
	if snap.Has("c.md") {
		t.Error("c.md is still in the snapshot")
	}
}

func TestDropOfALongSnapshot(t *testing.T) {
	// Forty entries, half of them taken out, so a removal that never shortens the
	// slice cannot hide.
	names := make([]string, 0, 40)
	for i := 0; i < 40; i++ {
		names = append(names, fmt.Sprintf("f%02d.md", i))
	}
	snap := built(t, names...)
	var doomed []string
	for i := 0; i < 40; i += 2 {
		doomed = append(doomed, names[i])
	}
	if went := snap.DropAll(doomed); went != 20 {
		t.Errorf("DropAll reported %d removal(s), want 20", went)
	}
	if got := snap.Count(); got != 20 {
		t.Errorf("the snapshot holds %d entry(s), want 20", got)
	}
	seen := map[string]int{}
	for _, p := range snap.Paths() {
		seen[p]++
	}
	if len(seen) != 20 {
		t.Errorf("the snapshot holds %d distinct path(s), want 20", len(seen))
	}
	for p, n := range seen {
		if n > 1 {
			t.Errorf("%s is in the snapshot %d times", p, n)
		}
	}
}

func TestDropUnderADirectory(t *testing.T) {
	snap := tree.New("demo", model.At(2026, 8, 16, 15, 0))
	for _, e := range []model.Entry{
		{Path: "docs", Kind: model.KindDir, ModAt: model.At(2026, 8, 16, 9, 0)},
		{Path: "docs/a.md", Kind: model.KindFile, Size: 10, ModAt: model.At(2026, 8, 16, 9, 0), Digest: "000000000001"},
		{Path: "docs/b.md", Kind: model.KindFile, Size: 20, ModAt: model.At(2026, 8, 16, 9, 1), Digest: "000000000002"},
		{Path: "web", Kind: model.KindDir, ModAt: model.At(2026, 8, 16, 9, 2)},
		{Path: "web/c.png", Kind: model.KindFile, Size: 30, ModAt: model.At(2026, 8, 16, 9, 3), Digest: "000000000003"},
	} {
		if err := snap.Put(e); err != nil {
			t.Fatalf("put %s: %v", e.Path, err)
		}
	}
	if went := snap.DropUnder("docs"); went != 3 {
		t.Errorf("DropUnder reported %d removal(s), want 3", went)
	}
	if got := snap.Count(); got != 2 {
		t.Errorf("the snapshot holds %d entry(s), want 2", got)
	}
	want := []string{"web", "web/c.png"}
	got := snap.Paths()
	if len(got) != len(want) {
		t.Fatalf("the snapshot holds %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("place %d holds %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestDropDoesNotTouchAClone(t *testing.T) {
	snap := built(t, "a.md", "b.md", "c.md")
	twin := snap.Clone()
	snap.Drop("b.md")
	if got := twin.Count(); got != 3 {
		t.Errorf("the clone holds %d entry(s), want 3", got)
	}
	if !twin.Has("b.md") {
		t.Error("the clone lost b.md")
	}
}

func TestDropWhatIsNotThere(t *testing.T) {
	snap := built(t, "a.md", "b.md")
	if snap.Drop("zz.md") {
		t.Error("dropping a path that is not there reported a removal")
	}
	if got := snap.Count(); got != 2 {
		t.Errorf("the snapshot holds %d entry(s), want 2", got)
	}
}
