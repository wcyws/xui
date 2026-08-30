# N05-F05 — ComputeNodeUsage(mode, deltas)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 2026-08-24 three-mode correction

任务：修正 N05-F05 `ComputeNodeUsage(mode, deltas)`，完整支持用户已裁决的逐 Node 计量模式。

- 目标：以最小 pure leaf 支持 `max_in_out = MAX(inbound, outbound)`、
  `sum_in_out = SUM(inbound, outbound)`、`outbound_only = outbound`。
- 输入/输出与调用接口：typed `NodeUsageMode` + `NodeUsageDeltas{Inbound, Outbound}` → usage bytes；
  无 callee，未来直接 caller 仍为 N05-F01。
- 产品边界：中心 UI 字段必填且初始默认 `sum_in_out`；下发 TrafficPolicy 必须显式携带 mode；节点缺失或
  未知值直接失败。未来 policy reader 负责 policy parsing、缺失/未知值校验和面向用户的错误报告；本
  pure leaf 对直接传入的未知 typed mode 仅 fail-fast 以避免静默 fallback，不增加该 user-facing error seam。
  不得在本 pure leaf 或 Agent runtime 增加默认/fallback。
- 主要代码/允许代码路径：`internal/node/traffic/**`。
- 允许文档路径：本文件与 `docs/pm/PM10/README.md`；仅相关历史需要迁移时才修改 PM10 领域
  route/index/archive，并同步 archive 索引。
- 错误/日志：pure function 不做 I/O 或日志。Worker 只负责三种有效模式的计算；未来 policy reader 负责
  policy parsing、缺失/未知 mode 校验和面向用户的错误报告。`ComputeNodeUsage` 不预造该 policy/error seam，
  但对直接传入的未知 typed mode fail-fast，避免静默 fallback。
- Reference：无；`docs/core/PRODUCT.md` 与用户本轮裁决足够。
- 最小证明：focused tests 覆盖 MAX、SUM、outbound-only；运行 package test/vet、gofmt、diff/path check。
- 数据流：未来显式 TrafficPolicy mode + inbound/outbound deltas → 本 pure leaf → node usage bytes；本任务
  不宣称 N05-F01、policy reader、scheduler、quota/enforcement 或 Agent wiring 完成。
- GitHub：tracking #715；Function correction Issue #752；唯一 branch
  `pm10/n05-f05-modes-752`；唯一产品 PR 从该 branch 创建。
- 临时变通/技术债：无。
- 不在本任务处理：N05-F01、N03-F10、raw/boot 原子写回、本地 policy reader、user→client adapter/report、
  PM08 N04-F10 provider、Controller/UI、quota/enforcement、Zcode。
- 文档整理：启动、关键节点和 Ready handoff 时整理本任务 current/证据；按相关性归档并同步索引，不只追加。
- 上下文规则：从系统实际分配 cwd 的 `docs/README.md` 严格走唯一启动链，读取 Worker route、本文件、
  PM10 README、live #715/#752、DELIVERY/GITHUB、active N05-F05/N05-F01 catalog、实际代码，以及
  `docs/archive/2026-08-24_USER_DIALOGUE_NODE_USAGE_MODES.md`；不得递归读取 docs 或读取/管理 Zcode。
- 文档冲突：发现 current/catalog/code 不一致时立即停止受影响实现，按 Worker → PM10 → Supervisor 报告
  精确位置、影响与待裁决项，不自行猜测。

