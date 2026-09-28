# N08-F06：同次 Bundle 匹配策略到有效配置安装子片

## 冻结任务与职责

- Owner `PM08-1637`，直属 `SUPERVISOR`；Function [#1637](https://github.com/wcyws/xui/issues/1637)，领域 [tracking #41](https://github.com/wcyws/xui/issues/41)，唯一分支 `codex/pm08-n08-f06-bundle-install-1637`，基线 `df6d2a3f3b9ef601e768bb5e2204630b57c931e2`。PM 已集成 [#1641](https://github.com/wcyws/xui/pull/1641) 的两份纯全局文档为 `2622cc628f07e0768d179a1e56ef8858664691f0`；Worker 从随后发布的冻结提交在 `/work/xui/.worktrees/pm08-n08-f06-bundle-install-worker-1637` 干净 detached 启动，实际 thread/turn 由创建后回执填写。本人消息箱 `WORKER-PM08-1637`，直属 `PM08-1637`，上级 `SUPERVISOR`。
- 这是 N08-F06 的一个不可再拆的必要组合：收到的原始 Core JSON 和七字段策略须取自同一次 Bundle 读取，策略在尚未提交时交真实 F01 与准确 Node 周期计数评估，再把所得 Plan 交现有 Install；只有一起返回来源、Plan 和实际安装阶段，后继才可接续。它不是完整 `ApplyBundle`、完整 N07-F04 或业务 ready。PM 独占冻结、Worker 联系/返修、固定产品独立验收、唯一 PR 合并与领域交接；Worker 实施并提交本片代码、测试和本任务证据。
- 从实际 assigned cwd 的 `docs/README.md` 唯一启动链读完整 `USER_REQUIREMENTS`、`DELIVERY`，以本文件为 Worker route；按任务读 `PRODUCT` 的中心保存与节点应用、两层限制、Core 扩展，`ARCHITECTURE` 的总体框架、Node ownership、单配置生成路径及依赖方向，catalog N08-F06/N07-F04/N06-F01 和直接 Bundle/target/Install/Counter provider 完整适用合同。完整读 `docs/archive/2026-09-29_BUNDLE_INSTALL_CONTINUATION.md`，仅为本次明确接续和 Reference；不递归历史/全部 PM。提交/通信/收口按 `GITHUB` 与 `CODEX_ROLE_WORKFLOW` 对应章节；Worker 不读、管理或等待 Zcode。冲突沿 Worker→PM08-1637→SUPERVISOR，普通技术先核 Reference 自主解决。

## 真实输入、最薄 API 与调用边

中心 `deployment.BuildMatchedPolicyBundle` 从同一已持久 revision 的最终 Core JSON 和完整七字段 `trafficpolicy.TrafficPolicyDocument` 生成 PM07 `bundle.Bundle` v2。节点本片只读**收到的** wire 文件一次并用公共 `bundle.Bundle` 解码，从同一解码对象取得 `Manifest()`、`CoreConfig()`、`TrafficPolicy()`；复用 `NewBundleTargetValidator(meta).ValidateBundleTarget(manifest)` 核 v2 和生产 Node `node.id`。本片不创建 staging；既有 `InspectBundle`/`ExtractBundle` 叶子各自读文件，组合层的一次读取保证目标与两个 payload 同源。只接受 manifest 中明确的 `xray`、非空 revision/core version 与调用方实际 `xray.ConfiguredCore{Binary,ConfigPath}`；不从旧 running state、有效文件或旧 policy 反建候选。实际 Core binary/version/API/boot 与同次 revision 的配对、独占 Apply 窗口及恢复上下文由 caller 持有。

仅新增 `internal/node/deploy/install_matched_bundle_config.go`，公开：

```go
type MatchedBundleInstallInput struct {
    ReceivedPath string
    Target       *BundleTargetValidator
    Counter      quota.NodeCounterReader
    Runtime      EffectiveInstallRuntime
    Core         xray.ConfiguredCore
    Now          time.Time
}

type MatchedBundleInstallResult struct {
    ReceivedPath      string
    Manifest          bundle.Manifest
    CompleteConfig    json.RawMessage
    TrafficPolicyJSON json.RawMessage
    TrafficPolicy     trafficpolicy.TrafficPolicyDocument
    Plan              quota.EnforcementPlan
    Install           EffectiveInstallResult
    FailurePhase      string
}

func InstallMatchedBundleConfig(ctx context.Context, input MatchedBundleInstallInput) (MatchedBundleInstallResult, error)
```

- `CoreConfig()` 是原始完整认证 JSON；只作 JSON 对象输入，原字节不修改。`TrafficPolicy()` 严格解码成 PM10 原类型并 `ValidateFull()`，旧四字段、残缺七字段及缺组件在任何 Stop 前拒绝；保留原策略 JSON 供后继显式提交，类型值供本次评估。只用这个**真实收到的候选值**作 `quota.FullTrafficPolicyReader.CurrentTrafficPolicy(ctx)` 的窄只读适配，调用 `quota.EvaluateAllPolicies(ctx, manifest.NodeID, candidateReader, input.Counter, input.Now)`；`input.Counter` 由 caller 从同一已迁移 Node DB 注入生产 `counters.NewCounterRepo(db)`，F01 只读准确 node scope `CycleUsage`。旧 singleton 的 `CurrentTrafficPolicy` 仍读已持久旧策略，不能用它冒充候选；本片不调用 `ApplyPolicyDocument`/`ReplaceCurrentTrafficPolicy` 求 Plan，也不复制 F02/F03/F04 判定。
- F01 成功才调用一次 `InstallEffectiveConfig(ctx, input.Runtime, EffectiveInstallInput{RevisionID: manifest.RevisionID, Core: input.Core, CompleteConfig: complete, Plan: plan})`。已有 Install 完成 Prepare→真实候选检查→Stop→唯一文件置入→Start；本片不重复检查或启动。成功结果包含同次收到的路径/manifest、未过滤 `CompleteConfig`、原始七字段 `TrafficPolicyJSON` 与完整 typed policy、Plan，以及有效 JSON/检查/停止/启动事实。调用方只在 `err == nil` 时可将这些值连同实际 API endpoint 交 F05；F05 production caller、策略提交、保留原始来源、running/结果记录及必要失败恢复仍后继。
- 错误用 `%w` 保原 cause，并明确 `read`、`target`、`input`、`policy`、`evaluate` 或 `install` 外层阶段；`FailurePhase` 仅在错误时填写，内层 Install 的 `prepare/write/check/stop/install/start` 阶段原样保留。前段失败不返回可用候选/Plan且零 Stop；F01 错零 Plan；安装错保同次已核来源/策略/Plan和 `EffectiveInstallResult` 的实际检查、Stop/Start 快照、`ConfigReplaced`，不把置入或正 PID 冒称完整 Apply。错误文本不输出认证 JSON/凭据。本片不写 policy/counter/running/F16 或新来源存储，不自动恢复、重试、加锁或缓存。

## 精确允许路径与必要证明

- Worker 只**新增** `internal/node/deploy/install_matched_bundle_config.go`、`internal/node/deploy/install_matched_bundle_config_test.go`、`internal/node/deploy/install_matched_bundle_config_integration_test.go`，并更新**本任务文件**的实施/验证/Reference 证据；可只用必要的测试文件。PM 独占 `docs/pm/PM08/README.md`、Issue/tracking、唯一 PR/验收合并。现有 deploy provider、quota/xray/shared/state/migrations、Agent/IPC/周期/F12、`go.mod/go.sum`、global docs/catalog 都只读。确需改现有 deploy 直接文件，先报准确路径、原因、影响供 PM 沿原链确认；无新业务删除授权，不扩大旧 F05 单项许可。
- 一个定向真实场景：生产 `BuildMatchedPolicyBundle` 产出的 wire、生产 Node `OpenStateDB/MigrateStateDB`、Meta `node.id`、`CounterRepo` 准确 node 周期计数与固定官方 Xray `26.7.28/5ca6f4b`。故意保留**相异**旧持久七字段 policy 与旧 running 记录；让 cycle 与 lifetime/raw 数值不同，候选 A/B 和显式 `now` 形成可观察的混合有效用户，真实 Install 后核有效文件及受控 Core 用户、原始认证 JSON 与候选策略仍完整，旧 policy/counter/running 记录及 DB 写入数不变。旧策略若被错读，结果须明显不同。
- 定向证明错误边界：错误目标或不完整策略这样的输入失败、官方 `-test` 配置拒绝，均保旧有效文件/服务且零 Stop；一次真实 Stop 后的启动错误保外层 `install`、内层 `start`、原 cause 与 `Install.ConfigReplaced`/检查和运行部分事实。可复用既有受控 `systemctl` harness，但须明确它隔离宿主且**不是**生产 systemd/Agent 绑定部署证明。按新增行为跑必要测试、`gofmt` 和 `git diff --check`；不重跑旧片全矩阵。若需把成功结果交已有 F05 作组合证明可以调用，但不得声称本片新增了 F05 的生产 caller。

## Reference 与后继接口

- PM 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-99`：`-test` 在 `server.Start` 前退出，故候选检查与真实启动分开；Worker 实施前同版实读。
- PM 实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-238,1355-1412` 与 `internal/xray/process.go:577-660`：从本次配置/限制构造有效用户后单文件置入与启动。采用同次原始输入→有效候选→真实运行；不复制其商业 DB、忽略错误、全局锁或热应用失败 restart fallback。Worker 记录自己实读与取舍。
- 后继 F05 输入为本结果 `Plan`、`Manifest.RevisionID/CoreType`、`CompleteConfig`、`Install.EffectiveConfig/RebuiltStatus`、`Install.Core` 及 caller 实际 API 地址；后继策略提交使用原 `TrafficPolicyJSON`，`RetainAppliedBundle` 使用原 `ReceivedPath` 和真实已确认运行观察。两个调用都**不在本片执行**。全局 catalog 由 Supervisor owner 集成；PM 收口给出 N08-F06 输入/输出/调用边精确更新建议并维护本领域 current。

## Worker 实施与 PM 验收

待 Worker 在此写实际 thread/turn、提交、路径、定向验证与 Reference；PM 在固定 PR head 独立验收并补领域状态。消息箱入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享运行箱 `/work/xui/.local/role-mailbox/state.sqlite3`；按 `docs/core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑` 显式回执/报告/交付，不启动父 turn。PM 发布的相关文档在 Worker 仍未完成时须按 `docs/core/GITHUB.md#相关文档的及时同步` fetch/read/集成，回执所读 blob 与实际集成 commit。
