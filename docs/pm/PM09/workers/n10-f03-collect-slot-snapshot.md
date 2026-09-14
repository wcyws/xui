# N10-F03 — CollectSlotSnapshot

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：N10-F03 `CollectSlotSnapshot()`。

目标：在 PM09-owned `internal/node/metrics/**` 实现最小 typed collector，直接消费 N07-F01 public provider
seam，并返回既有 `internal/node/state/slots.SlotPair`。

包含的 Function IDs：仅 N10-F03。

输入/输出与调用接口：逻辑输入无；输出 `slots.SlotPair`；直接 callee N07-F01 `GetSlots()`；直接 caller
N10-F06（只记录调用边，本任务不实现 caller）。collector 必须对 provider 恰一次调用，并原样返回 exact
pair/error。

主要代码路径与允许修改的代码路径：仅 `internal/node/metrics/**`。

允许修改的文档路径：`docs/pm/PM09/workers/n10-f03-collect-slot-snapshot.md` 与
`docs/pm/PM09/README.md`。PM README 只更新本任务 Active/Ready handoff 事实；跨出这些路径先报 PM09。

只读依赖：`internal/node/slots/**`、`internal/node/state/slots/**`、`internal/node/state/core/**`、
`migrations/node/core/**`、`migrations/node/slots/**`。不得复制 SlotPair DTO、slot invariant、DB lifecycle、IPC
handler 或 serialization；不得修改 PM08/shared 路径或 migrations。

错误行为：provider error identity 原样返回，不 wrap、吞错、fallback、retry 或转换。

## Ready handoff

- 实现：`internal/node/metrics/slot_snapshot.go` 提供 `SlotProvider`、`SlotSnapshotCollector`、
  `NewSlotSnapshotCollector` 和 `CollectSlotSnapshot()`；collector 只调用 N07-F01 `GetSlots()` 一次，
  原样返回 `stateslots.SlotPair` 与 error。
- 组合证据：`TestSlotSnapshotCollectorUsesProductionStateComposition` 真实执行
  `statecore.OpenStateDB` → `statecore.MigrateStateDB`（core v1 + slot v4）→ `stateslots.SlotRepo` →
  `nodeslots.SlotService` → collector，并验证生产 seed 的空 A/B `SlotPair`。
- focused proof：success/error identity 与 provider 恰一次调用分别由
  `TestSlotSnapshotCollectorReturnsExactPairAndCallsProviderOnce` 和
  `TestSlotSnapshotCollectorReturnsProviderErrorIdentityAndCallsProviderOnce` 覆盖。
- 验证：`gofmt` 已执行；`go test ./internal/node/metrics ./internal/node/slots ./internal/node/state/core ./internal/node/state/slots ./migrations/node/core ./migrations/node/slots` 通过；对应包 `go vet` 通过；`git diff --check` 通过。
- 修改链/调用关系/数据流：N10-F03 → N07-F01 `GetSlots()` → N03-F06 `SlotRepo.GetPair()`；真实
  migration 先建立 state DB，再由 repo 读取并由 service 转发至 collector，链路闭环且无持久化副作用。
- GitHub：实现提交 `446c24e4fdd82c5744d22c11c1635021d5de73d5` 已推送到唯一 branch
  `pm09/n10-f03-collect-slot-snapshot`；唯一产品 PR [#807](https://github.com/wcyws/xui/pull/807)，关联
  Function Issue [#806](https://github.com/wcyws/xui/issues/806) 与 PM tracking [#805](https://github.com/wcyws/xui/issues/805)。
- workaround / functional debt / blocker：无。

## PM09 验收与合并

- PM09 fixed-head review：accepted head `b962ed7cf8edaa3c7c903d52e0f59703207be3da`，无 findings；允许路径、
  Function ID、Issue/PR、provider/caller 边界与无范围扩张均核对通过。
- PM09 独立验证：在 exact head 执行非缓存 focused tests、相同相关包 `go vet` 与
  `git diff --check origin/main...HEAD` 全部通过。
- 产品 PR #807 已以 merge commit `5f9e20300d78d4a73d59dfdf1dd7f0036776f1e7` 合入 `main`；N10-F03
  修改链、调用关系和数据流完成，无 workaround、functional debt 或 blocker。

完成证明：

1. focused unit proof：exact SlotPair 返回、provider 恰一次调用；exact error identity 返回、provider 恰一次调用；
2. production composition proof：真实 state DB core v1 + slot v4 migration → SlotRepo → SlotService → collector；
3. `gofmt`、focused `go test`、相关 package `go vet`、`git diff --check`；
4. Ready handoff 说明修改链、调用关系和数据流闭环，无 workaround/functional debt/blocker。

GitHub：PM tracking #805；Function Issue #806；唯一分支 `pm09/n10-f03-collect-slot-snapshot`；一个产品 PR。

不在本任务处理：N10-F06、N10-F01/N10-F02/N10-F04/N10-F05/N10-F07 或其他 Function；NodeSnapshot
DTO/JSON、telemetry IPC、N02-F10、IPC/JSON 绕回、accept/serve/startup composition、Xray/systemd、额外
schema、fallback/retry/防御性扩张、Zcode。

文档整理：启动、Ready handoff 前检查本任务 current 与证据；只迁移直接相关内容，历史位置与索引由 PM09
验收时处理。不得只追加日期或“待整理”。

上下文规则：按 [docs/README](../../../README.md) 唯一启动链与 [PM/Worker 路由](../../../routes/PM_INDEX.md)恢复，再读取本任务技术证据；相关历史对象 `docs/archive/2026-08-27_PM09_DASHBOARD_POLLING_CONTRACTS.md` 只按相关性展开。

文档冲突：无。发现新 schema/signature/shared ownership/产品含义需求时立即停止，写明路径、影响和所需
裁决，沿 Worker → PM09 → Supervisor 上报，不自行猜测。
