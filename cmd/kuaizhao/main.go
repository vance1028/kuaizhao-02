// Command kuaizhao takes, keeps and compares snapshots of a directory.
//
// The tool leaves with a status that says what kind of failure it hit, so a script
// can tell a bad command line from a missing file from a tree that no longer agrees
// with its manifest.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"kuaizhao/internal/errs"
	"kuaizhao/internal/group"
	"kuaizhao/internal/manifest"
	"kuaizhao/internal/match"
	"kuaizhao/internal/model"
	"kuaizhao/internal/pathx"
	"kuaizhao/internal/prune"
	"kuaizhao/internal/report"
	"kuaizhao/internal/scan"
	"kuaizhao/internal/seed"
	"kuaizhao/internal/store"
	"kuaizhao/internal/tree"
)

// Version is what the tool calls itself.
const Version = "kuaizhao 1.0.0"

func main() {
	status := run(os.Args[1:], os.Stdout)
	os.Exit(status)
}

// run does one command and hands back the status to leave with.
func run(args []string, out io.Writer) int {
	app := &app{out: out}
	err := app.do(args)
	if err == nil {
		return 0
	}
	fmt.Fprintf(os.Stderr, "kuaizhao: %v\n", err)
	return errs.ExitOf(err)
}

// app is one run of the tool.
type app struct {
	out io.Writer
}

// do picks the subcommand and runs it.
func (a *app) do(args []string) error {
	if len(args) == 0 {
		a.usage()
		return nil
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(a.out, Version)
		return nil
	case "help", "-h", "--help":
		a.usage()
		return nil
	case "overview":
		return a.overview(args[1:])
	case "entries":
		return a.entries(args[1:])
	case "show":
		return a.show(args[1:])
	case "group":
		return a.group(args[1:])
	case "board":
		return a.board(args[1:])
	case "big":
		return a.big(args[1:])
	case "old":
		return a.old(args[1:])
	case "dupes":
		return a.dupes(args[1:])
	case "hidden":
		return a.hidden(args[1:])
	case "ignore":
		return a.ignore(args[1:])
	case "diff":
		return a.diff(args[1:])
	case "verify":
		return a.verify(args[1:])
	case "plan":
		return a.plan(args[1:])
	case "prune":
		return a.prune(args[1:])
	case "sum":
		return a.sum(args[1:])
	case "save":
		return a.save(args[1:])
	case "load":
		return a.load(args[1:])
	case "walk":
		return a.walk(args[1:])
	default:
		return errs.New(errs.CodeUsage, "%q is not a kuaizhao subcommand", args[0])
	}
}

// usage prints what the tool can do.
func (a *app) usage() {
	fmt.Fprintln(a.out, Version)
	fmt.Fprintln(a.out, "用法: kuaizhao <子命令> [参数]")
	for _, line := range []string{
		"overview  快照总览",
		"entries   列出快照里的条目",
		"show      看一个条目",
		"group     按扩展名/深度/顶层目录/类型分组",
		"board     四种分组各自的概览",
		"big       最大的文件",
		"old       最久没写的文件",
		"dupes     指纹相同的文件",
		"hidden    路径上带点的条目",
		"ignore    规则集覆盖了哪些路径",
		"diff      比对两份快照",
		"verify    用清单校验一棵树",
		"plan      修剪计划（只看不动）",
		"prune     应用修剪计划",
		"sum       整份快照的指纹",
		"save      把快照写成清单文件",
		"load      读回一个清单文件",
		"walk      走一遍真实目录",
		"version   版本",
	} {
		fmt.Fprintln(a.out, "  "+line)
	}
	fmt.Fprintln(a.out, "退出码: 0 成功，2 命令行，3 找不到，4 清单读不了，5 树与清单不符，6 读写失败，1 其他")
}

// flags builds a flag set that reports a usage failure instead of leaving.
func flags(name string) *flag.FlagSet {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	return set
}

// parse reads a subcommand's flags.
func parse(set *flag.FlagSet, args []string) error {
	if err := set.Parse(args); err != nil {
		return errs.Wrap(errs.CodeUsage, err, "read the flags for %s", set.Name())
	}
	if set.NArg() > 0 {
		return errs.New(errs.CodeUsage, "%s does not take %q", set.Name(), set.Arg(0))
	}
	return nil
}

// which picks the snapshot a subcommand should work on.
func (a *app) which(from string) (*tree.Tree, error) {
	switch from {
	case "", "fresh", "now":
		return seed.Fresh()
	case "last", "week":
		return seed.Last()
	default:
		return store.LoadTree(from)
	}
}

