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

当前唯一任务是 `C14-F08 RenderHysteriaSettings(config, side)`。输入为 package-owned `transport.Config`、
`HysteriaSettings{Version, UDPIdleTimeout}` 与严格 `SideInbound|SideOutbound`；先调用
`ValidateTransport(KindHysteria, config)`，再校验 side。输出最小 typed
`HysteriaSettingsJSON{Version, UDPIdleTimeout}`，精确 JSON keys 为 `version`、`udpIdleTimeout`；version
必须为 2，timeout 0 规范化为 Xray 运行默认 60，合法 2..600 保持。当前 typed surface 没有 side-specific
字段，因此两侧输出相同。

validator 或 side 失败返回 zero output + typed `DomainError`，context 至少含 side/path/validation_code；无
partial、fallback、retry，不修改输入。精确调用边为 C14-F08 → C14-F03，C17-F02/F03 → C14-F08。产品仅
修改 `internal/xraymodel/transport/**`；Worker 文档仅修改 `docs/pm/PM06/workers/**`。不新增或猜测 auth、
masquerade、congestion/up/down/udpHop，不扩 C14-F01/F03 surface，不做其他 renderer、C15/C16、
C17-F01/F02/F03、C13、maps/raw patch、Bundle/deployment/policy。

C14-F01 typed Config/Hysteria arm、C14-F03 validator 与 C14-F05 shared Side/error style 已在 main，足以实现
该最小 renderer。官方 Reference 仅在需复核精确字段时使用 Xray-core `v26.7.28` / `5ca6f4b7...`。C14-F05
完整收口已迁入
[`2026-08-30_PM06_PRE_C14_F08.md`](../../archive/2026-08-30_PM06_PRE_C14_F08.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C14-F08 Ready，唯一 Function Issue [#873](https://github.com/wcyws/xui/issues/873) OPEN；唯一普通
  产品 PR [#874](https://github.com/wcyws/xui/pull/874) OPEN，等待 PM 合并。
- PM Session：`01a050cf-a4a0-7143-87bb-7e0cf9edcdd5`，模型 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/7fd8/xui`，用户 `capi` 自有 HOME/CODEX_HOME/认证/token，完全访问、
  approval never、sudo/root capability 已 fresh 验证。
- baseline：`origin/main@5f32ab985747e68ec0dbaf8990183bd7bde38ca4`（docs-only #872 merge）；PM tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。fresh duplicate search确认无普通 C14-F08 Function
  Issue、产品 PR、本地或远端 branch；`RenderHysteriaSettings` 无普通 Issue/PR 命中。
- Active Worker：唯一正式 Worker Session `01a050d2-2365-7412-8f5c-64b5a8d2580a`
  (`gpt-5.6-luna` / `max`) active；assigned worktree `/home/capi/.codex/worktrees/dbec/xui`，用户 `capi` 自有
  HOME/CODEX_HOME/认证/token、完全访问、approval never 与 sudo/root capability 已 fresh 验证。唯一产品
  branch `pm06/c14-f08-render-hysteria`；启动验收时 HEAD `b727d740e9095428d1630febc48bb466e5bae982`、parent
  与 origin/main baseline 均为 `5f32ab985747e68ec0dbaf8990183bd7bde38ca4`，worktree clean。Worker 已在其
  assigned worktree checkout 并 tracking 唯一产品 branch，复核 HEAD/upstream
  `619f9961f88e24f1ce5138f5b271dbf7b1cdc595` 且 clean；PM 已授权实现，不创建第二 Worker。
- 合同与依赖：C14-F01 typed Config/Hysteria arm、C14-F03 validator、C14-F05 shared Side/error style 已在 main；
  C14-F08 必须 validator-first，timeout 0→60，输出 typed `HysteriaSettingsJSON`，严格 side 与 zero typed error。
- 允许路径：产品仅 `internal/xraymodel/transport/**`；Worker 文档仅 `docs/pm/PM06/workers/**`；PM current、
  archive/index 与 #298 由 PM 维护。
- 最小验证：inbound/outbound caller-shaped；version=2；timeout 0→60、2/600 保持；validator-first；invalid
  kind/arm/version/timeout/side 返回 zero typed error/context；deterministic/input unchanged；精确 JSON keys；
  focused test/race/vet 与 `go test ./internal/xraymodel/...`。
- Worker Ready：implementation commit `7a1bd8a64669f4c62a8ec3ea5c9f41f70fc83cb8`；Ready head
  `7dbae30eaae3af134ee078aef82fd245f9f58dcd`。新增 typed `HysteriaSettingsJSON`、
  `RenderHysteriaSettings` 与最小 internal/external tests。
- PM fixed-head 验收：allowlist PASS；C14-F08 → C14-F03 且 validator-first；version=2；timeout 0→60、2/600
  保持；inbound/outbound 输出相同；invalid kind/arm/version/timeout/side 返回 zero typed `DomainError`，context
  含 side/path/validation_code；JSON keys 精确；deterministic/input unchanged。focused test/race/vet、
  `go test ./internal/xraymodel/...`、gofmt 与 diff-check 全部 PASS。
- 删除/债务：未删除业务代码、fallback、兼容、备用或降级逻辑；无新增技术债。当前无 blocker。
- 下一步：合并 #874，关闭 #873，停止并归档 Worker，回收 clean branch/worktree，更新 durable closeout；完成后
  只解除 C17-F02/F03 的 Hysteria transport renderer 依赖，不启动下一 Function。
