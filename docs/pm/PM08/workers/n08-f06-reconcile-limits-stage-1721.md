# N08-F06 #1721 — 同次 F05 的 reconcile-limits 公共阶段

本片可交付行为：直接 Go caller 在现有 ApplyMatchedBundle 的 check-config/apply-config 之后，取得同次候选真实 F05 的 reconcile-limits 阶段，能区分安装失败、限制执行失败和限制已确认后的后续失败。
只交一个必要公共阶段；生产入口/一次原 FailureOutcome 保持。完整其余阶段、真实 consumer、ApplyBundle(path)、其他失败身份/记录与 Agent/IPC/周期仍由 PM08/原 owner 接续。

## 指派与启动

- 直属 PM08-1721（thread `01a0f272-45e0-77c0-8d52-ff2dc1cc400d`），Issue [#1721](https://github.com/wcyws/xui/issues/1721)，[tracking #41](https://github.com/wcyws/xui/issues/41)。
- 唯一产品分支 `codex/pm08-n08-f06-next-1721` 位于 PM 原 assigned `/home/capi/.codex/worktrees/node-traffic/xui`；Worker 提交返回 PM，不另建产品分支或 PR。
- PM 分配 Worker clean detached `/work/xui/.worktrees/pm08-n08-f06-reconcile-limits-worker-1721`。冻结基线为本任务首次提交（PM 启动提示给出完整 SHA）；本文件必须在该 HEAD。产品基线 `b8e3e5d1b81691d7cfe157e25122c8f61b1f22cf`。
- 本人消息箱 `WORKER-PM08-1721` / 上级 `PM08-1721`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；操作按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)连接/通信/收口章节。报告不启动父 turn。
- Worker 显式 `gpt-6.1-sol/high`、danger-full-access/never，核实际 App Server/turn_context、cwd/detached/HEAD、capi 自有 HOME/CODEX_HOME/config.toml/auth.json 及 sudo root。不改 provider/daemon，不使用辅助 agent；PM 独占指导/验收/合并/归档。

## 必读范围与直接链

先完整读 assigned [docs/README](../../../README.md)唯一链、USER_REQUIREMENTS/DELIVERY，再将本文件作为 Worker route。
PM08 README 当前领域合同、本片状态、直接前片 #1716；PRODUCT 的中心保存与节点应用/两层流量与限制/清零；ARCHITECTURE 总体框架/Node owner/单一配置生成路径/依赖方向。
正常 CSV 读取与完整 FUNCTION_CONTRACTS：N08-F06、N08-F07、N07-F04、直接 N06-F05/N06-F01；共享 bundle StageResult/ApplyResult。
只按问题展开，不递归全部 PM/历史；Worker 不读/管理/等待 Zcode。

真实链：持久 Controller revision/BuildMatchedPolicyBundle → 同次收到 Bundle/Node 目标/完整七字段策略/准确 CycleUsage/显式 now → F01 → Install 的检查/Stop/唯一文件/Start → F05 → 匹配策略提交/原 wire/成功运行记录 → FailureOutcome 必要的一次恢复 → 现有 ApplyMatchedBundle 公共结果。
当前 ApplyMatchedBundle caller 仅直接集成测试；本片让现有公共结果真实消费已发生 F05 报告，不冒称生产 Agent/IPC 或整链已交。
实读 `apply_matched_bundle.go`、`install_matched_bundle_enforcement.go`、`install_matched_bundle_policy_commit.go`、上层 RunningRecord/SourceRetention/FailureOutcome、直接 F05 及现有 integration harness；恢复选择/provider 仅按必需事实读取。

## 冻结输入输出与阶段

签名保持 `ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)`；原 input 包含同库 Running/Policy/Counter/Reports/StateDBPath、实际 Core/API/Node/时间及 caller 独占窗口。
原 `MatchedBundleApplyResult{Apply bundle.ApplyResult, Outcome MatchedBundleFailureOutcomeResult}` 和原 error 原样返回，不新增参数或状态。