// table builds a writer that lines columns up.
func (a *app) table() *tabwriter.Writer {
	return tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
}

// overview prints the shape of a snapshot.
func (a *app) overview(args []string) error {
	set := flags("overview")
	from := set.String("from", "", "读哪份快照：fresh、last 或清单文件路径")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	o, err := report.Of(t)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "快照 %s，取于 %s\n", o.Root, model.Stamp(o.TakenAt))
	fmt.Fprintf(a.out, "条目 %d 个，文件 %d 个，目录 %d 个，合计 %s\n",
		o.Count, o.Files, o.Dirs, model.SizeLabel(o.Bytes))
	fmt.Fprintf(a.out, "最深 %d 层，扩展名 %d 种，顶层 %d 个，带点条目 %d 个\n",
		o.Deepest, o.Exts, o.Tops, o.Hidden)
	fmt.Fprintf(a.out, "指纹相同 %d 组，涉及 %d 个文件\n", o.Duplicated, o.Copies)
	fmt.Fprintf(a.out, "最新 %s，最旧 %s\n", model.Stamp(o.Newest), model.Stamp(o.Oldest))
	fmt.Fprintf(a.out, "整份指纹 %s\n", o.Sum)
	return nil
}

// entries lists a snapshot's entries.
func (a *app) entries(args []string) error {
	set := flags("entries")
	from := set.String("from", "", "读哪份快照")
	only := set.String("kind", "", "只看 file 或 dir")
	under := set.String("under", "", "只看某个目录下的条目")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	if *only != "" && !model.KnownKind(model.Kind(*only)) {
		return errs.New(errs.CodeUsage, "%q is not a kind of entry", *only)
	}

	rows := t.Select(func(e model.Entry) bool {
		if *only != "" && string(e.Kind) != *only {
			return false
		}
		if *under != "" && !pathx.Under(e.Path, *under) {
			return false
		}
		return true
	})
	w := a.table()
	fmt.Fprintln(w, "类型\t大小\t修改时间\t指纹\t路径")
	for _, e := range rows {
		print := e.Digest
		if print == "" {
			print = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			e.Kind, model.SizeLabel(e.Size), model.Stamp(e.ModAt), print, e.Path)
	}
	w.Flush()
	fmt.Fprintf(a.out, "共 %d 条，占 %s\n", len(rows), model.SizeLabel(bytesOf(rows)))
	return nil
}

// bytesOf adds up a list of entries' sizes.
func bytesOf(rows []model.Entry) int64 {
	var n int64
	for _, e := range rows {
		n += e.Size
	}
	return n
}

// show prints one entry.
func (a *app) show(args []string) error {
	set := flags("show")
	from := set.String("from", "", "读哪份快照")
	path := set.String("path", "", "要看的路径")
	if err := parse(set, args); err != nil {
		return err
	}
	if strings.TrimSpace(*path) == "" {
		return errs.New(errs.CodeUsage, "show needs a -path")
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	e, err := t.Find(*path)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "路径 %s\n", e.Path)
	fmt.Fprintf(a.out, "类型 %s，大小 %s，指纹 %s\n",
		e.Kind, model.SizeLabel(e.Size), dashed(e.Digest))
	fmt.Fprintf(a.out, "修改于 %s，距今 %s\n",
		model.Stamp(e.ModAt), model.AgeLabel(model.Age(t.TakenAt, e.ModAt)))
	fmt.Fprintf(a.out, "深度 %d，顶层 %s，父目录 %s，扩展名 %s\n",
		pathx.Depth(e.Path), pathx.TopDir(e.Path), pathx.Parent(e.Path), dashed(pathx.Ext(e.Path)))
	fmt.Fprintf(a.out, "带点 %t\n", pathx.Hidden(e.Path))
	return nil
}

// dashed prints an empty string as a dash.
func dashed(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// group gathers a snapshot one way.
func (a *app) group(args []string) error {
	set := flags("group")
	from := set.String("from", "", "读哪份快照")
	by := set.String("by", "ext", "怎么分组：ext、depth、top 或 kind")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	result, err := group.Of(t, group.By(*by))
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "分组\t条目\t文件\t合计\t最新")
	for _, b := range result.Buckets {
		fmt.Fprintf(w, "%s\t%d\t%d\t%s\t%s\n",
			b.Key, b.Count, b.Files, model.SizeLabel(b.Bytes), b.Newest)
	}
	w.Flush()
	fmt.Fprintf(a.out, "按 %s 分成 %d 组，覆盖 %d 条，占 %s\n",
		result.By, len(result.Buckets), result.Count, model.SizeLabel(result.Bytes))
	return nil
}

