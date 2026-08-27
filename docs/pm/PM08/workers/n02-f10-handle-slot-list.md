# N02-F10 — `HandleSlotList(req)`

- 状态：PM intake、fresh 核验与任务 current 已完成；等待唯一正式 Worker 启动验收。
- Function IDs：N02-F10 only。
- PM tracking：[#41](https://github.com/wcyws/xui/issues/41)；Function Issue：
  [#802](https://github.com/wcyws/xui/issues/802)；产品 PR：待首个实现提交后创建。
- 唯一实现分支：`pm08/n02-f10-handle-slot-list`。
- baseline：`origin/main@51d027382efab96222618ba32da1c5c052d562be`。

## 目标与数据流

在 PM08-owned `internal/node/ipc/deployment/**` 实现最小 read-only N02-F10 handler，并把它真实注册到现有
`internal/node/ipc/common.CommandRegistry`：

```text
N02-F03 CommandRegistry.HandleCommand
  -> registry lookup `slot.list`
  -> PM08 HandleSlotList handler decodes command.CommandRequest
  -> N07-F01 SlotService.GetSlots()
  -> existing state/slots.SlotPair
  -> JSON wire data / existing N02-F03 wire error
```

输入为既有 `command.CommandRequest`，输出为既有 `state/slots.SlotPair` JSON；command name 为 `slot.list`，
诊断 event 为 `CMD_SLOT_LIST`。handler 对合法 request 调用 N07-F01 provider 恰一次。成功序列化原 SlotPair；
provider error 不吞、不替换，由 N02-F03 已有 error mapping 形成 wire error。请求 version validation 仍由
N02-F04/N02-F03 seam 负责。

## Fresh verified dependencies

- active catalog：N02-F10 / PM08 / transport / 3 points，直接 caller N02-F03，直接 callee N07-F01；active
  edges 精确包含 `N02-F03 -> N02-F10` 与 `N02-F10 -> N07-F01`。全表仍为 543 Functions / 1602 points /
  649 edges。
- N07-F01 `SlotService.GetSlots()` 已在 main 可用，注入 `GetPair()` 并原样返回 pair/error。
- N03-F02 production migration runner 已显式组合 node core v1 与 slot v4 Definitions。
- `internal/contracts/command` 已提供 `CommandRequest`/`Handler`；
  `internal/node/ipc/common.CommandRegistry.HandleCommand` 已完成 request decode、version check、registry dispatch、
  JSON wire response 与 safe error mapping。
- N02-F10 与 N10-F03 production symbols 均不存在；GitHub 创建前无独立 N02-F10 Issue/PR/branch。

## 允许路径与 ownership

- 主要产品/测试路径：`internal/node/ipc/deployment/**`。
- 为真实 N02-F03 caller integration 必需时，最小修改既有 command seam/测试路径：
  `internal/contracts/command/**`、`internal/node/ipc/common/**`；修改前必须核对 PM01 ownership，只允许注册/
  dispatch integration 所必需的最小变化，不复制 dispatcher。
- 文档：本文件与 `docs/pm/PM08/README.md`。
- 只读消费：`internal/node/slots/**`、`internal/node/state/slots/**`、`migrations/node/**`、active catalog。
- 若实际实现要求扩大共享路径、修改共享 contract/DTO、改变业务语义或出现 ownership 冲突，停止并向 PM
  精确报告路径、影响和待裁决项；不得自行扩大。

## 明确排除

不得实现或修改 N10-F03、N02-F09/N02-F11、其他 N02/N07 Function、accept/serve loop、Agent startup
composition、Xray/systemd、额外 DTO/schema、slot invariant、DB open/migrate/close、fallback、retry、防御性
扩张或 Zcode。不得假装完整用户可达 IPC startup 已存在。

## 最小完成证据

- handler 解码真实 `CommandRequest`，合法请求调用 N07-F01 provider 恰一次并序列化 exact SlotPair；
- malformed handler input 返回带 `CMD_SLOT_LIST` 的稳定 request error；
- provider domain error identity 到达真实 N02-F03 `CommandRegistry.HandleCommand` wire error；
- 用真实 `RegisterCommand` 和 `HandleCommand` 证明 `slot.list` caller integration，不复制 dispatcher；
- focused test、必要 race、affected vet、gofmt、`git diff --check` 与允许路径审计；不扩张无关测试矩阵。

## 文档与 lifecycle

Worker 按 `docs/README.md` 唯一启动链读取 Worker task current；仅按本任务需要展开 N07-F01 Worker 历史与
PM08 archive 的 N07-F01 索引，不读取 Zcode 或其他历史。Worker 在本文件阶段性整理 Session、实现、验证、
PR 与 Ready handoff 证据，并保持 current 可独立恢复；只有相关历史需要迁移时才向 PM 提交 PM08 archive
精确更新建议。PM 是唯一管理者，负责 fixed-head Standards/Spec review、同一 Worker/branch/PR 返修、合并、
Issue/tracking/README、branch/worktree/Session 和 PM lifecycle 收口。冲突链为 Worker -> PM -> Supervisor。
