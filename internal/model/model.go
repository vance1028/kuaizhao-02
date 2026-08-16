// Package model is the vocabulary the whole tool shares: what an entry in a
// snapshot is, when it was last touched, and how a size or an instant is printed.
package model

import (
	"fmt"
	"time"
)

// Beijing is the zone the tool reads and prints instants in.
var Beijing = time.FixedZone("CST", 8*60*60)

// At builds an instant in the tool's zone.
func At(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, Beijing)
}

// Stamp prints an instant the way every listing prints it.
func Stamp(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.In(Beijing).Format("2006-01-02 15:04")
}

// DayLabel prints just the day an instant falls on.
func DayLabel(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.In(Beijing).Format("2006-01-02")
}

// Kind says whether an entry is a file or a directory.
type Kind string

// The kinds a snapshot holds.
const (
	// KindFile is a plain file.
	KindFile Kind = "file"
	// KindDir is a directory.
	KindDir Kind = "dir"
)

// KnownKind reports whether the kind is one a snapshot holds.
func KnownKind(k Kind) bool {
	return k == KindFile || k == KindDir
}

// Entry is one path in a snapshot.
type Entry struct {
	// Path is the slash separated path, relative to the root of the snapshot.
	Path string
	// Kind says whether this is a file or a directory.
	Kind Kind
	// Size is the file's size in bytes; a directory's size is zero.
	Size int64
	// ModAt is when the path was last written.
	ModAt time.Time
	// Digest is the fingerprint of a file's contents, empty for a directory.
	Digest string
}

// IsFile reports whether the entry is a plain file.
func (e Entry) IsFile() bool {
	return e.Kind == KindFile
}

// Fit reports whether the entry is filled in well enough to record.
func (e Entry) Fit() error {
	if e.Path == "" {
		return fmt.Errorf("an entry with no path")
	}
	if !KnownKind(e.Kind) {
		return fmt.Errorf("entry %s has kind %q", e.Path, e.Kind)
	}
	if e.Size < 0 {
		return fmt.Errorf("entry %s has size %d", e.Path, e.Size)
	}
	if e.Kind == KindDir && e.Size != 0 {
		return fmt.Errorf("directory %s has size %d, want 0", e.Path, e.Size)
	}
	if e.Kind == KindFile && e.Digest == "" {
		return fmt.Errorf("file %s carries no digest", e.Path)
	}
	if e.Kind == KindDir && e.Digest != "" {
		return fmt.Errorf("directory %s carries a digest", e.Path)
	}
	if e.ModAt.IsZero() {
		return fmt.Errorf("entry %s has no modification time", e.Path)
	}
	return nil
}

// Size units, so a byte count reads the way people read it.
const (
	kib = 1024
	mib = 1024 * kib
)

// SizeLabel prints a byte count short.
func SizeLabel(n int64) string {
	switch {
	case n < 0:
		return "-"
	case n < kib:
		return fmt.Sprintf("%dB", n)
	case n < mib:
		return fmt.Sprintf("%.1fK", float64(n)/kib)
	default:
		return fmt.Sprintf("%.1fM", float64(n)/mib)
	}
}

// Age is how long ago an instant was, rounded down to whole days.
func Age(now, then time.Time) int {
	if then.IsZero() || now.Before(then) {
		return 0
	}
	return int(now.Sub(then).Hours() / 24)
}

// AgeLabel prints an age in days.
func AgeLabel(days int) string {
	if days <= 0 {
		return "今天"
	}
	return fmt.Sprintf("%d天", days)
}

// Change says how one entry differs from another.
type Change string

// The kinds of change a comparison reports.
const (
	// ChangeAdded is a path only the newer snapshot holds.
	ChangeAdded Change = "added"
	// ChangeRemoved is a path only the older snapshot holds.
	ChangeRemoved Change = "removed"
	// ChangeContent is a path both hold, with different contents.
	ChangeContent Change = "content"
	// ChangeTouched is a path both hold, with the same contents but a different
	// modification time.
	ChangeTouched Change = "touched"
	// ChangeMoved is one file's contents that sit at a different path now.
	ChangeMoved Change = "moved"
)

// changes is every change, in the order a report lists them.
var changes = []Change{ChangeAdded, ChangeRemoved, ChangeContent, ChangeTouched, ChangeMoved}

// Changes hands back every change a comparison can report.
func Changes() []Change {
	out := make([]Change, len(changes))
	copy(out, changes)
	return out
}

// Finding is one thing a check noticed.
type Finding struct {
	// Path is what the check was looking at.
	Path string
	// Why is the sentence the tool prints.
	Why string
	// Err is the failure that stands for this finding.
	Err error
}
