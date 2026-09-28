# N08-F06：同次安装和限制确认后提交匹配策略

## 冻结任务

- Owner `PM08-1651`，直属 `SUPERVISOR`（thread `01a0e91f-68c3-73d1-b055-da93448d5279`）；Function [#1651](https://github.com/wcyws/xui/issues/1651)，[tracking #41](https://github.com/wcyws/xui/issues/41)。唯一产品分支 `codex/pm08-n08-f06-policy-commit-1651`，产品起点 #1653 merge `29573a40a9ad46c150050658ba226808670c2790`，已读并集成 #1655 纯全局文档为 `4a5cc3000bdeaacd02137041c005ce703425be12`。Worker 由 PM 在 `/work/xui/.worktrees/pm08-n08-f06-policy-commit-worker-1651` 分配干净 detached 树，从本任务发布的冻结提交启动；本人消息箱 `WORKER-PM08-1651`，直属 `PM08-1651`（thread `01a0e929-cc5a-70b1-aeb6-bfe0bdad7b10`）。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`。
- 本片是 N08-F06 的不可再拆最小生产组合：现有同次 Bundle 安装与 F05 限制确认均成功，才向既有 N08-F04 提交同版完整七字段策略；策略写错仍须返回前两阶段真实事实和原错误。完整 `ApplyBundle` 的原始来源持久保留、运行结果记录、必要失败恢复和 Agent/IPC ready 均由后继接续。PM 独占 Worker 管理、固定产品独立验收、唯一产品 PR 合并与收口；Worker 只实施本片和最小证据。
- Worker 从实际 assigned cwd 的 `docs/README.md` 唯一链完整读 `USER_REQUIREMENTS`、`DELIVERY`，本文件为 Worker route。按任务读 `PRODUCT` 中心保存与节点应用/两层限制/Core 边界，`ARCHITECTURE` 总体/Node owner/单配置/依赖方向，catalog 完整 N08-F06/N08-F04/N03-F23/N06-F05/N07-F04 与真实直接调用；完整读 `docs/archive/2026-09-29_POLICY_COMMIT_CONTINUATION.md`，仅为本次衔接。按动作读 `GITHUB` 和 `CODEX_ROLE_WORKFLOW`，Worker 不读/管理/等待 Zcode。冲突沿 Worker→PM08-1651→SUPERVISOR；普通技术先核适用 Reference 自主解决。

## 输入、输出与调用顺序

仅新增 `internal/node/deploy/install_matched_bundle_policy_commit.go` 中的薄入口，保留现有 Install/F05/F04 公开行为：

```go
type MatchedBundlePolicyCommitInput struct {
    Enforcement MatchedBundleEnforcementInput
    PolicyStore TrafficPolicyStore
}

type MatchedBundlePolicyCommitResult struct {
    Matched      MatchedBundleInstallResult
    Enforcement quota.ApplyReport
    Policy      PolicyApplyResult
    FailurePhase string
}

func InstallMatchedBundleWithPolicyCommit(ctx context.Context, input MatchedBundlePolicyCommitInput) (MatchedBundlePolicyCommitResult, error)
```

- `Enforcement.Install` 保持真实收到的 `ReceivedPath`、生产 Node target/准确周期 `CounterRepo`、显式 `Now`、真实 Core binary/config 与受控安装 runtime；`Enforcement.Reports` 为 caller 从**已迁移生产 Node DB**构造并持有的 `EnforcementRepo`，`EnforcementRuntime` 与 `APIAddress` 指向同次实际 Core。`PolicyStore` 由 caller 从该 DB 构造生产 `trafficpolicy.NewRepository(db)`；接口沿用 `TrafficPolicyStore`。上层持独占窗口、revision/Core/API/boot 配对和旧配置及恢复上下文；本入口不自行打开 DB、读旧 singleton、重读 Bundle 或重算 Plan。
- 缺 `PolicyStore` 在安装前以 `FailurePhase="input"` 拒绝，零安装/F05/策略写入。随后只调用一次 `InstallMatchedBundleWithEnforcement(ctx,input.Enforcement)`，把其 `Matched` 和 `Enforcement` 两阶段结果原样带回；其 input/install/enforcement 错误沿原 `FailurePhase` 和 `%w` 保 cause，**零 N08-F04 调用**。`Matched` 中的 `ReceivedPath/Manifest/CompleteConfig/TrafficPolicyJSON/typed policy/Plan/Install` 以及 F05 的真实 `Actions/Recorded/CoreBootID/Complete` 等部分事实不丢失。
- 仅前两阶段 `err == nil` 才调用一次 `ApplyPolicyDocument(ctx,result.Matched.TrafficPolicyJSON,input.PolicyStore)`。这个 JSON 来自同次收到的完整七字段 Bundle，而非已过滤有效 JSON、旧 singleton 或 Plan 的反推值；现有 F04 strict decode/Validate 和 PM10 F23 单次 singleton 写负责提交。成功返回 `Policy{Applied:true}` 且 `FailurePhase=""`；真实写错返回 `FailurePhase="policy"`、`Policy{}`、成功安装和真实 F05 报告，用 `%w` 保原 SQLite cause，旧 singleton 与 counters 保持。本片不做跨阶段事务、rollback、自动恢复、重试、锁或缓存。
- `Policy.Applied`、`Enforcement.Complete`、正 PID 都不是完整 Apply ready。安装/F05/策略失败后由上层依据真实结果执行必要恢复；完整 Apply 失败最终必须有真实恢复结果。本片不写原始来源、running/result，也不暴露 Agent/IPC、周期或 F12。

## 允许路径、证明和交接

- Worker 只新增上述 Go 文件及直接必要的 `internal/node/deploy/install_matched_bundle_policy_commit_integration_test.go`，并在**本任务文件**补实际实施、Reference、版本和最小验证证据；PM 独占 `docs/pm/PM08/README.md`、#1651/#41、唯一产品 PR/验收/合并。现有 deploy provider、quota/xray/shared/state/migrations/Agent/IPC/go.mod/go.sum/global catalog 全只读。确需扩大写入路径或删业务代码，给 PM 准确路径、作用、原因与影响沿原链判断；旧 F05 单项删除授权已交付，不在本片扩大。
- 一条定向官方 Xray `26.7.28/5ca6f4b` 场景：复用生产 `BuildMatchedPolicyBundle`/已持久 revision 和已迁移生产 Node DB/meta/准确 `CycleUsage` fixture，以**新增生产入口**经历 Install→F05→F04；实际有效文件/Core 用户、F05 boot/报告对应同次 Plan，`Matched` 保原始认证 JSON、原 `TrafficPolicyJSON` 与 `ReceivedPath`；生产 singleton 重开取得同版**完整七字段**策略，Node 计数保持。受控 Start harness 仅隔离宿主；不代表生产 systemd/Agent。
- 同一新增链证明：真实安装检查失败和真实 F05 SQLite 报告失败均不提交策略，旧 singleton 保持；在安装/F05 均成功后令**真实 SQLite** `current_traffic_policy` 更新失败，仍返回成功安装、真实 F05 报告、旧 singleton、原 SQLite cause 和 `FailurePhase="policy"`。可复用既有生产 fixture、`current_traffic_policy` 触发器方式及定向测试，不重跑前片全部矩阵。无 `XRAY_BINARY` 为预期 SKIP，不能计为有官方 Core 通过；按需 `gofmt`/`git diff --check`。
- PM 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go:73-108`：`-test` 在 `server.Start` 前退出，故检查通过与真实启动/限制/策略保存分别取证。实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go:145-238,1355-1412` 与 `internal/xray/process.go:577-660`：采用本次受限配置、唯一文件和实际运行核验；不复制商业 DB、忽略错误、全局锁、热应用失败 restart fallback。Worker 自己实读适用源码，记实际 commit/文件及取舍。
- 交付时 Worker 在本文件补 exact 产品/证据提交、实际路径、定向命令与通过/失败/跳过数、真实错误事实和仍缺边界；通过原消息箱 `report --kind delivered` 给 PM，不启动父 turn。PM 的相关文档发布时，仍在途 Worker 依 `GITHUB#相关文档的及时同步` fetch/read/集成，回执具体 blob/HEAD。global catalog 由获授权集成者维护；PM 收口给 Supervisor 精确 Function/字段/既有边建议。

## Worker 实施与最小验证

- 在 clean detached `4ed9a6340b87aaa04b763c4952fb8fd1a34be15d` 起步，PM 的 README-only 启动记录 `7dad450ebc257f9d5d4571513a33c0a9ca7aba62` 在本片在途时 fetch、实读并 cherry-pick 为 detached `919ba45b946151e3723aec352903c90dbca06393`；集成后 README blob `648a38678426dcdb1650e1b403a575fff97f053d`、本任务 blob `3f5a3b56aa8da49b9aa8ea11a77cae2bd12702bf`，已向 PM 消息箱回执。该更新只记启动，未变更冻结行为。产品提交为 `a03cb38daa276587dda16d26c2436ced2fe01708`，只新增下述两个 Go 路径；任务证据原提交 `c1764d3cf670406c55869582fc67051b16c7475d` 已向 PM 消息箱交付，并在唯一产品分支集成为 `16796a2b5760aa7388ac1eb316076065328cbbbc`。
- `internal/node/deploy/install_matched_bundle_policy_commit.go` 新增冻结签名的内部入口：先核 `PolicyStore`，调用现有 `InstallMatchedBundleWithEnforcement` 一次，原样传回 `Matched` 与真实 `Enforcement`；仅 `err == nil` 时以原 `Matched.TrafficPolicyJSON` 调 `ApplyPolicyDocument` 一次。阶段为 `input/install/enforcement/policy`，错误均用 `%w` 保留 cause；策略写错时 `Policy{}`，前两阶段成功事实保留。未打开 DB、读取旧策略、重算 Plan、跨阶段回滚或声明完整 ready。
- `internal/node/deploy/install_matched_bundle_policy_commit_integration_test.go` 复用生产 `BuildMatchedPolicyBundle`、已持久 Controller revision、已迁移 Node DB/meta 与准确 `CycleUsage=8`、生产 `trafficpolicy.NewRepository(db)` 和 F05 `EnforcementRepo`，经新增入口跑 pinned 官方 Xray `26.7.28/5ca6f4b`。成功路径核原始双协议认证 JSON、实际有效文件和 Core 用户/boot、与同次 Plan 相符的 7 条已写 F16 报告；同版完整七字段策略从重开 Node DB 读回，counter 原样。缺 store 在安装前拒绝；真实官方配置检查 exit 23 保旧策略且零 Stop/F05；真实 F05 SQLite node 报告写失败保成功安装、boot、6 条已提交部分报告和旧策略；真实 SQLite `current_traffic_policy` 更新失败保成功安装、完整 F05 报告、旧策略/counter 和原 `*sqlite.Error` cause。受控 Start harness 只隔离宿主 unit，不证明生产 systemd/Agent。
- 定向命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/deploy -run '^TestInstallMatchedBundleWithPolicyCommitProductionBundleAndCore$' -count=1 -v`：1 顶层 PASS、0 FAIL、0 SKIP（官方版本命令实核 `Xray 26.7.28 / 5ca6f4b`）。`/usr/local/go/bin/gofmt` 已执行，`git diff --check` 通过。无 `XRAY_BINARY` 的 SKIP 不计官方 Core PASS。
- Reference 实读：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go:73-108` 显示 `-test` 在 `server.Start()` 前退出；因此分别验证检查、启动、F05 与策略行。`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-238,1355-1412` 与 `internal/xray/process.go:577-660` 显示按持久成员/限制构造配置、原子写单文件并启动；本片采用同次受限配置与实际 Core 核验，不复制其商业 DB、忽略错误、全局锁或热应用失败 restart fallback，未复制源码。
- 遗留：原始来源持久保留、运行结果记录、必要失败恢复与 Agent/IPC 入口由后继完成；上层持同次 revision/Core/API/boot、独占应用窗口和恢复上下文，完整 Apply 失败最终须给真实恢复结果。本内部返回值不表示完整 Apply ready。

## PM 固定产品验收

PM 在唯一分支固定产品 `b086c0c569ce4808f655a3b29bc43ca63a5fbfba` 独立核新增 45 行生产入口和直接测试的数据流：Worker 原产品 `a03cb38daa276587dda16d26c2436ced2fe01708` 的入口/测试 blob 与固定 head 完全相同，分别为 `112683dbb6ba0f8bf0032f9c6a70da5310b3086e`/`5a2af09a779fcddd1a291d68e4f4e9ad47fe73d8`。PM 用明确 pinned 官方二进制在该 head 运行 `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /usr/local/go/bin/go test ./internal/node/deploy -run '^TestInstallMatchedBundleWithPolicyCommitProductionBundleAndCore$' -count=1 -v -timeout=180s`：1 顶层 PASS、0 FAIL、0 SKIP；`gofmt -l` 无输出、`git diff --check` 及允许路径通过。真实成功与三个错误边界、受控 Start harness 限制见 [PR 固定验收](https://github.com/wcyws/xui/pull/1656#issuecomment-5875762297)。Worker delivery #339 已据此 accepted；原首 turn 自然 completed/error=null，末项 final 已核。产品合并、归档和精确资源终态由 [tracking #41](https://github.com/wcyws/xui/issues/41) 记录。

## 给获授权全局 catalog 集成者的精确建议

- `docs/catalog/FUNCTION_CONTRACTS.md` 的 **N08-F06** `Responsibility/Input/Output/State / side effect/Result / debug/Minimal verification` 与 `active_function_ownership.csv` 同行 `responsibility/input/output/state_contract/debug_event/test`：加本片 `InstallMatchedBundleWithPolicyCommit(ctx, MatchedBundlePolicyCommitInput{Enforcement MatchedBundleEnforcementInput,PolicyStore TrafficPolicyStore}) -> MatchedBundlePolicyCommitResult{Matched MatchedBundleInstallResult,Enforcement quota.ApplyReport,Policy PolicyApplyResult,FailurePhase}`。只在既有同次 Install/F05 都 `err=nil` 后，把保留的完整 `Matched.TrafficPolicyJSON` 交 F04 一次；缺 store 在安装前拒绝，安装/F05 错零策略提交，策略写错保成功安装/真实 F05/旧 singleton 与 counters/原 cause。加 [#1656 固定产品验收](https://github.com/wcyws/xui/pull/1656#issuecomment-5875762297) 和官方 Xray 1 PASS/0 FAIL-SKIP；完整 Apply 的来源/运行记录/必要真实恢复和 Agent/IPC 仍缺。
- 两表 **N08-F04** 的 `State / side effect`/`state_contract` 与 `Minimal verification`/`test`：删“上层匹配策略 production caller 尚缺”的旧事实，记 #1651 F06 仅在同次安装/F05 成功后以原策略 JSON 调既有 strict decode/Validate→同一 PM10 singleton；F04 自身兼容四/七字段及 `Applied=true` 仅表示保存的合同不变。**N06-F05** `State / side effect`/`state_contract` 中“匹配策略提交仍缺”改为“#1651 上层内部 caller 已接通；F05 `Complete` 仍非完整 Apply ready”。**N07-F04** 若 `Responsibility`/`State / side effect`/`state_contract` 仍泛称提交缺失，应精确改为“#1651 上层匹配策略提交已接，来源/运行结果/必要失败恢复仍缺”；其 Install 自身不写 policy 的合同保持。**N03-F23** 的 singleton 签名、owner、单 statement 与错误语义不变，本片通过既有 F04 消费。
- `docs/catalog/active_call_edges.csv` 已有 **N08-F06→N08-F04** 和 **N08-F04→N03-F23** 行；只在两表合同文字标明本片实际消费，**不新增重复边**。N08-F06→N06-F05/N07-F04/N06-F01 的前片实际消费保持；N08-F06→N08-F01/F03/F05/F07/F08/N03-F07 等规划边不因本片冒称已调用。catalog 永久 ownership 未变，本任务不越权修改 global 文件。
