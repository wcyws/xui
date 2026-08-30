# PM06 — Xray Stream, Security & Compiler

- 建议波次：Wave 2
- 范围规模：37 个 Function ID / 108 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Transport、Security、Advanced Stream、最终 Compiler、JSON、Diff 和配置测试输入。

## 边界

**负责：**
- `internal/xraymodel/transport`
- `internal/xraymodel/security`
- `internal/xraymodel/advanced`
- `internal/xraymodel/compiler`

**不负责：**
- 节点部署和进程控制
- 业务 Draft 持久化
- Web 表单

## 输入与交付

**主要输入：**
- PM05 Xray IR

**主要交付：**
- 实现 Transport、Security、Advanced Stream、最终 Compiler、JSON、Diff 和配置测试输入。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Transport** — C14-F01, C14-F02, C14-F03, C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C14-F09
2. **Security** — C15-F01, C15-F02, C15-F03, C15-F04, C15-F05, C15-F06, C15-F07, C15-F08
3. **Advanced Stream/Sockopt** — C16-F01, C16-F02, C16-F03, C16-F04, C16-F05, C16-F06, C16-F07, C16-F08, C16-F09, C16-F10
4. **Compiler、JSON、Diff 与校验结果** — C17-F01, C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F09, C17-F10

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C14 | 9 | C14-F01, C14-F02, C14-F03, C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C14-F09 |
| C15 | 8 | C15-F01, C15-F02, C15-F03, C15-F04, C15-F05, C15-F06, C15-F07, C15-F08 |
| C16 | 10 | C16-F01, C16-F02, C16-F03, C16-F04, C16-F05, C16-F06, C16-F07, C16-F08, C16-F09, C16-F10 |
| C17 | 10 | C17-F01, C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F09, C17-F10 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM05 Xray IR

**主要调用方：** PM17(2), PM07(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Transport/Security/Compiler | `XTLS/Xray-core` | 权威配置语义 |
| 表单与 round-trip | `MHSanaei/3x-ui` | 观察现代字段呈现 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 当前 Transport 顺序

当前唯一任务是 `C14-F05 RenderXHTTPSettings(config, side)`。输入为 package-owned `transport.Config` 与
严格 side `inbound|outbound`；输出 typed `XHTTPSettingsJSON`，JSON 字段仅 `mode`。renderer 先调用
`ValidateTransport(KindXHTTP, config)`；空 mode 规范化为 `auto`，其余仅接受 `auto`、`packet-up`、
`stream-up`、`stream-one`。当前 typed surface 没有 side-specific 字段，因此两侧输出相同，但非法 side
必须失败。

非法 settings arm、mode 或 side 返回 zero output + typed error，错误包含 side/path/validation_code；不返回
partial output，不 fallback/retry，不修改输入。产品仅修改 `internal/xraymodel/transport/**`；Worker 文档仅
修改 `docs/pm/PM06/workers/**`。不扩张其他 renderer、C17-F01/F02/F03、outbound builder、maps/raw patch、
Bundle/deployment/policy，也不删除业务代码。

当前合同是对历史 C14-F05 preflight 缺口的明确裁决。C14-F01 typed surface 与 C14-F03 validator 已在 main，
足以实现该最小 renderer；完整旧 lifecycle 与 C15-F01 收口见
[`2026-08-30_PM06_PRE_C14_F05.md`](../../archive/2026-08-30_PM06_PRE_C14_F05.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C14-F05 lifecycle 已完成；唯一产品 PR
  [#870](https://github.com/wcyws/xui/pull/870) 已合并，Function Issue #869 已关闭。
- PM Session：`01a050b1-dba2-7e72-a9dd-8ce9f4bee81d`，模型 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/7314/xui`，用户 `capi`，自有 HOME/CODEX_HOME/认证/token，完全访问、
  approval never、sudo root capability 已 fresh 验证。
- baseline：`origin/main@cf8ee6e8003213303cb88bf6c91833c5ebf419b5`；PM tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。fresh duplicate search确认无普通 C14-F05 Function
  Issue、产品 PR 或 branch；历史 #395/#402 仅为旧 blocker 文档 PR。
- 唯一 Function Issue [#869](https://github.com/wcyws/xui/issues/869) CLOSED。
- Active Worker：无。唯一正式 Worker Session `01a050b5-1da9-7ce0-9f62-810286cc17e8`
  (`gpt-5.6-luna` / `max`) 已归档；clean worktree `/home/capi/.codex/worktrees/4722/xui` 与已合并本地产品
  branch 已回收，远端产品 branch 已删除。启动环境为用户 `capi` 自有 HOME/CODEX_HOME/token、完全访问、
  approval never 与 sudo root capability；未创建 replacement Worker 或第二产品 branch。
- 合同与依赖：C14-F01 typed Config/XHTTP arm 与 C14-F03 validator 已在 main；C14-F05 先调用 validator，
  输出 typed `XHTTPSettingsJSON`。当前 typed surface 无 side-specific 字段，两侧输出相同；非法 side 严格失败。
- 允许路径：产品仅 `internal/xraymodel/transport/**`；Worker 文档仅 `docs/pm/PM06/workers/**`；PM current、
  archive/index 与 #298 由 PM 维护。
- 最小验证：inbound/outbound caller-shaped、空 mode→auto、四个明确合法 mode、validator/side failure、zero
  output、deterministic/input unchanged，以及 focused test/race/vet 和 `go test ./internal/xraymodel/...`。
- 产品交付：implementation commit `203d2e861e6788d07e77223fe686bff46701c1a5`；Worker Ready head
  `e6b265afb5ca600d87b4c4f5db88a7446eea4ea1`；final accepted PR head
  `07ff8030b063652043882751675f45618166cc6d`；merge
  `f156234706f386ba2df1624474b0e51e9442b1d4`。新增 typed `Side`、`XHTTPSettingsJSON`、
  `RenderXHTTPSettings` 与最小 internal/external tests；产品改动仅在 `internal/xraymodel/transport/**`。
- PM fixed-head 验收：C14-F05 → C14-F03 调用成立；validator-first；空 mode→auto，四个明确 mode 保持；
  inbound/outbound caller-shaped 输出一致；invalid validator/side 返回 zero output + `DomainError`，context 含
  side/path/validation_code；JSON 仅 mode；deterministic/input unchanged。focused test/race/vet、
  `go test ./internal/xraymodel/...`、gofmt、diff-check 全部 PASS；allowlist 与 PR/Issue linkage PASS。
- 删除/债务：未删除业务代码、fallback、兼容、备用或降级逻辑；无新增技术债。当前无 blocker。
- merged-main 验收：在 `origin/main@f156234706f386ba2df1624474b0e51e9442b1d4` 重跑 focused test/race/vet、
  `go test ./internal/xraymodel/...`、gofmt 与 merge diff-check，全部 PASS。
- 下一步：完成本 durable closeout 后向 Supervisor 返回短证据包；仅解除 C17-F02/F03 的一个 renderer 依赖，
  本 PM 不启动下一 Function。