1. 原 FailureOutcome 一次，原 check-config/apply-config 的规则、顺序、Detail 和 Error 保持。未检查/检查拒绝/安装失败不造 reconcile-limits。
2. 只取 `outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement` 的候选同次 ApplyReport。F05 入函数立即设置 RevisionID；它非空就是实际调用标记，早期 F05 错也不能漏报；不以正 PID、持久行或 Recovery 伪造调用。
3. 有该报告才在原两个阶段之后追加恰一个 `bundle.StageReconcileLimits`。原报告 `Complete=true` 才 succeeded；实际 F05 错时 `PolicyCommit.FailurePhase=enforcement`、Complete=false，阶段 failed。
4. failed 的 Error 只取本次原 application 错误分支：普通原 err 或现有 FailureOutcome 顶层 errors.Join 第一项，保原阶段包装及 F05 内全部 cause。不得用恢复/观察/failed-record 的错误替代，不解析错误字符串或递归剥包装。函数仍返回原 err/Outcome/全部 Join causes。
5. Detail 只为原报告摘要：`revision_id` 原 Report.RevisionID，`complete` 原 bool，`action_count` = len(Report.Actions)，`recorded_count` = len(Report.Recorded)；只有原 CoreBootID 非空才带 `core_boot_id`。不输出认证、完整配置/策略、完整 actions/records；这些原事实保在 Outcome。
6. 后续 policy/source/record/恢复失败不反写已完成的候选 reconcile-limits；恢复 F05 不追加为候选阶段，也不能覆盖候选 report/revision/boot/计数。阶段 succeeded 只说明同次 F05 已确认，仍须读取整体 Status/RuntimeState/RunningRevisionID 与原 Outcome/error；不证明候选最终仍运行。

## 保持边界与允许路径

Worker 只写：
- `internal/node/deploy/apply_matched_bundle.go`
- `internal/node/deploy/apply_matched_bundle_integration_test.go`（直接必要验证）
- 本任务 `docs/pm/PM08/workers/n08-f06-reconcile-limits-stage-1721.md` 的实施/验证证据

PM 另维护 `docs/pm/PM08/README.md`。其余 deploy provider、quota/state/共享 contracts/schema/migration/go.mod、Agent/IPC/周期、global/catalog 默认只读；必要扩路先给原因/owner/精确路径，不自行改写。
保原一次 FailureOutcome/两公共阶段、Outcome/error/全部 cause/metadata/整体 Status、完整七字段策略/准确 CycleUsage/累计/raw/F05/一次恢复。
Previous 仅此前 err=nil 生产成功原样收据、从成功到本次检查拒绝连续同一独占窗口、无其间 Core/config mutation、同 boot；不是跨调用身份。新增 mutation 前结束它的使用。
unknown/unavailable 不补旧 ID、不覆盖 confirmed 恢复选源；前期无 manifest 的字段空是已知边界。无新增业务删除或技术债授权；已交 F05 单项不重做。

## 最小完成证明

复用 `TestApplyMatchedBundleProductionSummary` 真实持久 Controller revision/Bundle → 迁移 Node DB/七字段策略/准确 CycleUsage=8、累计/raw/F01/官方 Core/F05。
只补本阶段必要断言和一次真实 F05 部分失败，不重做旧矩阵：
- 原成功链三个阶段，reconcile-limits 对应候选真实完整报告；原安装/检查前错没有第三阶段。
- 新增一次真实 enforcement_states SQLite 写入拒绝，在此前真实 F16 写入后失败，保已提交部分 Report、原 SQLite cause 与 F05 包装；现有一次恢复/恢复错误由原链决定。Error 精确等于原 application 分支，候选和 Recovery 不混。
- 复用既有成功 F05 后的真实 running writer 失败与旧源恢复，第三阶段仍 succeeded；原 Outcome/全部原因、实际动作/写数不多执行。
- 原早期缺 manifest/检查拒绝/两 Start 失败边界保持；关闭重开 Node DB 后完整策略、周期/累计/raw、confirmed 旧源和原 wire/认证/原 F05 行保持。

