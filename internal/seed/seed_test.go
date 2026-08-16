package seed_test

import (
	"testing"

	"kuaizhao/internal/model"
	"kuaizhao/internal/seed"
)

func TestFreshSnapshot(t *testing.T) {
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the fresh snapshot: %v", err)
	}
	if got := snap.Count(); got != 28 {
		t.Errorf("the fresh snapshot holds %d entry(s), want 28", got)
	}
	if got := snap.Files(); got != 17 {
		t.Errorf("the fresh snapshot holds %d file(s), want 17", got)
	}
	if got := snap.Dirs(); got != 11 {
		t.Errorf("the fresh snapshot holds %d directory(s), want 11", got)
	}
	if got := snap.Bytes(); got != 6448040 {
		t.Errorf("the fresh snapshot holds %d byte(s), want 6448040", got)
	}
	if got := snap.Deepest(); got != 3 {
		t.Errorf("the fresh snapshot is %d level(s) deep, want 3", got)
	}
	if got := snap.Root; got != seed.Root {
		t.Errorf("the fresh snapshot was taken under %q, want %q", got, seed.Root)
	}
	if !snap.TakenAt.Equal(seed.Now()) {
		t.Errorf("the fresh snapshot was taken at %s, want %s",
			model.Stamp(snap.TakenAt), model.Stamp(seed.Now()))
	}
	if err := snap.Fit(); err != nil {
		t.Errorf("the fresh snapshot does not check out: %v", err)
	}
}

func TestFreshSnapshotKeepsItsDottedNames(t *testing.T) {
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the fresh snapshot: %v", err)
	}
	for _, want := range []string{
		".gitignore", ".github", ".github/workflows", ".github/workflows/ci.yml",
	} {
		if !snap.Has(want) {
			t.Errorf("the fresh snapshot does not hold %s", want)
		}
	}
	for _, wrong := range []string{"gitignore", "github", "github/workflows"} {
		if snap.Has(wrong) {
			t.Errorf("the fresh snapshot holds %s, which is not a name in it", wrong)
		}
	}
}

func TestLastSnapshot(t *testing.T) {
	snap, err := seed.Last()
	if err != nil {
		t.Fatalf("build the older snapshot: %v", err)
	}
	if got := snap.Count(); got != 22 {
		t.Errorf("the older snapshot holds %d entry(s), want 22", got)
	}
	if got := snap.Files(); got != 13 {
		t.Errorf("the older snapshot holds %d file(s), want 13", got)
	}
	if got := snap.Bytes(); got != 104060 {
		t.Errorf("the older snapshot holds %d byte(s), want 104060", got)
	}
	if err := snap.Fit(); err != nil {
		t.Errorf("the older snapshot does not check out: %v", err)
	}
	if !snap.Has("tools/gen.go") {
		t.Error("the older snapshot does not hold tools/gen.go")
	}
	if !snap.Has("docs/legacy.md") {
		t.Error("the older snapshot does not hold docs/legacy.md")
	}
	if snap.Has("Makefile") {
		t.Error("the older snapshot holds Makefile, which was added later")
	}
}

func TestTheTwoSnapshotsDiffer(t *testing.T) {
	fresh, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the fresh snapshot: %v", err)
	}
	last, err := seed.Last()
	if err != nil {
		t.Fatalf("build the older snapshot: %v", err)
	}
	if fresh.Count() == last.Count() {
		t.Error("the two snapshots hold the same number of entries")
	}
	if fresh.TakenAt.Equal(last.TakenAt) {
		t.Error("the two snapshots were taken at the same instant")
	}

	// The file whose contents moved has to carry the same fingerprint in both.
	was, err := last.Find("tools/gen.go")
	if err != nil {
		t.Fatalf("find tools/gen.go: %v", err)
	}
	now, err := fresh.Find("internal/gen.go")
	if err != nil {
		t.Fatalf("find internal/gen.go: %v", err)
	}
	if was.Digest != now.Digest {
		t.Errorf("the moved file carries %q then %q", was.Digest, now.Digest)
	}
	if was.Size != now.Size {
		t.Errorf("the moved file is %d then %d byte(s)", was.Size, now.Size)
	}
}

func TestDuplicatesInTheDemonstrationMaterial(t *testing.T) {
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the fresh snapshot: %v", err)
	}
	dupes := snap.Duplicated()
	if len(dupes) != 2 {
		t.Fatalf("%d fingerprint(s) are shared, want 2", len(dupes))
	}
	for _, paths := range dupes {
		if len(paths) != 2 {
			t.Errorf("a shared fingerprint is carried by %d file(s), want 2", len(paths))
		}
	}
}

func TestDemonstrationRules(t *testing.T) {
	rules := seed.Rules()
	if len(rules) != 7 {
		t.Errorf("the demonstration rules hold %d line(s), want 7", len(rules))
	}
	var dotted int
	for _, line := range rules {
		if len(line) > 0 && line[0] == '.' {
			dotted++
		}
	}
	if dotted != 3 {
		t.Errorf("%d of the rules name a dotted path, want 3", dotted)
	}
}
