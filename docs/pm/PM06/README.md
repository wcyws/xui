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

当前唯一任务是 `C14-F06 RenderWebSocketSettings(config)`。复用 package-owned `transport.Config`、`KindWS`、
placeholder `WSSettings{}` 与 C14-F03 `ValidateTransport`，且必须 validator-first。为本 Function 的明确输入
合同最小补齐 `host/path/headers/acceptProxyProtocol/heartbeatPeriod` 五字段；typed
`WebSocketSettingsJSON` 原样映射同名 JSON 字段，headers 不丢失且不修改输入。

validator 失败返回 zero typed output + typed `DomainError`，建议 code
`xray.transport.websocket_settings_invalid`，context 至少含 path/validation_code；无 partial、fallback、retry。
精确调用边为 C14-F06 → C14-F03，C17-F02/F03 → C14-F06。产品仅修改
`internal/xraymodel/transport/**`；Worker 文档仅修改 `docs/pm/PM06/workers/**`。不做 C14-F07 或其他 renderer、
C15/C16/C13/compiler，不启动 C17-F02/F03/F01、C23-F09 或 N05-F01。

pinned Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 已确认五字段 Go 类型与 JSON names；
C14-F04 收口与相邻 renderer 风格已迁入
[`2026-08-30_PM06_PRE_C14_F06.md`](../../archive/2026-08-30_PM06_PRE_C14_F06.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C14-F06 lifecycle 已完成；唯一 Function Issue
  [#882](https://github.com/wcyws/xui/issues/882) CLOSED，唯一普通产品 PR
  [#883](https://github.com/wcyws/xui/pull/883) MERGED。
- PM Session：`01a050ff-bb8d-7cf0-a192-3e77bc2ff6d3`，固定 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/10e3/xui`，用户 `capi` 自有 HOME/CODEX_HOME/认证/token，完全访问、
  approval never、sudo/root capability 已 fresh 验证。
- baseline：`HEAD=origin/main@ffe9e1c709c62f1b42f6ded6a11ebd2ecb9656b2`（Supervisor selection PR #881
  merge）；PM tracking [#298](https://github.com/wcyws/xui/issues/298) OPEN。fresh duplicate search确认无既有
  C14-F06/函数名普通 Issue、产品 PR、本地或远端实现 branch；正式 Session 列表确认无 Active Worker。
- Active Worker：无。唯一正式 Worker Session `01a05103-3b1e-76a1-aa0e-b8b40af80a4d`
  (`gpt-5.6-luna` / `max`) 已归档；assigned worktree `/home/capi/.codex/worktrees/005d/xui` 在确认 clean 后
  已回收，已合并本地实现 branch 与远端实现 branch 均已删除。未创建第二 Worker、实现 branch、Function
  Issue 或产品 PR。
- 合同与依赖：C14-F01 `Config`/`KindWS`/placeholder `WSSettings{}`、C14-F03 validator 与 C14-F04/F05/F08
  renderer 风格已在 main；pinned Xray-core 五字段 surface 与 current 冻结合同一致，无产品冲突。
- 允许路径：产品仅 `internal/xraymodel/transport/**`；Worker 文档仅 `docs/pm/PM06/workers/**`；PM current、
  archive/index 与 #298 由 PM 维护。
- 最小验证：五字段 typed/JSON、headers round-trip、zero-value、wrong/missing/multiple arm、validator-first、
  zero typed error/context、deterministic/input unchanged、internal/external caller-shaped tests、transport
  focused/race 与 xraymodel test/vet。
- Worker Ready：implementation commit `3e52c62f053f15fadb488d79d7758b784aae892f`；Worker Ready
  head `d1773e50bc7fb18c679444862b6f67b0cbb83259`。产品变更仅在
  `internal/xraymodel/transport/**`，Worker 文档仅 `docs/pm/PM06/workers/C14-F06.md`；PR 其余 PM current/
  archive/index 是 pre-Worker PM-owned 父提交。
- PM fixed-head 验收：allowlist PASS；C14-F06 → C14-F03 且 validator-first；五字段 exact typed/JSON mapping、
  headers round-trip、zero-value、wrong/missing/multiple arm、zero typed `DomainError` path/validation_code、
  deterministic/input unchanged 与 caller-shaped tests PASS。focused test、transport race、xraymodel vet/test、
  gofmt 全部 PASS；PM 已修正自身 archive 尾部空行以使 PR-level diff-check PASS。
- 产品交付：final accepted PR head `959ee983aafaa0ab12ec2cdb87d93c50746ededf`；product merge
  `13691ae87eeb84f3dc427b4ea462ee3410fe7b67`。merged-main 再次执行 focused test、transport race、xraymodel
  vet/test、gofmt 与 diff-check，全部 PASS。
- 删除/债务：未删除业务代码、fallback、兼容、备用或降级逻辑；无技术债或 blocker。
- 下游：仅解除 C17-F02/F03 的 WebSocket renderer edge，不使 C17-F02/F03 或 C17-F01 ready，不解除
  C23-F09/N05-F01；本 PM 不启动下一 Function，向 Supervisor 返回短证据包。
