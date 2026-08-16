package prune_test

import (
	"testing"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/prune"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/tree"
)

func loaded(t *testing.T) *tree.Tree {
	t.Helper()
	snap, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the demonstration snapshot: %v", err)
	}
	return snap
}

func TestPlanByAge(t *testing.T) {
	snap := loaded(t)
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{OlderThan: 30})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	if p.Looked != 17 {
		t.Errorf("the plan looked at %d file(s), want 17", p.Looked)
	}
	if p.Count() != 1 {
		t.Fatalf("the plan chose %v, want one file", p.Paths())
	}
	if p.Chosen[0].Path != "docs/old-notes.md" {
		t.Errorf("the plan chose %q, want docs/old-notes.md", p.Chosen[0].Path)
	}
	if p.Chosen[0].Age != 45 {
		t.Errorf("the chosen file is %d day(s) old, want 45", p.Chosen[0].Age)
	}
	if p.Bytes != 3300 {
		t.Errorf("the plan covers %d byte(s), want 3300", p.Bytes)
	}
}

func TestPlanBySize(t *testing.T) {
	snap := loaded(t)
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{BiggerThan: 10000})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	want := []string{
		"build/kuaizhao", "web/assets/icon.png", "web/assets/logo.png",
		"docs/guide.md", "cmd/kuaizhao/main.go",
	}
	got := p.Paths()
	if len(got) != len(want) {
		t.Fatalf("the plan chose %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("choice %d is %q, want %q", i+1, got[i], want[i])
		}
	}
	if p.Bytes != 6291456+45000+45000+15800+12400 {
		t.Errorf("the plan covers %d byte(s)", p.Bytes)
	}
}

func TestPlanUnderADirectoryKeepingTheNewest(t *testing.T) {
	snap := loaded(t)
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{Under: "docs", KeepNewest: 1})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	want := []string{"docs/guide.md", "docs/old-notes.md"}
	got := p.Paths()
	if len(got) != len(want) {
		t.Fatalf("the plan chose %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("choice %d is %q, want %q", i+1, got[i], want[i])
		}
	}
	if len(p.Kept) != 1 || p.Kept[0] != "docs/design.md" {
		t.Errorf("the plan kept %v, want [docs/design.md]", p.Kept)
	}
}

func TestPlanByExtension(t *testing.T) {
	snap := loaded(t)
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{Ext: ".png"})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	if p.Count() != 2 {
		t.Fatalf("the plan chose %v, want two files", p.Paths())
	}
	for _, c := range p.Chosen {
		if c.Why != "扩展名 .png" {
			t.Errorf("%s was chosen because %q", c.Path, c.Why)
		}
	}
}

func TestApplyReallyShrinksTheSnapshot(t *testing.T) {
	snap := loaded(t)
	before := snap.Count()
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{BiggerThan: 10000})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	went, err := prune.Apply(snap, p)
	if err != nil {
		t.Fatalf("apply the plan: %v", err)
	}
	if went != 5 {
		t.Errorf("applying the plan took %d entry(s) out, want 5", went)
	}
	if got := snap.Count(); got != before-5 {
		t.Errorf("the snapshot holds %d entry(s), want %d", got, before-5)
	}
	for _, p := range p.Paths() {
		if snap.Has(p) {
			t.Errorf("%s is still in the snapshot", p)
		}
	}
	if got := snap.Bytes(); got != 6448040-(6291456+45000+45000+15800+12400) {
		t.Errorf("the snapshot holds %d byte(s)", got)
	}
}

func TestApplyOneAfterAnother(t *testing.T) {
	snap := loaded(t)
	for at, rule := range []prune.Rule{
		{Ext: ".png"},
		{Ext: ".yml"},
		{OlderThan: 30},
	} {
		p, err := prune.Of(snap, snap.TakenAt, rule)
		if err != nil {
			t.Fatalf("plan %d: %v", at+1, err)
		}
		went, err := prune.Apply(snap, p)
		if err != nil {
			t.Fatalf("apply plan %d: %v", at+1, err)
		}
		if went != p.Count() {
			t.Errorf("plan %d chose %d and took %d out", at+1, p.Count(), went)
		}
	}
	if got := snap.Count(); got != 28-2-1-1 {
		t.Errorf("the snapshot holds %d entry(s), want 24", got)
	}
}

func TestPlanRefusals(t *testing.T) {
	snap := loaded(t)
	if _, err := prune.Of(nil, snap.TakenAt, prune.Rule{OlderThan: 1}); err == nil {
		t.Error("planning over nothing was accepted")
	}
	for name, rule := range map[string]prune.Rule{
		"nothing at all":  {},
		"a negative age":  {OlderThan: -1},
		"a negative size": {BiggerThan: -1},
		"a negative keep": {OlderThan: 1, KeepNewest: -1},
	} {
		_, err := prune.Of(snap, snap.TakenAt, rule)
		if err == nil {
			t.Errorf("a rule asking for %s was accepted", name)
			continue
		}
		if code := errs.CodeOf(err); code != errs.CodeUsage {
			t.Errorf("a rule asking for %s failed with code %q, want USAGE", name, code)
		}
	}
	if _, err := prune.Apply(nil, prune.Plan{}); err == nil {
		t.Error("applying a plan to nothing was accepted")
	}
}

func TestApplyAnEmptyPlan(t *testing.T) {
	snap := loaded(t)
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{OlderThan: 9999})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	if p.Count() != 0 {
		t.Fatalf("the plan chose %v, want nothing", p.Paths())
	}
	went, err := prune.Apply(snap, p)
	if err != nil {
		t.Fatalf("apply an empty plan: %v", err)
	}
	if went != 0 {
		t.Errorf("applying an empty plan took %d entry(s) out", went)
	}
	if got := snap.Count(); got != 28 {
		t.Errorf("the snapshot holds %d entry(s), want 28", got)
	}
}

func TestPlanNeverChoosesADirectory(t *testing.T) {
	snap := loaded(t)
	p, err := prune.Of(snap, snap.TakenAt, prune.Rule{Under: "internal"})
	if err != nil {
		t.Fatalf("work out a plan: %v", err)
	}
	for _, chosen := range p.Paths() {
		e, err := snap.Find(chosen)
		if err != nil {
			t.Fatalf("find %s: %v", chosen, err)
		}
		if !e.IsFile() {
			t.Errorf("the plan chose %s, which is a %s", chosen, e.Kind)
		}
	}
	if p.Count() != 4 {
		t.Errorf("the plan chose %v, want the four files under internal", p.Paths())
	}
}
