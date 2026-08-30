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

## 当前 Security 顺序

最新完成任务是 `C15-F04 RenderRealitySettings(config, side)`，Function Issue
[#897](https://github.com/wcyws/xui/issues/897) CLOSED。renderer 固定消费已完成的 C15-F02
`ValidateSecurity`，并为未来 C17-F02/F03 caller 提供 typed REALITY settings；这些 caller 与相邻 Function
均未启动。

pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的
`infra/conf/transport_security.go` 已冻结最小 typed surface：inbound/server 为 `target`、`serverNames`、
`privateKey`、`shortIds`；outbound/client 为 `fingerprint`、`serverName`、`publicKey`、`shortId`、`spiderX`。
输出按 side 互斥过滤，错误返回 zero typed output 与稳定 context，不回显 private key；确定性、不修改输入。

C15-F02 完整 closeout 已迁入
[`2026-08-30_PM06_PRE_C15_F04.md`](../../archive/2026-08-30_PM06_PRE_C15_F04.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C15-F04 lifecycle 已完成；唯一 Function Issue [#897](https://github.com/wcyws/xui/issues/897) CLOSED；
  唯一普通产品 PR [#898](https://github.com/wcyws/xui/pull/898) MERGED；product merge/main
  `aced414419a4f3eeaf9d1d32894e0972456e087d`。
- PM Session：`01a0518b-643f-7120-97ef-82406f041050`，固定 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/fb3e/xui`。用户 `capi` 自有 HOME/CODEX_HOME/认证/token、filesystem
  unrestricted、approval never 与 sudo/root capability 已 fresh 验证。
- baseline：`HEAD=origin/main@646838bb4b8c85f88ce9e52fe516b4018c386591`，包含 C15-F02 product merge #894
  `35cb37898e87fd2a61d69d57d61b5ac2a944ed84`、PM closeout #895
  `9d57b31dfcf5aa88f7c501b3f310f826f1c48657` 与 Supervisor closeout #896；tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。
- fresh duplicate search：创建前无 C15-F04/RenderRealitySettings 普通 Function Issue、PR 或实现 branch。
- Worker：唯一正式 Worker Session `01a05191-eebc-72a3-b9da-bede9fd1f06f`，固定
  `gpt-5.6-luna` / reasoning `max`，assigned worktree `/home/capi/.codex/worktrees/1e65/xui`；创建流程先以
  correct seed detached materialize，后在同 Session/同 worktree 安全切换唯一既有 branch 并完成启动验收。
  用户 `capi` 自有 HOME/CODEX_HOME/GitHub 认证，filesystem unrestricted、approval never 与 sudo/root
  capability 已 fresh 验证。实现 commit `29a6b9c35b8c701c5047865ab8b804a574b9a14d`；最小性返修
  `b3ed16c`；Worker Ready head `c4da3c1e2a65ca8539099a2a9a2be73134baafb1`；PM accepted/final PR head
  `d3fb267f9c08b35158378c419d78fc6e091f64f4`。Session 已归档；remote/local branch 与 clean worktree 已回收。
- 实际修改仅 `internal/xraymodel/security/**`、Worker task、PM06 README/archive/index；未启动或修改
  C15-F03/F05-F08、C16/C17、C23-F09 或 N05-F01。
- PM fixed-head 验收：完整 diff/allowlist、typed fields、validator-first、side filtering、zero output、stable
  non-secret error context、determinism/input unchanged/output isolation 与 external caller-shaped test 已核对；
  PM 在 final PR head 与 merged main 独立复跑 security focused/race、全 `internal/xraymodel`
  test/vet/build、gofmt 与 diff-check，全部通过。
- 回收与债务：远端实现 branch 已由 merge lifecycle 删除；未删除业务、fallback、兼容、备用或降级逻辑；
  无技术债或 blocker。C15-F04 只解除 C17-F02/F03 的 REALITY renderer edge，不使这些 caller、C17-F01、
  C23-F09 或 N05-F01 ready；未预派下一 Function。
