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

## Current — C01-F18 preparing Worker startup

- 唯一任务：C01-F18 `ClientRepo.ListBindingsByNode(ctx, nodeID)`；Codex Function
  [Issue #838](https://github.com/wcyws/xui/issues/838)，tracking #830。不得扩张到 C09-F08、C23-F09、
  N05-F01、compiler maps 或其他 CRUD。
- 正式 PM Session `01a04c28-9fee-79a3-a189-f7db46728019`，`gpt-5.6-sol/medium`，root saved project
  worktree `/root/.codex/worktrees/3119/xui`，`uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、
  unrestricted/full access、approval disabled；fresh baseline
  `origin/main@b4235916207948b290db9dc3fc2cdff1189590dd`，root GitHub account/token 已验证可用。
- Active Worker：正式 Session `01a04d3e-f42b-7f13-bfee-9fcbd9a686f0`，`gpt-5.6-luna/max`，root saved
  project assigned worktree `/root/.codex/worktrees/6a45/xui`，`uid=0(root)`、`HOME=/root`、
  `CODEX_HOME=/root/.codex`、unrestricted/full access、approval disabled；启动验收时 clean detached
  `HEAD@217c7c0e42368d5ae08481f0cc1096171a5b0c67`，branch ref
  `codex/pm04-c01-f18-list-bindings-by-node-838` 与 origin 同 SHA，baseline
  `origin/main@b4235916207948b290db9dc3fc2cdff1189590dd`，root GitHub token 可用。首轮只读启动验收通过，
  回写 current 后由 PM 授权实现。
- 冻结行为：验证 node identity；使用现有 caller-owned DB/repository seam 读取同一 node 的 bindings；完整
  typed decode；确定性顺序；missing node 返回 not-found，existing node 无 bindings 返回成功空 slice；repository
  不打开、迁移或关闭 DB。debug event 为 `BINDING_REPO_LIST_NODE`，直接 consumer 仅 C09-F08。
- 最小验证：existing-node read path、typed decode 与顺序、node not-found/empty 区分、repository error，以及
  close/reopen persistence/read。复用 production migration 2004，不新增 migration、抽象、fallback、retry 或
  无关测试矩阵。
- Worker 允许产品路径仅 `internal/controller/store/clients/**`；只有 typed contract/直接测试严格需要时才最小
  触及 `internal/controller/clients/**`。Worker current 仅 `docs/pm/PM04/workers/**`。任务说明见
  [`workers/c01-f18-list-bindings-by-node.md`](workers/c01-f18-list-bindings-by-node.md)。
- 预计不删除任何业务代码、fallback、兼容或降级逻辑；如实际需要，Worker 必须停止并沿 Worker → PM →
  Supervisor 说明作用、原因和影响，等待用户确认。

## Current dependencies and boundary

- C01-F11 `ClientRepo.Create` 与 C01-F16 `ClientRepo.UpsertBinding` 已闭环；现有 typed `GlobalClient`、
  `NodeClientBinding`、migration 2003/2004、caller-owned `TxRunner` 与 production composition 可直接消费。
- C01-F16 #836 / PR #837 的 exact merge/current SHA 是
  `b4235916207948b290db9dc3fc2cdff1189590dd`；其 Worker、branch 与 worktree 已收口，不恢复为 Active。
- 旧 C01-F11/C01-F16 lifecycle 流水和证据已按相关性迁至
  [`archive/2026-08-29_PM04_PRE_C01_F18.md`](../../archive/2026-08-29_PM04_PRE_C01_F18.md)，并同步 archive index。
- C01-F18 只提供内部 repository read provider，不宣称 C09-F08、C23-F09、N05-F01 或用户可达主链完成；
  单函数收口后 PM04 不自行启动相邻 Function，由 Supervisor fresh 决定。

## Historical boundary

- 更早的 PM04 未启动状态见
  [`archive/2026-08-29_PM04_PRE_C01_F11.md`](../../archive/2026-08-29_PM04_PRE_C01_F11.md)。
- Zcode 未启用。本 lifecycle 不列举、读取、恢复或管理任何历史/open Zcode Issue/PR。
