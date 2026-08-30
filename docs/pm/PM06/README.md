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

当前唯一任务是 `C15-F01 CreateSecurity(kind)`，为 PM05 `C12-F08` 提供真实 PM06-owned typed
`SecurityConfig` 类型面。输入仅为 `none`、`tls`、`reality`：`none` 不产生 settings；`tls` 与 `reality`
各自返回仅激活对应 typed settings arm 的确定性配置；未知 kind 返回 zero value + error，不 fallback、不猜默认、
不产生 partial output，也不修改外部状态。

最小实现沿用现有 `internal/xraymodel/transport.CreateTransport` 的 Go 风格，仅在
`internal/xraymodel/security/**` 收敛 `Kind`、typed config/settings 与 constructor；不预实现 TLS/REALITY
完整细节、证书 UI、inbound validator、compiler orchestration 或通用扩展框架。Worker 文档仅允许
`docs/pm/PM06/workers/**`。若实现需要发明会改变真实产品行为的字段或初始语义，Worker 必须停止并报 PM，
PM 再向 Supervisor 返回精确待裁决项。

近期 provider 事实仅保留：C17-F08 已提供 `RenderCanonicalJSON(config any) ([]byte, error)`；C17-F04 已提供
`CompileMinimalRouting(node ir.NodeIR) (map[string]any, error)`。两者均已合入 main，但不解除完整
compiler/identity maps、C23-F09 或 N05-F01 blocker。完整 lifecycle 证据见
[`2026-08-30_PM06_PRE_C15_F01.md`](../../archive/2026-08-30_PM06_PRE_C15_F01.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C15-F01 已由 PM fixed-head 验收，唯一产品 PR
  [#858](https://github.com/wcyws/xui/pull/858) 待合并。PM Session
  `01a05060-95c2-7ea0-8c38-3001310046a7`，模型
  `gpt-5.6-sol` / reasoning `medium`；assigned worktree `/home/capi/.codex/worktrees/245c/xui`，用户 `capi`
  自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、认证/token，full access、approval never、sudo root
  capability 已 fresh 验证。
- baseline：`origin/main` = `08343e0bad7c33cebb99d15f036c12611abcfb9f`；唯一 branch
  `pm06/c15-f01-create-security`；普通 Function Issue [#857](https://github.com/wcyws/xui/issues/857) OPEN；
  PM tracking [#298](https://github.com/wcyws/xui/issues/298) OPEN；产品 PR 尚未创建。
- Active Worker：唯一正式 Session `01a05065-218a-71f0-bdd5-3fcc0f1824a0`，`gpt-5.6-luna` / reasoning
  `max`，assigned worktree `/home/capi/.codex/worktrees/122b/xui`。用户 `capi`、自有 HOME/CODEX_HOME、
  full access、approval never、sudo root capability、GitHub token、baseline 和唯一 branch 均已通过 preflight；
  preflight commit `a1df1b37ffc899fb9c6f52b0e3d323b6cf0155d2`。初始 detached materialization 已在同一 Worker 内附着
  到唯一 branch，没有创建第二 Worker/branch。
- 合同与依赖：catalog/source 的有效最小事实是 `none/tls/reality → SecurityConfig` 且 none 不产生 settings；
  current canonical 与同包代码不存在冲突。现有 `CreateTransport` 提供相邻 typed constructor 风格；PM05
  C12-F08 是后续 consumer，本任务只提供真实类型面，不修改或启动 C12-F08。
- 允许路径：产品仅 `internal/xraymodel/security/**`；Worker 文档仅 `docs/pm/PM06/workers/**`；PM current、
  archive/index 与 #298 由 PM 维护。不得修改 PM05、catalog、其他 PM current 或 Supervisor global current。
- 最小验证：none/tls/reality constructor 形状、unknown kind error + zero output、一个 caller-shaped typed usage、
  输入不变（如适用），以及 focused test/race/vet/build；不增加无关矩阵。
- blocker：无。若真实字段或 none/tls/reality 初始语义出现会改变产品行为的冲突/缺口，则冻结实现并向
  Supervisor 返回精确待裁决项。
- 产品交付：实现 commit `5ecb7a9e98da297f5b7c56e4d26115cda0e16cf4`，Worker Ready head
  `9474939eb850015fb61b7c1dc65ba0e3adbbbb11`。产品路径仅 `security.go`、`security_test.go` 与
  `security_external_test.go`（均位于 `internal/xraymodel/security/`）。
- PM fixed-head 验收：`none` 无 settings arm；`tls`/`reality` 仅匹配的空 typed arm；unknown kind 返回
  `SecurityConfig{}` + `ErrUnsupportedKind`；external caller-shaped typed usage 可编译。allowlist、调用面、
  数据流与错误语义通过；focused `go test -count=1`、race、vet、build、gofmt、`git diff --check` 均 PASS。
  未删除业务代码、fallback、兼容、备用或降级逻辑；未修改 C12-F08。
- 下一步：合并 #858，确认 #857 关闭，更新 #298/PM06 current，停止归档 Worker并回收 clean branch/worktree。
- 已完成能力：C17-F08/F04 近期 provider 事实如上；C14-F01 constructor、C14-F03 validation、C15-F06
  REALITY short ID generator 均已在 main。旧 lifecycle 不作为当前 Session/branch 恢复入口。
- Reference：当前 catalog/source contract、canonical 与现有相邻 Go 风格已足够；仅出现具体 Xray 字段语义
  缺口时才按本 README 的 Reference 提示精确查看。
