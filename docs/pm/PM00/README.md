# PM00 — Controller Platform, Store Core & Task Runtime

本文件只保存 PM00 的领域边界和仍会消费的 current。Function、points 与调用边按需查询
[`active_function_ownership.csv`](../../catalog/active_function_ownership.csv) 和
[`active_call_edges.csv`](../../catalog/active_call_edges.csv)；已完成任务的细节在 `workers/`、GitHub 与 Git，
其中旧启动提示和状态不再执行。

## 负责

- Controller 配置、构造、启动、HTTP/HTTPS 生命周期与命令入口；
- shared result/error/task contracts、Task runtime 与 HTTP common；
- Controller SQLite core、migration runner、transaction 与 task repository；
- `cmd/xpanel-controller`、`internal/controller/app`、`internal/contracts/{result,errors,task}`、
  `internal/controller/{tasks,httpapi/common,httpapi/tasks,store/core,store/tasks}` 及对应 migration。

不负责领域 Repository/handler、Node runtime、Xray 模型或编译。领域 migration 由 owning PM 提供，PM00
只维护唯一 runner 和 production composition。

## 协作

- 上游无业务 PM 前置；下游 PM 消费 shared contracts、DB core、task 与 HTTP common。
- production provider 缺失时必须真实返回 unavailable，不加 mock/no-op；共享 contract 只有一个 owner。
- Reference 仅在具体问题需要时查 `remnawave/panel`，记录采用与拒绝，不做整库 intake。

## Current

