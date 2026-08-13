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

## 建议起步

1. `C14-F01` — `CreateTransport(kind)`
2. `C14-F03` — `ValidateTransport(kind, config)`
3. `C15-F01` — `CreateSecurity(kind)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C14-F01 已由 PM fixed-head 验收；唯一 PR [#300](https://github.com/wcyws/xui/pull/300) 待完成 closeout 后标 Ready，保持不合并
- 当前任务：`C14-F01` 完成候选；PM tracking [#298](https://github.com/wcyws/xui/issues/298)，Function Issue [#299](https://github.com/wcyws/xui/issues/299)
- PM Session：`019ff9f3-df98-7161-bc66-b2f4ca09ff46`，`gpt-5.6-sol` / `medium`，root、完全访问，独立 worktree `/root/.codex/worktrees/c4f8/xui`
- 基线/分支：`origin/main@8278a5b7d99d62dd092bdc14d25f5d94d509d2c4`；`codex/pm06-c14-f01`
- Active Worker：无；Worker `019ff9f9-35f7-7923-8b94-4ea1abd75227`（`gpt-5.6-luna` / `max`）已在 implementation head `1fb27657557668f1f7e9d02cb64539299b175548` 完成交付并通过 PM 验收，closeout 后由 PM 归档
- 已完成能力：C14-F01 package-owned `Kind`/`Config`/typed settings 与 `CreateTransport`；严格支持 raw/xhttp/ws/grpc/hysteria，默认 XHTTP auto、Hysteria v2/UDP idle 60，空/未知 kind 明确失败
- 阻塞/待协作：无
- C14-F01 冻结边界：只建立 PM06-owned transport kind/config value 与五类默认；不修改 PM05 IR/shared contract，不实现 C14-F02/F03、render、capabilities 或 compiler
- Reference：Xray-core `v26.7.28` / `5ca6f4b7d4dc20a881d4330e498892697627ec0c`；仅查看 `infra/conf/transport_internet.go`、`infra/conf/transport_method.go`
- PM 验收：PR #300 implementation head `1fb27657557668f1f7e9d02cb64539299b175548`；Standards 0 / Spec 0；fresh `go test -count=1 ./internal/xraymodel/transport` PASS（`ok ... 0.002s`），`gofmt -l` 与 `git diff --check` 无输出；修改链与数据流闭环，无额外代码
- 下游：C14-F02/F03、C14-F04..F08 render、C14-F09 capabilities、C17 compiler 均仍未实现；当前没有 active C14-F01 caller edge，不修改 PM05 IR
