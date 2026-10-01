# N08-F06 #1741：同次目标校验公开阶段

PM08-1741 直属 SUPERVISOR；任务 [#1741](https://github.com/wcyws/xui/issues/1741)，[tracking #41](https://github.com/wcyws/xui/issues/41)，唯一产品分支 `codex/pm08-n08-f06-next-1741`。正式 Worker `WORKER-PM08-1741` 的唯一直接上级为 PM08-1741。

## 冻结合同

本片只给既有 `ApplyMatchedBundle` 增加同次 `ValidateBundleTarget` 的公开 `validate` 阶段。它是现有内部调用事实到 PM07 共享 ApplyResult 的最薄投影，不重复四候选阶段、restore、record 或完整 Apply。实际 public caller 仍只有 `apply_matched_bundle_integration_test.go`；内部生产调用链真实存在，公共调用接入仍由 PM08 后继完成。

签名保持 `ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)`；输入仍为 caller-owned `RunningRecord`/`CurrentPolicy`/可选原样 `Previous`。输出仍为 `{Apply bundle.ApplyResult, Outcome MatchedBundleFailureOutcomeResult}` 和原 error。一次 `InstallMatchedBundleWithFailureOutcome`、原 Outcome 的每个事实和 cause 原样保持；只增加 `Apply.Stages` 投影，不改变 provider、shared 或执行次数。

真实链为 ApplyMatchedBundle → FailureOutcome → RunningRecord → SourceRetention → PolicyCommit → Enforcement → InstallMatchedBundleConfig。最后一层读同一接收 wire、decode 后先调 `BundleTargetValidator.ValidateBundleTarget(manifest)`，其 `core.MetaRepository.GetMeta(NodeIDMetaKey)` 只读同一已迁移 Node DB；通过后才校 input/完整七字段策略、以收到的候选值/准确 CycleUsage/显式 Now 调 F01，再进入 Install/F05/策略/原始源/记录。恢复仍从 confirmed 单例选择完整原始来源，沿当前持久七字段策略/准确 CycleUsage 重新安装并施加 F05。

取同次 `outcome.RunningRecord.SourceRetention.PolicyCommit.Matched`，按现有结果决定：

| 原 matched 事实 | validate |
|---|---|
| `FailurePhase == "target"` | failed；Error 为这次原 application error 的完整 `Error()`，不改 cause |
| `FailurePhase` 为 `input`、`policy`、`evaluate`、`install`，或 retained `Manifest.RevisionID != ""` | succeeded；Error 空；后续失败不反写 |
| `read`，或外层前置拒绝留下空 matched（无 manifest/上述标记） | 不造 validate |

每次实际校验最多一个 validate，置于现有候选阶段之前；随后原 check-config/apply-config/reconcile-limits/apply-policy、候选 record/restore/失败结果 record 的内容和相对顺序保持。Detail 恰一个 `revision_id`，只取 retained `matched.Manifest.RevisionID`，允许空字符串。早期校验拒绝或通过后的 input/policy/evaluate 失败未保留 manifest，公共 NodeID/RevisionID/CoreType 和该 Detail 仍空；不重读请求、解析错误字符串、借 Previous/旧行或 DomainError Context 补 ID。现有 checker 未调用时仍不造 check-config；有真实 validate 时 Stages 可以只有 validate。无校验也无其他实际阶段才保持 nil。

仅整体原 `err == nil` 才 `Apply.Status=succeeded`；validate/check/install/F05/policy/record 的 succeeded 各证自己的真实阶段，不表示候选最终运行或整体成功。错误返回/所有 Join 的原完整 causes、metadata、运行 ID/RuntimeState、各 record 指针的实际持久语义、两个 writer 错误和中间 restore 均保持。

硬边界：原 FailureOutcome 一次、恢复至多一次；Previous 只接此前 `err=nil` 的生产 RunningRecord 原样成功收据，caller 从成功到这次检查拒绝持续持同一独占窗口，无其间 Core/config mutation，且同 boot；不能成为跨调用身份。unknown/unavailable 不借旧行补 ID，不覆盖 confirmed 恢复选源。策略七字段、CycleUsage、lifetime 累计/raw/F05、单配置生成与 PM07/PM10/PM09 owner 保持。

## 允许路径与分工

Worker 仅可改：

- `internal/node/deploy/apply_matched_bundle.go`
- `internal/node/deploy/apply_matched_bundle_integration_test.go`
- 本任务 `docs/pm/PM08/workers/n08-f06-validate-stage-1741.md`，仅在冻结合同之后追加真实 fresh/取版/实现/验证/交付证据，不改冻结前缀。

PM 另可维护 `docs/pm/PM08/README.md`、GitHub 本任务/唯一产品 PR/tracking，以及 `.local/pm08-next-1741` 可复现证据。其他 provider/shared/API/Agent/IPC/quota/state/migrations/go.mod、其他 PM、global/catalog 均只读。无新业务删除授权或债。普通技术实读 Reference 自主选择；真正跨路径/ownership/产品冲突沿 Worker→PM08-1741→SUPERVISOR，独立工作继续。PM 单独 fixed 产品验收、返修、合并与 Worker 自然结束/精确归档/干净工作树回收，不上交产品终验。

## 足够完成的证明

只沿现有 `TestApplyMatchedBundleProductionSummary`，使用它已有 production Controller migration/CreateRevision/BuildMatchedPolicyBundle、同一真实 Node DB、完整 policy、CycleUsage=8/lifetime/raw、F01、官方 Xray 和 F05。现有成功/真实 check 拒绝/unchanged 写错/F05 部分失败/policy 写错/restored/双 writer/双 Start 场景只补 validate 断言和必要索引；原 Cause、两次 record 和中间 restore、confirmed 旧 wire、七字段/计数/raw/F05 与运行命令次数证明保持。

只增加必要的前段区别，复用现有产物与 helper：生产 Bundle 的目标 NodeID 与真实 Meta 不同，得到 target/failed validate/原 `ErrBundleTargetMismatch`；正确目标但显式 Now 为零，得到 input/succeeded validate/整体失败；外层 Running=nil 和原 missing file 均无 validate。前段例须证未进入 checker/Stop/Start/F05/写入/恢复、早期请求字段与 Detail 空、confirmed 源和有效文件保持。不要另建低概率矩阵、伪造阶段结果、扩大场景或重复全旧矩阵。CompiledNode 是 seeded，Start 是受控 shim，不称完整 compiler/生产 systemd/Agent。

必要命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v`。Worker 在提交产品前亲自运行并记真实 head/结果；PM 在独立 fixed head 亲自运行同一命令，记录执行前后 clean/head、产品→fixed→final commit/tree/必要 blob。另核 gofmt、diff-check、精确 allowlist、冻结前缀及本地任务引用；证据足够且无新具体问题即收口。

## 实读范围与 Reference

启动仍只从 [docs/README](../../../README.md) 唯一链完整 USER_REQUIREMENTS/DELIVERY→Worker route→本任务和 [领域 README](../README.md) current/接口。按动作完整 GITHUB、CODEX_ROLE_WORKFLOW 创建/通信/收口。PRODUCT 54–80 的中心保存/节点应用、两层限制与计数清零；ARCHITECTURE 7–27 总体、71–106 Node owner/单配置、158–185 依赖方向；active catalog 正常 CSV 和 FUNCTION_CONTRACTS 的完整 N08-F06/F07/N07-F04/N08-F02/N03-F04/N03-F07/F08/N06-F01/F05 及本片实际 shared/provider/caller。仅直接前片 [#1736](n08-f06-record-stage-1736.md) 解释记录顺序与 cause，其他历史不展开。STATUS 只 current/主链缺口/保全；两份 2026-10-01 AFTER_RECORD_CONTINUATION 与 USER_AFTER_RECORD_TAKEOVER 全文及 current #1741/#41/#1736/#1739，archive 索引只本轮入口/维护。先测字节分批；每次 functions.exec 输出≤6000，截断定向补读，blob 不代全文。

按 REFERENCES/manifest 实核 `/work/xui/reference_projects/Xray-core` `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73–108`（检查通过在 Start 之前，实际运行另外返回其错误）；`/work/xui/reference_projects/1panel-20260912` `e7ef35740ccd5ea026e091ee15168a2ba35ab923` 的 `agent/app/service/nginx.go:132–170` 和 `nginx_utils.go:241–260`，1Panel 仅 per-command safe.directory。采用单配置及校验/运行/保存/恢复各自事实与原 cause；拒绝忽略恢复写错、未经确认旧进程、热失败 restart fallback、锁/cache。额外细节按本片直接需求补查，不继承旧结论。

## 启动与版本

PM 原 assigned `/home/capi/.codex/worktrees/node-traffic/xui` 初 clean `f631c027b0eada0a969399df880187375dcef86a`，产品基线 `de5627288a5c0c250eb8652070471c6f51596ab7`；已完整实读启动指定四 global 范围并核工作/HEAD/source。纯文档源 `1113097c56479976f79336cc7ef51381aa1b7ed9` 已实读增量/原树 ff；四 blob：STATUS `718e5fafe56bd0b8ccd7a11443f0dd293fa7a105`，archive/README `568e16d86810033af9de06703412419bcbb84dcf`，AFTER_RECORD_CONTINUATION `1772b8f515ca25306f9542354894e6a859dd5298`，USER_AFTER_RECORD_TAKEOVER `94805bfbc8a039f46bd06ee74083220c1971c05c`。未合并 global #1743 原样携带，不改/合并它。Worker 从含该版的冻结提交、PM 分配的 `/work/xui/.worktrees/pm08-n08-f06-validate-worker-1741` clean detached 启动，冻结 SHA 在创建提示/回执补；实际要求 gpt-6.1-sol/high、danger-full-access/never、capi 自有 HOME=/home/capi/CODEX_HOME=/home/capi/.codex/config/auth/sudo root，不改 provider/daemon。PM 实际 gpt-6.1-sol/max；56直属历史 Role 已 accepted，只有本任务新 Worker，不唤醒旧 Role。

本人/上级消息箱 WORKER-PM08-1741/PM08-1741；唯一入口 `/work/xui/tools/role-mailbox/role-mailbox --db /work/xui/.local/role-mailbox/state.sqlite3`，按 CODEX_ROLE_WORKFLOW 通信。首次核 fresh、实际配置和取版后向 PM report 状态；新文档先完整 fetch/read/集成并 ack 原通知 ID，PM 现场核版本。report 只进父 inbox，不启动父 turn。received/handled/delivered/accepted/自然 completed/error=null/final 是不同事实；完成后 report delivered（commit/tree/命令/局限/证据）并正常 final。Worker 不自行归档/回收、不管理 README/tracking/Zcode。PM 验收后核自然 final，再精确归档。

保留 c002/锁、PM17 六 refs/旧 stack-bundle、role-probe、四指定 heads/#1498/早期额度失败；不占用旧 main attached 归档树、不强删 native 树。后继仍为其他必要阶段/真实 consumer/完整 ApplyBundle、其他必要失败身份与记录、Agent/IPC/周期 F12/日常 Coremaps，归 PM08。公共阶段不是完整 Apply 完成证明。

---

## 本次实际证据（仅追加）

