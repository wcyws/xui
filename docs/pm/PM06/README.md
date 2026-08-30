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

下一条只启动 `C17-F08 RenderCanonicalJSON(config)` 单 Function。它是无 direct callee 的 2-point leaf，为
C17-F01 raw-patch 后 final JSON 与 identity maps 一致性提供稳定 render 边界，但其完成不代表 compiler maps、
C17-F01、C23-F09 或 N05-F01 可用。合同与顺序见
[`REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md`](../../core/REVIEW_2026-08-30_C17_COMPILER_IDENTITY_MAP_PROVIDER.md)。

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C17-F08 lifecycle 已完成；替代 PM06 Session `01a05035-6cfe-7af2-ab52-1a5530675082` 完成接续、验收、
  合并与收口。旧 PM06 Session `01a05012-2e84-7680-b1c4-70082cd79e2e` 因 usage limit/systemError 停止，未留下
  Worker 或产品变更。
- 当前任务：无；PM tracking [#298](https://github.com/wcyws/xui/issues/298) 保持 OPEN；Function Issue
  [#851](https://github.com/wcyws/xui/issues/851) 已关闭；唯一产品 PR
  [#852](https://github.com/wcyws/xui/pull/852) 已以 merge commit
  `d591b610c93fd30b3106c8e862b746149eab3a34` 合入 main。
- 已交付：`internal/xraymodel/compiler.RenderCanonicalJSON(config any) ([]byte, error)`；使用标准库验证 caller-owned
  JSON value，保留 `json.Number`，递归稳定 object key 顺序并规范化嵌套 `json.RawMessage`。invalid/unsupported
  input 返回 nil bytes 与 error，无 partial、外部状态、patch、业务结构校验、cache/retry/fallback。
- C17-F08 合同：caller-owned JSON tree/value → deterministic canonical bytes；等价 object 不受 key 输入顺序影响；
  invalid JSON/tree 或 unsupported value 返回 nil/zero bytes 与 error，不得 partial。只做稳定序列化，不 patch、
  不校验 Xray 业务结构、不生成 maps、不 cache/retry/fallback、不拥有外部状态。
- compiler identity 合同：C17-F01 `CompiledNode.AppliedIdentities` 是 client/inbound/outbound maps 唯一 provider；
  maps 在 raw patch 后基于同一 final tree/provenance 生成，与最终 Xray JSON 原子一致。C17-F02/F03/F08/F09
  均不是完整 maps provider；active edge 为 `C23-F09 → C17-F01`。
- 当前 blocker：C17-F08 完成后仍缺 C11-F04/C12/C13 实际 input/builders 与其余 C17 compiler leaves；
  C17-F01、C23-F09、N05-F01 均不可声称可用。后续每次只选择一个既有 Function，不新增 cache/retry/fallback、
  第二套 map store 或一次性 compiler 实现。
- lifecycle 证据：implementation `a801ee432d0d03f6cd1dabcd7e2c5b1df5e679e0`；accepted/final
  `4856f90a27af6a1ba5673210593a549c60c32a76`；merge `d591b610c93fd30b3106c8e862b746149eab3a34`。
  PM fixed-head `go test -count=1`、`go test -count=1 -race`、`go vet`、`go build`（均限
  `./internal/xraymodel/compiler`）与 `git diff --check` PASS。
- Worker closeout：Session `01a05039-7113-7100-a4a9-f1dca2e3fbe1` 已归档；远端产品 branch 已删除；clean
  Worker worktree `/home/capi/.codex/worktrees/f1b2/xui` 与已合并本地 branch 已回收。未删除业务代码、fallback、
  兼容、备用或降级逻辑，无需删除审批。
- 下一步：本 PM 不启动下一 Function；由 Supervisor 根据 fresh C11/C12/C13 与 C17 provider 状态决定后续。
- 已完成能力：C14-F01 constructor、C14-F03 validation 与 C15-F06 REALITY short ID generator 已在 main；
  旧 lifecycle 证据按相关性归档，不作为 current Session/branch/main 恢复入口。
- Reference：本阶段 Review 未新增或读取 Reference；只有后续具体 Xray config 字段语义在 current 文档和代码
  仍不足时，才按本 README 的 Reference 提示精确查看。
