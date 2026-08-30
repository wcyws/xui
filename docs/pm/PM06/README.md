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

最新完成任务是 `C15-F08 RenderVLESSEncryption(protocolConfig, side)`，Function Issue
[#901](https://github.com/wcyws/xui/issues/901) CLOSED。它是无 callee 的协议层 provider，为未来 C17-F02/F03 一次
补齐 inbound `decryption`/`flow` 与 outbound `encryption`/`flow` edge；不写 stream security，不实现 caller。

pinned Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的
`infra/conf/vless.go` 冻结 wire 字段和 side 归属。最小 typed 输入/输出、invalid side 错误和测试边界见
[`workers/C15-F08.md`](workers/C15-F08.md)。C15-F04 closeout 已迁入
[`2026-08-30_PM06_PRE_C15_F08.md`](../../archive/2026-08-30_PM06_PRE_C15_F08.md)。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：C15-F08 lifecycle 已完成；Function Issue [#901](https://github.com/wcyws/xui/issues/901) CLOSED；
  唯一普通产品 PR [#902](https://github.com/wcyws/xui/pull/902) MERGED；product merge
  `99ee1c9b18a3e8a477968489a4eb946585ab4db7`。
- PM Session：`01a051ae-be7f-79c0-86f7-0372f12434c2`，固定 `gpt-5.6-sol` / reasoning `medium`；assigned
  worktree `/home/capi/.codex/worktrees/17ce/xui`。用户 `capi` 自有 HOME/CODEX_HOME/认证/token、filesystem
  unrestricted、approval never 与 sudo/root capability 已 fresh 验证。
- baseline：`HEAD=origin/main@2df1192aa643810d5a19a8603e4a04386f976c71`，包含 C15-F04 product merge #898
  `aced414419a4f3eeaf9d1d32894e0972456e087d`、PM closeout #899
  `d99bdf7b18dcdc86362948092dcacd3fbebb89f1` 与 Supervisor closeout #900；tracking
  [#298](https://github.com/wcyws/xui/issues/298) OPEN。
- fresh duplicate search：#901 创建前无 C15-F08/RenderVLESSEncryption 普通 Function Issue、PR 或实现 branch。
- Worker：唯一正式 Worker Session `01a051b3-1625-7082-87e9-643fe84b8766`，固定
  `gpt-5.6-luna` / reasoning `max`，系统分配 worktree `/home/capi/.codex/worktrees/2360/xui`；用户 `capi`
  自有 HOME/CODEX_HOME/GitHub 认证，filesystem unrestricted、approval never 与 sudo/root capability 已
  fresh 验证。启动 detached HEAD/本地与远端 branch 均为 `cbb51f6`，PM 启动验收通过；实现完成后已
  归档，远端 branch 已由 merge lifecycle 删除，clean worktree/local branch 已回收。
- 冻结边界：只改 `internal/xraymodel/security/**` 与 Worker task；若需要 PM05 IR/inbound/outbound 变更则
  停止并上报契约缺口。未启动 C15-F03/F05-F07、C16、C13、C17-F01/F02/F03、C23-F09 或 N05-F01。
- Worker implementation `4f9d462edd080097cce78c3d9e2bc58ed2507dd6`；Ready head
  `bd528ccd83f30e6116712c3cc4f3a0c1bf3a59a8`；PM accepted/final PR head
  `523107edb33c046cd91997943a3bb204862ac9cb`。PM 已核对完整 diff/allowlist、typed input/output、精确 JSON
  名、side filtering、invalid-side zero typed output、确定性与输入不变；调用数据闭环为 typed protocol config
  → C15-F08 provider → 未来 C17-F02/F03 consumer，caller 保持未启动。
- PM fixed-head 验证：focused、race、全 `internal/xraymodel` test/vet/build、gofmt 与 diff-check 全部通过；
  merged main 独立复验同样通过。无返修、PM05 变更、技术债或 blocker；未预排下一 Function。
- 旧 remote/local `codex/pm06-c14-f01` 的两个未入 main commit 经 `git cherry` 均确认 patch 已进入 current
  main，且无 PR/blocker/未交接价值，已按 lifecycle 回收；未删除业务、fallback、兼容、备用或降级逻辑。
