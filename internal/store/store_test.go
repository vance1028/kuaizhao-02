package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/store"
)

func TestLoadAnEmptyManifestFile(t *testing.T) {
	// A manifest file with nothing in it is a snapshot with no entries in it, and
	// reading one is not a failure.
	dir := t.TempDir()
	name := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(name, nil, 0o644); err != nil {
		t.Fatalf("write an empty manifest: %v", err)
	}
	m, err := store.Load(name)
	if err != nil {
		t.Fatalf("read an empty manifest: %v", err)
	}
	if m == nil {
		t.Fatal("reading an empty manifest gave nothing at all")
	}
	if got := m.Count(); got != 0 {
		t.Errorf("the empty manifest holds %d entry(s), want 0", got)
	}
	snap, err := store.LoadTree(name)
	if err != nil {
		t.Fatalf("read an empty manifest as a snapshot: %v", err)
	}
	if got := snap.Count(); got != 0 {
		t.Errorf("the snapshot holds %d entry(s), want 0", got)
	}
}

func TestLoadABlankManifestFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "blank.txt")
	if err := os.WriteFile(name, []byte("\n\n   \n"), 0o644); err != nil {
		t.Fatalf("write a blank manifest: %v", err)
	}
	m, err := store.Load(name)
	if err != nil {
		t.Fatalf("read a blank manifest: %v", err)
	}
	if m == nil {
		t.Fatal("reading a blank manifest gave nothing at all")
	}
	if got := m.Count(); got != 0 {
		t.Errorf("the blank manifest holds %d entry(s), want 0", got)
	}
}

func TestLoadABadManifestFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(name, []byte("not a manifest at all\n"), 0o644); err != nil {
		t.Fatalf("write a bad manifest: %v", err)
	}
	_, err := store.Load(name)
	if err == nil {
		t.Fatal("reading a bad manifest was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeBadManifest {
		t.Errorf("the failure carries code %q, want BAD_MANIFEST", code)
	}
	if got := errs.ExitOf(err); got != 4 {
		t.Errorf("the failure leaves with status %d, want 4", got)
	}
}

func TestLoadWithNoSource(t *testing.T) {
	if _, err := store.Load(""); err == nil {
		t.Error("a load with no source was accepted")
	} else if code := errs.CodeOf(err); code != errs.CodeUsage {
		t.Errorf("the failure carries code %q, want USAGE", code)
	}
}

func TestSizeAndExists(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "a.txt")
	if store.Exists(name) {
		t.Error("a file that is not there is reported present")
	}
	if err := os.WriteFile(name, []byte("12345"), 0o644); err != nil {
		t.Fatalf("write a file: %v", err)
	}
	if !store.Exists(name) {
		t.Error("a file that is there is reported absent")
	}
	size, err := store.Size(name)
	if err != nil {
		t.Fatalf("measure the file: %v", err)
	}
	if size != 5 {
		t.Errorf("the file is %d byte(s), want 5", size)
	}
	_, err = store.Size(filepath.Join(dir, "nope.txt"))
	if err == nil {
		t.Fatal("measuring a file that is not there was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeNotFound {
		t.Errorf("the failure carries code %q, want NOT_FOUND", code)
	}
}

func TestListAndLeftovers(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt" + store.Suffix} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("make a directory: %v", err)
	}
	names, err := store.List(dir)
	if err != nil {
		t.Fatalf("list the directory: %v", err)
	}
	if len(names) != 2 {
		t.Errorf("the directory holds %v, want two manifests", names)
	}
	leftovers, err := store.Leftovers(dir)
	if err != nil {
		t.Fatalf("look for leftovers: %v", err)
	}
	if len(leftovers) != 1 {
		t.Errorf("the directory holds %v leftover(s), want one", leftovers)
	}

	if _, err := store.List(filepath.Join(dir, "nope")); err == nil {
		t.Error("listing a directory that is not there was accepted")
	}
	if _, err := store.Leftovers(filepath.Join(dir, "nope")); err == nil {
		t.Error("looking for leftovers in a directory that is not there was accepted")
	}
}
