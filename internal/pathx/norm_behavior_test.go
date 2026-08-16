package pathx_test

import (
	"fmt"
	"strings"
	"testing"

	"kuaizhao/internal/pathx"
)

// TestNormKeepsTheDotThatOpensAName is the plain statement of what normalising a
// path promises: one leading "./" comes off, and every other character stays,
// including the dot a great many names open with.
func TestNormKeepsTheDotThatOpensAName(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
	}{
		{".gitignore", ".gitignore"},
		{".env", ".env"},
		{".env.example", ".env.example"},
		{".github", ".github"},
		{".github/workflows/ci.yml", ".github/workflows/ci.yml"},
		{".DS_Store", ".DS_Store"},
		{"..bak/old.md", "..bak/old.md"},
		{"...draft.md", "...draft.md"},
		{"docs/.keep", "docs/.keep"},
		{"README.md", "README.md"},
	} {
		if got := pathx.Norm(c.in); got != c.want {
			t.Errorf("Norm(%q) = %q, want %q: only a leading \"./\" comes off, and it comes off whole",
				c.in, got, c.want)
		}
	}
}

func TestNormDropsOneLeadingDotSlash(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
	}{
		{"./docs/guide.md", "docs/guide.md"},
		{"./README.md", "README.md"},
		{"./.gitignore", ".gitignore"},
		{"./.github/workflows/ci.yml", ".github/workflows/ci.yml"},
		{".//docs/guide.md", "docs/guide.md"},
		{"./", "."},
		{".", "."},
		{"", "."},
	} {
		if got := pathx.Norm(c.in); got != c.want {
			t.Errorf("Norm(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormLeavesAnAlreadyCleanPathAlone(t *testing.T) {
	for _, p := range []string{
		".gitignore", ".github", ".github/workflows", ".github/workflows/ci.yml",
		"README.md", "go.mod", "Makefile", "docs/guide.md", "build/kuaizhao",
		"internal/store/store_test.go", "web/assets/logo.png", "..bak",
	} {
		if got := pathx.Norm(p); got != p {
			t.Errorf("Norm(%q) changed it to %q", p, got)
		}
	}
}

func TestNormIsIdempotent(t *testing.T) {
	for _, p := range []string{
		"./.gitignore", "./docs/./guide.md", ".github/", "web/assets/", "..bak/old.md",
	} {
		once := pathx.Norm(p)
		if twice := pathx.Norm(once); twice != once {
			t.Errorf("Norm(%q) gave %q, and normalising that again gave %q", p, once, twice)
		}
	}
}

func TestNormBackSlashesBecomeForwardSlashes(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
	}{
		{`docs\guide.md`, "docs/guide.md"},
		{`.github\workflows\ci.yml`, ".github/workflows/ci.yml"},
		{`.\docs\guide.md`, "docs/guide.md"},
	} {
		if got := pathx.Norm(c.in); got != c.want {
			t.Errorf("Norm(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormTrimsATrailingSlash(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
	}{
		{".github/", ".github"},
		{"docs/", "docs"},
		{"web/assets/", "web/assets"},
		{"/", "/"},
	} {
		if got := pathx.Norm(c.in); got != c.want {
			t.Errorf("Norm(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNormKeepsEveryDottedNameDistinct(t *testing.T) {
	// Two names that differ only in a leading dot are two different names, and
	// normalising must not run them together.
	pairs := [][2]string{
		{".gitignore", "gitignore"},
		{".env", "env"},
		{".github/workflows/ci.yml", "github/workflows/ci.yml"},
		{"..bak", "bak"},
	}
	for _, pair := range pairs {
		dotted, plain := pathx.Norm(pair[0]), pathx.Norm(pair[1])
		if dotted == plain {
			t.Errorf("Norm(%q) and Norm(%q) both gave %q: two different names were run together",
				pair[0], pair[1], dotted)
		}
	}
}

func TestNormOfEveryDepthKeepsTheSegmentCount(t *testing.T) {
	// Normalising never changes how many parts a path holds.
	for _, p := range []string{
		".gitignore", ".github/workflows", ".github/workflows/ci.yml",
		"docs/guide.md", "internal/store/store.go", "..bak/old.md",
	} {
		want := len(strings.Split(p, "/"))
		if got := pathx.Depth(p); got != want {
			t.Errorf("Depth(%q) = %d, want %d", p, got, want)
		}
	}
}

func TestNormThroughTheHelpers(t *testing.T) {
	for _, c := range []struct {
		path   string
		base   string
		parent string
		top    string
		ext    string
		stem   string
		depth  int
		hidden bool
	}{
		{".gitignore", ".gitignore", ".", ".gitignore", "", ".gitignore", 1, true},
		{".env.example", ".env.example", ".", ".env.example", ".example", ".env", 1, true},
		{".github/workflows/ci.yml", "ci.yml", ".github/workflows", ".github", ".yml", "ci", 3, true},
		{"docs/guide.md", "guide.md", "docs", "docs", ".md", "guide", 2, false},
		{"build/kuaizhao", "kuaizhao", "build", "build", "", "kuaizhao", 2, false},
		{"docs/.keep", ".keep", "docs", "docs", "", ".keep", 2, true},
	} {
		if got := pathx.Base(c.path); got != c.base {
			t.Errorf("Base(%q) = %q, want %q", c.path, got, c.base)
		}
		if got := pathx.Parent(c.path); got != c.parent {
			t.Errorf("Parent(%q) = %q, want %q", c.path, got, c.parent)
		}
		if got := pathx.TopDir(c.path); got != c.top {
			t.Errorf("TopDir(%q) = %q, want %q", c.path, got, c.top)
		}
		if got := pathx.Ext(c.path); got != c.ext {
			t.Errorf("Ext(%q) = %q, want %q", c.path, got, c.ext)
		}
		if got := pathx.Stem(c.path); got != c.stem {
			t.Errorf("Stem(%q) = %q, want %q", c.path, got, c.stem)
		}
		if got := pathx.Depth(c.path); got != c.depth {
			t.Errorf("Depth(%q) = %d, want %d", c.path, got, c.depth)
		}
		if got := pathx.Hidden(c.path); got != c.hidden {
			t.Errorf("Hidden(%q) = %t, want %t", c.path, got, c.hidden)
		}
	}
}

func TestNormOfALongList(t *testing.T) {
	// Twenty dotted names, so a normaliser that eats the opening dot cannot pass
	// on a lucky case.
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf(".rc%d", i)
		if got := pathx.Norm(name); got != name {
			t.Errorf("Norm(%q) = %q", name, got)
		}
		nested := fmt.Sprintf(".config/%s/settings.json", name)
		if got := pathx.Norm(nested); got != nested {
			t.Errorf("Norm(%q) = %q", nested, got)
		}
		if got := pathx.TopDir(nested); got != ".config" {
			t.Errorf("TopDir(%q) = %q, want .config", nested, got)
		}
	}
}

func TestNormAncestorsAndUnder(t *testing.T) {
	got := pathx.Ancestors(".github/workflows/ci.yml")
	want := []string{".github", ".github/workflows"}
	if len(got) != len(want) {
		t.Fatalf("Ancestors gave %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ancestor %d is %q, want %q", i+1, got[i], want[i])
		}
	}
	if !pathx.Under(".github/workflows/ci.yml", ".github") {
		t.Error(".github/workflows/ci.yml is not reported under .github")
	}
	if pathx.Under("github/workflows/ci.yml", ".github") {
		t.Error("github/workflows/ci.yml is reported under .github")
	}
}

func TestNormSortOrder(t *testing.T) {
	got := pathx.Sort([]string{
		"web/assets/logo.png", ".gitignore", ".github/workflows", "README.md", ".github",
	})
	want := []string{".github", ".gitignore", "README.md", ".github/workflows", "web/assets/logo.png"}
	if len(got) != len(want) {
		t.Fatalf("Sort gave %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("place %d is %q, want %q", i+1, got[i], want[i])
		}
	}
}
