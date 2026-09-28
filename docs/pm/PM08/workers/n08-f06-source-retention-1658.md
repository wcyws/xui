# N08-F06：同次成功链后的原始 Bundle 来源保留

## 冻结任务与角色

- Owner `PM08-1658`，直属 `SUPERVISOR`（thread `01a0e93c-a01d-7883-892d-5f2a7421cb8f`）；Function [#1658](https://github.com/wcyws/xui/issues/1658)，[PM08 tracking #41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm08-n08-f06-source-retention-1658`，原基线 `f972259946b2082009073bcb0fa998905de18382`。纯全局文档 `a61c0e4a750e96d9bcabb3dcbc9244f407d83df4` 已由 PM 实读并 cherry-pick 为 `d4f1dad45023169985cb03b948d482ab55d97036`，只含 STATUS/来源接续两文件；Worker 从本任务发布的冻结提交启动。
- 唯一正式 Worker 标识 `WORKER-PM08-1658`，直属 `PM08-1658`（thread `01a0e942-7cc9-7403-843c-cfd6a27f81dd`）。PM 分配 `/work/xui/.worktrees/pm08-n08-f06-source-retention-worker-1658` 的干净 detached 树。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`。Worker 的真实 thread/turn/配置及冻结 commit 由 PM 创建后登记。
- 从实际 cwd 的 `docs/README.md` 唯一链完整读 `USER_REQUIREMENTS`/`DELIVERY`，本文件为 Worker route；任务需要 `PRODUCT` 的中心保存与节点应用/两层流量与限制、`ARCHITECTURE` 的总体框架/Node ownership/单配置/依赖方向、catalog 的 N08-F06 完整 CSV/MD 及直接调用边。N08-F07/N03-F08 只界定后继。按动作读 `GITHUB`、`CODEX_ROLE_WORKFLOW` 通信章节和 `REFERENCES`。直接读[来源合同](n08-f06-current-bundle-source.md)、[前片策略提交](n08-f06-policy-commit-1651.md)及本文件列出的真实 provider；不加载旧 Worker 会话或递归历史。Worker 不读、管理或等待 Zcode。

## 最小生产接口与数据流

本片是 N08-F06 内不可再拆的薄组合：沿已有 `InstallMatchedBundleWithPolicyCommit` 的一次 Install→F05→F04 成功结果，调用已有 `RetainAppliedBundle` 保存同次收到的原始 Bundle wire。仅新增 `internal/node/deploy/install_matched_bundle_source_retention.go`：

```go
type MatchedBundleSourceRetentionInput struct {
    PolicyCommit MatchedBundlePolicyCommitInput
    StateDBPath  string
}

type MatchedBundleSourceRetentionResult struct {
    PolicyCommit   MatchedBundlePolicyCommitResult
    SourceRetained bool
    FailurePhase   string
}

func InstallMatchedBundleWithSourceRetention(ctx context.Context, input MatchedBundleSourceRetentionInput) (MatchedBundleSourceRetentionResult, error)
```

1. Caller 将 `StateDBPath` 取自与 `PolicyStore`/`Reports` 相同的已迁移生产 Node DB，保持独占应用窗口、不可变 `ReceivedPath`、同次源/Core binary 与 version/API/boot/revision 配对、旧配置和失败恢复上下文。本接口不接受 caller 自报成功布尔或 `RunningConfigState`。空 `StateDBPath` 在任何安装、F05、策略或来源写入前以 `FailurePhase="input"` 返回错误。
2. 只调用一次 `InstallMatchedBundleWithPolicyCommit(ctx,input.PolicyCommit)`。先前 input/install/enforcement/policy 任一错误，原样带回 `PolicyCommit` 的安装、`ApplyReport`、策略和部分事实，顶层 `FailurePhase` 沿用其阶段，`SourceRetained=false`；用 `%w` 保持原 cause，零来源保留。
3. `InstallMatchedBundleWithPolicyCommit` 无错已表示既有生产 Install 确认 Core 启动、F05 用实际 boot/文件/运行用户完成限制并返回报告、匹配策略已提交。直接消费它同次返回的 `Matched.ReceivedPath/Manifest/Install.Core`；不增加重复成功字段交叉校验或额外观察阶段。文件存在、单独 PID、F05 `Complete` 或 `Policy.Applied` 均不能单独冒充完整 Apply/ready。
4. 前段调用无错后，局部构造 `stateslots.RunningConfigState` 供来源 helper 校验：`RequestedRevisionID=RunningRevisionID=Matched.Manifest.RevisionID`、空 `SourceRevisionID`、同版 `CoreType/CoreVersion`、`BinaryPath/ConfigPath=Matched.Install.Core`、`RuntimeStateApplied/StatusSucceeded`。使用**返回的** `Matched.ReceivedPath`、该局部观察、`StateDBPath` 和 `Matched.Install.Core` 调用一次 `RetainAppliedBundle`。它自行校验 v2/版本/绑定并原字节保存收到的 wire；不得从过滤后的有效 JSON、Plan 或 policy 重建，不读取旧 singleton、重算 Plan 或提前保存策略。局部观察不写入最终 running state。
5. helper 真成功才设 `SourceRetained=true`；真实保留错误以 `FailurePhase="source"`、`SourceRetained=false` 返回，同时保留完整 `PolicyCommit` 前阶段事实和 `%w` 原 cause。调用者负责依据这些真实事实继续必要恢复；本片不作跨阶段事务、回滚、锁、缓存、重试或额外 Core/DB 真值来源。

本片不 `Upsert` 最终 running state，不实现 N08-F07、N03-F08、恢复、Agent/IPC、周期或 F12；来源成功也不是完整 `ApplyBundle` 或业务 ready。后继必须在完整 Apply 中闭合真实运行记录和失败后的必要恢复；不能把本片错误视为成功回执。

## 允许路径、最小证明与交接

- Worker 只新增上述生产文件与 `internal/node/deploy/install_matched_bundle_source_retention_integration_test.go`，并只在**本任务文件**补实施、Reference、取版和验证证据。PM 独占 `docs/pm/PM08/README.md`、#1658/#41、唯一 PR、固定产品独立验收/合并和 Worker 收口。既有 deploy provider 默认只读；quota/xray/shared/state/migrations/Agent/IPC/go.mod/go.sum/global catalog 全只读。确需 provider 变化或发现实际合同冲突，先向 PM 报准确路径、问题和最小路径；业务代码删除沿 PM→Supervisor 取得用户授权。
- 一个定向场景复用生产 `BuildMatchedPolicyBundle`/已持久 revision、生产 Node DB/Meta/准确 `CycleUsage` 与 F01、固定官方 Xray `26.7.28/5ca6f4b`，**经新生产入口**完成同次 Install→F05→policy→来源。核新源 wire 与收到文件逐字节相同，原始 JSON 中被有效文件过滤的用户 `auth/email/level` 仍在，实际 Core/boot/F05 报告、同版完整策略与计数匹配；旧已保留源和 counter 不变。若测试为证明后继可读而自行 `RunningConfigRepo.Upsert`，须明确这是 test caller，不冒称本片已接生产记录。
- 前段一个有代表性的真实失败须零新源；真实保留失败须在前三阶段成功后带回它们的事实、`FailurePhase="source"` 和可追溯原 cause，旧源/counter 保持。可复用现有定向 fixture/受控 Start harness；它只隔离宿主 unit，生产 Bundle/Node DB/F01/F05/Core provider 仍须真实。无 `XRAY_BINARY` 的预期 SKIP 不计官方 Core 通过。仅运行新增接线必要测试、`gofmt`/diff-check；不重做前片矩阵或低概率穷举。
- Worker 交付时写 exact 产品/证据 commit、允许路径、测试命令与 PASS/FAIL/SKIP、真实错误事实和边界，用原消息箱 `report --kind delivered`，留自然 final。PM 在固定产品 head 独立验收并决定返修、接受、合并。PM 发布相关文档后，仍在途 Worker 必须 fetch/read/集成并回执所读 commit/blob 与实际集成 commit；完成的 Worker 不为取版重开。跨路径 catalog 由获准全局 owner 集成，PM 给精确 Function/字段/边建议。

## 本次实际 Reference

- `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/run.go:73-108`：`-test` 在 `server.Start()` 前退出。采用检查、真实启动、F05/策略和来源分别取证；不把配置检查当运行确认。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/xray.go:145-238,1355-1412` 与 `internal/xray/process.go:577-660`：从持久成员与模板构建完整输入，限制过滤后写单文件并启动，原实现亦有错误忽略和热应用失败后重启。采用原始来源独立于过滤有效文件和同次实际运行确认；不复制面板 DB、全局锁、忽略错误或热应用失败 restart fallback。Worker 自己实读适用源码并记录取舍，不复制源码。

冲突链：Worker→PM08-1658→SUPERVISOR；普通技术先核适用 Reference 自主解决。多轮通信后按职责、PRODUCT、ARCHITECTURE 与本片范围原位纠偏。

## Worker 实施与定向验证（2026-09-29）

- 原正式 thread `01a0e947-ad93-7380-ae0e-7e0ef3278a39` 的首 turn `01a0e947-ae62-7b53-8202-55f68c712a06` 已从自身 `turn_context`、role-mailbox `status --live`、App Server `thread/list` 实核：`gpt-6-sol/high`、danger-full-access/never、`capi` 自有 HOME/CODEX_HOME、指定 cwd 与干净 detached 冻结 `690b4f4e`。任务/README 原 blob `4f5bef5a`/`e58abaf1`，STATUS/接续 `3af4c782`/`9c75f13e`；唯一 draft PR #1663 的远端 head 当时为该冻结提交，无重复产品任务。
- PM 对本片第 3 项原位收窄后，Worker 在保全两个未提交新增 Go 文件下 fetch、实读未合并的 `89cb0a1501ee209387974cf8587e64b1eed50e74`，cherry-pick 至 detached `8b68235043702af1c5c292744ccc6bca9fee1e83`，实际 task/README blob 为 `3ffe9ca9cc47e84cf3dc1e17ccc1a9aa956aa4ab`/`aace16b0018a5f2d52f6ac87930ddad45a278450`；两条指令均由本人经消息箱 handled 回执。执行修订后的合同：无重复观察字段校验或 `observe` 阶段。
- 产品提交 `ded51c4e12d66443cdbed0340cda680bf0a224f2` 仅新增 `internal/node/deploy/install_matched_bundle_source_retention.go` 与同目录 `install_matched_bundle_source_retention_integration_test.go`。入口先拒空 `StateDBPath`，只调用一次既有 Install→F05→F04 组合；前段错保完整结果/阶段与 `%w` cause。前段无错后由返回的 manifest、收到路径和安装 Core 局部形成来源 helper 所需观察，调用一次 `RetainAppliedBundle`；来源失败保前段事实、`FailurePhase="source"` 和原 cause，成功才设 `SourceRetained=true`。无 running `Upsert`、额外 Core/DB 真值、恢复或 ready 回执。
- `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 实读 `main/run.go:73-108`：`-test` 在 `server.Start()` 前退出，故测试分别核官方检查结果、运行 boot/F05 报告、策略和来源。`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 实读 `internal/web/service/xray.go:145-238,1355-1412`、`internal/xray/process.go:577-660`：持久成员与模板构建输入，写唯一文件后启动；采用完整原始来源与过滤有效文件分离及实际运行核验。不复制面板 DB、全局锁、错误忽略、热应用失败重启或另一套恢复流程；未复制参考源码。
- 定向命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestInstallMatchedBundleWithSourceRetentionProductionBundleAndCore$' -count=1 -v -timeout=180s`，固定官方 Xray `26.7.28/5ca6f4b` 下 **1 顶层 PASS、0 FAIL、0 SKIP**；`gofmt`、`git diff --check` 通过。生产 `BuildMatchedPolicyBundle` 使用已持久 revision，生产 Node DB/Meta/准确 `CycleUsage=8` 经新入口走同次 F01→Install→F05→完整七字段策略→原 wire 来源；当前 Core boot 与 F05 相同，7 条 F05 报告与持久行一致，过滤有效文件移除禁用用户，来源仍含其 `auth/email/level`，旧源及 counter 不变。受控 Start harness 只隔离宿主 unit，非生产 systemd/Agent；测试没有调用 `RunningConfigRepo.Upsert`，不证明最终运行记录或完整 Apply/ready。
- 真实错误证据：官方无效协议配置被 Xray 以 `exit_code=23` 拒绝，返回 `FailurePhase="install"`、`errors.Is(err,xray.ErrConfigInvalid)`，零新源且旧策略/旧源/counter 不变；同版不同原 wire 与已保留不可变来源冲突发生在真实 Install/F05/策略均成功后，返回 `FailurePhase="source"`、`errors.Is(err,ErrCurrentBundleSourceMismatch)`，前阶段安装/PID、完整 F05 报告与已提交策略事实仍在，新旧源字节及 counter 不变。空 DB 路径在零安装前返回 `input`。
- 超权限 catalog 接续交 PM：`docs/catalog/active_function_ownership.csv` 的 N08-F06 `input/output/state_contract/debug_event/test` 与 `docs/catalog/FUNCTION_CONTRACTS.md` 的 `Input/Output/State / side effect/Result / debug/Minimal verification` 仍停在 #1651 已交阶段，需 owning 全局集成者加入本片来源保留事实与未完成 running/恢复/Agent 边界；既有 Function 调用边不因同 Function 内部 helper 新增边。

## PM 固定验收与接续

- PM 在唯一产品分支固定 `8fb0eb9164af09393b41d0b750581bfbcb056c0c` 独立读代码和测试，Worker 产品 `ded51c4e12d66443cdbed0340cda680bf0a224f2` 原样集成为 `cd844aefe8462998dc479ebcf23145880036fb91`，Worker 任务证据 `ca1e6f487403311cea0e70217e2cf6b957eec97b` 集成为 `8fb0eb91`；两个 Go blob `163c43d9b8347f7f3156ae08eba6be4053372373`/`91c041004129432298e3c05c78527ebc2650b731` 和任务 blob `209d42b3a03d85cb709d4c878fb11edbb654fcfd` 均与 Worker 原版一致。[固定验收回执](https://github.com/wcyws/xui/pull/1663#issuecomment-5876149236)记录允许路径与失败/边界。
- PM 在该固定 head 独立执行同一官方 Xray 命令：**1 顶层 PASS、0 FAIL、0 SKIP**；生产 Bundle builder/持久 revision、Node DB/F01 经新入口完成 Install→F05→匹配策略→原 wire 保留，过滤认证仍留源、旧源/counter 保持。官方配置拒绝 `exit_code=23` 为 `install`、零新源；同版不同 wire 真正触发不可变来源冲突 `source`，完整前阶段事实与原 cause 在。受控 Start harness 不是生产 systemd/Agent；测试无最终 running `Upsert`。绝对路径 Go1.27.1 `gofmt -l` 与 diff-check 通过。
- 唯一 Worker 的消息箱 `delivered #347` 已由 PM 按固定验收登记 accepted；原首 turn 自然 `completed/error=null`、末项 `final_answer` 已实核，精确 thread `01a0e947-ad93-7380-ae0e-7e0ef3278a39` 已在 App Server archived 列表。原 detached Worker 树干净，经 `git worktree remove` 精确回收；共享根、锁定 c002、PM17 refs、旧 stack/bundle/role-probe/Zcode 保全资源未动。唯一 [PR #1663](https://github.com/wcyws/xui/pull/1663)、[#1658](https://github.com/wcyws/xui/issues/1658) 和 [tracking #41](https://github.com/wcyws/xui/issues/41) 承载最终 GitHub 终态。
- 建议获授权全局 catalog owner 在 N08-F06 的 CSV `input/output/state_contract/debug_event/test` 与 MD `Input/Output/State / side effect/Result / debug/Minimal verification` 增加本入口的 `StateDBPath`、同次 `PolicyCommit` 输入/结果、`SourceRetained` 和 `input/install/enforcement/policy/source` 阶段、原 wire 不可变保存与无 running writer/必要恢复边界；N08-F06 内部组合不新增 Function 调用边，既有 N08-F06→N08-F04/N06-F05 等边可标真实消费。catalog 在本片只读，永久 owner 不转给 Supervisor。
