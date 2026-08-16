package errs_test

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"kuaizhao/internal/errs"
)

// TestChainCarriesTheCodeAndTheCause is the plain statement of what a failure
// promises: the code and the failure underneath it both survive being handed up,
// so errors.Is, errors.As and errors.Unwrap all reach them.
func TestChainCarriesTheCodeAndTheCause(t *testing.T) {
	deep := os.ErrNotExist
	err := errs.Wrap(errs.CodeNotFound, deep, "read %s", "snap.txt")

	if !errors.Is(err, errs.ErrNotFound) {
		t.Error("errors.Is does not recognise the failure by its own code's sentinel: " +
			"the sentinel test lives on the failure's Is method, and a value that does not " +
			"carry that method in its method set can never be asked")
	}
	if !errors.Is(err, deep) {
		t.Error("errors.Is does not reach the failure underneath: " +
			"walking the chain needs the failure's Unwrap method")
	}
	if got := errors.Unwrap(err); got != deep {
		t.Errorf("errors.Unwrap gave %v, want %v", got, deep)
	}
	var fault *errs.Fault
	if !errors.As(err, &fault) {
		t.Fatal("errors.As cannot take a *Fault out of the failure")
	}
	if fault.Code != errs.CodeNotFound {
		t.Errorf("the fault carries code %q, want %q", fault.Code, errs.CodeNotFound)
	}
}

func TestChainOfEveryCode(t *testing.T) {
	for _, code := range errs.Codes() {
		err := errs.New(code, "something about %s", code)
		if got := errs.CodeOf(err); got != code {
			t.Errorf("CodeOf a %s failure gave %q", code, got)
		}
		if !errors.Is(err, errs.Sentinel(code)) {
			t.Errorf("a %s failure is not recognised by its own sentinel", code)
		}
		for _, other := range errs.Codes() {
			if other == code {
				continue
			}
			if errors.Is(err, errs.Sentinel(other)) {
				t.Errorf("a %s failure is recognised as a %s one", code, other)
			}
		}
	}
}

func TestChainExitCodes(t *testing.T) {
	for _, c := range []struct {
		code errs.Code
		want int
	}{
		{errs.CodeUsage, 2},
		{errs.CodeNotFound, 3},
		{errs.CodeBadManifest, 4},
		{errs.CodeMismatch, 5},
		{errs.CodeIO, 6},
		{errs.CodeInternal, 1},
	} {
		if got := errs.ExitOf(errs.New(c.code, "x")); got != c.want {
			t.Errorf("a %s failure leaves with status %d, want %d", c.code, got, c.want)
		}
		wrapped := errs.Wrap(c.code, os.ErrPermission, "while doing something")
		if got := errs.ExitOf(wrapped); got != c.want {
			t.Errorf("a wrapped %s failure leaves with status %d, want %d", c.code, got, c.want)
		}
	}
	if got := errs.ExitOf(nil); got != 0 {
		t.Errorf("no failure leaves with status %d, want 0", got)
	}
}

func TestChainThroughSeveralLayers(t *testing.T) {
	bottom := errors.New("the disk said no")
	middle := errs.Wrap(errs.CodeIO, bottom, "write %s", "snap.txt.tmp")
	top := errs.Wrap(errs.CodeIO, middle, "save %s", "snap.txt")

	if got := errs.Depth(top); got != 3 {
		t.Errorf("the chain holds %d failure(s), want 3", got)
	}
	if got := errs.Deepest(top); got != bottom {
		t.Errorf("the bottom of the chain is %v, want %v", got, bottom)
	}
	if !errors.Is(top, bottom) {
		t.Error("the bottom of the chain is not reachable from the top")
	}
	if got := errs.CodeOf(top); got != errs.CodeIO {
		t.Errorf("the chain carries code %q, want IO", got)
	}
}

func TestChainSameKind(t *testing.T) {
	a := errs.New(errs.CodeMismatch, "one")
	b := errs.Wrap(errs.CodeMismatch, os.ErrClosed, "another")
	c := errs.New(errs.CodeIO, "a third")

	if !errs.SameKind(a, b) {
		t.Error("two MISMATCH failures are not reported the same kind")
	}
	if errs.SameKind(a, c) {
		t.Error("a MISMATCH failure and an IO one are reported the same kind")
	}
	if !errors.Is(a, b) {
		t.Error("errors.Is does not match two failures that carry the same code")
	}
	if errors.Is(a, c) {
		t.Error("errors.Is matches two failures that carry different codes")
	}
}

