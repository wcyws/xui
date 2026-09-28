# N08-F06/F07：真实恢复后的失败运行记录

Issue [#1686](https://github.com/wcyws/xui/issues/1686)，PM08 [tracking #41](https://github.com/wcyws/xui/issues/41)。正式 PM `PM08-1686`（thread `01a0e9b4-5783-7971-b400-5f5434216549`），直接上级 `SUPERVISOR`（thread `01a0e9ae-6491-77d2-9b11-d538d0fc654c`）。唯一产品分支 `codex/pm08-n08-f06-failure-observation-1686`，PM assigned cwd `/home/capi/.codex/worktrees/node-traffic/xui`，真实产品基线 `07de4f575d8705192adbfff3ae9e8a9e567e46df`。唯一 Worker `WORKER-PM08-1686` 由 PM 分配干净 detached `/work/xui/.worktrees/pm08-n08-f06-restored-record-worker-1686`；冻结提交及实际 thread/turn 以启动回执增补，不预写成功。

## 本片结果与不可再拆边界

现有 `InstallMatchedBundleWithFailureOutcome` 已从同次 Bundle 成功记录链真实消费一次失败恢复；仅 `RestoreConfirmedConfig` 的旧原始源重装及当前限制 F05 全成功时，它能报告 `restored` 和旧运行 revision。此片在**同一个现有生产内部入口**把这一已确认的失败结果保存到现有单例 `RunningConfigRepo`。N08-F06 的恢复结果与 N08-F07 的这一笔必要失败记录不可拆成无 caller 的 helper；Worker 只做这组薄接线，不实现完整 `RecordDeployment`。

当前 `N04-F05 GetRuntimeStatus` 只有进程 PID/RSS/启动时间/退出值，没有加载的 revision 身份。旧持久行、原始 source 可读或单个 PID 不能证明旧配置一直运行或服务不可用。本片只记录已由真实 Install→F05 确认的 `restored`；检查前失败及恢复失败继续 `unknown`，不推断 `unchanged/unavailable`，也不保存会丢失旧选源的 unknown 行。完整三态观察、其他失败记录、公开 `NodeApplyResult`、完整 `ApplyBundle(path)`、生产 Agent/IPC、日常 Core/maps 配对、周期/F12 归后继；本片不称业务 ready。无临时变通或额外未完成债授权。

## 冻结输入、输出与调用

保留现有 `MatchedBundleFailureOutcomeInput{RunningRecord,CurrentPolicy}` 及其全部同次输入：不可变 ReceivedPath/目标 Meta、实际 Core binary/唯一有效文件、准确 Node `CounterRepo.CycleUsage`/显式 `Now`、F05 runtime/reports/API、同一已迁移 Node DB 的 PolicyStore/CurrentPolicy/Running、StateDBPath。caller 持独占应用窗口；正常前链若已提交本次完整匹配策略，恢复继续读取并保留该**当前**策略，不回放旧 Bundle policy，不回退/清零 policy、counter 或 raw baseline。

只在 `MatchedBundleFailureOutcomeResult` 增加 `FailureRecorded *stateslots.RunningConfigState`。`nil` 表示本次没有成功保存失败运行记录；已有 `RunningRecord`、`Recovery`、`RuntimeState`、`RunningRevisionID` 及 error 的含义不变。流程：

1. 原入口仍只调用 `InstallMatchedBundleWithRunningRecord` 一次。其成功结果沿已持久 `Recorded` 返回 `applied`，不重复写。前错且同次候选检查未通过时，沿原阶段/cause 返回 `unknown`，零恢复、零失败写入。
2. 同次检查成功后的原错，仍只调用 `RestoreConfirmedConfig` 一次；它在旧 running 行仍选旧源时经 `ReadCurrentBundle`、当前完整 policy/准确 counter/F01、Install、F05 返回实际恢复事实。恢复错沿原 `errors.Join` 保两因和 `Recovery` 部分结果，返回 `unknown`，零失败写入。
3. **只有恢复无错后**，取同次已校验 `Matched.Manifest.RevisionID` 为 `RequestedRevisionID`，取 `Recovery.RevisionID` 为 `RunningRevisionID`，`Recovery.CoreType/CoreVersion/Core.Binary/Core.ConfigPath` 为旧运行 Core 元数据，`RuntimeState=restored`、`Status=failed`、空 `SourceRevisionID`，调用既有 `Running.Upsert` 一次。现有 repo 在自身事务内要求旧已确认行、旧 ID 和旧 Core 元数据一致；本片不加跨调用事务/第二 DB/新 schema。成功后才给 `FailureRecorded` 非 nil，仍返回**原应用错误**，不能把新 Bundle 写为成功。
4. 真实失败记录写错时，`FailureRecorded=nil`，`RuntimeState=restored` 与旧 ID 仍如实表示已发生的 Core/F05 恢复；返回值保原阶段和完整 `Recovery`，用带 `phase=restored-record` 的 `%w` 错误与原应用错 `errors.Join`，两 cause 可 `errors.Is/As`。旧单例由 repo 事务保留，不伪称失败记录已持久。失败阶段/cause及 F05 部分事实在调用结果/error 中；单例仅保存当前请求、实际运行 ID、状态及原 Core 元数据，不增无需求的失败历史字段。

本片实际代码调用边为现有 N08-F06 `InstallMatchedBundleWithFailureOutcome` → N07-F04 `RestoreConfirmedConfig` → F01/Install/F05，恢复成功后同一 N08-F06 入口直接消费 N03-F08 `RunningConfigRepo.Upsert`。catalog 的 N08-F06→N08-F07→N03-F08 既有职责边可标此恢复失败记录已消费，不新增 Function/边；完整 N08-F07 writer 仍未交。若发现此合同与真实 provider 冲突，暂停冲突部分并沿 `WORKER-PM08-1686`→`PM08-1686`→`SUPERVISOR` 原链纠正，其他独立工作继续。

## 精确允许路径、Reference 与证据

Worker 只改 `internal/node/deploy/install_matched_bundle_failure_outcome.go`、`internal/node/deploy/install_matched_bundle_failure_outcome_integration_test.go` 和**本任务文件**的实施/验证/Reference/取版段落。修改已有失败入口是必要的：它是唯一消费同次恢复结果的生产内部 caller；新孤立 writer 无实际调用。PM 独占 `docs/pm/PM08/README.md`、#1686/#41、唯一产品 PR、固定独立验收、合并/下游及 Worker 生命周期。既有其他 deploy provider 和 `state/slots`、xray、quota、contracts、migration、Agent/IPC、go.mod/go.sum、global/catalog 只读。若确需扩精确文件，先给 PM 文件、直接依赖与 owner；业务代码删除沿 PM→Supervisor 向用户确认。

一个定向真实证明：生产 `CreateRevision` 持久旧/新不同 revision 与可观察 Core JSON，经 `BuildMatchedPolicyBundle` 得原始 wire；同一迁移 Node DB、当前完整七字段策略、准确 Node cycle/cumulative/raw、F01，官方 pinned Xray `26.7.28/5ca6f4b` 与真实 F05。旧版先经**现有入口**真实成功记录并运行。新版在实际安装/F05/策略提交后触发可复现的真实来源保留错误，使同次入口恢复旧原始认证源并按当前新策略重施加限制；核实际有效文件、运行用户/boot/F05 报告、原应用 cause、`restored`/旧 ID，及关闭重开后 `requested=新`、`running=旧`、`restored/failed`、原 Core 元数据、旧源可读、新 policy/counter/raw 保持。再以真实 SQLite 写入错误证明失败 writer 不伪造持久记录，返回仍保原应用错、写错、恢复事实与部分结果。受控 Start 仅隔离宿主，不证明生产 systemd/Agent；SKIP/mock/手造 running fixture 不计真实 Core 证明。不重跑前片 exit23/逐阶段矩阵；证据足够即收口。

Reference 先实际读并记录版本、文件、采用/拒绝原因：`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-108`（`-test` 在 `server.Start` 前退出）；`1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-260`（单文件读取/覆盖/reload/状态分开，忽略恢复写错不可采用）；`3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-270,1355-1412`、`internal/xray/process.go:245-270,577-660`（从完整成员构造认证、单有效文件启动；不照搬面板 DB、全局锁、热失败 restart fallback 或未经确认的旧进程推断）。本片采用 XUI 既有原始 source 与有效过滤文件分离、真实运行与持久记录分证。

Worker 从 assigned cwd 的 [docs/README 唯一链](../../../README.md#唯一启动链)读完整 USER_REQUIREMENTS/DELIVERY，再以本文件为 route；完整读 PRODUCT 中心应用/两层限制/计数、ARCHITECTURE 总体/Node owner/单配置/依赖方向、catalog N08-F06/F07、N07-F04、N03-F07/F08及直接 N06-F05/N04-F05，真实代码与上述 Reference。提交/取版读 [GITHUB](../../../core/GITHUB.md)；原会话通信与交付读 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；本人 `WORKER-PM08-1686` 只向直属 `PM08-1686` report/回执，不启动父任务 turn；Worker 不读、管理或等待 Zcode。冻结树须包含 Supervisor Draft [#1690](https://github.com/wcyws/xui/pull/1690) 的两纯文档源 `9dadc94c0b59cbab5a4bf2d69e7473e137d7fc23` → PM 集成 `d66ccbb65d89e87bf198b3a7a2af7011e5f013ac`，STATUS/接续 blob `9e4212f5de83fd6dd60ccd9970c7263a5743e3f8` / `b73db0a783fe3bdf9a3baa853dc9bb2a8b604084`。后续在途文档更新由 PM 通知；Worker fetch/read/集成并回执精确版本。Worker 提交 clean 产品/任务证据 commit、范围、定向命令与 PASS/FAIL/SKIP、真实 Reference 与后继边界，`report --kind delivered` 后自然 final；PM 在 exact head 独立验收。

## 实施与验收记录

冻结、Worker 启动、实施提交、验证和 PM 固定验收在事实发生后增补；本节当前不表示已完成。
