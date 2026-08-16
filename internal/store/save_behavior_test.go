package store_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/manifest"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/store"
)

// demo builds the manifest the tests save.
func demo(t *testing.T) *manifest.Manifest {
	t.Helper()
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the demonstration snapshot: %v", err)
	}
	return manifest.Of(snap)
}

// TestSaveOfAFreshDestinationReportsSuccess is the plain statement of what saving
// promises: a save that wrote the manifest reports success, and the manifest is
// there afterwards.
func TestSaveOfAFreshDestinationReportsSuccess(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "fresh.txt")

	if err := store.Save(out, demo(t)); err != nil {
		t.Fatalf("save a manifest to a destination that was not there: %v", err)
	}
	if !store.Exists(out) {
		t.Fatal("the save reported success but the manifest is not there")
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read the manifest back: %v", err)
	}
	if !strings.HasPrefix(string(data), manifest.Version) {
		t.Errorf("the manifest opens with %q", firstLine(string(data)))
	}
	if n := strings.Count(strings.TrimRight(string(data), "\n"), "\n") + 1; n != 29 {
		t.Errorf("the manifest holds %d line(s), want 29 (a header and 28 entries)", n)
	}
}

// firstLine is the first line of a text.
func firstLine(text string) string {
	if at := strings.IndexByte(text, '\n'); at >= 0 {
		return text[:at]
	}
	return text
}

func TestSaveKeepsTheManifestItWrote(t *testing.T) {
	// A save that failed takes a destination it created away again, so a save that
	// reports failure and a manifest that is still there cannot both be right.
	dir := t.TempDir()
	out := filepath.Join(dir, "keep.txt")

	err := store.Save(out, demo(t))
	there := store.Exists(out)
	switch {
	case err == nil && !there:
		t.Fatal("the save reported success but the manifest is not there")
	case err != nil && there:
		t.Fatalf("the save reported %v but the manifest is there anyway", err)
	case err != nil:
		t.Fatalf("saving a manifest failed and the manifest was taken away again: %v", err)
	}
}

func TestSaveOverAnExistingManifest(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "over.txt")
	if err := os.WriteFile(out, []byte("kuaizhao/1\troot=old\ttaken=-\tcount=0\n"), 0o644); err != nil {
		t.Fatalf("plant an old manifest: %v", err)
	}

	if err := store.Save(out, demo(t)); err != nil {
		t.Fatalf("save over an existing manifest: %v", err)
	}
	m, err := store.Load(out)
	if err != nil {
		t.Fatalf("read the manifest back: %v", err)
	}
	if got := m.Count(); got != 28 {
		t.Errorf("the manifest read back holds %d entry(s), want 28", got)
	}
	if got := m.Root; got != "demo" {
		t.Errorf("the manifest read back was taken under %q, want demo", got)
	}
}

func TestSaveLeavesNoTemporaryFileBehind(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "clean.txt")
	if err := store.Save(out, demo(t)); err != nil {
		t.Fatalf("save a manifest: %v", err)
	}
	leftovers, err := store.Leftovers(dir)
	if err != nil {
		t.Fatalf("look for leftovers: %v", err)
	}
	if len(leftovers) != 0 {
		t.Errorf("the save left %v behind", leftovers)
	}
	names, err := store.List(dir)
	if err != nil {
		t.Fatalf("list the directory: %v", err)
	}
	if len(names) != 1 {
		t.Errorf("the directory holds %v, want one manifest", names)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "round.txt")
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the demonstration snapshot: %v", err)
	}
	if err := store.SaveTree(out, snap); err != nil {
		t.Fatalf("save a snapshot: %v", err)
	}
	again, err := store.LoadTree(out)
	if err != nil {
		t.Fatalf("read the snapshot back: %v", err)
	}
	if again.Count() != snap.Count() {
		t.Errorf("the snapshot read back holds %d entry(s), want %d", again.Count(), snap.Count())
	}
	if again.Bytes() != snap.Bytes() {
		t.Errorf("the snapshot read back holds %d byte(s), want %d", again.Bytes(), snap.Bytes())
	}
	if !again.TakenAt.Equal(snap.TakenAt) {
		t.Errorf("the snapshot read back was taken at %s, want %s", again.TakenAt, snap.TakenAt)
	}
	for _, want := range snap.Paths() {
		if !again.Has(want) {
			t.Errorf("the snapshot read back lost %s", want)
		}
	}
}

func TestSaveOverManyRuns(t *testing.T) {
	// Twelve saves in a row, so a save that reports a failure it invented cannot
	// pass on a lucky one.
	dir := t.TempDir()
	m := demo(t)
	for i := 0; i < 12; i++ {
		out := filepath.Join(dir, fmt.Sprintf("run%02d.txt", i))
		if err := store.Save(out, m); err != nil {
			t.Fatalf("save %d: %v", i+1, err)
		}
		if !store.Exists(out) {
			t.Fatalf("save %d reported success but %s is not there", i+1, out)
		}
	}
	names, err := store.List(dir)
	if err != nil {
		t.Fatalf("list the directory: %v", err)
	}
	if len(names) != 12 {
		t.Errorf("the directory holds %d manifest(s), want 12", len(names))
	}
}

func TestSaveOfAnEmptyManifest(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "empty.txt")
	if err := store.Save(out, manifest.Empty()); err != nil {
		t.Fatalf("save an empty manifest: %v", err)
	}
	if !store.Exists(out) {
		t.Fatal("the save reported success but the manifest is not there")
	}
	size, err := store.Size(out)
	if err != nil {
		t.Fatalf("measure the manifest: %v", err)
	}
	if size == 0 {
		t.Error("an empty manifest was written as nothing at all; it still has a header")
	}
}

func TestSaveIntoADirectoryThatIsNotThere(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nope")
	out := filepath.Join(dir, "x.txt")
	err := store.Save(out, demo(t))
	if err == nil {
		t.Fatal("saving into a directory that is not there was accepted")
	}
	if got := errs.CodeOf(err); got != errs.CodeIO {
		t.Errorf("the failure carries code %q, want IO", got)
	}
	if store.Exists(out) {
		t.Error("the failed save left a manifest behind")
	}
}

func TestSaveWithNoDestination(t *testing.T) {
	if err := store.Save("", demo(t)); err == nil {
		t.Error("a save with no destination was accepted")
	} else if got := errs.CodeOf(err); got != errs.CodeUsage {
		t.Errorf("the failure carries code %q, want USAGE", got)
	}
}

func TestSaveThenLoadWhatIsNotThere(t *testing.T) {
	dir := t.TempDir()
	_, err := store.Load(filepath.Join(dir, "nope.txt"))
	if err == nil {
		t.Fatal("reading a manifest that is not there was accepted")
	}
	if got := errs.CodeOf(err); got != errs.CodeNotFound {
		t.Errorf("the failure carries code %q, want NOT_FOUND", got)
	}
	if !errors.Is(err, errs.ErrNotFound) {
		t.Error("the failure is not recognised by the NOT_FOUND sentinel")
	}
}

func TestSaveReportsNothingAboutAClosedFile(t *testing.T) {
	// Whatever a save does with the file it wrote, the caller must never be handed
	// a complaint that the file was already closed: that says nothing about the
	// manifest.
	dir := t.TempDir()
	out := filepath.Join(dir, "closed.txt")
	err := store.Save(out, demo(t))
	if err == nil {
		return
	}
	if errors.Is(err, os.ErrClosed) || strings.Contains(err.Error(), "file already closed") {
		t.Fatalf("the save reported %v: a second close cannot say anything about the manifest", err)
	}
	t.Fatalf("save a manifest: %v", err)
}
