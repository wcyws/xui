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

当前唯一任务是 `C16-F05 ValidateFinalMask(config, transport)`。它在 PM06-owned
`internal/xraymodel/advanced/**` 建立唯一 typed `FinalMaskConfig`/QUIC seam，输出现有
`ir.ValidationReport`；直接 caller 为后续 C16-F06，无 direct callee。C16-F06 后续由 C17-F02/F03 消费，
本 lifecycle 不实现任何 caller，也不修改只读消费的 `transport.Config` 或 `ir.ValidationReport`。

pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的
`infra/conf/transport_finalmask.go`、`infra/conf/transport_internet.go` 与相关 Hysteria transport 配置冻结
TCP/UDP mask 类型、QUIC congestion/profile 和关键范围。采用其实际允许集合和边界；拒绝其 Build 期间
lowercase/default 写回、debug 环境变量副作用及旧 Hysteria 字段兼容路径。C15-F08 closeout 已迁入
[`2026-08-30_PM06_PRE_C16_F05.md`](../../archive/2026-08-30_PM06_PRE_C16_F05.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C16-F05 lifecycle 已完成；唯一 Function Issue
  [#906](https://github.com/wcyws/xui/issues/906) CLOSED；唯一普通产品 PR
  [#907](https://github.com/wcyws/xui/pull/907) MERGED；product merge
  `f31001d614cee9022ff6615716d376cd50bfb32c`；tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。
- PM Session：`01a051cb-3fd8-7503-bd7c-97ca51639591`，固定 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/c1fa/xui`。用户 `capi` 自有 HOME/CODEX_HOME/认证/token、filesystem
  unrestricted、approval never 与 sudo/root capability 已 fresh 验证。
- baseline：`HEAD=origin/main@9a3b57a094de34dd485c56511b7413ea5817f5fc`，包含 Supervisor dispatch
  #905；唯一实现 branch `pm06/c16-f05-validate-final-mask`。
- Worker：唯一正式 Worker Session `01a051d2-6052-7b61-94e1-f0d98eaf3995`，固定
  `gpt-5.6-luna` / reasoning `max`，系统分配 worktree `/home/capi/.codex/worktrees/7ae8/xui`；用户 `capi`
  自有 HOME/CODEX_HOME/GitHub 认证，filesystem unrestricted、approval never 与 sudo/root capability 已
  fresh 验证。启动 HEAD `bd7cebc49a4af8801386620880f22bf633b359ec`，branch/upstream 已收敛到唯一
  `pm06/c16-f05-validate-final-mask`，工作区干净；PM 启动验收通过。完成后 Session 已归档，remote branch
  已由 merge lifecycle 删除，clean Worker worktree 与 merged local branch 已回收。
- 冻结边界：产品只改 `internal/xraymodel/advanced/**`；Worker 文档只改
  `docs/pm/PM06/workers/C16-F05.md`。`internal/xraymodel/transport/**` 与 `internal/xraymodel/ir/**` 只读；
  如需修改则停止并上报 Supervisor。
- 不启动 C16-F06、C13-F12/F05-F11、C11-F04、C15-F03、C17-F02/F03/F01、C23-F09、N05-F01，
  不预派后续链；C15-F03 的 allowInsecure/removed-feature 冲突保持未裁决。
- Worker implementation `b8d643fa6017afb89cd2b88f3b3d97e84239cff1`；首次 Ready head
  `08ed8c357aad0d69ec01bf9f4232bf6e87d7c23b`；PM 要求补齐 mask settings 数据 seam 后的 accepted head
  `feb797ae3bd878ba290c207976996ed1f7a86145`；PM acceptance/final PR head
  `ec1c61deeaadb9d517f526ac064323464f246b9d`。
- PM 已核对完整 diff/allowlist：typed `FinalMaskConfig` 携带 nominal TCP/UDP mask、可选 pinned-compatible
  settings 与完整 QUIC 参数；validator 使用 pinned mask/congestion/profile/bandwidth/range 规则，稳定输出
  `ir.ValidationReport`，不修改输入，也不按 transport kind 额外禁止 mask。调用链为 typed config → C16-F05
  provider → 后续 C16-F06 consumer；caller 保持未启动。
- PM fixed-head 验证：`go test -count=1 ./internal/xraymodel/advanced/...`、
  `go test -count=1 ./internal/xraymodel/...`、`go vet ./internal/xraymodel/...`、gofmt 与 diff-check 全部通过。
  merged main 独立复验同样通过。当前没有技术债或 blocker；未启动或预派下一 Function。
