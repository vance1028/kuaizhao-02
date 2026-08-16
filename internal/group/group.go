// Package group gathers a snapshot's entries into buckets.
//
// A snapshot can be gathered by extension, by depth, or by the directory at the
// top of each path. Every bucket carries how many entries fell in it and how many
// bytes they add up to, and the buckets come back in a fixed order so two runs
// print the same thing.
package group

import (
	"fmt"
	"sort"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/tree"
)

// By says which way a snapshot is gathered.
type By string

// The ways a snapshot can be gathered.
const (
	// ByExt gathers by the extension of each name.
	ByExt By = "ext"
	// ByDepth gathers by how deep each path sits.
	ByDepth By = "depth"
	// ByTop gathers by the directory at the top of each path.
	ByTop By = "top"
	// ByKind gathers by whether each entry is a file or a directory.
	ByKind By = "kind"
)

// ways is every way a snapshot can be gathered.
var ways = []By{ByExt, ByDepth, ByTop, ByKind}

// Ways hands back every way a snapshot can be gathered.
func Ways() []By {
	out := make([]By, len(ways))
	copy(out, ways)
	return out
}

// KnownBy reports whether the way is one this package gathers by.
func KnownBy(by By) bool {
	for _, one := range ways {
		if one == by {
			return true
		}
	}
	return false
}

// Bucket is one group of entries.
type Bucket struct {
	// Key is what the entries in this bucket have in common.
	Key string
	// Count is how many entries fell in the bucket.
	Count int
	// Files is how many of them are plain files.
	Files int
	// Bytes is their sizes added up.
	Bytes int64
	// Newest is the latest modification time in the bucket.
	Newest string
	// Paths is the paths in the bucket, in listing order.
	Paths []string
}

// Result is one whole gathering.
type Result struct {
	// By says which way the snapshot was gathered.
	By By
	// Buckets is every bucket, the fullest first.
	Buckets []Bucket
	// Count is how many entries were gathered.
	Count int
	// Bytes is their sizes added up.
	Bytes int64
}

// Of gathers a snapshot.
func Of(t *tree.Tree, by By) (Result, error) {
	if t == nil {
		return Result{}, errs.New(errs.CodeUsage, "a gathering needs a snapshot")
	}
	if !KnownBy(by) {
		return Result{}, errs.New(errs.CodeUsage, "%q is not a way to gather a snapshot", by)
	}

	out := Result{By: by}
	holding := map[string]*Bucket{}
	var keys []string
	for _, e := range t.Entries() {
		key := keyOf(e, by)
		bucket, seen := holding[key]
		if !seen {
			bucket = &Bucket{Key: key}
			holding[key] = bucket
			keys = append(keys, key)
		}
		bucket.Count++
		if e.IsFile() {
			bucket.Files++
		}
		bucket.Bytes += e.Size
		bucket.Paths = append(bucket.Paths, e.Path)
		if stamp := model.Stamp(e.ModAt); stamp > bucket.Newest {
			bucket.Newest = stamp
		}
		out.Count++
		out.Bytes += e.Size
	}

	sort.Slice(keys, func(i, j int) bool {
		bi, bj := holding[keys[i]], holding[keys[j]]
		if bi.Count != bj.Count {
			return bi.Count > bj.Count
		}
		if bi.Bytes != bj.Bytes {
			return bi.Bytes > bj.Bytes
		}
		return keys[i] < keys[j]
	})
	for _, key := range keys {
		out.Buckets = append(out.Buckets, *holding[key])
	}
	return out, nil
}

// keyOf works out which bucket an entry falls in.
func keyOf(e model.Entry, by By) string {
	switch by {
	case ByExt:
		if ext := pathx.Ext(e.Path); ext != "" {
			return ext
		}
		return "(none)"
	case ByDepth:
		return fmt.Sprintf("%d", pathx.Depth(e.Path))
	case ByTop:
		if pathx.Depth(e.Path) == 1 {
			return "(root)"
		}
		return pathx.TopDir(e.Path)
	default:
		return string(e.Kind)
	}
}

// Keys lists the bucket keys in the order the gathering holds them.
func (r Result) Keys() []string {
	out := make([]string, 0, len(r.Buckets))
	for _, b := range r.Buckets {
		out = append(out, b.Key)
	}
	return out
}

// Find looks one bucket up.
func (r Result) Find(key string) (Bucket, error) {
	for _, b := range r.Buckets {
		if b.Key == key {
			return b, nil
		}
	}
	return Bucket{}, errs.New(errs.CodeNotFound, "no %s bucket is called %q", r.By, key)
}

// Fullest is the bucket with the most entries in it.
func (r Result) Fullest() (Bucket, error) {
	if len(r.Buckets) == 0 {
		return Bucket{}, errs.New(errs.CodeNotFound, "the gathering holds no buckets")
	}
	return r.Buckets[0], nil
}

// Hidden gathers just the entries with a dot on some part of their path.
func Hidden(t *tree.Tree) []model.Entry {
	if t == nil {
		return nil
	}
	return t.Select(func(e model.Entry) bool { return pathx.Hidden(e.Path) })
}

// Under gathers just the entries inside a directory.
func Under(t *tree.Tree, dir string) []model.Entry {
	if t == nil {
		return nil
	}
	return t.Select(func(e model.Entry) bool { return pathx.Under(e.Path, dir) })
}
