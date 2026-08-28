# PM10 — Traffic, Quota & Node Autonomy

- 建议波次：Wave 3
- 范围规模：45 个 Function ID / 131 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Controller traffic policy/view、Node counters、流量采集、配额/到期判定和本地 enforcement。

## 边界

**负责：**
- `internal/contracts/trafficpolicy`（`TrafficPolicyDocument` / `NodeUsageMode` 唯一落盘负责人）
- `internal/controller/traffic`
- `internal/controller/httpapi/traffic`
- `internal/controller/store/traffic`
- `migrations/controller/traffic`
- `internal/node/traffic`
- `internal/node/quota`
- `internal/node/ipc/traffic`
- `internal/node/state/counters`
- `internal/node/state/enforcement`
- `internal/node/state/trafficpolicy`
- `migrations/node/traffic`

**不负责：**
- Dashboard 页面
- Draft 配置修改
- Controller 在线依赖

## 输入与交付

**主要输入：**
- PM01 node state core
- PM04 client contract
- PM08 Xray runtime control
- PM09 snapshot/event contracts

**主要交付：**
- 实现 Controller traffic policy/view、Node counters、流量采集、配额/到期判定和本地 enforcement。
- 独立保存 Node/Inbound/Client Traffic Policy/Binding；setter 不调用 Draft 服务，`BuildTrafficPolicyBundle` 从独立策略状态生成部署文档。
- 向 PM07 交付 typed `TrafficPolicyDocument`；生产文档必须显式携带有效三值 `NodeUsageMode`。PM07 只在 Bundle 中 opaque 透传，PM08 解码/验证后调用 PM10-owned node-local store，Apply 不得清零既有 usage。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Counter/Enforcement State** — N03-F10, N03-F11, N03-F12, N03-F13, N03-F14, N03-F15, N03-F16, N03-F17
2. **Node-local TrafficPolicy state** — N03-F23, N03-F24
3. **Xray 流量采集** — N05-F01, N05-F02, N05-F03, N05-F04, N05-F05, N05-F06, N05-F07, N05-F08
4. **配额/到期判定与本地执行** — N06-F01, N06-F02, N06-F03, N06-F04, N06-F05, N06-F06, N06-F07, N06-F08, N06-F09, N06-F10, N06-F11
5. **Controller Traffic Policy/View** — C23-F01, C23-F02, C23-F03, C23-F04, C23-F05, C23-F06, C23-F07, C23-F08, C23-F09, C23-F10
6. **Traffic adapters** — N02-F12, C02-F32, C02-F37, C02-F38, C02-F39, C02-F40

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 5 | C02-F32, C02-F37, C02-F38, C02-F39, C02-F40 |
| C23 | 10 | C23-F01, C23-F02, C23-F03, C23-F04, C23-F05, C23-F06, C23-F07, C23-F08, C23-F09, C23-F10 |
| N02 | 1 | N02-F12 |
| N03 | 10 | N03-F10, N03-F11, N03-F12, N03-F13, N03-F14, N03-F15, N03-F16, N03-F17, N03-F23, N03-F24 |
| N05 | 8 | N05-F01, N05-F02, N05-F03, N05-F04, N05-F05, N05-F06, N05-F07, N05-F08 |
| N06 | 11 | N06-F01, N06-F02, N06-F03, N06-F04, N06-F05, N06-F06, N06-F07, N06-F08, N06-F09, N06-F10, N06-F11 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM01 node state core
- PM04 client contract
- PM08 Xray runtime control
- PM09 snapshot/event contracts
- PM07 Bundle contract（仅部署文档接入阶段）

**主要调用方：** PM01(4), PM07(1), PM08(1), PM09(1)

