# PM07 — Controller Deployment & Slot Planning

- 建议波次：Wave 3
- 前置契约里程碑：PM08 开始 Bundle Apply 前，提前落盘最小共享 Bundle contract
- 范围规模：22 个 Function ID / 83 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现版本发现、部署计划、Bundle、Push、Revision rollback 和 Controller Slot API。

## 边界

**负责：**
- `internal/contracts/bundle`（唯一落盘负责人）
- `internal/controller/coreversions`
- `internal/controller/deployment`
- `internal/controller/httpapi/deployment`
- `internal/controller/httpapi/slots`

**不负责：**
- Node 侧 Slot 实现
- Xray IR 字段定义
- UI 页面

## 输入与交付

**主要输入：**
- PM00 task/store core
- PM03 SSH transport
- PM17 revision contract
- PM06 compiler
- PM08 对 Bundle Apply 语义的评审；Wave 3 编排阶段再消费 PM08 node deployment command contract

**主要交付：**
- 实现版本发现、部署计划、Bundle、Push、Revision rollback 和 Controller Slot API。
- 在 PM08 Bundle Apply 前先落盘最小 `manifest/apply-result` contract，包含 schema/version、目标 Node/Slot、目标 Core metadata、opaque Core JSON、可选 `TrafficPolicyDocument` 和逐阶段 Apply result。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

0. **共享 Bundle contract** — core-neutral、不新增 Function ID；PM07 落盘，PM08 评审，必须早于 PM08 的 N08 Apply 实现
1. **Xray 版本与 Slot 计划** — C18-F01, C18-F02, C18-F03, C18-F04, C18-F05, C18-F06, C18-F07, C18-F08
2. **部署编排与回滚** — C19-F01, C19-F02, C19-F03, C19-F04, C19-F05, C19-F06, C19-F07, C19-F08
3. **Deployment/Slot REST adapters** — C02-F22, C02-F24, C02-F33, C02-F34, C02-F35, C02-F36

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 6 | C02-F22, C02-F24, C02-F33, C02-F34, C02-F35, C02-F36 |
| C18 | 8 | C18-F01, C18-F02, C18-F03, C18-F04, C18-F05, C18-F06, C18-F07, C18-F08 |
| C19 | 8 | C19-F01, C19-F02, C19-F03, C19-F04, C19-F05, C19-F06, C19-F07, C19-F08 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 task/store core
- PM03 SSH transport
- PM17 revision contract
- PM06 compiler
- 最小 Bundle contract 无需等待 PM08 实现；由 PM08 评审语义
- Wave 3 deployment 编排依赖 PM08 node deployment command contract

**主要调用方：** PM11(1)

**主要被调用方：** PM00(12), PM03(6), PM17(6), PM06(1), PM10(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 版本与安装布局 | `XTLS/Xray-install` | 版本发现、systemd、目录 |
| 配置测试与进程参数 | `XTLS/Xray-core` | 权威运行行为 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `BUNDLE-CONTRACT` — 落盘最小 `manifest/apply-result`，邀请 PM08 评审；这是 PM08 Apply 的前置条件，不占 Function ID
2. `C18-F01` — `ListConfiguredXrayVersions()`
3. `C18-F02` — `FetchOfficialVersionList()`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：`BUNDLE-CORE-NEUTRAL-CORRECTION` 已完成并收口；不计 Function
- 当前任务：无；不自行进入 Wave 3 Controller deployment 编排
- Active Worker：无；Worker Session `01a02eaf-eabc-7f03-8632-5dc9e063b769` 已归档，clean worktree 已回收
- Active branch/PR：无；产品 [PR #690](https://github.com/wcyws/xui/pull/690) accepted head `62547232836711ad4e35100f72aeb1865861ba84` 已合并为 `6e0861f37db0a62d0d57ec473cfbd5b7c68d774e`，Issue #689 已关闭，产品 remote/local branch 已回收
- 已完成能力：`internal/contracts/bundle` 最小 v1 contract 落盘
  - `Bundle`（core-neutral opaque 容器，同时携带目标 Core JSON artifact 与独立 `TrafficPolicyDocument`，均为 `json.RawMessage`，Traffic 不回写 Draft）
  - `Manifest`（`SchemaVersion`=`bundle.xui/v1`、`CoreType`/`CoreVersion` wire 为 `core_type`/`core_version`、`NodeID`、`Slot` A/B、`SwitchAfterApply`、`Components`）
  - `ComponentDescriptor`（`Name`/`Kind`/`MediaType`/`Digest`/`JSON`）；well-known kind：`core-config`、`traffic-policy`
  - `ApplyResult`/`StageResult`（逐阶段：validate/extract/apply-policy/stage-slot/switch/record；状态：pending/running/succeeded/failed/skipped）
  - 构造/解析示例与 round-trip 测试；依赖方向：仅 stdlib，不 import 任何 Controller/Node 业务包
- 阻塞/待协作：无；PM08 后续消费该 public seam 时不得回引 Xray-named Bundle API
- 验收：fixed-head Standards/Spec 均 0 findings；focused tests、`go test -count=1 ./...` 与 `git diff --check` 通过；无 production consumer 行为变更或产品合同冲突
- 历史任务证据：`docs/pm/PM07/workers/bundle-contract.md` 保留原始 `BUNDLE-CONTRACT` 交付记录；其中 Xray-named seam 已由 Correction Issue #689、PR #690 与本 README 当前 API 取代。该旧 Worker 文件不在本 correction 修改范围内，不需要 archive/index move。

### PM08 交接（Bundle contract 消费说明）

Provider：PM07（`internal/contracts/bundle` 唯一落盘）
Consumer/Reviewer：PM08（Node Bundle Apply）

消费方式（供 PM08 `N08-F01..F08`）：
- `bundle.NewBundle(Manifest{...})` + `Bundle.AddComponent(...)` 组装；`json.Marshal(bundle)` 得到稳定 wire shape `{"manifest":{...},"components":[...]}`。
- Node 侧 `json.Unmarshal` 回 `*bundle.Bundle`，`Bundle.Manifest()` 读 `CoreType`/`CoreVersion`、目标 Node/Slot/`SwitchAfterApply`，`Bundle.CoreConfig()` 取 generic Core config，`Bundle.TrafficPolicy()` 取独立 opaque `TrafficPolicyDocument`；PM07 不解释其业务字段，也不回写 Draft。
- `N08-F02 ValidateBundleTarget` 校验 `Manifest.SchemaVersion`/`NodeID`/`Slot`；`N08-F04 ApplyPolicyDocument` 消费 `TrafficPolicy()`，按 PM10 typed contract 解码/验证后调用 PM10 `N03-F23` store；逐阶段结果填入 `bundle.ApplyResult` + `StageResult`（用 `Stage*`/`Status*` 常量）。

兼容性说明：
- `SchemaVersionV1` 保持 `bundle.xui/v1`；Core metadata 使用明确的 `core_type`/`core_version` wire 字段，P0 样例填 `xray` 与明确版本；sing-box adapter 不在本任务实现。
- `Digest` 仅描述，不做密码学验证（与 `N08-F01` 一致）；`TrafficPolicyDocument` / `NodeUsageMode` 由 PM10 唯一定义，生产文档必须显式携带 `max_in_out`、`sum_in_out`、`outbound_only` 之一；Bundle contract 不复制其 schema。
- 后续 typed accessor 由 PM07 在 PM08/PM10 评审下增加；PM08 不得直接修改 PM07-owned 文件。
