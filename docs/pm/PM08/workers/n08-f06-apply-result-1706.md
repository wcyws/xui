# N08-F06：FailureOutcome 的外层汇总结果消费

Issue [#1706](https://github.com/wcyws/xui/issues/1706)，PM08 [tracking #41](https://github.com/wcyws/xui/issues/41)。正式 PM `PM08-1706` 直属 `SUPERVISOR`（thread `01a0f213-2197-7ff0-a9eb-6fed26e4f118`）；PM thread `01a0f217-b826-75c1-849e-c41d0ae78900`。唯一产品分支 `codex/pm08-n08-f06-next-result-1706`，assigned 原 native 树 `/home/capi/.codex/worktrees/node-traffic/xui` 保留复用。启动 HEAD `1ca9957e3be2dc71bc2658a362db3f0ddf3e1dae`，基于 main `a0eab016c11fafb8db1d9a4ebee3ee3fc36f2e74` 及 Supervisor [#1708](https://github.com/wcyws/xui/pull/1708) 四份纯 global。

## 产品选择与最小粒度

PM 已实际读 current 产品/框架/适用 Function、#1706/#41、#1701 任务和真实 provider/caller。现有 `RunningConfigRepo.Upsert` 要求 unknown/unavailable 的 running ID 为空；`ReadCurrentBundle` 却依靠旧 confirmed running ID 选择完整原始恢复源。把这两种即时观察直接覆盖到唯一单例会切断后续恢复选源，不能为补记录引入新 schema、第二状态来源或改 provider。本片选择用户允许的**外层直接消费**，只新增一个 N08-F06 薄服务，将真实一次 FailureOutcome 交给直接 Go caller。

```go
type MatchedBundleApplyResult struct {
    Apply   bundle.ApplyResult
    Outcome MatchedBundleFailureOutcomeResult
}

func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

输入完整复用现有 `MatchedBundleFailureOutcomeInput`，不新增依赖、request ID 参数、缓存或 constructor。服务对该输入只调用一次 `InstallMatchedBundleWithFailureOutcome`，返回它的原样 Outcome 与原 error；不重新观察/读取 Bundle，不重试、不补一次恢复，不额外写 running/policy/counter/report。

`Apply` 只投影现有共享合同的汇总字段：`NodeID/RevisionID/CoreType` 取该次返回的 `Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Manifest`；`RunningRevisionID/RuntimeState` 原样取同次 Outcome；仅原 error 为 nil 时 `Status=succeeded`，其他全部 `failed`。尚未取得该次 manifest 的前错，请求元数据保空，不从上次成功收据/旧行/调用者猜填；unknown/unavailable 的运行 ID 沿真实 Outcome 为空，不能用旧持久 running 覆盖。这个局限来自前链实际返回范围，不冒称早期错误已提供完整请求回执。

`Stages` 保留零值，不为缺少完整逐阶段状态的前链造 succeeded/skipped 或复制一套编排。真实阶段、候选 TestResult、Install/F05/policy/source/record 部分事实、Recovery/FailureRecorded 均由原样 `Outcome` 保留，读取/写入/应用/恢复的 `%w`/Join cause 由原 error 保留。此直接 Go 入口交付公共汇总与原始结果一起消费，不声明完整逐阶段 wire、独立 RecordDeployment、`ApplyBundle(path)` 或生产 Agent/IPC 已完成。

## 产品、框架与依赖

启动从本 cwd [docs/README 唯一链](../../../README.md#唯一启动链)，完整 USER_REQUIREMENTS/DELIVERY 后以本文件作为 Worker route；必须实际取 [PRODUCT](../../../core/PRODUCT.md) 的中心保存与节点应用、两层流量与限制、流量计数清零；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体框架、Node owner、单配置生成路径及依赖方向；[catalog](../../../catalog/README.md) 中完整 N08-F06/F07、N07-F04、N04-F05/F10、N03-F07/F08 与 [running-state-1182](running-state-1182.md)。本任务不能代替上位合同。派遣、冻结、范围变化和收口都按 DELIVERY 的任务决策边界核职责/框架/spec/当前目标。

生产链：本入口 → 现有 FailureOutcome → Install/F01/F05/匹配策略/原 wire/Running.Upsert 或一次 Restore/真实状态观察 → 本入口汇总与原 Outcome/error → 后继 PM08 Go consumer。PM07 仍是共享 Bundle/ApplyResult owner；PM10 保持完整当前策略、准确 CycleUsage、累计/raw 与 F05报告 owner；PM08 不依赖 controller 业务包（生产验证可使用 Controller 持久 revision/Bundle producer）。公开 Agent/IPC caller、完整逐阶段结果、其他必要失败身份/持久记录及周期 F12 是既有后继边界，没有新增技术债授权。

`Previous` 仍只能是此前 `err=nil` 的真实生产成功 RunningRecord 原样结果。从该成功动作至本次检查拒绝，caller 连续持同一独占窗口且无 Core/config mutation；仅原 FailureOutcome 的成功 record/Install/F05、当前 running/Node/Core/API 和同 PID:starttime boot 配对才 unchanged。旧行、源、PID和这份局部收据不扩展为跨调用身份。本服务不缓存/更新 Previous，不改变已交成功、unchanged/restored writer、一次恢复或 unavailable/unknown 观察。

## 允许路径与责任

Worker `WORKER-PM08-1706` 直接上级唯一 `PM08-1706`；assigned 新 detached 树 `/work/xui/.worktrees/pm08-n08-f06-apply-result-worker-1706`，从本任务与 README 的冻结提交启动。Worker 精确允许：

- `internal/node/deploy/apply_matched_bundle.go`（新薄服务）
- `internal/node/deploy/apply_matched_bundle_integration_test.go`（新直接必要生产验证，复用现有 harness）
- 本任务文件（实际实现、Reference、最小验证及交付证据，不改冻结产品边界）

既有 deploy、xray/quota/state/slots、shared contract/schema/migration、go.mod/go.sum、Agent/IPC/周期 F12、global/catalog、其他领域均只读；无业务删除授权。确需扩路先说明具体文件/owner/直接必要性给 PM，由 PM 沿原链上报，不静默扩路。PM 独占 README/#1706/#41/唯一产品 PR、固定独立验收、合并及 Worker 生命周期与资源收口。catalog 精确字段/边建议交 Supervisor。

## 最小生产证明

一项定向入口集成验证即可：使用已迁移生产 Controller `CreateRevision/BuildMatchedPolicyBundle` 的不同旧新持久 revision/JSON/原 wire、真实迁移 Node DB/metadata/完整七字段 policy/准确 `CycleUsage=8`、官方 Xray `26.7.28/5ca6f4b` 和既有受控 Start。必须经**新入口实际执行**成功前链及必要失败转换，不能只调用手造 Outcome mapper 或 mock provider。

证明公共汇总始终跟同次原 Outcome：真正旧版成功给 requested=running/applied/succeeded；真实候选拒绝且满足原 Previous 窗口给 requested=本次、旧 running/unchanged/failed 和原拒绝；真实拒绝缺收据为 unknown/空运行 ID，保旧源；实际一次恢复错且生产状态零 PID 为 unavailable/空运行 ID/failed，公共结果不能把持久旧行误报正在运行。按本片核心消费需要证明已发生 restored 或已观察 unchanged 但 writer 失败时仍 failed、保实际旧 running、nil FailureRecorded 与原 Join causes；不重建前片的所有读取错误/身份/恢复矩阵。

核新入口没有第二次应用/恢复/观察/写入、没有借摘要回退 policy/counter/raw 或抹去已有 F05事实；关闭重开通过现有 repo/service/ReadCurrentBundle 读取必要保持。原入口/provider 未改只核 diff，不重跑 #1595–#1704 全套。运行定向 Go 测试、gofmt 与 diff-check；受控 Start 只隔离宿主，不代表生产 systemd/Agent。

## Reference 与启动取版

PM 现场实读并核 commit：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73–108`（test 成功在 server.Start 之前）；1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` `agent/app/service/nginx.go:52–170`、`nginx_utils.go:241–260`（单配置/实际状态分证、忽略恢复写错不能采用）；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:1355–1412`、`internal/xray/process.go:245–270,577–660`（已知配置与存活分开）。Worker 自己实际读对应源码，采用单配置与真实 error/运行事实分开；不照搬面板 DB/全局锁、未经确认旧进程、忽略恢复写错或热失败 restart fallback。无源码复制。

启动 global 源 `1ca9957e`：PM 已实际读 STATUS 当前协调顶部、完整 `2026-09-30_FAILURE_RESULT_CONTINUATION.md`、完整本轮原文及 archive 新索引项；全文/章节阅读与 blob 核验分开。实际四 blob 与源相同：STATUS `31ab14775dd05f41508f97b2056abcd34a658ab2`，接续 `12651b9775f156c08be54ea7ea23ae057cfea5ed`，原文 `e9632eece7f7ead5d2bfa7f1a6b8409041552e94`，archive README `604d87db847d57db07a44b3889194d2efb0abf93`。#1708 未合，Supervisor 独占，PM/Worker不改四文件。

统一通信 `/work/xui/tools/role-mailbox/role-mailbox`，唯一共享 `.local/role-mailbox/state.sqlite3`。按动作读 CODEX_ROLE_WORKFLOW 的连接/通信/创建与收口、GITHUB；Worker 只 report/ack/delivered 给 PM08-1706，不启动父 turn。首核 `gpt-6.1-sol/high`、danger-full-access/never、capi 自有 HOME/CODEX_HOME/config/auth/sudo、实际 cwd/detached HEAD/任务/global 版本后 report 真实阶段。PM 核实际 thread/非空 turn/独立可见及读版；发布文档后发送前核 Worker 未完成，Worker 实际 fetch/read/集成并回执 commit/blob。Worker 不读取/管理/等待 Zcode。无冲突自主实现/验证/clean commit，delivered 后自然 final；PM验收与收口后精确归档、正常回收干净 Worker 树，原 PM native 树保留移交。

PM 自然复核 Zcode：Reserve287 无新 Reference manifest ID、288 无 Dashboard/Nodes/Task UI DTO corpus、289 无 PM16资产 brief、292 无 PM15 formatter，Apply/恢复禁投；none（未触发且不可投），不找活或等待。

## 实施与交付证据

冻结提交、Worker实际启动/取版、产品提交及定向验证在发生后补录；预检和创建回执不等于产品交付。
