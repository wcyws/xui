# C28-F01 — concrete persisted Dashboard readiness reader

任务：实现现有 `SummaryReader.GetDashboardSummary(context.Context) (Summary, error)` 的 concrete persisted read model。

目标：只有全部已配置 Node 都有完整、fresh、可信的 persisted Snapshot 时才返回 `ready|not_ready`；任何配置集或观测事实缺口都返回 typed unavailable。

包含的 Function ID：`C28-F01`。前置 C01-F35/C01-F36 已由 #1150 / merge `f3dd244798f76616800de9eb523376b5ae665ce6` 交付。

输入/输出与调用接口：

- 保持现有 `SummaryReader`、`Summary`、`State` 与 `SourceKindPersistedNodeSnapshots` wire 不变。
- concrete `PersistedSummaryReader` 注入现有 C01-F10 `List(ctx, nodes.NodeFilter{}) ([]nodes.Node,error)`、C01-F36 `GetLatest(ctx,nodeID)` 与 caller-supplied `func() time.Time` clock；clock 只固定生成时间，不创建可配置 freshness policy。
- C01-F10 是发现“配置 Node 但 Snapshot 缺失”的必需只读来源；不得只枚举 `node_snapshots` 行，也不修改 PM02 代码。
- freshness 固定 90 秒；`generated_at` 使用一次 clock UTC 值。
- 无配置 Node；任一 list/read failure、Snapshot missing、NodeID mismatch、unknown state、zero/future/age>90s observation 或 provenance 不可信：返回 `CodeUnavailable`，有 cause 时保留。unavailable 优先于其他 Node 状态。
- 仅完整 fresh 集合：任一 `offline|not_ready` => `StateNotReady`，否则全 `ready` => `StateReady`；`source.observed_at` 取最早参与观测。
- nil context 为 typed invalid；nil/typed-nil dependency/clock 或 clock zero 为 typed unavailable；canceled/provider error 保留 cause。
- event/op 固定 `DASHBOARD_SUMMARY_READ` / `dashboard.PersistedSummaryReader.GetDashboardSummary`。无 retry、fallback、cache、polling、live SSH 或 fake success。

主要代码路径与允许修改：`internal/controller/dashboard/**`；本 task 文档。PM README/tracking 由 PM 管理，Worker 不修改。

禁止路径：`web/**`、`internal/controller/store/**`、`migrations/**`、`internal/controller/nodes/**`、`internal/controller/httpapi/**`、`internal/controller/app/**`、`cmd/xpanel-controller/**`、Task/C06-F09、polling/parser/collector、其他 PM/Node path、catalog/global current。

Reference：只使用 PM 已冻结结论；无需读取外部源码。Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`、1Panel `2fcfe56a30a1c30ff29be2666dc082f5c7c61291` 与 manifest 既有 remnawave/3x-ui 证据；不复制 callback/商业拓扑。

完成证明：vertical RED→GREEN，通过 public `GetDashboardSummary` seam；使用 real migrated SQLite NodeRepo + SnapshotRepo 集成与 fixed clock，覆盖无 Nodes、missing Snapshot、fresh all-ready、offline/not_ready、最早 provenance、stale、future、provider/read cause、invalid dependency/context。禁止 private-helper/call-count 测试和无关矩阵。运行 focused dashboard tests、dashboard vet、gofmt、`git diff --check` 与 exact allowlist。

调用链：`C01-F35/C01-F36 → C28-F01 → C02-F58 → C29-F01`；配置全集只读使用现有 C01-F10。PM00 production migration/composition 是独立后续 gate；Task/C06-F09 不参与。

GitHub：tracking [#805](https://github.com/wcyws/xui/issues/805)，Function [#1152](https://github.com/wcyws/xui/issues/1152)，predecessor contract #625；branch `pm09/c28-f01-persisted-summary-reader`，baseline `f3dd244798f76616800de9eb523376b5ae665ce6`。

明确允许但尚未完成的技术债及退出条件：无。

文档整理：Worker 只维护本 task evidence；PM 负责 README/tracking/Issue/PR/lifecycle 收口。

上下文/隔离：完整遵守 `docs/README.md` 唯一启动链。项目代码、项目文档和 Git 修改只在 App 分配的独立 assigned worktree；可只读使用机器级公共工具/skill。不得进入/修改其他 Role worktree、读取其未提交 diff，或读取/修改个人 Codex 认证、token、memory；不进入 `/work/xui`。保留当前用户自己的 HOME/CODEX_HOME，具 root 权限但不切换用户。

启动核验：fresh 报告 task/session、model/reasoning/runtime、用户/uid/HOME/CODEX_HOME/root capability、filesystem/approval、cwd/worktree、branch/clean/HEAD/baseline/origin/main、GitHub identity、live Issue/PR/branch/code/catalog；不一致先报 PM。

文档冲突：无；真实冲突写明路径/事实/影响报 PM，不自行猜测。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。

## Worker evidence

- 已完成 vertical slices：`f69a0f6` 主 ready 路径；`d9023e6` 无 Node/missing Snapshot；`d9cdd55` offline/not_ready 聚合与最早 provenance；`f4325a4` stale/future；`c4c3291` malformed provenance/provider cause；`c5d78f8` invalid dependency/context 与 Node list cause；`77d78b4` 90 秒边界和 UTC generated_at。
- 所有行为通过 public `GetDashboardSummary` seam；正常路径使用真实 migrated SQLite NodeRepo + SnapshotRepo 与 fixed clock，异常 provider/provenance 只验证 unavailable/cause，不制造 fake ready。
- 最终验证 PASS：`go test ./internal/controller/dashboard ./internal/controller/httpapi/dashboard`、`go vet ./internal/controller/dashboard`、gofmt、`git diff --check`；`setup...HEAD` 精确 allowlist 只有本 task 文档与 `internal/controller/dashboard/**`。
- 首轮双轴 review：Spec 0 finding；Standards 无硬违规，仅指出生产错误构造与测试断言的重复形状，已由 `3a0323f` 合并最小共享 helper。
- 修复后双轴复审：Spec 0 finding；Standards 0 hard finding；仅保留测试边界适配器的一行委托作为非行动性 judgement call。明确技术债与限制：无。
- Ready handoff：Worker exact handoff head `5aa9d2e069b4766172388f682e2462a4f7f909f6`；PR [#1153](https://github.com/wcyws/xui/pull/1153)，base `main`。Worker 未合并、未关闭 Issue、未删除 branch/worktree。
- PM fixed-head acceptance：fresh PR head/base/mergeability 核验通过；独立重跑 focused tests、dashboard vet、gofmt、diff check 与 exact setup allowlist 全部 PASS。Worker Session 已归档；merge、Issue 与 branch/worktree 回收由 PM 收口。
