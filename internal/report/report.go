// Package report is what the tool prints about a snapshot as a whole, and what a
// check of a snapshot against a manifest found.
package report

import (
	"fmt"
	"sort"
	"time"

	"kuaizhao/internal/diff"
	"kuaizhao/internal/digest"
	"kuaizhao/internal/errs"
	"kuaizhao/internal/group"
	"kuaizhao/internal/manifest"
	"kuaizhao/internal/match"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/tree"
)

// Overview is the shape of one snapshot.
type Overview struct {
	// Root is the name the snapshot was taken under.
	Root string
	// TakenAt is when the snapshot was taken.
	TakenAt time.Time
	// Count, Files and Dirs are how much the snapshot holds.
	Count int
	// Files is how many plain files the snapshot holds.
	Files int
	// Dirs is how many directories the snapshot holds.
	Dirs int
	// Bytes is the files' sizes added up.
	Bytes int64
	// Deepest is the greatest depth in the snapshot.
	Deepest int
	// Hidden is how many entries have a dot on some part of their path.
	Hidden int
	// Exts is how many distinct extensions the snapshot holds.
	Exts int
	// Tops is how many top level names the snapshot holds.
	Tops int
	// Duplicated is how many fingerprints more than one file carries.
	Duplicated int
	// Copies is how many files carry a shared fingerprint.
	Copies int
	// Newest and Oldest are the modification times at each end.
	Newest time.Time
	// Oldest is the earliest modification time in the snapshot.
	Oldest time.Time
	// Sum is one fingerprint over the whole snapshot.
	Sum string
}

// Of works out the shape of a snapshot.
func Of(t *tree.Tree) (Overview, error) {
	if t == nil {
		return Overview{}, errs.New(errs.CodeUsage, "an overview needs a snapshot")
	}
	out := Overview{
		Root:    t.Root,
		TakenAt: t.TakenAt,
		Count:   t.Count(),
		Files:   t.Files(),
		Dirs:    t.Dirs(),
		Bytes:   t.Bytes(),
		Deepest: t.Deepest(),
		Hidden:  len(group.Hidden(t)),
		Newest:  t.Newest(),
		Oldest:  t.Oldest(),
	}

	byExt, err := group.Of(t, group.ByExt)
	if err != nil {
		return Overview{}, err
	}
	out.Exts = len(byExt.Buckets)
	byTop, err := group.Of(t, group.ByTop)
	if err != nil {
		return Overview{}, err
	}
	out.Tops = len(byTop.Buckets)

	dupes := t.Duplicated()
	out.Duplicated = len(dupes)
	for _, paths := range dupes {
		out.Copies += len(paths)
	}
	out.Sum = Sum(t)
	return out, nil
}

// Sum folds a whole snapshot into one fingerprint.
func Sum(t *tree.Tree) string {
	if t == nil {
		return ""
	}
	lines := make([]string, 0, t.Count())
	for _, e := range t.Entries() {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%d\t%s", e.Kind, e.Path, e.Size, e.Digest))
	}
	return digest.Sum(lines)
}

// Big lists the largest files, the biggest first.
func Big(t *tree.Tree, most int) ([]model.Entry, error) {
	if t == nil {
		return nil, errs.New(errs.CodeUsage, "a listing needs a snapshot")
	}
	if most <= 0 {
		return nil, errs.New(errs.CodeUsage, "a listing of %d file(s) is not a listing", most)
	}
	files := t.Select(func(e model.Entry) bool { return e.IsFile() })
	sort.Slice(files, func(i, j int) bool {
		if files[i].Size != files[j].Size {
			return files[i].Size > files[j].Size
		}
		return files[i].Path < files[j].Path
	})
	if len(files) > most {
		files = files[:most]
	}
	return files, nil
}

// Old lists the files not written for the longest, the oldest first.
func Old(t *tree.Tree, most int) ([]model.Entry, error) {
	if t == nil {
		return nil, errs.New(errs.CodeUsage, "a listing needs a snapshot")
	}
	if most <= 0 {
		return nil, errs.New(errs.CodeUsage, "a listing of %d file(s) is not a listing", most)
	}
	files := t.Select(func(e model.Entry) bool { return e.IsFile() })
	sort.Slice(files, func(i, j int) bool {
		if !files[i].ModAt.Equal(files[j].ModAt) {
			return files[i].ModAt.Before(files[j].ModAt)
		}
		return files[i].Path < files[j].Path
	})
	if len(files) > most {
		files = files[:most]
	}
	return files, nil
}

// Copy is one set of files that carry the same fingerprint.
type Copy struct {
	// Digest is the fingerprint they share.
	Digest string
	// Paths is the paths that carry it, in listing order.
	Paths []string
	// Size is how big each of them is.
	Size int64
}

// Dupes lists the sets of files that carry the same fingerprint, the largest set
// first, then by fingerprint.
func Dupes(t *tree.Tree) ([]Copy, error) {
	if t == nil {
		return nil, errs.New(errs.CodeUsage, "a listing needs a snapshot")
	}
	sizes := map[string]int64{}
	for _, e := range t.Entries() {
		if e.IsFile() {
			sizes[e.Digest] = e.Size
		}
	}
	out := make([]Copy, 0)
	for print, paths := range t.Duplicated() {
		out = append(out, Copy{Digest: print, Paths: pathx.Sort(paths), Size: sizes[print]})
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].Paths) != len(out[j].Paths) {
			return len(out[i].Paths) > len(out[j].Paths)
		}
		return out[i].Digest < out[j].Digest
	})
	return out, nil
}

