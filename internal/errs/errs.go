// Package errs is the one kind of failure the tool reports.
//
// Every failure carries a code, the tool turns that code into an exit status, and
// a failure may carry the failure underneath it. The code and the cause both have
// to survive being handed up through the layers, which is what Unwrap and Is are
// for.
package errs

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Code says what kind of failure this is.
type Code string

// The codes the tool knows.
const (
	// CodeUsage is a command line the tool cannot make sense of.
	CodeUsage Code = "USAGE"
	// CodeNotFound is something the caller named that is not there.
	CodeNotFound Code = "NOT_FOUND"
	// CodeBadManifest is a manifest the tool cannot read.
	CodeBadManifest Code = "BAD_MANIFEST"
	// CodeMismatch is a tree that does not agree with its manifest.
	CodeMismatch Code = "MISMATCH"
	// CodeIO is a file the tool could not read or write.
	CodeIO Code = "IO"
	// CodeInternal is a failure with no better code.
	CodeInternal Code = "INTERNAL"
)

// codes is every code, in the order the tool lists them.
var codes = []Code{CodeUsage, CodeNotFound, CodeBadManifest, CodeMismatch, CodeIO, CodeInternal}

// Codes hands back every code the tool knows.
func Codes() []Code {
	out := make([]Code, len(codes))
	copy(out, codes)
	return out
}

// Known reports whether the code is one the tool knows.
func Known(code Code) bool {
	for _, one := range codes {
		if one == code {
			return true
		}
	}
	return false
}

// exits maps a code to the status the tool leaves with.
var exits = map[Code]int{
	CodeUsage:       2,
	CodeNotFound:    3,
	CodeBadManifest: 4,
	CodeMismatch:    5,
	CodeIO:          6,
	CodeInternal:    1,
}

// Sentinels stand for a code on their own, so a caller can ask about a code
// without building a whole failure.
var (
	ErrUsage       = errors.New("the command line does not make sense")
	ErrNotFound    = errors.New("that is not on the books")
	ErrBadManifest = errors.New("that manifest cannot be read")
	ErrMismatch    = errors.New("the tree does not agree with its manifest")
	ErrIO          = errors.New("that file could not be read or written")
	ErrInternal    = errors.New("something went wrong inside the tool")
)

// sentinels ties each code to the error that stands for it.
var sentinels = map[Code]error{
	CodeUsage:       ErrUsage,
	CodeNotFound:    ErrNotFound,
	CodeBadManifest: ErrBadManifest,
	CodeMismatch:    ErrMismatch,
	CodeIO:          ErrIO,
	CodeInternal:    ErrInternal,
}

// Sentinel hands back the error that stands for a code.
func Sentinel(code Code) error {
	if e, ok := sentinels[code]; ok {
		return e
	}
	return ErrInternal
}

// Fault is one failure: a code, what happened, and possibly the failure
// underneath it.
type Fault struct {
	// Code says what kind of failure this is.
	Code Code
	// What is the sentence the tool prints.
	What string
	// Cause is the failure this one grew out of, or nil.
	Cause error
}

// Error prints the code, the sentence, and the failure underneath.
func (f Fault) Error() string {
	if f.Cause != nil {
		return fmt.Sprintf("%s: %s: %v", f.Code, f.What, f.Cause)
	}
	return fmt.Sprintf("%s: %s", f.Code, f.What)
}

// Unwrap hands back the failure this one grew out of.
func (f *Fault) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Cause
}

// Is answers whether this fault counts as the target.
//
// Two faults are the same kind when their codes match, and against anything else
// the target has to be the sentinel that stands for this fault's code.
func (f *Fault) Is(target error) bool {
	if f == nil || target == nil {
		return false
	}
	var other *Fault
	if errors.As(target, &other) {
		return other != nil && f.Code == other.Code
	}
	return target == sentinels[f.Code]
}

// New builds a failure with a code.
//
// The failure is handed back as a pointer, which is what puts Unwrap and Is in
// the method set the caller ends up holding.
func New(code Code, format string, args ...any) error {
	if !Known(code) {
		code = CodeInternal
	}
	return &Fault{Code: code, What: fmt.Sprintf(format, args...)}
}

// Wrap builds a failure that carries the failure underneath it.
//
// Like New, the failure is handed back as a pointer so the chain stays reachable.
func Wrap(code Code, cause error, format string, args ...any) error {
	if cause == nil {
		return New(code, format, args...)
	}
	if !Known(code) {
		code = CodeInternal
	}
	return &Fault{Code: code, What: fmt.Sprintf(format, args...), Cause: cause}
}

// CodeOf reads the code off a failure, walking the chain to find one.
func CodeOf(err error) Code {
	if err == nil {
		return ""
	}
	var f *Fault
	if errors.As(err, &f) && f != nil {
		return f.Code
	}
	for code, sentinel := range sentinels {
		if errors.Is(err, sentinel) {
			return code
		}
	}
	return CodeInternal
}

// ExitOf works out the status the tool should leave with.
func ExitOf(err error) int {
	if err == nil {
		return 0
	}
	if status, ok := exits[CodeOf(err)]; ok {
		return status
	}
	return 1
}

// SameKind reports whether two failures are the same kind.
func SameKind(a, b error) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return CodeOf(a) == CodeOf(b)
}

// Deepest walks to the bottom of a chain of failures.
func Deepest(err error) error {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err
		}
		err = next
	}
}

// Depth counts how many failures a chain holds.
func Depth(err error) int {
	n := 0
	for err != nil {
		n++
		err = errors.Unwrap(err)
	}
	return n
}

// Tally counts failures by code.
type Tally struct {
	counts map[Code]int
	order  []Code
}

// NewTally builds an empty tally.
func NewTally() *Tally {
	return &Tally{counts: map[Code]int{}}
}

// Add records one failure.
func (t *Tally) Add(err error) {
	if err == nil {
		return
	}
	code := CodeOf(err)
	if _, seen := t.counts[code]; !seen {
		t.order = append(t.order, code)
	}
	t.counts[code]++
}

// Count reads back how many failures carried a code.
func (t *Tally) Count(code Code) int {
	return t.counts[code]
}

// Kinds is how many distinct codes the tally holds.
func (t *Tally) Kinds() int {
	return len(t.counts)
}

// Total is how many failures the tally holds.
func (t *Tally) Total() int {
	n := 0
	for _, c := range t.counts {
		n += c
	}
	return n
}

// Lines lists the tally, the most common code first, then by code.
func (t *Tally) Lines() []string {
	kinds := make([]Code, 0, len(t.counts))
	for code := range t.counts {
		kinds = append(kinds, code)
	}
	sort.Slice(kinds, func(i, j int) bool {
		if t.counts[kinds[i]] != t.counts[kinds[j]] {
			return t.counts[kinds[i]] > t.counts[kinds[j]]
		}
		return kinds[i] < kinds[j]
	})
	out := make([]string, 0, len(kinds))
	for _, code := range kinds {
		out = append(out, fmt.Sprintf("%s %d", code, t.counts[code]))
	}
	return out
}

// Gather folds several failures into one, keeping the first code.
func Gather(what string, errs []error) error {
	kept := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			kept = append(kept, err)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	if len(kept) == 1 {
		return Wrap(CodeOf(kept[0]), kept[0], "%s", what)
	}
	parts := make([]string, 0, len(kept))
	for _, err := range kept {
		parts = append(parts, err.Error())
	}
	return Wrap(CodeOf(kept[0]), kept[0], "%s (%d failure(s): %s)",
		what, len(kept), strings.Join(parts, "; "))
}
