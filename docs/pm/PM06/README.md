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

当前唯一任务是 `C14-F07 RenderGRPCSettings(config)`。复用 package-owned `transport.Config`、`KindGRPC`、
placeholder `GRPCSettings{}` 与 C14-F03 `ValidateTransport`，且必须 validator-first。仅为本 Function 扩充
八字段 typed surface：`serviceName`、`authority`、`multiMode`、`idle_timeout`、`health_check_timeout`、
`permit_without_stream`、`initial_windows_size`、`user_agent`，并渲染 typed `GRPCSettingsJSON`。

validator 失败返回 zero typed output + typed `DomainError`，code
`xray.transport.grpc_settings_invalid`，context 至少含 path/validation_code；无 partial/fallback/retry。
非正 `idle_timeout`/`health_check_timeout` 归零，负 `initial_windows_size` 归零；其他值原样映射且不修改输入。
精确调用边为 C14-F07 → C14-F03，C17-F02/F03 → C14-F07。产品仅修改
`internal/xraymodel/transport/**`；Worker 文档仅修改 `docs/pm/PM06/workers/C14-F07.md`。不做其他 renderer、
C15/C16/C13/compiler，不启动 C17-F02/F03/F01、C23-F09 或 N05-F01。

pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 已 fresh 确认八字段 Go 类型、
JSON names 与三项归零语义，和 current 产品裁决一致。C14-F06 收口与相关 provider 证据已迁入
[`2026-08-30_PM06_PRE_C14_F07.md`](../../archive/2026-08-30_PM06_PRE_C14_F07.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C14-F07 lifecycle 已完成；唯一 Function Issue
  [#889](https://github.com/wcyws/xui/issues/889) CLOSED，唯一普通产品 PR
  [#890](https://github.com/wcyws/xui/pull/890) MERGED。
- PM Session：`01a05157-fcb9-7fb2-aff7-47b59c8e3b1f`，固定 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/cdb3/xui`，用户 `capi` 自有 HOME/CODEX_HOME/认证/token，完全访问、
  approval never、sudo/root capability 已 fresh 验证。
- baseline：`HEAD=origin/main@996b634a4562bea666a8b539b1fc874334e219fd`（产品裁决 PR #888 merge）；PM tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。fresh duplicate search确认无既有 C14-F07/函数名普通
  实现 Issue、产品 PR 或实现 branch；正式 Session 列表确认启动前无 Active Worker。
- Active Worker：无。唯一正式 Worker Session `01a0515b-8f4f-7700-bce8-73f0a8d27f75`
  (`gpt-5.6-luna` / `max`) assigned worktree `/home/capi/.codex/worktrees/7986/xui`，使用用户 `capi` 自有
  HOME/CODEX_HOME/认证/token，filesystem unrestricted、approval never；已在 Ready handoff 后归档。启动时
  唯一 branch 短暂被 PM worktree占用，PM 在同一 clean `c55cd66` detach 后 Worker 恢复 checkout；未创建
  replacement Worker/branch/Issue/PR。Worker 环境 `sudo -n` 不可用但 gid 0/属于 sudo group，且本 Function
  无特权系统操作，未影响实现或验证。
- 合同与依赖：C14-F01 `Config`/`KindGRPC`/placeholder `GRPCSettings{}`、C14-F03 validator 与相邻 typed renderer
  风格已在 main；pinned Xray-core 八字段 surface 与 current 冻结合同一致，无产品冲突。
- 允许路径：产品仅 `internal/xraymodel/transport/**`；Worker 文档仅
  `docs/pm/PM06/workers/C14-F07.md`；PM current、archive/index 与 #298 由 PM 维护。
- Worker Ready：implementation `df1b8ea38a9dd1d8b212ecb4e86c37372b8e6e8b`；evidence correction/product
  Ready `128780da0bb803e064b2a848eb0484713a6f8cdd`；Worker docs head
  `6476ee123d2d49a6685b3faf859e3e9017c82cc7`。实际产品路径仅
  `internal/xraymodel/transport/**`，Worker 文档仅 `docs/pm/PM06/workers/C14-F07.md`。
- PM fixed-head 验收：allowlist PASS；C14-F07 → C14-F03 且 validator-first；八字段 typed/exact JSON mapping、
  zero-value、三项归一化、wrong/missing/multiple arm、zero typed DomainError path/validation_code、deterministic、
  normalization input unchanged 与 internal/external caller-shaped tests PASS。transport focused/race、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 diff-check 全部 PASS。
- 删除/债务：未删除业务代码、fallback、兼容、备用或降级逻辑；无技术债或 blocker。
- 下游：仅解除 C17-F02/F03 的 gRPC renderer edge；不使 C17-F02/F03 或 C17-F01 ready，不解除
  C23-F09/N05-F01；不预派下一 Function。