运行：
```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```
用 gofmt/diff-check 及任务引用检查。受控 Start 隔离宿主，不称生产 systemd/Agent；核心转换已证且无新具体问题即交付，不扩全量测试、输入穷举或 fallback。

## Reference 与文档责任

实际共享参考根：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73–108`（测试通过与 server.Start 分开）、`app/proxyman/command/command.go:125–148`（实际 HandlerService 用户读取/真实 cause）；1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx.go:132–170`、`nginx_utils.go:241–260`（单配置检查/运行动作分开）。
采用单配置、检查/运行/限制确认各自真实结果与原错误；不采用忽略恢复写错、未经确认旧进程、全局锁/cache、热失败 restart fallback。不复制外部业务或增加依赖；普通实现细节按 Reference/当前链自主决定。

本任务已含 Supervisor 尚未合并的四 global 启动文档 `3dac077b`，以及接续增量源/实际集成 `a8199c733a649a2bc027e2d2072fc1873219ae82`。接续实际 blob `400ac598052642c250bc882f6aa1c02fba09d04f`，其余三 blob/实际阅读范围在 PM README/首次证据；文档取得不能冒称全文，Worker 在启动报告明确实际范围。
新版本通知在继续依赖前 fetch/read/实际集成并 ack 精确源 SHA/本树集成 SHA/blob，PM 核实；不得改全局文档或建副本。实施证据只记必要实际命令/结果/commit/tree/blob，跨路径 catalog/current 建议给 PM；领域索引由 PM 收口。
真实 ownership/关键产品冲突暂停冲突部分沿 Worker→PM08-1721→Supervisor，其余独立推进；多轮通信/范围变化按 DELIVERY 决策边界自查并原位纠正。
共享 `.local/c002`/PM17保全 refs、旧 stack/bundle/role-probe、四 Zcode heads/#1498与更早额度失败保持。无额外历史全文或待裁决事项。

## Worker 实施证据

由唯一 Worker 交付时填实际启动/文档取得、采用 Reference、修改链、定向结果及遗留；随后 delivered + 自然 final，PM 独立固定头验收与产品合并/精确归档/干净树回收。预检/turn 结束不代表交付完成。

