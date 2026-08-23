# PM00 — Controller Platform, Store Core & Task Runtime

- 建议波次：Wave 1
- 范围规模：40 个 Function ID / 111 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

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

**主要输入：** 当前产品和架构基线，无业务 PM 前置。

**主要交付：**
- 建立 Controller 启动、共享结果/错误、HTTP common、SQLite 核心、Task Engine 与 Task Repository。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 启动与生命周期** — C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08
2. **SQLite 与迁移核心** — C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34
3. **Task Engine 与任务编排** — C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10
4. **HTTP common 与 task adapters** — C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C00 | 8 | C00-F01, C00-F02, C00-F03, C00-F04, C00-F05, C00-F06, C00-F07, C00-F08 |
| C01 | 13 | C01-F01, C01-F02, C01-F03, C01-F04, C01-F05, C01-F27, C01-F28, C01-F29, C01-F30, C01-F31, C01-F32, C01-F33, C01-F34 |
| C02 | 9 | C02-F01, C02-F02, C02-F03, C02-F04, C02-F05, C02-F06, C02-F07, C02-F56, C02-F57 |
| C06 | 10 | C06-F01, C06-F02, C06-F03, C06-F04, C06-F05, C06-F06, C06-F07, C06-F08, C06-F09, C06-F10 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：** 无业务 PM 前置。

**主要调用方：** PM02(25), PM12(19), PM15(16), PM04(14), PM17(12)

