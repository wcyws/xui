# PM00 — Controller Platform, Store Core & Task Runtime

- 建议波次：Wave 1
- 范围规模：41 个 Function ID / 114 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。

## 边界

**负责：**
- `go.mod`
- `cmd/xpanel-controller`
- `internal/contracts/result`
- `internal/contracts/errors`
- `internal/contracts/task`
- `internal/controller/app`
- `internal/controller/tasks`
- `internal/controller/httpapi/common`
- `internal/controller/httpapi/tasks`
- `internal/controller/store/core`
- `internal/controller/store/tasks`
- `migrations/controller/core`
- `migrations/controller/tasks`

**不负责：**
- 领域业务 Repository/handler
- Node 运行时实现
- Xray 语义与编译

## 输入与交付

**主要输入：** 当前产品和架构基线；领域装配消费已交付的对应 PM provider。

**主要交付：**
- 建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 启动与生命周期** — C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08
2. **SQLite 与迁移核心** — C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34
3. **Task Engine 与任务编排** — C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10
4. **HTTP common 与 task adapters** — C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57, C02-F76

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C00 | 8 | C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08 |
| C01 | 13 | C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34 |
| C02 | 10 | C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57, C02-F76 |
| C06 | 10 | C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：** 平台基础无业务 PM 前置；本次 Draft GET composition 依赖已合并 PM17 C02-F17 / C10-F01及 PM04 C09-F08，与同一 DB 的既有 Draft/Client repositories。

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Controller 状态与任务信息流 | `remnawave/panel` | 观察中心化节点管理对象和任务反馈；不采用其通信拓扑 |

实现前先实际查阅适用参考源码/模板，优先复用已登记缓存；结合 XUI 合同择优，记录 commit、文件与采用/拒绝原因。参考冲突或查后仍无法决定才沿 Role 链升级。

## 建议起步

