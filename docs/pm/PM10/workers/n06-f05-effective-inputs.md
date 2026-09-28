# N06-F05 有效输入消费（#1620）

## 冻结任务

正式 PM `PM10-1620`，直属 `SUPERVISOR`；[Function #1620](https://github.com/wcyws/xui/issues/1620)、[PM tracking #715](https://github.com/wcyws/xui/issues/715)、[主线 #1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm10-n06-f05-effective-inputs-1620`；冻结基线 `36f70d300e03e11c2c5b04c25663713c2a03b1f0` 已含 #1621/#1623。唯一 Worker `WORKER-PM10-1620` 由 PM 在 `/work/xui/.worktrees/pm10-n06-f05-effective-worker-1620` 建干净 detached 树；PM 独占产品固定 head 验收、返修、唯一 PR 合并、领域文档和 Worker lifecycle。

本片只修已交 `quota.ApplyEnforcementPlan` 对启动前预过滤与混合重建的消费，必要的 N06-F08 输入调整属同一不可拆调用片，不新建 Function ID。保留日常 F06/F07 热动作及真实错误、Node A 的 F10 整 handler 禁用、F16 成功后报告及真实部分结果。无生产 F05 caller，完整 N07-F04/N08-F06 的有效文件检查/置入/启停/失败恢复、来源保留与运行记录、Agent/IPC/周期及 F12 仍由原 owner 后继；本片不称完整 Apply 或 Agent ready。

## 同次输入、API 与数据流

调用方在自己的独占 Apply 窗口持有本次 Bundle 或同运行 revision 的 `deploy.ReadCurrentBundle` 原始**未过滤**完整 Xray JSON、同次完整七字段策略与准确 Node A 周期量经真实 F01 得到的 `EnforcementPlan`、实际 `ConfiguredCore{Binary,ConfigPath}`、已加载 Agent 配置的实际 API endpoint，以及匹配的同 boot `Previous.Complete` 收据或刚完成受控重建的 `RebuiltStatus`。调用方以已交 `xrayconfig.PrepareEffectiveConfig(original,plan)` 生成当前**有效候选**；原始 JSON 是唯一认证来源，Plan/候选/运行读取都不自行证明 revision。调用方负责来源/Plan/Core/API/boot 同版配对和独占窗口；quota 不反向 import `deploy/xrayconfig`，不读 Bundle/Agent、不建第二真相。

`ApplyEnforcementRequest` 增加 `EffectiveConfig []byte`；新调用同时传 `CompleteConfig` 原始认证来源与当前 Plan 的 `EffectiveConfig`，保留原入口和 `ApplyReport`。F08 的 `HysteriaClientChanges` 增加窄 `EffectiveConfig []byte`；F05 传同次候选，F08 在原有 Hysteria 校验/过滤路径中以该候选作为交给 `ReplaceHysteriaUsers` 的整份配置来源，不能从原始 JSON 把拒绝 VLESS 带回。F08 原有直接 `CompleteConfig` 过滤能力保留；新候选不能代替 F05 的原始认证来源。

任何 Core/DB 动作前，F05 继续以 `matchApplyTargets(Plan,CompleteConfig)` 对齐全部 P0 tag/协议/成员/原始统计身份和 VLESS 凭据；再窄核候选每个 P0 tag/协议、允许 email 集合、允许者原始认证 client 对象与 `CompleteConfig` 一致，无多余/重复/缺失用户，空集合显式 `[]`。只做消费配对，不复制 PM08 预过滤生成器或官方完整 schema；失配零动作，非业务配置的检查/置入由 caller/PM08 负责。

## 本片行为与错误

1. **预过滤启动。** `RebuiltStatus` 正 PID 与当前 `GetXrayBootID` 配对，实际 `Core.ConfigPath` 文件须为当前有效候选；caller 独占窗口内用 `xray.NewUserProvider(APIAddress).GetInboundUserEmails(ctx,actualTag)` 读取所有业务 handler 当前原样 email，与 Plan 允许集合精确比对，读前后核同 boot。官方顺序不保证，未知 tag、读取失败均为真错。此路径不再对已缺的拒绝 VLESS 调 F06，也不对已正确的 Hysteria 再做 F08/重启；核真后才写 F16/置 `Complete`。Node A 耗尽仍按 F10 移除整个业务 handler并据成功部分报告，不把已移除 handler 的读取报成空集。
2. **同 boot 日常。** 只有匹配 `Previous.Complete` 时用 F17 报告做允许位差异；需热改的 VLESS 继续按 F06/F07 严格执行并保 not found/RPC/context 错。Hysteria 变化或含 Hysteria 的整 handler 恢复须将当前候选传 F08，启动前整份配置已同时过滤 VLESS/Hysteria，至多一次所需重启；重建后读实际用户集合并核 boot，随后写 F16/`Complete`，不在放行后用 F06 补救。保留 F08 的 `ConfigReplaced`、实际动作、真实 cause。
3. **纯 VLESS Node A 恢复。** F10 已删除整 handler，F07 不能恢复它。`RestartActive` 之前必须核当前实际有效文件与当前 Plan 候选相同；旧 revision/path/收据不足以证明。文件不符或不可读时零重启，要求 PM08 caller 先置入当前有效文件，或 caller 已完成受控重建并交 `RebuiltStatus`。新 boot 再以真实用户读取核验；F05 不写有效文件。
4. **报告边界。** 新预过滤/混合重建/整 handler 恢复在实际读取、boot 核验之后才写 F16；F10/F06/F07、已提交 F16 行和首错 cause 按既有真实部分结果返回，无吞错、回滚或重试。`Complete` 只到本次 F05 已配对运行代；reader 不是认证来源、跨 RPC 原子快照、revision 证明或完整 Apply ready。

## 精确 Worker 写入白名单与必要证明

Worker 仅可新增/修改以下路径；PM 独占 `docs/pm/PM10/README.md`、tracking、PR、固定产品验收：

1. `internal/node/quota/apply_enforcement_plan.go`
2. `internal/node/quota/apply_enforcement_plan_config.go`
3. `internal/node/quota/apply_enforcement_plan_test.go`
4. `internal/node/quota/apply_enforcement_plan_integration_test.go`
5. `internal/node/quota/apply_hysteria_client_changes.go`
6. `internal/node/quota/apply_hysteria_client_changes_test.go`
7. `internal/node/quota/apply_hysteria_client_changes_integration_test.go`
8. `internal/node/deploy/xrayconfig/effective_core_config_f05_integration_test.go`（仅新建真实 provider→F05 组合证明，不改 PM08 产品实现）
9. `docs/pm/PM10/workers/n06-f05-effective-inputs.md`（只补实施/Reference/验证证据）

现有 quota 测试为 `package quota` 且导入 `deploy`；`xrayconfig` 已导入 `quota`，故不能在这些同包测试中再 import `xrayconfig` 形成环。窄组合证明放在现有 `xrayconfig` 测试包并复用可用 fixture；若有更小无环方案先向 PM 给精确变化并更新 allowlist。PM08 xray/deploy 产品、shared、Agent/IPC/周期/F12、schema/migration、`go.mod/go.sum`、全局 docs/catalog 均只读。删除业务代码或备用流程须先报告作用、原因、影响，按已有授权处理。

**本次唯一旧动作删除许可。** Supervisor `sup1620-deletion-approved` 已取得用户原文“同意，按这个最小方案继续（推荐）”。许可只覆盖基线 `36f70d30:internal/node/quota/apply_enforcement_plan.go:265-275`：`applyFullAllowed` 在重建后逐个对拒绝 VLESS 调 `DisableVLESSClient`，并记 `remove_vless_user` 的旧循环。它原用于启动后限制；现在当前 Plan 的有效候选已在启动前排除这些用户，官方 Xray 对缺失用户执行删除会报 `not found`。可删除这个重复循环，改为读取实际用户集合、核 Core boot，确认后记 F16；重建路径不再产生这些多余删除动作。日常同 boot F06/F07、Node A F10、真实错误与已有部分结果须保留。其他业务/备用流程删除仍受上一句约束。

最小真实证据：固定官方 Xray `26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`、现有二进制 `/work/xui/.local/pm08-n04-f07-1524/xray`（SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`）、生产 Node `OpenStateDB/MigrateStateDB` 与真实 F01、真实 `PrepareEffectiveConfig`/运行用户 reader/F08 provider。证明预过滤 VLESS 拒绝维持且零多余 F06/F08；混合重建前候选与重建后真实用户均无拒绝 VLESS、最多一次所需重启；纯 VLESS A 恢复旧文件先失败、当前有效文件或受控重建后成功；真实 provider/SQLite 失败保 cause/已完成部分。复用现有受控 systemctl/Core harness，只选新增行为的定向测试/编译、`gofmt`/diff-check；不重跑旧四片全矩阵。受控 harness 不证明生产 Agent/systemd ready。

## Reference 与正式通信

PM 实读 `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/vless.go:33-49` 与 `infra/conf/hysteria.go:33-74` 在 `clients != nil` 时优先它，故空集要显式 `[]`；`proxy/vless/validator.go:47-58` 缺用户删除报 not found；`app/proxyman/command/command.go:55-100,125-146` 的用户操作/查询绑定实际 handler；`proxy/vless/inbound/inbound.go:239-263`、`proxy/hysteria/server.go:62-80` 的 `GetUsers` 读取当前用户。采用先准备有效集合、按实际 tag 读取确认；不采用吞缺用户、凭 PID/旧报告推当前 Plan、从 reader/Plan 合成认证。PM 实读 `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` `internal/web/service/xray.go:145-205,1355-1425`：采用从完整原始输入形成用户集合，不采用商业 DB 状态、失败自动重启兜底或为本片引入全局锁。Worker 须亲读适用源码及[既有 F05](n06-f05-apply-enforcement-plan.md)、[PM08 准备](../../PM08/workers/n07-f04-effective-core-config.md)/[运行读取](../../PM08/workers/n07-f04-runtime-users-1612.md)的任务证据，补自身采用/不采用；[#1604 跨域判断](https://github.com/wcyws/xui/issues/1604#issuecomment-5870597416)已完成，不重派 Reviewer。

Worker 从 assigned cwd 的 `docs/README.md` 唯一链完整读 USER_REQUIREMENTS/DELIVERY，以本文件为 route；按本片读 PRODUCT 中心应用/两层限制/Core 扩展/Agent 配置、ARCHITECTURE 总体/Node ownership/单配置/依赖方向、catalog N06-F05/F08/N07-F04 及直接边、REFERENCES 和实际源码；按动作取 GITHUB/CODEX_ROLE_WORKFLOW 连接/通信/交付。Worker 不读/管理/等待 Zcode。共享入口 `/work/xui/tools/role-mailbox/role-mailbox`、运行库 `/work/xui/.local/role-mailbox/state.sqlite3`；本人 `WORKER-PM10-1620`、直属 `PM10-1620`、上级 `SUPERVISOR`。首次报告实际 model/effort/权限、自有环境、cwd/HEAD/文档 blob、thread/非空 turn/列表可见；发布相关文档后 fetch/read/集成并回执。新产品/ownership 冲突暂停冲突部分报 PM，独立部分继续；提交允许路径与真实命令/结果，`delivered` 后自然 final，由 PM 独立验收/收口。

## 实施与 PM 验收

待唯一 Worker 提交后补实际代码链、定向证明与固定产品 head。
