# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

修剪快照直接报 INTERNAL：说拿之前 28 条、拿掉了 1 条、拿之后还是 28 条，帮我修掉。

从快照里拿掉一个条目的规矩是：拿完之后快照少一条，那个路径查不到了，其余条目的相对顺序不变，字节数也跟着减。现在的表现（演示快照 28 条、6.1M）：

1. kuaizhao prune -older 30 退出码 1，打出 INTERNAL: the snapshot held 28 entry(s), reported 1 removal(s), and now holds 28；
2. 造一份 5 条的小快照 [a.md b.md c.md d.md e.md]，拿掉 c.md 之后还是 5 条，列出来是 [a.md b.md d.md e.md e.md]——c.md 确实没了，可最后一条 e.md 出现了两次；
3. 从五个位置分别拿一条，五次都还是 5 条；拿最后一条 e.md 之后它还在；
4. 一条一条拿三次（a.md、c.md、e.md），三次之后还是 6 条，列出来是 [b.md d.md f.md f.md f.md f.md]——每拿一次，末尾那条就多一份；
5. 一次拿掉三个（其中一个不存在）报「拿掉 2 个」，但快照还是 5 条；
6. 字节数也不对：一份 100+200+300 的快照拿掉那个 100 字节的文件之后报 800 字节，应该是 500；
7. 把 4 条全拿掉，快照还剩 4 条，列出来是 [d.md d.md d.md d.md]；只有一条的快照拿掉那一条之后还剩 1 条；
8. 造 40 条拿掉一半（20 条），拿完还是 40 条，其中 f39.md 出现了 21 次；
9. 拿掉一个目录及其内容（docs 加两个文件，共 3 条）之后，快照从 5 条变成 5 条，列出来是 [web web/c.png web/c.png web/c.png web/c.png]；
10. 拷贝出来的快照不受影响、拿一个不存在的路径照样报「没拿掉」——这两条是对的；
11. 只算不动的 kuaizhao plan 完全正常；kuaizhao prune -out <文件> 因为报错，连清单都没写出来，随后 load 那个文件报 NOT_FOUND。

复现：造一份 5 条的快照，拿掉中间那条，看还剩几条。

期望行为：
- 拿掉一条之后快照恰好少一条，那个路径查不到；
- 任何条目都不许在快照里出现两次，末尾那条尤其只能出现一次；
- 从五个位置分别拿、连着拿三次、一次拿多个、全部拿掉、只有一条时拿掉、40 条拿一半、拿掉一个目录及其内容，条数都要对上，且不许有重复；
- 拿掉之后剩下的条目顺序不变：[a.md b.md c.md d.md e.md] 拿掉 c.md 得到 [a.md b.md d.md e.md]；连着拿 a.md / c.md / e.md 得到 [b.md d.md f.md]；
- 字节数跟着减：600 字节的快照拿掉 100 字节的文件之后是 500；
- 一次拿多个时返回的「真正拿掉几个」要等于条数的减少量；
- 拷贝独立、拿不存在的路径返回「没拿掉」这两条现有结果不许变。

仓库里已有覆盖这个行为的测试。修完请保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：vance1028/kuaizhao-02
- 仓库地址：https://github.com/vance1028/kuaizhao-02.git
- parent SHA：b3658a6c88ad57808fd19c3ca6cdd19e6be5e132

## 复现步骤

