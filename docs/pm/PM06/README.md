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

## 当前 Advanced Stream 顺序

当前唯一任务是 `C16-F06 RenderFinalMask(config)`。它只在 PM06-owned
`internal/xraymodel/advanced/**` 复用已合入的 typed `FinalMaskConfig` 和 C16-F05 `ValidateFinalMask`，输出
typed JSON object。调用链为 `FinalMaskConfig -> C16-F05 -> C16-F06 -> future C17-F02/F03`；本 lifecycle
不实现 callers，也不修改 transport/security/compiler/IR。

冻结行为：validator-first；非法配置返回 zero typed output + stable typed error；合法配置忠实渲染 TCP/UDP
masks、可选 settings 与完整 QUIC params/settings；空 TCP/UDP arrays 省略；确定、不修改输入、无
partial/fallback/retry。C16-F05 closeout 已迁入
[`2026-08-30_PM06_PRE_C16_F06.md`](../../archive/2026-08-30_PM06_PRE_C16_F06.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C16-F06 lifecycle 已完成；唯一 Function Issue
  [#928](https://github.com/wcyws/xui/issues/928) CLOSED；唯一普通产品 PR
  [#929](https://github.com/wcyws/xui/pull/929) MERGED；product merge
  `2bf213f9d8495ca3602cb28447e62f1d44c42bb4`；tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。
- PM Session：本次正式 PM06 Session，固定 `gpt-5.6-sol` / reasoning `medium`；assigned worktree
  `/home/capi/.codex/worktrees/a78a/xui`。用户 `capi` 自有 HOME/CODEX_HOME/认证/token、filesystem unrestricted、
  approval never 与 sudo/root capability 已 fresh 验证。
- baseline：启动基线 `origin/main@72b1dfcafc5dca373fddaa5b255ec6dde047d9f7`，包含 #921–#927；merged main
  `2bf213f9d8495ca3602cb28447e62f1d44c42bb4`。启动前无重复 C16-F06 Function Issue、普通产品 PR 或远端实现分支。
- Worker：唯一正式 Worker Session `01a0524f-0d5b-7bd2-a85b-6bdf892fb511`，固定 `gpt-5.6-luna` /
  reasoning `max`，系统分配 worktree `/home/capi/.codex/worktrees/38b6/xui`；用户 `capi` 自有
  HOME/CODEX_HOME/GitHub 认证、filesystem unrestricted、approval never 与 sudo/root capability 已 fresh
  验证。初始 detached materialization 已在同一 Worker 内纠正，现附着唯一 branch/upstream
  `pm06/c16-f06-render-final-mask`，HEAD `e1c5927e8ed653a02d6b26af410d21b2446c1220`，工作区干净；PM 启动验收通过。
- Worker implementation `c4468c417c658a285a7c2688eba99303492a76f2`；Worker Ready head
  `0140d1476a57e2b821bd8d8f5b745ee86d658f8c`；final accepted PR head
  `a306b8ef8c280569129f70a7cdc6a85af0f5aaa4`。PM 已核对 exact diff/allowlist、validator-first 调用、typed
  output/error、空数组省略、完整 settings/QUIC 映射、确定性、输入保持与深拷贝隔离；没有产品返修项。
- PM fixed-head 验证：`go test -count=1 ./internal/xraymodel/advanced/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 diff-check 全部通过。
  merged main 独立复验同样通过。
- 冻结边界：产品只改 `internal/xraymodel/advanced/**`；Worker 文档只改
  `docs/pm/PM06/workers/C16-F06.md`。不得修改 transport/security/compiler/IR 或其他 PM 产品路径。
- 排除 C13-F06–F10、C15-F03、其他 C16、C11-F04、C17-F02/F03/F01、C23-F09、N05-F01；不预派后续链；
  C13-F06 relay 标识与 C15-F03 allowInsecure/removed-feature 冲突保持未裁决。
- 生命周期收口：Worker Session 已归档；远端实现 branch 已由 merge lifecycle 删除；clean Worker worktree 与
  merged local implementation branch 已回收。无技术债或 blocker；未启动或预派下一 Function，后续由
  Supervisor 基于 fresh provider 状态选择唯一下一项。
