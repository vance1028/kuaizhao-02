package scan_test

import (
	"os"
	"path/filepath"
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/match"
	"kuaizhao/internal/model"
	"kuaizhao/internal/scan"
)

// planted builds a small tree on disk and hands back its root.
func planted(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range map[string]string{
		".gitignore":               "build/\n",
		"README.md":                "a readme",
		"go.mod":                   "module x\n",
		"docs/guide.md":            "a guide",
		"docs/old-notes.md":        "some notes",
		".github/workflows/ci.yml": "on: push\n",
		"build/report.tmp":         "scratch",
		"web/assets/logo.png":      "not really a png",
	} {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("make a directory for %s: %v", name, err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return root
}

func TestWalkRecordsEveryPath(t *testing.T) {
	root := planted(t)
	set, err := match.NewSet(nil)
	if err != nil {
		t.Fatalf("read no rules: %v", err)
	}
	result, err := scan.Walk(root, scan.Options{
		Ignore:  set,
		TakenAt: model.At(2026, 8, 16, 15, 0),
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}
	if got := result.Tree.Files(); got != 8 {
		t.Errorf("the walk recorded %d file(s), want 8", got)
	}
	if got := result.Tree.Dirs(); got != 6 {
		t.Errorf("the walk recorded %d directory(s), want 6", got)
	}
	for _, want := range []string{
		".gitignore", ".github", ".github/workflows", ".github/workflows/ci.yml",
		"README.md", "docs/guide.md", "web/assets/logo.png",
	} {
		if !result.Tree.Has(want) {
			t.Errorf("the walk did not record %s", want)
		}
	}
	if len(result.Unreadable) != 0 {
		t.Errorf("the walk could not read %v", result.Unreadable)
	}
	if err := result.Tree.Fit(); err != nil {
		t.Errorf("the recorded snapshot does not check out: %v", err)
	}
}

func TestWalkNeverEntersAnIgnoredDirectory(t *testing.T) {
	root := planted(t)
	set, err := match.NewSet([]string{"build/", ".github/"})
	if err != nil {
		t.Fatalf("read the rules: %v", err)
	}
	result, err := scan.Walk(root, scan.Options{
		Ignore:  set,
		TakenAt: model.At(2026, 8, 16, 15, 0),
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}
	if result.SkippedDirs != 2 {
		t.Errorf("the walk skipped %d directory(s), want 2", result.SkippedDirs)
	}
	for _, gone := range []string{"build", "build/report.tmp", ".github", ".github/workflows/ci.yml"} {
		if result.Tree.Has(gone) {
			t.Errorf("the walk recorded %s even though a rule covers it", gone)
		}
	}
	if !result.Tree.Has(".gitignore") {
		t.Error("the walk skipped .gitignore, which no rule covers")
	}
}

func TestWalkFingerprints(t *testing.T) {
	root := planted(t)
	set, err := match.NewSet(nil)
	if err != nil {
		t.Fatalf("read no rules: %v", err)
	}
	result, err := scan.Walk(root, scan.Options{
		Ignore:      set,
		Fingerprint: true,
		TakenAt:     model.At(2026, 8, 16, 15, 0),
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}
	e, err := result.Tree.Find("README.md")
	if err != nil {
		t.Fatalf("find README.md: %v", err)
	}
	if e.Digest == "-" || len(e.Digest) != 12 {
		t.Errorf("README.md fingerprints to %q", e.Digest)
	}
	if e.Size != int64(len("a readme")) {
		t.Errorf("README.md is %d byte(s), want %d", e.Size, len("a readme"))
	}
}

func TestWalkStopsAtADepth(t *testing.T) {
	root := planted(t)
	set, err := match.NewSet(nil)
	if err != nil {
		t.Fatalf("read no rules: %v", err)
	}
	result, err := scan.Walk(root, scan.Options{
		Ignore:   set,
		MaxDepth: 1,
		TakenAt:  model.At(2026, 8, 16, 15, 0),
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}
	if result.Tree.Deepest() > 1 {
		t.Errorf("the walk went %d level(s) deep, want at most 1", result.Tree.Deepest())
	}
	if result.Deep == 0 {
		t.Error("the walk reported nothing below the depth limit")
	}
}

func TestWalkRefusals(t *testing.T) {
	set, err := match.NewSet(nil)
	if err != nil {
		t.Fatalf("read no rules: %v", err)
	}
	_, err = scan.Walk(filepath.Join(t.TempDir(), "nope"), scan.Options{Ignore: set})
	if err == nil {
		t.Fatal("walking a directory that is not there was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeNotFound {
		t.Errorf("the failure carries code %q, want NOT_FOUND", code)
	}

	file := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write a file: %v", err)
	}
	_, err = scan.Walk(file, scan.Options{Ignore: set})
	if err == nil {
		t.Fatal("walking a plain file was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeUsage {
		t.Errorf("the failure carries code %q, want USAGE", code)
	}
}

func TestRulesFromAText(t *testing.T) {
	set, err := scan.RulesFrom("# a comment\nbuild/\n\n*.tmp\n")
	if err != nil {
		t.Fatalf("read the rules: %v", err)
	}
	if got := set.Len(); got != 2 {
		t.Errorf("the set holds %d rule(s), want 2", got)
	}
	if !set.Ignores("build/report.tmp") {
		t.Error("build/report.tmp is not covered")
	}
}

func TestRulesFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "rules.txt")
	if err := os.WriteFile(name, []byte(".github/\n*.tmp\n"), 0o644); err != nil {
		t.Fatalf("write a rules file: %v", err)
	}
	set, err := scan.RulesFile(name)
	if err != nil {
		t.Fatalf("read the rules file: %v", err)
	}
	if got := set.Len(); got != 2 {
		t.Errorf("the set holds %d rule(s), want 2", got)
	}
	if !set.Ignores(".github/workflows/ci.yml") {
		t.Error(".github/workflows/ci.yml is not covered")
	}

	// A rules file that is not there means no rules at all, not a failure.
	empty, err := scan.RulesFile(filepath.Join(dir, "nope.txt"))
	if err != nil {
		t.Fatalf("read a rules file that is not there: %v", err)
	}
	if !empty.Empty() {
		t.Error("a rules file that is not there gave rules")
	}
}
