package match_test

import (
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/match"
	"kuaizhao/internal/seed"
)

func TestParseRules(t *testing.T) {
	for _, c := range []struct {
		text    string
		glob    string
		negated bool
		dir     bool
	}{
		{"*.tmp", "*.tmp", false, false},
		{".github/", ".github", false, true},
		{"!build/kuaizhao", "build/kuaizhao", true, false},
		{"!node_modules/", "node_modules", true, true},
		{"  docs/old-*.md  ", "docs/old-*.md", false, false},
	} {
		rule, err := match.Parse(c.text)
		if err != nil {
			t.Errorf("read %q: %v", c.text, err)
			continue
		}
		if rule.Glob != c.glob || rule.Negated != c.negated || rule.Dir != c.dir {
			t.Errorf("read %q as glob %q negated %t dir %t, want %q %t %t",
				c.text, rule.Glob, rule.Negated, rule.Dir, c.glob, c.negated, c.dir)
		}
	}
	for _, bad := range []string{"", "   ", "!", "/", `a\b`} {
		if _, err := match.Parse(bad); err == nil {
			t.Errorf("rule %q was accepted", bad)
		} else if got := errs.CodeOf(err); got != errs.CodeUsage {
			t.Errorf("rule %q failed with code %q, want USAGE", bad, got)
		}
	}
}

func TestRuleCovers(t *testing.T) {
	for _, c := range []struct {
		rule string
		path string
		want bool
	}{
		{"*.tmp", "build/report.tmp", true},
		{"*.tmp", "build/report.txt", false},
		{".gitignore", ".gitignore", true},
		{".gitignore", "docs/.gitignore", true},
		{".gitignore", "gitignore", false},
		{".github/", ".github", true},
		{".github/", ".github/workflows", true},
		{".github/", ".github/workflows/ci.yml", true},
		{".github/", "github/workflows/ci.yml", false},
		{"docs/old-*.md", "docs/old-notes.md", true},
		{"docs/old-*.md", "docs/guide.md", false},
		{"**/*.png", "web/assets/logo.png", true},
		// "**" stands for any run of whole parts, the empty run included.
		{"**/*.png", "logo.png", true},
		{"web/**", "web/assets/logo.png", true},
		{"?.md", "a.md", true},
		{"?.md", "ab.md", false},
		{"internal/*/store.go", "internal/store/store.go", true},
		{"internal/*/store.go", "internal/a/b/store.go", false},
	} {
		rule, err := match.Parse(c.rule)
		if err != nil {
			t.Fatalf("read %q: %v", c.rule, err)
		}
		if got := rule.Covers(c.path); got != c.want {
			t.Errorf("%q covering %q = %t, want %t", c.rule, c.path, got, c.want)
		}
	}
}

func TestSetHasTheLastWord(t *testing.T) {
	set, err := match.NewSet([]string{"build/", "!build/kuaizhao"})
	if err != nil {
		t.Fatalf("read the rules: %v", err)
	}
	if !set.Ignores("build") {
		t.Error("build is not covered")
	}
	if !set.Ignores("build/report.tmp") {
		t.Error("build/report.tmp is not covered")
	}
	if set.Ignores("build/kuaizhao") {
		t.Error("build/kuaizhao was not taken back out")
	}
	if got := set.Explain("build/kuaizhao"); got != "taken back out by !build/kuaizhao" {
		t.Errorf("Explain = %q", got)
	}
	if got := set.Explain("README.md"); got != "no rule touches it" {
		t.Errorf("Explain = %q", got)
	}
}

func TestSetSkipsBlanksAndComments(t *testing.T) {
	set, err := match.NewSet([]string{"# a comment", "", "   ", "*.tmp"})
	if err != nil {
		t.Fatalf("read the rules: %v", err)
	}
	if got := set.Len(); got != 1 {
		t.Errorf("the set holds %d rule(s), want 1", got)
	}
	if set.Empty() {
		t.Error("a set with one rule reports itself empty")
	}
}

func TestSetOfTheDemonstrationRules(t *testing.T) {
	set, err := match.NewSet(seed.Rules())
	if err != nil {
		t.Fatalf("read the demonstration rules: %v", err)
	}
	if got := set.Len(); got != 6 {
		t.Errorf("the demonstration set holds %d rule(s), want 6", got)
	}
	covered := []string{
		".gitignore", ".github", ".github/workflows", ".github/workflows/ci.yml",
		"build/report.tmp", "docs/old-notes.md",
	}
	for _, p := range covered {
		if !set.Ignores(p) {
			t.Errorf("%s is not covered by the demonstration rules", p)
		}
	}
	kept := []string{
		"README.md", "go.mod", "Makefile", "build", "build/kuaizhao",
		"docs/guide.md", "internal/gen.go", "web/assets/logo.png",
	}
	for _, p := range kept {
		if set.Ignores(p) {
			t.Errorf("%s is covered by the demonstration rules", p)
		}
	}

	all := append(append([]string{}, covered...), kept...)
	busiest := set.Busiest(all)
	if len(busiest) == 0 {
		t.Fatal("no rule had the last word on anything")
	}
	if busiest[0] != ".github/" {
		t.Errorf("the busiest rule is %q, want .github/", busiest[0])
	}
	if got := set.Counts(all)[".github/"]; got != 3 {
		t.Errorf(".github/ had the last word on %d path(s), want 3", got)
	}
}

func TestEmptySet(t *testing.T) {
	set, err := match.NewSet(nil)
	if err != nil {
		t.Fatalf("read no rules: %v", err)
	}
	if !set.Empty() {
		t.Error("a set with no rules does not report itself empty")
	}
	if set.Ignores("anything") {
		t.Error("a set with no rules covers something")
	}
	var missing *match.Set
	if missing.Len() != 0 || !missing.Empty() || missing.Ignores("x") {
		t.Error("a set that is not there does not behave as an empty one")
	}
}

func TestSetRejectsABadRule(t *testing.T) {
	if _, err := match.NewSet([]string{"*.tmp", `bad\rule`}); err == nil {
		t.Error("a set holding a bad rule was accepted")
	}
}
