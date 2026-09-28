# N07-F04 有效候选检查、唯一文件置入与受控启动

## 冻结任务

- Owner `PM08-1628`；唯一 Worker `WORKER-PM08-1628`；产品 [#1628](https://github.com/wcyws/xui/issues/1628)、[tracking #41](https://github.com/wcyws/xui/issues/41)。唯一分支 `codex/pm08-n07-f04-effective-install-1628`，原基线 `3d1b3b2db1cc2b7fc14a15a84924b55024d772d1`；已实际快进取得全局 [#1632](https://github.com/wcyws/xui/pull/1632) `1cd23ab407bbd04d4443bdc691f38aed55fe425b`。Worker 分配干净 detached `/work/xui/.worktrees/pm08-n07-f04-effective-install-worker-1628`，从冻结 `8780c3c1b615792bfdbdeace53e5cae2c028cab5` 启动；实际 thread `01a0e8c8-12d5-79d0-9e1a-3139cb9cd3dd`、首 turn `01a0e8c8-13a3-7e20-8a69-879e92fe07ee` 已核 `gpt-6-sol/high`、danger-full-access/never。已 fetch/read/fast-forward README-only `0fc8a3edd66826a635c069b1ca4c7a71e895cfbd`，README blob `4aea39ceb84e9636b1351abe9444bd0ef878a75e`、冻结 task blob `cceb9542f84476478145b6f4d04bf8fae7a439f6`，handled 回执 #316。
- 本片是不能再拆的 N07-F04 必要组合：有效用户内容若未在同一次调用中准备并检查，后续文件和启动结果无法给 F05 提供可信的同次候选。本片不叫完整 `ApplyRunningConfig` 或 `ApplyBundle`。
- 入口为实际 assigned 工作树的 `docs/README.md` 唯一启动链。Worker 读本任务、`docs/core/PRODUCT.md` 的中心保存与节点应用/两层限制/Core 扩展，`docs/core/ARCHITECTURE.md` 的总体框架/Node ownership/单生成路径/依赖方向，catalog N07-F04/N08-F06 及直接 N07-F03/N04-F02/F03/N06-F05 完整适用合同，再核实际代码和下列 Reference。冲突沿 Worker→PM08-1628→SUPERVISOR；普通实现选择先读 Reference 自主解决。Worker 不读、管理或等待 Zcode。

## API 与调用边

在 `internal/node/deploy/install_effective_config.go` 新增：

```go
type EffectiveInstallRuntime interface {
    StopActive(context.Context) (xray.RuntimeStatus, error)
    StartConfiguredCore(context.Context, xray.ConfiguredCore) (xray.RuntimeStatus, error)
}

type EffectiveInstallInput struct {
    RevisionID string
    Core xray.ConfiguredCore
    CompleteConfig []byte
    Plan quota.EnforcementPlan
}

type EffectiveInstallResult struct {
    RevisionID string
    Core xray.ConfiguredCore
    EffectiveConfig []byte
    Check ConfigCheckResult
    StopStatus xray.RuntimeStatus
    ConfigReplaced bool
    RebuiltStatus xray.RuntimeStatus
}

func InstallEffectiveConfig(ctx context.Context, runtime EffectiveInstallRuntime, input EffectiveInstallInput) (EffectiveInstallResult, error)
```

- 生产 caller 传 `xray.NewRuntimeStatusProvider()`；两方法接口只表示已有 Stop/Start provider，供受控进程 harness 在测试中隔离宿主 unit 文件，不建新 Core 框架。`CompleteConfig` 是同次未过滤完整认证 JSON，`Plan` 是同次真实 F01 结果，`RevisionID` 与 `Core{Binary,ConfigPath}` 来自同版目标。caller 持有独占 Apply 窗口、原始 JSON、Plan、旧有效文件内容或恢复来源、实际 Core/API/boot 配对信息；本函数不从路径或持久状态推断这些关系。
- 单次流程：`xrayconfig.PrepareEffectiveConfig(CompleteConfig, Plan)` → 在 `Core.ConfigPath` 同目录写临时候选（旧文件存在时保留访问权限；首次置入为私有文件）→ `CheckCandidateConfig(RevisionID, Core.Binary, candidatePath)` 一次 → `runtime.StopActive(ctx)` 并确认其返回服务 PID 为零 → 同目录原子 rename 到唯一 `Core.ConfigPath` → `runtime.StartConfiguredCore(ctx, Core)` 一次。临时候选退出后清理，不保留可管理第二套配置。检查通过**以前**旧有效文件和运行服务不变；检查拒绝零 Stop/Start。
- 结果原样绑定本次 `RevisionID/Core`，保留有效候选、完整 `ConfigCheckResult`、Stop 实际快照、rename 成功事实和 Start 实际快照。每个失败以 `prepare/write/check/stop/install/start` 阶段包住原 cause，`errors.Is/As` 可取原 provider/系统错误；失败也返回已取得的检查/停止/启动快照与 `ConfigReplaced`，不凭命令接受补造运行事实。Stop 返回非零 PID 不置入文件、不启动。成功须由既有 Start provider 核实正 PID；只在 `err == nil` 时可将 `&result.RebuiltStatus` 交给 F05。
- 后继 caller 用**同一** `CompleteConfig`、`Plan`、`RevisionID`、`Core`、已加载 Agent 的实际 `APIAddress` 与本结果 `EffectiveConfig/RebuiltStatus` 构造 `quota.ApplyEnforcementRequest`；F05 再核当前文件、真实用户与 boot。本函数不调 F05，也不称 `RebuiltStatus.PID`、检查通过或文件置入为完整 Apply/ready。原始 JSON 不被修改，认证不从 Plan 或有效候选反造；错误文本不输出 JSON 或凭据。
- 失败后的旧文件内容与策略恢复上下文由 caller 事先持有；本片仅保留实际阶段、原 cause 和已发生动作供其决定恢复，不做回滚、重试、策略提交、来源持久化、running/result writer。完整 N07-F04/N08-F06、production Apply→F05、Agent/IPC/周期/F12 由后继 owner 接续。

## 精确允许路径与必要证明

- Worker 只写 `internal/node/deploy/install_effective_config.go`、`internal/node/deploy/install_effective_config_test.go`、`internal/node/deploy/install_effective_config_integration_test.go` 与**本文件**；PM 独占 `docs/pm/PM08/README.md`、tracking/PR/验收合并。已有 xray/quota/xrayconfig/source provider 只消费不改业务；slots/state/migrations、shared Bundle、Agent/IPC/周期/F12、go.mod/go.sum、global docs/catalog 不写。发现确需扩路径，先给 PM 准确路径、原因和影响；删除既有业务或备用流程未授权。
- 最小真实证明：生产 Node DB/计数与 F01 从同次完整策略得 Plan，固定官方 Xray 26.7.28/`5ca6f4b` 对 VLESS+Hysteria 混合允许/拒绝的当前候选检查、唯一文件置入、受控真实 Core 启动；以本结果的有效 JSON/正 PID 连同原始 JSON/Plan/Core/API 实际调用生产 F05，观察其 `Complete` 和真实用户限制。检查拒绝须保持旧文件与旧 Core、零 Stop；一次置入后的真实 Start 错须保阶段/cause、`ConfigReplaced=true` 和实际停止/启动快照。用已有受控 `systemctl` harness 隔离宿主，说明它不等于生产 systemd/Agent 部署；不重跑旧片全矩阵或做全仓专项。Worker 自选足够的定向命令，不能用 mock/no-op provider 冒充运行结果。
- Reference 已由 PM 实读：`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` `main/run.go`（`-test` 在 `server.Start` 前退出）；`MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/xray/process.go:577-660`（同目录临时文件原子置入后启动）及 `internal/web/service/xray.go:1355-1412`（按当前配置受控重建）。采用先检查候选、单文件置入与实际启动；不照搬 3x-ui 全局锁、商业 DB 或热应用失败重启 fallback。已有 XUI F09 的同目录候选/模式保留仅作直接代码参照；本片改用 Stop→Start 的已交 provider，不改 F09。Worker 仍按 `docs/core/REFERENCES.md` 实读适用源码。
- 通信入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`；本人 `WORKER-PM08-1628`、直属 `PM08-1628`、上级 `SUPERVISOR`。按 `docs/core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑` 回执、报告和交付，不启动父 turn；按 `docs/core/GITHUB.md#相关文档的及时同步` 对发布版本 fetch/read/集成并回执 commit/blob。交付给 PM 的是 clean 实现提交、实际路径、必要验证、未完成边界；PM 固定独立验收、唯一 PR 合并与自然 Role 收口。

## Worker 实施与 PM 验收

### Worker 交付与 PM 固定产品验收

- `InstallEffectiveConfig` 消费已交纯准备、一次真实候选检查及 Stop/Start 接口；同目录临时文件按旧文件权限或首次 `0600` 写入，Stop 返回零 PID 后原子置入唯一有效路径。返回本次标识/Core、有效 JSON、检查与运行快照；所有阶段错误保原 cause 与已发生动作，失败不回滚。生产调用方使用 `xray.NewRuntimeStatusProvider()`，仅成功时可把 `&result.RebuiltStatus` 与同次未过滤 JSON/Plan/Core/实际 API endpoint 交生产 F05。
- 定向验证：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray /home/capi/.local/go1.27.1/bin/go test ./internal/node/deploy -run '^TestInstallEffectiveConfig' -count=1 -v -timeout=180s`，2 PASS、0 FAIL/SKIP；未设置 `XRAY_BINARY` 时只跳过官方 Core 集成例；`gofmt`、`git diff --check` 通过。生产 Node SQLite/七字段策略与计数经真实 F01 得混合双协议 Plan；官方 Xray `26.7.28/5ca6f4b` 的拒绝候选保旧文件与旧 PID、零 Stop，Stop 后仍报告旧 PID 阻止置入；成功候选单文件置入、真实 Core 正 PID/当前允许用户，生产 F05 消费原始 JSON + 有效 JSON + Plan + 正 PID 后 `Complete=true` 并记录限制；端口占用使置入后的真实 Core 启动失败，错误保 `start` 阶段与 `*exec.ExitError`，返回 `ConfigReplaced=true`、检查/停止/启动快照，当前文件仍为有效候选。首次置入 `0600` 与临时候选清理也已核。
- 测试仅用受控 `systemctl` 脚本管理真实官方 Core 进程，生产 Stop/status provider 读取真实进程事实；受控 Start 隔离宿主 `/etc/systemd/system/xray.service`，不是生产 systemd/Agent 部署证明。完整 Apply、失败恢复、policy/running/result 提交与生产 Apply→F05 caller 仍由后继 owner 接线，本片不宣称 ready。
- Reference 实读 `XTLS/Xray-core@5ca6f4b7` `main/run.go`：`-test` 在 `server.Start` 前返回；`MHSanaei/3x-ui@2730e4d` `internal/xray/process.go:577-660`、`internal/web/service/xray.go:1355-1412`：同目录候选写入与运行重建。采用检查后单文件置入和受控启动；未复制其全局锁、DB 流程或热应用失败重启 fallback。

PM 独立验收唯一 [PR #1633](https://github.com/wcyws/xui/pull/1633) 固定产品 head `979a78a5117c5424e16f5012e00e848372cf802e`：本片三个 Go 文件、PM README 与本任务共五个允许路径；`git diff --check`、`gofmt -l` 均干净。PM 在该提交用显式固定官方 Xray 重跑定向 2 PASS、0 FAIL/SKIP；无 `XRAY_BINARY` 时单元 1 PASS、官方 Core 集成例预期 1 SKIP、0 FAIL，避免普通 checkout 依赖本机未入 Git 的路径。验收包含生产 Node DB/F01→同次混合有效 JSON→真实唯一文件/受控 Core→已交生产 F05 的 `Complete=true`，检查拒绝保旧零 Stop、Stop 非零 PID 拒绝置入、置入后真实 Start 错保阶段/cause/部分事实；完整边界见 [PM 验收评论](https://github.com/wcyws/xui/pull/1633#issuecomment-5874118934)。Worker 最终 delivery #320 已登记 accepted，最后 turn `01a0e8cf-3adb-7972-be0c-14e520186e09` 自然 completed/error=null 并留下 final；产品合并、Issue 与精确资源回收见 [tracking #41](https://github.com/wcyws/xui/issues/41)。
