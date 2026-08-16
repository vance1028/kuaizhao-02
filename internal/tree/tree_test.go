package tree_test

import (
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/model"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/tree"
)

func demo(t *testing.T) *tree.Tree {
	t.Helper()
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the demonstration snapshot: %v", err)
	}
	return snap
}

func TestPutKeepsListingOrder(t *testing.T) {
	snap := demo(t)
	want := []string{
		".github", ".gitignore", "Makefile", "README.md", "build", "cmd", "docs",
		"go.mod", "internal", "web",
	}
	got := snap.Paths()
	if len(got) < len(want) {
		t.Fatalf("the snapshot holds %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("place %d holds %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestPutReplacesAnEntryAtTheSamePath(t *testing.T) {
	snap := demo(t)
	before := snap.Count()
	e, err := snap.Find("README.md")
	if err != nil {
		t.Fatalf("find README.md: %v", err)
	}
	e.Size = 9999
	if err := snap.Put(e); err != nil {
		t.Fatalf("put README.md again: %v", err)
	}
	if got := snap.Count(); got != before {
		t.Errorf("the snapshot holds %d entry(s), want %d", got, before)
	}
	again, err := snap.Find("README.md")
	if err != nil {
		t.Fatalf("find README.md: %v", err)
	}
	if again.Size != 9999 {
		t.Errorf("README.md is %d byte(s), want 9999", again.Size)
	}
}

func TestPutRejectsAnEntryThatDoesNotCheckOut(t *testing.T) {
	snap := tree.New("demo", model.At(2026, 8, 16, 15, 0))
	err := snap.Put(model.Entry{Path: "a", Kind: model.KindFile, ModAt: snap.TakenAt})
	if err == nil {
		t.Fatal("a file with no fingerprint was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeUsage {
		t.Errorf("the failure carries code %q, want USAGE", code)
	}
}

func TestFindAndHas(t *testing.T) {
	snap := demo(t)
	if _, err := snap.Find(".github/workflows/ci.yml"); err != nil {
		t.Errorf("find .github/workflows/ci.yml: %v", err)
	}
	if _, err := snap.Find("./README.md"); err != nil {
		t.Errorf("find ./README.md: %v", err)
	}
	_, err := snap.Find("nope.md")
	if err == nil {
		t.Fatal("finding a path that is not there was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeNotFound {
		t.Errorf("the failure carries code %q, want NOT_FOUND", code)
	}
	if snap.Has("nope.md") {
		t.Error("a path that is not there is reported present")
	}
}

func TestTotals(t *testing.T) {
	snap := demo(t)
	if got := snap.Count(); got != 28 {
		t.Errorf("the snapshot holds %d entry(s), want 28", got)
	}
	if got := snap.Files(); got != 17 {
		t.Errorf("the snapshot holds %d file(s), want 17", got)
	}
	if got := snap.Dirs(); got != 11 {
		t.Errorf("the snapshot holds %d directory(s), want 11", got)
	}
	if got := snap.Bytes(); got != 6448040 {
		t.Errorf("the snapshot holds %d byte(s), want 6448040", got)
	}
	if got := model.Stamp(snap.Newest()); got != "2026-08-16 14:20" {
		t.Errorf("the newest entry is %s", got)
	}
	if got := model.Stamp(snap.Oldest()); got != "2026-07-02 10:00" {
		t.Errorf("the oldest entry is %s", got)
	}
	if got := snap.Deepest(); got != 3 {
		t.Errorf("the snapshot is %d level(s) deep, want 3", got)
	}
}

func TestEntriesAreCopied(t *testing.T) {
	snap := demo(t)
	rows := snap.Entries()
	rows[0].Path = "nonsense"
	if snap.Paths()[0] == "nonsense" {
		t.Error("changing the entries handed back changed the snapshot")
	}
}

func TestSelect(t *testing.T) {
	snap := demo(t)
	files := snap.Select(func(e model.Entry) bool { return e.IsFile() })
	if len(files) != 17 {
		t.Errorf("%d file(s) were selected, want 17", len(files))
	}
	all := snap.Select(nil)
	if len(all) != 28 {
		t.Errorf("%d entry(s) were selected, want 28", len(all))
	}
}

func TestDuplicatedAndDigests(t *testing.T) {
	snap := demo(t)
	dupes := snap.Duplicated()
	if len(dupes) != 2 {
		t.Fatalf("%d fingerprint(s) are shared, want 2", len(dupes))
	}
	prints := snap.Digests()
	if len(prints) != 15 {
		t.Errorf("the snapshot holds %d distinct fingerprint(s), want 15", len(prints))
	}
	if got := prints["864c0dc1c8f3"]; got != "internal/store/store.go" {
		t.Errorf("the first file carrying 864c0dc1c8f3 is %q", got)
	}
}

func TestFitCatchesAMissingParent(t *testing.T) {
	snap := tree.New("demo", model.At(2026, 8, 16, 15, 0))
	if err := snap.Put(model.Entry{
		Path: "docs/a.md", Kind: model.KindFile, Size: 1,
		ModAt: snap.TakenAt, Digest: "000000000001",
	}); err != nil {
		t.Fatalf("put docs/a.md: %v", err)
	}
	err := snap.Fit()
	if err == nil {
		t.Fatal("a snapshot whose parent directory is missing checked out")
	}
	if code := errs.CodeOf(err); code != errs.CodeBadManifest {
		t.Errorf("the failure carries code %q, want BAD_MANIFEST", code)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	snap := demo(t)
	twin := snap.Clone()
	if twin.Count() != snap.Count() {
		t.Errorf("the clone holds %d entry(s), want %d", twin.Count(), snap.Count())
	}
	if err := twin.Put(model.Entry{
		Path: "extra.md", Kind: model.KindFile, Size: 1,
		ModAt: snap.TakenAt, Digest: "000000000009",
	}); err != nil {
		t.Fatalf("put extra.md into the clone: %v", err)
	}
	if snap.Has("extra.md") {
		t.Error("adding to the clone changed the original")
	}
}

func TestEmptySnapshot(t *testing.T) {
	snap := tree.New("demo", model.At(2026, 8, 16, 15, 0))
	if snap.Count() != 0 || snap.Files() != 0 || snap.Dirs() != 0 || snap.Bytes() != 0 {
		t.Error("an empty snapshot is not empty")
	}
	if !snap.Newest().IsZero() || !snap.Oldest().IsZero() {
		t.Error("an empty snapshot has a newest or oldest entry")
	}
	if snap.Deepest() != 0 {
		t.Errorf("an empty snapshot is %d level(s) deep", snap.Deepest())
	}
	if err := snap.Fit(); err != nil {
		t.Errorf("an empty snapshot does not check out: %v", err)
	}
}