0. `GO-SCAFFOLD` — 初始化 `go.mod`、三个 `cmd/` 入口目录和最小包树；不实现领域行为。
1. `C00-F01` — `LoadControllerConfig(path, env)`
2. `C01-F01` — `Migrate(ctx)`
3. `C01-F02` — `WithTx(ctx, fn)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 平台提供 caller-owned DB、唯一迁移 runner、Task 及 HTTP composition；领域配置持久化由 PM17、额度账本由 PM10负责，PM00不吸收领域规则。
- Push/API 的接收或 Task 建立不等于节点已生效；Task 必须承载 PM07/PM08 返回的真实阶段与结果，最终结果通过真实 HTTP/IPC 链路交给 PM16。
- Controller 离线不使节点服务退出；polling/telemetry 缺失或初始化失败不阻塞 HTTP/API/SPA，read side 明确 unavailable。

## 当前状态

已交付 runnable Controller/config/key/HTTPS/embed/HTTP composition、共享错误/结果与 SQLite 基础；有效启动合同见 [runnable contract](workers/controller-runnable-config-startup-contract-640.md)。远端已交付 Task repository、创建、handler registry、runner、读取/列表与 failed-task retry；通用 `GET /api/v1/tasks?limit=N`（C02-F76，必填正整数 limit）及详情已接真实持久化链。[RetryTask 证据](https://github.com/wcyws/xui/blob/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM00/workers/C06-F08.md)保留旧 failed Task，仅以原 kind、nullable node ID、opaque payload 创建新 queued Task；不据此推断调度、取消、日志或 artifact 已完成。

[Dashboard production composition 证据](https://github.com/wcyws/xui/blob/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM00/workers/C28-F01-production-composition.md)确认 migration 2007 与 persisted Snapshot reader 已接入真实 Controller/HTTP。可信 Snapshot 缺失时仍为 unavailable；持续采集/polling是否闭合须按真实 provider另核。

[Draft PATCH composition #1279](https://github.com/wcyws/xui/issues/1279) / [PR #1280](https://github.com/wcyws/xui/pull/1280) 已合并，保留同一 DB/transactor → Draft repository/service → Services → BuildRouter → `PATCH /api/v1/nodes/{id}/draft` 的保存能力。完整接口及独立验收见 [任务证据](workers/draft-patch-composition.md)；保存只表示中心持久化，不表示节点应用。本轮不重做。

本轮 [#1295](https://github.com/wcyws/xui/issues/1295) / [PR #1296](https://github.com/wcyws/xui/pull/1296) 补强 C00-F04/C02-F01，已完成真实 Draft GET 装配并通过独立验收；合并及分支收口事实见 [tracking #17](https://github.com/wcyws/xui/issues/17)。同一 DB/transactor/Draft+Client repositories → NewGetService（NewNodeClientListReader）→ Services.DraftReader → NewGetHandler → GET /api/v1/nodes/{id}/draft。响应沿 provider DraftView；缺行初始化 version1，已有完整 Draft 不变；F08失败保留已提交初始化，不承诺跨读取快照或节点应用。精确范围、接口、验证见 [本次任务](workers/draft-get-composition.md)。

[独立验收](https://github.com/wcyws/xui/pull/1296#issuecomment-5660742091)固定 `9d7f56c05ada9504f1fb2b77d00f8825a53a5b88`，19项 app/router 顶层测试及格式/范围检查通过；真实生产迁移SQLite初始化、完整Draft不变、绑定视图、F08 404与初始化保留/reopen均有证据。先用只读SQL证明行已存在，避免测试GetOrCreate自行补行。唯一Worker `01a09ed5-f57c-7a23-bb79-ebec2c8253cf`，actual assigned `f6d8/xui`、Terra/max/danger-full-access/never，自然 completed/error=null后归档且archived list确认；最终 `f689b7681a595dc8fc6dee3414a2ca0f91206bd7` 干净detached，无 Active Worker。验收/Worker-final产品树 app `b4f71628901cb5a649d5e4055fd05cbe304dfb2e`、httpapi `8e5d36642b10ec858bd2be72c73c09a1d799dcd7`一致。无workaround或授权未完成债。

已交付编译预览链（#1286）：已有同 DB/transactor 的 Draft/Client repositories → `NewPreviewService` → `Services.DraftCompiler` → `NewCompileHandler` → `POST /api/v1/nodes/{id}/draft/compile`。请求 `{}`，目标/Core/API/patch 仅读保存 Document；响应完整编译产物/JSON/Trace，成功与失败均不写 Draft、不推进版本/applied。只做装配，不新增 DTO、领域编译/保存规则、默认端口、Profile 或 override。[独立验收](https://github.com/wcyws/xui/pull/1286#issuecomment-5655586117)在 fixed `af29b73f9d7a9e6b03029809784748018fec42d8` 通过17项相关顶层测试及格式/路径检查，证明真实PATCH保存、Client/Binding编译为JSON/Trace、成功/失败后完整Draft不变及数据库重开；app树 `3511699b7ebb3f46f9d835ac1c2808e273c65e2b`、httpapi树 `a80899207a89d3ce1bda54b2b5ea56c80ade526e` 与Worker一致。接口与证据维护于 [本次任务](workers/draft-compile-composition.md)。

正式 PM00 `01a09ebd-9efb-7891-9917-2747d2c4b790` 使用实际 assigned `b78e/xui`；Astra/medium/danger-full-access/never、capi 自有 HOME/CODEX_HOME/config/auth、sudo uid0、GitHub wcyws 已核验。上一轮 compile #1286 已交付，不重做；有效接口与验证索引保留。

Zcode: none（composition root 禁投；复用现有 3x-ui Reference ID，Reserve #287 的新增 ID 条件未触发）。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM00/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [Draft GET 真实 Controller 装配](workers/draft-get-composition.md)
  - [编译预览真实 Controller 装配](workers/draft-compile-composition.md)
  - [Draft PATCH 真实 Controller 装配](workers/draft-patch-composition.md)
  - [c00-f01-controller-config-644](workers/c00-f01-controller-config-644.md)
  - [c00-f02-foreign-keys-correction-130](workers/c00-f02-foreign-keys-correction-130.md)
  - [c00-f03-nodes-composition-140](workers/c00-f03-nodes-composition-140.md)
  - [c00-f03-run-controller-migrations-78](workers/c00-f03-run-controller-migrations-78.md)
  - [c00-f04-build-controller-172](workers/c00-f04-build-controller-172.md)
  - [c00-f05-f06-embedded-command-652](workers/c00-f05-f06-embedded-command-652.md)
  - [c00-f05-f06-start-controller-646](workers/c00-f05-f06-start-controller-646.md)
  - [c00-f05-https-coordinator-650](workers/c00-f05-https-coordinator-650.md)
  - [c00-f05-startup-preflight-648](workers/c00-f05-startup-preflight-648.md)
  - [c01-f01-migrate-45](workers/c01-f01-migrate-45.md)
  - [c01-f02-withtx-52](workers/c01-f02-withtx-52.md)
  - [c01-f05-health-48](workers/c01-f05-health-48.md)
  - [c02-f01-build-router-165](workers/c02-f01-build-router-165.md)
  - [c02-f01-c00-f04-node-create-composition-320](workers/c02-f01-c00-f04-node-create-composition-320.md)
  - [common-result-error](workers/common-result-error.md)
  - [concrete-http-server-631](workers/concrete-http-server-631.md)
  - [controller-runnable-config-startup-contract-640](workers/controller-runnable-config-startup-contract-640.md)
  - [dashboard-summary-router-wiring-627](workers/dashboard-summary-router-wiring-627.md)
  - [http-common-adapters](workers/http-common-adapters.md)
  - [c00-f02-open-controller-db-50](c00-f02-open-controller-db-50.md)
