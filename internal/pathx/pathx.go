// Package pathx puts a path into the one shape a snapshot records.
//
// A snapshot records slash separated paths relative to its root, with no leading
// "./" and no trailing slash. Dropping that leading "./" is a prefix job and only
// a prefix job: a dot is an ordinary character in a file name, and a great many
// names begin with one, so the leading "./" has to be taken off as a whole and
// nothing else may be touched. Trimming a set of characters instead would eat the
// dot off every name that starts with one, and a name whose dot has been eaten is
// a different name.
package pathx

import (
	"sort"
	"strings"
)

// Norm puts a path into the shape a snapshot records.
//
// Back slashes become forward slashes, one leading "./" is taken off as a whole,
// runs of slashes collapse, and a trailing slash is dropped. Every other
// character, the leading dot of a name included, is left exactly as it came in.
func Norm(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	p = strings.TrimPrefix(p, "./")
	if len(p) > 1 {
		p = strings.TrimSuffix(p, "/")
	}
	if p == "" {
		return "."
	}
	return p
}

// Segments cuts a path into its parts.
func Segments(p string) []string {
	p = Norm(p)
	if p == "." {
		return nil
	}
	return strings.Split(p, "/")
}

// Depth is how many parts a path holds; a name at the root is depth 1.
func Depth(p string) int {
	return len(Segments(p))
}

// Base is the last part of a path.
func Base(p string) string {
	parts := Segments(p)
	if len(parts) == 0 {
		return "."
	}
	return parts[len(parts)-1]
}

// Parent is everything but the last part; the parent of a name at the root is ".".
func Parent(p string) string {
	parts := Segments(p)
	if len(parts) <= 1 {
		return "."
	}
	return strings.Join(parts[:len(parts)-1], "/")
}

// TopDir is the first part of a path.
func TopDir(p string) string {
	parts := Segments(p)
	if len(parts) == 0 {
		return "."
	}
	return parts[0]
}

// Ext is the extension of the last part, dot included, or "" when it has none.
//
// A name that is nothing but a dotted name, ".gitignore" for one, has no
// extension: the dot that opens a name is part of the name.
func Ext(p string) string {
	name := Base(p)
	at := strings.LastIndex(name, ".")
	if at <= 0 || at == len(name)-1 {
		return ""
	}
	return name[at:]
}

// Stem is the last part with its extension taken off.
func Stem(p string) string {
	name := Base(p)
	ext := Ext(p)
	return strings.TrimSuffix(name, ext)
}

// Hidden reports whether any part of the path opens with a dot.
func Hidden(p string) bool {
	for _, part := range Segments(p) {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

// Under reports whether a path sits inside a directory.
func Under(p, dir string) bool {
	p, dir = Norm(p), Norm(dir)
	if dir == "." {
		return p != "."
	}
	return p == dir || strings.HasPrefix(p, dir+"/")
}

// Join puts parts together and normalises the result.
func Join(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" && part != "." {
			kept = append(kept, part)
		}
	}
	return Norm(strings.Join(kept, "/"))
}

// Ancestors lists every directory a path sits under, shallowest first.
func Ancestors(p string) []string {
	parts := Segments(p)
	if len(parts) <= 1 {
		return nil
	}
	out := make([]string, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		out = append(out, strings.Join(parts[:i], "/"))
	}
	return out
}

// Sort puts paths in the order every listing prints them: shallowest first, then
// by name.
func Sort(paths []string) []string {
	out := make([]string, len(paths))
	copy(out, paths)
	sort.Slice(out, func(i, j int) bool {
		di, dj := Depth(out[i]), Depth(out[j])
		if di != dj {
			return di < dj
		}
		return out[i] < out[j]
	})
	return out
}