状态：PM 已验收并创建唯一产品 PR [#756](https://github.com/wcyws/xui/pull/756)；正式 Worker Session
`01a032ab-7bce-7033-8251-30b865d4bfda` 已完成实现、返修与 fixed-head review；合并与生命周期回收待完成。

## Prior delivery history

任务：实现依赖闭合的 2-point pure leaf `ComputeNodeUsage(mode, deltas)`。

- 包含的 Function IDs：N05-F05
- 用户目标：按 Node 本地 policy 选择的计量模式，计算本轮 Node usage bytes。
- 输入/输出与调用接口：在 `internal/node/traffic` 中定义两值 `NodeUsageMode`、包含
  `Inbound`/`Outbound int64` 的 `NodeUsageDeltas`，并实现
  `ComputeNodeUsage(mode NodeUsageMode, deltas NodeUsageDeltas) int64`。两值 mode 只表示
  inbound+outbound 与 outbound-only；建议以 `bool` 为底层类型，使该类型不存在第三种无效值。
- 行为：inbound+outbound 返回两项之和；outbound-only 只返回 outbound。mode 来自未来本地 policy；本
  Function 不读取 policy。
- 直接 callee：无。
- 唯一未来 caller：N05-F01；本任务不接入 caller。
- 主要代码路径/允许修改的代码路径：`internal/node/traffic/**`
- 允许修改的文档路径：仅本文件
- 需要保持的错误/日志行为：pure function，无 I/O、无日志、无新增错误语义。
- Reference 文件：无；current contract 与现有 `ComputeDelta` 已足够。
- 完成后如何证明行为：最小表驱动测试覆盖两种 mode 与 zero boundary；运行
  `go test -count=1 ./internal/node/traffic`、`go vet ./internal/node/traffic`、gofmt 与 diff check。
- 修改链路、调用关系与数据流闭环：local-policy mode + inbound/outbound deltas → pure sum/select → bytes；
  只交付未来 N05-F01 可调用 provider，不宣称 traffic 主链完成。
- GitHub PM issue / Worker issue：#715 / #727
- 唯一 branch / PR：`pm10/n05-f05-compute-node-usage` / [#729](https://github.com/wcyws/xui/pull/729)；只允许该分支和一个产品 PR。
- 基线 commit：`f360021b26563ef99414282a1a8d531dd5c8353c`
- 允许的临时变通和后续技术债：无。
- 不在本任务处理：N05-F01、N04-F06、N05-F04、N03-F12、scheduler、持久化、quota、Agent wiring、
  完整 traffic 主链、Zcode。
- 文档整理：关键节点与收口更新本任务 current 和证据；只在内容确实变弱相关/过时时才按
  `docs/archive/README.md` 迁移，并同步对应索引。PM 自行维护 PM10 README 与 tracking #715。
- 上下文规则：遵守 `docs/README.md` 唯一启动链；本任务默认无需要展开的历史对象，不递归读取 docs，
  不读取或管理 Zcode。
- 文档冲突：当前无；如发现会改变类型或业务语义的 current/canonical 冲突，停止猜测，按
  Worker → PM → Supervisor 上报具体路径、冲突事实和影响。

## Current

- 状态：Ready handoff；三模式 correction 已完成、验证并推送，PM 可在同一 branch 创建唯一产品 PR。
- Fresh intake：本 Session 使用当前用户 `root` 自己的 `/root` 与 `/root/.codex`，分配的
  detached worktree 为 `/root/.codex/worktrees/423d/xui`；startup head 为
  `501e67f2016d28ed7207fcf84a128c2608ae3701`，base 为 `origin/main@9438bca4fe1a1e86beed57c65771662d9e302fce`。
- 实现：`NodeUsageMode` 改为 string-backed，显式支持 `max_in_out`、`sum_in_out`、`outbound_only`；
  `NodeUsageModeInboundOutbound` 保留为 SUM 兼容 alias；`NodeUsageDeltas` 与
  `ComputeNodeUsage` 仍保持原 typed pure-leaf 接口，未接入 N05-F01 或其他调用者。
- 兼容性：旧常量名和计量语义保持；底层 bool 表示按 PM 裁决改为显式 policy string，以容纳第三种有效模式。
  三种已知 mode 显式分支计算，未知值不落入 SUM fallback；pure leaf 对直接传入的未知 typed mode
  fail-fast，用户侧配置校验和错误报告仍由未来 policy reader/call seam 负责，不在本 correction。
- 测试：TDD red 已证明旧实现缺少新 mode；`go test -count=1 ./internal/node/traffic`、
  `go vet ./internal/node/traffic`、gofmt、`git diff --check 501e67f2016d28ed7207fcf84a128c2608ae3701...HEAD`
  和允许路径检查均 PASS。
- Review：固定基线 `501e67f2016d28ed7207fcf84a128c2608ae3701` 的 Standards 0 hard findings、Spec 0；
  旧 alias 名称仅为兼容性 judgment call，已用注释明确其 SUM 语义。
- Commit：实现与验证证据 commit 为 `e1ed8c124c96e490fac1f4a0c41e86d4e6e0e3e6`；Ready current 为
  `a69002020fbb7011e379308ff6e747a4482c822c`；PM review 后的 boundary clarification 为
  `3f84630e2f2001143792de023da53a561816172f`。三者均以非强制 fast-forward 推送至唯一远端 branch。
- Git：目标 branch `pm10/n05-f05-modes-752` 已在另一 PM worktree 占用；本 Session 不切换或触碰该
  worktree；本 Session 保持分配的 detached worktree，当前实现完成时 clean。
- 当前改动路径：`internal/node/traffic/node_usage.go`、`internal/node/traffic/node_usage_test.go` 与本任务文件；
  未修改 N05-F01、policy reader、scheduler、quota/enforcement、Controller/UI、Agent wiring 或 Zcode。
- 遗留/交接：本 pure leaf 没有业务技术债；用户侧 required/default policy、显式下发和缺失/未知配置错误仍由
  后续 policy reader/Controller/UI/N05-F01 任务负责，本 Worker 未宣称其完成。未创建 PR、未合并 Issue、未创建第二 branch。
