// Package match decides which paths a rule covers.
//
// A rule is a glob over slash separated paths: "*" stands for any run of
// characters inside one part, "**" for any run of whole parts, "?" for one
// character, and a rule that ends in "/" covers everything inside that directory.
// A rule that opens with "!" takes paths back out again.
package match

import (
	"sort"
	"strings"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/pathx"
)

// Rule is one glob, and whether it takes paths in or back out.
type Rule struct {
	// Text is the rule as it was written.
	Text string
	// Glob is the rule with any "!" and trailing "/" taken off.
	Glob string
	// Negated says the rule takes paths back out.
	Negated bool
	// Dir says the rule covers everything inside a directory.
	Dir bool
}

// Parse reads one rule.
func Parse(text string) (Rule, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Rule{}, errs.New(errs.CodeUsage, "an empty rule")
	}
	out := Rule{Text: trimmed}
	glob := trimmed
	if strings.HasPrefix(glob, "!") {
		out.Negated = true
		glob = strings.TrimPrefix(glob, "!")
	}
	if strings.HasSuffix(glob, "/") {
		out.Dir = true
		glob = strings.TrimSuffix(glob, "/")
	}
	if glob == "" {
		return Rule{}, errs.New(errs.CodeUsage, "rule %q covers nothing", text)
	}
	if strings.Contains(glob, "\\") {
		return Rule{}, errs.New(errs.CodeUsage, "rule %q uses a back slash", text)
	}
	out.Glob = glob
	return out, nil
}

// Covers reports whether the rule's glob covers a path.
func (r Rule) Covers(p string) bool {
	p = pathx.Norm(p)
	if r.Dir {
		if globMatch(r.Glob, p) {
			return true
		}
		for _, dir := range pathx.Ancestors(p) {
			if globMatch(r.Glob, dir) {
				return true
			}
		}
		return false
	}
	if globMatch(r.Glob, p) {
		return true
	}
	// A rule with no slash in it is a name rule: it covers a name wherever it sits.
	if !strings.Contains(r.Glob, "/") {
		return globMatch(r.Glob, pathx.Base(p))
	}
	return false
}

// globMatch walks a glob and a path part by part.
func globMatch(glob, p string) bool {
	return partsMatch(strings.Split(glob, "/"), strings.Split(p, "/"))
}

// partsMatch matches a glob's parts against a path's parts.
func partsMatch(glob, parts []string) bool {
	if len(glob) == 0 {
		return len(parts) == 0
	}
	if glob[0] == "**" {
		for at := 0; at <= len(parts); at++ {
			if partsMatch(glob[1:], parts[at:]) {
				return true
			}
		}
		return false
	}
	if len(parts) == 0 {
		return false
	}
	if !oneMatch(glob[0], parts[0]) {
		return false
	}
	return partsMatch(glob[1:], parts[1:])
}

// oneMatch matches one glob part against one path part.
func oneMatch(glob, part string) bool {
	if glob == "*" {
		return true
	}
	gi, pi := 0, 0
	star, mark := -1, 0
	for pi < len(part) {
		switch {
		case gi < len(glob) && (glob[gi] == '?' || glob[gi] == part[pi]):
			gi++
			pi++
		case gi < len(glob) && glob[gi] == '*':
			star = gi
			gi++
			mark = pi
		case star >= 0:
			gi = star + 1
			mark++
			pi = mark
		default:
			return false
		}
	}
	for gi < len(glob) && glob[gi] == '*' {
		gi++
	}
	return gi == len(glob)
}

// Set is an ordered list of rules; later rules have the last word.
type Set struct {
	rules []Rule
}

// NewSet reads a whole list of rules.
func NewSet(texts []string) (*Set, error) {
	out := &Set{}
	for _, text := range texts {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		rule, err := Parse(trimmed)
		if err != nil {
			return nil, err
		}
		out.rules = append(out.rules, rule)
	}
	return out, nil
}

// Empty reports whether the set holds no rules.
func (s *Set) Empty() bool {
	return s == nil || len(s.rules) == 0
}

// Len is how many rules the set holds.
func (s *Set) Len() int {
	if s == nil {
		return 0
	}
	return len(s.rules)
}

// Rules lists the rules in the order they were read.
func (s *Set) Rules() []Rule {
	if s == nil {
		return nil
	}
	out := make([]Rule, len(s.rules))
	copy(out, s.rules)
	return out
}

// Covered reports whether the set covers a path, and which rule had the last word.
func (s *Set) Covered(p string) (bool, Rule) {
	if s == nil {
		return false, Rule{}
	}
	covered := false
	var last Rule
	for _, rule := range s.rules {
		if !rule.Covers(p) {
			continue
		}
		covered = !rule.Negated
		last = rule
	}
	return covered, last
}

// Ignores reports whether the set covers a path.
func (s *Set) Ignores(p string) bool {
	covered, _ := s.Covered(p)
	return covered
}

// Explain says which rule had the last word on a path.
func (s *Set) Explain(p string) string {
	covered, rule := s.Covered(p)
	if rule.Text == "" {
		return "no rule touches it"
	}
	if covered {
		return "covered by " + rule.Text
	}
	return "taken back out by " + rule.Text
}

// Counts tallies how many of the paths each rule had the last word on.
func (s *Set) Counts(paths []string) map[string]int {
	out := map[string]int{}
	if s == nil {
		return out
	}
	for _, p := range paths {
		_, rule := s.Covered(p)
		if rule.Text != "" {
			out[rule.Text]++
		}
	}
	return out
}

// Busiest lists the rules that had the last word, the busiest first.
func (s *Set) Busiest(paths []string) []string {
	counts := s.Counts(paths)
	texts := make([]string, 0, len(counts))
	for text := range counts {
		texts = append(texts, text)
	}
	sort.Slice(texts, func(i, j int) bool {
		if counts[texts[i]] != counts[texts[j]] {
			return counts[texts[i]] > counts[texts[j]]
		}
		return texts[i] < texts[j]
	})
	return texts
}
