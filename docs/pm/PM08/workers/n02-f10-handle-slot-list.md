# N02-F10 — `HandleSlotList(req)`

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：已交付并完成产品 lifecycle 收口；无 Active Worker。
- Function IDs：N02-F10 only。
- PM tracking：[#41](https://github.com/wcyws/xui/issues/41)；Function Issue：
  [#802](https://github.com/wcyws/xui/issues/802) CLOSED；产品 PR：[#803](https://github.com/wcyws/xui/pull/803)
  MERGED。
- 唯一实现分支：`pm08/n02-f10-handle-slot-list`。
- baseline：`origin/main@51d027382efab96222618ba32da1c5c052d562be`。

## Fresh Worker startup and implementation status

- Session：`01a041ef-fbcd-7c71-aa15-afb022752efd`；Role：PM08 唯一正式 Worker；模型：`gpt-5.6-luna`；reasoning：`max`。
- Linux 用户/HOME：`root` / `/root`；Codex HOME：`/root/.codex`；filesystem：`danger-full-access`；approval：`never`。
- 系统分配 cwd/worktree：`/root/.codex/worktrees/6a9b/xui`；未访问或写入共享 `/work/xui` 及其他 Role worktree。
- PM setup/current commit：`aafa2f707eae0d4c9c89f8e03a897cc4c559e776`；PM 启动验收提交：`bbdb2b682692fed4d8070409f116ba774de3726c`；本 detached HEAD 已 fresh fetch 并 fast-forward 包含该提交；未覆盖 PM 文档。
- 产品实现 commit：`2dffda145ad5541c6d666869ff8048332dffc65e`；实现与后续 task-current/handoff 文档均在同一唯一任务分支；后续修订仍只推送 `HEAD:pm08/n02-f10-handle-slot-list`。
- 唯一实现分支/远端 upstream：`pm08/n02-f10-handle-slot-list` / `origin/pm08/n02-f10-handle-slot-list`；本地按 Codex 分配保持 detached，不绑定第二本地分支。
- fresh `origin/main`：`51d027382efab96222618ba32da1c5c052d562be`；Function Issue [#802](https://github.com/wcyws/xui/issues/802) OPEN；PM tracking [#41](https://github.com/wcyws/xui/issues/41) OPEN；启动核验时尚无 N02-F10 产品 PR 或重复实现分支。
- active catalog fresh 精确确认 N02-F10 / PM08 / transport / 3 points，直接边为 `N02-F03 -> N02-F10`、`N02-F10 -> N07-F01`；N07-F01 provider、N03-F02 migration composition 和 common command seam 均已存在。

### Current implementation

- 仅新增 `internal/node/ipc/deployment/slot_list_handler.go` 与对应 focused test；未修改 shared command/common seam、slot/state、migration、catalog 或其他 Function。
- `NewSlotListHandler` 解码真实 `command.CommandRequest`，合法请求调用 `SlotListProvider.GetSlots()` 恰一次，原样 JSON 序列化既有 `state/slots.SlotPair`，并原样返回 provider error。
- malformed handler input 返回带 `CMD_SLOT_LIST` 的稳定 domain request error；真实 `CommandRegistry.RegisterCommand` + `HandleCommand` 测试覆盖成功 wire data 和 provider domain error wire mapping。
- 当前无产品语义、ownership、依赖或路径 blocker；不声称 accept/serve loop 或 Agent startup composition 已可用。

## Verification evidence to date

- `go test ./internal/node/ipc/deployment -count=100`：PASS。
- `go test -race ./internal/node/ipc/deployment -count=20`：PASS。
- `go vet ./internal/node/ipc/deployment`、`gofmt -d`（无差异）、`git diff --check`：PASS。
- common registry/HandleCommand 相关 focused tests `-count=20`：PASS；整包 `go test ./internal/node/ipc/common -count=1` 仅失败于既有 root 环境 permission probe（`TestListenUnixSocketRejectsSymlinkAndAmbiguousProbe/permission_probe`，root 下 chmod 权限探测返回 nil），本任务未修改 common，非 N02-F10 回归。

## Ready handoff

- 产品 PR [#803](https://github.com/wcyws/xui/pull/803) OPEN，base `main`，唯一 head `pm08/n02-f10-handle-slot-list`（包含实现 commit `2dffda145ad5541c6d666869ff8048332dffc65e`），GitHub 最近 fresh 状态 `CLEAN` / `MERGEABLE`；PR 标题、Issue、tracking 和 task current 均一致为 PM08/N02-F10。
- Function Issue [#802](https://github.com/wcyws/xui/issues/802) OPEN（PR 使用 `Closes #802`）；PM tracking [#41](https://github.com/wcyws/xui/issues/41) OPEN（PR 使用 `Relates to #41`）。无重复 N02-F10 Issue/PR/实现分支。
- 可复现闭环：`CommandRegistry.RegisterCommand("slot.list", NewSlotListHandler(service))` → `HandleCommand` → handler 解码 `command.CommandRequest` → N07-F01 `SlotService.GetSlots()` → N03-F06 `GetPair()` → exact `SlotPair` JSON；provider domain error 由 common wire mapping 原样呈现 code/message/context。
- Worker 的最终产品修改路径仅为 `internal/node/ipc/deployment/**` 与本 Worker task current；分支同时保留 Worker 启动前 PM 提交的 `docs/pm/PM08/README.md` current 更新，未修改 PM01-owned shared seam、provider/state/migration、catalog、全局 route/index 或其他 Function。无需 PM08 archive/index 迁移建议。
- Ready 后等待 PM 在同一 PR/branch 执行 fixed-head Standards/Spec review、必要返修和验收；本 Worker 不合并 PR、不关闭 Issue、不回收 branch/worktree/Session、不启动下一 Function。

## PM final review

- 首轮 fixed head `a72961afe5f1ac97ccebeef5c33472999f03a0d7`：产品 Standards/Spec、允许路径、调用关系和
  数据流闭环 PASS。PM 独立通过 deployment focused ×100、race ×20、common registry/HandleCommand focused
  ×20、affected vet、gofmt 与 diff-check。
- 首轮仅有 2 个 task-current 时态/术语 finding；同一 Worker/Session/branch/PR 只修改本文件两处文案，repair
  head `e360a3aa44953082ab2f486b7101dd7ac843ef65`，产品代码与测试未变化。最终 Standards/Spec PASS，无 retained
  judgement call、workaround、functional technical debt 或 blocker。
- 产品 PR #803 final reviewed head `449e58211f07686673ac28ecb15c6a8f35df0319`，merge commit
  `efd84e5f5004e667a966bbb2fc4a6d2040a2903b`；Function Issue #802 CLOSED，tracking #41 保持 OPEN。
  Worker Session 已归档，clean assigned worktree 与远端产品分支已回收；PM closeout 后回收本地产品分支。
  最终无 workaround、functional technical debt 或 blocker；N10-F03 和其他 Function 未启动。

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
