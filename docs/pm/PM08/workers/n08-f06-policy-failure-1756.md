# N08-F06：收到的匹配策略拒绝后的真实 unchanged（#1756）

任务 [#1756](https://github.com/wcyws/xui/issues/1756)，领域 [tracking #41](https://github.com/wcyws/xui/issues/41)。本片只补 `InstallMatchedBundleConfig` 的 `Matched.FailurePhase=policy` 在检查前拒绝后的真实运行结果；当前实现已验证 target，但尚未调用 checker、写配置或应用策略。现有 Apply 直接消费该结果，签名及公共 wrapper 保持。

## 身份与实际基线

- integrating PM：`PM08-1756`，直属 SUPERVISOR；独占冻结、唯一 Worker、返修、独立验收、产品合并与 Worker 收口。
- PM assigned 原树：`/home/capi/.codex/worktrees/node-traffic/xui`；唯一产品分支 `codex/pm08-n08-f06-next-1756`，产品基线 `767aaa57bcdf9df21e6e91f3c6c7b4b62e9493b0`，初始 clean HEAD `519cc3f9a3274f243f438834840d4b21cff07836`。
- 唯一正式 Worker：`WORKER-PM08-1756`，parent `PM08-1756`；由 PM 从本冻结提交分配 clean detached `/work/xui/.worktrees/pm08-n08-f06-policy-failure-worker-1756`。actual model/effort 必须实核 `gpt-6.1-sol/high`、danger-full-access/never；不创建其他 Role 或替代树。
- 使用 capi 自有 `/home/capi` HOME、`/home/capi/.codex` CODEX_HOME，真实 config.toml/auth.json；只核所有权和可用性及 sudo root，不输出认证，不改 provider/daemon。正式工具与共享 DB 按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md)，Role 已 create 登记不重复 register；首 fresh 后向直接 PM `report --kind status`，received/handled/delivered/accepted/自然 final 分别记录事实。
- 已实际 ff 集成未合并 Supervisor global #1758 源 `c4fb7c5117a24fb7a37b5b91af7791b4d772ff40`，tree `8116407262b5642b31eee901df1c0214d8540149`；STATUS `cec5d215e2d7cfc92afd2f075acbabeb4c22d14c`、AFTER_TARGET `add50d82770a13b79e9df82956ca61541c4f99d9`、USER_AFTER_TARGET `688802d21aebecd83618f1a0f5fb48c79aa6e49d`、archive README `686596881bbfe3831d4ffdf58e33869eb99ce243`。仅原样携带，不改或合并 global PR；在途新文档由 PM 实际集成并核 Worker 取版，完成 Worker 不为后文档重启。

## 必须实际读取的唯一链

