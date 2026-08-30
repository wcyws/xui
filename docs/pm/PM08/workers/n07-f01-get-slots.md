# N07-F01 — `GetSlots()`

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：已交付并完成产品 lifecycle 收口；无 Active Worker。
- Function IDs：N07-F01。
- PM tracking：#41；Function Issue：#798；product PR：#799。
- 唯一产品分支：`pm08/n07-f01-get-slots`。
- 基线：`main@dcd310da161bd78c61ec7aee82f1aa0d291f8b48`。

## Fresh startup verification

- Session/Thread：`01a040cc-6473-74c0-abf3-03603c91cc8a`；Role：PM08 唯一正式 Worker；模型：`gpt-5.6-luna`；reasoning：`max`。
- Linux 用户/HOME：`root` / `/root`；Codex HOME：`/root/.codex`；filesystem：`danger-full-access`；approval：`never`。
- 系统分配 cwd/worktree：`/root/.codex/worktrees/4874/xui`；未访问或写入共享 `/work/xui` 及其他 Role worktree。
- 分支：`pm08/n07-f01-get-slots`，upstream：`origin/pm08/n07-f01-get-slots`；HEAD 起始提交：
  `43ce8b3c9f16db72bf6393f127f59f41700cdf45`。
- fresh `origin/main`：`dcd310da161bd78c61ec7aee82f1aa0d291f8b48`；该 baseline 是当前 HEAD 的祖先。
- Function Issue：[#798](https://github.com/wcyws/xui/issues/798) OPEN；PM tracking：[#41](https://github.com/wcyws/xui/issues/41) OPEN；启动核验时该分支无 PR，后续已建立产品 PR [#799](https://github.com/wcyws/xui/pull/799)。
- 初始 detached HEAD 是 Codex 创建机制的正常结果；经 PM 明确授权后已在本 worktree 绑定既有唯一产品分支，未创建或改名分支。
- Fresh 代码确认 `internal/node/slots` 尚不存在；`internal/node/state/slots` 已提供 `SlotPair`、`NewSlotRepo` 和 public `GetPair()` seam，N03-F02 composition 已提供 `OpenStateDB`/`MigrateStateDB` 的真实集成入口。

## 目标与合同

在 `internal/node/slots/**` 实现 public N07-F01 service。注入现有 PM08 public
`GetPair() (state/slots.SlotPair, error)` seam；`GetSlots()` 调用该 seam 恰一次，并原样返回同一个
`SlotPair` 或同一个 error。

不得 seed、repair、fallback、改写、吞错、打开/迁移/关闭 DB，也不得复制 `Slot`、`CoreSlot`、`SlotPair`
DTO。最多一个 active 的保证来自已合入的 slot schema/repository，service 不重复实现 invariant。

## 路径与边界

- 允许代码：`internal/node/slots/**`。
- 允许文档：`docs/pm/PM08/**`。
- 只读消费：`internal/node/state/slots/**`。
- 禁止修改：state repository、migrations、PM01 路径、active catalogs、global current/routes、`go.mod/go.sum`、
  N02-F10、N10-F03、N03-F07/F08/F09、其他 N07 Function、Xray/systemd/IPC、Zcode。
- fresh 代码若证明必须扩大路径或合同冲突，写明精确位置、影响和选择，立即报 PM；不得自行扩大。

## 最小完成证据

- public seam 单元测试证明 success 时 A/B/Active 精确原样返回、provider error identity 原样透传、
  `GetPair` 恰调用一次；
- 至少一个真实 production composition integration：`OpenStateDB -> MigrateStateDB -> NewSlotRepo -> GetSlots`，
  证明 fresh A/B empty pair 可达且没有新增副作用；
- focused test/race、affected vet、gofmt、diff-check 与严格路径审计；不扩张无关矩阵、安全审计或全仓修复。

## 文档与 lifecycle

Worker 在本文件保存 Session、分支/Issue/PR、实现、验证和 Ready handoff 证据，阶段性去重 current；只有相关
历史需要迁移时才更新 PM08 archive index。PM 负责 tracking、fixed-head Standards/Spec review、同一 Worker/
分支返修、合并、Function closeout，以及 Session/branch/worktree 回收。N07-F01 合入后只能声称 provider
service 可用；N02-F10/N10-F03 callers 仍由各自 Function lifecycle 实现。不自动启动下一 Function。

## Implementation and RED/GREEN evidence

- RED（baseline）：fresh `origin/main@dcd310da161bd78c61ec7aee82f1aa0d291f8b48` 的
  `internal/node/slots` 不存在；catalog 仅登记 N07-F01，provider service 尚未落盘。
- GREEN：在 `internal/node/slots/service.go` 新增 `PairProvider`、`SlotService`、`NewSlotService` 和
  public `GetSlots()`；实现只有一次 `pairProvider.GetPair()` 调用，原样返回 pair/error，不接触 DB lifecycle、
  seed、repair、fallback、DTO 或 invariant。
- 测试实际路径：`internal/node/slots/service_test.go`。public seam 测试覆盖完整 A/B/Active 精确值、provider
  error identity 和一次调用；production composition 测试覆盖
  `OpenStateDB -> MigrateStateDB -> NewSlotRepo -> GetSlots` 的 fresh empty A/B pair，并确认
  `core_slots`/`schema_migrations` 行数不变。
- 允许路径审计：实现/测试仅在 `internal/node/slots/**`；文档仅在本任务文件；未修改 state repository、migrations、
  callers、其他 Function、active catalog、global current/routes、go.mod/go.sum 或 Zcode。
- workaround/技术债：无；N02-F10/N10-F03 callers 仍未实现且未声称可用。

## Verification

- `go test ./internal/node/slots -count=100` — PASS。
- `go test -race ./internal/node/slots -count=20` — PASS。
- `go vet ./internal/node/slots` — PASS。
- `gofmt -w internal/node/slots/service.go internal/node/slots/service_test.go` — PASS；随后 `gofmt -d` 无差异。
- `git diff --check` — PASS。

## Ready handoff

- 当前 branch：`pm08/n07-f01-get-slots`，upstream：`origin/pm08/n07-f01-get-slots`；Function Issue #798、tracking #41
  均 OPEN；产品 PR：[#799](https://github.com/wcyws/xui/pull/799) OPEN，base `main`。
- Accepted product implementation head：`255e14bfa3d3c3d5093cdf3c693489fdda257467`。
- 首轮 Ready documentation head / review anchor：`bf0047628ed510f67399c629f6af45e4c5a5cc22`；该提交不是最终
  repair head。最终 repair head 由 PM 在本轮 push 后 fresh 记录。
- fixed-head review 前交付范围仅为 N07-F01 provider service；待 PM 在同一 branch/PR 上完成 Standards/Spec review、
  必要返修和合并。本 Worker 不合并 PR、关闭 Issue、回收 branch/worktree 或启动下一 Function。

## PM final review and closeout

- 首轮 fixed head `bf0047628ed510f67399c629f6af45e4c5a5cc22`：产品 Standards/Spec PASS；PM 独立
  focused ×100、race ×20、affected vet、gofmt、diff-check PASS。发现 3 个文档/PR metadata 一致性 finding。
- 同一 Worker/Session/branch/PR 完成文档返修；final reviewed PR head
  `f9172d1fe765fa7cff336ca0953bdc4ba21fa559`，返修 diff 仅为 PM08 文档，全部 finding 关闭；最终
  Standards/Spec PASS，无 retained judgement call。
- 产品 PR #799 merge commit：`c8ce9be2bc90fa417d1f38be637a9763ecbb7d95`；Function Issue #798 CLOSED，
  tracking #41 保持 OPEN。Worker Session 已归档；clean assigned worktree 与本地/远端 branch 均已回收。
- 最终能力边界：N07-F01 provider service 可用；N02-F10/N10-F03 callers 仍未实现。无 workaround、functional
  technical debt 或遗留 blocker；不自动启动下一 Function。
