package diff_test

import (
	"testing"

	"kuaizhao/internal/diff"
	"kuaizhao/internal/model"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/tree"
)

func both(t *testing.T) (*tree.Tree, *tree.Tree) {
	t.Helper()
	last, err := seed.Last()
	if err != nil {
		t.Fatalf("build the older snapshot: %v", err)
	}
	fresh, err := seed.Fresh()
	if err != nil {
		t.Fatalf("build the fresh snapshot: %v", err)
	}
	return last, fresh
}

func TestCompareTheDemonstrationSnapshots(t *testing.T) {
	last, fresh := both(t)
	r, err := diff.Of(last, fresh)
	if err != nil {
		t.Fatalf("compare the snapshots: %v", err)
	}
	if r.OldCount != 22 || r.NewCount != 28 {
		t.Errorf("the comparison covered %d then %d entry(s), want 22 then 28",
			r.OldCount, r.NewCount)
	}
	for _, c := range []struct {
		change model.Change
		want   int
	}{
		{model.ChangeAdded, 8},
		{model.ChangeRemoved, 2},
		{model.ChangeContent, 5},
		{model.ChangeTouched, 12},
		{model.ChangeMoved, 1},
	} {
		if got := r.Count(c.change); got != c.want {
			t.Errorf("%s came out %d, want %d", c.change, got, c.want)
		}
	}
	if got := r.Total(); got != 28 {
		t.Errorf("the comparison holds %d difference(s), want 28", got)
	}
	if got := r.Same; got != 2 {
		t.Errorf("%d path(s) are unchanged, want 2", got)
	}
	if r.Quiet() {
		t.Error("two different snapshots are reported the same")
	}
	if got := r.Grew(); got != 6343980 {
		t.Errorf("the newer snapshot gained %d byte(s), want 6343980", got)
	}
}

func TestCompareReportsTheMove(t *testing.T) {
	last, fresh := both(t)
	r, err := diff.Of(last, fresh)
	if err != nil {
		t.Fatalf("compare the snapshots: %v", err)
	}
	moved := r.Paths(model.ChangeMoved)
	if len(moved) != 1 || moved[0] != "internal/gen.go" {
		t.Fatalf("the moves are %v, want [internal/gen.go]", moved)
	}
	for _, item := range r.Items {
		if item.Change != model.ChangeMoved {
			continue
		}
		if item.Was != "tools/gen.go" {
			t.Errorf("the move came from %q, want tools/gen.go", item.Was)
		}
		if item.Delta() != 0 {
			t.Errorf("the move changed the size by %d, want 0", item.Delta())
		}
	}
	// The two halves of the move must not also be reported as added and removed.
	for _, p := range r.Paths(model.ChangeAdded) {
		if p == "internal/gen.go" {
			t.Error("the move is also reported as an addition")
		}
	}
	for _, p := range r.Paths(model.ChangeRemoved) {
		if p == "tools/gen.go" {
			t.Error("the move is also reported as a removal")
		}
	}
}

func TestCompareListsTheRightPaths(t *testing.T) {
	last, fresh := both(t)
	r, err := diff.Of(last, fresh)
	if err != nil {
		t.Fatalf("compare the snapshots: %v", err)
	}
	wantAdded := []string{
		".github", "Makefile", "build", ".github/workflows", "build/kuaizhao",
		"build/report.tmp", ".github/workflows/ci.yml", "web/assets/icon.png",
	}
	got := r.Paths(model.ChangeAdded)
	if len(got) != len(wantAdded) {
		t.Fatalf("the additions are %v, want %v", got, wantAdded)
	}
	for i := range wantAdded {
		if got[i] != wantAdded[i] {
			t.Errorf("addition %d is %q, want %q", i+1, got[i], wantAdded[i])
		}
	}
	wantRemoved := []string{"tools", "docs/legacy.md"}
	got = r.Paths(model.ChangeRemoved)
	if len(got) != len(wantRemoved) {
		t.Fatalf("the removals are %v, want %v", got, wantRemoved)
	}
	for i := range wantRemoved {
		if got[i] != wantRemoved[i] {
			t.Errorf("removal %d is %q, want %q", i+1, got[i], wantRemoved[i])
		}
	}
	wantContent := []string{
		".gitignore", "README.md", "docs/guide.md",
		"cmd/kuaizhao/main.go", "internal/scan/scan.go",
	}
	got = r.Paths(model.ChangeContent)
	if len(got) != len(wantContent) {
		t.Fatalf("the content changes are %v, want %v", got, wantContent)
	}
	for i := range wantContent {
		if got[i] != wantContent[i] {
			t.Errorf("content change %d is %q, want %q", i+1, got[i], wantContent[i])
		}
	}
}

