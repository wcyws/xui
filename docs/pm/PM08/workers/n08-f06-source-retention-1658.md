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
3. 成功链的来源保留观察由**既有生产结果**形成：`Matched.ReceivedPath/Manifest`，`Matched.Install.RevisionID/Core/ConfigReplaced/RebuiltStatus`，F05 `Enforcement.NodeID/RevisionID/Core/APIAddress/CoreBootID/CoreRebuilt/Complete` 和 `Policy.Applied` 必须相互一致且表明真实阶段成功。`CoreBootID` 是 F05 最终 boot；F05 受控重建时其 PID 可不同于初次安装结果，不能据初始 PID 强行判定最终 boot。事实不一致以 `FailurePhase="observe"` 错误、零保留返回，不把文件存在、单独 PID、F05 Complete 或 Policy.Applied 冒充完整 Apply/ready。
4. 仅在这些事实成立后，局部构造 `stateslots.RunningConfigState` 供来源 helper 校验：`RequestedRevisionID=RunningRevisionID=Matched.Manifest.RevisionID`、空 `SourceRevisionID`、同版 `CoreType/CoreVersion`、`BinaryPath/ConfigPath=Matched.Install.Core`、`RuntimeStateApplied/StatusSucceeded`。使用**返回的** `Matched.ReceivedPath`、该观察、`StateDBPath` 和 `Matched.Install.Core` 调用一次 `RetainAppliedBundle`。它自行校验 v2/版本/绑定并原字节保存收到的 wire；不得从过滤后的有效 JSON、Plan 或 policy 重建，不读取旧 singleton、重算 Plan 或提前保存策略。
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
