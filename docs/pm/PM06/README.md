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

## 当前起步

当前只启动 `C17-F04 CompileMinimalRouting(ir)` 单 Function。它无 direct callee，现有 `ir.NodeIR` 已提供
inbound stable ID/tag/`ResolvedOutboundID` 与 outbound stable ID/tag，无需等待 C11-F04 或 C12/C13 builder。
它只编译 IR 中已有的显式 inbound → outbound 映射，不提供用户通用路由，也不发明默认 outbound。

最小签名冻结为
`CompileMinimalRouting(node ir.NodeIR) (map[string]any, error)`：成功返回 `{"rules": [...]}` routing JSON
tree；没有显式映射时 `rules` 为 non-nil 空数组。每条 rule 仅含 `type: "field"`、单元素 `inboundTag` 与
`outboundTag`。规则按现有 normalized IR canonical inbound 顺序 `(tag, id, port)` 稳定输出；实现只排序自己的
副本，不修改输入。显式 outbound ID 无匹配项或所需 inbound/outbound tag 为空时，返回 nil output 与包含
stable `inbound_id` 的 error；不返回 partial，不 fallback/retry。

C17-F04 完成只解除 C17-F01 的一个 leaf blocker，不解除完整 compiler/identity maps、C23-F09 或 N05-F01。
不得扩张到其他 C17、C11/C12/C13、Bundle、Draft/deployment 或通用路由。

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C17-F04 implementation 已由 PM fixed-head 验收通过，唯一产品 PR Ready、待合并。PM Session
  `01a05049-786e-7ac3-85e5-e2444e139bdd`，模型 `gpt-5.6-sol` / reasoning `medium`；assigned worktree
  `/home/capi/.codex/worktrees/0ebe/xui`，用户 `capi` 自有 HOME/CODEX_HOME/token，full access、approval never、
  sudo root capability 已 fresh 验证。
- 当前任务：Function Issue [#854](https://github.com/wcyws/xui/issues/854)；PM tracking
  [#298](https://github.com/wcyws/xui/issues/298) 保持 OPEN；唯一实现 branch
  `pm06/c17-f04-compile-minimal-routing`，baseline
  `origin/main@c8cd62c9983d14bcd5e3729eb578fa0ab2a466ad`；唯一产品 PR 为 #855。
- Active Worker：Session `01a0504d-ad33-7d93-b3b4-2a87194ade52`，`gpt-5.6-luna` / reasoning `max`；用户
  `capi` 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex` 与 GitHub token；danger-full-access、approval
  never、sudo root capability；独立 worktree `/home/capi/.codex/worktrees/eaa5/xui`；branch/upstream
  `pm06/c17-f04-compile-minimal-routing` / `origin/pm06/c17-f04-compile-minimal-routing`，startup head
  `3e6a5ba2cc68463d2ca98c7d2da8f289cc62ae59`，baseline
  `origin/main@c8cd62c9983d14bcd5e3729eb578fa0ab2a466ad`，worktree clean。Codex 初始 materialize 为 detached
  HEAD，已在同一 Worker 内按 PM 启动修正授权附着到唯一既有 branch；没有创建第二 Worker/branch/PR。
- 产品交付：唯一 PR [#855](https://github.com/wcyws/xui/pull/855) OPEN、Ready、MERGEABLE；implementation
  `48aea18a0294a44d9596219502474d45d8ef6d13`，PM reviewed/accepted head
  `66ad39515c58e0dd78ce94eeb7e92e28f13eb57a`。修改仅包含本 lifecycle 的 PM06 current/archive/Worker 文档与
  `internal/xraymodel/compiler/minimal_routing.go`、`minimal_routing_test.go`。
- PM fixed-head 验收：allowlist、F04→F08 caller-shaped 调用链、显式映射数据流、canonical 副本排序、
  nil-on-error + `inbound_id`、non-nil empty rules 和输入不变均通过；`go test -count=1`、`go test -race
  -count=1`、`go vet`、`go build`（均限 `./internal/xraymodel/compiler`）、gofmt 与 `git diff --check` PASS。
- C17-F04 合同：输入仅使用现有 `ir.NodeIR` 中 inbound ID/tag/`ResolvedOutboundID` 与 outbound ID/tag；输出
  仅为显式 field rules routing tree；空映射返回 non-nil 空 rules；错误为 nil output 且包含 `inbound_id`；
  deterministic、输入不变、无 partial/fallback/retry/default outbound。
- C17-F04 允许路径：产品仅 `internal/xraymodel/compiler/**`；Worker 文档仅
  `docs/pm/PM06/workers/**`。PM current/archive/tracking 由 PM 维护。
- 最小验证：单映射、多映射稳定顺序、无映射空结果、悬空 outbound、空 tag、输入不变，以及把 F04 输出
  交给 C17-F08 的 caller-shaped test；只做必要 focused test/race/vet/build。
- 近期 provider：C17-F08 已完整闭环并提供
  `RenderCanonicalJSON(config any) ([]byte, error)`；实现 `a801ee432d0d03f6cd1dabcd7e2c5b1df5e679e0`，
  产品 merge `d591b610c93fd30b3106c8e862b746149eab3a34`，durable closeout
  `c8cd62c9983d14bcd5e3729eb578fa0ab2a466ad`。完整旧 lifecycle 见
  [`2026-08-30_PM06_PRE_C17_F04.md`](../../archive/2026-08-30_PM06_PRE_C17_F04.md)。
- compiler identity 合同：C17-F01 `CompiledNode.AppliedIdentities` 是 client/inbound/outbound maps 唯一 provider；
  maps 在 raw patch 后基于同一 final tree/provenance 生成，与最终 Xray JSON 原子一致。C17-F02/F03/F08/F09
  均不是完整 maps provider；active edge 为 `C23-F09 → C17-F01`。
- 当前 blocker：C17-F01 仍缺 C17-F02/F03/F05/F06/F07/F10 与完整 C11/C12/C13 provider；C23-F09、N05-F01
  继续 blocked。C17-F04 自身无 blocker。
- 下一步：同步 PM acceptance 文档到同一 Worker/branch 后合并 #855，关闭 #854，完成 README/#298 与
  Worker/branch/worktree 回收；不得启动下一 Function。
- 已完成能力：C14-F01 constructor、C14-F03 validation 与 C15-F06 REALITY short ID generator 已在 main；
  旧 lifecycle 证据按相关性归档，不作为 current Session/branch/main 恢复入口。
- Reference：本阶段未读取 Reference；current、Reviewer 结论与代码已足够冻结 F04，只有出现具体 Xray 字段
  语义缺口时才按本 README 的 Reference 提示精确查看。
