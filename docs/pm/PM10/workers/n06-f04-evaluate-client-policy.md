# N06-F04 — 最近用户资格与本地到期纯判定子片

[Function #1514](https://github.com/wcyws/xui/issues/1514) / [PM10 tracking #715](https://github.com/wcyws/xui/issues/715) / [主线 #1403](https://github.com/wcyws/xui/issues/1403)。唯一 integrating PM `PM10-1514` / thread `01a0e2a3-4bbd-7a90-9a22-47392aa402e5`，直接上级 `SUPERVISOR`。唯一产品分支 `codex/pm10-n06-f04-client-policy-1514`；原基线 `b5b22b559713593d1c03156db90939df800b19cf`，#1516 STATUS `d2777d692c6a72c359cc97ba1fa7ca13eb58391a` 已随 main `1cc9c6417ce7966747d4b74c1eeef8e2343ecd5a` 实读并快进集成。Worker 的 detached 冻结提交、thread/turn 与实际配置在启动后补记。

## 来源、直接调用与身份

- 中心 `NodeClientBinding.Enabled` 是 Client/Node 关系，在 `drafts.previewSnapshot.projectInbound` 的同次 `CompileFrozen` 投影时筛选；Draft 每个入站仍投影。`CompiledNode.InboundBindings` 原序经 `traffic.BuildTrafficPolicy` 进入完整七字段 `InboundMembership{InboundID,Protocol,ClientIDs}`。中心 B 拒绝的 Client 仍在成员中；成员无入站级 enabled/manual、独立额度或每绑定 B。
- 中心 `NewClientEligibilityService(GetClientPolicy,GetClientLedger).GetClientEligibility(ctx,clientID,now)` 给出 `ClientID/Eligible/Reason/ExpiresAt`，F09 以同次 compiled ClientID 各读一次并写入 `ClientEligibilities`。Node 同一 singleton `CurrentTrafficPolicy(ctx)` 的 `ValidateFull()` 校验资格与 `ClientIdentities` 的 ID/原序、成员 ID/协议及对应关系；旧四字段完整读失败。未来 N06-F01 对每个成员 ClientID 从**同一次完整策略**按稳定 ClientID 精确取资格；同一 Client 可在多个入站复用同一个已下发 B 决定，不用 CoreEmail 或另读中心。
- 现有 `CounterRepo.Get({Type:"node",ID:nodeID}).CycleUsage` 是 F02 的准确输入。F02 在同次完整策略成功后返回 Node A 决定，F03 接该决定与一个成员项，成功给 F04 的入站父决定；`no_members` 时没有 Client 可遍历，不命令停用/删除入站对象。F04 是 F01 后继可调用叶子，F05 执行另属后继；本片不接生产 caller。

## 冻结签名、顺序与错误

仅新增 `internal/node/quota/evaluate_client_policy.go`：

```go
func EvaluateClientPolicy(binding trafficpolicy.InboundMembership, received trafficpolicy.ClientEligibility, parent Decision, now time.Time) (Decision, error)
```

`binding` 和 `received` 都来自同一次成功完整读取；`received.ClientID` 必须恰好是 `binding.ClientIDs` 的一个元素。F04 只做这一处必要的成员配对检查，不重复完整策略校验。配错（含空成员）返回 `Decision{}` 与错误，不把另一用户的资格用于本用户；ClientID 原样比较，不 trim/case-fold。合法配对后的优先级固定：

1. `!parent.Allowed` → `Decision{Allowed:false,Reason:"parent_disabled"}`，不重算节点 A/入站；即使最近 B 也拒绝或本地已到期，先继承父限制。
2. `!received.Eligible` → `Decision{Allowed:false,Reason:received.Reason}`；完整策略已校验该原因为 `disabled`、`expired` 或 `quota_exhausted`，保留最近下发拒绝，离线和时间推进不自动解禁或改写中心拒绝原因。
3. `received.ExpiresAt != nil && !now.Before(*received.ExpiresAt)` → `Decision{Allowed:false,Reason:"expired"}`。仅以已下发到期时刻作本地截止，纳秒精度且**等于时已到期**；不读取/重算完整 B 用量、额度或中心 Enabled。
4. 其余 → `Decision{Allowed:true,Reason:""}`。

上述是对**已成功读取、已校验并精确配对**输入的纯判定。策略 reader、counter reader 与 F02 的错误发生在 F04 前，未来 F01 必须返回零结果并保完整原 cause，不把零 `Decision` 送进 F03/F04 假冒父拒绝；F04 自身只有配错成员错误。函数不修改入参、持久策略/计数、Core 用户、运行/已应用状态，不引入 policyID、第二 truth、事务/回滚或自动放开已下发拒绝。旧四字段 `BuildCollectionBundle→显式Apply/store→collection` 业务保留。本子片不计完整 F04 三点，也不宣称 F01/F05、actual enforced/Apply/Agent 完成；无获准未完成债。

## Worker allowlist 与最小证明

唯一正式 Worker 由 PM 从含本 task 的冻结提交分配 `.worktrees/` 下独立干净 detached 工作树。Worker **仅可改** `internal/node/quota/evaluate_client_policy.go`、`internal/node/quota/evaluate_client_policy_test.go`、确需真实来源链的 `internal/node/quota/evaluate_client_policy_integration_test.go`，及本 task 的启动/实施证据。`evaluate_node_policy.go` 的 `Decision` 注释目前已覆盖 client 用途，本片无需改；PM 独占 README、两 catalog 行、Issue/tracking、PR、独立验收与合并。不得改 wire、DB/migration、Controller、PM08/Agent、旧四字段业务或删业务代码。需越界先报 PM，真产品/ownership/删除冲突由 PM→Supervisor。

- 纯判定直接证明：成员正确/允许，中心 `disabled`/`quota_exhausted` 拒绝保持，已下发 ExpiresAt 的前一纳秒/等号/后一纳秒，父拒绝先于 B/到期，nil ExpiresAt，以及另一成员的资格配错时零决定/error；函数入参不变。
- 一条最短真实来源链：production Controller SQLite migrations 中真实 GlobalClient、enabled Binding 和 Draft → `CompileFrozen` 最终成员 → 显式 Node A/Client B policy 与真实 `GetClientPolicy/GetClientLedger→GetClientEligibility` → `BuildTrafficPolicy` 完整七字段 → production Node SQLite singleton 持久/关闭重开 → 准确 node `CounterRepo.Get(...).CycleUsage` → F02→F03→F04。可用一个允许与一个最近 B 拒绝 Client，验证拒绝者仍在成员、精确 ClientID 配对、允许、拒绝保持、到期等号、A 父拒绝；不重验 F03 的 disabled Binding 筛选。读取前后策略/counter与函数输入不变；无写入/执行。
- test-only caller 按真实顺序检查完整 policy reader、counter、F02 错误并返回零决定与原 cause（至少各一例），不能用 fake provider 或零父决定代替。只跑 `./internal/node/quota` 中 `^TestEvaluateClientPolicy` 定向测试、gofmt、diff check，不重验旧 Function 或全库。
- Worker 提交产品与本 task 的实施证据，并用消息箱 `delivered` 返回 commit、实际路径、测试、Reference 复核及剩余边界；PM 固定 head 独立核真实 diff/调用链和定向验证后验收、合并、归档。

## Reference：实际源码与取舍

PM 已核下列本地 checkout 的实际 HEAD 和源码；Worker 实施前按同一路径定向实读并记录。外部源码未复制。

| Repository / commit | 已读源码 | 本片采用 / 不采用 |
|---|---|---|
| `cedar2025/Xboard` `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/User.php:159-171`、`app/Services/ServerService.php:90-109`、`app/Services/NodeSyncService.php:57-85` | 采用中心先算用户资格、等于到期时失效的边界；不采用 group/plan、中心筛候选后直接当 Node 本地真相或在线通知作为离线自动放开。ServerService 查询的 `>=` 与 User `>` 不同，XUI沿已交 F12 严格 `now < ExpiresAt`。 |
| `MHSanaei/3x-ui` `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/database/model/model.go:48-60,895-904`、`internal/web/service/xray.go:170-223`、`internal/web/service/inbound_traffic.go:328-345` | 观察入站与用户状态/到期可分离、到期 `<= now`；不采用每入站额度/开关、内存过滤或自动续期/套餐行为。 |
| `XTLS/Xray-core` `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/proxyman/command/command.go:38-102` | 观察 tag 下用户 Add/Remove 与入站对象操作分离；Core 不负责 XUI B 资格。本片不做 Core 动作或把允许决定当运行确认。 |

## 正式 Worker 通信

Worker 消息箱 `WORKER-PM10-1514`、直接上级 `PM10-1514`，统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享唯一库 `/work/xui/.local/role-mailbox/state.sqlite3`。从 assigned cwd 按 `docs/README.md` 唯一链→本 task 作为 Worker route；Role 模型/权限/并发只认 `docs/core/DELIVERY.md`，通信/回执/交付按 `docs/core/CODEX_ROLE_WORKFLOW.md` 的通信等待与收口章节。首次核 thread/非空 turn/cwd/detached HEAD、[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never、capi 自有环境、原生列表可见并 `report --kind status`；临时指令显式 ack。Worker 不读/管理/等待 Zcode；必要历史对象无。

## Worker 启动回执与实施证据

- 启动：assigned cwd `capi` 自有 HOME/CODEX_HOME/auth，干净 detached 冻结 HEAD `6e315270cc42446cb72dea337984c550de615b0e`；App Server 原生列表可见独立 thread `01a0e2a8-6a87-7c20-8ec8-9751b934e8e0`、非空 turn `01a0e2a9-0119-7592-ba28-ad436af239bf`，实核 `gpt-6-sol/high`、danger-full-access/never。远端 main `1cc9c641` 含 #1516 STATUS `d2777d69`，冻结 task blob 与本地一致；启动 status 已向 `PM10-1514` 回执。PM 随后通知 README 唯一任务段 `ae9c55d8d084b4a47c4055c53e978c457bd5bf20`（draft #1517，未合并），Worker fetch、实读并在干净 detached 工作树 fast-forward 集成至该 HEAD，以 instruction `pm10-1514-readme-ae9c55d8` handled 回执；签名/allowlist/测试合同未变。
- 实现：只新增 `EvaluateClientPolicy`。先按原样 ClientID 检查资格属于该入站成员，配错返零决定/error；合法配对按父拒绝、最近 B 拒绝、本地 `now >= ExpiresAt`、允许的冻结顺序返回。函数无 reader、DB/Core 或副作用。
- 真实来源链：production Controller SQLite migration 的两个 GlobalClient、启用 Binding、持久 Draft → `CompileFrozen` 原序双成员 → 真实 Node A/Client B policy repository 和 `GetClientPolicy/GetClientLedger→GetClientEligibility` → `BuildTrafficPolicy` 七字段（中心 `disabled` 的 Client 仍在成员）→ production Node SQLite 单例持久、关闭重开 → 准确 node `CounterRepo.Get(...).CycleUsage=4`（与 lifetime/raw 值不同）→ F02→F03→F04 的 test-only caller。实证允许、最近 B 拒绝在时间推进后仍保 `disabled`、已下发到期等号 `expired`、A 达额先 `parent_disabled`、身份错配零结果/error；纯测试另覆盖 `quota_exhausted` 保持、nil 到期、到期前/等号/后纳秒及父优先。判定前后完整策略和持久 counter 相同，直接函数入参不变。真实缺 node counter 保 `sql.ErrNoRows`，负周期的 F02 错误与关闭 DB 的完整策略读取错误均由 test-only caller 返回零决定和原 cause；未接生产 F01。
- 验证：`PATH=/usr/local/go/bin:$PATH go test ./internal/node/quota -run '^TestEvaluateClientPolicy' -count=1` PASS（真实链 1 顶层/3 子例，纯判定 1 顶层/9 子例，0 FAIL/SKIP）；三个新增 Go 文件 `gofmt -l` 无输出，`git diff --cached --check` 通过。未跑旧 Function 或全仓。
- Reference 实读固定 checkout/commit：Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/User.php:159-171`、`app/Services/ServerService.php:90-109`、`app/Services/NodeSyncService.php:57-85`，采用中心先算资格及等于到期失效，拒绝其 group/plan、中心筛选/在线通知替代节点最近限制；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/database/model/model.go:48-60,895-904`、`internal/web/service/xray.go:170-223`、`internal/web/service/inbound_traffic.go:328-345`，仅取入站/用户状态可分离和 `<= now` 到期事实，不取独立入站额度/开关、内存过滤和自动续期；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go:38-102`，仅确认 tag 下 Add/Remove 用户与入站对象操作分离，不在本片做 Core 动作。未复制外部源码。
- 剩余边界：本片仅供 N06-F01 后继调用，不计完整 F04 三点；F01 编排、F05 实际执行、Core/maps 配对、Prepare/Push/Apply/Agent 均未交。旧四字段业务未改，未完成债无；PM 独占 PR 固定 head 验收、合并和生命周期收口。
