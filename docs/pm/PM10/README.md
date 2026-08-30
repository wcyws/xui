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
- PM10 owns `internal/contracts/trafficpolicy` and the singleton current-policy lifecycle in `state.db`. `N03-F23` atomically replaces the validated full typed document; `N03-F24` performs one storage read and returns `CurrentTrafficCollectionPolicy(ctx)` with mode and all three identity maps.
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

1. [N03-F23/N03-F24 full collection policy correction](workers/n03-f23-n03-f24-full-collection-policy.md)
   已合入并完整回收 lifecycle；
2. PM04 C09-F08 已完成；仍等待 PM06 C17-F01 `CompiledNode.AppliedIdentities`、C23-F09→N08-F04 真实调用链；
   全部 fresh 闭合后才可启动单一 `N05-F01 CollectTrafficOnce(ctx)` Worker。C17-F01 provider 与
   `C23-F09 → C17-F01` edge 见 `REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md`。

每项开始前重新核对 active catalog、真实代码和 GitHub；同一时间只保持一个 Active Worker。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：N03-F23/N03-F24 full collection policy correction 已完成、合入并完整回收 lifecycle。N05-F01 仍
  blocked 且未启动。
- PM tracking：[#715](https://github.com/wcyws/xui/issues/715)
- 当前任务：无。Function correction Issue [#820](https://github.com/wcyws/xui/issues/820) CLOSED；唯一产品 PR
  [#821](https://github.com/wcyws/xui/pull/821) MERGED。
- Active Worker：无。replacement Session `01a048d2-373a-7ac3-a137-1d917b5cef92` 已归档；其 clean allocated
  worktree `/root/.codex/worktrees/6e98/xui` 与已合并本地/远端产品 branch 已回收。原 Worker
  `01a04808-9829-7a01-a356-d04751b7473f` 也已归档；其外部中断 worktree 未进入、未读取、未清理。
- fresh baseline：`origin/main@70cfc9a2039af11c29735f7760650b2fdc477287`；#817/#818/#819 已把 PM10 traffic
  migrations 纳入 production `MigrateStateDB` 并闭环。共享 `/work/xui` 只读，不在其中修改或切分支。
- 当前 full-policy 合同：required 三值 `node_usage_mode` 与 required
  `client_identities`/`inbound_identities`/`outbound_identities` arrays；数组可空，元素字段非空，canonical ID 或
  Xray identity/tag 的重复、冲突、一对多均无效。N03-F23 原子替换完整已验证 document 且不改 usage/counters；
  N03-F24 单次 storage read 返回完整 typed `TrafficCollectionPolicy`，missing/invalid/corrupt 直接失败，无 fallback。
- storage/upgrade：允许在 PM10 migration 中采用最小 forward schema；既有 v3 mode-only row 必须保留有效 mode 并
  升级为合法空 maps，不伪造 identity、不静默 default。fresh production migration 后 full store/read 必须可用。
- PM accepted head：`81186bd56316b9cd0f26d3bef13f9180c1c3bf4c`；implementation commit：
  `6ea99cd0d9c569f9fe8bd1ff977a1c44cca4f0c1`。PM 独立复跑 focused test/race/vet、`go build ./...`、gofmt、
  diff/path checks 均 PASS；逐项核对 strict four-field contract、单 statement replace、single storage read、v3→v5
  upgrade、失败零替换与 counters/cycle usage 不变。范围外旧 N08-F04 fixture 和 PM01/metrics v4 migration 断言需由
  owning consumer 后续更新，本任务未越权修改且产品包完整 build 通过。
- final reviewed head：`c2b2f0304302b20acacf9c8d8f8bef8f52ddf4a1`；产品 merge：
  `eea5fd22ccbd252c36767e3e1edcefb5512bb5b5`。完整 typed collection policy、singleton store/read 与 production
  forward migration 已进入 `main`；无 runtime fallback、第二套 policy state 或任务内技术债。
- 已完成能力：N05-F02 parser、N05-F03 delta provider、N03-F12 SQLite atomic repository（含独立
  `cycle_delta`、raw/boot 同 statement 写回）、N05-F04 exact-once thin service 与 N05-F05 MAX/SUM/outbound
  三模式 pure leaf 已交付。
- 阻塞/依赖：本 correction 无产品裁决 blocker。PM04 stable client/stat identity view 与本任务 full-policy
  store/read 已完成；N05-F01 仍等待 C17-F01 raw-patch 后 final-JSON-consistent identity/tag maps，以及未来
  C23-F09→N08-F04 的真实 build/apply 消费。C17-F08 是 PM06 下一条最小 leaf，但其完成不解除 maps blocker。
- `TrafficCollectReport`：精确五字段为 `raw_stats int`、`ignored_stats int`、`counters_updated int`、
  `committed_node_usage_delta int64`、`boot_changed bool`；完整含义和失败停止点只在上述 canonical Review 展开。
- Reference：Review 使用官方 `XTLS/Xray-core v26.7.28@5ca6f4b...` 与 focused
  `MHSanaei/3x-ui@3883882...`；采用官方 stats 命名/reset 事实，拒绝 3x-ui email-as-primary-identity。
- 下游交接：PM04/C09-F08 → PM10/C23-F09 → PM08/N08-F04 → PM10/N03-F23/N03-F24 → N05-F01；任何
  fake/no-op/schema-only 交付都不解除 blocker。
- 历史/current 判断：已收口 Worker 文档仍直接定义 N05-F01 即将消费的 provider 行为，暂不迁移 archive；
  本任务没有真实历史迁移。
- lifecycle：#820 CLOSED；#821 MERGED；replacement Worker Session、clean worktree 与本地/远端产品 branch 已
  回收；tracking #715 保持 OPEN 以承载 PM10 剩余范围。
- 路由/归档检查：`docs/routes/PM_INDEX.md` 已准确路由 PM10 与 Worker 文档责任；本任务未迁移/新增历史，
  `docs/archive/README.md` 不修改。
- 当前边界：已完成 full collection policy typed contract 与 N03-F23/N03-F24 persistence correction；不得仅据
  本次 correction 直接启动 N05-F01、N08-F04、C23-F09、PM04 identity、compiler maps、scheduler、telemetry、
  quota/enforcement、Controller/UI、Agent startup 或其他 Function。未来正常领域工作中的 Zcode 委派只按
  全局 current 与 PM route 判断。
