# N08-F06：真实成功收据后的检查拒绝结果

Issue [#1701](https://github.com/wcyws/xui/issues/1701)，PM08 [tracking #41](https://github.com/wcyws/xui/issues/41)。新正式 PM `PM08-1701`，直属 `SUPERVISOR`；唯一产品分支 `codex/pm08-n08-f06-failure-result-1701`，PM assigned cwd `/home/capi/.codex/worktrees/node-traffic/xui`。原启动 `18e5529f18e4e26de08ea9a70a0d3ad4357c93df` 包含 main `8bf41e3a` 与 Supervisor #1703 四份纯 global。后续通知 `3e5b03cc`、`a638c859` 已 fetch/read 并原样集成到 PM `4add4798`、`d09f95d6`；当前 STATUS/本轮接续 blob `8cef6929fe5bd845278db40159f44b26229b4dc4` / `271d5d88d4896b6cd3aedd9e0b4262b4a6c81255` 与源相同，未自行合并 global。

## 本片结果与最小粒度

只扩展现有 `InstallMatchedBundleWithFailureOutcome` 的**真实候选检查已执行并拒绝、尚未 Stop/替换配置**分支，属于一名 Worker 的一个 N08-F06 失败结果及其直接 N08-F07 单例消费步骤。此前 #1693 恢复错误后零 MainPID 的即时 unavailable 已交；本片不重做它。

在 caller 同一独占应用窗口内，使用此前由真实同次 Install→F05→policy→原 wire→Running.Upsert 全链成功返回的收据，配对当前持久 running 标识/Core 与 production `GetXrayBootID` 的正 PID/starttime。确认为同一已成功安装的 Core 运行代，且本次检查拒绝没有发生配置/Core 动作时，返回 `unchanged`、此前真实 running revision；直接以本次请求 ID、此前运行 ID/原 Core 元数据保存一次 `unchanged/failed` 单例，成功才给现有 `FailureRecorded`。此记录不丢失旧源选择所需 running ID，也不扩 schema。

缺成功收据、收据/当前 running/Core/API/Node 配对不足、boot 已变化时仍 `unknown`/空运行 ID，不凭持久旧行、原始源、有效文件或单 PID推断旧 revision。普通读取错误保真实 cause；不作重试、额外恢复或新状态来源。

## API 与可信来源

保留入口和全部现有结果字段，仅为 `MatchedBundleFailureOutcomeInput` 增加可选：

```go
Previous *MatchedBundleRunningRecordResult
```

`Previous` 只能是 `InstallMatchedBundleWithRunningRecord` 在 `err == nil` 时的原样结果，或 `InstallMatchedBundleWithFailureOutcome` 在 `err == nil`、applied 时的原样 `RunningRecord`。这不是 caller 手造成功输入、持久收据或缓存；只在从该成功动作到本次检查拒绝之间持续由 caller 持有独占应用窗口、没有其他配置或 Core mutation 时使用。已有生产内部成功入口为此来源，后继外层 Apply caller 负责保留原结果与窗口；不新增 Agent/composition、锁、cache 或第二份 durable truth。

最小配对：`Previous.Recorded` 为成功 applied/succeeded、其 revision/Core 元数据与同次 manifest/Install/F05 完成收据相符；F05 `Complete` 且 `CoreBootID` 非空。此前 Node、实际 Core binary/config、API 与本次已校验输入相符。一次 `Running.Get()` 仍有同 running revision、Core 元数据及路径、无未核实 Source；失败请求字段可变化，不能把新的 requested 当 running。然后用现有 `xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)` 一次核与此前真实 F05 boot 相同。本片不重跑 F05、不读旧 Bundle policy、不将原始/有效 JSON 当独立运行身份证明。

仅 `check.Started && check.ExitCode != 0` 的实际候选拒绝能进入此配对；尚未实际检查的 read/target/input/prepare/write 等错误沿既有 unknown 返回。没有 `Previous` 的既有调用继续原结果。检查通过后的成功、一次恢复选择、restored/failed、恢复错误 unavailable/unknown 及 cause/阶段/部分事实保持。

真实读取错误以 `phase=unchanged-observe` 包裹，并用 `errors.Join` 保本次应用拒绝和读取两个 cause，结果仍 unknown/空 ID/FailureRecorded=nil。确认 unchanged 后按此前运行的 Core 元数据构造 `RunningConfigState{RequestedRevisionID: 本次已校验manifest.RevisionID, RunningRevisionID: 此前ID, RuntimeState: unchanged, Status: failed}`，一次调用现有 `Running.Upsert`；写错以 `phase=unchanged-record` 包裹并保原应用拒绝与记录两个 cause，仍返回已观察 unchanged/旧 ID，指针 nil。原 `RunningRecord.FailurePhase`、候选 `TestResult` 与原错误保持。既有 repo负责事务校验，验证/写错保原单例。错误不输出认证/完整配置或策略。

## 当前产品、直接依赖与边界

完整适用合同：[PRODUCT 中心保存与节点应用](../../../core/PRODUCT.md#中心保存与节点应用)、两层限制/计数清零；[ARCHITECTURE 总体、Node owner、单配置与依赖方向](../../../core/ARCHITECTURE.md)；[catalog N08-F06/F07、N07-F04、N04-F05/F10、N03-F07/F08、N06-F05](../../../catalog/FUNCTION_CONTRACTS.md)，[running-state-1182](running-state-1182.md)。必须取完整适用段，不能用本任务替代上位合同。

真实链为本入口→既有成功 RunningRecord 链取得此前收据；本次官方 CheckCandidateConfig 拒绝→当前 Running.Get 与 N04-F10 production boot配对→同入口一次既有 Upsert→既有 N07-F01/runtime.status 与 PM09 collector 可读 `requested=本次/running=旧/unchanged/failed`。本片不接 Agent/IPC，不新增公开结果转换或独立 RecordDeployment。N08-F06/F07 全 Function、其他失败身份/记录、完整 Apply、日常 Core/maps 配对、周期/F12 仍由后继 owner 接续；无新增技术债授权。

检查拒绝前后有效配置、当前完整七字段 policy、准确 CycleUsage、累计/raw 和已完成 F05 报告保持；本片只写已证明的失败运行单例。恢复仍沿既有当前持久完整策略/准确计数，已提交新策略不回退。本轮业务删除没有新增授权。

Worker 精确写入路径：

- `internal/node/deploy/install_matched_bundle_failure_outcome.go`
- `internal/node/deploy/install_matched_bundle_unchanged_integration_test.go`（新建、复用现有真实 harness）
- 本任务文件（补实际实现/Reference/验证证据，不改变冻结业务边界）

PM 独占 `docs/pm/PM08/README.md`、#1701/#41、唯一产品 PR/集成/固定验收/合并/下游。所有既有 xray/quota/state/slots、其他 deploy 文件、shared contracts、schema/migrations、Agent/IPC、周期/F12、go.mod/go.sum、global/catalog 只读。确需扩路先给精确必要性/路径/owner，由 PM→Supervisor处理；禁止删已交业务或恢复支线。

## 足够的完成证明

一项定向真实入口测试：生产 Controller `CreateRevision/BuildMatchedPolicyBundle` 的不同旧/新 revision 与 Core JSON/原 wire、已迁移 Node DB/真实 metadata/完整 policy/准确 CycleUsage/F01、官方 Xray `26.7.28/5ca6f4b` 与现有受控 Start harness。先经本入口真正成功安装旧 revision并保存原样成功收据，再请求官方配置检查拒绝的新 revision；原始 cause与phase保留、零 Stop/Start/配置/策略变化，真实同boot给 unchanged/旧ID并保存 requested=新/running=旧 的 failed 单例；关库重开通过已有 running service或repo读回，旧原始源仍可读，policy/counter/raw/报告按实际保持。

必要负对照限于：同一旧持久行/正 PID但不传真实收据仍unknown；同一旧持久行、原成功收据但真实重启使boot变化仍unknown；production读取失败保本次拒绝与真实读取cause；实际 SQLite unchanged writer失败保 observed unchanged/旧ID但指针nil、原行不变及两cause。不要扩错误穷举/鲁棒性矩阵；既有恢复链未改只作代码保持核，不重跑 #1595 至 #1698 全套验收。定向 Go 测试、gofmt、diff-check 足够。受控 Start只隔离宿主，不代表生产systemd/Agent。

## Reference 与正式 Worker

PM已核只读源码实际 commit：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-108` 的 test 早于 `server.Start`；1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:52-170` 与 `nginx_utils.go:241-260` 的单文件/检查/reload/实际状态分开；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-270,1355-1412`、`internal/xray/process.go:245-270,577-660` 的已知进程配置与实际存活分开。采用真实成功来源关联同一运行代，拒绝检查保旧；不采用忽略恢复写错、未经确认旧进程、面板DB/全局锁、热失败restart fallback。未复制源码。

Worker `WORKER-PM08-1701`，直接上级唯一 `PM08-1701`；assigned干净 detached `/work/xui/.worktrees/pm08-n08-f06-unchanged-worker-1701`，冻结提交及 thread/turn 实际启动后填写。已检查本轮工具注册无 native create_worktree，按用户明确的不可用时手动分配规则使用 Git detached树；不动原PM native树或保全资源。

启动从本cwd `docs/README.md` 完整唯一链 USER_REQUIREMENTS/DELIVERY→本任务 route，再完整读取上述 PRODUCT/ARCHITECTURE/Function/真实provider/Reference，#1693仅读有效边界；其他历史仅具体缺口展开。按动作读 GITHUB和 CODEX_ROLE_WORKFLOW连接/通信/收口。共享入口 `/work/xui/tools/role-mailbox/role-mailbox`、唯一DB `/work/xui/.local/role-mailbox/state.sqlite3`，Worker只向 `PM08-1701` report/ack/delivered，不启动父turn。首次核实际 gpt-6.1-sol/high、danger-full-access/never、capi自有HOME=/home/capi CODEX_HOME=/home/capi/.codex config/auth/sudo、cwd/detached HEAD、任务与global blob后立即report；PM核真实thread/非空turn/独立列表与读版。文档通知在继续依赖前fetch/read/集成并回执精确commit/blob。Worker不读/管理/等待Zcode，不管理PM tracking或PR合并。无产品/ownership冲突则自主完成最小实现、验证、clean commit及任务证据，delivered后自然final；PM独立核固定提交、集成、合并并自然归档/干净树收口。

## 启动与交付证据

待实际启动与实现结果记录；本冻结不冒称已经交付。
