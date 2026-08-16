package manifest_test

import (
	"strings"
	"testing"

	"kuaizhao/internal/manifest"
	"kuaizhao/internal/model"
)

// TestEmptyTextIsAnEmptyManifest is the plain statement of what reading a manifest
// promises: a text with nothing in it is a manifest with no entries in it, and a
// real manifest is what comes back, so every field can be read off it.
func TestEmptyTextIsAnEmptyManifest(t *testing.T) {
	m, err := manifest.Parse("")
	if err != nil {
		t.Fatalf("read an empty text: %v", err)
	}
	if m == nil {
		t.Fatal("reading an empty text gave nothing at all, want a manifest with no entries: " +
			"every caller reads a count, a root and a list straight off what comes back")
	}
	if got := m.Count(); got != 0 {
		t.Errorf("an empty manifest holds %d entry(s), want 0", got)
	}
	if got := m.Root; got != "." {
		t.Errorf("an empty manifest was taken under %q, want \".\"", got)
	}
	if got := len(m.Entries); got != 0 {
		t.Errorf("an empty manifest carries %d entry(s), want 0", got)
	}
	if !m.TakenAt.IsZero() {
		t.Errorf("an empty manifest claims it was taken at %s", model.Stamp(m.TakenAt))
	}
}

func TestEmptyTextOfEveryShape(t *testing.T) {
	for _, text := range []string{
		"",
		"\n",
		"\n\n\n",
		"   ",
		"  \n\t\n   \n",
		"\r\n\r\n",
	} {
		m, err := manifest.Parse(text)
		if err != nil {
			t.Errorf("read %q: %v", text, err)
			continue
		}
		if m == nil {
			t.Errorf("reading %q gave nothing at all, want an empty manifest", text)
			continue
		}
		if got := m.Count(); got != 0 {
			t.Errorf("reading %q gave %d entry(s), want 0", text, got)
		}
	}
}

func TestEmptyManifestAnswersEveryQuestion(t *testing.T) {
	m, err := manifest.Parse("")
	if err != nil {
		t.Fatalf("read an empty text: %v", err)
	}
	if m == nil {
		t.Fatal("reading an empty text gave nothing at all")
	}
	if got := m.Count(); got != 0 {
		t.Errorf("Count = %d, want 0", got)
	}
	if got := m.Files(); got != 0 {
		t.Errorf("Files = %d, want 0", got)
	}
	if got := m.Bytes(); got != 0 {
		t.Errorf("Bytes = %d, want 0", got)
	}
	if got := m.Paths(); len(got) != 0 {
		t.Errorf("Paths = %v, want none", got)
	}
	if got := m.Sorted(); len(got) != 0 {
		t.Errorf("Sorted = %v, want none", got)
	}
	head := m.Head()
	if !strings.Contains(head, "count=0") {
		t.Errorf("the header line reads %q, want it to say count=0", head)
	}
	if !strings.HasPrefix(head, manifest.Version) {
		t.Errorf("the header line reads %q, want it to open with %q", head, manifest.Version)
	}
}

func TestEmptyManifestBuildsAnEmptySnapshot(t *testing.T) {
	m, err := manifest.Parse("")
	if err != nil {
		t.Fatalf("read an empty text: %v", err)
	}
	if m == nil {
		t.Fatal("reading an empty text gave nothing at all")
	}
	snap, err := m.Tree()
	if err != nil {
		t.Fatalf("build a snapshot from an empty manifest: %v", err)
	}
	if got := snap.Count(); got != 0 {
		t.Errorf("the snapshot holds %d entry(s), want 0", got)
	}
	if got := snap.Root; got != "." {
		t.Errorf("the snapshot was taken under %q, want \".\"", got)
	}
	if err := snap.Fit(); err != nil {
		t.Errorf("an empty snapshot does not check out: %v", err)
	}
}

func TestEmptyManifestFormatsAndReadsBack(t *testing.T) {
	m, err := manifest.Parse("")
	if err != nil {
		t.Fatalf("read an empty text: %v", err)
	}
	if m == nil {
		t.Fatal("reading an empty text gave nothing at all")
	}
	text := manifest.Format(m)
	again, err := manifest.Parse(text)
	if err != nil {
		t.Fatalf("read the empty manifest back: %v", err)
	}
	if again == nil {
		t.Fatal("reading the formatted empty manifest gave nothing at all")
	}
	if got := again.Count(); got != 0 {
		t.Errorf("the manifest read back holds %d entry(s), want 0", got)
	}
}

func TestEmptyManifestFromEmptyHelper(t *testing.T) {
	m := manifest.Empty()
	if m == nil {
		t.Fatal("Empty gave nothing at all")
	}
	if got := m.Count(); got != 0 {
		t.Errorf("Empty holds %d entry(s), want 0", got)
	}
	if got := m.Root; got != "." {
		t.Errorf("Empty was taken under %q, want \".\"", got)
	}
}

func TestEmptyIsNotConfusedWithABadManifest(t *testing.T) {
	// A text with something in it that is not a manifest is a failure; a text with
	// nothing in it is not.
	if _, err := manifest.Parse("nonsense\n"); err == nil {
		t.Error("a text that is not a manifest was accepted")
	}
	if _, err := manifest.Parse("kuaizhao/1\tnonsense=1\n"); err == nil {
		t.Error("a header carrying an unknown field was accepted")
	}
	if _, err := manifest.Parse(""); err != nil {
		t.Errorf("an empty text was reported a failure: %v", err)
	}
	if _, err := manifest.Parse("   \n\n"); err != nil {
		t.Errorf("a blank text was reported a failure: %v", err)
	}
}

func TestEmptyOverManyReads(t *testing.T) {
	// Twelve reads of an empty text, so a read that hands back nothing cannot pass
	// on a lucky one.
	for i := 0; i < 12; i++ {
		m, err := manifest.Parse("\n")
		if err != nil {
			t.Fatalf("read %d: %v", i+1, err)
		}
		if m == nil {
			t.Fatalf("read %d gave nothing at all", i+1)
		}
		if got := m.Count(); got != 0 {
			t.Fatalf("read %d gave %d entry(s), want 0", i+1, got)
		}
	}
}

func TestEmptyThenFilled(t *testing.T) {
	// The same reader has to handle both, one after the other.
	empty, err := manifest.Parse("")
	if err != nil {
		t.Fatalf("read an empty text: %v", err)
	}
	if empty == nil {
		t.Fatal("reading an empty text gave nothing at all")
	}
	filled, err := manifest.Parse(strings.Join([]string{
		"kuaizhao/1\troot=demo\ttaken=2026-08-16T15:00:00+08:00\tcount=2",
		"dir\t0\t2026-08-16T09:00:00+08:00\t-\tdocs",
		"file\t120\t2026-08-16T09:10:00+08:00\t0a6bfde48eec\tdocs/a.md",
		"",
	}, "\n"))
	if err != nil {
		t.Fatalf("read a filled text: %v", err)
	}
	if got := filled.Count(); got != 2 {
		t.Errorf("the filled manifest holds %d entry(s), want 2", got)
	}
	if got := empty.Count(); got != 0 {
		t.Errorf("the empty manifest now holds %d entry(s), want 0", got)
	}
	if got := filled.Root; got != "demo" {
		t.Errorf("the filled manifest was taken under %q, want demo", got)
	}
}