func TestChainTally(t *testing.T) {
	tally := errs.NewTally()
	for i := 0; i < 5; i++ {
		tally.Add(errs.New(errs.CodeMismatch, "mismatch %d", i))
	}
	for i := 0; i < 2; i++ {
		tally.Add(errs.Wrap(errs.CodeIO, os.ErrClosed, "io %d", i))
	}
	tally.Add(errs.New(errs.CodeNotFound, "missing"))
	tally.Add(nil)

	if got := tally.Total(); got != 8 {
		t.Errorf("the tally holds %d failure(s), want 8", got)
	}
	if got := tally.Kinds(); got != 3 {
		t.Errorf("the tally holds %d kind(s), want 3", got)
	}
	if got := tally.Count(errs.CodeMismatch); got != 5 {
		t.Errorf("the tally counted %d MISMATCH failure(s), want 5", got)
	}
	want := []string{"MISMATCH 5", "IO 2", "NOT_FOUND 1"}
	got := tally.Lines()
	if len(got) != len(want) {
		t.Fatalf("the tally reads %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d is %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestChainGather(t *testing.T) {
	folded := errs.Gather("check the snapshot over", []error{
		nil,
		errs.New(errs.CodeBadManifest, "line 3 has 4 field(s)"),
		errs.New(errs.CodeBadManifest, "line 9 has 6 field(s)"),
		nil,
	})
	if folded == nil {
		t.Fatal("folding two failures gave nothing")
	}
	if got := errs.CodeOf(folded); got != errs.CodeBadManifest {
		t.Errorf("the folded failure carries code %q, want BAD_MANIFEST", got)
	}
	if !errors.Is(folded, errs.ErrBadManifest) {
		t.Error("the folded failure is not recognised by the BAD_MANIFEST sentinel")
	}
	if got := errs.ExitOf(folded); got != 4 {
		t.Errorf("the folded failure leaves with status %d, want 4", got)
	}
	if errs.Gather("nothing at all", []error{nil, nil}) != nil {
		t.Error("folding nothing gave a failure")
	}
}

func TestChainWrapOfNothing(t *testing.T) {
	err := errs.Wrap(errs.CodeUsage, nil, "a bare %s", "usage failure")
	if errors.Unwrap(err) != nil {
		t.Error("wrapping nothing left something underneath")
	}
	if !errors.Is(err, errs.ErrUsage) {
		t.Error("wrapping nothing lost the code")
	}
	if got := err.Error(); got != "USAGE: a bare usage failure" {
		t.Errorf("the failure reads %q", got)
	}
}

func TestChainMessage(t *testing.T) {
	err := errs.Wrap(errs.CodeIO, os.ErrClosed, "close %s", "snap.txt.tmp")
	want := fmt.Sprintf("IO: close snap.txt.tmp: %v", os.ErrClosed)
	if got := err.Error(); got != want {
		t.Errorf("the failure reads %q, want %q", got, want)
	}
}

func TestChainOfAnUnknownCode(t *testing.T) {
	err := errs.New(errs.Code("NONSENSE"), "x")
	if got := errs.CodeOf(err); got != errs.CodeInternal {
		t.Errorf("an unknown code became %q, want INTERNAL", got)
	}
	if got := errs.ExitOf(err); got != 1 {
		t.Errorf("an unknown code leaves with status %d, want 1", got)
	}
}

func TestChainOfAPlainError(t *testing.T) {
	plain := errors.New("just an error")
	if got := errs.CodeOf(plain); got != errs.CodeInternal {
		t.Errorf("a plain error carries code %q, want INTERNAL", got)
	}
	if got := errs.ExitOf(plain); got != 1 {
		t.Errorf("a plain error leaves with status %d, want 1", got)
	}
	if got := errs.Depth(plain); got != 1 {
		t.Errorf("a plain error is a chain of %d, want 1", got)
	}
}

func TestChainOverManyWraps(t *testing.T) {
	// Twelve layers, so a chain that cannot be walked cannot pass on a short case.
	err := error(os.ErrNotExist)
	for i := 0; i < 12; i++ {
		err = errs.Wrap(errs.CodeNotFound, err, "layer %d", i)
	}
	if got := errs.Depth(err); got != 13 {
		t.Errorf("the chain holds %d failure(s), want 13", got)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Error("the bottom of a twelve layer chain is not reachable")
	}
	if got := errs.ExitOf(err); got != 3 {
		t.Errorf("the chain leaves with status %d, want 3", got)
	}
}