```bash
git clone -- https://github.com/vance1028/kuaizhao-02.git bug-repro
cd bug-repro
git checkout --detach b3658a6c88ad57808fd19c3ca6cdd19e6be5e132
go test ./internal/tree/ -run TestDrop -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/tree/ -run TestDrop -count=1 -v
=== RUN   TestDropReallyTakesTheEntryOut
    drop_behavior_test.go:40: the snapshot holds 5 entry(s), want 4: a removal has to shorten the slice, not just fill the hole
    drop_behavior_test.go:49: the snapshot holds [a.md b.md d.md e.md e.md], want [a.md b.md d.md e.md]
--- FAIL: TestDropReallyTakesTheEntryOut (0.00s)
=== RUN   TestDropLeavesNoEntryTwice
    drop_behavior_test.go:68: e.md is in the snapshot 2 times
    drop_behavior_test.go:72: the last entry e.md is in the snapshot 2 time(s), want 1
--- FAIL: TestDropLeavesNoEntryTwice (0.00s)
=== RUN   TestDropFromEveryPlace
    drop_behavior_test.go:84: after dropping a.md (place 1) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping b.md (place 2) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping c.md (place 3) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping d.md (place 4) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping e.md (place 5) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:89: after dropping e.md it is still there
--- FAIL: TestDropFromEveryPlace (0.00s)
=== RUN   TestDropOneAfterAnother
    drop_behavior_test.go:103: after 1 removal(s) the snapshot holds 6 entry(s), want 5
    drop_behavior_test.go:103: after 2 removal(s) the snapshot holds 6 entry(s), want 4
    drop_behavior_test.go:103: after 3 removal(s) the snapshot holds 6 entry(s), want 3
    drop_behavior_test.go:110: the snapshot holds [b.md d.md f.md f.md f.md f.md], want [b.md d.md f.md]
--- FAIL: TestDropOneAfterAnother (0.00s)
=== RUN   TestDropAllReportsWhatWent
    drop_behavior_test.go:126: the snapshot holds 5 entry(s), want 3
--- FAIL: TestDropAllReportsWhatWent (0.00s)
=== RUN   TestDropKeepsTheSizesHonest
    drop_behavior_test.go:138: after dropping a 100 byte file the snapshot holds 800 byte(s), want 500
--- FAIL: TestDropKeepsTheSizesHonest (0.00s)
=== RUN   TestDropEverything
    drop_behavior_test.go:149: the snapshot holds 4 entry(s), want 0
    drop_behavior_test.go:152: the snapshot still lists [d.md d.md d.md d.md]
--- FAIL: TestDropEverything (0.00s)
=== RUN   TestDropTheOnlyEntry
    drop_behavior_test.go:162: the snapshot holds 1 entry(s), want 0
--- FAIL: TestDropTheOnlyEntry (0.00s)
=== RUN   TestDropTheLastEntry
    drop_behavior_test.go:172: the snapshot holds 3 entry(s), want 2
    drop_behavior_test.go:175: c.md is still in the snapshot
--- FAIL: TestDropTheLastEntry (0.00s)
=== RUN   TestDropOfALongSnapshot
    drop_behavior_test.go:195: the snapshot holds 40 entry(s), want 20
    drop_behavior_test.go:206: f39.md is in the snapshot 21 times
--- FAIL: TestDropOfALongSnapshot (0.00s)
=== RUN   TestDropUnderADirectory
    drop_behavior_test.go:228: the snapshot holds 5 entry(s), want 2
    drop_behavior_test.go:233: the snapshot holds [web web/c.png web/c.png web/c.png web/c.png], want [web web/c.png]
--- FAIL: TestDropUnderADirectory (0.00s)
=== RUN   TestDropDoesNotTouchAClone
--- PASS: TestDropDoesNotTouchAClone (0.00s)
=== RUN   TestDropWhatIsNotThere
--- PASS: TestDropWhatIsNotThere (0.00s)
FAIL
FAIL	kuaizhao/internal/tree	0.002s
FAIL

```

stderr：