// Check is what a check of a snapshot against a manifest found.
type Check struct {
	// Looked is how many entries the check looked at.
	Looked int
	// Clean is how many of them agreed with the manifest.
	Clean int
	// Findings is everything the check noticed, in listing order.
	Findings []model.Finding
	// Tally counts the findings by code.
	Tally *errs.Tally
}

// Ok reports whether the check found nothing.
func (c Check) Ok() bool {
	return len(c.Findings) == 0
}

// Verify checks a snapshot against the manifest it should agree with.
func Verify(said *manifest.Manifest, actual *tree.Tree) (Check, error) {
	if actual == nil {
		return Check{}, errs.New(errs.CodeUsage, "a check needs a snapshot to look at")
	}
	out := Check{Tally: errs.NewTally()}
	wanted, err := said.Tree()
	if err != nil {
		return Check{}, err
	}

	for _, e := range wanted.Entries() {
		out.Looked++
		now, ferr := actual.Find(e.Path)
		if ferr != nil {
			out.Findings = append(out.Findings, note(e.Path,
				fmt.Sprintf("清单里有 %s，实际树里没有", e.Path),
				errs.Wrap(errs.CodeMismatch, ferr, "%s is in the manifest only", e.Path)))
			continue
		}
		switch {
		case now.Kind != e.Kind:
			out.Findings = append(out.Findings, note(e.Path,
				fmt.Sprintf("%s 清单记 %s，实际是 %s", e.Path, e.Kind, now.Kind),
				errs.New(errs.CodeMismatch, "%s changed kind", e.Path)))
		case now.Size != e.Size:
			out.Findings = append(out.Findings, note(e.Path,
				fmt.Sprintf("%s 清单记 %s，实际 %s", e.Path,
					model.SizeLabel(e.Size), model.SizeLabel(now.Size)),
				errs.New(errs.CodeMismatch, "%s changed size", e.Path)))
		case now.Digest != e.Digest:
			out.Findings = append(out.Findings, note(e.Path,
				fmt.Sprintf("%s 指纹从 %s 变成 %s", e.Path, e.Digest, now.Digest),
				errs.New(errs.CodeMismatch, "%s changed contents", e.Path)))
		default:
			out.Clean++
		}
	}
	for _, e := range actual.Entries() {
		if !wanted.Has(e.Path) {
			out.Findings = append(out.Findings, note(e.Path,
				fmt.Sprintf("实际树里有 %s，清单里没有", e.Path),
				errs.New(errs.CodeMismatch, "%s is in the tree only", e.Path)))
		}
	}
	for _, f := range out.Findings {
		out.Tally.Add(f.Err)
	}
	return out, nil
}

// note builds one finding.
func note(path, why string, err error) model.Finding {
	return model.Finding{Path: path, Why: why, Err: err}
}

// Board is one line per way of gathering a snapshot.
type Board struct {
	// Rows is one row per way, in the order this package gathers by.
	Rows []Row
}

// Row is one way of gathering, and how it came out.
type Row struct {
	// By says which way this row gathered by.
	By group.By
	// Buckets is how many buckets it produced.
	Buckets int
	// Fullest is the key of the fullest bucket.
	Fullest string
	// Most is how many entries fell in the fullest bucket.
	Most int
}

// Buckets gathers a snapshot every way and reports how each came out.
func Buckets(t *tree.Tree) (Board, error) {
	if t == nil {
		return Board{}, errs.New(errs.CodeUsage, "a board needs a snapshot")
	}
	out := Board{}
	for _, by := range group.Ways() {
		result, err := group.Of(t, by)
		if err != nil {
			return Board{}, err
		}
		row := Row{By: by, Buckets: len(result.Buckets)}
		if fullest, err := result.Fullest(); err == nil {
			row.Fullest, row.Most = fullest.Key, fullest.Count
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// Covered is what a rule set had to say about a snapshot.
type Covered struct {
	// Rules is how many rules the set holds.
	Rules int
	// Looked is how many paths the set was asked about.
	Looked int
	// Ignored is the paths the set covered, in listing order.
	Ignored []string
	// Kept is how many paths the set left alone.
	Kept int
	// Busiest lists the rules that had the last word, the busiest first.
	Busiest []string
	// Counts is how many paths each rule had the last word on.
	Counts map[string]int
}

// Cover asks a rule set about every path in a snapshot.
func Cover(t *tree.Tree, set *match.Set) (Covered, error) {
	if t == nil {
		return Covered{}, errs.New(errs.CodeUsage, "a cover needs a snapshot")
	}
	paths := t.Paths()
	out := Covered{Rules: set.Len(), Looked: len(paths)}
	for _, p := range paths {
		if set.Ignores(p) {
			out.Ignored = append(out.Ignored, p)
			continue
		}
		out.Kept++
	}
	out.Counts = set.Counts(paths)
	out.Busiest = set.Busiest(paths)
	return out, nil
}

// Compare compares two snapshots and folds the result into a line.
func Compare(old, fresh *tree.Tree) (diff.Report, error) {
	return diff.Of(old, fresh)
}
