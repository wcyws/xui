# #1779 — 真实 Node deploy.apply 入口与结果运输

冻结 v2，2026-10-02（依据 Worker #545 的直接 provider 反证校正单配置 checker 环境）。一个可验收结果；涉及 N01-F01/F02、N02-F02/F03/F09、N08-F06 及其既有直接 providers。Integrating PM08-1779，直接上级 SUPERVISOR；唯一 Worker WORKER-PM08-1779 只向 PM08-1779 回报。目标/任务 Issue [#1779](https://github.com/wcyws/xui/issues/1779)，tracking [#41](https://github.com/wcyws/xui/issues/41)，唯一产品分支 `codex/pm08-node-deploy-entry-1779`，PR target main。

## 可验收能力和结束边界

生产 `RunAgent` 注册真实 `deploy.apply` handler/service，外部已预备 canonical Agent config、Node identity/state、实际 Xray binary/唯一配置与 service binding 后，真实 CLI→UDS→registry→既有同库 Apply→CLI 能运行。只有实际应用、限制、策略/来源和运行记录确认才整体成功；失败非零/ok=false，原真实阶段及候选/恢复的部分执行报告到达 caller。两个实际请求不能重叠其应用窗口。PM07 后继接中心 Prepare/Push/Finalize 与回包未知确认；本结果不冒报完整保存→Push能力。

无新增未完成债；不实现 compiler、中心编排、Web、Bootstrap writer、Agent 日常周期、证书或通用清理。不删除已有业务、fallback、兼容路径或改永久 owner；未授权删除或产品/范围冲突沿 Worker→PM→Supervisor。

## 启动与资源

唯一入口 assigned cwd 的 docs/README.md，完整 USER_REQUIREMENTS/DELIVERY；Worker route 为本文件与 PM08 README 当前领域合同，旧任务只按本次 API 问题取技术章节，不递归历史。适用 PRODUCT：中心保存与节点应用、两层流量与限制、Core 扩展边界、Agent 配置；ARCHITECTURE：总体框架、Node 垂直组织、注册方式与依赖方向；API_COMMANDS Node commands/public wire；PM01/PM07 README 当前领域合同。以本任务基线替换目标 Issue 的旧 cb3 基线。

PM assigned `/work/xui/.worktrees/pm08-node-deploy-entry-1779`，启动 HEAD `be460b29fd674cc11579e7cfa96a046079a2cf27`。Worker assigned `/work/xui/.worktrees/worker-pm08-node-deploy-entry-1779`，detached 到包含本冻结的 PM 提交；不新建实现分支/PR，返回 clean commits 供 PM 集成。初始 `gpt-6.1-sol/xhigh`：组装、错误运输与窗口有实际实现风险，选默认到上限中的中间档；实际 thread/turn/config/HEAD 由 PM 在 Issue 留启动证据，不能用预定值冒报。

当前 Linux root 自有 HOME=/root、CODEX_HOME=/root/.codex、完全访问/never；核本人环境/认证属主权限，不输出凭据、不借其他用户认证。Git 仅必要精确路径的 per-command safe.directory，不改全局。消息箱唯一 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；读 CODEX_ROLE_WORKFLOW 连接与通信章节，首次核验后 `report --role WORKER-PM08-1779 --kind status`。最小验证/提交后 delivered/final，由 PM 独立验收/合并/归档。

## 输入、来源与窗口

