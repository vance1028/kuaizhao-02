package digest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kuaizhao/internal/digest"
	"kuaizhao/internal/errs"
)

func TestFingerprintShape(t *testing.T) {
	print := digest.OfString("hello")
	if len(print) != digest.Width {
		t.Errorf("a fingerprint is %d characters wide, want %d", len(print), digest.Width)
	}
	if !digest.Fit(print) {
		t.Errorf("%q does not look like a fingerprint", print)
	}
	for _, bad := range []string{"", "xyz", "ZZZZZZZZZZZZ", print + "0"} {
		if digest.Fit(bad) {
			t.Errorf("%q looks like a fingerprint", bad)
		}
	}
}

func TestFingerprintIsStable(t *testing.T) {
	for i := 0; i < 8; i++ {
		if got := digest.OfString("store-v1"); got != "864c0dc1c8f3" {
			t.Fatalf("run %d gave %q, want 864c0dc1c8f3", i+1, got)
		}
	}
	if digest.OfString("a") == digest.OfString("b") {
		t.Error("two different texts share a fingerprint")
	}
	if digest.OfString("") == "" {
		t.Error("an empty text has no fingerprint")
	}
}

func TestFingerprintOfAReader(t *testing.T) {
	got, err := digest.OfReader(strings.NewReader("store-v1"))
	if err != nil {
		t.Fatalf("fingerprint a reader: %v", err)
	}
	if want := digest.OfString("store-v1"); got != want {
		t.Errorf("a reader gave %q, a string gave %q", got, want)
	}
}

func TestFingerprintOfAFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(name, []byte("store-v1"), 0o644); err != nil {
		t.Fatalf("write a file: %v", err)
	}
	got, err := digest.OfFile(name)
	if err != nil {
		t.Fatalf("fingerprint a file: %v", err)
	}
	if want := digest.OfString("store-v1"); got != want {
		t.Errorf("the file gave %q, the same text gave %q", got, want)
	}

	_, err = digest.OfFile(filepath.Join(dir, "nope.txt"))
	if err == nil {
		t.Fatal("fingerprinting a file that is not there was accepted")
	}
	if code := errs.CodeOf(err); code != errs.CodeIO {
		t.Errorf("the failure carries code %q, want IO", code)
	}
}

func TestSharedFingerprints(t *testing.T) {
	prints := digest.OfAll(map[string]string{
		"a": "one", "b": "one", "c": "two", "d": "three", "e": "two", "f": "one",
	})
	shared := digest.Shared(prints)
	if len(shared) != 2 {
		t.Fatalf("%d fingerprint(s) are shared, want 2", len(shared))
	}
	if shared[0] != digest.OfString("one") {
		t.Errorf("the most shared fingerprint is %q, want the one three names carry", shared[0])
	}
}

func TestSumIsOrderBlind(t *testing.T) {
	a := digest.Sum([]string{"one", "two", "three"})
	b := digest.Sum([]string{"three", "one", "two"})
	if a != b {
		t.Errorf("the same fingerprints in a different order gave %q and %q", a, b)
	}
	if a == digest.Sum([]string{"one", "two"}) {
		t.Error("two different sets of fingerprints share a sum")
	}
}

func TestShort(t *testing.T) {
	print := digest.OfString("x")
	if got := digest.Short(print, 6); len(got) != 6 {
		t.Errorf("Short(_, 6) = %q", got)
	}
	if got := digest.Short(print, 0); got != print {
		t.Errorf("Short(_, 0) = %q, want the whole fingerprint", got)
	}
	if got := digest.Short(print, 99); got != print {
		t.Errorf("Short(_, 99) = %q, want the whole fingerprint", got)
	}
}
