package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kuaizhao/internal/errs"
)

// ran does one command and hands back what it printed and the status it left with.
func ran(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var out bytes.Buffer
	app := &app{out: &out}
	err := app.do(args)
	return out.String(), errs.ExitOf(err)
}

func carries(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("the output does not carry %q:\n%s", want, text)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	out, status := ran(t, "version")
	if status != 0 {
		t.Errorf("version left with status %d", status)
	}
	carries(t, out, Version)
}

func TestHelpCommand(t *testing.T) {
	out, status := ran(t, "help")
	if status != 0 {
		t.Errorf("help left with status %d", status)
	}
	carries(t, out, "用法: kuaizhao", "overview", "verify", "退出码")
	bare, status := ran(t)
	if status != 0 {
		t.Errorf("a bare kuaizhao left with status %d", status)
	}
	carries(t, bare, "用法: kuaizhao")
}

func TestOverviewCommand(t *testing.T) {
	out, status := ran(t, "overview")
	if status != 0 {
		t.Errorf("overview left with status %d", status)
	}
	carries(t, out,
		"快照 demo，取于 2026-08-16 15:00",
		"条目 28 个，文件 17 个，目录 11 个，合计 6.1M",
		"最深 3 层，扩展名 7 种，顶层 7 个，带点条目 4 个",
		"指纹相同 2 组，涉及 4 个文件",
		"整份指纹 765fc71770ad",
	)

	older, status := ran(t, "overview", "-from", "last")
	if status != 0 {
		t.Errorf("overview -from last left with status %d", status)
	}
	carries(t, older, "条目 22 个，文件 13 个，目录 9 个", "整份指纹 db5193a1e84d")
}

func TestEntriesCommand(t *testing.T) {
	out, status := ran(t, "entries")
	if status != 0 {
		t.Errorf("entries left with status %d", status)
	}
	carries(t, out,
		".gitignore",
		".github/workflows/ci.yml",
		"internal/store/store_test.go",
		"共 28 条，占 6.1M",
	)

	dirs, status := ran(t, "entries", "-kind", "dir")
	if status != 0 {
		t.Errorf("entries -kind dir left with status %d", status)
	}
	carries(t, dirs, "共 11 条，占 0B")

	under, status := ran(t, "entries", "-under", "internal")
	if status != 0 {
		t.Errorf("entries -under internal left with status %d", status)
	}
	carries(t, under, "共 7 条，占 19.5K")

	if _, status := ran(t, "entries", "-kind", "link"); status != 2 {
		t.Errorf("entries -kind link left with status %d, want 2", status)
	}
}

func TestShowCommand(t *testing.T) {
	out, status := ran(t, "show", "-path", ".github/workflows/ci.yml")
	if status != 0 {
		t.Errorf("show left with status %d", status)
	}
	carries(t, out,
		"路径 .github/workflows/ci.yml",
		"类型 file，大小 1.8K，指纹 f83e9d6f2cd0",
		"深度 3，顶层 .github，父目录 .github/workflows，扩展名 .yml",
		"带点 true",
	)

	dotted, status := ran(t, "show", "-path", ".gitignore")
	if status != 0 {
		t.Errorf("show -path .gitignore left with status %d", status)
	}
	carries(t, dotted, "路径 .gitignore", "带点 true")

	if _, status := ran(t, "show"); status != 2 {
		t.Errorf("show with no -path left with status %d, want 2", status)
	}
	if _, status := ran(t, "show", "-path", "nope.md"); status != 3 {
		t.Errorf("show -path nope.md left with status %d, want 3", status)
	}
}

func TestGroupCommand(t *testing.T) {
	byExt, status := ran(t, "group", "-by", "ext")
	if status != 0 {
		t.Errorf("group -by ext left with status %d", status)
	}
	carries(t, byExt, "按 ext 分成 7 组，覆盖 28 条，占 6.1M", "(none)", ".go", ".mod")

	byTop, status := ran(t, "group", "-by", "top")
	if status != 0 {
		t.Errorf("group -by top left with status %d", status)
	}
	carries(t, byTop, "按 top 分成 7 组", ".github")

	if _, status := ran(t, "group", "-by", "nonsense"); status != 2 {
		t.Errorf("group -by nonsense left with status %d, want 2", status)
	}
}