// board prints every way of gathering side by side.
func (a *app) board(args []string) error {
	set := flags("board")
	from := set.String("from", "", "读哪份快照")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	b, err := report.Buckets(t)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "分组方式\t组数\t最满的组\t条目")
	for _, row := range b.Rows {
		fmt.Fprintf(w, "%s\t%d\t%s\t%d\n", row.By, row.Buckets, row.Fullest, row.Most)
	}
	w.Flush()
	fmt.Fprintf(a.out, "共 %d 种分组方式\n", len(b.Rows))
	return nil
}

// big lists the largest files.
func (a *app) big(args []string) error {
	set := flags("big")
	from := set.String("from", "", "读哪份快照")
	most := set.Int("most", 5, "列几个")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	rows, err := report.Big(t, *most)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "大小\t修改时间\t路径")
	for _, e := range rows {
		fmt.Fprintf(w, "%s\t%s\t%s\n", model.SizeLabel(e.Size), model.Stamp(e.ModAt), e.Path)
	}
	w.Flush()
	fmt.Fprintf(a.out, "最大的 %d 个文件，占 %s\n", len(rows), model.SizeLabel(bytesOf(rows)))
	return nil
}

// old lists the files not written for the longest.
func (a *app) old(args []string) error {
	set := flags("old")
	from := set.String("from", "", "读哪份快照")
	most := set.Int("most", 5, "列几个")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	rows, err := report.Old(t, *most)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "距今\t修改时间\t大小\t路径")
	for _, e := range rows {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			model.AgeLabel(model.Age(t.TakenAt, e.ModAt)), model.Stamp(e.ModAt),
			model.SizeLabel(e.Size), e.Path)
	}
	w.Flush()
	fmt.Fprintf(a.out, "最久没写的 %d 个文件\n", len(rows))
	return nil
}

// dupes lists the files that carry the same fingerprint.
func (a *app) dupes(args []string) error {
	set := flags("dupes")
	from := set.String("from", "", "读哪份快照")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	rows, err := report.Dupes(t)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "指纹\t份数\t大小\t路径")
	var wasted int64
	for _, c := range rows {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\n",
			c.Digest, len(c.Paths), model.SizeLabel(c.Size), strings.Join(c.Paths, " "))
		wasted += c.Size * int64(len(c.Paths)-1)
	}
	w.Flush()
	fmt.Fprintf(a.out, "指纹相同 %d 组，多占 %s\n", len(rows), model.SizeLabel(wasted))
	return nil
}

// hidden lists the entries with a dot on some part of their path.
func (a *app) hidden(args []string) error {
	set := flags("hidden")
	from := set.String("from", "", "读哪份快照")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	rows := group.Hidden(t)
	w := a.table()
	fmt.Fprintln(w, "类型\t大小\t路径")
	for _, e := range rows {
		fmt.Fprintf(w, "%s\t%s\t%s\n", e.Kind, model.SizeLabel(e.Size), e.Path)
	}
	w.Flush()
	fmt.Fprintf(a.out, "带点条目 %d 个，占快照 %d 条中的 %d 条\n", len(rows), t.Count(), len(rows))
	return nil
}

// ignore says what a rule set covers.
func (a *app) ignore(args []string) error {
	set := flags("ignore")
	from := set.String("from", "", "读哪份快照")
	rules := set.String("rules", "", "规则文件，缺省用内置规则")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	var rs *match.Set
	if *rules == "" {
		rs, err = match.NewSet(seed.Rules())
	} else {
		rs, err = scan.RulesFile(*rules)
	}
	if err != nil {
		return err
	}
	covered, err := report.Cover(t, rs)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "被覆盖的路径\t因为哪条规则")
	for _, p := range covered.Ignored {
		fmt.Fprintf(w, "%s\t%s\n", p, rs.Explain(p))
	}
	w.Flush()
	fmt.Fprintf(a.out, "规则 %d 条，看了 %d 条路径，覆盖 %d 条，留下 %d 条\n",
		covered.Rules, covered.Looked, len(covered.Ignored), covered.Kept)
	if len(covered.Busiest) > 0 {
		parts := make([]string, 0, len(covered.Busiest))
		for _, text := range covered.Busiest {
			parts = append(parts, fmt.Sprintf("%s(%d)", text, covered.Counts[text]))
		}
		fmt.Fprintf(a.out, "最忙的规则 %s\n", strings.Join(parts, " > "))
	}
	return nil
}

