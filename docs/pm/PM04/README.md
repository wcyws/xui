# PM04 — Clients, Node Bindings & Repositories

- 建议波次：Wave 2
- 范围规模：29 个 Function ID / 77 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。
- 长期 tracking：[GitHub Issue #830](https://github.com/wcyws/xui/issues/830)。

## 任务目标

实现全局 Client、节点绑定及 Client Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/clients`
- `internal/controller/httpapi/clients`
- `internal/controller/store/clients`
- `migrations/controller/clients`

**不负责：**
- Draft/Revision 生命周期
- Xray JSON 编译
- Traffic Policy/Quota 的保存、额度/到期/reset 生命周期
- Node 本地配额执行

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM05 client identity field contract

**主要交付：**
- 实现全局 Client、节点绑定及 Client Repository/REST adapters。
- C09-F08 向 PM10/C23-F09 提供 typed Node Client identity view：stable `client_id` 与非展示
  `xray_user_stat_identity` 显式成对；display name/email、VLESS UUID、HY2 auth/password 均不得作为 traffic
  counter key。精确 consumer 合同见
  [`N05-F01 identity/report canonical Review`](../../core/REVIEW_2026-08-27_N05_F01_IDENTITY_REPORT_CONTRACT.md)。
- Client Binding 只维护 ClientRef、Inbound 关联和 enabled 等非 Traffic 字段；quota/expiry/reset 的执行请求必须交给 PM10，PM04 不把这些字段写入 Draft。`C09-F09` 只构造 reset request DTO，不执行 reset。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Client/Binding Repository** — C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20
2. **Client 与节点绑定服务** — C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F07, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12
3. **Client REST adapters** — C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 10 | C01-F11, C01-F12, C01-F13, C01-F14, C01-F15, C01-F16, C01-F17, C01-F18, C01-F19, C01-F20 |
| C02 | 7 | C02-F25, C02-F26, C02-F27, C02-F28, C02-F29, C02-F30, C02-F31 |
| C09 | 12 | C09-F01, C09-F02, C09-F03, C09-F04, C09-F05, C09-F06, C09-F07, C09-F08, C09-F09, C09-F10, C09-F11, C09-F12 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM05 client identity field contract

**主要调用方：** PM15(2), PM11(1), PM10(1)

**主要被调用方：** PM00(14), PM17(3)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Client/Node/Binding | `remnawave/panel` | 观察多节点 Client 关系 |
| Client 字段与交互 | `MHSanaei/3x-ui` | 观察常用字段和管理交互 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## Current — C09-F08 delivered lifecycle

- Unique product task: C09-F08 `ListNodeClients(nodeID)`. Formal PM Session
  `01a04e5b-09ce-7050-8e54-0d3275690605`, user-assigned `gpt-5.6-sol/medium`, root saved project
  worktree `/root/.codex/worktrees/e607/xui`, `uid=0(root)`, `HOME=/root`, `CODEX_HOME=/root/.codex`,
  unrestricted/full access and approval disabled. Baseline and current `origin/main` are
  `2a14101145e6774978e95ad654760f404fc442a9`; unique task branch is
  `codex/pm04-c09-f08-list-node-clients`.
- The first turn ended with the current root account usage-limit system error before any C09-F08 Issue,
  Worker, branch, PR, or diff existed. This resumed PM Session is fresh active and root GitHub auth/token,
  repo admin/push, assigned worktree, baseline, and clean pre-task state were reverified. No cross-user or
  model fallback was used.
- Tracking Issue #830 is OPEN. Exact non-Zcode `function-task` searches for C09-F08 and
  `ListNodeClients` found no new Function Issue; existing exact C09-F08 PR hits were the merged contract and
  Supervisor handoff only. Unique Codex Function [Issue #845](https://github.com/wcyws/xui/issues/845) is OPEN.
- Active Worker Session `01a04fea-4b5f-7481-8d58-0cf7ec1ee98c`, `gpt-5.6-luna/max`, root saved project
  independent worktree `/root/.codex/worktrees/d823/xui`, `uid=0(root)`, `HOME=/root`,
  `CODEX_HOME=/root/.codex`, unrestricted/danger-full-access and approval disabled. Root-owned GitHub
  account/token and #845/#830 OPEN were verified; no PR existed at acceptance.
- The create flow initially returned pending client task
  `client-new-thread:e946d58c-32db-49a2-88fc-421141754606` and materialized later as the single Worker above.
  Its assigned worktree was initially detached at `bd0b95e` while the PM worktree held the unique branch. PM
  safely detached its own clean worktree at `5d0e346`, then the same Worker switched to the existing branch;
  no replacement Worker or branch was created. Startup acceptance confirmed Worker HEAD/local/remote branch
  `5d0e3468bc1e4541384e156a868695345ec46f06`, `origin/main@2a14101145e6774978e95ad654760f404fc442a9`,
  clean worktree, matching frozen contract, existing providers/migrations, and no implementation/PR before
  authorization. The bounded task is [`workers/C09-F08.md`](workers/C09-F08.md).
- Worker implementation commit `2e6730959b9d7dd3cf2590089879d61ea869127e`; Worker evidence/final
  handoff head `5210719db681b16e24a4aeccacc76cf18ba0e4bb`; unique product
  [PR #846](https://github.com/wcyws/xui/pull/846) links Function Issue #845 and tracking #830. Worker delta
  from PM acceptance is limited to `internal/controller/clients/list_node_clients.go`, its test, and the
  Worker task. PM fixed-head review confirmed the product allowlist, exact C01-F18 -> ordered serial C01-F12
  calls, complete/non-nil success, nil/no-partial failure, preserved provider code/direct cause, safe diagnostic
  context, explicit binding/stat-identity pairing, and no display/credential leakage or identity derivation.
- PM verification passed fresh focused clients tests, clients race, clients vet/build, real store/migration
  affected tests, store/migration vet/build, and `git diff --check` apart from the pre-existing archive EOF
  formatting corrected in the PM final commit. No business, fallback, compatibility, backup, or degradation
  code was deleted; no technical debt or blocker remains. Final GitHub merge/Issue/branch/worktree lifecycle
  state is recorded in #830 and must still be read fresh.

## Current contract, dependencies, and boundary

- Delivered providers are C01-F11 `ClientRepo.Create`, C01-F16 `ClientRepo.UpsertBinding`, C01-F18
  `ClientRepo.ListBindingsByNode`, and C01-F12 `ClientRepo.Get`. The active catalog has exactly the direct
  edges `C09-F08 -> C01-F18` and `C09-F08 -> C01-F12`; C23-F09 is the direct consumer. Actual code has
  typed `GlobalClient` and `NodeClientBinding`, real C01-F12/C01-F18, and migrations 2003/2004, but no
  `ListNodeClients` or `NodeClientView` yet.
- Consumer-owned seam is `NodeClientRepository` with `ListBindingsByNode(context.Context, string)
  ([]NodeClientBinding, error)` and `Get(context.Context, string) (GlobalClient, error)`. `NodeClientView`
  contains only stable `ClientID`, the complete `Binding`, and `XrayUserStatIdentity`; display name/email and
  VLESS/HY2 credentials are excluded.
- Call C01-F18 exactly once. On a non-empty success, call C01-F12 serially once per binding in provider-owned
  `client_id ASC` order. Do not parallelize, retry, cache, fall back, expand C01-F18, or add another Function.
  Missing/list error performs zero Get and returns nil view/error while preserving provider structured
  code/cause. Existing empty node returns non-nil empty success and zero Get. Any Get error stops immediately,
  returns nil view/error without partial data, and preserves provider code/cause. C09-F08 adds only phase and
  node ID, plus stable client ID during Get; diagnostics never include display, credentials, or stat identity.
- The view pairs `Binding.ClientID` with the same GlobalClient's `XrayUserStatIdentity`; it does not derive,
  compare, or reverse-lookup identity and adds no duplicate consistency rule.
- Worker product allowlist is `internal/controller/clients/**`. A repository-shaped integration may import and
  exercise real `internal/controller/store/clients` and `migrations/controller/clients`, but does not modify
  providers, migrations, production composition, HTTP, other Client CRUD/service Functions, compiler maps,
  C23-F09, or N05-F01. Worker documentation is limited to `docs/pm/PM04/workers/**`.
- Minimum proof follows the frozen Review: typed fake exact order/count/output and display/credential separation;
  missing/list error, empty, second Get error/no partial; one close/reopen integration using real C01-F12/C01-F18
  and migrations 2003/2004 for exact pairing and deterministic order. Focused baseline tests, store race, and
  affected vet pass at `2a141011`.
- Precise contract: [`C09-F08 provider contract Review`](../../core/REVIEW_2026-08-29_C09_F08_PROVIDER_CONTRACT.md).
  C09-F08 completion only removes PM04's client identity provider blocker; it does not unlock or authorize
  compiler maps, C23-F09, or N05-F01.

## Historical boundary

- The completed C01-F12 lifecycle moved to
  [`archive/2026-08-30_PM04_PRE_C09_F08.md`](../../archive/2026-08-30_PM04_PRE_C09_F08.md); earlier PM04
  lifecycle snapshots remain indexed only in `docs/archive/README.md`.
- Zcode 未启用。本 lifecycle 不列举、读取、恢复或管理任何历史/open Zcode Issue/PR。
