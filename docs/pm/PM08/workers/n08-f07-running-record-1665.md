# N08-F07：同次成功链的真实运行记录

## 冻结目标与身份

- Function [#1665](https://github.com/wcyws/xui/issues/1665)，[PM08 tracking #41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。PM `PM08-1665`，直属 `SUPERVISOR`（thread `01a0e954-6dc5-74e2-ab1f-b3338b278a89`）；唯一 Worker `WORKER-PM08-1665`，直属 PM thread `01a0e95a-3b64-7a11-b4b6-00d9c0e55bae`。唯一产品分支 `codex/pm08-n08-f07-running-record-1665`，原产品基线 `86ed9153798e0b5ef0b71a0f3e54e05b412dd9cd`。#1668 的纯全局文档提交 `5e6853f97ba68f7b87735d353040b0a5b1010c81` 已在本分支实读集成为 `b05ac37f9bb1b9face4cb091f31886bb4c83694d`，两 blob 与源相同；正式 Worker 从本任务发布的冻结提交建立干净 detached 项目工作树。
- 从 assigned cwd 的 `docs/README.md` 唯一链完整读 `USER_REQUIREMENTS`、`DELIVERY`，本文件为 Worker route。按任务读 `PRODUCT` 的中心保存与节点应用、两层流量与限制；`ARCHITECTURE` 的总体框架、Node ownership、单配置与依赖方向；catalog 完整 N08-F06/N08-F07/N03-F07/N03-F08 及直接调用边。读[已交来源保留](n08-f06-source-retention-1658.md)、[单运行状态](running-state-1182.md)的适用接口，并核实际生产代码。`GITHUB`、`CODEX_ROLE_WORKFLOW` 只按发布/通信动作取章节。Worker 不读、管理或等待 Zcode。
- 本片是 N08-F07 成功记录与 N08-F06 必要薄接线的不可再拆一组：必须由现有 `InstallMatchedBundleWithSourceRetention` 的同次无错结果触发真实 `RunningConfigRepo.Upsert`，单独记录 helper 会留下没有生产 caller 的叶子；完整 N08-F07 的失败/恢复记录仍由后继完成。不能把本片称为完整 `ApplyBundle`、Agent/IPC 或 UI ready。

## 具体生产接口与数据流

只新增 `internal/node/deploy/install_matched_bundle_running_record.go`，公开同一生产链的新内部入口：

~~~go
type MatchedBundleRunningRecordInput struct {
    SourceRetention MatchedBundleSourceRetentionInput
    Running *stateslots.RunningConfigRepo
}

type MatchedBundleRunningRecordResult struct {
    SourceRetention MatchedBundleSourceRetentionResult
    Recorded *stateslots.RunningConfigState
    FailurePhase string
}

func InstallMatchedBundleWithRunningRecord(ctx context.Context, input MatchedBundleRunningRecordInput) (MatchedBundleRunningRecordResult, error)
~~~

1. Caller 从同一已迁移生产 Node DB 构造 `Running`、`PolicyStore`、`Reports`、`Counter`，`StateDBPath` 是该 DB 的文件路径；显式传真实 Node target、`ReceivedPath`、`Core`、API 地址与 `Now`。caller 仍持独占应用窗口、不可变同次 Bundle、实际 binary/version/API/boot/revision 配对及旧配置和失败恢复上下文。新入口先拒绝 nil `Running`，在安装或其他副作用前返回 `FailurePhase="input"`；已有来源入口继续先拒空 `StateDBPath`，其余 provider 原有输入检查保持。
2. 调用一次 `InstallMatchedBundleWithSourceRetention(ctx,input.SourceRetention)`，完整保存其 `PolicyCommit`、`SourceRetained`、`FailurePhase`。已有 input/install/enforcement/policy/source 任一错误，顶层沿原阶段与 `%w` cause 返回，`Recorded=nil`，绝不调用 `Upsert`。既有链 `err==nil` 已保证本次安装、真实 F05 限制确认、匹配策略提交和原 wire 保留；不再逐字段重复 gate、Core 观察或成功阶段。
3. 仅在前段无错后，从返回的 `PolicyCommit.Matched.Manifest` 与 `PolicyCommit.Matched.Install.Core` 构造唯一 `stateslots.RunningConfigState`：`RequestedRevisionID=RunningRevisionID=Manifest.RevisionID`，`SourceRevisionID=""`，`CoreType/CoreVersion=Manifest`，`BinaryPath/ConfigPath=Install.Core`，`RuntimeState=applied`、`Status=succeeded`。在本片内部记录动作调用一次 caller-owned `Running.Upsert(state)`；repo 自行校验并事务保存，不重做 N03-F08、不开另一 DB、不另设结果真相。只有 `Upsert` 成功才令 `Recorded=&state`，这表示实际持久记录，不返回完整 `bundle.ApplyResult`。
4. 真实 `Upsert` 失败时保留完整前段结果及真实已完成事实，顶层 `FailurePhase="record"`、`Recorded=nil`，用 `%w` 保 repo/SQLite cause；不伪造已持久、恢复或 ready。此前已确认的持久行由 repo 保持，实际 Core 可能已变化，必须由后继必要恢复和错误结果片处理。成功后重开同一 DB，`RunningConfigRepo.Get` 与 `ReadCurrentBundle(stateDBPath,running,actualCore)` 应按实际 `RunningRevisionID` 选回同版原始 wire 的完整未过滤 Core JSON。

本片不新增事务、锁、缓存、重试、重复成功校验、恢复流程、Agent/IPC、周期或 F12，不修改策略/计数/raw baseline。完整 Apply 失败最终仍须有真实恢复结果；失败/恢复记录、生产读取 caller 和最终 NodeApplyResult 由后继独立片接续。

## 允许路径与最小完成证据

- Worker 只新增上述生产文件与 `internal/node/deploy/install_matched_bundle_running_record_integration_test.go`，并只在**本任务文件**补真实实施、Reference、取版和验证证据。PM 独占 `docs/pm/PM08/README.md`、#1665/#41、唯一 PR、独立固定验收、合并、Worker 归档与下游交接。既有 deploy provider 默认只读；`state/slots`、`xray`、`quota`、共享 Bundle、migrations、Agent/IPC、`go.mod`/`go.sum` 与 global/catalog 均只读。确需修改既有业务先向 PM 说明精确必要性、路径和影响；新业务删除沿 PM→Supervisor 取得用户授权。
- 一个定向真实场景：生产 `CreateRevision` 持久 Frozen/Compiled → `BuildMatchedPolicyBundle` → 收到的原始 wire；同一迁移 Node DB 的 Meta、准确 `CounterRepo.CycleUsage` 与 F01、官方 pinned Xray `26.7.28/5ca6f4b`，**经新入口**完成 Install→F05→policy→source→running。核实际 Core/boot/F05 报告、匹配策略、有效文件与原始 wire 区别；关闭重开 Node DB，由生产 `Get`/`ReadCurrentBundle` 选回本次 revision 与原始完整 `auth/email/level`，counter 保持。现有受控 Start harness 可复用，但它只隔离宿主，不证明生产 systemd/Agent；无 `XRAY_BINARY` 的 SKIP 不算 Core 通过。
- 一次有代表性的前段真实拒绝（例如官方 config check exit 23）证明不推进 running；一次**前段真实成功后**在 `running_config` 上触发的实际 SQLite 写失败，证明 `FailurePhase="record"`、`Recorded=nil`、前段安装/F05/策略/来源事实和原 cause 保留，原持久行及 counter 保持。不逐阶段穷举，不用手造成功结果替代新入口。
- Worker 提交精确产品/证据 commit、改变路径、定向命令及 PASS/FAIL/SKIP 和边界，通过原消息箱 `report --kind delivered` 并留自然 final。PM 在固定产品 head 独立验收。PM 发布相关文档时，在途 Worker 必须 fetch/read/集成并回执具体 commit/blob；已完成者不重开。catalog 由获授权全局 owner 集成，PM 提供 N08-F06/N08-F07/N03-F08 字段及既有两条调用边的精确建议。

## 本轮实读 Reference

- `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/run.go:73-108`：`-test` 在 `server.Start` 前退出。采用候选检查与真实启动、限制及持久结果分开；不以检查或单独 PID 充当成功。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/xray.go:145-238,1355-1412` 和 `internal/xray/process.go:577-660`：从持久成员与模板建完整输入、过滤后写单文件并启动。采用原始来源独立于有效文件和实际运行后才记录；不复制面板 DB、忽略错误、全局锁或热应用失败 restart fallback。
- `1Panel-dev/1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923`，`agent/router/ro_nginx.go` → `agent/app/api/v2/nginx.go` → `agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-258` 及前端 `source/index.vue`/`nginx.ts`：读文件、写文件和状态是不同动作；其检查/reload 失败写回旧文件不确认旧进程恢复。采用单来源和真实运行/持久结果分开；不照搬面板 Docker 恢复。Worker 在实际源码上再核并记录取舍，不复制源码。

正式通信：本人 `WORKER-PM08-1665` → 直属 `PM08-1665` → `SUPERVISOR`；共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`。冲突先暂停冲突部分并沿原链纠正，其余独立工作继续。

## Worker 实施与 PM 验收

### Worker 实施与证据（2026-09-29）

- 正式 thread `01a0e95f-82d5-76f0-a274-719d69b3138e` 的首 turn `01a0e95f-839c-7493-9a59-291144f2b26e` 经自身 `turn_context` 和 role-mailbox `status --live` 实核 `gpt-6-sol/high`、danger-full-access/never、`capi` 自有 HOME/CODEX_HOME、指定干净 detached 冻结 `46b42681`。#1665 OPEN，唯一 Draft PR #1670/产品远端当时为 `798b0cc1`。PM README-only 通知 `798b0cc171e715ef511a7c39d8bb42eaf1f28707` 已 fetch/实读并集成为 detached `2ff4eb11cf5969fbdd6ff097a44f1221af22adc5`，README/任务 blob `36d649dd7fbb41c56792849986bce6658c44b46c`/`852882de852612053577655e9ce13736f13b6f16`；冻结祖先 STATUS/接续 blob `711a64fa6f12028eaea2a55784d135c255ff0caf`/`586bd5b5ad0dda246a0e3e8d61fe6921231c2c51`。指令 `pm08-1665-readme-start-798b0cc1` 已 received/handled 回执。
- 产品提交 `00922c6ea16ed66962812a668a13c21e999682bc` 只新增 `internal/node/deploy/install_matched_bundle_running_record.go` 和同名 `_integration_test.go`。入口先拒 nil `Running`，仅一次消费既有 `InstallMatchedBundleWithSourceRetention`；前段错误保完整 `SourceRetention`、原阶段和 `%w` cause，零新记录。无错后仅用返回 manifest/实际 `Install.Core` 形成 `applied/succeeded`、空 `SourceRevisionID` 的唯一状态并调用传入同库 `Running.Upsert` 一次；成功才返回 `Recorded`。实际 repo 写错保成功安装/F05/策略/来源事实与 `%w` SQLite cause，返回 `record`、`Recorded=nil`。没有新 DB、重复观察、恢复或 ready 回执。
- 固定 Reference 已从实际源码核：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73-108` 在 `server.Start` 前完成 `-test`；采用检查与启动分证，不以检查替代成功。`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145-238,1355-1412` 和 `internal/xray/process.go:577-660` 从持久成员/模板建完整输入、写单有效文件并启动；采用完整来源与有效文件、运行确认分开，不复制面板 DB、错误忽略、全局锁、热应用失败 restart fallback。`1Panel-dev/1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/router/ro_nginx.go`→`agent/app/api/v2/nginx.go`→`agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-258` 及前端 `source/index.vue`/`nginx.ts` 区分读/写文件和状态；采用实际运行与持久结果分开，不复制其未确认旧进程的 Docker 回写恢复。
- 定向命令 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestInstallMatchedBundleWithRunningRecordProductionBundleAndCore$' -count=1 -v -timeout=180s`：官方 Xray `26.7.28/5ca6f4b` 下 **1 顶层 PASS、0 FAIL、0 SKIP**；`gofmt -l` 和 `git diff --check` 无输出。测试经生产 `CreateRevision` 持久 Frozen/Compiled→`BuildMatchedPolicyBundle`、迁移 Node DB/Meta/准确 `CycleUsage=8`、真实 F01 与受控 Start 走新入口，核实际 Core/boot、7 条 F05 报告、同版完整策略、过滤有效文件与原始 wire 差异。真实官方配置检查 `exit_code=23` 返回 `install`/原 cause、零新来源或运行记录；首次成功后关闭重开同一 Node DB，生产 `Get`/`ReadCurrentBundle` 按首次 running revision 取回含完整 `auth/email/level` 的原始 Core JSON，counter 保持。返修提交 `251255670ca4b86ceb41f4baa67ffa859fe0be05` 将随后真实 SQLite `running_config` UPDATE trigger 的失败调用改为另一持久 `CreateRevision`/`BuildMatchedPolicyBundle` 所建、配置相同但 revision 不同的 Bundle：新入口的 Install/F05/策略/新原 wire 保留均成功，实际 Upsert 被拒，返回 `record`/原 cause、`Recorded=nil`；持久运行行仍是首次成功 revision、counter 保持。此时 Core 已经经历第二次安装，旧来源可读不代表 Core 已恢复。
- 受控 Start harness 只隔离宿主 unit，不证明生产 systemd/Agent。完整 Apply 失败恢复/错误结果、Agent/IPC、周期/F12、生产读取 caller 由后继；本片不称完整 Apply/UI ready。PM 在唯一产品分支固定 head 独立验收、合并和收口，catalog 跨权限建议由 PM 交 owning 全局 owner。
