# N07-F01 — `GetSlots()`

- 状态：PM 启动准备；正式 Worker 尚未创建。
- Function IDs：N07-F01。
- PM tracking：#41；Function Issue：#798；product PR：待建立。
- 唯一产品分支：`pm08/n07-f01-get-slots`。
- 基线：`main@dcd310da161bd78c61ec7aee82f1aa0d291f8b48`。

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
