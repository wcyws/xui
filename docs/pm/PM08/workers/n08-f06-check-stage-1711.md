# N08-F06：同次真实 check-config 公共阶段结果

Owner：`PM08-1711`，直属 `SUPERVISOR`；唯一正式 Worker 为 `WORKER-PM08-1711`，直属 PM08。
Issue [#1711](https://github.com/wcyws/xui/issues/1711)，tracking [#41](https://github.com/wcyws/xui/issues/41)，唯一产品分支
`codex/pm08-n08-f06-consumer-1711`。本片不是预检；PM 独立固定 head 验收、合并及收口。

## 本片结果与后继

现有 `ApplyMatchedBundle` 已一次执行真实 FailureOutcome，但共享 `Apply.Stages` 总是 nil；Go caller 能取得
深层检查事实，尚不能从共享结果知道本次候选究竟未检查、检查拒绝或检查成功。沿既有入口输出一个真实
`check-config` 阶段，供后继 PM08 N08-F06 / N02-F09 consumer 使用。没有第二个汇总 wrapper，不新增执行动作。

只公开本次请求的候选检查阶段。后继 PM08 继续处理必要的 apply-config / reconcile-limits / policy / record /
restore 阶段及其 consumer；完整 `ApplyBundle(path)`、其他失败身份/记录和 Agent/IPC 尚未交付，周期 F12 仍归
相应 owner。恢复检查仍保留于原 `Outcome.Recovery`，不能混入本次候选检查阶段。

## 分配与启动

- PM assigned 原树：`/home/capi/.codex/worktrees/node-traffic/xui`，不改名或重建；启动 `98efeaddbefdd96f05a0031149a60065ab378f80`。
- PM 实际 thread `01a0f22e-d93a-7fe3-b04c-e0585b289fd9` / 首 turn `01a0f22e-da19-72c3-8a51-c97036217ce1`。
- Worker assigned：`/work/xui/.worktrees/pm08-n08-f06-check-stage-worker-1711`，由 PM 从本合同提交分配干净 detached 树；确切冻结提交由创建提示给出。
- Worker model `gpt-6.1-sol` / effort `high`，danger-full-access / never；使用 capi 自有 HOME `/home/capi`、CODEX_HOME `/home/capi/.codex` 及现存 config.toml/auth.json，不更换 provider/daemon。
- 本人/上级标识 `WORKER-PM08-1711` / `PM08-1711`；共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`。
  创建和通信只按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)；首次 fresh 后 report status，向 PM 回报实际配置、cwd/HEAD、文档版本及 Reference 实读。
- Worker thread/turn 与实际配置、独立列表回执由 PM 在 README 记录，不用排队 ID 或 idle 代替执行/完成。

## 完整适用合同与输入输出

启动只按 [docs/README](../../../README.md) 唯一链完整读取 USER_REQUIREMENTS / DELIVERY，再以本文件作 Worker route。
实读 [PRODUCT](../../../core/PRODUCT.md) 的产品定义、P0 单配置、中心保存与节点应用、两层流量与限制、清零语义及 Core 边界；
[ARCHITECTURE](../../../core/ARCHITECTURE.md) 的总体框架、共享 owner、Node 组织、单配置与依赖方向。
由 [catalog](../../../catalog/README.md) 正常 CSV 解析/完整 FUNCTION_CONTRACTS 定位 N08-F06/F07、N07-F04/N07-F03、N04-F01
以及实际直接 provider；PM08 README 的当前合同、本片状态必读。其余合同按真实调用需要取，不展开全部历史。

保持现有公开签名：

```go
func ApplyMatchedBundle(ctx context.Context, input MatchedBundleFailureOutcomeInput) (MatchedBundleApplyResult, error)
// MatchedBundleApplyResult{Apply bundle.ApplyResult, Outcome MatchedBundleFailureOutcomeResult}
```

完整现有输入沿 `RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install`：ReceivedPath、生产 Target、Counter、Runtime、
实际 Core、Now；EnforcementRuntime / Reports / APIAddress；PolicyStore / StateDBPath / Running / CurrentPolicy。
这些 reader/repo 与 StateDBPath 取同一已迁移 Node DB，caller 配对不可变同次 Bundle、Node、Core/API/Now 并持独占应用窗口。
`Previous` 可选，只接受此前 err=nil 的真实生产成功 RunningRecord 原样结果；成功到本次拒绝连续同一独占窗口、无其间
Core/config mutation 且 production 同 boot 才可报告 unchanged。不能引入缓存或把它解释为完整跨调用身份。

本片唯一输出变化是 `Apply.Stages`：

| 本次实际事实 | 公共阶段 |
|---|---|
| `Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check.RevisionID == ""` | 保持 `Stages=nil`；没有发生候选 checker 调用，不造 succeeded / skipped |
| 上述 RevisionID 非空，`TestResult.Started && ExitCode == 0` | 恰一个 `bundle.StageCheckConfig` / `StatusSucceeded`，Error 空；后续 Start/F05/策略/来源/记录/恢复错误不能反写为检查失败 |
| 上述 RevisionID 非空，未能启动检查进程或其非零退出 | 恰一个 `bundle.StageCheckConfig` / `StatusFailed`，Error 为本次原 `*xray.TestConfigError.Error()`；从实际原 error 的 unwrap 链取得，不拼装新原因、不用 writer/恢复/Join 总错误替代 |

阶段 Detail 固定为 `revision_id`（原样 Check.RevisionID）、`started`（`true`/`false`）；仅 Started=true 时有
`exit_code`（真实十进制值）。不输完整配置/认证/策略 payload，不复制 stdout/stderr 到公共阶段；它们仍在原 TestResult。
Check.RevisionID 在 N07-F03 真调用时赋值，Bundle 安装已验证非空 revision。缺检查进程时零 ExitCode 不得被解释为成功。

仍仅调用 `InstallMatchedBundleWithFailureOutcome` 一次，metadata、RuntimeState/RunningRevisionID、原 Outcome 和原 error
保持。只有原 err=nil 为整体 succeeded；unchanged/restored 或 FailureRecorded 非 nil 仍可整体 failed，writer 错的 nil 指针
不抹去观察身份。unknown/unavailable 空运行 ID 不补旧行，旧 confirmed 单例及原始来源继续供恢复选源。
当前完整七字段策略、准确 CycleUsage / 累计 / raw、F05 已提交事实及原一次恢复不变。

真实数据流：持久 Controller revision / PM07 Bundle → Node Target / 完整候选策略 / 持久 Counter / F01 →
InstallEffectiveConfig → N07-F03 / N04-F01 的真实 TestResult/error → 原 FailureOutcome（可能保留后续错误）→
现有 ApplyMatchedBundle 投影共享 StageResult。只消费共享 `bundle` 类型，不改共享 owner 或 provider 语义。

## 允许路径与文档责任

Worker 可改：

- `internal/node/deploy/apply_matched_bundle.go`
- `internal/node/deploy/apply_matched_bundle_integration_test.go` 的直接必要验证
- 本文件 `docs/pm/PM08/workers/n08-f06-check-stage-1711.md` 的实现/验证证据

PM 另维护 `docs/pm/PM08/README.md` 的本片合同、状态及任务索引。其他 deploy 生产函数、xray/quota/state/slots、共享
bundle/command、schema/migration、go.mod、Agent/IPC、F12、global/catalog 均只读；有具体必要扩路先交 PM 写明 owner/原因。
没有业务删除授权、没有新增债。普通技术沿实际 Reference 自主择优；只有新 ownership/关键产品冲突沿 Worker→PM→Supervisor 上报。

已有 #1595 至 #1709 不重做，旧任务只用于本片真实接口/生产 harness 定位。共享 .local/c002 锁、PM17 六 refs/旧 stack/bundle/
role-probe、四 zcode heads/#1498、额度失败和归档 native 树保全。Worker 不读、管理或等待 Zcode。
发布文档后 PM 通知唯一未完成 Worker；Worker fetch/read/集成后回执所读版本、实际提交和 blob，由 PM 核实。跨路径 catalog
精确建议交 Supervisor owner；本任务及 README 互链，不另建提醒文件。

## Reference 实读与采用

PM 已实际读取，Worker 仍须精读与本片相关源码并报告实际版本：

- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`/work/xui/reference_projects/Xray-core/main/run.go:73–108`。
  `-test` 在配置构造通过时 exit0，构造失败 exit23；实际 server.Start 在 test 分支后。采用检查事实与运行事实分离。
- 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，`/work/xui/reference_projects/1panel-20260912/agent/app/service/nginx.go:52–170`
  与 `nginx_utils.go:241–260`。两文件本地 blob 已经官方内容 API 与该 commit 校验相同；采用检查与 reload 错误分别返回，
  不采用忽略恢复写错、容器状态未确认时假定旧进程有效。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/xray/process.go:577–621`、
  `internal/web/service/xray.go:1350–1392`。采用单配置文件及真实 Start 错误；不采用面板 DB、全局锁、cache、热失败 restart fallback 或 raw counter 清空。
- 不复制外部实现；依赖与许可证不变。Reference 只说明技术选择，不能改变 PRODUCT 或当前 ownership。

## 最小必要证明

复用现有 `TestApplyMatchedBundleProductionSummary` 的真实 producer/迁移 NodeDB/官方 Xray/受控 Start harness，
在现有核心链上增加上述 StageResult 独立断言，保持原 metadata/Outcome/cause 与持久保持断言。无需旧矩阵或新穷举：

1. 真实持久 revision/Bundle、完整七字段策略、准确 CycleUsage=8/F01/官方 Core/F05 成功：恰一个 succeeded check-config；整体及同次运行记录仍成功。
2. 官方 exit23 拒绝：failed check-config 取原 typed check 错误，真实 stdout/stderr/exit 与 cause 仍在 Outcome/error。
   现有真实 unchanged writer 错的 Join 必須保留两 cause，阶段仍只描述该候选检查，不误取 writer 错。
3. 在同一真实输入上用不存在的显式 binary：实际 checker 调用、Started=false、failed 阶段、没有 exit_code；无 Stop/配置变更。
   真实前置缺 Bundle 文件：Stages=nil，不借 Previous/DB/恢复检查补造阶段。
4. 现有真实 Start 失败/一次恢复失败：本次检查确实通过，阶段仍 succeeded，整体 failed；原部分安装、零 PID unavailable、两 cause 与次数保持。

现有重开持久断言证明旧 confirmed 行/完整原始 wire、当前 policy、CycleUsage/累计/raw 与已提交 F05 报告保持。
受控 Start 不是生产 systemd/Agent 部署；本片不冒称用户可直接 Push 已闭合。官方 binary
`/work/xui/.local/pm08-n04-f07-1524/xray` 已核 `26.7.28/5ca6f4b`，Go `/home/capi/.local/go1.27.1/bin/go`。
最小命令为该定向 test（XRAY_BINARY 显式设置、count=1、无 SKIP），gofmt 与 git diff --check；有具体新失败才扩大验证。
Worker 提交实际代码及本文件证据，报 delivered/最后 final；PM 取得固定提交独立审查与执行足够证明后 accepted、合并、归档精确 thread 并正常回收干净 Worker 树。

## 实施与证据

Worker 已完成本片实现与最小验证，待 PM 固定提交独立验收；不把 Worker delivery 当 accepted。

- 实际树为 assigned clean detached `7fd1d8abaf45eed73915a4b2a76025de45445086`；thread
  `01a0f237-26c5-7ae1-8c82-f8b3a3193e07` / 首 turn `01a0f237-27de-7d53-8823-cb94c48da58a`。
  现存 App Server `0.159.2` 与实际 rollout `turn_context` 双核 `gpt-6.1-sol/high`、danger-full-access/never、
  assigned cwd；capi 自有 HOME/CODEX_HOME/config.toml/auth.json 和 sudo root 已核，未更换 provider/daemon。
  首次 fresh 状态已经统一工具回报 PM，未启动父 turn。
- 已完整实读入口、USER_REQUIREMENTS、DELIVERY、本任务、PM08 当前合同/本片状态、指定 PRODUCT / ARCHITECTURE
  章节、正常 CSV 及完整 N08-F06/F07、N07-F04/F03、N04-F01 合同；实际共享 Bundle/StageResult、
  FailureOutcome→RunningRecord→SourceRetention→PolicyCommit→Enforcement→MatchedInstall→InstallEffectiveConfig→
  CheckCandidateConfig→TestConfig、原恢复/来源选择、真实 Controller revision/Bundle producer 与现有 harness 均实读。
  上述三个 Reference 指定源码范围已精读并核 pinned HEAD；1Panel 两文件与 `e7ef3574` 原 blob 逐字节一致。
  采用/不采用原因沿本文件 Reference 节，不复制外部实现。
- 取得冻结任务 blob `c7c2e0f93f0dd33d11a93617c12b5d2701fb2d50`、入口 blob
  `350d91ba8e3d4c108826388f0fb70cff46fe9ff4`、初始 PM08 README blob
  `6dfbfccd16c7f2d05755d3428438b33e939d0bd5`。指定 global STATUS `38717a4f`、接续 `0868ba67`、
  原文 `30b17e1d`、archive `918aa652` 已取得，按当前协调/本片及原文定位范围读取；纯 global
  `da962381→43bdbf39` 在冻结祖先。PM README-only 源 `7ac3a5e5333156d7ff40f65c119807d73e3b195f`
  已 fetch/read 并原样 cherry-pick 为 **`db5fd44944a3c2d71fa0e7410492f84356388293`**，实际 blob
  `a142796e9a014085dc8142861ea4022e0e1fc576`；ack 412 后 status 明确纠正首回执误填的集成 SHA。
  后续 Supervisor 纯 global 源 `8834b4d013bf23876af618054a3f77acd4e2742a` 经 PM
  `53fbc250b5790b4675b5d25c455c28ab693e5eb5` 已 fetch/read，保持本片 WIP 原样集成为
  `075a47931833a2ec154c63299b7c17064219790a`；STATUS blob
  `849b0a118f48a87d91e87f73bb53256b1812fe03` / 接续
  `cd77279f4d48c424f7c0f23670020b55041d8f29` 同源且已回执，冻结合同及最小证明不变。
- `apply_matched_bundle.go` 仅在原一次 FailureOutcome 返回后读取本次 `Matched.Install.Check`。
  RevisionID 空保持 nil；非空生成恰一个 check-config，Started/exit0 为 succeeded，其余 failed 从原 error 链
  取 typed TestConfigError 的原 Error。Detail 仅 revision_id/started 与实际 Started 时的十进制 exit_code。
  原签名、metadata、Outcome/error、整体状态及所有 provider 保持；恢复检查不进入候选公共阶段。
- 原 `TestApplyMatchedBundleProductionSummary` 增加独立阶段断言及真实不存在 binary 调用，复用持久旧/拒绝/新
  revision 与 Bundle、迁移 NodeDB、完整七字段策略、准确 CycleUsage=8/F01、官方 Core/F05。
  成功恰一个 succeeded；官方 exit23 恰一个 failed，Error 等于原 typed 错误，stdout/stderr/exit/cause 保留；
  unchanged writer 的两 Join causes 与观察身份保持，阶段不取 writer 错。checker 未启动时 failed/started=false
  且无 exit_code、零 Stop/配置改变；真实缺文件前错 Stages=nil。候选检查通过而 Start/一次恢复都失败时，
  仍只公开本次 succeeded 检查，整体 failed/unavailable/空运行 ID，原两 cause、部分安装及动作次数保持。
  重开旧 confirmed 行、完整原始 wire/认证来源、当前 policy、周期/累计/raw、七条已提交 F05 报告断言通过。

2026-09-30 在上述实际 Worker 树执行：

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestApplyMatchedBundleProductionSummary$' -count=1 -v
```

结果 **1 PASS、0 FAIL、0 SKIP**，test `2.64s` / package `2.646s`；官方 binary `26.7.28/5ca6f4b`，
Go `1.27.1`。两允许 Go 文件 gofmt 与 `git diff --check` 通过。未重跑旧矩阵；受控 Start 仍不是生产
systemd/Agent。没有业务删除、新债、额外 wrapper 或扩路。

PM 后继接手其他必要阶段及 N02-F09 consumer、完整 Apply/Agent/IPC 和其他失败身份/记录；周期 F12 保持原 owner。
供 PM 转交 catalog owner 的精确建议：N08-F06 output/debug_event 及 FUNCTION_CONTRACTS 同段将旧
“Stages=nil”边界更新为本片三种真实检查事实和 Detail/Error 合同，test 字段记本次最小证明；
早期 metadata 空、其他阶段和现有调用边/owner 不变。Worker 仅交提交及本文件证据，不改 README/catalog、
不另建分支/PR、不合并或登记自身 accepted；指定保全资源保持。
