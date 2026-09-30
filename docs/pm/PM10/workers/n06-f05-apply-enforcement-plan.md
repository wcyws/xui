# N06-F05 — ApplyEnforcementPlan

## 冻结任务

Function [#1598](https://github.com/wcyws/xui/issues/1598)，PM10 tracking [#715](https://github.com/wcyws/xui/issues/715)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。正式 PM `PM10-1598`，直接上级 `SUPERVISOR`；唯一产品分支 `codex/pm10-n06-f05-execution-1598`，冻结基线包含已合并全局文档 `e2d88c2fa68661968583aaabaae79f8fbadab757`。本片是一个不可再拆的 F05 编排函数：其一次调用必须决定同 Core 运行代差异、必要的一次受控重建、重建后完整限制与调用方报告，否则单个热修改叶子不能构成计划执行。

`quota.EvaluateAllPolicies` 已从同次完整七字段 policy、准确 Node A 周期用量及最近 B 资格生成完整 `EnforcementPlan`，保留原样 NodeID、InboundID、ClientID、最终 tag/统计身份与决定。Plan 不含认证。PM08 [#1595](https://github.com/wcyws/xui/pull/1595) 的 `deploy.ReadCurrentBundle` 从生产 running repo 选原样 RunningRevisionID 的原始完整 CoreConfig 及实际 `xray.ConfiguredCore{Binary,ConfigPath}`；首个 Apply 可直接取本次收到的 Bundle。`RetainAppliedBundle`/`ReadCurrentBundle` 当前无 production caller，也不探测 Core 或推进 ready。F05 的 caller 必须在独占应用窗口配对同一 revision 的 Plan、原始 JSON、实际 binary/config、PM08 真实运行结果；API 地址另从已加载的实际 `agent.AgentConfig.Core.APIAddress` 传入。F05 不读取 Agent 配置或 Bundle 文件，以免 quota↔deploy/agent 形成反向依赖。

## 最小可调用 API

仅在 `internal/node/quota` 新增以下公开类型/入口，辅助解析与编排函数保持私有。`*xray.RuntimeStatusProvider` 是 production `EnforcementRuntime`，`*enforcement.EnforcementRepo` 必须绑定 caller 已迁移的生产 Node DB；只用现有 PM08 provider，不建空实现。

```go
type EnforcementRuntime interface {
    GetXrayBootID(context.Context) (string, error)
    RestartActive(context.Context) (xray.RuntimeStatus, error)
    ReplaceHysteriaUsers(context.Context, xray.ConfiguredCore, []byte) (xray.ReplaceHysteriaUsersResult, error)
}

type ApplyEnforcementRequest struct {
    Plan           EnforcementPlan
    RevisionID     string
    CoreType       string
    Core           xray.ConfiguredCore
    CompleteConfig []byte
    APIAddress     string
    Previous       *ApplyReport
    RebuiltStatus  *xray.RuntimeStatus
}

type ApplyAction struct {
    Kind      string
    InboundID string
    ClientID  string
}

type ApplyReport struct {
    NodeID         string
    RevisionID     string
    Core           xray.ConfiguredCore
    APIAddress     string
    CoreBootID     string
    CoreRebuilt    bool
    ConfigReplaced bool
    Actions        []ApplyAction
    Recorded       []enforcement.EnforcementState
    Complete       bool
}

func ApplyEnforcementPlan(ctx context.Context, runtime EnforcementRuntime, reports *enforcement.EnforcementRepo, request ApplyEnforcementRequest) (ApplyReport, error)
```

`Previous` 只能是本入口此前 `Complete=true` 的原样收据，并限同一 NodeID、revision、Core binary/config、API 地址。F05 每次用 production `GetXrayBootID` 取得当前正 PID/进程 starttime 身份；相同 boot 才准用 F17 最近报告作日常差异。`RebuiltStatus` 为 caller 刚从 PM08 `StartConfiguredCore`、`RestartActive` 或同等真实 Core 重建动作取得的正 PID 结果；F05 核它与当前 boot 的 PID 相同。有 `Previous` 时，重建须改变 boot。两种证据都没有或不匹配时，零 Core/报告动作并明确要求受控重建，不能用 F15/F17、原始来源或单个正 PID 猜当前执行状态。`Previous` 是一次结果收据，不保存策略/资格；失败或任何部分执行后 caller 丢弃它，再以 PM08 重建事实进入全量分支。

`ApplyReport.Complete` 只表示本次 F05 对提供且已配对的 Core 运行代完成计划限制，不能单独声明完整 Apply、Agent 或业务 ready。`Actions` 按实际顺序列成功 Core 动作（`remove_inbound`、`remove_vless_user`、`add_vless_user`、`replace_hysteria_users`、`restart_active`），只含稳定 ID；`Recorded` 只列真实 F16 已提交的行。`CoreRebuilt`、`ConfigReplaced` 如实保留 PM08 结果，即使随后失败；报告不含 UUID、auth 或完整配置。

## 执行顺序与报告边界

1. **零副作用预核。** 核 context、Xray 类型、原样 revision/NodeID、非空实际 Core/API 绑定；从 `CompleteConfig` 的 P0 `vless`/`hysteria` 入站按实际 tag/protocol 与 Plan 全量一一配对，含空成员入站，排除 API 入站。按每入站真实 `settings.clients` 把成员统计 email 与计划原样逐一配对：不得遗漏额外认证用户、重复 tag/身份或把展示 email/位置当 ClientID；VLESS UUID/Flow 仅从该入站原始对象取，Hysteria auth/email/level 仍由 F08 保留原对象。一个稳定 ClientID 跨入站的决定须一致。配置、Plan 或运行证据矛盾时不调用 Core、不写 F16。
2. **同 boot 日常差异。** 仅 `Previous.Complete` 且同 revision/Core/API/boot 才读生产 F17 全表报告，按原样 NodeID/ClientID 比较 `Allowed`；无对应已报告行则要求重建。Node A 从允许变耗尽时调用一次 F10，逐个移除全部业务 handler。Node A 已耗尽且同 boot 无变化时保持此前完成结果。节点仍允许时，VLESS 拒绝变化调用已交 F06，恢复单个用户调用 F07；F07 只用于仍存在的 handler，按 Plan 入站与成员原序、真实 email/UUID/Flow 定目标。Hysteria 任一允许位变化先调用 F08 一次，从原始完整 JSON 生成完整允许集合并由 N04-F09 检查、替换、重启；此后转全量分支，不继续沿旧 boot 跳过 VLESS。仅拒绝原因变化而允许位不变不重复 Core 动作，也不把新原因冒报为一次新执行。
3. **整 handler 恢复。** 同 boot 的 Node A 从耗尽转允许时先受控重建，绝不调用 F07 恢复整个 handler：有 Hysteria 入站时由 F08 从原始完整配置生成当前完整过滤结果并重启一次；纯 VLESS 时调用已交 PM08 `RestartActive` 一次，前提是 caller 保证唯一有效文件仍是本 revision/实际 Core 绑定（F06/F09/F10 都不改该文件）。返回正 PID 后再核新 boot 不同，随后全量重施加；不递归进入 F05/再次重启。若 caller 无法保证有效文件与 revision 相符，PM08 N08-F06/N07-F04 须先准备/重建，F05 不越权写其有效文件。
4. **Core 已重建或 F08 已重启。** 直接对本次 Plan 全量执行，不以持久报告相同跳过。Node A 已耗尽时直接 F10 移除全部业务 handler，不为已经要移除的 Hysteria 入站再改文件/重启。Node A 允许且有 Hysteria、又不是本次 F08 刚重启时，F08 从原始 JSON 过滤一次并取得最终 boot；随后对所有拒绝的 VLESS 成员调用 F06，已允许者来自本次同源重建配置，无重复 F07。执行后再读 boot，必须仍为本次目标运行代。
5. **F16。** Node A 耗尽时，F10 的原样成功 InboundID 可逐个写 `inbound/false`；仅全体移除成功才写各 Client `false/parent_disabled` 与 Node `false/node_quota`。Node 允许的全量分支在真实重建及全部必要限制成功后，按首次出现的 ClientID 写实际成员决定、各业务 handler `inbound/true`（空成员 handler 不误记为已移除），最后写 Node `true`。同 boot 差异只在该 Client 所有目标 Core 操作成功后写其最终报告；之前成功但后项失败不写整个 Client 的假成功。每条 F16 为独立提交，首个 Core/Repo 错即停，保留已完成 Core 动作、已提交行、真实 cause；无回滚/重试/默认成功。只有所有动作/报告和最终 boot 核对成功才 `Complete=true`，上层仍负责 ready。

F06/F07 按单个实际入站目标调用，便于 `Actions` 精确列出首错前完成项；一个 Client 的 F16 只在该 Client 全部目标成功后提交。F10 返回部分成功 ID 时将它们原样列入 `Actions`，并只为这些已成功移除的入站尝试 F16；Node/Client 不报整体成功。F08 如 `ConfigReplaced=true` 后重启失败，保该位及原 cause，停止后续 VLESS/报告。Core 或 F16 失败后的下一次执行走受控重建，不用旧 `Previous` 做日常差异。

## 真实 provider、Reference 与后继

- PM10 已交 `EvaluateAllPolicies`、`DisableVLESSClient`、`EnableVLESSClient`、`ApplyHysteriaClientChanges`、`DisableInbound`、`DisableNodeTraffic`；PM08 已交 `UserProvider`、`RuntimeStatusProvider` 的重启/过滤和 `GetXrayBootID`。F17 仅提供旧调用方报告、F16 仅保存本次已成功动作。生产 Agent 当前 `internal/node/agent/run.go` 只装配 snapshot；完整 N08-F06 Apply、N07-F04 有效配置准备、Agent/IPC/周期 caller 与中心 F12 资格同步各归原 owner。F05 可调用不等于这些入口已接通。PM08 来源 helper 仍无 production caller；本片不接或伪造它。
- 已实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go` 约 35–110 行：`RemoveInbound` 移除 handler，`AlterInbound` 先 `GetHandler` 后 Add/RemoveUser；采用整 handler 必须重建、用户热变更只能作用现存 handler。已实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go` 约 144–330、1350–1470 行：从完整配置/真实认证字段构造当前用户集合，再选热动作或重启；采用完整源与变更/重建分支，不复制其 DB 商业状态、热变更失败自动 fallback/重启。Worker 需亲读这些源码、XUI 真实 provider/consumer，记录本片采用/排除。

## Worker 精确 allowlist 与最小证据

唯一正式 Worker `WORKER-PM10-1598`，由 PM 从发布的冻结提交分配项目 `/work/xui/.worktrees/pm10-n06-f05-worker-1598` 干净 detached 工作树；同一产品分支/唯一 PR 只由 PM 集成与合并。Worker 仅可新增/修改以下精确路径：

1. `internal/node/quota/apply_enforcement_plan.go`
2. `internal/node/quota/apply_enforcement_plan_config.go`
3. `internal/node/quota/apply_enforcement_plan_test.go`
4. `internal/node/quota/apply_enforcement_plan_integration_test.go`
5. `docs/pm/PM10/workers/n06-f05-apply-enforcement-plan.md`（只补实施/Reference/验证证据）

PM 独占 `docs/pm/PM10/README.md`、#715、产品 PR 与固定 head 终验。PM08 xray/deploy、Node state/schema/migrations、Agent/IPC/composition、Controller/shared contracts 与 catalog 只读；不改已交 F01/F06–F10/F15–F17 leaf。不得删业务代码；确需其他路径或跨 PM 有效配置/重建 provider 时先给 PM 精确路径/原因/影响，由 PM 对齐 owner/上级，不以现有函数名绕过语义。

最小证明：同次真实 F01 Plan 与本次 Bundle/已保留同版 `ReadCurrentBundle` 原始完整 JSON → F05 → PM08 production provider → 固定官方 Xray `26.7.28/5ca6f4b` 和生产 `OpenStateDB/MigrateStateDB/enforcement.EnforcementRepo`。证明本次限制实际拒新认证、同 boot 差异恢复单个 VLESS 用户、一次受控重建后全部当前限制仍生效、真实失败 `Complete=false` 且部分 Core/Repo 结果与原 cause 如实保留。Hysteria 过滤/重启沿真实 F08→N04-F09 的现成受控 systemctl harness 验证一次与重施加；受控 harness 只证明 provider/Core 行为，不称生产 Agent/systemd ready。固定二进制 `/work/xui/.local/pm08-n04-f07-1524/xray` 已核 SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。只跑必要定向 Go 测试/编译、gofmt/diff-check；无覆盖率或叶子重测矩阵。

Worker 从本树 `docs/README.md` 唯一链读完整 USER_REQUIREMENTS/DELIVERY，route 为本文件，再读本文点名的 PRODUCT 中心保存与节点应用/两层流量与限制/Core扩展/Agent配置、ARCHITECTURE 总体/Node/单配置/依赖、catalog 完整 F05/直接边、真实代码与 Reference；GITHUB/CODEX_ROLE_WORKFLOW 按动作取，Worker 不读/管理/等待 Zcode。Worker 首次核本人 [DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never、capi 自有环境、detached HEAD/文档 blob、真实 thread/非空 turn 与原生可见性后，向直接上级 `PM10-1598` 用 `/work/xui/tools/role-mailbox/role-mailbox` 在 `/work/xui/.local/role-mailbox/state.sqlite3` 报短 status；通信/ack/delivered 只按 CODEX_ROLE_WORKFLOW，报告不启动父 turn。文档更新由 PM 发布路径/commit/PR，Worker fetch/read/集成后回执实际 blob/HEAD。Worker 提交 allowlist 内产品和任务证据，自然 final；PM 现场固定产品 head 验收/合并/归档。

## 实施与验收证据

Worker 产品提交 `1e50d92009123156398f723aab5ada10d23b3b69` 仅新增本任务允许的四个 Go 文件；本任务证据另在同一 detached 提交链保存。PM 独立固定产品 head 结论另记 README、PR 与 #1598。

`ApplyEnforcementPlan` 先把完整原始 JSON 中全部 P0 业务 tag、协议、真实 `settings.clients` email 与 F01 Plan 的稳定 ID、成员决定一一配对，含空成员入站；额外认证用户、重复或冲突目标在 Core/报告前拒绝。真实 VLESS UUID/Flow 只取对应入站原对象，Hysteria auth/email/level 仍由现有 F08 从原对象过滤保留。每次读取 PM08 当前 PID/starttime boot；只有同 binding、同 boot 的 `Previous.Complete` 收据可用 F17 做日常允许位差异。无有效收据时只接受 caller 刚取得且 PID 匹配的新重建状态；持久行、原始来源或单个正 PID 不独立放行执行。

同 boot 的 VLESS 用户变化逐目标调用已交 F06/F07；Hysteria 允许位变化由 F08 从原始完整配置一次过滤、替换、重启，再在新 boot 上全量重施加所有拒绝的 VLESS 用户。Node A 耗尽用 F10 移除全部业务 handler；从耗尽恢复时纯 VLESS 调用 PM08 `RestartActive`，含 Hysteria 时由 F08 重建，随后都直接进入全量分支，不递归重启。F16 在相应真实 Core 动作后逐行独立提交；跨入站 Client 的所有目标成功前不写该 Client。`Actions`、`Recorded`、`CoreRebuilt`、`ConfigReplaced` 分别保留已成功 Core 动作、已提交行和 PM08 实际部分结果，首错保原 cause、`Complete=false`。成功仍只表示本次 F05 对提供的同版运行代完成限制。

实际 Reference：本人读取 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go`，`RemoveInbound` 移除 handler、`AlterInbound` 必须先取得现存 handler，故整 handler 恢复走受控重建；读取 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray.go` 完整配置构造用户集合与 `RestartXray` 热动作/重启分支，采用完整源和一次重建后的全量应用，不复制其商业 DB 状态、热修改失败后自动 fallback 或重新启动。本片直接调用现有 `quota` F06–F10、PM08 `xray.RuntimeStatusProvider`/`UserProvider` 和生产 `enforcement.EnforcementRepo`；集成证据用真实 F01 Plan 和 `deploy.ReadCurrentBundle` 取源。Agent `Core.APIAddress` 仍由上层已加载配置提供。

验证命令：`XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray PATH=/usr/local/go/bin:$PATH go test ./internal/node/quota -run '^TestApplyEnforcementPlan' -count=1 -timeout=240s -v`，4 个顶层测试 PASS、0 FAIL/SKIP；`/usr/local/go/bin/gofmt -l` 对四个 Go 文件无输出，`git diff --cached --check` 通过。固定官方 Xray 为 `26.7.28/5ca6f4b`，二进制 SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。

真实链证据：本次 Bundle v2 原始完整 JSON 和同版生产 `deploy.ReadCurrentBundle` 来源、生产 `OpenStateDB/MigrateStateDB` 的完整策略/准确 Node 周期与 F01 Plan → F05 → PM08 生产运行和用户 provider → 官方 Xray 新认证/回显及生产 F16/F17 行。初次拒绝后新认证失败、控制用户可用；同 boot F07 恢复单个 VLESS 用户；受控重建后即使旧报告值相同仍重新拒绝；Node A 耗尽/整 handler 恢复后再次全量限制。真实 Core 第二 handler 缺失时 F10 首项成功、该入站 F16 已提交而 Node/Client 不冒报成功；Node DB 第二条报告真实 SQLite 失败时保留已完成两个 Core 移除和首条已提交行、原 cause；同一 Client 跨三个 VLESS 入站的第二目标真实 RPC 失败时首项动作保留而其 F16 行不提前更新。混合 Hysteria/VLESS 场景中 F08 每次一次受控重启，Hysteria 恢复后 VLESS 当前拒绝重新生效；重启命令失败时有效文件已替换事实、原命令 cause 与零新 F16 行均保留。

测试的 `systemctl` 是受控命令 harness，Core 进程、认证和 PM08 provider 为真实固定二进制/生产代码；这证明 provider/Core 行为，不表示生产 Agent、真实 systemd 部署或业务 ready。当前 `RunAgent` 仍只装配 snapshot；完整 N08-F06 Apply、N07-F04 有效文件准备、Agent/IPC/周期 caller、中心 F12 资格同步及 PM08 原始来源 helper 的 production caller 仍由原 owner 接续。尤其纯 VLESS 整 handler 恢复的 `RestartActive` 依赖 caller 保证唯一有效文件仍是本 revision 与实际 Core binding；若不能保证，上层须先由 PM08 现有有效配置准备/重建入口完成该条件，F05 不写有效文件或创造第二配置来源。
