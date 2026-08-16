// Package manifest is the text a snapshot is written down as.
//
// A manifest opens with a header line, then one line per entry, tab separated:
// kind, size, modification time, digest, path.
//
// Reading a manifest that holds nothing at all is neither a failure nor nothing:
// an empty manifest is a snapshot with no entries in it, and that is what comes
// back. Every caller relies on it, because a manifest pointer in this tool is
// never nil: the count, the root, the paths and the entries are all read straight
// off it, so handing back nothing instead of an empty manifest does not produce an
// empty listing, it takes the tool down on the first field that gets read.
package manifest

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/tree"
)

// Version is the manifest format this tool writes.
const Version = "kuaizhao/1"

// header is the first line of every manifest.
const header = Version

// Manifest is a snapshot read off a text.
type Manifest struct {
	// Root is the name the snapshot was taken under.
	Root string
	// TakenAt is when the snapshot was taken.
	TakenAt time.Time
	// Entries is the entries the manifest holds, in the order they were written.
	Entries []model.Entry
}

// Empty builds a manifest with no entries in it.
func Empty() *Manifest {
	return &Manifest{Root: ".", Entries: nil}
}

// Count is how many entries the manifest holds.
func (m *Manifest) Count() int {
	return len(m.Entries)
}

// Paths lists the paths the manifest holds.
func (m *Manifest) Paths() []string {
	out := make([]string, 0, len(m.Entries))
	for _, e := range m.Entries {
		out = append(out, e.Path)
	}
	return out
}

// Bytes is the sizes the manifest holds, added up.
func (m *Manifest) Bytes() int64 {
	var n int64
	for _, e := range m.Entries {
		n += e.Size
	}
	return n
}

// Files is how many of the manifest's entries are plain files.
func (m *Manifest) Files() int {
	n := 0
	for _, e := range m.Entries {
		if e.IsFile() {
			n++
		}
	}
	return n
}

// Tree builds a snapshot out of the manifest.
func (m *Manifest) Tree() (*tree.Tree, error) {
	out := tree.New(m.Root, m.TakenAt)
	for _, e := range m.Entries {
		if err := out.Put(e); err != nil {
			return nil, errs.Wrap(errs.CodeBadManifest, err, "build a snapshot from the manifest")
		}
	}
	return out, nil
}

// Of writes a snapshot down as a manifest.
func Of(t *tree.Tree) *Manifest {
	return &Manifest{Root: t.Root, TakenAt: t.TakenAt, Entries: t.Entries()}
}

// Format writes a manifest out as text.
func Format(m *Manifest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\troot=%s\ttaken=%s\tcount=%d\n",
		header, m.Root, stampOf(m.TakenAt), len(m.Entries))
	for _, e := range m.Entries {
		fmt.Fprintf(&b, "%s\t%d\t%s\t%s\t%s\n",
			e.Kind, e.Size, stampOf(e.ModAt), digestOf(e), e.Path)
	}
	return b.String()
}

// stampOf writes an instant the way a manifest writes it.
func stampOf(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.In(model.Beijing).Format(time.RFC3339)
}

// digestOf writes an entry's digest the way a manifest writes it.
func digestOf(e model.Entry) string {
	if e.Digest == "" {
		return "-"
	}
	return e.Digest
}

// Parse reads a manifest off a text.
//
// A text with nothing in it but blank lines is an empty manifest, and an empty
// manifest is what comes back: a real pointer to a manifest holding no entries,
// never a nil one.
func Parse(text string) (*Manifest, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) == 0 {
		return Empty(), nil
	}

	out, err := parseHeader(kept[0])
	if err != nil {
		return nil, err
	}
	said := -1
	for _, field := range strings.Split(kept[0], "\t")[1:] {
		if n, ok := strings.CutPrefix(field, "count="); ok {
			said, err = strconv.Atoi(n)
			if err != nil {
				return nil, errs.Wrap(errs.CodeBadManifest, err, "read the manifest's count")
			}
		}
	}

	for at, line := range kept[1:] {
		e, err := parseEntry(line)
		if err != nil {
			return nil, errs.Wrap(errs.CodeBadManifest, err, "read manifest line %d", at+2)
		}
		out.Entries = append(out.Entries, e)
	}
	if said >= 0 && said != len(out.Entries) {
		return nil, errs.New(errs.CodeBadManifest,
			"the manifest says it holds %d entry(s) but carries %d", said, len(out.Entries))
	}
	return out, nil
}

// parseHeader reads a manifest's first line.
func parseHeader(line string) (*Manifest, error) {
	fields := strings.Split(line, "\t")
	if fields[0] != header {
		return nil, errs.New(errs.CodeBadManifest,
			"the manifest opens with %q, want %q", fields[0], header)
	}
	out := Empty()
	for _, field := range fields[1:] {
		switch {
		case strings.HasPrefix(field, "root="):
			out.Root = pathx.Norm(strings.TrimPrefix(field, "root="))
		case strings.HasPrefix(field, "taken="):
			raw := strings.TrimPrefix(field, "taken=")
			if raw == "-" {
				continue
			}
			at, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return nil, errs.Wrap(errs.CodeBadManifest, err, "read the manifest's timestamp")
			}
			out.TakenAt = at.In(model.Beijing)
		case strings.HasPrefix(field, "count="):
			// Checked by the caller once the entries have been read.
		default:
			return nil, errs.New(errs.CodeBadManifest, "the manifest header carries %q", field)
		}
	}
	return out, nil
}

// parseEntry reads one entry line.
func parseEntry(line string) (model.Entry, error) {
	fields := strings.SplitN(line, "\t", 5)
	if len(fields) != 5 {
		return model.Entry{}, errs.New(errs.CodeBadManifest,
			"a line with %d field(s), want 5", len(fields))
	}
	out := model.Entry{Kind: model.Kind(fields[0]), Path: pathx.Norm(fields[4])}
	if !model.KnownKind(out.Kind) {
		return model.Entry{}, errs.New(errs.CodeBadManifest, "kind %q", fields[0])
	}
	size, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return model.Entry{}, errs.Wrap(errs.CodeBadManifest, err, "read a size")
	}
	out.Size = size
	if fields[2] != "-" {
		at, err := time.Parse(time.RFC3339, fields[2])
		if err != nil {
			return model.Entry{}, errs.Wrap(errs.CodeBadManifest, err, "read a modification time")
		}
		out.ModAt = at.In(model.Beijing)
	}
	if fields[3] != "-" {
		out.Digest = fields[3]
	}
	if err := out.Fit(); err != nil {
		return model.Entry{}, errs.Wrap(errs.CodeBadManifest, err, "read an entry")
	}
	return out, nil
}

// Sorted hands back the manifest's entries in listing order.
func (m *Manifest) Sorted() []model.Entry {
	out := make([]model.Entry, len(m.Entries))
	copy(out, m.Entries)
	sort.Slice(out, func(i, j int) bool {
		di, dj := pathx.Depth(out[i].Path), pathx.Depth(out[j].Path)
		if di != dj {
			return di < dj
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// Head prints the manifest's header line on its own.
func (m *Manifest) Head() string {
	return fmt.Sprintf("%s root=%s taken=%s count=%d",
		Version, m.Root, model.Stamp(m.TakenAt), len(m.Entries))
}
