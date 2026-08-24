# N05-F05 — ComputeNodeUsage(mode, deltas)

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

- 状态：PM fixed-head 验收通过；实现、验证和唯一产品 PR 均已完成，交由 PM 合并收口。
- Fresh intake：当前用户为 `root`，使用 `/root` 与 `/root/.codex`；目标 branch
  `pm10/n05-f05-compute-node-usage` 已在当前 worktree checkout，baseline 为其祖先。
- 实现：新增 `NodeUsageMode`（底层 `bool`）的两枚模式常量、`NodeUsageDeltas` 和纯函数
  `ComputeNodeUsage`；未接入 N05-F01 或其他调用者。
- 验证：`go test -count=1 ./internal/node/traffic` 通过；`go vet ./internal/node/traffic` 通过；
  新增代码已执行 `gofmt`；`git diff --check f360021b26563ef99414282a1a8d531dd5c8353c...HEAD`、
  baseline diff allowlist 和 clean worktree 复核通过。
- Commit：实现 commit 为 `e8f502f178add1b0bcfb3241dd8a197e91cb6bd5`；验证证据 commit 为
  `e0e39fc4473f780a941899fceebf6dbb62221026`。
- PR：[#729](https://github.com/wcyws/xui/pull/729)，branch 为
  `pm10/n05-f05-compute-node-usage`，关联 #727 并标记 tracking #715；未创建其他 PR。
- 当前改动路径：仅 `internal/node/traffic/node_usage.go`、
  `internal/node/traffic/node_usage_test.go` 与本任务文件。
- PM 验收：fixed code head `b78ad66248bc964fab310a0c9387f2074390c2dc` 的 Standards/Spec 均为
  0 findings；PM 独立重跑 focused test、package vet、gofmt、diff/path check 均通过。
- Worker 生命周期：Session `01a031f5-ff0d-7b72-85a1-78185975a579` 已完成 Ready handoff，并在 clean
  前提下 detached 到 fixed head 释放唯一 branch；由 PM 完成归档与 worktree/branch 回收。
