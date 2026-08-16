package model_test

import (
	"testing"
	"time"

	"kuaizhao/internal/model"
)

func TestZoneAndStamps(t *testing.T) {
	at := model.At(2026, time.August, 16, 15, 0)
	if got := model.Stamp(at); got != "2026-08-16 15:00" {
		t.Errorf("Stamp = %q", got)
	}
	if got := model.DayLabel(at); got != "2026-08-16" {
		t.Errorf("DayLabel = %q", got)
	}
	if got := model.Stamp(time.Time{}); got != "-" {
		t.Errorf("Stamp of nothing = %q, want -", got)
	}
	if _, offset := at.Zone(); offset != 8*60*60 {
		t.Errorf("the zone is %d seconds off UTC, want 28800", offset)
	}
}

func TestSizeLabels(t *testing.T) {
	for _, c := range []struct {
		n    int64
		want string
	}{
		{0, "0B"},
		{60, "60B"},
		{1023, "1023B"},
		{1024, "1.0K"},
		{2400, "2.3K"},
		{45000, "43.9K"},
		{6291456, "6.0M"},
		{-1, "-"},
	} {
		if got := model.SizeLabel(c.n); got != c.want {
			t.Errorf("SizeLabel(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestAges(t *testing.T) {
	now := model.At(2026, time.August, 16, 15, 0)
	for _, c := range []struct {
		then time.Time
		want int
	}{
		{model.At(2026, time.August, 16, 14, 0), 0},
		{model.At(2026, time.August, 14, 9, 10), 2},
		{model.At(2026, time.August, 10, 9, 0), 6},
		{model.At(2026, time.July, 2, 10, 0), 45},
		{model.At(2026, time.August, 20, 9, 0), 0},
	} {
		if got := model.Age(now, c.then); got != c.want {
			t.Errorf("Age of %s = %d, want %d", model.Stamp(c.then), got, c.want)
		}
	}
	if got := model.AgeLabel(0); got != "今天" {
		t.Errorf("AgeLabel(0) = %q", got)
	}
	if got := model.AgeLabel(45); got != "45天" {
		t.Errorf("AgeLabel(45) = %q", got)
	}
}

func TestEntryFit(t *testing.T) {
	good := model.Entry{
		Path: "docs/a.md", Kind: model.KindFile, Size: 10,
		ModAt: model.At(2026, time.August, 16, 9, 0), Digest: "0a6bfde48eec",
	}
	if err := good.Fit(); err != nil {
		t.Errorf("a good file does not check out: %v", err)
	}
	if !good.IsFile() {
		t.Error("a file does not report itself a file")
	}

	dir := model.Entry{Path: "docs", Kind: model.KindDir, ModAt: good.ModAt}
	if err := dir.Fit(); err != nil {
		t.Errorf("a good directory does not check out: %v", err)
	}

	for name, bad := range map[string]model.Entry{
		"no path":        {Kind: model.KindFile, Size: 1, ModAt: good.ModAt, Digest: "x"},
		"unknown kind":   {Path: "a", Kind: model.Kind("link"), ModAt: good.ModAt},
		"negative size":  {Path: "a", Kind: model.KindFile, Size: -1, ModAt: good.ModAt, Digest: "x"},
		"sized dir":      {Path: "a", Kind: model.KindDir, Size: 5, ModAt: good.ModAt},
		"file no digest": {Path: "a", Kind: model.KindFile, Size: 5, ModAt: good.ModAt},
		"dir digest":     {Path: "a", Kind: model.KindDir, ModAt: good.ModAt, Digest: "x"},
		"no time":        {Path: "a", Kind: model.KindFile, Size: 5, Digest: "x"},
	} {
		if err := bad.Fit(); err == nil {
			t.Errorf("an entry with %s was accepted", name)
		}
	}
}

func TestKindsAndChanges(t *testing.T) {
	if !model.KnownKind(model.KindFile) || !model.KnownKind(model.KindDir) {
		t.Error("a known kind is not recognised")
	}
	if model.KnownKind(model.Kind("link")) {
		t.Error("an unknown kind is recognised")
	}
	want := []model.Change{
		model.ChangeAdded, model.ChangeRemoved, model.ChangeContent,
		model.ChangeTouched, model.ChangeMoved,
	}
	got := model.Changes()
	if len(got) != len(want) {
		t.Fatalf("Changes gave %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d is %q, want %q", i+1, got[i], want[i])
		}
	}
	got[0] = model.Change("nonsense")
	if model.Changes()[0] != model.ChangeAdded {
		t.Error("changing the list handed back changed the list itself")
	}
}
