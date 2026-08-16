// Package scan walks a real directory and writes down what it finds.
//
// The walk records one entry per path, relative to the root and in the tool's own
// path shape, and it asks the rule set about every path so an ignored directory is
// never walked into.
package scan

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kuaizhao/internal/digest"
	"kuaizhao/internal/errs"
	"kuaizhao/internal/match"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/tree"
)

// Options says how a walk should behave.
type Options struct {
	// Ignore is the rule set the walk asks about every path.
	Ignore *match.Set
	// Fingerprint says whether file contents should be fingerprinted.
	Fingerprint bool
	// TakenAt is what the snapshot records as its own timestamp.
	TakenAt time.Time
	// MaxDepth stops the walk below a depth; zero means no limit.
	MaxDepth int
}

// Result is what one walk produced.
type Result struct {
	// Tree is the snapshot the walk built.
	Tree *tree.Tree
	// Skipped is how many paths the rule set covered.
	Skipped int
	// SkippedDirs is how many directories the walk never went into.
	SkippedDirs int
	// Deep is how many paths sat below the depth limit.
	Deep int
	// Unreadable is the paths the walk could not read.
	Unreadable []string
}

// Walk records what is under a root.
func Walk(root string, opts Options) (Result, error) {
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return Result{}, errs.Wrap(errs.CodeNotFound, err, "walk %s", root)
		}
		return Result{}, errs.Wrap(errs.CodeIO, err, "walk %s", root)
	}
	if !info.IsDir() {
		return Result{}, errs.New(errs.CodeUsage, "%s is not a directory", root)
	}

	takenAt := opts.TakenAt
	if takenAt.IsZero() {
		takenAt = time.Now().In(model.Beijing)
	}
	out := Result{Tree: tree.New(pathx.Norm(filepath.ToSlash(root)), takenAt)}

	walkErr := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			out.Unreadable = append(out.Unreadable, filepath.ToSlash(name))
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, rerr := filepath.Rel(root, name)
		if rerr != nil {
			out.Unreadable = append(out.Unreadable, filepath.ToSlash(name))
			return nil
		}
		p := pathx.Norm(filepath.ToSlash(rel))
		if p == "." {
			return nil
		}
		if opts.Ignore.Ignores(p) {
			out.Skipped++
			if d.IsDir() {
				out.SkippedDirs++
				return fs.SkipDir
			}
			return nil
		}
		if opts.MaxDepth > 0 && pathx.Depth(p) > opts.MaxDepth {
			out.Deep++
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		stat, serr := d.Info()
		if serr != nil {
			out.Unreadable = append(out.Unreadable, p)
			return nil
		}
		e := model.Entry{Path: p, ModAt: stat.ModTime().In(model.Beijing)}
		if d.IsDir() {
			e.Kind = model.KindDir
		} else {
			e.Kind = model.KindFile
			e.Size = stat.Size()
			e.Digest = "-"
			if opts.Fingerprint {
				print, derr := digest.OfFile(name)
				if derr != nil {
					out.Unreadable = append(out.Unreadable, p)
					return nil
				}
				e.Digest = print
			}
		}
		if perr := out.Tree.Put(e); perr != nil {
			out.Unreadable = append(out.Unreadable, p)
		}
		return nil
	})
	if walkErr != nil {
		return Result{}, errs.Wrap(errs.CodeIO, walkErr, "walk %s", root)
	}
	sort.Strings(out.Unreadable)
	return out, nil
}

// RulesFrom reads a rule set out of a text, one rule per line.
func RulesFrom(text string) (*match.Set, error) {
	return match.NewSet(strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n"))
}

// RulesFile reads a rule set out of a file; a file that is not there means no
// rules at all.
func RulesFile(path string) (*match.Set, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return match.NewSet(nil)
		}
		return nil, errs.Wrap(errs.CodeIO, err, "read the rules in %s", path)
	}
	return RulesFrom(string(data))
}
