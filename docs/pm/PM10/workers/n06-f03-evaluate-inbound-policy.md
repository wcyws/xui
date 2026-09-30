# N06-F03 — 编译成员与节点父限制纯判定子片

Function [#1508](https://github.com/wcyws/xui/issues/1508)；PM tracking [#715](https://github.com/wcyws/xui/issues/715)；持续主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一 integrating PM `PM10-1508` / thread `01a0e28c-ae75-7c71-9200-ddb1e81e7319`，直接上级 `SUPERVISOR`。唯一产品分支 `codex/pm10-n06-f03-inbound-policy-1508`；原产品基线 `0fbeb5e401fa8e7ce83dc2bbe4fad67eee0d54c6`，已读并 fast-forward 集成 #1510 的 STATUS commit `352b75a27cfe75a92c47f08aa7397f63a2549177` / main `77df8473fe409fd34936ac6986bacd91483facb6`。Worker 的 detached 冻结提交、thread/turn 和实际配置在启动后补记。

## 真实来源与本片边界

- 中心 `clients.NodeClientBinding.Enabled` 是**每个 Client 对 Node 的关系**。`drafts.previewSnapshot.buildInput/projectInbound` 在 `internal/controller/drafts/preview.go:124-136,212-240` 只把启用且引用该入站的 Client 投进同次编译；仍投影 Draft 中的每个入站。`compiler.CompileInbounds` 从最终 Core 值给出每入站原序 `InboundBinding{InboundID,Tag,Protocol,ClientIDs}`，零 Client 也保留入站和非 nil 空成员集合。`traffic.BuildTrafficPolicy` 原序复制到完整七字段 `InboundMembership{InboundID,Protocol,ClientIDs}`，被中心 B 拒绝的 Client **仍在成员里**。节点同一 singleton 的 `CurrentTrafficPolicy(ctx)` 用 `ValidateFull()` 读取它；旧四字段读侧不能给限制判定。
- 完整策略没有入站级 `Enabled`/manual/独立额度字段；Node 端也没有 PM04 Binding 的原始 `Enabled`。因此本片的“绑定状态”只指**这次已编译成员是否为空**，不声称独立入站开关、Core listener 是否运行或用户 B 是否合格。空成员入站仍可存在于 Core 配置，纯判定不得删除或修改它。
- 节点父决定来自已交 `quota.EvaluateNodePolicy(完整策略,准确 node CycleUsage)`；只有其返回 `err == nil` 后才调用 F03。父拒绝（包括显式 A0）先于成员数，F03 统一给 `parent_disabled`。完整政策读取、准确 counter 读取或父评估的错误由后继 N06-F01 caller 原样保 cause 返回，不传零 `Decision` 假冒父拒绝。直接 provider、consumer 与旧四字段边界见[已交 F02 task](n06-f02-evaluate-node-policy.md)及[七字段 F09 task](c23-f09-matched-policy.md)对应章节；不重验前片。

## 冻结签名、结果与原因

只新增 `internal/node/quota/evaluate_inbound_policy.go`：

```go
func EvaluateInboundPolicy(binding trafficpolicy.InboundMembership, parent Decision) Decision
```

`binding` 必须取自同一 Node 经 `CurrentTrafficPolicy(ctx)` 成功读取的完整七字段 `InboundMemberships` 中的一项；F01 以后按该切片原序迭代，不从实时 Controller/Draft/展示身份补成员。`parent` 是同次策略和准确 node 周期值经 F02 **成功**返回的 Node A 决定。无另一个 reader、时间、DB、Core、Context 或第二份 enabled 状态。

判定顺序固定：

1. `!parent.Allowed` → `Decision{Allowed:false, Reason:"parent_disabled"}`，不重算 A，也不把父 `node_quota` 或 B 原因当作入站原因。
2. 父允许且 `len(binding.ClientIDs)==0` → `Decision{Allowed:false, Reason:"no_members"}`，仅表示本次编译没有启用的绑定成员，不命令停用入站本身。
3. 父允许且至少一个编译成员 → `Decision{Allowed:true, Reason:""}`；即使成员的 B 资格为拒绝，仍由后继 N06-F04 做逐用户判定。

函数不修改输入，不输出 error，因为上述已校验输入内没有会失败的读取/动作。F02 的 `Decision` 注释可在 `evaluate_node_policy.go` 改为同时准确描述后继本地判定，但**不得改 F02 行为**。本片只交可调用的真实 F03 子片；N06-F01 尚无生产 caller，不计完整 F03 的 3 points，不称已执行/已应用/已运行。F04/F01/F05、Core/maps 配对、Prepare/Push/Apply、Agent、独立入站额度和用户 B 决定都不在本片；未完成债无。

## Worker allowlist、文档与最小证明

唯一正式 Worker 由 PM10-1508 从本冻结提交分配独立 `.worktrees/` 下 clean detached 工作树。**仅可改** `internal/node/quota/evaluate_inbound_policy.go`、`internal/node/quota/evaluate_inbound_policy_test.go`、确需真实来源链的 `internal/node/quota/evaluate_inbound_policy_integration_test.go`、`internal/node/quota/evaluate_node_policy.go` 中 `Decision` 用途注释，以及本 task 的实施证据/启动回执。README、catalog、tracking、PR、产品验收及合并由 PM 独占；不得改 wire/shared contract、DB/migration、Controller/PM08/Agent 产品、旧四字段路径或删除业务代码。遇到精确跨路径需要先报 PM10-1508；真正产品或 ownership 冲突再由 PM→Supervisor。

Worker 最小证明：

- 新函数直接案例证明父允许/有成员、父拒绝/有成员、父拒绝/空成员、父允许/空成员、B 不合格仍保成员时 F03 不代做 B；原因与输入不变。
- 一条最短真实来源消费链：production Controller SQLite 的实际 PM04 enabled/disabled Binding 与 Draft → 已交 `CompileFrozen` 的最终成员 → 已交 `BuildTrafficPolicy`（真实 A/B reader）→ production Node policy singleton `CurrentTrafficPolicy` → 准确 node `CounterRepo.Get(...).CycleUsage` → F02 父决定 → F03。可只构造一入站、一个启用与一个禁用绑定，并将启用绑定关闭后重编译验证空成员；只断言本片与来源关联，不复测整个 F09/Bundle/Apply。证明有成员允许、A 达额先给 `parent_disabled`、空成员 `no_members`，B 拒绝的成员未被 F03误删；策略、计数和函数入参前后不变。已有 F02 test helper 可按需复用。真实读取/父错误由 test-only caller 原样保 cause，F03 不自行打开 DB/执行 Core。只跑本包 `TestEvaluateInboundPolicy` 定向 Go 测试、gofmt 和 diff check。
- Worker 提交产品与 task 实施证据，报告 commit、changed paths、实际测试结果、调用/数据流、剩余边界；delivered 给 PM 后自然完成原 turn。PM 将在唯一 PR 固定 head 独立核 diff/链路与定向验证后验收、合并、归档。

## Reference：实际源码与取舍

PM 已核下列 checkout 的实际 HEAD 与文件，Worker 实施前按同一路径定向实读并在证据中记结果；外部源码仅作依据，未复制。

| Repository / commit | 已读源码 | 采用 / 拒绝 |
|---|---|---|
| `XTLS/Xray-core` `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/proxyman/command/command.go:38-66,88-100`、`proxy/vless/inbound/inbound.go:240-261` | 采用真实入站 tag 下的用户操作与“入站对象/其用户成员”分离；本片纯判定不直接调用 Core 或把成功判定当用户已移除。 |
| `MHSanaei/3x-ui` `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/database/model/model.go:48-60,875-908`、`internal/web/service/xray.go:173-223` | 观察入站、成员与各自启用字段可分离；**不采用**其独立入站开关/额度、每入站用户流量、进程内过滤状态为 XUI 的新字段或第二真相。 |
| `cedar2025/Xboard` `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/Server.php:47-56`、`app/Services/ServerService.php:55-65,90-109` | 观察节点额度与中心用户候选分层；**不采用**商业 group、0/null 无限额度或中心筛用户/HTTP 拓扑来替代 XUI 已交本地 A 和最近 B 限制。 |

## 正式 Worker 通信

本人消息箱 `WORKER-PM10-1508`，直接上级 `PM10-1508`；统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一库 `/work/xui/.local/role-mailbox/state.sqlite3`。从 assigned cwd 按 `docs/README.md` 唯一链→Worker 本任务 route 启动；实际模型/effort/并发/权限只认 `docs/core/DELIVERY.md`，创建/状态/回执/交付按 `docs/core/CODEX_ROLE_WORKFLOW.md` 的通信章节。Worker 首次核 thread/非空 turn/cwd/detached HEAD、[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never、自有 capi 环境、列表可见后 `report --kind status`；阻塞/待决策/交付按对应 kind，收到 PM 指令显式 ack。Worker 不读、管理或等待 Zcode。必要历史对象无。

## Worker 启动回执与实施证据（2026-09-27）

- 启动：assigned cwd 干净 detached `62e2ff65b4b6f83d5c35f4c811e771e4e474e2fd`，用户 `capi` 自有 HOME/CODEX_HOME；现有 App Server 的独立列表可见 thread `01a0e292-325a-7003-911b-2f69ea55cdd6`、非空 inProgress turn `01a0e292-878f-75d3-a3a4-884dda4cf632`，实核 `gpt-6-sol/high`、danger-full-access/never。消息箱已向 `PM10-1508` 报启动 status。`git fetch origin` 后唯一 PM 远端分支仍在上述冻结 SHA；#1508 OPEN。
- 代码提交 `db37192f`，仅新增本包 F03 函数、纯判定/真实来源测试，及 F02 `Decision` 用途注释。`EvaluateInboundPolicy` 先判父拒绝为 `parent_disabled`，再判零编译成员为 `no_members`，否则允许；无读写、Core 动作、B 判断或独立入站状态。
- 真实链：production Controller SQLite migration 的启用与禁用 PM04 Binding、持久 Draft → `CompileFrozen` → 持久 Node A / Client B reader → `BuildTrafficPolicy`；已禁用的 Binding 不进入原序入站成员，B=`disabled` 的启用成员仍保留。完整策略写入 production Node SQLite 单例并重开，准确 node `CounterRepo.Get` 周期 4（与 lifetime/raw 不同）→ F02 → F03 的 test-only caller，分别证明成员允许、A 恰达额优先 `parent_disabled`、全部绑定关闭后空成员 `no_members`；每次判定前后策略/计数不变。缺 node counter 保 `sql.ErrNoRows`，负周期的 F02 错误和关闭 DB 的完整策略读错均返回零结果、保原 cause；未接生产 F01。
- 验证：`PATH=/usr/local/go/bin:$PATH go test ./internal/node/quota -run '^TestEvaluateInboundPolicy' -count=1` PASS（一个真实链测试、四个纯判定子例）；四个获准 Go 文件 `gofmt -l` 无输出，`git diff --cached --check` PASS。未跑全仓或旧产品终验。
- Reference 实读固定源码/commit：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go`、`proxy/vless/inbound/inbound.go`，采用 tag 下用户操作与入站对象分离；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/database/model/model.go`、`internal/web/service/xray.go`，仅观察入站/用户各自启用字段；Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/Server.php`、`app/Services/ServerService.php`，仅观察节点额度与用户候选分层。均不采用其额外字段、商业规则、中心筛用户拓扑或进程内状态；未复制外部源码。
- 剩余边界：仅交 N06-F01 可调用子片；F04 的 B 逐用户判定、F01 生产编排、F05 执行、Core/maps 配对、Prepare/Push/Apply/Agent 均未在本片执行，不计完整 F03 points。旧四字段路径未改；未完成债无。PM 负责唯一 PR、固定 head 验收与集成。
