// Package prune picks the entries a rule says to take out, and takes them out.
//
// A plan is worked out first and only then applied, so the caller can look at what
// would go before anything goes.
package prune

import (
	"sort"
	"time"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/tree"
)

// Rule says which entries to take out.
type Rule struct {
	// OlderThan takes out files not written for this many days; zero means any age.
	OlderThan int
	// BiggerThan takes out files above this many bytes; zero means any size.
	BiggerThan int64
	// Under takes out everything inside a directory; empty means anywhere.
	Under string
	// Ext takes out files with this extension; empty means any extension.
	Ext string
	// KeepNewest keeps this many of the newest chosen files; zero keeps none.
	KeepNewest int
}

// Empty reports whether the rule chooses on nothing at all.
func (r Rule) Empty() bool {
	return r.OlderThan == 0 && r.BiggerThan == 0 && r.Under == "" && r.Ext == ""
}

// Fit checks a rule over.
func (r Rule) Fit() error {
	if r.OlderThan < 0 {
		return errs.New(errs.CodeUsage, "a rule cannot ask for an age of %d days", r.OlderThan)
	}
	if r.BiggerThan < 0 {
		return errs.New(errs.CodeUsage, "a rule cannot ask for a size of %d bytes", r.BiggerThan)
	}
	if r.KeepNewest < 0 {
		return errs.New(errs.CodeUsage, "a rule cannot keep %d files", r.KeepNewest)
	}
	if r.Empty() {
		return errs.New(errs.CodeUsage, "a rule that chooses on nothing would take everything out")
	}
	return nil
}

// Choice is one entry a rule chose, and why.
type Choice struct {
	// Path is the entry the rule chose.
	Path string
	// Size is how big it is.
	Size int64
	// Age is how many days since it was written.
	Age int
	// Why is the sentence the tool prints.
	Why string
}

// Plan is what a rule would take out.
type Plan struct {
	// Rule is the rule the plan came from.
	Rule Rule
	// Chosen is every entry the rule chose, the biggest first.
	Chosen []Choice
	// Kept is the paths the rule chose but the keep count spared.
	Kept []string
	// Looked is how many entries the rule looked at.
	Looked int
	// Bytes is how many bytes the chosen entries add up to.
	Bytes int64
}

// Count is how many entries the plan would take out.
func (p Plan) Count() int {
	return len(p.Chosen)
}

// Paths lists what the plan would take out, in the order the plan holds them.
func (p Plan) Paths() []string {
	out := make([]string, 0, len(p.Chosen))
	for _, c := range p.Chosen {
		out = append(out, c.Path)
	}
	return out
}

// Of works out what a rule would take out of a snapshot.
func Of(t *tree.Tree, now time.Time, rule Rule) (Plan, error) {
	if t == nil {
		return Plan{}, errs.New(errs.CodeUsage, "a plan needs a snapshot")
	}
	if err := rule.Fit(); err != nil {
		return Plan{}, err
	}

	out := Plan{Rule: rule}
	var chosen []Choice
	for _, e := range t.Entries() {
		if !e.IsFile() {
			continue
		}
		out.Looked++
		age := model.Age(now, e.ModAt)
		if rule.Under != "" && !pathx.Under(e.Path, rule.Under) {
			continue
		}
		if rule.Ext != "" && pathx.Ext(e.Path) != rule.Ext {
			continue
		}
		if rule.OlderThan > 0 && age < rule.OlderThan {
			continue
		}
		if rule.BiggerThan > 0 && e.Size <= rule.BiggerThan {
			continue
		}
		chosen = append(chosen, Choice{
			Path: e.Path, Size: e.Size, Age: age, Why: whyOf(rule, e, age),
		})
	}

	sort.Slice(chosen, func(i, j int) bool {
		if chosen[i].Size != chosen[j].Size {
			return chosen[i].Size > chosen[j].Size
		}
		return chosen[i].Path < chosen[j].Path
	})

	if rule.KeepNewest > 0 && len(chosen) > 0 {
		newest := make([]Choice, len(chosen))
		copy(newest, chosen)
		sort.Slice(newest, func(i, j int) bool {
			if newest[i].Age != newest[j].Age {
				return newest[i].Age < newest[j].Age
			}
			return newest[i].Path < newest[j].Path
		})
		spare := map[string]bool{}
		for at := 0; at < rule.KeepNewest && at < len(newest); at++ {
			spare[newest[at].Path] = true
			out.Kept = append(out.Kept, newest[at].Path)
		}
		trimmed := make([]Choice, 0, len(chosen))
		for _, c := range chosen {
			if !spare[c.Path] {
				trimmed = append(trimmed, c)
			}
		}
		chosen = trimmed
		sort.Strings(out.Kept)
	}

	out.Chosen = chosen
	for _, c := range chosen {
		out.Bytes += c.Size
	}
	return out, nil
}

// whyOf writes down why a rule chose an entry.
func whyOf(rule Rule, e model.Entry, age int) string {
	switch {
	case rule.OlderThan > 0 && rule.BiggerThan > 0:
		return model.AgeLabel(age) + " 未写，且 " + model.SizeLabel(e.Size)
	case rule.OlderThan > 0:
		return model.AgeLabel(age) + " 未写"
	case rule.BiggerThan > 0:
		return model.SizeLabel(e.Size)
	case rule.Under != "":
		return "位于 " + rule.Under
	default:
		return "扩展名 " + rule.Ext
	}
}

// Apply takes a plan's entries out of a snapshot and reports how many really went.
func Apply(t *tree.Tree, plan Plan) (int, error) {
	if t == nil {
		return 0, errs.New(errs.CodeUsage, "applying a plan needs a snapshot")
	}
	before := t.Count()
	went := t.DropAll(plan.Paths())
	after := t.Count()
	if before-after != went {
		return went, errs.New(errs.CodeInternal,
			"the snapshot held %d entry(s), reported %d removal(s), and now holds %d",
			before, went, after)
	}
	return went, nil
}
