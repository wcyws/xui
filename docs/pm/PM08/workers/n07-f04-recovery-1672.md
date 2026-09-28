# N07-F04 已确认配置恢复与当前限制重施加最薄片

Issue [#1672](https://github.com/wcyws/xui/issues/1672)，PM08 tracking [#41](https://github.com/wcyws/xui/issues/41)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。本人 `WORKER-PM08-1672`，直接上级 `PM08-1672`，再上级 `SUPERVISOR`。唯一产品分支 `codex/pm08-n07-f04-recovery-1672`；PM 分配干净 detached `/work/xui/.worktrees/pm08-n07-f04-recovery-worker-1672`，冻结合同前置为 clean `e002dea3` 与已实际读入全局文档的 `55dfcb22`；冻结提交和实际 thread/turn 由 PM 启动后在本文件登记。PM 的 assigned 树为 `/home/capi/.codex/worktrees/node-traffic/xui`。

## 本片结果与边界

本片交一个可调用的 `RestoreConfirmedConfig`，属于 N07-F04 必要恢复子能力。它在 caller 独占的应用窗口内，按持久的旧已确认运行 revision 取回原始完整 Core JSON，用**此时节点已下发的最新完整策略**与同库准确节点周期计数重新评估限制，复用已交 `InstallEffectiveConfig` 检查、停止、置入和启动旧配置，再用已交 N06-F05 对该次真实 Core boot 重新施加全部当前限制。只有启动和限制均成功才回报 `Restored=true`。`ReadCurrentBundle` 因此得到本片第一个生产读取 caller；其可读性仍不代表 Core 已恢复。

这四个动作在恢复成功语义下不可再拆：只有读源/评估没有真实 Core；只有启动会重新带入被限制用户；只有 F05 不知道旧认证来源。它复用现成 provider，不重做来源、候选准备、安装、F01/F05、策略提交或成功 running writer。若最新七字段策略的身份、入站或成员与旧完整配置不匹配，既有准备/F05 严格报错，不能从旧 Bundle policy、过滤后的有效文件或 Plan 猜认证、默认放行或改写成员。

完整 N08-F06 `ApplyBundle` 仍须选择何时恢复、判断 `unchanged/restored/unavailable`、保存失败运行结果及返回阶段；N08-F07 失败 writer、Agent/IPC、日常 Core/maps 配对、周期/F12仍后继。本片不直接调用新 Bundle 安装、不写 `RunningConfigRepo.Upsert` 或完整 `NodeApplyResult`，也不凭旧 running 行/正 PID/原始源宣称外层 Apply ready。旧确认行必须在外层选择恢复前仍指向旧 revision；若已经记录了新成功 revision，外层不得把新行当旧源交本函数。恢复失败可留下已发生的文件/Core/F05 部分动作，由外层记录实际结果；本函数不自动再试或恢复第二次。

## 冻结 API 与数据流

只新增 `internal/node/deploy/restore_confirmed_config.go` 的内部服务：

```go
type ConfirmedConfigRecoveryInput struct {
    StateDBPath        string
    Running            *stateslots.RunningConfigRepo
    Core               xray.ConfiguredCore
    NodeID             string
    PolicyReader       quota.FullTrafficPolicyReader
    Counter            quota.NodeCounterReader
    Now                time.Time
    Runtime            EffectiveInstallRuntime
    EnforcementRuntime quota.EnforcementRuntime
    Reports            *enforcement.EnforcementRepo
    APIAddress         string
}

type ConfirmedConfigRecoveryResult struct {
    RevisionID   string
    CoreType     string
    CoreVersion  string
    Core         xray.ConfiguredCore
    Plan         quota.EnforcementPlan
    Install      EffectiveInstallResult
    Enforcement  quota.ApplyReport
    FailurePhase string
    Restored     bool
}

func RestoreConfirmedConfig(ctx context.Context, input ConfirmedConfigRecoveryInput) (ConfirmedConfigRecoveryResult, error)
```

`Running`、`PolicyReader`、`Counter`、`Reports` 来自同一已迁移生产 Node DB；`StateDBPath` 是该 DB 文件路径。`NodeID` 由 caller 的真实 Node Meta 提供，`Core` 是实际 binary/唯一有效 config path，`APIAddress` 来自真实 Agent 配置，`Now` 是显式评估时刻。`Runtime` 用既有受控 Stop/Start provider，`EnforcementRuntime` 用实际 Core 的 F05 provider；生产可由 `xray.NewRuntimeStatusProvider()` 满足相应接口。caller 持应用独占窗口，保证这些输入与同一节点/Core 绑定；本片不新建 DB、锁或策略快照。必要依赖、非空 NodeID/API 地址与非零 Now 在任何配置副作用前检查，失败为 `input`；不重复已有 provider 的逐字段校验或 Core 观察。

1. `ReadCurrentBundle(StateDBPath, Running, Core)` 每次经生产 `Running.Get()` 选旧已确认 `RunningRevisionID` 的不可变原 wire，匹配持久 Core 路径和 v2 manifest，得完整未过滤认证 JSON。失败为 `source`、零可用配置，不读当前有效过滤文件或其他 revision。保存 `RevisionID/CoreType/CoreVersion/Core` 到结果；完整 JSON 只在内部传递，不放进新结果或错误文本。
2. `quota.EvaluateAllPolicies(ctx, NodeID, PolicyReader, Counter, Now)` 读取**当前**完整七字段 singleton 和准确 node `CycleUsage` 一次，得本次 Plan。失败为 `evaluate`，保旧源标识与原 cause，零配置动作；绝不使用旧 Bundle 附带 policy 或补默认值。与旧配置匹配由已交准备/F05 执行，错配在实际阶段失败。
3. `InstallEffectiveConfig(ctx, Runtime, EffectiveInstallInput{RevisionID: source.RevisionID, Core: source.Core, CompleteConfig: source.CompleteConfig, Plan: plan})` 复用准备、官方候选检查、Stop 零 PID、唯一文件置入、受控 Start/真实正 PID。失败为 `install`，保原 `EffectiveInstallResult` 中的检查/停止/置入/启动事实及 `%w` cause；不运行 F05。
4. 仅安装成功，以**同一**源、Plan、安装结果/Core/有效 JSON、真实 `RebuiltStatus`、APIAddress 调一次 `quota.ApplyEnforcementPlan(ctx, EnforcementRuntime, Reports, request)`。F05 自行核有效文件、真实用户/boot并写当前限制报告。失败为 `enforcement`，保启动事实、F05 已完成动作/已提交行和原 cause，`Restored=false`。F05 无错后才 `Restored=true`、`FailurePhase=""`；这仅证明旧配置在本次恢复调用中真实运行且本次当前限制完成，不持久化外层失败状态或更改策略、counter/raw baseline。

任何阶段错误都用 `%w` 保留直接 provider/系统 cause，不在日志或错误中输出完整配置、认证、策略 JSON。可读旧行、文件置入、PID 或 F05 部分报告均不单独置 `Restored=true`。

## 允许路径与最小证明

- Worker 只新增上述生产文件和 `internal/node/deploy/restore_confirmed_config_integration_test.go`，并在**本任务文件**补实现、Reference、取版和定向验证证据。PM 独占 README、#1672/#41、唯一 PR、独立验收、合并、下游交接与 Worker 收口。既有 `deploy` provider/测试 helper 默认只读；`state/slots`、`xray`、`quota`、共享 contracts、migrations、Agent/IPC、`go.mod`/`go.sum`、global/catalog 和其他 owner 均无写权限。确需跨路径或改现有 provider，先向 PM 给具体必要性和最小建议；新业务删除沿 PM→Supervisor 请用户确认。
- 以生产持久 revision/Bundle builder 保存旧原 wire、生产迁移 Node DB/Running/最新七字段 policy/准确 Counter/F01、固定官方 Xray `26.7.28/5ca6f4b` 和既有受控 Start harness 证明一条真实状态转换：旧配置已确认、后续候选真实失败或已停止/替换、调用新入口后 Core 实际重启为旧来源、F05 `Complete`/真实用户与最新限制一致。旧 Bundle policy 与当前限制须有可观察差异（例如最新 B 资格拒绝旧来源允许者）；有效文件过滤，原 source 保完整 `auth/email/level`；当前 policy、counter 的 cycle/累计/raw baseline 保持。受控 Start 仅隔离宿主，不称生产 systemd/Agent；无 `XRAY_BINARY` 的 SKIP 不计 Core 通过。
- 一次代表性真实恢复失败须在新入口保 `FailurePhase`、`Restored=false`、已发生的安装或 F05 部分事实及可 `errors.Is/As` 的原 cause。优先让实际 SQLite F05 写入在前一行成功后失败，以证明启动后限制未完成不能报 restored；若所需 setup 不最薄，可选真实 Core 启动失败，但仍要证明源/Plan/检查/置入的阶段事实。无需逐阶段穷举。
- Worker 提交精确 clean 产品/任务证据 commit、允许路径、定向命令与 PASS/FAIL/SKIP、已知边界，经原消息箱 `report --kind delivered` 并自然 final。PM 在固定 head 独立验收。发布的相关文档由在途 Worker fetch/read/集成并回执源 commit/blob 与自己实际集成 commit；已收口者不重启。catalog 由获授权全局 owner 集成，PM 给精确 Function 字段及实际调用边建议。

## 本轮 PM 实读 Reference 与 Worker 起点

- `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/run.go:73-108`：`-test` 在 `server.Start` 前退出，配置检查不能证明真实监听/运行。采用已有检查与真实 Start/F05 分证，不以 PID 单独报恢复。
- `1Panel-dev/1Panel@e7ef35740ccd5ea026e091ee15168a2ba35ab923`，`agent/app/service/nginx.go:52-170`、`nginx_utils.go:241-260`：单配置文件的读取、覆盖、运行状态是不同动作；检查/reload 失败写回旧文件时忽略写错且不重查旧进程。采用读源与真实恢复确认分开，不照搬其回写即恢复或 Docker 流程。PM 仅用单命令 `safe.directory` 核 commit，未改全局配置。
- `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/xray.go:145-238,1355-1412` 与 `internal/xray/process.go:577-660`：从持久成员/模板构造原始完整输入，写单有效文件再运行。采用原始认证来源与过滤文件分离，不复制面板 DB、全局锁、忽略错误或热失败 restart fallback。Worker 实际读适用源码并记录采用/拒绝依据。

启动从 assigned cwd 的 [docs/README 唯一链](../../../README.md#唯一启动链)进入 Worker route；职责/模型/任务决策按 [DELIVERY](../../../core/DELIVERY.md)，提交/取版按 [GITHUB](../../../core/GITHUB.md)，正式通信、回执和收口按 [CODEX_ROLE_WORKFLOW 通信章节](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`、入口 `/work/xui/tools/role-mailbox/role-mailbox`；Worker 不读/管理/等待 Zcode。冲突暂停冲突部分并沿 Worker→PM08-1672→SUPERVISOR 纠正，其他独立工作继续。

## Worker 实施与 PM 验收

待正式 Worker 实施与固定产品验收后填写，不把冻结或 Draft PR 当交付。