2026-10-01，唯一 `WORKER-PM08-1721` 沿原 thread `01a0f27a-797c-73e2-a3de-16b65099d053` 完成本片。首次 clean detached HEAD `66ed6e6d1bf0d7db03f080f428a4b472bda49658`、任务 blob `8fa8b9c9c600e8e6d860f5d010250da8d8f2dc18`；首 turn 额度中断后保留原树，恢复 turn `01a0f4da-9be4-7482-ba5d-d86b4681f605` 的 App Server/turn_context 双核 `gpt-6.1-sol/high`、danger-full-access/never、实际 assigned cwd。capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`、config/auth 可读、`sudo -n id -u` 为0；未改 provider/daemon。

实读范围：唯一启动链全文、任务全文、PM08 当前领域/本片/直接 #1716、PRODUCT 中心保存与节点应用/两层限制/清零、ARCHITECTURE 总体/Node owner/单配置/依赖方向；正常 CSV 解析五个指定 Function 的完整字段及直接调用边、完整适用 FUNCTION_CONTRACTS、共享 Bundle/StageResult/ApplyResult。真实源码读取 ApplyMatchedBundle、MatchedInstall/Enforcement/PolicyCommit/SourceRetention/RunningRecord/FailureOutcome、RestoreConfirmedConfig/InstallEffectiveConfig、F01/F05/F16、直接持久 revision/Bundle producer 与受控 Start harness。其他历史、全部 PM、Zcode 未展开。

启动四 global 仅核 blob，不冒称全文：STATUS `3b8d7fd2cca5a55ec92ed3be00c668c58f133c23`、接续 `400ac598052642c250bc882f6aa1c02fba09d04f`、原文 `669aa578f0158417115d48909d55cfcc49587f8e`、archive 索引 `6abd9db3b91f874cec78417cd65e96efc116c585`。各通知增量均 fetch/read 后按 owner 纯文档提交原样集成并精确 ack：README 源 `bbf3dfa04c71d97b3dc66009c32dcec812de8a87` → `ff2cdb7fce863eb446a2ba9a6669962a98f93b7f`（handled434）；global 源 `97d4aa7e317a58a300835875e5f261d973f128da` → `03f233fd8eb7def5cb2285fe5df16f8b82eb0ae3`、源 `1c1c1a64139ecf4ccdb4e42e151e4d9c47b06e32` → `5e5318e13e6dbf8e0d7f904319c4d37d7117325c`（handled435）；README 源 `59ba2582d72692222d129875f77a04521d0e5a13` → `6e29739fd7b200f6334ab3da2408e253e4ad6768`（handled436）。最终 README/STATUS/接续/原文 blob 分别 `5c7ff2791cc31cb5ad3a2a523705a92322c0c434` / `ff12f7d6f6f9b9d2739643cde1ca681d3506851b` / `a3d48e59ec41921859d0a72ee7af23730cfb6bd8` / `077621af41604c75d58e0b07f150b5f1a1e91cde`；未自行编辑 global/README。

实际核并读取上述 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 与 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 四处 Reference 源码；1Panel ownership 检查仅使用本次 `git -c safe.directory=...`，不改全局配置。采用单配置、检查/运行/限制各自确认及原 cause；不采用忽略恢复写错、未经确认旧进程、锁/cache/restart fallback。实现仅在原一次 FailureOutcome 返回后读取候选 Report 并追加公共阶段；原签名、两阶段、Outcome/error、恢复及所有 provider 保持。

最小验证于08:28完成：上述任务给定 `XRAY_BINARY=... go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v`，**1 PASS / 0 FAIL / 0 SKIP，6.180s**（测试本体6.17s）。同一真实持久 Controller revision/Bundle、迁移 Node DB、完整七字段策略、准确 CycleUsage=8、累计/raw、F01、官方 Xray 26.7.28/5ca6f4b、F05 链证明：

- 成功返回 check-config/apply-config/reconcile-limits 三阶段；候选 F05 Complete/原 revision/boot、0动作与7条写入对应阶段 Detail。
- 一次真实 SQLite inbound 拒写发生在4条 client F16 提交之后；候选与原一次恢复各保4条已提交报告、不同真实 boot，`total_changes` 差为8。顶层 Join 的候选/恢复两 cause 均保留，阶段 Error 精确等于第一 application 原分支，含 F05 包装与 SQLite cause；整体 unknown/空运行 ID，旧确认行/选源保持、零新 running/source 写入。
- 复用后续真实 applied writer 拒写与一次旧源恢复：候选 F05 仍 Complete/7条，reconcile-limits succeeded；原应用错、restored/旧ID、恢复报告与准确动作/命令/写数保持。缺 Bundle、checker 未启动/exit23拒绝、候选/恢复 Start 双失败均无第三阶段。
- 关闭重开 Node DB 后 current 完整策略、准确周期/累计/raw、原7条 F05、confirmed 旧行与完整原 wire/认证对象保持；受控 Start 隔离宿主，不代表生产 systemd/Agent。

`gofmt`、`git diff --check` 与本任务本地引用检查通过。多轮通知和收口自查仍为三个实施允许路径，无新业务删除、技术债、共享合同/依赖或状态 owner。提交/tree/三个实际 blob 随 delivered 报告供 PM 固定核验。跨权限建议：PM 在 README及 catalog N08-F06 的 responsibility/output/debug/test 补本片公共阶段事实，输入与调用边不变；完整其他阶段、真实 consumer、ApplyBundle(path)、其余失败身份/记录与 Agent/IPC/周期仍由原 owner 后继，Worker 不自行验收/合并/归档。