// diff compares two snapshots.
func (a *app) diff(args []string) error {
	set := flags("diff")
	oldFrom := set.String("old", "last", "旧快照")
	newFrom := set.String("new", "fresh", "新快照")
	if err := parse(set, args); err != nil {
		return err
	}
	old, err := a.which(*oldFrom)
	if err != nil {
		return err
	}
	fresh, err := a.which(*newFrom)
	if err != nil {
		return err
	}
	r, err := report.Compare(old, fresh)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "变化\t旧\t新\t路径")
	for _, item := range r.Items {
		where := item.Path
		if item.Was != "" {
			where = item.Was + " -> " + item.Path
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			item.Change, model.SizeLabel(item.OldSize), model.SizeLabel(item.NewSize), where)
	}
	w.Flush()
	fmt.Fprintf(a.out, "旧快照 %d 条，新快照 %d 条，未变 %d 条，差异 %d 处\n",
		r.OldCount, r.NewCount, r.Same, r.Total())
	fmt.Fprintf(a.out, "按类型 %s\n", strings.Join(r.Lines(), "，"))
	fmt.Fprintf(a.out, "净增 %s，一致 %t\n", model.SizeLabel(r.Grew()), r.Quiet())
	return nil
}

// verify checks a snapshot against a manifest.
func (a *app) verify(args []string) error {
	set := flags("verify")
	said := set.String("manifest", "last", "清单：last、fresh 或清单文件路径")
	actual := set.String("tree", "fresh", "实际树：fresh、last 或清单文件路径")
	if err := parse(set, args); err != nil {
		return err
	}
	saidTree, err := a.which(*said)
	if err != nil {
		return err
	}
	actualTree, err := a.which(*actual)
	if err != nil {
		return err
	}
	check, err := report.Verify(manifest.Of(saidTree), actualTree)
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "路径\t说明")
	for _, f := range check.Findings {
		fmt.Fprintf(w, "%s\t%s\n", f.Path, f.Why)
	}
	w.Flush()
	fmt.Fprintf(a.out, "看了 %d 条，一致 %d 条，问题 %d 条，问题 %d 类\n",
		check.Looked, check.Clean, len(check.Findings), check.Tally.Kinds())
	if lines := check.Tally.Lines(); len(lines) > 0 {
		fmt.Fprintf(a.out, "按类别 %s\n", strings.Join(lines, "，"))
	}
	if !check.Ok() {
		return errs.New(errs.CodeMismatch,
			"the tree does not agree with the manifest on %d path(s)", len(check.Findings))
	}
	fmt.Fprintln(a.out, "树与清单一致")
	return nil
}

// ruleOf reads a pruning rule off the flags.
func ruleOf(set *flag.FlagSet, older *int, bigger *int64, under, ext *string, keep *int) prune.Rule {
	_ = set
	return prune.Rule{
		OlderThan:  *older,
		BiggerThan: *bigger,
		Under:      *under,
		Ext:        *ext,
		KeepNewest: *keep,
	}
}

// plan prints what a pruning rule would take out.
func (a *app) plan(args []string) error {
	set := flags("plan")
	from := set.String("from", "", "读哪份快照")
	older := set.Int("older", 0, "多少天没写")
	bigger := set.Int64("bigger", 0, "大于多少字节")
	under := set.String("under", "", "位于哪个目录下")
	ext := set.String("ext", "", "哪种扩展名")
	keep := set.Int("keep", 0, "保留最新的几个")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	p, err := prune.Of(t, t.TakenAt, ruleOf(set, older, bigger, under, ext, keep))
	if err != nil {
		return err
	}
	w := a.table()
	fmt.Fprintln(w, "大小\t距今\t路径\t因为")
	for _, c := range p.Chosen {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			model.SizeLabel(c.Size), model.AgeLabel(c.Age), c.Path, c.Why)
	}
	w.Flush()
	fmt.Fprintf(a.out, "看了 %d 个文件，选中 %d 个，占 %s\n",
		p.Looked, p.Count(), model.SizeLabel(p.Bytes))
	if len(p.Kept) > 0 {
		fmt.Fprintf(a.out, "保留最新的 %d 个：%s\n", len(p.Kept), strings.Join(p.Kept, " "))
	}
	return nil
}

