// Package seed is the demonstration material the tool ships with, so every
// subcommand prints something without a directory to walk.
//
// Two snapshots of the same project are built: one taken a week ago and one taken
// now. Between them a file was added, one was taken away, several were rewritten,
// several were only touched, and one file's contents moved to another path.
package seed

import (
	"time"

	"kuaizhao/internal/digest"
	"kuaizhao/internal/model"
	"kuaizhao/internal/tree"
)

// Now is the instant the demonstration material is pinned to.
func Now() time.Time {
	return model.At(2026, time.August, 16, 15, 0)
}

// Root is the name both demonstration snapshots were taken under.
const Root = "demo"

// print fingerprints a marker, so the demonstration digests look like real ones.
func print(marker string) string {
	return digest.OfString(marker)
}

// Rules is the rule set the demonstration material is filtered by.
func Rules() []string {
	return []string{
		"# what a snapshot of this project leaves out",
		".git/",
		"node_modules/",
		"*.tmp",
		".gitignore",
		".github/",
		"docs/old-*.md",
	}
}

// dirAt is a directory entry.
func dirAt(path string, mod time.Time) model.Entry {
	return model.Entry{Path: path, Kind: model.KindDir, ModAt: mod}
}

// fileAt is a file entry.
func fileAt(path string, size int64, mod time.Time, marker string) model.Entry {
	return model.Entry{
		Path:   path,
		Kind:   model.KindFile,
		Size:   size,
		ModAt:  mod,
		Digest: print(marker),
	}
}

// Fresh builds the snapshot taken now.
func Fresh() (*tree.Tree, error) {
	at := func(day, hour, minute int) time.Time {
		return model.At(2026, time.August, day, hour, minute)
	}
	out := tree.New(Root, Now())
	entries := []model.Entry{
		fileAt(".gitignore", 120, at(14, 9, 10), "ignore-v2"),
		fileAt("README.md", 2400, at(16, 11, 20), "readme-v2"),
		fileAt("go.mod", 60, at(10, 9, 0), "gomod-v1"),
		fileAt("Makefile", 480, at(12, 14, 30), "makefile-v1"),
		dirAt(".github", at(14, 9, 0)),
		dirAt("build", at(16, 14, 10)),
		dirAt("cmd", at(15, 10, 0)),
		dirAt("docs", at(16, 9, 0)),
		dirAt("internal", at(16, 13, 0)),
		dirAt("web", at(13, 16, 0)),

		dirAt(".github/workflows", at(14, 9, 5)),
		fileAt("build/kuaizhao", 6291456, at(16, 14, 15), "binary-v2"),
		fileAt("build/report.tmp", 1024, at(16, 14, 20), "scratch-v1"),
		dirAt("cmd/kuaizhao", at(15, 10, 5)),
		fileAt("docs/design.md", 9200, at(15, 20, 10), "design-v1"),
		fileAt("docs/guide.md", 15800, at(16, 9, 30), "guide-v2"),
		fileAt("docs/old-notes.md", 3300, model.At(2026, time.July, 2, 10, 0), "oldnotes-v1"),
		fileAt("internal/gen.go", 2200, at(16, 10, 30), "gen-v1"),
		dirAt("internal/scan", at(16, 13, 5)),
		dirAt("internal/store", at(16, 12, 0)),
		dirAt("web/assets", at(13, 16, 5)),

		fileAt(".github/workflows/ci.yml", 1800, at(14, 9, 6), "ci-v1"),
		fileAt("cmd/kuaizhao/main.go", 12400, at(16, 13, 40), "main-v2"),
		fileAt("internal/scan/scan.go", 7600, at(16, 13, 10), "scan-v2"),
		fileAt("internal/store/store.go", 5100, at(16, 12, 5), "store-v1"),
		fileAt("internal/store/store_test.go", 5100, at(16, 12, 6), "store-v1"),
		fileAt("web/assets/icon.png", 45000, at(13, 16, 11), "art-v1"),
		fileAt("web/assets/logo.png", 45000, at(13, 16, 10), "art-v1"),
	}
	for _, e := range entries {
		if err := out.Put(e); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Last builds the snapshot taken a week ago.
func Last() (*tree.Tree, error) {
	at := func(day, hour, minute int) time.Time {
		return model.At(2026, time.August, day, hour, minute)
	}
	out := tree.New(Root, model.At(2026, time.August, 9, 15, 0))
	entries := []model.Entry{
		fileAt(".gitignore", 100, at(8, 9, 0), "ignore-v1"),
		fileAt("README.md", 2100, at(7, 10, 0), "readme-v1"),
		fileAt("go.mod", 60, at(8, 9, 0), "gomod-v1"),
		dirAt("cmd", at(9, 11, 0)),
		dirAt("docs", at(9, 12, 0)),
		dirAt("internal", at(9, 13, 0)),
		dirAt("tools", at(6, 10, 0)),
		dirAt("web", at(3, 16, 0)),

		dirAt("cmd/kuaizhao", at(9, 11, 0)),
		fileAt("docs/design.md", 9200, at(5, 20, 0), "design-v1"),
		fileAt("docs/guide.md", 14000, at(9, 12, 0), "guide-v1"),
		fileAt("docs/legacy.md", 700, at(1, 9, 0), "legacy-v1"),
		fileAt("docs/old-notes.md", 3300, model.At(2026, time.July, 2, 10, 0), "oldnotes-v1"),
		dirAt("internal/scan", at(9, 13, 0)),
		dirAt("internal/store", at(9, 12, 1)),
		fileAt("tools/gen.go", 2200, at(6, 10, 0), "gen-v1"),
		dirAt("web/assets", at(13, 16, 5)),

		fileAt("cmd/kuaizhao/main.go", 10200, at(9, 11, 0), "main-v1"),
		fileAt("internal/scan/scan.go", 7000, at(9, 13, 0), "scan-v1"),
		fileAt("internal/store/store.go", 5100, at(9, 12, 0), "store-v1"),
		fileAt("internal/store/store_test.go", 5100, at(9, 12, 1), "store-v1"),
		fileAt("web/assets/logo.png", 45000, at(3, 16, 0), "art-v1"),
	}
	for _, e := range entries {
		if err := out.Put(e); err != nil {
			return nil, err
		}
	}
	return out, nil
}
