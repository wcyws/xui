# N08-F06：恢复失败后的真实服务不可用观察

Issue [#1693](https://github.com/wcyws/xui/issues/1693)，PM08 [tracking #41](https://github.com/wcyws/xui/issues/41)。正式 PM `PM08-1693`，直接上级消息箱 `SUPERVISOR`；唯一产品分支 `codex/pm08-n08-f06-runtime-observation-1693`，assigned PM cwd `/home/capi/.codex/worktrees/node-traffic/xui`，原产品基线 `33fe500a8a89fb45ed13886592bdd53daf5ca3e8`。未合并纯全局文档 [#1697](https://github.com/wcyws/xui/pull/1697) 源 `feeca6b06e8e740234978036ad139346efce97c3` 的 STATUS/接续已实际阅读并原样集成为本分支 `38c308fe43263761bcb35ff788c25941d820f4f9`，两个 blob 分别为 `da75e6f633ced8d17bb00fd0729656c6bd9674dc`、`0b632e8b9169acd3b75310dd5301f2bc5033595a`。Worker 的冻结提交、实际 thread/turn/cwd 与产品证据按启动和交付结果记录，不预写成功。

## 本片可交付行为

只扩展现有 `InstallMatchedBundleWithFailureOutcome` 的一个失败分支，属 N08-F06 一名 Worker 的最薄任务。原入口已经在同次候选检查成功后的应用错误上尝试 `RestoreConfirmedConfig` 一次；本片在**该恢复返回错误后**读取固定受管 `xray.service` 的真实 N04-F05 `GetRuntimeStatus` 一次。观察到 `MainPID=0` 才把现有结果 `RuntimeState` 设为 `unavailable`；这是本次观察时受管服务无主进程，不携带运行 revision。正 PID 只说明某进程存在，仍为 `unknown`，不能凭旧 `RunningConfigState`、`ReadCurrentBundle` 或该 PID 填旧 revision、推断 `unchanged`。读取失败也保 `unknown`，在原应用错误和恢复错误之外以 `phase=observe` 包裹并保留读取 cause。无重试、第二次恢复或新真相源。

保持现有 API `InstallMatchedBundleWithFailureOutcome(ctx, MatchedBundleFailureOutcomeInput{RunningRecord,CurrentPolicy}) (MatchedBundleFailureOutcomeResult,error)`，不加输入、结果字段或独立 helper。`RunningRecord` 的真实阶段和已发生事实、`Recovery` 的部分安装/F05/阶段、原应用与恢复错误均保留；`RunningRevisionID` 仍空，`FailureRecorded` 仍 nil。成功、候选检查前/检查失败、真实恢复成功并记录 `restored/failed` 三条既有分支原样保留。没有检查成功的应用错误不调用恢复或本次观察，检查前不改变有效配置或策略。

本片不做 N08-F07 `unavailable` 持久记录：现有单例对 `unavailable` 不允许运行 ID，立即覆盖会丢失后续恢复选旧原始源所需的已确认标识；内部即时观察可先通过结果返回。完整 `unchanged` 运行身份判断、其他失败持久结果、公开 `NodeApplyResult`/完整 `ApplyBundle(path)`、Agent/IPC、日常 Core/maps 配对、周期/F12 由后继按实际证据处理。本片不宣称完整业务 ready，也无新增临时债授权。

## 输入、直接链与允许路径

- 现有同次输入保持：收到的不可变 Bundle、生产目标 Meta、实际 Core binary/唯一有效文件、当前完整七字段策略、同库准确 `CounterRepo.CycleUsage`/显式 `Now`、F05 runtime/reports/API、同一已迁移 Node DB。caller 继续持独占应用窗口。正常前链若已提交新匹配策略，恢复仍用其当前持久值和准确计数调 F01→旧原始源 Install→F05；本片不写/回退策略、counter、累计/raw baseline 或限制报告。
- 真实链：`InstallMatchedBundleWithFailureOutcome` → 既有 `InstallMatchedBundleWithRunningRecord` → 既有一次 `RestoreConfirmedConfig` → 在恢复错误分支调用 `xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)`。这个 provider 读取 systemctl `xray.service` 和必要的 `/proc` 进程事实，不提供 revision 身份。`RunningConfigRepo.Get/Upsert`、旧源和限制执行行为保持原合同。
- Worker 只可改 `internal/node/deploy/install_matched_bundle_failure_outcome.go`、其 `install_matched_bundle_failure_outcome_integration_test.go` 与本任务文件。PM 独自维护 `docs/pm/PM08/README.md`、#1693/#41、唯一 PR/合并及下游。`xray/quota/state/slots` provider、共享合同、migration、go.mod、global/catalog 均只读；确需扩路先报 PM 具体路径、原因和 owner。不得删除既有业务代码或恢复支线。

## 足够的最小证明

在现有生产内部入口上用持久旧/新 revision 与真实 Bundle、迁移 Node DB、完整策略及准确周期计数、官方固定 Xray `26.7.28/5ca6f4b`、现有受控 Start harness：令候选检查成功后真实启动失败，旧源恢复也真实启动失败，随后受管 `GetRuntimeStatus` 观测零 PID。核 `unavailable`/空运行 ID/无失败写入，原应用和恢复两 cause、原阶段及恢复部分事实不丢；旧持久行、原 wire、当前完整策略、CycleUsage/累计/raw 和既有 F05 限制报告按其实际阶段保持。用同一入口的受控 Stop 未停场景证明正 PID 仍 `unknown`，不借旧行宣称旧 revision；检查前拒绝继续零 Stop/零策略改变。只需定向 Go 测试、gofmt 与 diff-check，不重跑前片全部矩阵。受控 Start 仅隔离宿主，不证明生产 systemd/Agent。

## Reference 与 Role 路线

- `Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-108`：`-test` 在 `server.Start` 前退出，采用检查与运行分证。
- `1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-260`：配置读取/覆盖/reload/运行查询分开；采用单文件和运行事实分开，不采用忽略恢复写错。
- `3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-270,1355-1412`、`internal/xray/process.go:245-270,577-660`：单有效文件与进程状态分开；不采用面板 DB、全局锁、热失败 restart fallback 或仅凭进程存在推断旧 revision。未复制参考代码。

Worker 从 assigned cwd 的 [docs/README 唯一链](../../../README.md#唯一启动链)读完整 USER_REQUIREMENTS/DELIVERY，以本文件为任务 route；按本片读 PRODUCT 中心保存与节点应用、两层限制/计数，ARCHITECTURE 总体/单配置/Node owner/依赖方向，catalog 完整 N08-F06/F07、直接 N07-F04/N04-F05/N03-F07/F08/N06-F05 与 [单状态证据](running-state-1182.md)，再读真实 provider/caller 和上述 Reference 源码。提交/文档取版按 [GITHUB](../../../core/GITHUB.md)，原会话通信按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；Worker 只向直属 `PM08-1693` report/ack，不启动父任务 turn，不读/管理/等待 Zcode。冲突先报 PM；PM→Supervisor 仅报真实产品/ownership/业务删除授权冲突。交付 clean 提交、实际文件/Reference、定向 PASS/FAIL/SKIP 与未完成边界；`report --kind delivered` 后自然 final，由 PM 固定 head 独立验收。

## 实施与验收记录

Worker `WORKER-PM08-1693` 原生 thread `01a0e9d7-31ae-73d3-876d-968049c529d3`，实际 `gpt-6-sol/high`、完全访问/never，在干净 detached `fbbcc22c` 开始；Issue #1693、PR #1698 均 OPEN。代码提交 `56668056` 仅改两个允许的 FailureOutcome Go 文件：在既有一次恢复错误分支调用真实 `xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)` 一次；零 PID 返回即时 `unavailable`，正 PID 维持 `unknown`；读取错以 `phase=observe` 与原应用/恢复错误三因并列。其余成功、候选拒绝、恢复成功/记录路径未改，无新增 API/持久写入。PM 的 README 与 global 文档更新按指令从唯一产品分支取版到 detached `c625ea1e`；四文件 blob 分别为 STATUS `905f6f5e`、接续 `9ca4e5f2`、本轮原文 `28217e1b`、PM README `cedb9ea4`，Worker 未改写这些文件。

Reference 已实读固定源码：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-108` 确认配置检查早于 `server.Start`；1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-260` 将文件更新、检查/reload、状态查询分开；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-270,1355-1412`、`internal/xray/process.go:245-270,577-660` 分开配置与进程状态。采用检查/运行分证及单有效文件后的实际进程观察；未采用忽略恢复错误、面板 DB/全局锁、热失败 restart fallback 或凭 PID 推旧 revision，未复制源码。

定向验证：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test -count=1 -run '^TestInstallMatchedBundleWithFailureOutcomeProductionRecovery$' -v ./internal/node/deploy` 为 **1 PASS、0 FAIL、0 SKIP**；官方 Xray `26.7.28/5ca6f4b`。现有生产入口建立持久旧/新 revision、不同 Bundle/原始 JSON、迁移 Controller/Node DB、完整当前策略、准确 `CycleUsage=8` 与真实 F01/F05；保留已交 `applied`、`restored/failed`、写错部分事实及官方候选拒绝路径。新增受控 API 端口占用令应用/恢复两次真实 Start 失败，固定服务零 PID 被观察一次而返回 `unavailable`/空 ID/无失败写入，保两 cause、阶段与恢复部分事实；旧持久行仍可选旧原始源，当前完整策略、周期/累计/raw 计数与七条 F05 报告保持。受控 Stop 未停时正 PID 仍 `unknown` 且不替换有效文件；第三次受控 `systemctl show` 读取错误保 `unknown` 和含 `phase=observe` 的三 cause。候选拒绝前零 Stop、策略不变。`gofmt`、`git diff --check` 通过。受控 Start 仅隔离宿主，不证明生产 systemd/Agent；完整 Apply/IPC、其他失败记录、周期 F12 仍由 PM 接续。
