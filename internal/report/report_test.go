package report_test

import (
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/manifest"
	"kuaizhao/internal/match"
	"kuaizhao/internal/model"
	"kuaizhao/internal/report"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/tree"
)

func fresh(t *testing.T) *tree.Tree {
	t.Helper()
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the fresh snapshot: %v", err)
	}
	return snap
}

func last(t *testing.T) *tree.Tree {
	t.Helper()
	snap, err := seed.Last()
	if err != nil {
		t.Fatalf("build the older snapshot: %v", err)
	}
	return snap
}

func TestOverviewOfTheFreshSnapshot(t *testing.T) {
	o, err := report.Of(fresh(t))
	if err != nil {
		t.Fatalf("work out the overview: %v", err)
	}
	if o.Count != 28 || o.Files != 17 || o.Dirs != 11 {
		t.Errorf("the overview says %d entry(s), %d file(s), %d directory(s), want 28 / 17 / 11",
			o.Count, o.Files, o.Dirs)
	}
	if o.Bytes != 6448040 {
		t.Errorf("the overview says %d byte(s), want 6448040", o.Bytes)
	}
	if o.Deepest != 3 || o.Exts != 7 || o.Tops != 7 {
		t.Errorf("the overview says %d level(s), %d extension(s), %d top(s), want 3 / 7 / 7",
			o.Deepest, o.Exts, o.Tops)
	}
	if o.Hidden != 4 {
		t.Errorf("the overview says %d entry(s) have a dot on their path, want 4", o.Hidden)
	}
	if o.Duplicated != 2 || o.Copies != 4 {
		t.Errorf("the overview says %d shared fingerprint(s) over %d file(s), want 2 over 4",
			o.Duplicated, o.Copies)
	}
	if got := model.Stamp(o.Newest); got != "2026-08-16 14:20" {
		t.Errorf("the newest entry is %s", got)
	}
	if got := model.Stamp(o.Oldest); got != "2026-07-02 10:00" {
		t.Errorf("the oldest entry is %s", got)
	}
	if o.Sum != "765fc71770ad" {
		t.Errorf("the whole snapshot fingerprints to %q, want 765fc71770ad", o.Sum)
	}
}

func TestOverviewOfTheOlderSnapshot(t *testing.T) {
	o, err := report.Of(last(t))
	if err != nil {
		t.Fatalf("work out the overview: %v", err)
	}
	if o.Count != 22 || o.Files != 13 || o.Dirs != 9 {
		t.Errorf("the overview says %d / %d / %d, want 22 / 13 / 9", o.Count, o.Files, o.Dirs)
	}
	if o.Hidden != 1 {
		t.Errorf("the overview says %d entry(s) have a dot on their path, want 1", o.Hidden)
	}
	if o.Sum != "db5193a1e84d" {
		t.Errorf("the whole snapshot fingerprints to %q, want db5193a1e84d", o.Sum)
	}
	if o.Sum == report.Sum(fresh(t)) {
		t.Error("the two snapshots share a fingerprint")
	}
}

func TestBiggestFiles(t *testing.T) {
	rows, err := report.Big(fresh(t), 5)
	if err != nil {
		t.Fatalf("list the biggest files: %v", err)
	}
	want := []string{
		"build/kuaizhao", "web/assets/icon.png", "web/assets/logo.png",
		"docs/guide.md", "cmd/kuaizhao/main.go",
	}
	if len(rows) != len(want) {
		t.Fatalf("%d file(s) came back, want 5", len(rows))
	}
	for i := range want {
		if rows[i].Path != want[i] {
			t.Errorf("place %d is %q, want %q", i+1, rows[i].Path, want[i])
		}
	}
	if _, err := report.Big(fresh(t), 0); err == nil {
		t.Error("a listing of nothing was accepted")
	} else if code := errs.CodeOf(err); code != errs.CodeUsage {
		t.Errorf("the failure carries code %q, want USAGE", code)
	}
	all, err := report.Big(fresh(t), 99)
	if err != nil {
		t.Fatalf("list every file: %v", err)
	}
	if len(all) != 17 {
		t.Errorf("%d file(s) came back, want 17", len(all))
	}
}

func TestOldestFiles(t *testing.T) {
	rows, err := report.Old(fresh(t), 5)
	if err != nil {
		t.Fatalf("list the oldest files: %v", err)
	}
	want := []string{
		"docs/old-notes.md", "go.mod", "Makefile",
		"web/assets/logo.png", "web/assets/icon.png",
	}
	if len(rows) != len(want) {
		t.Fatalf("%d file(s) came back, want 5", len(rows))
	}
	for i := range want {
		if rows[i].Path != want[i] {
			t.Errorf("place %d is %q, want %q", i+1, rows[i].Path, want[i])
		}
	}
}

