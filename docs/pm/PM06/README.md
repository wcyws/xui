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

最新完成任务是 `C15-F02 ValidateSecurity(config, protocol, transport, side)`，Function Issue
[#893](https://github.com/wcyws/xui/issues/893) CLOSED。实现复用 C15-F01 `SecurityConfig`/kind/typed arms、
`ir.ProtocolKind`/`ir.ValidationReport`、transport typed kind/config 与 inbound/outbound `Side`；不新增通用
validation framework。

validator 纯内存、确定性且不修改输入：检查 security kind/settings arm 结构和冻结的 P0 组合。VLESS 接受
RAW/XHTTP/WS/gRPC + None/TLS，REALITY 仅接受 RAW/XHTTP/gRPC；Hysteria2 仅接受 Hysteria + TLS；side 仅接受
inbound/outbound。错误使用稳定 code/path/order；合法报告含 non-nil empty findings；绝不纠正配置或降级为
none。直接 caller 仅 C15-F03/F04，再由 C17-F02/F03 消费；本任务不启动这些下游。

产品实际修改仅 `internal/xraymodel/security/**`，Worker 文档仅
`docs/pm/PM06/workers/C15-F02.md`。未扩张 C15-F03/F04/F08、C13/C16/C17、证书/密钥、compiler 或额外安全工程。
C14-F07 lifecycle 与旧 current 已迁入
[`2026-08-30_PM06_PRE_C15_F02.md`](../../archive/2026-08-30_PM06_PRE_C15_F02.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C15-F02 lifecycle 已完成；唯一 Function Issue
  [#893](https://github.com/wcyws/xui/issues/893) CLOSED；唯一普通产品 PR
  [#894](https://github.com/wcyws/xui/pull/894) MERGED。
- PM Session：`01a05171-ad6d-7813-bb43-def12c0a4a7b`，固定 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/24cc/xui`。用户 `capi` 自有 HOME/CODEX_HOME/认证/token、完全访问、
  approval never 与 sudo/root capability 已 fresh 验证。
- baseline：`HEAD=origin/main@96b1af93a25e3e3e819d209f507e5060be360b54`，包含 Supervisor takeover #892、
  closeout #891 与 C14-F07 product merge `b8e94821e2fa39b20a2a1ca5351d48af3909e58d`；PM tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。
- fresh duplicate search：创建前无 C15-F02/ValidateSecurity 普通 Issue、PR 或实现 branch。旧远端
  `codex/pm06-c15-f06-seed` 无 PR、head 已在 main、#305 CLOSED，已按 lifecycle 删除。
- Active Worker：无。唯一正式 Worker Session `01a05176-1452-7ff2-bcf5-defbc92583a9`（`gpt-5.6-luna` / `max`），
  assigned worktree `/home/capi/.codex/worktrees/033d/xui`；用户 `capi` 自有 HOME/CODEX_HOME/认证/token，
  filesystem unrestricted、approval never、sudo/root capability 已验收；现已归档。Ready head
  `f143fe1689cbc9bef1e575d6f346f302a6643dd7`，实现 commit
  `253da828e6cd03c5e52d40598399cbcd61237ec0`，PM accepted head
  `3c6963402fc990bc8853243176ef7d7d25592a8a`，product merge/main
  `35cb37898e87fd2a61d69d57d61b5ac2a944ed84`。
- PM fixed-head 验收：Worker 增量 allowlist 仅 `internal/xraymodel/security/**` 与任务文档；结构 arm、冻结矩阵、
  stable code/path/order、valid non-nil findings、determinism/input unchanged 与 external caller-shaped tests 通过。
  PM 在 exact head 复跑 security focused/race、`go test -count=1 ./internal/xraymodel/...`、vet/build、gofmt 与
  diff-check 全部通过；merged main 同组验证再次通过。
- 回收：远端实现 branch 已由 merge lifecycle 删除；Worker worktree 与本地实现 branch 在 clean、无未推送
  commit 核验后回收。
- 删除/债务：未删除业务代码、fallback、兼容、备用或降级逻辑；无技术债或 blocker。
- 下游：C15-F03/F04 的唯一 validator blocker 已解除；两者完成后才向 C17-F02/F03 提供 TLS/REALITY renderer。
  本 lifecycle 不使 C17-F02/F03/F01、C23-F09 或 N05-F01 ready；未预派下一 Function。
