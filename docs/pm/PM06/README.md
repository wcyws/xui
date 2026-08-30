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

## 最新 Advanced Stream 能力

最新完成的是 `C16-F09 RenderMux(config)`。它只在 PM06-owned
`internal/xraymodel/advanced/**` 实现 typed Mux/XUDP config 与 JSON renderer，输出 `enabled`、
`concurrency`、`xudpConcurrency`、`xudpProxyUDP443`。策略只接受 `reject`、`allow`、`skip`，空值默认
`reject`；保持确定性、输入不变，非法策略返回 zero typed output 与明确 typed error。

本 lifecycle 只实现 provider，不实现 C17 caller、不增加 direct call，也不实现 C16-F10 版本能力矩阵、
版本参数或 fallback。C16-F06 closeout 已迁入
[`2026-08-30_PM06_PRE_C16_F09.md`](../../archive/2026-08-30_PM06_PRE_C16_F09.md)。

catalog 冲突：`active_function_ownership.csv` 与 `active_call_edges.csv` 同时把 C17-F02
`CompileInbounds`、C17-F03 `CompileOutbounds` 列为 C16-F09 caller；但 pinned Xray-core
`v26.7.28@5ca6f4b7` 的 `infra/conf/xray.go` 将 `MuxSettings *MuxConfig` 仅置于
`OutboundDetourConfig`。影响是把 C16-F09 接入 C17-F02 会生成非权威 inbound mux。建议 owner：catalog/
compiler ownership 的 Supervisor/Reviewer 在启动 C17-F02 前移除 inbound edge，保留 C17-F03 outbound
consumer；本轮不自行改 catalog，也不接入 inbound。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C16-F09 lifecycle 已完成；唯一 Function Issue
  [#948](https://github.com/wcyws/xui/issues/948) CLOSED；唯一普通产品 PR
  [#949](https://github.com/wcyws/xui/pull/949) MERGED；product merge
  `14a90577752111f27c59d7f65567cd5af935a776`；tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。
- PM Session：本次正式 PM06 Session，固定 `gpt-5.6-sol` / reasoning `medium`；assigned worktree
  `/home/capi/.codex/worktrees/57da/xui`。用户 `capi` 自有 HOME/CODEX_HOME/认证/token、filesystem unrestricted、
  approval never 与 sudo/root capability 已 fresh 验证。
- baseline：`origin/main@fff647cb213ab31870c51ce4ba21ce9b2647cf63`，包含 C13-F10 product merge
  `811de79b049d62116bd73910f9ebad17c2109c0e`。启动前无重复 C16-F09 Function Issue、普通产品 PR 或远端
  实现分支；Supervisor 启动 PR #947 已合并，不是产品 PR。
- Worker：唯一正式 Worker Session `01a052c6-8d5d-7940-9fe2-0191a0189637`，固定 `gpt-5.6-luna` /
  reasoning `max`，由 capi saved project 创建并分配独立 worktree `/home/capi/.codex/worktrees/2878/xui`；
  filesystem unrestricted、approval never、sudo/root capability、用户 `capi` 自有 HOME/CODEX_HOME/GitHub
  认证已核验。初始
  detached materialization 已在同一 Worker 内纠正并附着既有唯一 branch `pm06/c16-f09-render-mux`；
  baseline `fff647cb213ab31870c51ce4ba21ce9b2647cf63`，启动验收通过；现已归档。
- Worker implementation `db7e01c1799eb4ab2836d51303eed44f4ab3bd4e`；final accepted PR head
  `01d8f20cd84b0d870c90f9318f93ed55209d454c`。PM 已核对 typed I/O、四字段映射、三种策略、空值默认、
  zero typed output/error、确定性、输入保持、无 caller 与 allowlist；没有产品返修项。
- PM fixed-head 与 merged-main 验证：`go test -count=1 ./internal/xraymodel/advanced/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 和 diff-check 全部通过。
- 冻结边界：产品只改 `internal/xraymodel/advanced/**`；Worker 文档只改
  `docs/pm/PM06/workers/C16-F09.md`。不得修改 transport/security/compiler/IR、catalog 或其他 PM 产品路径。
- 排除 C16-F10、C13-F06、C15-F03、C17-F02/F03/F01、C23-F09、N05-F01；不预派后续链。C13-F06 与
  C15-F03 未决保持不动；XUDP 版本策略属于 C16-F10/capability 层。
- 生命周期收口：Worker Session 已归档；远端实现分支已删除；clean Worker worktree 与 merged local branch
  已回收。无 blocker 或技术债；catalog inbound caller 冲突继续交 Supervisor/Reviewer 在启动 C17-F02 前处理。
