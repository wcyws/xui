# N08-F06：公开同次实际 apply-config 阶段

Owner `PM08-1716` 直属 `SUPERVISOR`；唯一正式 `WORKER-PM08-1716` 直属 PM08。
Issue [#1716](https://github.com/wcyws/xui/issues/1716)，tracking [#41](https://github.com/wcyws/xui/issues/41)，
唯一产品分支 `codex/pm08-n08-f06-stages-1716`。PM 独占固定头验收、产品合并与 Worker 收口。

## 本片结果与后继

现有 `ApplyMatchedBundle` 只公开本次候选 check-config。真实安装链在检查通过后已经执行
Stop → 核零 PID → 替换唯一有效文件 → Start，但直接 Go caller 尚不能从共享 Stages 取得这段动作的结果。
本片仅给同一入口追加一个 `bundle.StageApplyConfig`；不叠 wrapper，不重做已交检查或改动安装/恢复行为。

这一阶段只表达本次候选安装，成功不等于整个 Apply 成功或候选仍在运行。之后的 F05、policy、source、record
或恢复错误不能反写本阶段；恢复的旧候选、Stop/Start 不混入本次阶段。后继 PM08 接续其他必要阶段、
实际 consumer / N02-F09、完整 ApplyBundle(path)、其他失败身份/记录及 Agent/IPC；周期 F12 仍由相应 owner 接续。
当前入口只有测试 caller，不宣称生产 Agent/IPC 或用户 Push 已闭合。

## 分配、版本与职责

- PM assigned 原树 `/home/capi/.codex/worktrees/node-traffic/xui`，启动 `7602f89632e1466c6d9af269b9d38cdd74d37354`，
  已 clean ff 取得 Supervisor 纯 global `c7713f34f952bc87de596cd7a50ef8dffff4b52f`；origin/main 产品基线
  `97dc3b36341c7a990d85855d51a2f346e2e261a2`。原 PM 树收口后 clean detached 保留，不改名、另建替代树或删除。
- PM thread `01a0f24f-bd47-7762-8009-9e3ad5ae2f0b` / turn `01a0f24f-be1e-7281-bf45-17459739fe5f`，
  实际 `gpt-6.1-sol/max`、danger-full-access/never。
- Worker assigned `/work/xui/.worktrees/pm08-n08-f06-apply-config-worker-1716`，由 PM 从本合同发布提交分配 clean detached；
  exact 冻结 commit 由创建提示给出，不另建产品分支/PR。实际 thread/turn 由 PM 在 README 核实记录。
- Worker `gpt-6.1-sol/high`、danger-full-access/never，capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex`，
  实际 `/home/capi/.codex/config.toml`、`auth.json`；不改 provider/daemon。
- 消息箱本人/上级 `WORKER-PM08-1716` / `PM08-1716`，共享 `/work/xui/.local/role-mailbox/state.sqlite3`。
  只用 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 的正式工具，首次 fresh 后 report 实际
  配置、cwd/detached/HEAD、合同及文档取得、Reference 阅读范围；不启动父任务 turn。

## 完整适用合同与冻结接口

启动沿 [docs/README](../../../README.md) 唯一链，完整 USER_REQUIREMENTS / DELIVERY，然后本文件作为 Worker route。
实读 PM08 README 当前领域合同和本片状态；[PRODUCT](../../../core/PRODUCT.md) 的产品定义、中心保存与节点应用、
两层流量与限制、清零；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体框架、Node 组织、单配置及依赖方向。
通过 [catalog](../../../catalog/README.md) 正常 CSV / 完整 FUNCTION_CONTRACTS 读 N08-F06、N08-F07、N07-F04，
核实际直接 provider/caller 和共享 StageName/StageResult/ApplyResult。其他合同只按实际需要补取，不递归历史/其他 PM。

签名和数据流保持：

```go
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
// MatchedBundleApplyResult{Apply bundle.ApplyResult, Outcome MatchedBundleFailureOutcomeResult}
```

输入保持既有 RunningRecord→SourceRetention→PolicyCommit→Enforcement→Install、CurrentPolicy、可选 Previous，
全部真实同库依赖及 caller 独占窗口不变。本片不增加参数、provider、状态字段、持久结果或执行动作。

消费一次原 `InstallMatchedBundleWithFailureOutcome` 返回的
`matched := outcome.RunningRecord.SourceRetention.PolicyCommit.Matched`、`install := matched.Install`：

| 同次实际结果 | Stages 中新增结果 |
|---|---|
| Check.RevisionID 空，或检查未启动 / 非零退出 | 无 apply-config；原 check-config / nil 语义逐项保持 |
| Check.RevisionID 非空且 Started、ExitCode=0；matched.FailurePhase="install" | 在原 check-config 后追加恰一个 failed apply-config |
| 同样检查通过，matched.FailurePhase 不为 install | 追加恰一个 succeeded apply-config，即使后续 F05/policy/source/record/恢复返回错误 |

这是实际代码的边界：InstallEffectiveConfig 检查无错后直接调用 Stop，后续 stop/install/start 错由
InstallMatchedBundleConfig 标记 `FailurePhase="install"`；它无错才进入 F05。不得仅凭正 PID、ConfigReplaced
或整体 error 推导安装成功，也不按错误字符串猜阶段。

Detail 固定为 `revision_id`（原样 install.RevisionID）、`config_replaced`（原样 bool 的 true/false）。
仅 `install.RebuiltStatus.PID > 0` 时加 `rebuilt_pid`（原始正值十进制）；这是 provider 返回的快照，单独不证明 Start
无错或限制已执行。零值不伪造已停止、已启动或缺失状态。原 StopStatus 和完整 RebuiltStatus 留在 Outcome。

failed 阶段 Error 为原本次 application 错误分支的 `Error()`：现有 FailureOutcome 出错且需要 Join 时，
`errors.Join` 的第一项始终是原 RunningRecord application 错误；取这一原分支，普通未 Join 错直接使用。
不要取恢复/观察/writer 分支替代、不拼新 cause、不解析字符串或递归剥去阶段包装。成功阶段 Error 空。
原返回 error、其所有 Join causes 和 Outcome 保持原样；本片提取只服务公共阶段文本。

既有 check-config 的 Detail/Error/Started/exit 规则保持。metadata、RunningRevisionID/RuntimeState 与整体 Status
沿原结果，仅原 err=nil 才整体 succeeded。Previous 仅此前 err=nil 的生产成功收据原样值；从该成功动作到本次拒绝
连续同一独占窗口、无 Core/config mutation、同 boot，不是跨调用身份或缓存。unknown/unavailable 不借旧行补 ID，
也不覆盖供 ReadCurrentBundle 选完整原始恢复源的旧 confirmed 行。当前完整七字段策略、准确 CycleUsage/累计/raw、
原 F05 报告、既有一次恢复/restored 失败写入与不可用观察全部保持；早期无 manifest 请求字段仍空。

真实链：持久 Controller revision / BuildMatchedPolicyBundle → 迁移 Node DB / 同次完整策略 / 准确 Counter / F01 →
InstallEffectiveConfig 的检查/Stop/rename/Start → F05/policy/source/running record → 原 FailureOutcome（必要一次恢复）→
本入口投影共享 apply-config。Node 生产包不依赖 Controller；Controller producer 仅由现有验证 harness 消费。

## 允许路径与文档责任

Worker 只改：

- `internal/node/deploy/apply_matched_bundle.go`
- `internal/node/deploy/apply_matched_bundle_integration_test.go` 的直接必要验证
- 本任务文件的实施/验证证据

PM 另改 `docs/pm/PM08/README.md` 的合同、本片状态及任务索引。其他 deploy 生产函数及 xray/quota/state/slots、
共享 bundle/command、schema/migration、go.mod、Agent/IPC、周期和 global/catalog 默认只读。
无新业务删除授权、无新增债。普通技术按 Reference 自主择优，确需扩路先报实际原因/owner/精确路径；
仅新 ownership/关键产品冲突沿 Worker→PM→Supervisor，不重派 #1604 同题 Reviewer。

任务与 README 互链；文档一经发布即给仍未完成 Worker 精确路径/commit，Worker fetch/read/原样集成后回执实际
commit/blob，由 PM 核；已交自然结束 Worker 不为最后 README 再唤醒。跨权限 catalog 建议由 PM 交 Supervisor。
共享 .local/c002 锁、PM17 六 refs/旧 stack/bundle/role-probe、四 zcode heads/#1498、更早额度失败和其他归档 native 树保全。
Worker 不读、管理或等待 Zcode。

## Reference 实读

PM 已按固定 commit 实读以下源码；Worker 仍需在本片实际精读并回报：

- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，
  `/work/xui/reference_projects/Xray-core/main/run.go:73–108`：构造失败 exit23，test 构造通过 exit0；真实 server.Start 在其后。
  采用检查与实际 Start 分开，不把检查通过当应用成功。
- 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，
  `/work/xui/reference_projects/1panel-20260912/agent/app/service/nginx.go:52–170`、`nginx_utils.go:241–260`：
  单配置更新/检查/reload 的原始错误分别表达。采用单配置及阶段事实；不采用忽略恢复写错、未确认旧进程、
  全局锁/cache/热失败 restart fallback。遇 safe.directory 仅对该次只读 git 指定精确路径，不改全局配置。
- 没有复制外部实现、新增 Reference ID、依赖或许可证变化。不遍历 Reference；普通实现细节不因合同省略而上交。

## 最小必要证明

复用现有 `TestApplyMatchedBundleProductionSummary` 的真实 producer、迁移 NodeDB、七字段策略、准确 CycleUsage=8、
F01、官方 Core、F05 和受控 Start；只补本阶段的必要断言，不重做旧矩阵。

1. 真成功：原检查结果在首位、恰一个 succeeded apply-config，Detail 与同次真实 install 一致，原成功记录/F05 保持。
2. 复用现有真实 exit23/缺 binary/缺 Bundle：只有原检查或 nil，没有 apply-config，无额外 Core/DB 动作。
3. 复用现有候选检查通过而 Start/一次恢复真实失败：apply-config failed，只取本次 application 错误，
   两原 cause/部分安装/零 PID unavailable/空 ID 与动作数保持；恢复不再生成候选阶段。
4. 在所有 Previous 独占窗口用途结束后，用一例真实 SQLite running writer 或原始来源错误触发
   候选 Install/F05 已成功、后续失败并真实恢复。apply-config 仍 succeeded，且原 application cause/真实恢复/持久事实保持。
   复用已有 harness 与 provider，不造 Outcome 或 mock 错误；仅按该次既有动作调整期望，原核心断言保留。

关库重开验证当前 confirmed 选源、完整未过滤原 wire/身份、policy、周期/累计/raw 及 F05 必要事实；确认没有
本片额外 checker/读 DB/写入/观察/恢复。官方 binary `/work/xui/.local/pm08-n04-f07-1524/xray` 已核
`26.7.28/5ca6f4b`，Go `/home/capi/.local/go1.27.1/bin/go` 为 `1.27.1`。

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

定向 PASS/0FAIL/0SKIP、gofmt、diff-check 足够，无具体新问题不扩大测试。受控 Start 不是生产 systemd/Agent。
Worker 提交代码和本文件真实证据、report delivered 后自然 final；PM 固定头独立检查/验证后 accepted、合并并精确归档/回收干净 Worker 树。

## 实施与证据

Worker 已完成本片实现与定向验证，提交后通过消息箱返回 actual commit/tree/blobs；PM accepted、合并和资源收口由 PM 另记。

- 首次实际 `/work/xui/.worktrees/pm08-n08-f06-apply-config-worker-1716` 为 clean detached
  `318205ae338df5e85622abb4f644f6c795b58fbe`，任务原 blob `440acb1317ec2c3be9f8d2408ea84f739b6f55df`。
  Worker thread `01a0f259-e8f8-7ce2-9e4f-e8303ec8f6d8` / turn `01a0f259-e9f2-7da1-93e8-18f4e71b50c7`，
  实际 rollout turn_context 与本人 mailbox live 均为 `gpt-6.1-sol/high`、danger-full-access/never；
  capi 自有 HOME/CODEX_HOME/config.toml/auth.json 与 `sudo -n -u root id` 已核。config 默认 Astra/medium 不用于推定 turn。
- 完整实读 docs/README、USER_REQUIREMENTS、DELIVERY、本任务；PM08 当前领域合同/本片状态；
  PRODUCT 产品定义/中心保存与节点应用/两层限制/清零，ARCHITECTURE 总体/共享内核/Node 组织/单配置/依赖；
  正常 CSV 三函数行及直接调用边、完整 FUNCTION_CONTRACTS N08-F06/F07/N07-F04。
  真实 ApplyMatchedBundle/FailureOutcome/RunningRecord/SourceRetention/PolicyCommit/Enforcement/MatchedInstall/
  EffectiveInstall/CheckCandidate/RestoreConfirmed/原始来源与共享 StageName/StageResult/ApplyResult 已读；
  实际 caller 仍仅当前测试，持久 Controller producer 与受控 runtime harness 直接复用。
  global 只取 STATUS 本轮协调/主链/保全、本轮接续/原文、archive 本轮入口/维护；未递归旧任务或其他 PM。
- 文档通知已 fetch/read/原样集成：README 源 `4d35c84c5049d8f6f3f7a77673fd6395a0bc3db9` →
  实际 `b3d51cac67ceb1b0176131c61d59d87caff60ff0`，blob `1679b144a9759dadea78f9f27d21cb6543721e7f`；
  ack421 初报集成 SHA 误写源 SHA，已在本人 fresh report 明确更正。
  PM 纯 global `95551136` / `0a926672eb52710c4570e0b3b5b4527f8541a094` → Worker `72d1d3b9` /
  `6596a89cb3c8e5082b26d5e3d8f4e9215537cb0f`，STATUS `caf4794d5b479ae925cec65620972f47dbc80b9b`、
  接续 `2f7ecb2353b3ba64f762fd1bdf1447c1effe9827` 同源，handled424。冻结合同未变，三个允许路径 WIP 保持。
- Worker 自己核 Reference HEAD 并实际精读上述完整固定范围：Xray-core `5ca6f4b7` 的
  `/work/xui/reference_projects/Xray-core/main/run.go:73–108`，1Panel `e7ef3574` 的
  `/work/xui/reference_projects/1panel-20260912/agent/app/service/nginx.go:52–170` 和 `nginx_utils.go:241–260`。
  采用检查与实际 Start 分开、单配置阶段事实和原始错误；拒绝忽略恢复写错、未经确认旧进程及 restart fallback。
  未复制外部代码或增加依赖。
- 生产修改只在原一次 FailureOutcome 返回后取同次 Matched/Install；真实 check 成功才追加一个 apply-config，
  安装失败以 Matched.FailurePhase 判断，failedError 只在该分支取普通原 err 或 Join 第一 application 分支。
  Detail 原样保 revision_id/config_replaced，正 PID 才有 rebuilt_pid；返回 Outcome/err 未替换或重包。
  本片不增加 checker、DB 读取/写入、观察或恢复动作；provider/shared/身份与恢复实现均未修改。
- 最小证明复用原 `TestApplyMatchedBundleProductionSummary`：成功为原 check-config + succeeded apply-config；
  官方 exit23/缺 binary/缺 Bundle 保原检查或 nil；原两次真实 Start 失败仅候选 apply-config failed，Error 精确等于
  Join 第一原 application 分支，原两个 cause/一次恢复/零 PID unavailable/空 ID 保持。
  在全部 Previous 用途结束后，仅新增一次真实 SQLite applied writer trigger 拒绝：候选 Install/F05/策略/原 wire 成功，
  原 application 错及实际旧源恢复/restored failed 持久写入保持，apply-config 仍 succeeded。
  该新增调用恰两次 Stop/Start，候选与恢复各七条 F05 记录、无热动作；准确 runtime 命令序列断言保持。
  全链总 Stop/Start 各五次，成功运行后 UPDATE 两次（unchanged、restored）；随后 unavailable 不新增写入。
  关库重开 confirmed 仍选旧 ID 的完整未过滤原 wire/认证身份；完整七字段 policy、CycleUsage=8/累计/raw、七条 F05
  报告与原快照相同。新增调用成功保留的 next wire 原字节保持，不误称后续 writer 错撤销来源阶段。
- 上述给定 Go1.27.1/官方 Xray26.7.28 定向命令在 2026-09-30 实际 **1 PASS、0 FAIL、0 SKIP，4.456s**；
  首轮仅新增用例预期 show 次数写多，按真实 F05 调用链改正后同一定向验证通过。gofmt/diff-check 通过。
  已满足本片核心转换证明，无具体新失败不扩测试；受控 Start 不称生产 systemd/Agent。

Worker 只提交两个 Go 文件与本任务实施证据；完整其他阶段/实际 consumer/ApplyBundle(path)、其余失败身份记录及
Agent/IPC/周期仍由原 owner 接续，领域 README/global/catalog 由 PM 按职责交接。没有新债或业务删除。