// prune applies a pruning rule to a snapshot in memory.
func (a *app) prune(args []string) error {
	set := flags("prune")
	from := set.String("from", "", "读哪份快照")
	older := set.Int("older", 0, "多少天没写")
	bigger := set.Int64("bigger", 0, "大于多少字节")
	under := set.String("under", "", "位于哪个目录下")
	ext := set.String("ext", "", "哪种扩展名")
	keep := set.Int("keep", 0, "保留最新的几个")
	out := set.String("out", "", "把修剪后的快照写到哪个清单文件")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	before := t.Count()
	beforeBytes := t.Bytes()
	p, err := prune.Of(t, t.TakenAt, ruleOf(set, older, bigger, under, ext, keep))
	if err != nil {
		return err
	}
	went, err := prune.Apply(t, p)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "修剪前 %d 条、%s\n", before, model.SizeLabel(beforeBytes))
	fmt.Fprintf(a.out, "选中 %d 个，真正拿掉 %d 个\n", p.Count(), went)
	fmt.Fprintf(a.out, "修剪后 %d 条、%s\n", t.Count(), model.SizeLabel(t.Bytes()))
	for _, c := range p.Chosen {
		fmt.Fprintf(a.out, "拿掉 %s（%s，%s）\n", c.Path, model.SizeLabel(c.Size), c.Why)
	}
	if *out != "" {
		if err := store.SaveTree(*out, t); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "已写到 %s\n", *out)
	}
	return nil
}

// sum prints one fingerprint over a whole snapshot.
func (a *app) sum(args []string) error {
	set := flags("sum")
	from := set.String("from", "", "读哪份快照")
	if err := parse(set, args); err != nil {
		return err
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s\t%s\t%d 条\n", report.Sum(t), t.Root, t.Count())
	return nil
}

// save writes a snapshot out as a manifest file.
func (a *app) save(args []string) error {
	set := flags("save")
	from := set.String("from", "", "读哪份快照")
	out := set.String("out", "", "写到哪个清单文件")
	if err := parse(set, args); err != nil {
		return err
	}
	if strings.TrimSpace(*out) == "" {
		return errs.New(errs.CodeUsage, "save needs an -out")
	}
	t, err := a.which(*from)
	if err != nil {
		return err
	}
	if err := store.SaveTree(*out, t); err != nil {
		return err
	}
	size, err := store.Size(*out)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "已写 %s：%d 条，%s\n", *out, t.Count(), model.SizeLabel(size))
	return nil
}

// load reads a manifest file back.
func (a *app) load(args []string) error {
	set := flags("load")
	in := set.String("in", "", "读哪个清单文件")
	if err := parse(set, args); err != nil {
		return err
	}
	if strings.TrimSpace(*in) == "" {
		return errs.New(errs.CodeUsage, "load needs an -in")
	}
	m, err := store.Load(*in)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, m.Head())
	fmt.Fprintf(a.out, "条目 %d 个，文件 %d 个，合计 %s\n",
		m.Count(), m.Files(), model.SizeLabel(m.Bytes()))
	shown := m.Sorted()
	if len(shown) > 5 {
		shown = shown[:5]
	}
	for _, e := range shown {
		fmt.Fprintf(a.out, "  %s\t%s\t%s\n", e.Kind, model.SizeLabel(e.Size), e.Path)
	}
	return nil
}

// walk records what is under a real directory.
func (a *app) walk(args []string) error {
	set := flags("walk")
	dir := set.String("dir", ".", "走哪个目录")
	rules := set.String("rules", "", "规则文件")
	fingerprint := set.Bool("fingerprint", false, "是否给文件算指纹")
	depth := set.Int("depth", 0, "最深走几层，0 表示不限")
	out := set.String("out", "", "把结果写到哪个清单文件")
	if err := parse(set, args); err != nil {
		return err
	}
	rs, err := match.NewSet(nil)
	if err != nil {
		return err
	}
	if *rules != "" {
		rs, err = scan.RulesFile(*rules)
		if err != nil {
			return err
		}
	}
	result, err := scan.Walk(*dir, scan.Options{
		Ignore:      rs,
		Fingerprint: *fingerprint,
		MaxDepth:    *depth,
		TakenAt:     time.Now().In(model.Beijing),
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "走完 %s：条目 %d 个，文件 %d 个，目录 %d 个\n",
		result.Tree.Root, result.Tree.Count(), result.Tree.Files(), result.Tree.Dirs())
	fmt.Fprintf(a.out, "跳过 %d 条（其中目录 %d 个），太深 %d 条，读不了 %d 条\n",
		result.Skipped, result.SkippedDirs, result.Deep, len(result.Unreadable))
	names := result.Tree.Paths()
	sort.Strings(names)
	if len(names) > 5 {
		names = names[:5]
	}
	for _, p := range names {
		fmt.Fprintln(a.out, "  "+p)
	}
	if *out != "" {
		if err := store.SaveTree(*out, result.Tree); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "已写到 %s\n", *out)
	}
	return nil
}
