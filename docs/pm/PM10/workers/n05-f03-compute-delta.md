# N05-F03 — ComputeDelta

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：N05-F03 `ComputeDelta(lastRaw, currentRaw, bootChanged)`

目标：以最短路径实现无副作用的 `int64` Xray raw counter 增量计算叶子。

包含的 Function IDs：N05-F03。

输入/输出与调用接口：`ComputeDelta(lastRaw, currentRaw int64, bootChanged bool) int64`；输入与输出对齐 Xray `Stat.Value`。未来直接调用方为 N05-F01；本函数无被调用方、持久化或日志副作用。

冻结行为：

- `bootChanged=false && currentRaw>=lastRaw`：返回 `currentRaw-lastRaw`。
- `bootChanged=true`：返回 `currentRaw`，把新 Xray counter 生命周期已产生的流量加入 XUI 既有历史累计。
- `bootChanged=false && currentRaw<lastRaw`：视为 Xray raw counter 意外清零，返回 `currentRaw`；XUI 已持久化历史累计不变，未来 N05-F04 继续累加该新增量。
- 不得产生负 delta，不得把清零前历史流量重复加入 delta。
- 用户主动 reset 是独立流程：只清 XUI cycle usage，不清历史 total，不重置 Xray raw counter，也不修改 raw baseline；本任务不实现 reset。

## 当前实现与交接证据

- 状态：PM 已验收并通过唯一产品 PR #723 交付；本任务只交付 pure delta provider，不代表完整 traffic 主链；PR 动态状态 fresh 查询。
- 稳定实现锚点：`58f4d6ab2a178a22259f7dceaf52b49d0ebce3c5`；唯一产品 PR [#723](https://github.com/wcyws/xui/pull/723)。动态 branch head 以 fresh 查询为准。
- 正式 Worker Session：`01a031d6-5430-7dd1-a589-482763e135d3`，模型/reasoning 为 `gpt-5.6-luna / max`；root 环境，cwd/worktree 为 `/root/.codex/worktrees/f4a3/xui`，唯一 branch 为 `pm10/n05-f03-compute-delta`，baseline 为 `main@38ba9eb74217fc342bce40adcc0007477d367ba2`；Ready handoff 后已归档，branch/worktree 由 PM 在合并后回收。
- 实际修改路径：`internal/node/traffic/delta.go`、`internal/node/traffic/delta_test.go`。
- 验证：fixed-head `f107b272af6ecdec74f40797ae20085ce011f93a` 的 Standards/Spec 均 0 findings；PM fresh 重跑 `go test -count=1 ./internal/node/traffic`、`go vet ./internal/node/traffic`、`gofmt` 与 `git diff --check` 通过；`go test ./...` 仅复现无关的 `internal/node/ipc/common` root permission-probe 基线失败，N05-F03 包通过。

主要代码路径：`internal/node/traffic`。

允许修改的代码路径：`internal/node/traffic`。

允许修改的文档路径：本文件与 `docs/pm/PM10/README.md`。

需要保持的错误/日志行为：纯函数不返回 error、不记录日志；不增加无需求抽象、配置、错误层、fallback 或低概率兜底。

Reference 文件：本 slice 已由前序调查确认 Xray `Stat.Value` 为 `int64`；无需重复展开 Reference。

完成后如何证明行为：focused 表驱动单元测试覆盖正常增长、读数不变、boot 改变、同 boot 意外清零与非负 delta；运行 package test、package vet、gofmt/diff check。

修改链路、调用关系与数据流闭环：当前只交付 pure provider；未来 N05-F01 提供 raw/baseline/bootChanged，N05-F03 计算新增量，未来 N05-F04 累加。不得宣称完整 traffic 主链。

GitHub PM issue / Worker issue：PM tracking #715；Function Issue #722；唯一 branch `pm10/n05-f03-compute-delta`；唯一产品 PR 由本分支创建。

允许的临时变通和后续技术债：无。

不在本任务处理：N05-F01/F04/F05、QueryStats、scheduler、quota、counter persistence、manual ResetScope、Agent wiring。

文档整理：启动、关键节点和收口时整理本任务文件及 PM10 README 中的 current/证据，保留有效事实并修正过时“当前”；仅当与本任务直接相关且符合 archive 相关性规则时才迁移历史并同步 `docs/archive/README.md`，但该索引不在 Worker 允许修改路径，需向 PM 精确交接。

上下文规则：严格遵守 `docs/README.md` 唯一启动链；本任务必须精确展开 `docs/archive/2026-08-24_USER_DIALOGUE_TRAFFIC_COUNTER_RESET_DELTA.md`，不得递归通读 docs，不得读取或管理 Zcode。

文档冲突：source 中旧 PM/interface owner 标注可作为历史细节，但 current active catalog 与 PM10 route/fresh 用户裁决确定本实现属于 PM10；如发现新的合同、ownership 或代码冲突，立即停止受影响实现并按 Worker → PM10 → Supervisor 上报，不自行猜测或越权修改。
