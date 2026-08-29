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

## Current — C01-F12 delivered

- Delivered Function：C01-F12 `ClientRepo.Get(ctx, clientID) (GlobalClient, error)`；Codex Function
  [Issue #842](https://github.com/wcyws/xui/issues/842)，唯一产品
  [PR #843](https://github.com/wcyws/xui/pull/843)，tracking #830。implementation
  `1960566b0cbd4ff03b28165753f0ef1342de5ff3`，PM initial accepted
  `e65902aba6072047dfe76df37338cf955e426f9b`，accepted/final head
  `66287287f3c53dada329204faeadfb1d35cef2c9`，merge
  `2fd8a973fd306d8a2ae38da1372e27925901b492`。
- 正式 PM Session `01a04d5b-57f4-7a53-8c2e-a99d585e912e`，`gpt-5.6-sol/medium`，root saved project
  worktree `/root/.codex/worktrees/d5d5/xui`，`uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、
  unrestricted/full access、approval disabled；fresh baseline
  `origin/main@a448688d59772417bd9b49c7d00efa5f42e69a0b`，root GitHub account/token 与 repo admin/push 权限已验证可用。
- duplicate search 仅以精确 C01-F12/`ClientRepo.Get` 关键词查询 non-Zcode `function-task`，结果为空后创建 #842；
  Zcode 未启用且未展开任何 Zcode 对象。
- Worker Session `01a04d60-c9bf-7b81-a8b9-cacc3aab4b2a`，`gpt-5.6-luna/max`，root saved
  project 独立 worktree `/root/.codex/worktrees/bb1c/xui`，`uid=0(root)`、`HOME=/root`、
  `CODEX_HOME=/root/.codex`、unrestricted/full access、approval disabled。启动验收已确认唯一 branch
  `codex/pm04-c01-f12-clientrepo-get-842`、baseline
  `bcec31a28b232cccc86001eed04c85667d5af3fc`、`origin/main@a448688d59772417bd9b49c7d00efa5f42e69a0b`、
  clean worktree、root GitHub token/account 可用、#842/#830 OPEN 且无 PR；验收时未实现、未改文件。任务合并
  后 Session 已归档，clean Worker worktree 与本地实现 branch 已回收，远端 branch 由 merge policy 删除。
- Worker 增量 allowlist 仅
  `internal/controller/store/clients/get.go`、`get_test.go` 与本 Worker task；完整 PR 另含 PM 在创建 Worker 前的
  README/archive/index 整理和 startup acceptance。
- PM final-head 现场验证通过：affected clients tests、`go test -count=1 -race ./internal/controller/store/clients`、
  `git diff --check origin/main...6628728`。实现/调用/数据流已核对为 exact ID query -> 8 列 scan -> 双 timestamp
  strict parse -> typed `GlobalClient`；structured not-found、query/scan/decode cause、`CLIENT_REPO_GET`、
  no-`TxRunner` 与 caller-owned DB lifecycle 均闭环。未删除业务/fallback/兼容/降级代码，无技术债或 blocker。

## Current contract, dependencies and boundary

- C01-F11 `ClientRepo.Create`、C01-F16 `ClientRepo.UpsertBinding` 与 C01-F18
  `ClientRepo.ListBindingsByNode` 已闭环；现有 typed `GlobalClient`、`NodeClientBinding`、migration 2003/2004、
  caller-owned `TxRunner` 与 production composition 可直接消费。
- C01-F12 是 active catalog 中唯一 `client_id -> GlobalClient` read provider；direct consumers 为
  C09-F02/C09-F08/C09-F11，debug event 固定 `CLIENT_REPO_GET`。实现验证 ctx/clientID，使用 existing
  caller-owned DB/repository seam 按 ID 读取并严格完整 decode stable ID、display fields、VLESS/HY2
  credentials、独立 `XrayUserStatIdentity` 与 timestamps；missing 返回 structured not-found，DB/scan/decode
  错误保留 cause。read path 不使用 `TxRunner`、不拥有 DB lifecycle、不生成/推导/重写 identity。
- 最小验证只证明 exact read、not-found/error、strict complete decode、close/reopen persistence 和
  no-`TxRunner` seam；通常只修改 `internal/controller/store/clients/**`，仅 typed contract/测试直接需要时最小
  触及 `internal/controller/clients/**`。不修改 migration、production composition、C09 service/HTTP/view。
- C01-F18 output 保持冻结；C09-F08 必须先恰一次 C01-F18，再按 binding 的 `client_id ASC` 顺序逐个调用
  C01-F12。精确 consumer 合同见
  [`C09-F08 provider contract Review`](../../core/REVIEW_2026-08-29_C09_F08_PROVIDER_CONTRACT.md)。C01-F12
  合入后 PM04 不自行启动 C09-F08，由 Supervisor fresh 决定；C23-F09、N05-F01、compiler maps 仍不解锁。
- 旧 C01-F18 lifecycle 流水和证据已按相关性迁至
  [`archive/2026-08-29_PM04_PRE_C01_F12.md`](../../archive/2026-08-29_PM04_PRE_C01_F12.md)，并同步 archive index。
- C01-F12 已解除 C09-F08 的 GlobalClient read-provider blocker；PM04 不自行启动 C09-F08，由 Supervisor
  在冻结结束后 fresh 决定。C23-F09、N05-F01 与 compiler maps 仍未解锁。

## Historical boundary

- 更早的 PM04 未启动状态见
  [`archive/2026-08-29_PM04_PRE_C01_F11.md`](../../archive/2026-08-29_PM04_PRE_C01_F11.md)。
- Zcode 未启用。本 lifecycle 不列举、读取、恢复或管理任何历史/open Zcode Issue/PR。
