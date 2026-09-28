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

Worker 原生 thread `01a0e8ef-c557-70f0-9321-368fdac2613e` / 首 turn `01a0e8ef-c624-7471-982f-2b9e5cdb3f54` 已实核 `gpt-6-sol/high`、danger-full-access/never、capi 自有环境与干净 detached 冻结 HEAD。PM README-only 启动回执 `912f0a7a5981d822cdbf226b137e9fd50b708cf9` 已 fetch、读 blob `f1e6137c4e6545a54d16c95d761c0aff66c6dbd9` 并在本树 fast-forward 集成；task blob `8e03f34e68419d983b0156311b47c48f6898d6a1` 在集成时未变，消息箱指令 `pm08-1637-readme-start-912f0a7a` 已 handled 回执。

实施新增 `internal/node/deploy/install_matched_bundle_config.go` 与 `install_matched_bundle_config_integration_test.go`：一次读收到的 wire 并解公共 Bundle，以生产 Node meta 核目标；只接收完整原始 Core JSON 对象和严格七字段策略，以本次候选值的窄只读 reader、注入的生产 Node counter 与显式时间调 F01，成功才交既有 Install。错误外层阶段为 read/target/input/policy/evaluate/install，安装错误保同次来源/策略/Plan 与内层检查、Stop/Start、置入事实；前段错误零候选/Plan、零 Stop。没有策略、counter、running/F16 或来源写入。

定向验证：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestInstallMatchedBundleConfig' -count=1 -v -timeout=180s`，1 PASS、0 FAIL/SKIP；`/home/capi/.local/go1.27.1/bin/gofmt` 与 `git diff --check` 通过。测试用生产 Controller DB migration/已持久 revision 与 `BuildMatchedPolicyBundle`、生产 Node DB migration/`node.id`/`CounterRepo`；旧七字段 singleton A=5，候选 A=15，准确 CycleUsage=8 而累计=1000、raw=400/400，旧 running revision 另值。真实候选 F01 得双协议各一允许一拒绝，官方 Xray `26.7.28/5ca6f4b` 检查并受控安装，运行用户各减至一；原始认证 JSON/候选完整策略保留，旧 policy/counter/running 及 `total_changes()` 不变。缺准确 counter 保 `sql.ErrNoRows` 和零 Plan，错误目标/四字段策略拒绝均零 Stop；官方 `-test` 拒绝保旧文件/PID、零 Stop；真实 Stop 后端口占用致 Start 失败保外层 `install`、内层 `start`、`*exec.ExitError` 和 `ConfigReplaced`/检查/停止快照。受控 `systemctl` script 仅隔离宿主，不证明生产 systemd/Agent 绑定部署。

Reference 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-99`：`-test` 在 `server.Start` 前退出，采用候选检查先于真实 Stop/Start。实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-238,1355-1412`、`internal/xray/process.go:577-660`：采用本次配置/限制决定有效用户后单文件置入并启动；不复制商业 DB、忽略错误、全局锁或热应用失败 restart fallback。

PM 已对固定产品 head `39a48dd18679ac0fcfa0cccaf650862d9f9968fe` [独立验收](https://github.com/wcyws/xui/pull/1642#issuecomment-5874731381)：逐行核新增生产组合与数据流，独立复跑上述定向真实验证，并核 `gofmt`、`git diff --check` 和允许路径。Worker delivery #325 已接受；原 turn 自然 completed/error=null 且 final 已定向核实。后继负责 F05 production caller、匹配策略提交、原始来源保留、running/结果记录与必要失败恢复，不称完整 Apply/ready。消息箱入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享运行箱 `/work/xui/.local/role-mailbox/state.sqlite3`；按 `docs/core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑` 显式回执/报告/交付，不启动父 turn。PM 发布的相关文档在 Worker 仍未完成时须按 `docs/core/GITHUB.md#相关文档的及时同步` fetch/read/集成，回执所读 blob 与实际集成 commit。

## 全局 catalog 精确交接（Supervisor owner）

- `active_function_ownership.csv` 的 `N08-F06` 行保持完整 `ApplyBundle(path) → NodeApplyResult` 目标与规划 `calls`，在 `responsibility`/`state_contract` 补已交 `InstallMatchedBundleConfig` 内部阶段：一次收到的 Bundle v2 →生产 Node 目标→同版原始完整 Core JSON/七字段策略→候选 reader + 准确 Node `CycleUsage`/显式 now 的 F01→既有 Install；在 `input`/`output` 补上面精确 `MatchedBundleInstallInput`/`MatchedBundleInstallResult` 字段，在 `debug_event` 补外层 `FailurePhase` 与内层 Install 真实阶段/cause/部分事实，在 `test` 补 [#1642 固定产品验收](https://github.com/wcyws/xui/pull/1642#issuecomment-5874731381)。`implementation_rule` 保持本片不写策略/counter/running/来源、不接 F05、不恢复/宣称 ready。
- 同表 `N07-F04` 行的 `state_contract`/`responsibility` 将“Install 上层缺失”精确改为“#1637 已有 N08-F06 内部候选 Bundle caller；完整 Apply→F05 production caller/提交/恢复仍缺”。`N06-F01` 行的 `state_contract`/`test` 可记 #1637 已由生产内部 caller 注入同次真实候选策略和生产 Node `CounterRepo`，纯评估合同与 PM10 判定逻辑不变。`FUNCTION_CONTRACTS.md` 的 N08-F06/N07-F04/N06-F01 相应字段同义同步，并将 N08-F06 的来源子片接口索引增本任务链接。
- `active_call_edges.csv` 已有 `N08-F06→N08-F02`（本片真实目标验证）、`N08-F06→N06-F01`（真实 F01）和 `N08-F06→N07-F04`（真实 Install）行，无需重复加边；在合同文本注明本片实际消费即可。表中 `N08-F06→N08-F01/F03/F04/F05/F07/F08` 等规划边不因 #1637 标为本片实际调用；完整 Apply/F05/Agent 仍后继。