从实际 cwd 的 docs/README 开始，完整 USER_REQUIREMENTS/DELIVERY→PM_INDEX→PM08 README 基本职责及完整当前领域合同、本轮完整 AFTER_TARGET_CONTINUATION/USER_AFTER_TARGET_TAKEOVER和上一片 [#1751 唯一任务](n08-f06-target-failure-1751.md)。完整适用正常 CSV 行/对应 MD：N08-F06/F07/N07-F04及实际调用边；PRODUCT 中心保存与节点应用/两层限制/清零、ARCHITECTURE 总体/Node owner/单配置/依赖。

本片直接依赖 Previous 和原 record：完整读 [#1701](n08-f06-confirmed-unchanged-1701.md)、[#1736](n08-f06-record-stage-1736.md)，按本片 read/validate 的实际邻接完整读 [#1746](n08-f06-read-failure-1746.md)、[#1741](n08-f06-validate-stage-1741.md)。实读当前 FailureOutcome→RunningRecord→SourceRetention→PolicyCommit→Enforcement→InstallMatchedBundleConfig、ApplyMatchedBundle及原 ProductionSummary；直接 target/strict policy decoder/Running.Get-Upsert/production boot、真实 Controller revision/Bundle producer和 F01/F05 必要输入按调用补读，不递归其他 PM/旧会话。遵循 [GITHUB](../../../core/GITHUB.md)、[Role 工作流](../../../core/CODEX_ROLE_WORKFLOW.md)、[ZCODE](../../../core/ZCODE_COLLABORATION.md) 当前适用职责；旧名称保留，引用/blob 不代全文，长文按字节分批，任何截断补读。每次 functions.exec 总输出不超过6000。

普通技术先实读当前 Reference：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73–108`（按本片可补216–末尾），1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx.go:52–170`、`nginx_utils.go:241–260`；1Panel 只用 per-command safe.directory。采用检查/运行/保存/恢复各自事实和原 cause；不采用忽略恢复写错、未经确认旧进程、额外 restart fallback、锁/cache。实读路径/pin/采用与拒绝理由写末尾证据。无需普通技术审批。

## 冻结接口与转换

```go
InstallMatchedBundleWithFailureOutcome(context.Context, MatchedBundleFailureOutcomeInput) (MatchedBundleFailureOutcomeResult, error)
ApplyMatchedBundle(context.Context, MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
```

输入保持现有 `RunningRecord MatchedBundleRunningRecordInput`、`CurrentPolicy quota.FullTrafficPolicyReader` 和可选 `Previous *MatchedBundleRunningRecordResult`。输出保持完整原 `RunningRecord`、可选 `Recovery`/`FailureRecorded`、实际 `RuntimeState`/`RunningRevisionID`；公共结果仍是原 `Apply bundle.ApplyResult`、原 `Outcome` 及原 error。

仅把 **收到的策略解码/ValidateFull 拒绝** 的 `matched.FailurePhase == "policy"` 接入现有 unchanged 准入和早期零 manifest 比较豁免。`PolicyCommit.FailurePhase=policy` 的安装后策略提交错误已有恢复链，不在本片增量内。其余生产正文、public wrapper、provider及所有原成功/恢复/writer事实保持。

Previous 只能是此前 `err=nil` 的生产成功 RunningRecord 原样结果；caller 从成功到本次拒绝连续持同一独占窗口，无 Core/config mutation，同一库且同 boot。沿原 gate 全部核原成功 recorded/manifest/Install/F05 收据、当前 configured Core/API、生产 Running.Get 的 confirmed revision/Core/binary/config绑定和 production GetXrayBootID。缺收据或绑定/boot 不符仍 unknown/空运行 ID，零失败 writer；观察错按原 `unchanged-observe` Join 保应用与观察 cause。不把 Previous 当跨调用身份，不新增身份/锁/状态来源。

准入成立才返回 unchanged/旧运行 ID，并一次调用原 Running.Upsert 保存 `requested=""`、旧 running/Core 元数据、unchanged/failed。成功才 `FailureRecorded!=nil`；原策略拒绝 error 仍返回。原 matched 零 manifest、公共 NodeID/RevisionID/CoreType 和 requested 均保持空，禁止重读/借旧请求或成功收据补值。

真实 writer 错保已确认 unchanged/旧 ID、完整原 RunningRecord、`FailureRecorded=nil`，原应用 cause 为顶层 Join 第一项，`phase=unchanged-record`/DomainError/SQLite writer cause 为第二项，errors.As/Is 可达。不吞 cause，不为失败写入加恢复。公共 validate 已真实通过，保持 succeeded/空 Error/原空 revision Detail；随后只投影实际唯一 record，成功为 succeeded，拒写为 failed且 Error 仅原第二 writer 分支。无 check-config/apply-config/F05/apply-policy/restore 阶段；整体仅 err=nil 才 succeeded，本片仍 failed。

## 精确允许路径

Worker 只可修改以下三路径：

1. `internal/node/deploy/install_matched_bundle_failure_outcome.go`：上述两处 policy 条件增量。
2. `internal/node/deploy/apply_matched_bundle_integration_test.go`：仅既有 `TestApplyMatchedBundleProductionSummary` 内新增本片最小真实转换证明及必要累计写数断言。
3. 本任务文件 `docs/pm/PM08/workers/n08-f06-policy-failure-1756.md`：只在冻结标记后追加真实证据，冻结前缀保持。

PM 自己另维护 `docs/pm/PM08/README.md`。其他 provider/shared/API/Agent/IPC/quota/state/migrations/global/catalog 默认只读；实际跨 owner 缺口精确给 PM/SUPERVISOR，独立部分继续。原 read/target/validate/候选/restore/record/wrapper 不重做，不合包完整 Apply/全部失败/AgentIPC/日常 Coremaps/周期 F12，不重派#1604同题 Reviewer。无新业务删除/债授权，此前 F05 单项授权不扩大。原一次执行/至多一次恢复、全部 cause、七字段 policy/准确 CycleUsage/lifetime/raw/F05、双 record 中间真实 restore 保持；unknown/unavailable 不覆盖 confirmed 恢复选源。

## 最小独立证明

复用原 ProductionSummary 的真实 Controller migration/CreateRevision/BuildMatchedPolicyBundle→迁移 Node DB/完整七字段策略/准确 CycleUsage8/lifetime/raw/F01→官方 Xray26.7.28/5ca6f4b/真实 process-proc-API/Install/F05/source/成功 RunningRecord。CompiledNode seed和受控 Start 的证明范围不包含完整 compiler/生产 systemd/Agent。

从上述实际生产 Bundle 仅改变收到的 `node_quota_bytes` 为 JSON 字符串（例如 `"invalid-quota"`），保持 JSON/target/Core 合法；复用原 variant helper，验证仅该字段变化且完整错误链含 `*json.UnmarshalTypeError`。

- 无 Previous 和同原成功 Previous/API 错配：复用原 before-check 证明 unknown/空请求、仅 validate succeeded、零 Core 命令/观察/Node 写入/恢复，confirmed 旧行、完整策略、计数/raw/F05、有效文件/原始 wire/ReadCurrentBundle 选源保持。
- 同原成功收据/confirmed/同 boot：原成功到失败连续窗口，unchanged/旧 ID，零 manifest/三个公共请求字段/requested，原应用 type cause，validate succeeded→唯一真实 record succeeded、整体 failed；只有 Running.Get/boot 观察命令，各一次，原失败 Upsert 恰一次（count trigger 对 total_changes 贡献2）。
- 复用原真实 SQLite unchanged writer 拒写：零提交，已确认身份和完整 RunningRecord 保持，指针 nil；顶层两完整 cause、第一 policy type cause和第二 writer DomainError/SQLite，validate Error 空、record 只含第二分支；confirmed/source/policy/counter/raw/F05/文件保持。

只给以上新成功 UPDATE 调整原累计写数，其余原断言保持；原4+4/7+7不同 boot、total_changes8/16/15、Stop/Start11及 record→真实 restore→record必须仍成立。gofmt、完整基线 diff-check、允许路径/冻结前缀/本地引用检查。Worker 执行一次必要验证，PM 在 clean fixed HEAD 亲自独立执行同一最小命令，记录真实 exit、PASS/FAIL/SKIP、commit/tree和前后 clean，不追加全量矩阵/coverage/安全专项，不把 SKIP/mock/noop/阶段成功当完成。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

Worker 交付产品及任务证据 commit/tree/blobs、actual cwd/配置/读取版本、diff及真实测试结果给 PM，`report --kind delivered` 后自然 final；不自行合并、archive或回收树。PM 独立 accepted、维护领域 current/接口/caller边界、合并唯一产品、核自然 final后精确 archive并正常git worktree remove clean detached Worker，清唯一产品分支。原 PM 树收口后 clean detached 同步 main并保留给 Supervisor；共享.local/c002锁/PM17六refs/旧stack.bundle/role-probe/四Zcode heads/#1498/早期额度失败及其他归档树保全。

Zcode 自然回执：none（287无新 ReferenceID、288无适用 UI DTO、289无PM16 brief、292无PM15 formatter，Apply/限制执行禁投）；不为队列找活。catalog仅交授权全局 owner 精确 N08-F06/F07语义/证据建议，不越权改或宣称完整 Function/Agent 就绪。

<!-- PM08-1756 FROZEN CONTRACT END; append execution evidence only below -->

## Worker 实际执行证据