**主要被调用方：** PM09(1), PM03(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Controller 状态与任务信息流 | `remnawave/panel` | 观察中心化节点管理对象和任务反馈；不采用其通信拓扑 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

0. `GO-SCAFFOLD` — 初始化 `go.mod`、三个 `cmd/` 入口目录和最小包树；不实现领域行为。
1. `C00-F01` — `LoadControllerConfig(path, env)`
2. `C01-F01` — `Migrate(ctx)`
3. `C01-F02` — `WithTx(ctx, fn)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

### 2026-08-23 runnable Controller production consumer acceptance — PR #657 handoff

- Replacement PM00 从 clean `main == origin/main == 30c8bf4934848e264953566c880442f9d7a9fc2a`
  fresh 消费 PM16 corrective handoff：[#657](https://github.com/wcyws/xui/pull/657) 已合并，final head
  `cfe5193278d9329b89d48309ade38a0991fde032`，[#656](https://github.com/wcyws/xui/issues/656) 已关闭。
  本次 closeout branch 为 `pm00/controller-runnable-final-closeout`，唯一 docs PR
  [#658](https://github.com/wcyws/xui/pull/658)；只做 consumer-side acceptance 与 PM00 生命周期收口，
  无 Worker、产品代码修改、`web/**` 修改、Zcode 或下一 Function。
- `./web/build-production.sh` PASS：fresh npm install/build 完成 59 modules，stale PM00 staging 被清理，
  `web/dist/**` 与 `internal/controller/app/spa/dist/**` 精确一致；随后生成确定路径
  `web/xpanel-controller`（SHA-256
  `6dea54db2ea6ec898e5dd607ff53ed31e3554364ba865278bda6f7b6ec021904`），文件存在且可执行，
  `web/.gitignore:13` 明确忽略，`git ls-files` 确认未提交。
- PM00 在启动前移除外置 `web/dist` 与 staged `index.html`，再以 retained binary、临时 SQLite、HTTP-only
  `127.0.0.1` 高端口及冻结的 32-byte Base64 key 运行真实 smoke：`GET /` 为 `200`；
  `GET /api/v1/dashboard/summary` 为 `503` 且 envelope `error.code=UNAVAILABLE`；未知
  `/api/v1/unknown` 为 `404`；`SIGTERM` 后 `APP_SHUTDOWN component=http` 且进程退出 `0`。这同时证明 runtime
  使用 compile-time embedded staged SPA，不读取 `web/dist` 或 staging filesystem。
- 验收后测试进程、临时 DB/log、`web/dist`、staged generated assets 与 ignored
  `web/xpanel-controller` 均已清理；tracked worktree clean，无生成物进入 Git。fresh task list 仅有 Supervisor
  与本 PM00，无 Active Worker；#654/#657 head branches 已由 merge 自动删除。
- #657 只修复并证明 retained deterministic production binary leaf；不扩大为 polling/telemetry provider、
  更广 Controller 能力或下一 Function。PM00 tracking [#17](https://github.com/wcyws/xui/issues/17) 继续作为
  领域长期 tracking 保持 open；本轮真实下一动作仅为 Supervisor 核对本验收、文档 PR 与 PM00 Session
  生命周期，任何下一 Function 必须另行明确授权。

### 2026-08-23 C00-F05/F06 embedded SPA and runnable command — Issue #652

- 剩余最小 `C00-F05/C00-F06` startup composition 已由唯一正式 Worker Session
  `01a02cca-3060-7243-9a32-1f62c4445941`（`gpt-5.6-luna/max`，`capi` 自有 HOME/CODEX_HOME、
  `sudo -n id` 返回 uid 0、完全访问）完成：real fail-closed compile-time SPA provider 与
  `cmd/xpanel-controller`。Worker Issue [#652](https://github.com/wcyws/xui/issues/652)，branch
  `pm00/c00-f05-f06-embedded-command-652`，baseline
  `b85b3fc0faf44cf255931e16763d7000bd473890`，Worker 交付 head
  `3ce766266bbd2755ba47ac460cda72b35bc2dd1f`，Ready PR
  [#654](https://github.com/wcyws/xui/pull/654)，任务见
  [`workers/c00-f05-f06-embedded-command-652.md`](workers/c00-f05-f06-embedded-command-652.md)。
- PM16-owned production build-script 精确交接已写入 PM16 tracking #5 与 PM00 #17：PM16 只负责 fresh web build、
  clean/copy 到 ignored PM00 staging、校验 `index.html` 后 build real command；PM00 Worker 不修改 `web/**`。
- 本 slice 已闭合 config/key/TLS/embed preflight → DB/migrations → `BuildController` once → fixed transports →
  `StartController` once → signal cancellation/caller DB close；polling/dashboard 保持 optional nil，不添加 fake、
  retry、reload、readiness、plugin 或 sing-box。PM fresh managed Go tests/race/vet、no-index pre-DB failure、real
  staged binary SPA/API/SIGTERM smoke 与 strict allowlist 均 PASS；双轴验收 Standards 0 / Spec 0，Dashboard
  command-level `503 UNAVAILABLE` 证据已补齐。仅余 PM16 production build-script handoff 完成后做最终整链证明。

### 2026-08-23 C00-F05 HTTPS server/coordinator — Issue #650

- `C00-F05` listener composition 已由唯一正式 Worker Session
  `01a02cb6-d798-7a13-923f-d79376738a1a`（`gpt-5.6-luna/max`，`capi` 自有
  `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、`sudo -n id` 返回 uid 0、完全访问）在独立 worktree
  `/home/capi/.codex/worktrees/7c42/xui` 完成；Worker 当前 idle，无第二 Worker。
- Worker Issue [#650](https://github.com/wcyws/xui/issues/650) 已关闭，branch
  `pm00/c00-f05-https-coordinator-650`，baseline
  `a7fd4e4c44e8bd7f96d14929ae03f4b016e01fb2`；实现 commit
  `aed2cc9194d013b2fd31c79478420784670855ee`，Worker 交付 head
  `7893b7ab45acb0b1ae930a17752cc226af65682f`；PR
  [#651](https://github.com/wcyws/xui/pull/651) 已合并为
  `b85b3fc0faf44cf255931e16763d7000bd473890`。任务与证据见
  [`workers/c00-f05-https-coordinator-650.md`](workers/c00-f05-https-coordinator-650.md)。
- 已完成 real HTTPS transport 与固定 HTTP/HTTPS coordinator：一个或两个 transport 共享 handler/child
  context，首个 hard error 取消并等待 sibling，`StartController` 的 `APP_START` 保留精确 component/cause；
  caller-owned DB/codec/SPA/certificate 均不关闭。
- PM fresh focused/race/full Go tests、gofmt、diff-check 与 strict allowlist 均 PASS；双轴验收 Standards 0 /
  Spec 0。Worker 已归档，远端/本地 branch 与独立 worktree 已清理；下一 slice 为 #652。

### 2026-08-23 C00-F05 secret/TLS startup preflight — Issue #648

- `C00-F05` startup preflight 已由唯一正式 Worker Session
  `01a02ca6-0cc9-7d23-b94a-dacb5b2405dc`（`gpt-5.6-luna/max`，`capi` 自有
  `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、`sudo -n id` 返回 uid 0、完全访问）在独立 worktree
  `/home/capi/.codex/worktrees/e383/xui` 完成；Worker 当前 idle，无第二 Worker。
- Worker Issue [#648](https://github.com/wcyws/xui/issues/648)，branch
  `pm00/c00-f05-startup-preflight-648`，baseline
  `48135402e2c6f58da9b42eb360888b97bf3681ea`；实现 commit `46229c1`，Worker 交付 head
  `ced2498e947b435c0cd02300c7a8058be5fbc4fd`，Ready PR
  [#649](https://github.com/wcyws/xui/pull/649)。任务与证据见
  [`workers/c00-f05-startup-preflight-648.md`](workers/c00-f05-startup-preflight-648.md)。
- 已完成真实 SecretCodec env-first/file-fallback 严格 Base64/32-byte 解码与构造，以及 enabled HTTPS
  matching PEM pair 预载；disabled HTTPS 不读文件。所有失败为 `APP_CONFIG_FAILED` precise phase + safe
  wrapped cause，且 secret 不进入 error/log/context。
- PM fresh focused preflight 与 app package tests、gofmt、diff-check、strict allowlist 均 PASS；双轴验收
  Standards 0 / Spec 0。下一最小 slice 在本 PR 合并收口后继续 TLS listener/coordinator；当前无产品 blocker。

### 2026-08-23 C00-F05/C00-F06 StartController lifecycle — Issue #646

- 不可分割的 `C00-F05 + C00-F06` blocking `StartController(ctx, controller)` lifecycle 已由唯一正式 Worker
  Session `01a02c94-5c3d-7b81-8602-4b7407057155`（`gpt-5.6-luna/max`，`capi` 自有
  `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、root group 且 `sudo -n id` 返回 uid 0、完全访问）在
  独立 worktree `/home/capi/.codex/worktrees/5e24/xui` 完成；Worker 当前 idle，无第二 Worker。
- Worker Issue [#646](https://github.com/wcyws/xui/issues/646)，branch
  `pm00/c00-f05-f06-start-controller-646`，baseline
  `ba884d8c56d765a7177efa559c3d3b7c02fcc841`；实现 commit
  `ee4bc56eb7bcbc2a27cc179acd8c99534f829088`，Worker 交付 head
  `ef1135a3df50c783595eed131ce3eab15cf174b3`，Ready PR
  [#647](https://github.com/wcyws/xui/pull/647)。任务与证据见
  [`workers/c00-f05-f06-start-controller-646.md`](workers/c00-f05-f06-start-controller-646.md)。
- 已完成现有 `Controller` → `BuildRouter` once → optional scheduler once → blocking `HTTPServer.Start` once：
  polling 缺失/初始化失败不阻断；server hard failure 取消共享 child context、返回 `APP_START` 并保留 cause；
  parent cancellation 走既有 bounded server exit 与 `APP_SHUTDOWN`。Controller 不关闭 caller-owned 资源。
- PM fresh focused StartController、app package、BuildRouter tests，gofmt、diff-check、strict allowlist 均 PASS；
  PM 双轴验收 Standards 0 / Spec 0。下一最小 slice 在本 PR 合并收口后继续 TLS/coordinator；当前无产品 blocker。

### 2026-08-23 C00-F01 Controller configuration — Issue #644

- `C00-F01 LoadControllerConfig(path, env)` 已由唯一正式 Worker Session
  `01a02c7e-c087-7c70-bcb2-6d4e48d86ddc`（`gpt-5.6-luna/max`，`capi` 自有
  `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`、root group/`sudo -n`、完全访问）在独立 worktree
  `/home/capi/.codex/worktrees/8eef/xui` 实现；Worker 当前已完成并 idle，无第二 Worker。
- Worker Issue [#644](https://github.com/wcyws/xui/issues/644)，branch
  `pm00/c00-f01-controller-config-644`，产品 baseline
  `e81d60d99aadb260254ba6c7ea049d198ead6a66`；实现 commit
  `1c15712a0c9486bc496d24b54cf7c61ff259d8b8`，Worker 交付 head
  `0d0f61e1c8071d2d9607d855afff6c6d0f201e75`，Ready PR
  [#645](https://github.com/wcyws/xui/pull/645)。任务说明与证据见
  [`workers/c00-f01-controller-config-644.md`](workers/c00-f01-controller-config-644.md)。
- 已完成 defaults → optional strict JSON → present environment override、数据库/HTTP/HTTPS/TLS path/
  SecretCodec source 字段、最小 validation、`APP_CONFIG_LOADED` / structured `APP_CONFIG_FAILED`；既有
  `OpenControllerDB` 直接消费相同数据库字段。PM fresh focused 与 app package tests、gofmt、diff-check、
  strict allowlist 均 PASS；PM 双轴验收为 Standards 0 / Spec 0。
- 边界保持：不读取/解码 secret 或 TLS 文件，不实现 embed、listener coordinator、`StartController`、
  signal、DB startup 或 `cmd/xpanel-controller`。下一最小 slice 在本 PR 合并收口后继续；当前无产品 blocker。

### 2026-08-23 runnable Controller configuration/startup contract — Issue #640

- PM00 contract task：仅冻结 runnable Controller configuration/startup contract；唯一 Issue
  [#640](https://github.com/wcyws/xui/issues/640)，branch `codex/pm00-runnable-controller-contract-640`，baseline
  `2a7b0e7017f44f6a2063eacfa7e550d18d4cee93`，唯一 PR
  [#641](https://github.com/wcyws/xui/pull/641)。本任务无 Worker、无产品代码、无 Zcode。
- Frozen contract：[`workers/controller-runnable-config-startup-contract-640.md`](workers/controller-runnable-config-startup-contract-640.md)。
  它固定 JSON < environment precedence、HTTP/HTTPS 独立开关、显式 bind address 与 `80` / `443` 默认端口、
  32-byte Base64 SecretCodec key 的 env-first/file-fallback fail-closed 规则、显式 PEM certificate/key file、PM16
  `web/dist` 到 PM00 compile-time embed provider seam，以及 DB/migrations/BuildController/BuildRouter/real
  listeners/context cancellation/bounded shutdown 的唯一最短链。
- 已裁决与边界：polling/telemetry 继续 optional 且 read side 诚实 `503 UNAVAILABLE`；production SPA 不在运行时
  读取 `web/dist`；不使用 fake/no-op/mock provider。P0 只实现 Xray，本 startup/config 不增加 core selector、
  sing-box 实现、plugin registry 或通用扩展框架。
- 当前无用户产品 blocker。`active_function_ownership.csv` 的 C00-F05/C00-F06 仍保留旧 hard-polling 与
  Controller-close-DB wording，超出 PM00 本任务允许路径；已在合同末尾给出 owning Role 的精确收口要求。
  当前无 Active Worker；合同进入 `main` 且 Supervisor 另行授权前，不创建最小 Worker。
- 下列历史记录继续作为实现证据，不覆盖本节与 fresh Git/GitHub/代码事实。

### 2026-08-20 authoritative current handoff

- 当前无 Active PM00 Worker。PR #620、#622、#628 与 #632 已合入 `origin/main`；最新 concrete HTTP
  lifecycle merge 是 `132512b1db8b8d560c490f2c8f501c2ddd7c90d1`。真实 listener 已证明 SPA `200`、
  Dashboard provider 缺失时 `503 UNAVAILABLE`、取消与 bounded graceful shutdown；仍没有用户可运行的
  `cmd/xpanel-controller`。
- 下一正式 PM00 只先冻结 runnable Controller configuration/startup contract，不直接创建 Worker：HTTP 与
  HTTPS 独立开关，至少启用一个，默认 HTTP `80` 开、HTTPS `443` 关；SecretCodec key 的 file/env 名称、
  优先级、编码、长度和校验；compile-time embedded SPA build/provider boundary；HTTPS certificate/key
  输入及失败行为。
- 已裁决与未决必须分开。SecretCodec key 必须可跨容器 rebuild 迁移，缺失/无效不得静默换钥匙；生产
  SPA 必须嵌入 executable；HTTPS 证书/私钥来源仍未裁决，禁止 fake。若 bind address、配置名称或证书/
  密钥细节仍会改变产品行为，PM00 只返回精确 blocker，由 Supervisor 反馈用户，不发明默认值。
- polling/telemetry 是 optional capability：缺失、初始化失败或尚未实现均不得阻塞 HTTP/API/SPA；read side
  必须诚实 unavailable/not-ready。合同完整并进入 canonical main 后，才派最小 Worker实现真实 command。
- 下列 Issue/PR 小节保留为历史交付证据；其中旧“当前”、旧 branch/lifecycle 或旧 blocker 描述不得覆盖
  本节与 fresh Git/GitHub/Role。

### 历史完成记录

- 历史状态：既有 C00-F03 Nodes composition correction 已由 Supervisor 独立核验，并通过 [PR #142](https://github.com/wcyws/xui/pull/142) 以 merge commit `3a553cfd50896a9ed83e5bfca789408a1e98584c` 合入 `main`；Worker Issue [#140](https://github.com/wcyws/xui/issues/140) 已关闭，远端实现分支 `pm00/c00-f03-nodes-composition` 已删除。Function ID 仍为 C00-F03，不新增 Function/points。
- 历史任务：仅执行合并后 docs-only closeout；不启动相邻 Function。`app.RunControllerMigrations` 现已在 credentials provider 后显式 append Nodes version `2002` / name `create_nodes` provider，并继续消费唯一 PM00 Migrator。
- 历史 Active PM / Worker：无 Active Worker。正式 Worker task `019feed2-c99c-7f82-9502-04b1597fcec0` 已完成、由 PM00 归档且可恢复；历史 RED/GREEN/fixed-head 证据保留在 [`workers/c00-f03-nodes-composition-140.md`](workers/c00-f03-nodes-composition-140.md)、Issue #140 和 PR #142。
- 历史合并证据：RED `4c2f359` 已由 PM00 独立复现；GREEN `f67ff57` 仅新增 Nodes import 与 credentials 后的一条 append；返修后 product fixed head `f8cd30f` 的 PM00 Standards/Spec 为 0/0，同一真实 composition focused test fresh PASS，gofmt/diff-check/allowed-path PASS。Supervisor 已完成独立 gate 并合并；本 closeout 不重复运行产品测试。
- 历史交接/边界：production composition 已闭环为 `RunControllerMigrations → credentials.Definitions → nodes.Definitions → sole PM00 Migrator → caller-owned DB`。未创建 registry/`init()`/配置或 provider abstraction，未改变 migration core、DB lifecycle、Node repository、process entrypoint、C01-F61/C04-F03 或其他 CRUD/service/HTTP/SSH；本 closeout 不启动任何后续项。
- 历史状态：既有 C00-F02 `OpenControllerDB` 的 SQLite FK correction 已通过 [PR #134](https://github.com/wcyws/xui/pull/134) 合并到 `main@41c6a80202b609fb563722e3dde14788efa570a8`，[Issue #130](https://github.com/wcyws/xui/issues/130) 已关闭；Function ID 仍为 C00-F02，不新增 Function/points。production DB 对每个 pooled physical connection 启用 `foreign_keys=ON`，并已直接证明 separately acquired multiple connections 与 close/reopen 后 `PRAGMA foreign_keys=1`。
- 历史任务：C00-F02 correction 生命周期已完成；旧产品 branch `codex/pm00-c00-f02-foreign-keys`、本地产品 branch、正式 PM/Worker worktree 均已回收。PM00 tracking [#17](https://github.com/wcyws/xui/issues/17) 保持开放以追踪 PM00 其余范围。
- 历史 Active PM / Worker：无。正式 PM task `019fee87-2fbb-7f22-8f85-7ac00e2693e5` 与唯一 Worker task `019fee8a-4894-7ca3-b77a-c606d51f5822` 已完成并停止；历史 red/green/固定 head 与命令证据保留在 [`workers/c00-f02-foreign-keys-correction-130.md`](workers/c00-f02-foreign-keys-correction-130.md)、Issue #130 和 PR #134。
- 历史已完成能力：共享 result/error、HTTP common、Controller SQLite migration core、DB Health、既有 DB open seam、C00-F03 credentials 与 Nodes migration composition，以及统一 transaction runner；历史证据分别保留在对应 Worker note、Issue/PR 与 `core/STATUS.md`，不在当前状态重复展开。
- 历史合并证据：Supervisor 独立 gate 后合并 PR #134；最终 PM fixed-head review 为 Standards 0 / Spec 0，fresh direct FK test 与全部 `TestOpenControllerDB_` focused regression 通过，并保持现有 WAL、per-connection busy timeout、Health、failure cleanup、caller-owned DB lifecycle 和 `APP_DB_OPEN` / `DB_OPEN_FAILED` phase/context/cause 语义。本 closeout 不重复运行测试。
- 历史未完成能力：Controller process entrypoint/config/build/start、C01 其余 Store/SQLite functions、Credential Get/ResolveAuth、Node endpoint/repository、SSH、Task Engine/Repository、router 与用户可见 REST。
- 历史下游交接：C00-F02 correction 已解除 SQLite per-connection foreign-key prerequisite；C01-F06 随后由 PR #138 合入，Nodes migration provider 又由本次 PR #142 接入 production composition。PM02/PM04/PM17 继续只贡献领域 migration，不得自建 `schema_migrations`、runner、DB lifecycle 或 driver policy；其余 Node CRUD/service/HTTP/SSH 仍须独立启动。
- 历史交接/技术债：本 correction 当前无新增技术债；DB 仍 caller-owned，repository 继续使用既有 `core.NewTransactor(db)`。真实 `cmd/xpanel-controller` 仍是后续 remaining gate。
- 历史 Active 项：无；C00-F02 FK correction #130 / PR #134 已完成合并与生命周期回收。本 closeout 只同步 PM00 权属状态，不启动 C01-F06 或任何相邻 Function。

### 历史 C02-F01 post-merge closeout — Issue #165

- 当前任务：仅执行 C02-F01 合并后 docs/lifecycle closeout；不启动 C00-F05 或任何相邻 Function。`BuildRouter(services) -> http.Handler` 已由 [PR #166](https://github.com/wcyws/xui/pull/166) 以 merge commit `a8cfd342bc1d49b437b570297ddf486ecc36aa96` 合入 `main`，[Issue #165](https://github.com/wcyws/xui/issues/165) 已 `CLOSED/completed`，live `main == origin/main` 为同一 exact commit。
- 启动事实：`gpt-5.6-luna/max`; cwd `/home/wcyws/.codex/worktrees/f71a/xui`; `uid=1001(wcyws) gid=0(root) groups=0(root),10(uucp),27(sudo)`; `HOME=/home/wcyws`; `CODEX_HOME=/home/wcyws/.codex`; danger-full-access, unrestricted filesystem, approval `never`, isolated worktree.
- Frozen scope：仅五个现有 credential service seams、一个注入的 SPA `http.Handler`、五条 exact `/api/v1/credentials` method/path route、API/SPA separation 和一次 `route_count=6` construction log；不实现 process/config/listener/service/repository/SQLite/SSH/business-error/static-filesystem 或相邻 Function。
- Lifecycle / evidence：正式 Worker Session `019fefd2-d517-7922-8a8a-ccc7ebe9e41b` 已由 PM00 接受并归档，当前 live task list 中不存在该 Worker；没有 Active Worker。Supervisor 在 merged `main` fresh 执行 `go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1` PASS（`ok github.com/wcyws/xui/internal/controller/httpapi 0.003s`）。Worker note：[`workers/c02-f01-build-router-165.md`](workers/c02-f01-build-router-165.md)。本 closeout 无 blocker、无产品代码或测试修改。
- 下游限制/交接：`BuildRouter` 现已存在，但 user-accessible credential REST 仍受 C00-F05 与未来 `cmd/xpanel-controller` 的 config、五个真实 credential services、built `web/dist` concrete SPA handler、HTTP server start/lifecycle/error logging composition 阻塞；本 closeout 不启动或伪造这些能力，不声称 live process。

### 历史 Reviewer-frozen slice — Issue #169

- 2026-08-11 Reviewer 结论见 [`core/REVIEW_2026-08-11_C00_F04_F05_STARTUP_SEAM.md`](../../core/REVIEW_2026-08-11_C00_F04_F05_STARTUP_SEAM.md)：C00-F04 必须先于 C00-F05；下一 PM 为 PM00，第一 Function/slice 为 C00-F04 minimal real composition。
- C00-F04 只构造 `Controller`、required Dependencies、PM00-owned `HTTPServer.Start(ctx, handler) error` 与 `NodePollingScheduler.ScheduleNodePolling(ctx) error` consumer seams，以及同一 migrated caller-owned DB 上的唯一 transactor/repository/五个 real credential services；不启动 HTTP/polling，不实现 command/config/static filesystem/C00-F05/C22-F01/SSH/Compiler/TaskRunner。
- C00-F05 继续被 C00-F04 与 PM09 real C22-F01 provider 阻塞；不得注入 production no-op polling，也不得在 StartController 重复构造 service/repository。user-accessible REST 只有在后续 command/config/DB+migrations/real codec/SPA/server lifecycle 全链闭合后才可声明。

### 历史 C00-F04 post-merge closeout — Issue #172 / PR #173

- 当前任务仅同步 C00-F04 合并后 PM00 docs/GitHub truth；不修改产品代码/测试/global STATUS/user docs，不创建 Worker、不启动新 Function、不合并本 closeout PR。`BuildController(deps) -> *Controller` 已由 [PR #173](https://github.com/wcyws/xui/pull/173) 以 exact merge commit `3c082ee6f30def67a11634566a33f0375f5a8a24` 合入 `main`，[Issue #172](https://github.com/wcyws/xui/issues/172) 已 `CLOSED/completed`；closeout 启动时 `/work/xui main == origin/main` 为同一 commit。
- 已完成能力保持不变：caller-owned 已 open/migrate DB、real `SecretCodec`、concrete SPA handler、PM00-owned HTTP server/scheduler consumer seams；同一 DB 上唯一 transactor、唯一 credential repository 与五个 real credential services，并保留 `httpapi.Services`、server、scheduler。`BuildController` 不调用 BuildRouter/server/polling，不 open/migrate/close DB，不实现 C00-F05/C22-F01/C00-F01、command/config/static filesystem 或其他相邻能力。
- Lifecycle / evidence：正式 Worker Session `019feff6-9897-7b30-8603-991b5df4b39f` 已由 PM00 归档且当前 live task list 中不存在；没有 Active Worker。Supervisor 在 merged `main@3c082ee6f30def67a11634566a33f0375f5a8a24` fresh 执行 `go test ./internal/controller/app -run '^TestBuildController$' -count=1` PASS（`ok github.com/wcyws/xui/internal/controller/app 0.014s`）。Worker note：[`workers/c00-f04-build-controller-172.md`](workers/c00-f04-build-controller-172.md)。本 closeout 不重复运行产品测试。
- 下游限制/交接：下一独立 Function 只可由 Supervisor 后续启动 PM09 real `C22-F01` provider；本 closeout 不启动。C00-F05 在 real C22-F01 可用前继续 blocked，不得注入 production no-op polling；user-accessible REST 仍未因本次 composition 单独闭环。

### C02-F01 + C00-F04 Node create composition post-merge closeout — Issue #320 / PR #328

- 当前任务仅同步已合入的 Node create composition 与 lifecycle truth；不修改产品代码/测试/global STATUS/Reminder，不创建 Worker、不启动下一 Function，也不合并本 closeout PR。Supervisor 已接受 final PR head `80037b60605a1e99e3b39fb4225ba1b90afa0348`，独立 Standards `0` / Spec `0`，并将 [PR #328](https://github.com/wcyws/xui/pull/328) 以 merge commit `5f24fc2cec4c09cb6507ebf47ffe017f06c5a439` 合入 `main`；[Issue #320](https://github.com/wcyws/xui/issues/320) 已 `CLOSED/completed`，tracking [#17](https://github.com/wcyws/xui/issues/17) 保持 `OPEN`。closeout 启动时 `main == origin/main` 为该 exact merge commit。
- 已完成能力：`BuildController` 在 caller-owned、已迁移 DB 上构造唯一 `core.NewTransactor(deps.DB)`，由 credential repository 与真实 C01-F06 Node repository 共享；真实 C03-F01 NodeCreator 进入 `httpapi.Services.NodeCreator`，`BuildRouter` 将 exact `POST /api/v1/nodes` 注册到既有 C02-F09，并将 construction `route_count` 更新为 `7`。完整 composition 为 `BuildController -> real Node repository/NodeCreator -> Services -> BuildRouter -> C02-F09`，无 nil/fake/no-op production provider。
- Supervisor exact-head 与 merged-main focused `TestBuildRouter`、`TestBuildController` 均 PASS；merged main 组合命令 `go test -count=1 ./internal/controller/httpapi/nodes ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/app` 亦 PASS。PM 不在 docs-only closeout 重跑产品测试。既有 controller test fixture 已复用 `OpenControllerDB`，真实满足 C01-F06 foreign-key prerequisite；Worker note：[`workers/c02-f01-c00-f04-node-create-composition-320.md`](workers/c02-f01-c00-f04-node-create-composition-320.md)。
- Lifecycle：唯一正式 Worker Session `019ffb53-96d0-79f3-b9fb-b01e1157016e`（`gpt-5.6-luna/max`）已由 PM00 归档；其 clean worktree `/home/wcyws/.codex/worktrees/0cd1/xui` 在 accepted head 祖先与 worktree clean 检查后安全移除，本地产品分支以非 force `git branch -d` 删除，远端产品分支已由 GitHub 删除。当前无 Active Worker；closeout 分支为 `pm00/c02-f01-c00-f04-node-create-composition-closeout`。
- 边界保持：本合入只闭合真实 Controller composition 到 router/handler；C00-F05/cmd/process 尚未完成，未启动 HTTP/polling，不能声称用户可达 REST。其他 Node CRUD、SSH/deploy/probe/snapshot/telemetry 与 shared abstraction 均未扩张；C00-F05/C22 DAG、C05-F02、C14-F02、C15-F01/F05 blockers 保持不变，无新增技术债。

### 已合并 Controller startup/lifecycle contract — Issue #619 / PR #620

- 当前任务：基于用户最新产品裁决，冻结 C00-F04 consumer correction、C00-F05/C00-F06 lifecycle contract 与 PM09 C22-F01 provider boundary。HTTP/API/SPA 启动不再被 polling/telemetry 阻塞；polling 是 optional capability，缺失或初始化失败必须保持 unavailable/not-ready，禁止 production fake/no-op 或伪造 ready/snapshot。
- PM task/session：`01a01e0e-9608-7ea3-9bec-2810f0bb71f2`，`gpt-5.6-sol/medium`，root 自有 HOME/CODEX_HOME/GitHub，完全访问；isolated worktree `/root/.codex/worktrees/da16/xui`；baseline `75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`；branch `codex/pm00-controller-startup-lifecycle-619`。
- GitHub：tracking [#17](https://github.com/wcyws/xui/issues/17) 保持 open；唯一任务 [#619](https://github.com/wcyws/xui/issues/619) 已创建；重复搜索只命中已关闭且被本次用户裁决覆盖的 #169/#176，没有第二个同义 active Issue。
- Frozen contract/allowed paths：见 [`workers/controller-startup-lifecycle-contract-619.md`](workers/controller-startup-lifecycle-contract-619.md)。hard dependencies 为 DB/SecretCodec/SPA/HTTPServer；PM09 scheduler optional。HTTP hard failure保持 `APP_START` cause 并取消共享 child context；shutdown 只 cancel/wait，不关闭 caller-owned resources。未来 telemetry API 使用既有 `CodeUnavailable -> HTTP 503 UNAVAILABLE`，PM16 production UI 必须消费真实 REST 并显示 unavailable/not-ready，不得把 mock 当 production 状态。
- Worker/Ready 状态：唯一正式 Worker task `01a01e13-997d-7932-83ca-cf6fba44ad6e`（`gpt-5.6-luna/max`，root 完全访问，worktree `/root/.codex/worktrees/a972/xui`）已完成 C00-F04 optional `NodePollingScheduler` correction；首次 detached gate 由 PM 在同一 clean worktree 修复后继续，无第二 Worker。产品 head `9d1bed4269273a473c994cc34094b1a3d31c15c1` 经 PM fixed-head review 得到 Spec 0、Standards 1 条 stale comment finding，同一 Worker 窄修后 accepted head `5c5345f402e96b20f8b6504888de7799c440bb06` 为 terminal Standards 0 / Spec 0，focused test/gofmt/diff-check/strict allowlist 全部 PASS。唯一 Ready PR [#620](https://github.com/wcyws/xui/pull/620) 已创建，Issue [#619](https://github.com/wcyws/xui/issues/619) 由该 PR 关闭；C00-F05/C00-F06 继续 contract-frozen、code-blocked，精确 seam gap 见 Worker note。未实现 polling/telemetry、Web、cmd process、N02、PM06 transport/model 或 N08-F03。

### Dashboard summary shared-router wiring delivery — Issue #627 / PR #628

- 目标：消费已合入 PM09 `SummaryReader` / `SummaryHandler`，只在 PM00 shared composition 中完成 `app.Dependencies -> httpapi.Services -> BuildRouter -> GET /api/v1/dashboard/summary`；无 provider 时由既有 handler/common envelope 真实返回 `503 UNAVAILABLE`，可信 `ready|not_ready` reader 返回既有 PM09 `200` DTO。
- PM task/session：`01a01e70-059f-7f33-80bb-172a0a8fa2be`，`gpt-5.6-sol/medium`，root 自有 HOME/CODEX_HOME/GitHub，完全访问；isolated worktree `/root/.codex/worktrees/337c/xui`；baseline `60ef5c7b4ab73c1a1a8fbb33a7caa97a3726e0f4`；branch `codex/pm00-dashboard-router-wiring-627`。
- GitHub：tracking [#17](https://github.com/wcyws/xui/issues/17) 保持 open；唯一实现 Issue [#627](https://github.com/wcyws/xui/issues/627) 与唯一 Ready PR [#628](https://github.com/wcyws/xui/pull/628)；重复搜索未发现第二个同义 active Issue/PR。
- Frozen contract/allowlist/测试：见 [`workers/dashboard-summary-router-wiring-627.md`](workers/dashboard-summary-router-wiring-627.md)。reader 与 polling 都是 optional，禁止 fake/no-op/mock/empty Summary；不包含 server/cmd/Start/Shutdown/lifecycle/Web/PM09 provider。
- Worker/lifecycle：唯一正式 Worker task `01a01e72-ddfd-7343-b79a-2edcd832833a`（`gpt-5.6-luna/max`，root 完全访问，isolated worktree `/root/.codex/worktrees/be9c/xui`）从 brief head `804b94a73bcc3c6c272ed060a0a3594e8e348f3a` 启动；RED `fd9f989376f488a8b0971ffa7a7f3cb700340a8b`、GREEN `8e0569fe93817ed63e5d15d39d5c06a5fe34fb5a`。PM fixed-head review 在 `586f0a6df20fdb295ba41a3876ad376cae05db75` 得到 Spec 0 / Standards 2；同一 Worker 已把唯一产品 finding（stale `BuildRouter` comment）窄修到 product head `c0273fc455dcb061296f752657325b84f8c92229`，PM-owned lifecycle finding 由本记录收口。最终 PR-head 验收与 merge/lifecycle 证据记录在 #627/#17；没有第二 Worker。
- 可达性与 handoff：本 slice 只证明 router-level endpoint；concrete HTTPServer/cmd/Start/Shutdown 仍不存在，C00-F05/F06 external cancel/wait handle blocker 保持。PM16 后续只消费真实 REST，并区分 `503 unavailable` 与 `200 not_ready`。

### 已合并 concrete net/http lifecycle server — Issue #631 / PR #632

- 目标：只交付 PM00-owned `NetHTTPServer`，实现既有 `HTTPServer.Start(ctx, handler) error` 的真实 listen/Serve、ctx cancel、bounded graceful Shutdown 与 Serve wait。concrete server 内部 lifecycle 足以解除旧 external cancel/wait handle seam gap，不扩接口、不增加 Controller mutex/state machine，也不声明 C00-F05/C00-F06 catalog Function 或用户可达进程已完成。
- PM task/session：`01a01eb2-665f-7b70-adad-a537c2b78975`，`gpt-5.6-sol/medium`，root，`HOME=/root`，`CODEX_HOME=/root/.codex`，GitHub `wcyws`，完全访问；isolated worktree `/root/.codex/worktrees/1832/xui`；baseline `3cdac276e46286b8f0991523369433d59cab60e7`；branch `codex/pm00-concrete-http-server-631`。
- GitHub/contract：tracking [#17](https://github.com/wcyws/xui/issues/17) 保持 open；唯一 Worker Issue [#631](https://github.com/wcyws/xui/issues/631)。重复搜索未发现同义 active Issue；exact signatures/allowlist/smoke 见 [`workers/concrete-http-server-631.md`](workers/concrete-http-server-631.md)。不接 polling/telemetry/SummaryReader provider。
- cmd 真实边界：用户已裁决 HTTP/HTTPS 独立开关、默认端口和 embedded SPA，但 bind address、完整配置
  wire、SecretCodec key source 细节与 HTTPS certificate/key source 仍未形成完整 canonical contract。因此
  禁止创建半成品 `cmd/xpanel-controller`。已有真实 DB open/migrations、SecretCodec constructor、
  BuildController/BuildRouter、production Dashboard REST consumer 与 nil-reader `503 UNAVAILABLE` contract
  保持可供后续 composition 消费。
- Worker/acceptance：唯一正式 Worker task `01a01eb6-df6d-7e43-b9bd-750867ce230c`（`gpt-5.6-luna/max`，root 完全访问，isolated worktree `/root/.codex/worktrees/169e/xui`）在首次 clean detached gate 后由 PM 释放分支，并由同一 Worker 在原 worktree 重验 GREEN；没有替代 Worker。Worker fixed head `420ca0f2806d9dd6c57817d562d0aa0fd6e418ff` 已 push，exact paths 为两个新 Go 文件与既有 Worker note。PM fresh fixed-head `go test ./internal/controller/app -run '^TestNetHTTPServer' -count=1` PASS（5.033s），gofmt、diff-check、strict allowlist PASS，Standards 0 / Spec 0。
- 已完成边界：`NetHTTPServer.Start` 对 exact caller-provided address 打开真实 TCP listener，阻塞 Serve；ctx cancel 后以内部固定 5 秒 bound 执行 graceful `Shutdown`，timeout 时只 force-close 自有 server，并等待 Serve 返回。occupied address 保留 `*net.OpError` / `EADDRINUSE` cause；nil SummaryReader 且无 polling 时真实 listener 上的 Dashboard 返回 `503 UNAVAILABLE`，SPA fallback 返回注入内容，cancel 后 listener 停止接受。既有 `HTTPServer` interface 未扩张，无 mutex/state machine/retry/fake/provider。
- Lifecycle：Worker fixed head 已由 PR #632 合入，merge
  `132512b1db8b8d560c490f2c8f501c2ddd7c90d1`；Issue #631 已关闭。真实 `cmd/xpanel-controller` 仍因
  runnable config/key/certificate/embedded-SPA provider 合同未完整而 blocked，本 slice 不声称用户可达。