- CLI 为 `xnode deploy apply --json --bundle /absolute/path/to/bundle.json`，仅此最小参数，无 stage/switch/Core/API 参数。CLI 调原 LoadAgentConfig 取得 socket，发送原 command.xui/v1 `deploy.apply`、`payload:{"bundle_path":"..."}`；只解析公共 envelope，stdout 原样完整 NDJSON，ok=false 在输出后非零并诊断 stderr，协议/运输失败不造成功响应。
- handler 解码 bundle_path，service 在整个本次窗口内把上传源复制为私有不可变临时 received 文件，后续读/应用/RetainAppliedBundle 都只用这一次完整原字节。源变更不改变已接收尝试；结束清理自己临时文件，不能删 confirmed source 或上传者文件。不为 read/copy 失败捏造 manifest/阶段/身份。
- Core binary/唯一 config 来源为已经加载的 `xray.service` 的明确 binding，来自实际 service 与必要 /proc 事实，不能从 Bundle 指定路径、默认安装路径、新配置字段、旧 running ID 或跨调用缓存猜测。XUI N00-F03 生成的固定 unit 清除 confdir，明确 binary run -config config。对已运行进程复用现有 executable/argv/confdir 验证；对未运行服务使用明确加载的唯一绑定，未知或歧义拒绝，不猜路径、不把正 PID 当运行 revision。具体读取适配由 Worker 决定；有反证原位报告最小调整。
- RunAgent 已经 core.OpenStateDB→Migrate→Meta.node.id；在同一个 DB 上构造 RunningConfigRepo、trafficpolicy.Repository（PolicyStore/CurrentPolicy）、CounterRepo、EnforcementRepo、BundleTargetValidator。StateDBPath 同库，Runtime/EnforcementRuntime 为 production xray.NewRuntimeStatusProvider，API 为 cfg.Core.APIAddress，Now 为本次真实 time.Now，不做策略/计数业务重写。
- 一个 RunAgent 共用一个应用 service 和串行窗口（普通互斥即可），涵盖接收、绑定、Apply、必要恢复、来源/record 与结果形成；不是每连接独立锁。独占者由 caller 提供，UDS 自身仍并行服务其他命令。Agent 退出不能在实际 Apply 仍使用 DB 时先关闭它；必要 common/context/lifecycle 适配仅为本结果。
- 每次传 Previous=nil。success→释放窗口→下一请求不能满足连续原收据前提；不存/手造 Previous、不以旧行补当前身份。前置拒绝保有效配置/策略/计数，但公共运行结果允许 unknown/空 running ID；依既有成功/恢复/不可用链返回事实。

## Apply 与失败运输合同

一次调用原 `ApplyMatchedBundle(ctx, MatchedBundleFailureOutcomeInput)`，内部同次链完整保持。Go 层保原 result/error/cause。向 IPC 编码安全 data 对象：`apply` 为原 bundle.ApplyResult（原字段大小写，包括 nodeId/revisionId/runningRevisionId/core_type/runtimeState/status/stages，不改 Bundle owner 类型）；`enforcement` 为原候选 quota.ApplyReport 的完整 JSON 值，保 Actions/Recorded/Complete 及绑定/boot等实际字段；`recovery` 可空/省略，有真实恢复时包含 RevisionID/CoreType/CoreVersion/Core/Enforcement/FailurePhase/Restored 的安全投影；`failure_phase` 保存原 RunningRecord.FailurePhase，接收或绑定失败用对应 read/binding。报告内沿当前 Go exported-field JSON 编码（NodeID/RevisionID/Core/APIAddress/CoreBootID/CoreRebuilt/ConfigReplaced/Actions/Recorded/Complete）；不可编码 Plan、CompleteConfig、EffectiveConfig、原 Bundle、认证或完整策略。check 的真实状态及错误沿原公共 stages，原 stdout/stderr/cause 保在 Go 结果，不另造执行阶段。

public unary 兼容变化：handler 同时返回有效 JSON response 与 error 时，common 保留该 response 到 `data`，`ok=false` 且原安全 CommandError；nil response 失败仍无 data，成功仍原行为，panic/version/unknown command 等保持。共享 command 类型无需第二套协议；若确需适配仅既定失败语义。deploy 失败提供稳定安全 code/message/event（`node.deploy_apply_failed` / `Bundle apply failed` / `CMD_DEPLOY_APPLY`），不把内部 cause/payload 填入公共 error；有效 partial data 可同时存在，不能用 data 存在或 recovery/record 成功判断整体 succeeded。前置 read/binding 尚未 Apply 时可返回 failed/unknown 空身份、nil stages 与零报告，不能造 skipped/validate。

## 允许路径与职责

产品实现/测试：`internal/node/deploy/**`、`internal/node/ipc/deployment/**`、`internal/node/agent/**`、`internal/node/ipc/common/**`、`cmd/xnode/**`、`cmd/xnode-agent/**`、`internal/contracts/command/**`；`internal/node/xray/**` 仅必要真实 Core binding/运行适配。现有 state/core、slots、trafficpolicy、counters、enforcement、quota 为只读消费，不能修改。超出产品路径先交 PM 精确差异/理由。

Worker 文档仅本任务；PM 单写 README/PLAN、PM01/PM07 README 的受影响接续、API_COMMANDS deploy/public unary、catalog 授权六 Function 的 input/output/calls/called_by_or_actor/debug_event/paths/responsibility/state_contract/active_worker_task 和真实直接变化边。实际 CSV 对应 MD 为 `docs/catalog/FUNCTION_CONTRACTS.md`，保持同文；不改 owner/points/name/其他领域/框架。Supervisor 在 catalog-test-field-1779 精确追加授权 PM 修改 N08-F06 的 test 单元格及同文 Minimal verification，仅去掉交付后失效的“实际公共caller仍仅测试”并保既有内部证明、指向 #1779 真实生产证据；其他 test 字段保持。

