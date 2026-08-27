# N03-F02 production Slot migration composition correction — lifecycle archive

- PM Session：`01a040ac-445f-7de2-82b6-82e1075eabf0`
- Worker Session：`01a040b0-621b-7da1-8ef6-9b20aba3bbfe`（`gpt-5.6-luna / max`，root 自有完全访问环境）
- baseline：`768acbe759ebf386060d7f545b3f32044a583f47`
- Issue / PR：#794 CLOSED / #795 MERGED；tracking #21 OPEN
- implementation commits：`a03e414685292c5ca1eefe8689e23cba326ca7cd`、
  `35446c3a1ffb8c1a0f7a61ca590c5754f91c7490`
- accepted/final head：`3d3f486b2c0ec140205a4337f7e94a1da1aa58fa`
- merge commit：`fff482d9266e1b9135f38a83b372804ce68e6435`
- 实际产品路径：`internal/node/state/core/migrate.go`、`internal/node/state/core/migrate_test.go`

唯一 runner 现在显式消费 core v1 + slot v4 definitions；fresh、legacy core-only upgrade 与 replay 均由真实
`core.MigrateStateDB` 证明，且 PM08 public `SlotRepo.GetPair` 读取 A/B empty seed。首轮 Spec finding 由同一
Worker/branch/PR 补齐 legacy replay proof；最终 Standards 0 hard/0 smells、Spec 0 findings，PM fresh focused
test/race、affected vet、gofmt/diff/path audit 全部 PASS。没有修改 slot schema、PM08 路径、catalog、go.mod/sum
或其他 Function，没有新增 fallback/registry/init/抽象或实现 N07-F01。

启动时 Worker 因 PM worktree 占用产品分支而以 detached HEAD materialize，按合同未改文件；PM 释放分支后同一
Session/worktree 重新附着并 GREEN，没有创建第二个 Worker/branch。PR merge 后远端产品分支已删除；Worker
Session 已归档，系统 worktree `/root/.codex/worktrees/706d/xui` 与 local product branch 已在确认 clean 后回收。
PM docs-only closeout branch/PR 也在合并后删除并回收。N07-F01 前的 composition blocker 已真实解除，但 N07-F01
本身仍未实现，留给 PM08 后续正式 lifecycle；PM01 未启动下一 Function。
