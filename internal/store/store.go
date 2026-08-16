// Package store keeps manifests on disk.
//
// A manifest is written by way of a temporary file next to the destination and a
// rename, so a reader never sees a half written manifest. The temporary file is
// closed exactly once, on the line that finishes writing it: that close is the one
// whose failure means the manifest is not safe to rename, so it is checked there
// and nowhere else. Closing the same file a second time cannot report anything
// useful about the manifest, only that it was already closed, and letting that
// second report reach the caller turns every successful save into a failure.
package store

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/manifest"
	"kuaizhao/internal/tree"
)

// Suffix is what a temporary manifest is called while it is being written.
const Suffix = ".tmp"

// Save writes a manifest to a path.
//
// The manifest goes into a temporary file first and is renamed into place once it
// is written and closed. If the save fails the temporary file goes away, and a
// destination this call created goes away too, so a failed save leaves nothing
// half written behind.
func Save(path string, m *manifest.Manifest) (err error) {
	if strings.TrimSpace(path) == "" {
		return errs.New(errs.CodeUsage, "a save with no destination")
	}
	fresh := !Exists(path)
	tmp := path + Suffix

	f, cerr := os.Create(tmp)
	if cerr != nil {
		return errs.Wrap(errs.CodeIO, cerr, "open %s to write", tmp)
	}
	defer func() {
		if err == nil {
			return
		}
		_ = os.Remove(tmp)
		if fresh {
			_ = os.Remove(path)
		}
	}()

	w := bufio.NewWriter(f)
	if _, werr := w.WriteString(manifest.Format(m)); werr != nil {
		_ = f.Close()
		return errs.Wrap(errs.CodeIO, werr, "write %s", tmp)
	}
	if ferr := w.Flush(); ferr != nil {
		_ = f.Close()
		return errs.Wrap(errs.CodeIO, ferr, "flush %s", tmp)
	}
	if cerr := f.Close(); cerr != nil {
		return errs.Wrap(errs.CodeIO, cerr, "close %s", tmp)
	}
	if rerr := os.Rename(tmp, path); rerr != nil {
		return errs.Wrap(errs.CodeIO, rerr, "rename %s into place", tmp)
	}
	return nil
}

// SaveTree writes a snapshot to a path.
func SaveTree(path string, t *tree.Tree) error {
	return Save(path, manifest.Of(t))
}

// Load reads a manifest off a path.
func Load(path string) (*manifest.Manifest, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errs.New(errs.CodeUsage, "a load with no source")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errs.Wrap(errs.CodeNotFound, err, "read %s", path)
		}
		return nil, errs.Wrap(errs.CodeIO, err, "read %s", path)
	}
	m, err := manifest.Parse(string(data))
	if err != nil {
		return nil, errs.Wrap(errs.CodeBadManifest, err, "read %s", path)
	}
	return m, nil
}

// LoadTree reads a snapshot off a path.
func LoadTree(path string) (*tree.Tree, error) {
	m, err := Load(path)
	if err != nil {
		return nil, err
	}
	t, err := m.Tree()
	if err != nil {
		return nil, errs.Wrap(errs.CodeBadManifest, err, "read %s", path)
	}
	return t, nil
}

// Exists reports whether a path is already there.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Size is how many bytes a saved manifest takes up.
func Size(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, errs.Wrap(errs.CodeNotFound, err, "measure %s", path)
		}
		return 0, errs.Wrap(errs.CodeIO, err, "measure %s", path)
	}
	return info.Size(), nil
}

// List names the manifests in a directory, in name order.
func List(dir string) ([]string, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errs.Wrap(errs.CodeNotFound, err, "list %s", dir)
		}
		return nil, errs.Wrap(errs.CodeIO, err, "list %s", dir)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item.IsDir() || strings.HasSuffix(item.Name(), Suffix) {
			continue
		}
		out = append(out, filepath.ToSlash(filepath.Join(dir, item.Name())))
	}
	sort.Strings(out)
	return out, nil
}

// Leftovers names the temporary files a failed save may have left in a directory.
func Leftovers(dir string) ([]string, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errs.Wrap(errs.CodeNotFound, err, "list %s", dir)
		}
		return nil, errs.Wrap(errs.CodeIO, err, "list %s", dir)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if !item.IsDir() && strings.HasSuffix(item.Name(), Suffix) {
			out = append(out, filepath.ToSlash(filepath.Join(dir, item.Name())))
		}
	}
	sort.Strings(out)
	return out, nil
}