func TestBoardCommand(t *testing.T) {
	out, status := ran(t, "board")
	if status != 0 {
		t.Errorf("board left with status %d", status)
	}
	carries(t, out, "共 4 种分组方式", "ext", "depth", "top", "kind")
}

func TestBigAndOldCommands(t *testing.T) {
	big, status := ran(t, "big", "-most", "5")
	if status != 0 {
		t.Errorf("big left with status %d", status)
	}
	carries(t, big, "build/kuaizhao", "最大的 5 个文件，占 6.1M")

	old, status := ran(t, "old", "-most", "5")
	if status != 0 {
		t.Errorf("old left with status %d", status)
	}
	carries(t, old, "docs/old-notes.md", "45天", "最久没写的 5 个文件")

	if _, status := ran(t, "big", "-most", "0"); status != 2 {
		t.Errorf("big -most 0 left with status %d, want 2", status)
	}
}

func TestDupesAndHiddenCommands(t *testing.T) {
	dupes, status := ran(t, "dupes")
	if status != 0 {
		t.Errorf("dupes left with status %d", status)
	}
	carries(t, dupes, "864c0dc1c8f3", "c04b2af3f2fb", "指纹相同 2 组，多占 48.9K")

	hidden, status := ran(t, "hidden")
	if status != 0 {
		t.Errorf("hidden left with status %d", status)
	}
	carries(t, hidden,
		".gitignore", ".github/workflows/ci.yml",
		"带点条目 4 个，占快照 28 条中的 4 条",
	)
}

func TestIgnoreCommand(t *testing.T) {
	out, status := ran(t, "ignore")
	if status != 0 {
		t.Errorf("ignore left with status %d", status)
	}
	carries(t, out,
		"规则 6 条，看了 28 条路径，覆盖 6 条，留下 22 条",
		".gitignore",
		"covered by .github/",
		"最忙的规则 .github/(3)",
	)
}

func TestDiffCommand(t *testing.T) {
	out, status := ran(t, "diff")
	if status != 0 {
		t.Errorf("diff left with status %d", status)
	}
	carries(t, out,
		"旧快照 22 条，新快照 28 条，未变 2 条，差异 28 处",
		"按类型 added 8，removed 2，content 5，touched 12，moved 1",
		"tools/gen.go -> internal/gen.go",
		"一致 false",
	)
}

func TestVerifyCommand(t *testing.T) {
	out, status := ran(t, "verify")
	if status != 5 {
		t.Errorf("verify left with status %d, want 5", status)
	}
	carries(t, out,
		"看了 22 条，一致 14 条，问题 17 条，问题 1 类",
		"按类别 MISMATCH 17",
	)

	same, status := ran(t, "verify", "-manifest", "fresh", "-tree", "fresh")
	if status != 0 {
		t.Errorf("verify of a tree against its own manifest left with status %d", status)
	}
	carries(t, same, "看了 28 条，一致 28 条，问题 0 条", "树与清单一致")
}

func TestPlanCommand(t *testing.T) {
	out, status := ran(t, "plan", "-older", "30")
	if status != 0 {
		t.Errorf("plan left with status %d", status)
	}
	carries(t, out, "docs/old-notes.md", "看了 17 个文件，选中 1 个，占 3.2K")

	kept, status := ran(t, "plan", "-under", "docs", "-keep", "1")
	if status != 0 {
		t.Errorf("plan -under docs -keep 1 left with status %d", status)
	}
	carries(t, kept, "保留最新的 1 个：docs/design.md")

	if _, status := ran(t, "plan"); status != 2 {
		t.Errorf("plan with no rule left with status %d, want 2", status)
	}
}

func TestPruneCommand(t *testing.T) {
	out, status := ran(t, "prune", "-older", "30")
	if status != 0 {
		t.Errorf("prune left with status %d", status)
	}
	carries(t, out,
		"修剪前 28 条、6.1M",
		"选中 1 个，真正拿掉 1 个",
		"修剪后 27 条、",
		"拿掉 docs/old-notes.md",
	)

	bigger, status := ran(t, "prune", "-bigger", "10000")
	if status != 0 {
		t.Errorf("prune -bigger 10000 left with status %d", status)
	}
	carries(t, bigger, "选中 5 个，真正拿掉 5 个", "修剪后 23 条、")
}

func TestSumCommand(t *testing.T) {
	out, status := ran(t, "sum")
	if status != 0 {
		t.Errorf("sum left with status %d", status)
	}
	carries(t, out, "765fc71770ad", "28 条")
}