```text
warning: internal/tree/drop_behavior_test.go has type 100755, expected 100644
warning: internal/tree/drop_behavior_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/tree/ -run TestDrop -count=1 -v
=== RUN   TestDropReallyTakesTheEntryOut
    drop_behavior_test.go:40: the snapshot holds 5 entry(s), want 4: a removal has to shorten the slice, not just fill the hole
    drop_behavior_test.go:49: the snapshot holds [a.md b.md d.md e.md e.md], want [a.md b.md d.md e.md]
--- FAIL: TestDropReallyTakesTheEntryOut (0.00s)
=== RUN   TestDropLeavesNoEntryTwice
    drop_behavior_test.go:68: e.md is in the snapshot 2 times
    drop_behavior_test.go:72: the last entry e.md is in the snapshot 2 time(s), want 1
--- FAIL: TestDropLeavesNoEntryTwice (0.00s)
=== RUN   TestDropFromEveryPlace
    drop_behavior_test.go:84: after dropping a.md (place 1) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping b.md (place 2) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping c.md (place 3) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping d.md (place 4) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:84: after dropping e.md (place 5) the snapshot holds 5 entry(s), want 4
    drop_behavior_test.go:89: after dropping e.md it is still there
--- FAIL: TestDropFromEveryPlace (0.00s)
=== RUN   TestDropOneAfterAnother
    drop_behavior_test.go:103: after 1 removal(s) the snapshot holds 6 entry(s), want 5
    drop_behavior_test.go:103: after 2 removal(s) the snapshot holds 6 entry(s), want 4
    drop_behavior_test.go:103: after 3 removal(s) the snapshot holds 6 entry(s), want 3
    drop_behavior_test.go:110: the snapshot holds [b.md d.md f.md f.md f.md f.md], want [b.md d.md f.md]
--- FAIL: TestDropOneAfterAnother (0.00s)
=== RUN   TestDropAllReportsWhatWent
    drop_behavior_test.go:126: the snapshot holds 5 entry(s), want 3
--- FAIL: TestDropAllReportsWhatWent (0.00s)
=== RUN   TestDropKeepsTheSizesHonest
    drop_behavior_test.go:138: after dropping a 100 byte file the snapshot holds 800 byte(s), want 500
--- FAIL: TestDropKeepsTheSizesHonest (0.00s)
=== RUN   TestDropEverything
    drop_behavior_test.go:149: the snapshot holds 4 entry(s), want 0
    drop_behavior_test.go:152: the snapshot still lists [d.md d.md d.md d.md]
--- FAIL: TestDropEverything (0.00s)
=== RUN   TestDropTheOnlyEntry
    drop_behavior_test.go:162: the snapshot holds 1 entry(s), want 0
--- FAIL: TestDropTheOnlyEntry (0.00s)
=== RUN   TestDropTheLastEntry
    drop_behavior_test.go:172: the snapshot holds 3 entry(s), want 2
    drop_behavior_test.go:175: c.md is still in the snapshot
--- FAIL: TestDropTheLastEntry (0.00s)
=== RUN   TestDropOfALongSnapshot
    drop_behavior_test.go:195: the snapshot holds 40 entry(s), want 20
    drop_behavior_test.go:206: f39.md is in the snapshot 21 times
--- FAIL: TestDropOfALongSnapshot (0.00s)
=== RUN   TestDropUnderADirectory
    drop_behavior_test.go:228: the snapshot holds 5 entry(s), want 2
    drop_behavior_test.go:233: the snapshot holds [web web/c.png web/c.png web/c.png web/c.png], want [web web/c.png]
--- FAIL: TestDropUnderADirectory (0.00s)
=== RUN   TestDropDoesNotTouchAClone
--- PASS: TestDropDoesNotTouchAClone (0.00s)
=== RUN   TestDropWhatIsNotThere
--- PASS: TestDropWhatIsNotThere (0.00s)
FAIL
FAIL	kuaizhao/internal/tree	0.084s
FAIL

```

stderr：

```text
warning: internal/tree/drop_behavior_test.go has type 100755, expected 100644
warning: internal/tree/drop_behavior_test.go has type 100755, expected 100644

```

## 通过条件

通过标准：
1. 定向复现命令在修复后全部通过：go test ./internal/tree/ -run TestDrop -count=1 -v
2. 全量回归通过：go test ./... -count=1（本仓库全量可跑，未做范围收敛）
3. go build ./...、go vet ./... 与 go test ./... 均通过
4. 仓库自带的 Dockerfile 仍可 docker build --target runtime 成功并 docker run <image> overview 起来
5. 断言的是公开行为：拿掉一条后条数恰好少一、剩下的路径逐项等于预期、没有任何路径出现两次、从五个位置分别拿都少一条、连着拿三次条数逐次下降、一次拿多个时返回值等于条数减少量、全部拿掉后为空、只有一条时拿掉后为空、拿掉最后一条后它查不到、40 条拿一半后剩 20 条且 20 个路径互不相同、拿掉一个目录及其内容后逐项等于 [web web/c.png]、字节数跟着减，以及拷贝独立与拿不存在路径的两条现有行为
6. 不得通过修改或跳过测试、放宽断言使结果变绿
7. 不得靠「拿完之后再去一次重」来掩盖：用例断言条数恰好少一且顺序逐项对上，去重补不回被覆盖的位置关系；也不得靠「每次拿完重建整个切片」之外的方式绕过条数断言
8. 不得改动 internal/prune 的自查来迁就：那条自查（拿之前、报了几条、拿之后三者对上）是对的，internal/prune 的用例已单独覆盖