- C06-F08 `RetryTask(ctx, taskID)` is the sole Active PM00 Function on branch
  `pm00/C06-F08-retry-task`, tracked by Issue [#1164](https://github.com/wcyws/xui/issues/1164) and PM tracking
  [#17](https://github.com/wcyws/xui/issues/17). Its frozen contract preserves the failed Task while creating one
  new queued Task through C01-F28 → C06-F08 → C06-F01/C01-F27; it copies only kind, nullable node ID, and opaque
  payload, never runs automatically or changes wire/state contracts. Worker current and acceptance evidence live in
  [`workers/C06-F08.md`](workers/C06-F08.md); the one formal Active Worker is Session
  `01a094c8-79da-79a3-a893-c2cfd385247d` in `/root/.codex/worktrees/6b79/xui`.
- C28-F01 production adoption is accepted by PM00 at implementation head `b011851` in PR [#1156](https://github.com/wcyws/xui/pull/1156); PM00 staged the production SPA and passed the real `runController`/HTTP verification (migration current `2007`, 16-route HTTP startup, persisted ready response, clean cancellation). Issue [#1155](https://github.com/wcyws/xui/issues/1155), Worker evidence [`workers/C28-F01-production-composition.md`](workers/C28-F01-production-composition.md). The existing Snapshot migration is registered and production Dashboard composition now uses the real configured Node repository plus persisted SnapshotRepo; no product debt.
- C02-F76 `HandleListTasks(w,r)` 已由 PM00 验收并通过 PR
  [#1121](https://github.com/wcyws/xui/pull/1121) 交付：通用 `GET /api/v1/tasks?limit=N` 要求必填正整数
  `limit`，消费 C28-F04，沿现有 Task wire/error 合同返回完整有序 Task，并闭合至真实 SQLite 的 production
  composition。实现证据见 [`workers/C02-F76.md`](workers/C02-F76.md) 与 Issue
  [#1120](https://github.com/wcyws/xui/issues/1120)。范围不含 Dashboard 专用 endpoint、UI、filters、
  pagination token 或 Task lifecycle 支线；PM00 当前无 Active Worker。
- C06-F09 `ListTasks(ctx, filter)` 已由 PM00 验收并随 PR
  [#1112](https://github.com/wcyws/xui/pull/1112) 交付：service seam 把 exact `TaskFilter` 与 caller context
  透传给 C01-F34 一次，并原样返回 provider 的完整有序结果和 error；实现证据见
  [`workers/C06-F09.md`](workers/C06-F09.md) 与 Issue
  [#1111](https://github.com/wcyws/xui/issues/1111)。范围不含 composition、HTTP/Web/dashboard、
  limit/pagination、log/artifact/scheduler/cancel/retry，也未改变 C06-F10 constructor；PM00 当前无 Active Worker。
- C01-F34 `TaskRepo.List(ctx, filter)` 已由 PM00 验收并通过 PR
  [#1110](https://github.com/wcyws/xui/pull/1110) 交付：真实 SQLite read leaf 只接受 bounded
  node/kind/status filter，按用户裁决固定 `updated_at DESC, id DESC`，完整返回持久化 Task。实现证据见
  [`workers/C01-F34.md`](workers/C01-F34.md) 与 Issue
  [#1109](https://github.com/wcyws/xui/issues/1109)。范围不含 service、composition、router、HTTP/Web、
  migration、Task log/artifact/scheduler；PM00 当前无 Active Worker。
- C02-F56 `HandleGetTask(w,r)` was accepted by PM00 and delivered via PR
  [#1107](https://github.com/wcyws/xui/pull/1107): Issue
  [#1106](https://github.com/wcyws/xui/issues/1106), branch `pm00/C02-F56-handle-get-task`, frozen contract in
  [`workers/C02-F56.md`](workers/C02-F56.md). Implementation commit `6ad3f42` delivers production
  `GET /api/v1/tasks/{id}`, the HTTP-only `success` → `succeeded` mapping, real Task read composition, and router
  registration. No Task list/events/log/artifact/cancel/retry/scheduler work is included; unfinished debt is none.
  PM00 currently has no Active Worker.
- C06-F10 `GetTask(ctx, taskID)` 已由 PM 验收，记录在 Issue
  [#1103](https://github.com/wcyws/xui/issues/1103)，PR [#1104](https://github.com/wcyws/xui/pull/1104)，branch
  `pm00/C06-F10-get-task`，冻结合同见
  [`workers/C06-F10.md`](workers/C06-F10.md)。本能力只通过窄接口读取 C01-F28 并完整返回持久 Task；不包含
  HTTP/Web、状态映射、production composition、List/Log/Artifact/Cancel/Retry。
- C06-F03 `RunTask(ctx, taskID)` 已由 PM 验收，记录在
  [`workers/C06-F03.md`](workers/C06-F03.md)，Issue [#1100](https://github.com/wcyws/xui/issues/1100)，PR
  [#1101](https://github.com/wcyws/xui/pull/1101)，branch `pm00/C06-F03-run-task`。范围仅闭合
  `Get → running → registered Handler → success/failed`，不包含调度、取消、日志、artifact、HTTP/Web 或
  production composition。
- C06-F02 `RegisterHandler(kind, handler)` 已提供 process-local Task handler registry：重复 kind 明确失败并
  保留原 handler，known/unknown lookup 为后续 C06-F03 提供最小 seam；实现证据见
  [`workers/C06-F02.md`](workers/C06-F02.md) 与 PR
  [#1098](https://github.com/wcyws/xui/pull/1098)。本能力不包含 runner/composition 或 Task 状态机，且未处理
  catalog `success` 与 web `succeeded` 漂移。
- C01-F29 `TaskRepo.UpdateStatus(ctx, taskID, status, phase, progress)` 已提供 caller-owned SQLite 状态更新
  leaf；关联 [#1068](https://github.com/wcyws/xui/issues/1068) 与 PR
  [#1069](https://github.com/wcyws/xui/pull/1069)，实现证据见
  [`workers/C01-F29.md`](workers/C01-F29.md)。本 leaf 原样持久化 caller-supplied status/phase/progress
  并返回完整 Task，不定义 terminal literal 或状态机。
- C01-F28 `TaskRepo.Get(ctx, taskID)` 已提供 caller-owned DB 上的单条只读 Task 查询：按 exact non-empty
  ID 保真返回九个持久字段、nullable NodeID、opaque payload 与 RFC3339Nano 时间，missing 返回 typed
  not-found 并保留 cause；不使用 transaction，不泄露 payload。实现证据见
  [`workers/C01-F28.md`](workers/C01-F28.md) 与 [#1065](https://github.com/wcyws/xui/pull/1065)。
- C06-F01 `CreateTask(kind, nodeID, payload)` 已提供最小 task creation service：校验 caller 输入，生成
  一次 opaque ID，构造 queued 初态并恰好调用一次 C01-F27，完整返回持久化 Task；不包含 consumer、
  runner、registry、HTTP 或 production composition。实现证据见
  [`workers/C06-F01.md`](workers/C06-F01.md) 与 [#1063](https://github.com/wcyws/xui/pull/1063)。
- C01-F27 `TaskRepo.Create(ctx, task)` 已提供最小 Task record、Controller migration
  `2006/create_tasks` 与 caller-owned transaction Create leaf；direct consumer C06-F01 可使用 public seam，
  但 runner/registry、HTTP、artifact/log 均不在该能力内。实现证据见
  [`workers/C01-F27.md`](workers/C01-F27.md) 与 [#1061](https://github.com/wcyws/xui/pull/1061)。
- C01-F03 `BackupControllerDB(dest)` 已提供打开中 WAL-mode Controller SQLite 的一致性快照，返回
  C27-F01 打包所需的目标路径；不包含 Restore、HTTP、Task/artifact 或 schema。
- Controller production migration composition test 已覆盖 Node migration 2005 与 `node_ssh_host_keys`；该测试
  集成只确认既有 composition 结果，不改变 schema、provider 或 production code，也不代表 PM02 provider 或
  C05-F02 已收口。
- runnable Controller、持久 SecretCodec 输入、HTTP/HTTPS、embedded SPA、真实命令与关停链已合入；精确
  行为只认 [`PRODUCT.md`](../../core/PRODUCT.md)、[`ARCHITECTURE.md`](../../core/ARCHITECTURE.md) 和代码。
- 不从本文件选择下一 Function。恢复时先查 active catalog、tracking issue、main 和代码，再建立一个最小
  Worker 任务；已完成 PR/commit/test 流水只去 GitHub、Git 或对应 `workers/` 文件查。

## 完成责任

PM00 验收自己的 Worker、合并普通产品 PR、维护本文件和 tracking。每次收口删除过时状态；只有已落实且
仍值得追溯的证据才保留，禁止继续在本文件堆 PR、Session、hash 和测试流水。
