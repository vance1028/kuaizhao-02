package group_test

import (
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/group"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/tree"
)

func loaded(t *testing.T) *tree.Tree {
	t.Helper()
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the demonstration snapshot: %v", err)
	}
	return snap
}

func TestGatherByExtension(t *testing.T) {
	result, err := group.Of(loaded(t), group.ByExt)
	if err != nil {
		t.Fatalf("gather by extension: %v", err)
	}
	want := []struct {
		key   string
		count int
		files int
		bytes int64
	}{
		{"(none)", 14, 3, 6292056},
		{".go", 5, 5, 32400},
		{".md", 4, 4, 30700},
		{".png", 2, 2, 90000},
		{".yml", 1, 1, 1800},
		{".tmp", 1, 1, 1024},
		{".mod", 1, 1, 60},
	}
	if len(result.Buckets) != len(want) {
		t.Fatalf("gathering by extension gave %v", result.Keys())
	}
	for i, w := range want {
		got := result.Buckets[i]
		if got.Key != w.key || got.Count != w.count || got.Files != w.files || got.Bytes != w.bytes {
			t.Errorf("bucket %d is %s with %d entry(s) / %d file(s) / %d byte(s), want %s %d %d %d",
				i+1, got.Key, got.Count, got.Files, got.Bytes, w.key, w.count, w.files, w.bytes)
		}
	}
	if result.Count != 28 {
		t.Errorf("the gathering covered %d entry(s), want 28", result.Count)
	}
	if result.Bytes != 6448040 {
		t.Errorf("the gathering covered %d byte(s), want 6448040", result.Bytes)
	}
}

func TestGatherByTopDirectory(t *testing.T) {
	result, err := group.Of(loaded(t), group.ByTop)
	if err != nil {
		t.Fatalf("gather by top directory: %v", err)
	}
	want := []string{"(root)", "internal", "web", "docs", "build", "cmd", ".github"}
	got := result.Keys()
	if len(got) != len(want) {
		t.Fatalf("gathering by top directory gave %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("bucket %d is %q, want %q", i+1, got[i], want[i])
		}
	}
	dotted, err := result.Find(".github")
	if err != nil {
		t.Fatalf("find the .github bucket: %v", err)
	}
	if dotted.Count != 2 || dotted.Files != 1 {
		t.Errorf(".github holds %d entry(s) and %d file(s), want 2 and 1",
			dotted.Count, dotted.Files)
	}
	if _, err := result.Find("github"); err == nil {
		t.Error("a bucket called github was found; the directory is called .github")
	}
}

func TestGatherByDepthAndKind(t *testing.T) {
	byDepth, err := group.Of(loaded(t), group.ByDepth)
	if err != nil {
		t.Fatalf("gather by depth: %v", err)
	}
	want := []struct {
		key   string
		count int
	}{{"2", 11}, {"1", 10}, {"3", 7}}
	if len(byDepth.Buckets) != len(want) {
		t.Fatalf("gathering by depth gave %v", byDepth.Keys())
	}
	for i, w := range want {
		if byDepth.Buckets[i].Key != w.key || byDepth.Buckets[i].Count != w.count {
			t.Errorf("depth bucket %d is %s with %d, want %s with %d",
				i+1, byDepth.Buckets[i].Key, byDepth.Buckets[i].Count, w.key, w.count)
		}
	}

	byKind, err := group.Of(loaded(t), group.ByKind)
	if err != nil {
		t.Fatalf("gather by kind: %v", err)
	}
	if len(byKind.Buckets) != 2 {
		t.Fatalf("gathering by kind gave %v", byKind.Keys())
	}
	if byKind.Buckets[0].Key != "file" || byKind.Buckets[0].Count != 17 {
		t.Errorf("the first kind bucket is %s with %d, want file with 17",
			byKind.Buckets[0].Key, byKind.Buckets[0].Count)
	}
	if byKind.Buckets[1].Key != "dir" || byKind.Buckets[1].Count != 11 {
		t.Errorf("the second kind bucket is %s with %d, want dir with 11",
			byKind.Buckets[1].Key, byKind.Buckets[1].Count)
	}
}

func TestFullestBucket(t *testing.T) {
	result, err := group.Of(loaded(t), group.ByExt)
	if err != nil {
		t.Fatalf("gather by extension: %v", err)
	}
	fullest, err := result.Fullest()
	if err != nil {
		t.Fatalf("find the fullest bucket: %v", err)
	}
	if fullest.Key != "(none)" || fullest.Count != 14 {
		t.Errorf("the fullest bucket is %s with %d, want (none) with 14", fullest.Key, fullest.Count)
	}
}

func TestHiddenEntries(t *testing.T) {
	got := group.Hidden(loaded(t))
	want := []string{".github", ".gitignore", ".github/workflows", ".github/workflows/ci.yml"}
	if len(got) != len(want) {
		t.Fatalf("%d entry(s) have a dot on their path, want 4", len(got))
	}
	for i := range want {
		if got[i].Path != want[i] {
			t.Errorf("place %d is %q, want %q", i+1, got[i].Path, want[i])
		}
	}
}

func TestUnderADirectory(t *testing.T) {
	// A directory counts as being under itself, so the directory entry is in the
	// list too.
	got := group.Under(loaded(t), "internal")
	if len(got) != 7 {
		t.Errorf("%d entry(s) sit under internal, want 7", len(got))
	}
	if got := group.Under(loaded(t), ".github"); len(got) != 3 {
		t.Errorf("%d entry(s) sit under .github, want 3", len(got))
	}
	if got := group.Under(loaded(t), "github"); len(got) != 0 {
		t.Errorf("%d entry(s) sit under github, want none", len(got))
	}
}

func TestGatherRefusals(t *testing.T) {
	if _, err := group.Of(nil, group.ByExt); err == nil {
		t.Error("gathering nothing was accepted")
	}
	_, err := group.Of(loaded(t), group.By("nonsense"))
	if err == nil {
		t.Fatal("gathering by nonsense was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeUsage {
		t.Errorf("the failure carries code %q, want USAGE", code)
	}
	result, err := group.Of(loaded(t), group.ByExt)
	if err != nil {
		t.Fatalf("gather by extension: %v", err)
	}
	if _, err := result.Find("nope"); err == nil {
		t.Error("finding a bucket that is not there was accepted")
	} else if code := errs.CodeOf(err); code != errs.CodeNotFound {
		t.Errorf("the failure carries code %q, want NOT_FOUND", code)
	}
}

func TestWaysAreCopied(t *testing.T) {
	ways := group.Ways()
	if len(ways) != 4 {
		t.Fatalf("there are %d way(s) to gather, want 4", len(ways))
	}
	ways[0] = group.By("nonsense")
	if group.Ways()[0] != group.ByExt {
		t.Error("changing the list handed back changed the list itself")
	}
	for _, by := range group.Ways() {
		if !group.KnownBy(by) {
			t.Errorf("%q is listed but not recognised", by)
		}
	}
	if group.KnownBy(group.By("nonsense")) {
		t.Error("nonsense is recognised as a way to gather")
	}
}