func TestSaveAndLoadCommands(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "snap.txt")

	out, status := ran(t, "save", "-out", name)
	if status != 0 {
		t.Fatalf("save left with status %d:\n%s", status, out)
	}
	carries(t, out, "已写", "28 条")
	if _, err := os.Stat(name); err != nil {
		t.Fatalf("the save reported success but the manifest is not there: %v", err)
	}

	back, status := ran(t, "load", "-in", name)
	if status != 0 {
		t.Errorf("load left with status %d", status)
	}
	carries(t, back, "kuaizhao/1 root=demo", "count=28", "条目 28 个，文件 17 个，合计 6.1M")

	round, status := ran(t, "overview", "-from", name)
	if status != 0 {
		t.Errorf("overview of a saved manifest left with status %d", status)
	}
	carries(t, round, "条目 28 个，文件 17 个，目录 11 个", "整份指纹 765fc71770ad")

	if _, status := ran(t, "save"); status != 2 {
		t.Errorf("save with no -out left with status %d, want 2", status)
	}
	if _, status := ran(t, "load"); status != 2 {
		t.Errorf("load with no -in left with status %d, want 2", status)
	}
	if _, status := ran(t, "load", "-in", filepath.Join(dir, "nope.txt")); status != 3 {
		t.Errorf("load of a manifest that is not there left with status %d, want 3", status)
	}
}

func TestLoadAnEmptyManifestCommand(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(name, nil, 0o644); err != nil {
		t.Fatalf("write an empty manifest: %v", err)
	}
	out, status := ran(t, "load", "-in", name)
	if status != 0 {
		t.Fatalf("load of an empty manifest left with status %d:\n%s", status, out)
	}
	carries(t, out, "count=0", "条目 0 个，文件 0 个，合计 0B")
}

func TestPruneToAFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "pruned.txt")
	out, status := ran(t, "prune", "-older", "30", "-out", name)
	if status != 0 {
		t.Fatalf("prune -out left with status %d:\n%s", status, out)
	}
	carries(t, out, "已写到")
	back, status := ran(t, "load", "-in", name)
	if status != 0 {
		t.Errorf("load of the pruned manifest left with status %d", status)
	}
	carries(t, back, "count=27")
}

func TestWalkCommand(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		".gitignore":    "build/\n",
		"README.md":     "a readme",
		"docs/guide.md": "a guide",
	} {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("make a directory for %s: %v", name, err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	out, status := ran(t, "walk", "-dir", dir, "-fingerprint")
	if status != 0 {
		t.Fatalf("walk left with status %d:\n%s", status, out)
	}
	carries(t, out, "条目 4 个，文件 3 个，目录 1 个", ".gitignore")

	name := filepath.Join(t.TempDir(), "walked.txt")
	saved, status := ran(t, "walk", "-dir", dir, "-out", name)
	if status != 0 {
		t.Fatalf("walk -out left with status %d:\n%s", status, saved)
	}
	carries(t, saved, "已写到")
	if _, err := os.Stat(name); err != nil {
		t.Fatalf("walk -out reported success but the manifest is not there: %v", err)
	}

	if _, status := ran(t, "walk", "-dir", filepath.Join(dir, "nope")); status != 3 {
		t.Errorf("walk of a directory that is not there left with status %d, want 3", status)
	}
}

func TestUnknownSubcommand(t *testing.T) {
	if _, status := ran(t, "nonsense"); status != 2 {
		t.Errorf("an unknown subcommand left with status %d, want 2", status)
	}
	if _, status := ran(t, "overview", "-nonsense"); status != 2 {
		t.Errorf("an unknown flag left with status %d, want 2", status)
	}
	if _, status := ran(t, "overview", "extra"); status != 2 {
		t.Errorf("a stray argument left with status %d, want 2", status)
	}
}

func TestRunLeavesWithTheRightStatus(t *testing.T) {
	var out bytes.Buffer
	if got := run([]string{"version"}, &out); got != 0 {
		t.Errorf("run of version gave %d, want 0", got)
	}
	if got := run([]string{"nonsense"}, &out); got != 2 {
		t.Errorf("run of nonsense gave %d, want 2", got)
	}
	if got := run([]string{"verify"}, &out); got != 5 {
		t.Errorf("run of verify gave %d, want 5", got)
	}
}
