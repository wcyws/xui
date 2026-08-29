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

## Current — C01-F18 delivered

- 唯一任务：C01-F18 `ClientRepo.ListBindingsByNode(ctx, nodeID)`；Codex Function
  [Issue #838](https://github.com/wcyws/xui/issues/838)，tracking #830。不得扩张到 C09-F08、C23-F09、
  N05-F01、compiler maps 或其他 CRUD。
- 正式 PM Session `01a04c28-9fee-79a3-a189-f7db46728019`，`gpt-5.6-sol/medium`，root saved project
  worktree `/root/.codex/worktrees/3119/xui`，`uid=0(root)`、`HOME=/root`、`CODEX_HOME=/root/.codex`、
  unrestricted/full access、approval disabled；fresh baseline
  `origin/main@b4235916207948b290db9dc3fc2cdff1189590dd`，root GitHub account/token 已验证可用。
- Delivered Function：C01-F18 `ClientRepo.ListBindingsByNode(ctx, nodeID)`；Codex Function
  [Issue #838](https://github.com/wcyws/xui/issues/838)，产品
  [PR #840](https://github.com/wcyws/xui/pull/840)，tracking #830。PM fixed-head accepted
  `8b5b865e86bfbabdb85fa87e523f6281b71f9cd0`；implementation
  `2b8b02ba7b6589e2f5dece235742f9ef1d5b9eb3`。exact merge/current SHA 与资源回收证据记录在 live tracking。
- Worker Session `01a04d3e-f42b-7f13-bfee-9fcbd9a686f0`，`gpt-5.6-luna/max`，root saved project worktree
  `/root/.codex/worktrees/6a45/xui`，baseline
  `origin/main@b4235916207948b290db9dc3fc2cdff1189590dd`。启动验收为 root/full access、approval disabled、
  root token 可用；任务已验收，PM 合并收口后不再计为 Active，不得恢复为相邻 Function Worker。
- 实现使用现有 caller-owned DB/repository seam：先验证 node identity，再查询同一 node 的 binding rows，按
  `client_id ASC` 确定性排序并通过共享 decoder 完整还原 typed `NodeClientBinding`。missing node 返回
  structured not-found，existing node 无 bindings 返回成功的 non-nil empty slice；repository 不打开、迁移、
  关闭 DB 或调用 `TxRunner`。debug event 为 `BINDING_REPO_LIST_NODE`。
- PM fixed-head 现场核对 Worker 增量 allowlist 仅 `internal/controller/store/clients/**` 与本 task；完整 PR 另含
  PM 在 Worker 创建前整理的 PM04 README/archive/index。focused/affected tests、focused race 与
  `git diff --check` 均通过，覆盖 complete decode/order、node not-found/empty、repository error、migration 2004
  close/reopen persistence 和 no-`TxRunner` read seam。未新增 migration、抽象、fallback、retry 或无关矩阵，
  未删除任何业务/fallback/兼容/降级代码。

## Current dependencies and boundary

- C01-F11 `ClientRepo.Create`、C01-F16 `ClientRepo.UpsertBinding` 与 C01-F18
  `ClientRepo.ListBindingsByNode` 已闭环；现有 typed `GlobalClient`、`NodeClientBinding`、migration 2003/2004、
  caller-owned `TxRunner` 与 production composition 可直接消费。
- C01-F16 #836 / PR #837 的 exact merge/current SHA 是
  `b4235916207948b290db9dc3fc2cdff1189590dd`；其 Worker、branch 与 worktree 已收口，不恢复为 Active。
- 旧 C01-F11/C01-F16 lifecycle 流水和证据已按相关性迁至
  [`archive/2026-08-29_PM04_PRE_C01_F18.md`](../../archive/2026-08-29_PM04_PRE_C01_F18.md)，并同步 archive index。
- C01-F18 只提供内部 repository read provider，direct consumer C09-F08 仍未实现；C23-F09、N05-F01、
  compiler maps 与用户可达主链也未完成。单函数收口后 PM04 不自行启动相邻 Function，由 Supervisor fresh 决定。
- 2026-08-29 provider Review fresh 确认：C01-F18 的冻结 output 不含 GlobalClient stat identity，不能单独支撑
  C09-F08。active catalog 已有且唯一精确 read provider 是 C01-F12 `ClientRepo.Get(ctx, clientID)`，但产品代码
  尚未实现；catalog 已补齐 `C09-F08 → C01-F12`，C09-F08 的 direct callees 固定为 C01-F18 + C01-F12。
  精确 DTO、顺序与错误语义见
  [`C09-F08 provider contract Review`](../../core/REVIEW_2026-08-29_C09_F08_PROVIDER_CONTRACT.md)。
- 下一条可直接派发的单 Function 是 **C01-F12**；其合入后再单独派发 C09-F08。不得扩张 C01-F18、凭空新增
  Function、改用 display/credential counter key，或提前启动 C23-F09/compiler maps/N05-F01。

## Historical boundary

- 更早的 PM04 未启动状态见
  [`archive/2026-08-29_PM04_PRE_C01_F11.md`](../../archive/2026-08-29_PM04_PRE_C01_F11.md)。
- Zcode 未启用。本 lifecycle 不列举、读取、恢复或管理任何历史/open Zcode Issue/PR。