func TestDuplicateFiles(t *testing.T) {
	rows, err := report.Dupes(fresh(t))
	if err != nil {
		t.Fatalf("list the duplicates: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("%d set(s) of duplicates came back, want 2", len(rows))
	}
	if rows[0].Digest != "864c0dc1c8f3" {
		t.Errorf("the first set is %q, want 864c0dc1c8f3", rows[0].Digest)
	}
	if len(rows[0].Paths) != 2 || rows[0].Paths[0] != "internal/store/store.go" {
		t.Errorf("the first set holds %v", rows[0].Paths)
	}
	if rows[1].Digest != "c04b2af3f2fb" {
		t.Errorf("the second set is %q, want c04b2af3f2fb", rows[1].Digest)
	}
	if rows[1].Size != 45000 {
		t.Errorf("the second set's files are %d byte(s), want 45000", rows[1].Size)
	}
}

func TestVerifyTheOlderManifestAgainstTheFreshTree(t *testing.T) {
	check, err := report.Verify(manifest.Of(last(t)), fresh(t))
	if err != nil {
		t.Fatalf("check the tree over: %v", err)
	}
	if check.Looked != 22 {
		t.Errorf("the check looked at %d path(s), want 22", check.Looked)
	}
	if check.Clean != 14 {
		t.Errorf("%d path(s) agreed, want 14", check.Clean)
	}
	if len(check.Findings) != 17 {
		t.Errorf("the check noticed %d thing(s), want 17", len(check.Findings))
	}
	if check.Ok() {
		t.Error("a tree that does not agree with its manifest was reported clean")
	}
	if got := check.Tally.Kinds(); got != 1 {
		t.Errorf("the findings fall into %d kind(s), want 1", got)
	}
	if got := check.Tally.Count(errs.CodeMismatch); got != 17 {
		t.Errorf("%d finding(s) are MISMATCH, want 17", got)
	}
	for _, f := range check.Findings {
		if code := errs.CodeOf(f.Err); code != errs.CodeMismatch {
			t.Errorf("a finding about %s carries code %q, want MISMATCH", f.Path, code)
		}
	}
}

func TestVerifyATreeAgainstItsOwnManifest(t *testing.T) {
	snap := fresh(t)
	check, err := report.Verify(manifest.Of(snap), snap)
	if err != nil {
		t.Fatalf("check the tree over: %v", err)
	}
	if !check.Ok() {
		t.Errorf("a tree checked against its own manifest gave %d finding(s)", len(check.Findings))
	}
	if check.Clean != 28 {
		t.Errorf("%d path(s) agreed, want 28", check.Clean)
	}
}

func TestVerifyRefusals(t *testing.T) {
	if _, err := report.Verify(manifest.Empty(), nil); err == nil {
		t.Error("checking nothing was accepted")
	}
}

func TestBoardOfEveryWay(t *testing.T) {
	board, err := report.Buckets(fresh(t))
	if err != nil {
		t.Fatalf("build the board: %v", err)
	}
	if len(board.Rows) != 4 {
		t.Fatalf("the board holds %d row(s), want 4", len(board.Rows))
	}
	want := []struct {
		by      string
		buckets int
		fullest string
		most    int
	}{
		{"ext", 7, "(none)", 14},
		{"depth", 3, "2", 11},
		{"top", 7, "(root)", 10},
		{"kind", 2, "file", 17},
	}
	for i, w := range want {
		row := board.Rows[i]
		if string(row.By) != w.by || row.Buckets != w.buckets ||
			row.Fullest != w.fullest || row.Most != w.most {
			t.Errorf("row %d is %s with %d bucket(s), fullest %s holding %d; want %s %d %s %d",
				i+1, row.By, row.Buckets, row.Fullest, row.Most,
				w.by, w.buckets, w.fullest, w.most)
		}
	}
}

func TestCoverWithTheDemonstrationRules(t *testing.T) {
	set, err := match.NewSet(seed.Rules())
	if err != nil {
		t.Fatalf("read the demonstration rules: %v", err)
	}
	covered, err := report.Cover(fresh(t), set)
	if err != nil {
		t.Fatalf("ask the rules about the snapshot: %v", err)
	}
	if covered.Rules != 6 {
		t.Errorf("the set holds %d rule(s), want 6", covered.Rules)
	}
	if covered.Looked != 28 {
		t.Errorf("the rules were asked about %d path(s), want 28", covered.Looked)
	}
	if len(covered.Ignored) != 6 {
		t.Errorf("the rules cover %v, want six paths", covered.Ignored)
	}
	if covered.Kept != 22 {
		t.Errorf("%d path(s) were left alone, want 22", covered.Kept)
	}
	want := []string{
		".github", ".gitignore", ".github/workflows", "build/report.tmp",
		"docs/old-notes.md", ".github/workflows/ci.yml",
	}
	for i := range want {
		if covered.Ignored[i] != want[i] {
			t.Errorf("covered path %d is %q, want %q", i+1, covered.Ignored[i], want[i])
		}
	}
	if len(covered.Busiest) == 0 || covered.Busiest[0] != ".github/" {
		t.Errorf("the busiest rules are %v, want .github/ first", covered.Busiest)
	}
	if got := covered.Counts[".github/"]; got != 3 {
		t.Errorf(".github/ had the last word on %d path(s), want 3", got)
	}
}

func TestCompareThroughTheReport(t *testing.T) {
	r, err := report.Compare(last(t), fresh(t))
	if err != nil {
		t.Fatalf("compare the snapshots: %v", err)
	}
	if r.Total() != 28 {
		t.Errorf("the comparison holds %d difference(s), want 28", r.Total())
	}
}
