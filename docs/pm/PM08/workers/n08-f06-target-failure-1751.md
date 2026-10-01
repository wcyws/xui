# N08-F06 目标校验失败的同窗口 unchanged 结果

Issue [#1751](https://github.com/wcyws/xui/issues/1751)，tracking [#41](https://github.com/wcyws/xui/issues/41)。正式 PM `PM08-1751` 直属 `SUPERVISOR`；唯一产品分支 `codex/pm08-n08-f06-next-1751`。产品基线 `c895179e27362347428ccdf3dd9ca53f0755fec2`，原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` clean 初始 HEAD `7e0f9186391d9a1a8fafb65beb1d3012bfbcade3`；已实际取入纯 global 源 `281fef2d647d935420df0c0dfdd67dd19e6d0362`。本片没有业务删除或新债授权。

## 选择及最薄边界

PM 按 docs/README 唯一链完整实读 USER_REQUIREMENTS、DELIVERY、PM route、PM08 基本职责/当前领域/当前 #1746 与完整 #1746 task；为相邻收据和写入只展开 #1701、#1736 原完整合同。实际读本轮两份 AFTER_READ/USER_AFTER_READ 全文、四 global 工作源及本次两文件完整增量，PRODUCT 中心保存和 Node 应用/两层限制/计数清零、ARCHITECTURE 总体/Node owner/单配置/依赖，正常 CSV 与对应完整适用 Function/调用边，真实 provider/caller/原入口测试/必要 producer。相关 Reference 固定源码见下节。

现场 `ApplyMatchedBundle` caller 仍只有 `apply_matched_bundle_integration_test.go`；直接 Agent/IPC consumer 会越过本轮允许路径。因此本轮只选择这一剩余失败分支：`InstallMatchedBundleConfig` 已读 wire，但 `ValidateBundleTarget` 返回错误，`Matched.FailurePhase == "target"`，在 checker/配置替换/Core/F05/policy/source/running 成功记录前返回原零值 manifest。目前即使同窗口成功收据和同 boot 仍有效，也只能返回 unknown。补齐准确的旧配置 unchanged/失败写入，同时绝不把拒绝的 target 身份当成已校验身份。

只有这条 target 分支进入已有 unchanged gate；read、真实 checker 拒绝、成功与真实恢复链保持既有合同。本片不重做 read、校验规则、候选四阶段、restore/record、公用 wrapper；`apply_matched_bundle.go` 仅为 target 新增可能的 Join 保持原校验 Error，属于这条失败转换的必要输出。未打包其他早期失败/完整 Apply/AgentIPC/日常 Coremaps/周期 F12，也不新增生产 consumer、锁、缓存、第二状态源或额外执行。

## 冻结签名、输入及输出

沿用生产入口，不加新 public 类型或函数：

```go
InstallMatchedBundleWithFailureOutcome(context.Context, MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
ApplyMatchedBundle(context.Context, MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

输入为原 `RunningRecord` 全体依赖（同 Node DB 的 Running、StateDBPath、PolicyStore、Target、显式 ConfiguredCore、Counter、Now、Runtime、EnforcementRuntime、Reports、APIAddress），`CurrentPolicy` 和可选 `Previous *MatchedBundleRunningRecordResult`。它们由 caller 拥有，生命周期不由本函数扩展。

`Previous` 仅接受此前 **err=nil** 的生产 `InstallMatchedBundleWithRunningRecord` 返回的原样成功收据。自该成功至本次 target 失败必须连续同一独占应用窗口，无 Core/config mutation，同 Node DB、同 Core boot；不能从 DB、失败 Outcome 或历史缓存构造。原 gate 全部保持：Recorded 非 nil、previous 无 FailurePhase、SourceRetained、Policy.Applied、confirmed applied/succeeded、requested=running 非空、manifest/install/Recorded revision/Core/version/path 一致、ConfigReplaced 和正 PID、F05 Complete/boot/Node/Core/revision、当前显式 Core/API 绑定一致。target 和 read 原返回零 manifest，二者不以当前 retained NodeID/CoreType 比较旧 manifest；其他真实 checker 分支继续严格比较原 Node/Core。

1. 原 running-record 执行恰一次，保留同次 `RunningRecord`、全部部分事实和原 application error。target 未到达的 install/check/F05/policy/source/success-record 均不造事实，Recovery 为 nil。
2. 只有 target + 合法 Previous 才顺序复用已有 `Running.Get()`、生产 `GetXrayBootID()`；current confirmed 来源、running/Core/version/binary/config 与原收据完全一致且同 boot，才返回 `RuntimeState=unchanged`、旧 `RunningRevisionID`。
3. 原 target 没有 retained manifest：`Matched.Manifest` 仍零值，公共 `NodeID`/`RevisionID`/`CoreType` 仍空，失败行 `RequestedRevisionID` 仍空。不得重读 bundle、取错误 context、旧行或 Previous 来补请求身份。
4. 复用原 Running.Upsert 恰一次写 unchanged/failed；旧 running/Core/version/binary/config 原样、SourceRevisionID 空。成功才 `FailureRecorded != nil`。校验仍失败，整体 Status 必为 failed，原 error 保留。不会检查、替换、Stop/Start/恢复或提交策略；Node 单配置和计数清零产品行为不被扩展。
5. 无 Previous、收据/当前行/boot 不符：unknown/空 running，零失败写入；target 仅 validate failed。current/read/boot 观察失败：unknown/空 running，保原 application error 与 `phase=unchanged-observe` 原 cause，零失败写入。不凭旧行填 unknown/unavailable 或覆盖 confirmed；原源仍由 ReadCurrentBundle 选择。
6. Upsert 拒写：已确认 unchanged/旧 running 保留、FailureRecorded nil；顶层 `errors.Join` 第一项为原完整 target application 分支，第二项原 `phase=unchanged-record` 包装/DomainError/SQLite cause。不得吞并、替换或只保字符串。

公共阶段仅投影真实事实：target 为首个 validate failed，Detail 仅 `revision_id=""`，Error 为原完整 **application** 分支（Join 第一项；无 Join 即原 err）。已确认 unchanged 后才有一个 record，其四字段为 `revision_id=""`、旧 `running_revision_id`、`runtime_state="unchanged"`、`recorded="true"/"false"`；拒写的 record.Error 仅原 Join 第二项，成功 Error 空。观察失败或不足以确认不造 record。原两个 record 与中间真实 restore、候选阶段、总体 err=nil 才成功的规则全部保持。

## 真实 provider、consumer 和完整合同入口

真实链是 `ApplyMatchedBundle → InstallMatchedBundleWithFailureOutcome → WithRunningRecord → WithSourceRetention → WithPolicyCommit → WithEnforcement → InstallMatchedBundleConfig → ValidateBundleTarget → MetaRepository.GetMeta("node.id")`。早期 target 返回后，仅在原 unchanged gate 复用同库 `RunningConfigRepo.Get/Upsert` 和 `xray.RuntimeStatusProvider.GetXrayBootID`，原 F05 成功收据提供 boot。production `ReadCurrentBundle` 按 confirmed 单例选原完整 wire，不证明进程；本片不修改它。

CSV 与 FUNCTION_CONTRACTS 只读：本片 N08-F06、N08-F02、N08-F07，直接 provider N03-F04/N03-F07/N03-F08/N04-F10，原链 N07-F03/N07-F04/N04-F01/N04-F02/N04-F03/N04-F05/N06-F01/N06-F05/N08-F03、N02-F09，以及测试必要 producer C01-F23/C17-F09/C19-F01。调用边和所有字段正常解析，不能用旧名字代完整合同。具体原收据全文 [#1701](n08-f06-confirmed-unchanged-1701.md)、相邻 record 全文 [#1736](n08-f06-record-stage-1736.md)、read 基线全文 [#1746](n08-f06-read-failure-1746.md)；只为本片实际依赖展开，不递归所有旧任务。单例 provider 的适用语义由 [#1182](running-state-1182.md) 与真实 repository 核对。

测试复用真实 Controller migrated DB→seeded CompiledNode→CreateRevision→BuildMatchedPolicyBundle→wire，以及真实 Node migrated DB/Meta/七字段 policy/Counter/F01/官方 Core/F05/原来源/RunningRecord→本公共入口。`CompiledNode` 是受控 seed；Start 是受控 shell harness 启动官方 Xray，不能称完整 compiler/systemd/Agent 验收。

## Worker 允许路径及责任

Worker 只能修改：

- `internal/node/deploy/install_matched_bundle_failure_outcome.go` 的 target 进入已有 unchanged gate 与零 manifest 比较边界。
- `internal/node/deploy/apply_matched_bundle.go` 的 target validate Error 保持原 application cause。
- `internal/node/deploy/apply_matched_bundle_integration_test.go` 的当前核心转换最小证明。
- 本任务文件末尾的 Worker 实读版本、Reference、实现和必要验证证据；不改冻结正文。

PM 维护本 README、Issue/PR/#41、独立验收和生命周期。其他 deploy文件、provider/shared/API/Agent/IPC/quota/state/migrations/global/catalog 默认只读，禁止第二实现 branch/PR、改 provider/daemon、删除业务。确需越界时给 PM 精确缺口/owner/文件/影响；PM 沿 Supervisor 原链裁定，独立工作继续。Worker 不读或管理 Zcode，不建辅助 agent。

## Reference 实读、采用与拒绝

PM 已实际只读核 pinned `/work/xui/reference_projects/Xray-core` HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go` 73–108：配置解析/检查失败在 Server.Start 前返回；test 成功不代表真实运行。`/work/xui/reference_projects/1panel-20260912` HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，仅 per-command safe.directory，实际 `agent/app/service/nginx.go` 52–170 和 `nginx_utils.go` 241–260：取得配置/运行观察和保存/检查/reload/恢复是各段事实，原错误继续返回。Worker 实现前独立读同一相关源码。

采用各段事实和原 cause；XUI 用原成功收据/连续窗口/当前单例/同 boot 证明未变更。拒绝忽略恢复写错、未确认旧进程、额外 restart fallback、锁和 cache；不照搬 1Panel 先覆盖后检查或把 test 成功称整体成功。

## 最小核心验证

只补现有 `TestApplyMatchedBundleProductionSummary` 的 target 转换：真实错误目标且无收据保 unknown/空身份/仅 validate/零观察零写；同原成功收据、同 confirmed、同 boot 时 unchanged/旧ID、请求/manifest空、validate原错→一个record succeeded而整体 failed；复用已有 SQLite unchanged 拒写 trigger，证明第一原 target DomainError 与第二写入 DomainError/SQLite cause 均可 errors.Is/As，validate仅第一/record仅第二，原 Outcome事实/旧源与状态保留；用现有负向入口证据确认绑定不符不借旧ID。无需穷举 target/schema/metadata矩阵或另造测试文件。

全程七字段 policy、准确 CycleUsage=8/lifetime累计/raw、原 F05七行、有效配置/完整原wire/ReadCurrentBundle旧源保持；新成功 Upsert仅一条（原 count trigger另增一次 total_changes），拒写零提交。原后半段真实4+4/7+7不同boot、策略/恢复/不可用、total_changes8/16/15、两record中间restore和Stop/Start11的证据保持，仅对应累计成功 running写数增加1。更改只补必要证明，不为了本片重复全量矩阵。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
git diff --check
```

PM 在 Worker fixed exact head 独立读 diff/真实调用和数据流，并在同一 exact product commit 独立执行该最小命令；模型、角色切换不导致重做完整历史验证。测试必须实际 PASS，不能以 SKIP/目录/摘要代替证明。

## 文档版本与正式生命周期

启动唯一入口 [docs/README](../../../README.md)→完整 [USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)/[DELIVERY](../../../core/DELIVERY.md)→[PM_INDEX](../../../routes/PM_INDEX.md) Worker route；通信/创建/收口按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 与 [GITHUB](../../../core/GITHUB.md)。当前 global 四文件已完整实读并原样集成 281fef2 源，received483/handled484；具体 work/HEAD/source blob 见 `/work/xui/.local/pm08-next-1751/global-launch-sync.json`。

Worker 从本冻结 commit 由 PM 在项目 `.worktrees/` 分配唯一 clean detached 树，实际 `gpt-6.1-sol/high`、danger-full-access/never、自有 capi HOME/CODEX_HOME 与 sudo。现场 HOME=/home/capi、CODEX_HOME=/home/capi/.codex，config/auth属capi且可读；提示的 config-auth路径不存在，沿既有实际环境，不修改认证或 daemon。首次 fresh 后 report 短 status，完成后 delivered 加 final；PM核取得版本、独立fixed验收/accept、自然 completed/error=null、精确归档和干净树回收。receipt/idle/timeout/turn完成/delivered/accepted互不替代。

只保全共享.local、c002锁、PM17六refs/old-stack.bundle、role-probe、四zcode heads/#1498/早期额度失败和其他归档树；不覆盖/强删。PM原assigned树产品收口后clean detached同步main保留给Supervisor再分配。本轮不新建Supervisor继任。

## Worker 实读与实现证据

尚未创建；由唯一正式 Worker 填写实际版本/实现及验证，PM验收和最终收口在领域 README/#41。

### WORKER-PM08-1751 实际交付证据（2026-10-01）

本人为 PM08-1751 直属唯一正式 Worker；唯一产品 PR 为 [#1754](https://github.com/wcyws/xui/pull/1754)。实际 thread `01a0f5bf-79b4-7b91-bc3b-d37036f2a3e3`、首次 turn `01a0f5bf-7a9d-7213-bcf5-f746531de548`，现场配置与 mailbox 核验为 `gpt-6.1-sol/high`、`danger-full-access/never`。HOME `/home/capi`、CODEX_HOME `/home/capi/.codex` 的 config/auth 属 capi 且可读，sudo 可用；沿原环境执行。仅使用 assigned detached 树 `/work/xui/.worktrees/pm08-n08-f06-target-failure-worker-1751`，初始 clean HEAD `d781cc5f9f4621540627c60f907177149ed52ff4` / tree `20b90936fe9889c4be0d34fbabed354f3f5f627c`，没有另建 Role、agent、branch 或 PR。

完整实际读唯一 README→USER_REQUIREMENTS→DELIVERY→PM_INDEX Worker route、CODEX_ROLE_WORKFLOW/GITHUB、本冻结 task；PM08 README 基本职责、当前领域合同和 #1751/#1746，PRODUCT 保存/Node 应用/两层限制/计数清零及 ARCHITECTURE 总体/Node owner/单配置/依赖。两份 2026-10-01 用户接续文件均完整实读。本片相邻 #1746、#1701、#1736 原完整合同与 #1182 单例语义完整实读，没有递归旧任务或取历史停令。正常 CSV 解析完整适用行及调用边，完整读对应 FUNCTION_CONTRACTS：N08-F06/F02/F07、N03-F04/F07/F08、N04-F10/F01/F02/F03/F05、N07-F03/F04、N06-F01/F05、N08-F03、N02-F09、C01-F23、C17-F09、C19-F01；核对真实 provider/caller、原生产入口测试和复用 producer 全链。

文档取版均在修改产品前 clean 实际集成。初始冻结已携带 global 源 `281fef2d647d935420df0c0dfdd67dd19e6d0362`，四文件实际工作/HEAD/source 一致。fetch 后完整读 README-only 源 `163589f8a8b5b634489d59b78bcc8f5218b7677b` 零上下文增量并 ff；README 三方 blob 为 `10e3e7c28d0ae604dc4eb9163acc3544a6d9a2ae`，正式 handled 回执 `pm08-1751-readme-launch`。随后 fetch，完整读 global 源 `fb85a7081dbbbad8ee97b2ee867067c3cd30e6c6` 的 STATUS/AFTER_READ_CONTINUATION 零上下文增量，ff PM 集成 commit `56bd38ef9c3dbdf9c763d7bef28eb48591554cf3`，正式 handled 回执 `pm08-1751-global-freeze`。最新四文件工作/HEAD/source 实际一致：

- STATUS：`641a08a104375a8f915b40fbbcb258021971864c`。
- AFTER_READ_CONTINUATION：`5dfe2df9ced3be75adf4aa17df4e668a8eb62a73`。
- USER_AFTER_READ_TAKEOVER：`7a1457ace060472adae1f6b782cbb65051a8c233`。
- archive/README：`e918fa40d13fe693de148e687cbfa1e5a3c2b5ee`。

实现前独立实际读 pinned Xray HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go` 73–108，1Panel HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx.go` 52–170 与 `nginx_utils.go` 241–260；仅 per-command safe.directory。采用检查先于启动、分段事实和原 cause；原收据/当前 confirmed/同 boot 才证明 unchanged，不引入忽略恢复写错、未确认旧进程、额外 restart fallback、锁或 cache。

产品仅两处必要逻辑：target 加入既有 unchanged gate，和 read 一样豁免当前零 manifest 的 Node/Core 比较，其他完整 gate 原样；公共 target validate 对新 Join 取第一原 application cause，顶层 Outcome/error 和第二写入 cause 保持。未取旧行、Previous 或错误 context 补请求身份。原一次执行/至多一次恢复、四候选、read/其他早期失败、两 record 与中间真实恢复逻辑原样；阶段成功不改变整体 err 非 nil 的 failed 结果。

只修改原 `TestApplyMatchedBundleProductionSummary`：真实 Controller revision/Bundle 与 Node DB/官方 Core/F05 链证明 target 无收据和错误 API 绑定为 unknown/空身份/零观察零写；原成功收据、连续无 mutation、同 confirmed/同 boot 转换为 unchanged/旧 running ID，但 manifest、请求及公共 NodeID/RevisionID/CoreType 全空。validate 仅原错→一次 record succeeded，整体仍 failed；实际新增 running UPDATE 一次（count trigger 另增一次 total_changes）。复用原 SQLite 拒写 trigger，完整 target DomainError/sentinel 和第二 Upsert DomainError/SQLite cause 均由 errors.Is/As 保留，validate/record 分别投影第一/第二 cause，拒写零提交。七字段 policy、CycleUsage=8/lifetime/raw、F05 七行、有效配置、完整 wire 和旧来源保持。原后半段 4+4/7+7 不同 boot、total_changes 8/16/15、两 record 中间 restore、Stop/Start 11 等断言保留，仅累计成功 running 写数加一。

必要命令实际执行于 `56bd38ef9c3dbdf9c763d7bef28eb48591554cf3` 上的这三文件 WIP；最终提交仅再追加本证据，不再改已测产品。命令：

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
git diff --check
```

测试 exit=0，1 PASS / 0 FAIL / 0 SKIP，包耗时 9.682 秒；完整日志 `/work/xui/.local/pm08-next-1751/worker-production-summary.log`。已测三个产品 blob：failure outcome `fb6c255b71c0d33d786eb91d6530a7e7ba4961e7`、public apply `51d66f482b14eeb706374659a54139a422d43713`、integration test `3ef1d9328c6609a94510a130c9fa79d00175f8be`。gofmt 和 diff 检查通过；冻结正文前缀与初始任务 blob `37681d8b859177940676038e2cfc4d6a0b0609f0` 完全一致，范围仅上述三文件和本证据尾部。原生产两文件逆去本片新增条件/投影后，与集成基线全文字节一致。

CompiledNode 为原受控 seed，Start 为原受控 shell harness 启动官方 Xray；该 PASS 不声称完整 compiler/systemd/Agent 验收。没有编辑 global/README、provider/shared/API/Agent/IPC/quota/state/migrations/catalog 或其他 deploy，没有新增业务删除或债；共享保全对象及其他树未改动。

正式 fresh/实现/验证状态已通过原 Role mailbox report。最终 clean exact commit/tree、测试与三方文档取版核验保存于 `/work/xui/.local/pm08-next-1751/worker-delivery.json` 并通过 delivered report 交 PM；PM 独立 fixed-head 验收、accept/merge/归档/树回收仍由 PM 执行，本证据不替代产品终验。