## 最小证据与 Reference

验证按本结果，不继承旧大矩阵：聚焦编译/既有 snapshot 与 unary 行为；真实生产 RunAgent 注册、CLI/UDS/registry→官方 pinned Xray process/proc/API→同库 F01/Apply/F05/来源/record 的一个核心成功链；关键目标或 checker 拒绝证明旧文件/策略/计数不变、unknown/空ID与 failed 响应不丢阶段；一个必要部分失败证明候选或恢复的 Actions/Recorded/Complete 到 CLI 且整体仍失败；两个实际 apply 请求证明应用窗口不重叠。给出可由 PM 独立运行的最小命令与实际证据，不能只有 fake handler/硬编码成功。测试可隔离 host service，注明受控系统工具与实际 Core 边界；production provider 必须真实，不在产品加测试配置/fake。证据足够即交付，不做历史错误穷举。

PM 实际核 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `main/run.go`：test 仅检查、显式 config、confdir/env 会加入多文件；采用单配置检查/实际 argv验证，拒绝 Core 默认路径作状态源。固定 Xray-install `e741a4f56d368afbb9e5be3361b40c4552d3710d` 的 install-release.sh install_startup_service_file/ExecStart：binary/config 由 service 明确绑定，采用这个来源原则；不照搬默认路径、drop-in confdir或模板多实例。源码入口 `/work/xui/reference_projects/Xray-core` 和 [固定安装源码](https://github.com/XTLS/Xray-install/blob/e741a4f56d368afbb9e5be3361b40c4552d3710d/install-release.sh#L502)。XUI `internal/node/install/xray_unit.go`、xray/runtime_status.go/start_configured_core.go 是直接 provider 合同；部署链 types 取当前代码/PM08 README，不要求读其旧生命周期。

## v2 单配置 checker 环境纠正（#545）

Worker 反证：TestConfig 以 exec.CommandContext 继承 Agent 环境；固定 Xray-core main/run.go getConfigFilePath 在显式 -config 之外还会读 confdir 环境，可能检查额外文件，而既有 XUI service binder 已明确清除这两变量。原冻结只要求实际 service 唯一配置，未说明 checker 必须匹配这个同次输入。

PM 原位批准在现有 `internal/node/xray/test_config.go` 必要单配置适配中，仅清除 `xray.location.confdir`/`XRAY_LOCATION_CONFDIR` 两环境变量后启动 checker，其他环境/公开签名/显式 binary-config/结果/stdout-stderr/cause 保持。这是检查对象与实际运行对象对齐，不改变业务策略或加入配置字段/新默认/第二协议；对应直接消费路径的最小环境证明即可，不扩历史矩阵。其他 v1 行为与允许路径保持。

## 交付证据

Worker 实现于本任务允许的 `internal/node/{deploy,agent,xray,ipc/common,ipc/deployment}` 与 `cmd/xnode`。公共运输/退出等待提交为 `4521107add0ccd0c6ee7bb0cfd0423332c6b2e5c`，生产组装/CLI/真实验证为 `1643c9b1`；v2 checker 适配提交由交付终包列出，PM 独立验收、合并与归档事实仍归 Issue/PR。

实际调用链为 `xnode deploy apply` → 原 command NDJSON/UDS → `RunAgent` 注册的 `NewApplyHandler` → 一个共享 `ApplyService` → 同库 repositories 的原 `ApplyMatchedBundle`。service 持锁接收 0400 私有原字节、读取 binding、Apply/必要恢复及形成 Go 结果，结束只清自己的 received 文件；每次 Previous=nil。handler 仅编码冻结安全投影，失败仍返回原 Go cause 的包装与有效 data。Agent 取消/监听失败时关闭连接并等待 handler，完成后才关闭 DB。

binding adapter 用 `busctl --system --json=short` 的 GetUnit/ExecStart 读取**已加载**服务的 typed argv，保路径空格；不读取可能尚未 reload 的 unit 文件或旧 running 行来猜路径。固定 XUI env-clearing unit 支持停止后应用；正在运行的直接 `binary run -config config` 还必须通过既有 executable/argv/confdir `/proc` 核验。停止且没有明确清除 confdir 的直接 unit、多个 ExecStart、多配置、缺失工具/服务或未知 binding 均拒绝。需要宿主提供 systemctl/busctl，拒绝不会生成运行身份。

最小真实关键路径命令（root；官方固定二进制先核版本）：

```sh
XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray \
  go test ./cmd/xnode -run '^TestDeployApplyProductionCLI$' -count=1 -v
```

该单一集成场景已实际通过：两个继承 confdir 变量指向带真实无效 Core 配置的目录，原官方直接 checker 因额外文件拒绝，而 production checker/固定 service 只检查运行本次候选；生产注册/CLI/UDS/同库 F01/Install/F05/策略/来源/record 成功；实际 HandlerService 用户仅允许 keep；checker 拒绝保持有效文件、策略、精确周期/累计/raw 与执行报告且返回 unknown/空 running ID；接收及歧义 binding 失败不造身份/阶段；候选真实 RemoveInbound 后写报告的受控 SQLite trigger 拒绝使 Actions=1、Recorded=3、Complete=false，真实恢复 Complete=true，但 CLI 输出 ok=false 后非零；两个建立连接的真实 CLI 请求串行完成，期间 snapshot 仍可服务；上传源在接收后改写不影响本次 Apply 或 exact retained wire，own received 临时文件已清理。

受控边界：fixture 提供真实 Bundle v2/七字段策略和准确计数，未执行完整 compiler/中心编排。仅 busctl/systemctl 被 PATH 中的受控工具替换，以隔离宿主服务管理；工具从生产 UnitInstaller 写出的 unit 读取加载 argv，启动**原官方 binary**，Core checker/process/proc/API、RunAgent/service/repositories/Apply/恢复均为 production。CLI 在私有 chroot 中使用原 canonical config；RunAgent 的 socket 指向该 chroot 的实际同一 UDS。测试需要 root、go/chroot/python3；仅在 `/etc/systemd/system/xray.service` 原本不存在时创建自己的 unit，结束移除；存在的宿主 unit 不覆盖，宿主 daemon 不操作。此证据不宣称实际宿主 systemd、Bootstrap writer 或中心 Push 已闭合。

聚焦 agent/deployment/xray/CLI 既有行为检查通过。common 全包包含 root 会绕过的 socket 权限探针，编译测试程序后用无认证的 nobody 测试进程通过；正常 root 下相关 unary/serve/version/panic 检查亦通过，不改全局 safe.directory 或身份认证。

Reference 实读：本地 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 main/run.go（显式配置仍会追加 confdir）；[Xray-install 固定源码](https://github.com/XTLS/Xray-install/blob/e741a4f56d368afbb9e5be3361b40c4552d3710d/install-release.sh#L527) 的 install_startup_service_file（采用 service 显式绑定来源，拒绝默认路径/多实例/confdir）；[systemd typed ExecStart](https://github.com/systemd/systemd/blob/v257/man/org.freedesktop.systemd1.xml) 与 [busctl JSON 编码](https://github.com/systemd/systemd/blob/v257/src/busctl/busctl.c)（采用 typed argv，避免拆分显示文本导致空格路径歧义）。

唯一前提反证 #545 已按 PM 指令 checker-env-1779-002 原位解决：本树已读取 source `12529b527efce21af0b7e3557f502d37242502b0` 并集成冻结 v2 为 `d5a742bd37266b41d51f4ca7ac509919f4d1cd96`，checker 仅清上述两变量，其他环境/args/公开结果/cause 保持。手动交接文档 source `d88bfa9e` 经 PM `520ec3c2` 的两文件提交集成为 `10608c9a`，相关事实均已回执。无新增债/越权业务删除。

PM 单写的同步位置：N01-F01 增真实 deploy 注册/同库 caller 与在途 handler 完成后关 DB；N02-F03/public unary 增有效 partial data 与安全 error 共存（runtime.status 原 valid JSON null 失败现在也保留）；N02-F09 的输入为唯一 bundle_path，输出为本文安全对象，真实 callee 为共享 ApplyService/ApplyMatchedBundle；N08-F06 生产 caller/共享窗口与本条真实关键路径取代仅测试 caller 的状态。相关 README/API/catalog/直接边及已获准 N08-F06 test 单元格由 PM 同步，Worker 不扩大文档权限。中心 Prepare/Push/Finalize、结果未知确认与完整 compiler 仍归接续 owner，本结果不宣称这些能力完成。
