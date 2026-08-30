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

最新完成的是 `C16-F07 ValidateXMUX(config)`。它只在 PM06-owned
`internal/xraymodel/advanced/**` 建立 pinned Xray-core `v26.7.28@5ca6f4b7` 六字段 typed XMUX 输入并返回
确定性的 `ValidationReport`。校验仅拒绝解析后正上界同时启用的 `maxConcurrency` 与 `maxConnections`，
保留范围字符串且不修改输入；最小表驱动测试覆盖空值、单侧合法和互斥非法。

本 lifecycle 只实现 provider，唯一 caller C16-F08 已解除依赖但尚未启动；不实现 C16-F10 或任何 compiler caller，也不触碰
C13-F06、C15-F03、C11-F04、C17-F02/F03/F01、C23-F09、N05-F01。C16-F09 closeout 已迁入
[`2026-08-30_PM06_PRE_C16_F07.md`](../../archive/2026-08-30_PM06_PRE_C16_F07.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C16-F07 lifecycle 已完成；唯一 Function Issue
  [#952](https://github.com/wcyws/xui/issues/952) CLOSED；tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN；唯一普通产品 PR
  [#953](https://github.com/wcyws/xui/pull/953) MERGED；product merge
  `ea8ebf2c806ec64cf626ba2202d7887ae1234150`；closeout PR #954 MERGED。
- PM Session：正式 Session `01a052e4-a93c-7be1-93a6-c463f08a9d57`，固定 `gpt-5.6-sol` / reasoning
  `medium`；assigned worktree `/home/capi/.codex/worktrees/b232/xui`。当前 Linux 用户 `capi`（uid 1002），
  HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、GitHub 认证、filesystem unrestricted、approval never
  与 sudo/root capability 已 fresh 核验；未进入或切换共享/其他 Role worktree。
- baseline：fresh `origin/main@f67e8c26f1968fc7a03008e6168c1a53b27f5163`；创建前确认没有重复
  C16-F07 Function Issue、产品 PR 或远端实现分支，Reviewer PR #951 已合并且不属于产品实现。
- Worker：唯一正式 Session `01a052ea-9f9f-7ce2-a200-807c6341d701`，固定 `gpt-5.6-luna` / reasoning
  `max`，由 capi saved project 创建并分配独立 worktree `/home/capi/.codex/worktrees/2640/xui`；现已归档。
  用户 `capi`（uid 1002）、HOME/CODEX_HOME、filesystem unrestricted、approval never、`sudo -n true`、
  GitHub 认证、唯一 branch 与 merge-base 已核验；初始 detached materialization 已在同一 Worker worktree 内
  附着既有 `pm06/c16-f07-validate-xmux`，启动验收通过。
- Worker implementation `6aa05e660ce7259afbdab33b209a106d5e02ed34`；Ready head
  `fd46c7daacec45d393f5420df144f33f05d55abb`。PM 已核对六字段 typed 输入、Xray `Int32Range` 端点顺序与
  `To > 0` 互斥语义、范围字符串保持、确定性、输入不变、无 caller 与 allowlist；没有产品返修项。
- PM fixed-head 验证：`gofmt -d internal/xraymodel/advanced/xmux.go internal/xraymodel/advanced/xmux_test.go`、
  `go test -count=1 ./internal/xraymodel/advanced/...`、`go test -count=1 ./internal/xraymodel/...` 与
  `git diff --check origin/main...HEAD` 全部通过；merged-main 同范围验证也已通过。
- 冻结边界：产品只改 `internal/xraymodel/advanced/**`；Worker 文档只改
  `docs/pm/PM06/workers/C16-F07.md`。PM 可维护本 README 与本 lifecycle 必需的 PM06 archive/index。
- 排除 C16-F08、C16-F10、任何 compiler caller、C13-F06、C15-F03、C11-F04、C17-F02/F03/F01、
  C23-F09、N05-F01；不预派后续链，不自行裁决 relay 标识、allowInsecure 或 removed-feature。
- 生命周期收口：Worker Session 已归档；远端实现分支已删除；clean Worker worktree 与 merged local branch
  已回收。C16-F08 是唯一下游 caller，是否启动仍由 Supervisor fresh 决定；不预派。
- blocker / 技术债：无。