func TestCompareGroupsTheItemsByKind(t *testing.T) {
	last, fresh := both(t)
	r, err := diff.Of(last, fresh)
	if err != nil {
		t.Fatalf("compare the snapshots: %v", err)
	}
	order := []model.Change{}
	for _, item := range r.Items {
		if len(order) == 0 || order[len(order)-1] != item.Change {
			order = append(order, item.Change)
		}
	}
	want := []model.Change{
		model.ChangeAdded, model.ChangeRemoved, model.ChangeContent,
		model.ChangeTouched, model.ChangeMoved,
	}
	if len(order) != len(want) {
		t.Fatalf("the kinds came out %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Errorf("kind %d is %q, want %q", i+1, order[i], want[i])
		}
	}
	wantLines := []string{"added 8", "removed 2", "content 5", "touched 12", "moved 1"}
	lines := r.Lines()
	if len(lines) != len(wantLines) {
		t.Fatalf("the tally reads %v, want %v", lines, wantLines)
	}
	for i := range wantLines {
		if lines[i] != wantLines[i] {
			t.Errorf("tally line %d is %q, want %q", i+1, lines[i], wantLines[i])
		}
	}
}

func TestCompareASnapshotWithItself(t *testing.T) {
	_, fresh := both(t)
	r, err := diff.Of(fresh, fresh)
	if err != nil {
		t.Fatalf("compare a snapshot with itself: %v", err)
	}
	if !r.Quiet() {
		t.Errorf("a snapshot compared with itself gave %d difference(s)", r.Total())
	}
	if r.Same != 28 {
		t.Errorf("%d path(s) are unchanged, want 28", r.Same)
	}
	if r.Grew() != 0 {
		t.Errorf("a snapshot compared with itself grew by %d byte(s)", r.Grew())
	}
}

func TestCompareRefusals(t *testing.T) {
	_, fresh := both(t)
	if _, err := diff.Of(nil, fresh); err == nil {
		t.Error("comparing nothing with a snapshot was accepted")
	}
	if _, err := diff.Of(fresh, nil); err == nil {
		t.Error("comparing a snapshot with nothing was accepted")
	}
}

func TestCompareAnEmptySnapshot(t *testing.T) {
	_, fresh := both(t)
	empty := tree.New("demo", model.At(2026, 8, 9, 15, 0))
	r, err := diff.Of(empty, fresh)
	if err != nil {
		t.Fatalf("compare an empty snapshot with a full one: %v", err)
	}
	if got := r.Count(model.ChangeAdded); got != 28 {
		t.Errorf("%d path(s) are new, want 28", got)
	}
	if got := r.Count(model.ChangeRemoved); got != 0 {
		t.Errorf("%d path(s) went, want 0", got)
	}
	if got := r.Grew(); got != 6448040 {
		t.Errorf("the comparison grew by %d byte(s), want 6448040", got)
	}

	r, err = diff.Of(fresh, empty)
	if err != nil {
		t.Fatalf("compare a full snapshot with an empty one: %v", err)
	}
	if got := r.Count(model.ChangeRemoved); got != 28 {
		t.Errorf("%d path(s) went, want 28", got)
	}
}