**主要被调用方：** PM00(10), PM08(5), PM09(3), PM03(3), PM04(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Counter Repository、stat name 解析和 delta 计算可以先独立实现。
- PM10 owns `internal/contracts/trafficpolicy` and the singleton current-policy lifecycle in `state.db`. `N03-F23` atomically replaces the validated typed document; `N03-F24` exposes only `CurrentNodeUsageMode(ctx)` to collectors.
- `N03-F23` and `N03-F24` stay in one deep module but remain two Function IDs: the active catalog tracks each independently callable repository method, and the two methods have different callers, inputs/outputs, side effects, and failure contracts. This is not a split of schema, store, or ownership.
- `N08-F04` decodes and validates the PM10 contract, then calls `N03-F23`; it must not bypass the business store through PM01 `N03-F03`. `N05-F01` calls `N03-F24` first and stops on missing/invalid policy without fallback or counter writes.
- 配额/到期执行接 PM08 的运行时控制。
- Controller 聚合视图再接 PM09 的 Snapshot/Event DTO；PM09 未完成不阻塞前两段。
- Controller Traffic Policy/Binding 使用自有 repository/migration；不得通过 PM17 `PatchDraft` 或 PM04 binding setter 间接保存。
- `BuildTrafficPolicyBundle` 读取独立策略状态和 PM04 的只读 Node Client 视图，交给 PM07 deployment；不读取或修改 Draft。
- `C23-F08` 是 Client traffic reset 的唯一副作用执行者；PM04 `C09-F09` 最多构造目标明确的 request DTO，不得直接 reset。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Stats 与运行时用户操作 | `XTLS/Xray-core` | 权威统计语义 |
| 流量/到期展示 | `MHSanaei/3x-ui` | 观察产品字段 |
| 中心对象关系 | `remnawave/panel` | 只参考映射；本地 enforcement 自行实现 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 当前执行顺序

1. 当前唯一任务是 [N03-F12/N05-F04 independent cycle delta correction](workers/n03-f12-n05-f04-independent-cycle-delta.md)：
   只修正既有 atomic raw/boot provider seam，不实现任何 caller；
2. 之后仍须分别完成 identity-policy 与 N03-F24 full-policy read corrections；PM04 C09-F08、
   compiler-applied identities、C23-F09→N08-F04→N03-F23/N03-F24 真实 provider 链全部 fresh 闭合后，才可
   启动单一 `N05-F01 CollectTrafficOnce(ctx)` Worker。

每项开始前重新核对 active catalog、真实代码和 GitHub；同一时间只保持一个 Active Worker。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：正式 PM10 Session `01a045ee-a92a-7c11-a7a5-31406f58af3d` 已在 root saved project/host 的系统
  分配 worktree `/root/.codex/worktrees/0613/xui` 完成启动核验；当前只执行 N03-F12/N05-F04 independent
  cycle delta correction。N05-F01 identity/report Review 已冻结 canonical 合同，但 N05-F01 仍 blocked 且未启动。
- PM tracking：[#715](https://github.com/wcyws/xui/issues/715)
- 当前任务：Function Issue [#813](https://github.com/wcyws/xui/issues/813) OPEN；唯一实现分支
  `pm10/n03-f12-n05-f04-independent-cycle-delta-813`；唯一产品 PR
  [#814](https://github.com/wcyws/xui/pull/814) 已完成 PM 产品验收，等待合并。
- Worker：正式 Session `01a045f3-94a7-7ff3-b30f-81ff97eaac5d`，`gpt-5.6-luna` / `max`，root saved
  project/host，完全访问、approval never，系统分配 worktree `/root/.codex/worktrees/c0ac/xui`；startup clean
  head `16d37883e9fbd870e79aa32d7aebbe3f37f65c7b`，focused baseline PASS。Worker 已 Ready handoff，未创建或
  管理 Issue/PR；PM10 是唯一验收/合并/回收者。
- 当前核验 baseline：`origin/main@4930c253a9bfb3862eb48438055270e1aabcb803`；PM Session detached clean HEAD
  已 fast-forward 到该 baseline。共享 `/work/xui` 只读核验仍停在旧且 dirty 的 main，不得修改或清理。
- 当前 correction 合同：N03-F12 接受 `scope + directional_delta + cycle_delta + current_raw + boot_id`，单条
  SQLite statement 累计 directional totals、以独立 `cycle_delta` 累计 `cycle_usage`、替换 raw/boot 并返回
  committed row；N05-F04 全参数原样恰一次转发，保留 provider error identity/cause，不重算、不重试、不吞错。
- accepted product head：`870fdbc7fd4137d291ddb92b251fef5377afca6a`。实际代码只改
  `internal/node/state/counters/{repository.go,repository_test.go}` 与
  `internal/node/traffic/{counter_service.go,counter_service_test.go}`；无 migration。Worker 与 PM10 各自运行
  focused test/vet、gofmt/diff/path check 均 PASS；PM10 逐项验收 SQL 原子数据流、exact-once 与错误保真，无返修项。
- 已完成能力：N05-F02 parser、N05-F03 delta provider、N03-F12 SQLite atomic delta repository、N05-F04
  thin service 与 N05-F05 MAX/SUM/outbound 三模式 pure leaf 已交付
- 阻塞/依赖：N05-F01 等待四个真实 prerequisite：PM04 C09-F08 stable client/stat identity view；最终 Xray
  user identity 与 in/out tag map；C23-F09→N08-F04→N03-F23 完整 collection policy apply；N03-F24 full-policy
  single read 与 N03-F12/N05-F04 独立 `cycle_delta` correction。active catalog 已补 N05-F01→N03-F10 baseline
  edge。PM08 N04-F10 production provider #753/#754 已完成，PM10 只传 context。
- 当前 TrafficPolicy 合同：`internal/contracts/trafficpolicy` 继续由 PM10 唯一落盘。下一 correction 必须在
  required 三值 `node_usage_mode` 外携带 client/inbound/outbound canonical ID↔Xray identity/tag maps；缺失、
  重复、冲突或非法直接失败，无 runtime fallback。现有 mode-only Go schema 不等于 correction 已完成。
- `TrafficCollectReport`：精确五字段为 `raw_stats int`、`ignored_stats int`、`counters_updated int`、
  `committed_node_usage_delta int64`、`boot_changed bool`；完整含义和失败停止点只在上述 canonical Review 展开。
- Reference：Review 使用官方 `XTLS/Xray-core v26.7.28@5ca6f4b...` 与 focused
  `MHSanaei/3x-ui@3883882...`；采用官方 stats 命名/reset 事实，拒绝 3x-ui email-as-primary-identity。
- 下游交接：PM04/C09-F08 → PM10/C23-F09 → PM08/N08-F04 → PM10/N03-F23/N03-F24 → N05-F01；任何
  fake/no-op/schema-only 交付都不解除 blocker。
- 历史/current 判断：已收口 Worker 文档仍直接定义 N05-F01 即将消费的 provider 行为，暂不迁移 archive；README 已移除旧“建议起步”和已收口 #759 lifecycle 流水，保留能力与依赖事实。
- 路由/归档检查：`docs/routes/PM_INDEX.md` 已准确路由 PM10 与 Worker 文档责任；本任务未迁移或新增历史，
  `docs/archive/README.md` 索引无实际差异，二者本轮不修改。
- 生命周期：#813 OPEN；#814 OPEN；唯一 branch 已发布；Worker Ready handoff。既有 #768/#769 lifecycle 已
  完整回收；tracking #715 保持 OPEN。PM10 下一步合并 #814，并同轮关闭/核验 #813、归档 Worker、回收 clean
  worktree 与本地/远端 branch，再把本 README 收口到 merged-main truth。
- 当前边界：只完成 independent cycle delta correction；不得直接启动 N05-F01、full collection policy、PM04
  identity、scheduler、telemetry、quota/enforcement、Controller/UI、Agent startup、其他 Function 或 Zcode。
