# N08-F06：同次失败恢复选择与真实内部结果

Issue [#1679](https://github.com/wcyws/xui/issues/1679)，PM08 tracking [#41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。正式 PM `PM08-1679`（thread `01a0e994-27b9-76b2-97db-4dbcd1d67ecf`），直属 `SUPERVISOR`（thread `01a0e98c-3b16-7ec3-888d-aedbb55a2790`）；唯一 Worker `WORKER-PM08-1679` 直属本 PM。唯一产品分支 `codex/pm08-n08-f06-failure-outcome-1679`，PM assigned cwd `/home/capi/.codex/worktrees/node-traffic/xui`。Worker 由 PM 在 `/work/xui/.worktrees/pm08-n08-f06-failure-outcome-worker-1679` 分配干净 detached 冻结树；实际 HEAD、thread/turn 和权限在启动后记录。

## 最薄结果与已决边界

本片只交 **N08-F06 一个内部生产入口**：在同一独占应用窗口调用已交 `InstallMatchedBundleWithRunningRecord`；只有候选检查已经成功、后续 Stop/置入/启动/F05/策略/来源/记录可能改变实际运行时，才调用已交 `RestoreConfirmedConfig` 一次，返回原失败、恢复部分事实和有证据的运行结果。此前 #1665 的成功链和 #1672 的恢复 primitive 均无这个外层 caller；若只新增判断 helper 或恢复结果组装，仍没有真实生产调用闭环。这两个调用及其结果选择因此是同一不可再拆片。

完整 `ApplyBundle(path)`、`NodeApplyResult`、`N08-F07 RecordDeployment` 失败持久 writer、`N02-F09`/Agent/IPC、日常 Core/maps 配对、周期/F12仍由后继完成。本片不把内部结果冒称完整 Apply/业务 ready。`unchanged` 要证明旧配置仍在运行；`unavailable` 要证明服务确实不可用。当前已有持久行、原始源可读或正 PID 单独不能证明二者，缺少该观察时本片诚实返回 `unknown`，不从失败阶段名称推断。此片得到的 `restored` 只来自恢复入口真实重新安装并完成 F05；完整 Apply 最终仍须区分 `unchanged/restored/unavailable` 并持久记录真实失败。本片不加第二真相源、观察机制或为了分类而重启。

本片不新增 N08-F07 writer：`RunningConfigRepo` 在前段 `record` 失败时保持旧行，恢复入口须在这个旧行仍选择旧 revision 时调用；返回真实失败和恢复结果已经闭合本次内部调用。后继负责真实失败记录与最终公开结果；不能先写新成功或以旧行代表恢复。前段复用的既有成功链会在策略阶段提交本次匹配策略；若其后 `record` 失败，恢复读取并保留这份最新已提交策略。本片不额外写入或回退策略，Counter 的 cycle/累计/raw baseline 不被清零或回退；恢复对旧来源使用调用时同库**最新完整七字段策略**、准确 `CycleUsage` 和显式 `Now`，绝不回放旧 Bundle policy 或从过滤文件猜认证/资格。最新策略与旧源不匹配时沿既有 Prepare/F05 严格错误返回，不猜身份、默认资格或二次恢复。

## 冻结 API 与调用链

只新增 `internal/node/deploy/install_matched_bundle_failure_outcome.go`：

```go
type MatchedBundleFailureOutcomeInput struct {
    RunningRecord MatchedBundleRunningRecordInput
    CurrentPolicy quota.FullTrafficPolicyReader
}

type MatchedBundleFailureOutcomeResult struct {
    RunningRecord     MatchedBundleRunningRecordResult
    Recovery          *ConfirmedConfigRecoveryResult
    RuntimeState      bundle.RuntimeState
    RunningRevisionID string
}

func InstallMatchedBundleWithFailureOutcome(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
```

`RunningRecord` 沿既有同次嵌套输入持 `ReceivedPath/Target/Counter/Runtime/Core/Now`、`EnforcementRuntime/Reports/APIAddress`、`PolicyStore/StateDBPath` 和 `Running`。caller 从同一已迁移 Node DB 构造 `Target` 的真实 Meta、`Counter`、`Reports`、`PolicyStore`、`Running`、`CurrentPolicy`；`StateDBPath` 为该 DB 路径，`Core` 为实际 binary/唯一有效文件，API 地址与 `Now` 显式给定。caller 持独占窗口和同一不可变 Bundle；本入口不开 DB、不取第二份候选、不加锁/事务/cache/retry。`CurrentPolicy` 是当前持久 singleton reader，不能用本次候选 Bundle policy 代替。已有 provider 的输入、repo 和 Core 校验保持，不逐字段重复。

1. 只调用一次 `InstallMatchedBundleWithRunningRecord(ctx, input.RunningRecord)`，将完整返回放在 `result.RunningRecord`。无错时直接用其真实 `Recorded` 标识返回 `RuntimeStateApplied`/本次 `RunningRevisionID`，`Recovery=nil`；不复查成功链、Core 或 repo。
2. 原调用有错时保其原 `FailurePhase`、嵌套 `Matched.FailurePhase`、已发生的 Install/F05/策略/来源事实与 `%w` cause。仅当同次 `Matched.Install.Check.TestResult.Started` 且 `ExitCode==0` 时，候选检查后已经走向 Stop，才有必要恢复。检查前、检查失败或输入拒绝不调用恢复，返回原错误、`RuntimeStateUnknown`、空运行 ID；不能凭旧行/正 PID把它标成 `unchanged`。
3. 需要恢复时，**在旧 running 行尚未被本次成功写入覆盖时**构造 `ConfirmedConfigRecoveryInput`：`StateDBPath/Running/Core/Counter/Now/Runtime/EnforcementRuntime/Reports/APIAddress` 原样取自同一 `RunningRecord` 输入；`NodeID` 取已经过目标校验的同次 `Matched.Manifest.NodeID`；`PolicyReader` 只取 `CurrentPolicy`。调用 `RestoreConfirmedConfig` 一次并保存完整 `Recovery` 结果。它经 `ReadCurrentBundle→Running.Get` 选择旧原始认证 JSON，经当前 policy/准确 counter/F01→既有 Install→F05，不由本片重新实现。
4. 恢复无错时返回 `RuntimeStateRestored` 和 `Recovery.RevisionID`，**仍返回原应用错误**；这次失败不能变成新 Bundle 成功。恢复有错时返回 `RuntimeStateUnknown`/空运行 ID，用 `errors.Join` 保原应用与恢复两条可 `errors.Is/As` 的 cause；`Recovery.FailurePhase`、安装及 F05 部分事实可读。没有真实服务缺失观察时不猜 `unavailable`，也不吞任何持久错误。错误文本不输出完整 Core JSON、认证或策略 payload。

本片新增的实际方法边是 `InstallMatchedBundleWithFailureOutcome→InstallMatchedBundleWithRunningRecord`（N08-F06 内部）及 `→RestoreConfirmedConfig`（N08-F06→N07-F04，catalog 已有规划边，本片才直接消费）；恢复内部为 `RestoreConfirmedConfig→ReadCurrentBundle→Running.Get`、`→F01/Install/F05`。N07-F04→N08-F06 只指读取 helper，双方不互递归完整 Apply。N08-F06→N08-F07→N03-F08 仍只是现有成功记录职责的映射，实际 Go 是成功内部入口直接 `Running.Upsert`；失败 writer 与 N02-F09 生产 caller 仍未交。

## 允许路径与足够证明

- Worker 只新增上述生产文件及 `internal/node/deploy/install_matched_bundle_failure_outcome_integration_test.go`，并只在**本任务文件**补实施/Reference/取版/验证证据。PM 独占 `docs/pm/PM08/README.md`、#1679/#41、唯一 PR、固定产品验收、合并、下游交接及 Worker 收口。既有 deploy provider 默认只读；`state/slots`、`xray`、`quota`、shared Bundle、migrations、Agent/IPC、`go.mod`/`go.sum`、global/catalog 与其他 owner 均只读。确需改既有 provider 或跨路径，先向 PM 说明必要性与精确路径；删除业务逻辑沿 PM→Supervisor 请用户确认。
- 一个定向真实闭环：生产 `CreateRevision` 持久旧/新不同 revision 与可观察不同的 Xray Core JSON，经生产 `BuildMatchedPolicyBundle` 得两个原始 wire；迁移的同一 Node DB、完整七字段当前策略、准确 `CounterRepo.CycleUsage` 与 F01、固定官方 Xray `26.7.28/5ca6f4b`、实际 F05 和受控 Start。先经**新入口**成功记录旧 revision/原始来源和真实 Core；再用不同新 revision 在新入口经真实 Install/F05/策略/来源成功后，令实际 SQLite `running_config` 写入失败。核原 `record`/SQLite cause、此前各阶段真实事实、旧行仍选旧源，外层随即用当前策略/旧原始认证源真实重启并完成 F05，返回失败且 `restored`/旧运行 ID；实际运行配置、F05 报告与持久旧行分证。旧 Bundle policy 与恢复时当前限制要有可观察差异，被现策略拒绝者不能恢复放行；原 wire 保留 `auth/email/level`；当前 policy 应为前段已提交的新候选策略且恢复后未回退，counter 的 cycle/累计/raw 均保持。可加同一场景里的官方检查拒绝（exit 23）证明未触及 Stop 时不调用恢复、不虚称 unchanged；无需逐阶段矩阵。
- 受控 Start harness 仅隔离宿主，不证明生产 systemd/Agent；未设置 `XRAY_BINARY` 的 SKIP **不计** Core 通过。Worker 提交 clean 产品/任务证据 commit、允许路径、定向命令与 PASS/FAIL/SKIP、实际 Reference 和遗留，经原消息箱 `report --kind delivered` 并自然 final。PM 在固定产品 head 独立核代码/数据流和上述最小真实证明，证据足够即收口。

## Reference、取版与通信

- PM 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-108`：`-test` 在 `server.Start` 前退出；采用检查与真实启动/F05/持久结果分证。
- PM 实读 `1Panel-dev/1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-260`：读取单文件、覆盖、运行状态分开；拒绝其检查/reload 失败忽略旧文件写错与未确认旧进程的恢复宣称。
- PM 实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-238,1355-1412`、`internal/xray/process.go:577-660`：完整成员/认证来源与唯一有效文件及启动分开；不复制面板 DB、全局锁、忽略错误或热失败 restart fallback。Worker 在适用源码上自行核采用/拒绝依据。
- 冻结前已按 Supervisor 指令 fetch/read Draft [#1683](https://github.com/wcyws/xui/pull/1683) 纯全局源 `b4a2b182379b66f6199d30b5aa675188e60dc29e` 并在本分支原样集成 `7447910b20c75aaff5627c56783e98c66860664b`；`STATUS`/接续 blob 分别为 `e8eca9a7a47bc7547a287ff6be11a1d852f8139c` / `bc47925dbabf6c0f09f74ffb58f9018a3e86aa8e`。冻结 Worker 树须包含此版；后续相关文档发布，Worker 在继续依赖前 fetch/read/集成并回执源 commit/blob 与自身集成 commit，PM现场核证。

Worker 从 assigned cwd 的 [docs/README 唯一链](../../../README.md#唯一启动链)读完整 USER_REQUIREMENTS/DELIVERY，再以本文件为 route；按本片读 PRODUCT 中心应用/两层限制、ARCHITECTURE 总体/Node owner/单配置/依赖方向、catalog N08-F06/F07、N07-F04、N03-F07/F08、N06-F05及本片直接边，并实读上述三前片任务和真实 provider。提交/取版读 [GITHUB](../../../core/GITHUB.md)，通信/回执/收口读 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；`WORKER-PM08-1679` → `PM08-1679` → `SUPERVISOR`，只向直接上级 report，不启动父任务 turn。Worker 不读/管理/等待 Zcode。范围或产品冲突暂停冲突部分沿原链纠正，其余独立工作继续。

## Worker 实施与 PM 固定验收

待实际提交与验收后补入，不把冻结或启动当交付。
