# Node A 显式固定周期与离线自动重置 #2048

版本：v3，2026-10-14。行为沿原 v1；授权取 version4，在前次迁移夹具补项上仅增加原 Agent 快照键计数测试。唯一 Worker 已交回完整实现/回归/实机原件；PM已用派工前新输入独立亲验完整fixed能力。实现、current/catalog同PR2049，精确合并及Worker生命周期取原Issue/消息箱。

## 可验收结果与执行身份

正常 Nodes 为一个已有 Node 明确设置首个 UTC 重置时刻和正整数秒间隔，经现独立 A 保存、SSH/CLI/IPC、同 Node DB 与唯一 traffic owner，在 Controller 离线时自动清准确 A cycle 并按当前 A、最近收到 B 和本地 expiry 实际施限；原完整 snapshot/default poller 保存原件，正常详情及同 DB/key 新进程、浏览器读回计划、提交与当次执行事实。只完成 N06-F11 fixed 子类型，日历 daily/weekly/monthly、Client B 自动周期保持后继。

任务 [#2048](https://github.com/wcyws/xui/issues/2048)，PM tracking [#715](https://github.com/wcyws/xui/issues/715)。唯一产品分支 `codex/pm10-node-a-auto-cycle-2048`，基线 `c5c01387de75541875b3ca977379ccd4379b698c`；产品和授权 current/catalog 在同一 PR，冻结提交及唯一 PR 取该 Issue 的实际发布回执。Integrating PM `PM10-2048` 直属 `SUPERVISOR`，assigned `/work/xui/.worktrees/pm10-node-a-auto-cycle-2048`，capi 自有 `gpt-6.1-sol/max`、never/full。

唯一 Worker `WORKER-PM10-2048` 直属 `PM10-2048`，由 PM 在 `/work/xui/.worktrees/pm10-node-a-auto-cycle-worker-2048` 分配 detached 工作树，起点必须是包含本合同的实际冻结提交。初始 `gpt-6.1-sol/high`：fixed 行为及真实 provider 已核定，适用默认有界实现配置；实际 thread/turn/config 与启动理解原件保存本题 `.local/worker/startup.json`，创建请求及结果归 PM 的 `new-PM/worker-{request,result}.json`。Worker 返回提交，不另开产品分支或 PR，不创建辅助会话。

唯一启动 `docs/README.md` → USER_REQUIREMENTS/DELIVERY → Worker route → 本任务；通用 Role、配置、通信和生命周期不在此复制。必须取 PRODUCT 的中心保存与应用、两层流量、清零、Agent 配置、计量模式；ARCHITECTURE 的总体框架、依赖方向、现 traffic owner 和完整观察；catalog 下列 18 个完整适用合同及直接边。现 provider 与复用结论按下面指针选读，不递归全部历史。

## 显式输入、身份与有限计划规则

独立 A GET/PATCH 增 `reset_policy`。GET 明确返回当前计划或 null；PATCH absent 保留、null 明确关闭，启用仅接受：

```json
{"kind":"fixed","first_reset_at":"2026-10-14T12:30:00Z","interval_seconds":149}
```

示例不是产品默认。首时刻是用户填写的明确 UTC 时刻，按 RFC3339 的 UTC 值规范为一致的 UTC 表示；间隔是可计算的正整数秒，类型及数值边界只为正确表达、时间计算和现 lossless 传输，不另设业务最小周期、时区或套餐规则。拒绝其它 kind、缺值、null 子字段、重复/未知字段和非整数间隔。UI 不预填开启或首时刻/间隔；展示 UTC 和秒，未修改计划时不默默重置它，明确关闭发 null，保存失败保实际编辑及原错误。

新计划或与当前/最近保留计划内容不同的计划，中心要求首边界在本次保存时的未来。中心沿同一 A 行仅保留当前/最近一个计划，用于识别停用后恢复相同内容；不保存所有旧计划历史。相同内容（包括停用后恢复最近计划）可在首时刻已过去时再保存/同步，不能重新起算。中心保存、编辑或关闭不清任何 cycle，计划关闭后 next 不再作为已安排边界。Clone 只复制原 quota/mode，清当前与最近计划，不把源 Node 的周期带入新 Node。

Node 仅用已收到的独立 A 计划，不从中心当前值、收到时间、AgentConfig/env、Draft、4/7 字段 Bundle、manual epoch、B 或 expiry 推导计划。延迟收到仍使用原 anchor。计划内容标识独立于 A content ID：quota/mode-only 修改不换计划身份；新 A content ID 覆盖 quota/mode/显式计划（包括 null）。相同 instant 与 interval 使用一致内容标识。

Node 同库原 PM10 metadata 原子保存收到 A 与唯一当前/最近计划关联进度。关闭保留最近计划的已提交进度但停止到期处理，恢复相同最近计划复用该进度；不同计划替换这一个进度关联。再切回已被替换的更早计划属于新计划，中心要求未来 anchor，不增加历史计划缓存。禁用期间跨过的多个边界在恢复同计划后只追至当前最新到期边界。

共享 decoder 保持严格旧四字段 request、旧三字段 received 可读。旧请求只更新明确 quota/mode，保留已收到计划及其进度；新 request 明确携带第五字段 `reset_policy`（null 合法），原必需字段仍不得缺/重/空。保持旧 `[quota,mode]` hash 语义；新 ID 覆盖规范化计划。若 legacy 请求合并既有计划，持久规范化 A 内容与本次 legacy receipt 身份按各自事实关联，不能把旧 hash 假称含计划。center 本题 sender 发明确计划字段；旧 Node 拒绝新字段时保中心 Saved 和实际 sync error，不改发旧格式伪称已收到计划。原八字段 Apply 回执仍精确匹配本次 NodeID/request ID，原 applicability/execution/enforcement/recovery/failure_phase 不改为未来执行保证。

## 到期事务、计量与施限

唯一连续 traffic owner 与 Apply/A/B/manual/tick 串行；使用其首个和每个现正常 tick，不新增 ticker、writer、cron、配置入口或 Controller 调度器。到期检查在原 blocked/source 判断和 raw 采集之前。

```text
latest_due = anchor + floor((now - anchor) / interval) * interval   # now >= anchor
若 latest_due > 已提交逻辑边界：
  同一个短 WithStateTx：准确 Node A cycle_usage=0/updated_at + 最近计划进度
  原非 reset Stats 增量采集 → 当前 A/最近 B/本地 expiry 的 F01/F05
  只记录这次到期轮次实际执行结果
```

错过多个边界只提交最新边界一次，不逐个重放；next 按 anchor+整数间隔计算，不按实际执行时刻平移。重复同步、相同计划编辑、同边界 tick、Agent 重启及实际时间回退不清已提交边界后的新用量。时间回退时不降低进度或 next。

只修改现准确 Node counter 的 cycle_usage/updated_at，不改 history、raw、boot、其他 scope、B 或 `traffic.node_cycle_epoch`。缺准确 counter 行保持真实 NotFound，不补零。counter 更新与逻辑边界、实际提交时刻、next 和“已提交/执行待核”同事务；进度写失败回滚先前 counter 写，保实际 cause。计划保存与进度关联也必须原子，不能短暂读到新计划配旧进度。

只清已经持久化 cycle。尚未采集 raw 的 delta 仍按原非 reset 算法在后续实际采集时计入当前周期；不建分时账本、不宣传精确墙钟分桶。Core 正常重建的 raw/boot 变化保原算法。

提交不依赖 Core 当前可用，也不解锁 blocked、不恢复未知窗口或无条件放行。source 缺失/blocked/collect/F01/F05 失败按现 error/partial/unavailable 保存真实状态；原成功 Push 恢复和原一次有界恢复的可信约束保持。自动周期不另造 retry/recovery，普通后续 tick 仍按原主链执行。

进度提交先记 pending，随后仅根据该次到期轮次实际结果写 complete/partial/unavailable 与安全失败阶段。结果持久化失败不能显示 complete，也不能再清同边界；原 pending 保留且返回真实 cause。普通后续成功 tick 不覆盖此前到期轮次的失败历史为成功。没有已提交边界时执行结果为空；该历史记录不重建当前 Core 执行窗口或当前 runtime confirmation。

manual 继续原 bodyless HTTP202/Task/admission/epoch、准确 cycle 短事务与 reconcile(false)。manual 不启停、挪动或重新武装自动计划，自动事务不写 manual epoch。保留既有兼容/业务分支，无业务代码删除授权。

## 独立安全观察与正常详情

snapshot.xui/v1 增可缺独立 `node_a_cycle` 段，value/duration_ns/error 沿现 section 形态。PM10 同 owner 只读提供安全 typed 值：NodeID、已收到的当前 plan（关闭为 null）、当前/最近关联 plan ID、启用时 next、最后逻辑边界、实际提交时刻、那次到期执行状态及安全失败阶段、observed_at。关闭时当前 plan/next 为空，保留的最近进度明确标为历史，不称仍安排重置。尚无计划事实与段缺失未知分别如实表达，不用假时间/零或当前中心 plan 补值。

读取不做 due、采集、清零、施限或恢复。字段具体 Go 类型/内聚方法由 Worker 按现风格择优；canonical 安全 JSON 字段使用 `node_id/reset_policy/plan_id/next_reset_at/last_reset_at/last_committed_at/execution/failure_phase/observed_at`，时间 UTC，未发生值为 null。值不暴露内部路径、SQL、Core config、凭据或完整 cause，cause 留本地实际错误原件。

段缺失为未知；畸形只使本段不可消费，成功可消费的 NodeID 在直接 read 和 default 保存两条入口均核真实目标。其余五段和可空 runtime confirmation 依原规则各自成功/失败；traffic 六字段、F11 事务→提交后 F12→独立保存完整 raw BLOB 的顺序保持。不得让新段错误抹掉已入账或其它成功段，不另建结果表/库。

正常 Nodes 详情明确分列中心保存、Node 收到、cycle 已提交和该次施限；原 Node observed_at/逐行时间、Controller received_at、本次 read_at 保留不同含义。GET 只读同库，不 SSH/采集/写/F11/F12。新旧进程及浏览器回看旧观察，不据旧 complete 推当前在线、同步、执行或完整 ready；当前执行确认仍走原合同。

## 已核 provider/consumer 与实际接缝

| 接缝 | 本题行为及仍有效来源 |
|---|---|
| C23-F01 / 中心 A | NodeQuotaEditor → 既有 PATCH handler/PolicyService → Repository.Get/PutNodeQuota → SyncNodeQuota。现同库前向迁移新增计划，2010/2011/2012 历史定义不改；可用2015，最高3008保持。取 [独立策略](explicit-policy-entry.md#2-a-独立保存和执行的最短链) 的 A-only、initialization/Clone、保存与同步分列。 |
| N08-F04 / N02-F08 | 原 `xnode traffic policy apply --json` → 共享 DecodeNodeQuotaRequest → IPC typed provider → owner → SaveNodeQuota；bundle strict 4/7 未扩展。 |
| N01-F01/F03、N06-F11 | RunAgent 在同 DB/现 owner 装配 scheduled leaf 与只读 collector；到期检查置原 blocked 前。取 [连续 owner](node-traffic-autonomy.md) 的单 writer、窗口/恢复信任边界。 |
| N03-F03/F23、N06-F01/F05 | 既有 WithStateTx、准确 counter、meta → 新 scheduled 短事务 → 原计量/资格/实际 Core。取 [Node A/manual](node-a-traffic.md) 的准确 scope、raw 保全、epoch/Task 及 current A/latest B。N03-F14 仅移除错误的 scheduled 规划 caller，manual 行为不改。 |
| N10-F06/F07、C22-F02/F03、C03-F04 | BuildNodeSnapshot/IPC → ParseNodeSnapshot → 原默认 poller F11/F12 → 原 raw 保存；新段独立隔离并核目标。取 [完整观察](../../PM09/workers/node-latest-details.md) 的默认生产来源、raw/receipt 和 GET 纯读。 |
| C02-F10/C29-F02 | SavedObservationView → nodes safe DTO → REST lossless validator → NodeDetails；不把 typed 新段混入原 readonly traffic/admission。 |

catalog 仅 C23-F01、N08-F04、N01-F01、N01-F03、N06-F11、N02-F08、N10-F06、N10-F07、C22-F02、C22-F03、C03-F04、C02-F10、C29-F02、N03-F23、N03-F03、N03-F14、N06-F01、N06-F05 的授权语义字段及直接两端。N01-F03→N06-F11 记真实调用，scheduled 不调用 manual N03-F14。不改 ID/name/points/永久 owner，不清其它镜像排版或规划范围。

## 实际写入子集与文档责任

原授权 `/work/xui/.local/supervisor-auto-cycle-20261014/allowlist.json` version4，SHA256 `91253d2fbc9576d72386066dcd83378405200b4ecc4c4353f88cc0f9f3b3d915`；assignment SHA256 `771200755d1888a821a8ff147bbb55110cc731537ac4a80b3892dd1f2ab594a7`。前次迁移夹具补项保持；本次仅加原 Agent 快照计数测试 [实际发布](https://github.com/wcyws/xui/issues/2048#issuecomment-6171290581)，产品/永久 owner 保持。共享 `.local` 文件不等于 Git 自动同步；本次合同精确提交由 PM 发给原 Worker fetch/read/integrate 并回执。下列 71 个精确路径为本次冻结子集，允许按真实需要更少写；需其它路径先反证给 PM，不自行扩目录。PM 可在原 75 上限内明确修订本合同后定向传版。

Worker 仅写下列产品/证明及本文件的实际实现/材料与证据段，PM 在收到提交后单写其余 current/catalog，阶段内无共享 tracked 双 writer。

```text
internal/contracts/trafficpolicy/node_quota.go
internal/contracts/trafficpolicy/node_cycle.go
internal/controller/traffic/node_quota.go
internal/controller/traffic/policy_service.go
internal/controller/traffic/sync_node_quota.go
internal/controller/traffic/clone_node_policy.go
internal/controller/store/traffic/node_quota.go
internal/controller/store/traffic/node_quota_tx.go
internal/controller/httpapi/traffic/policy.go
migrations/controller/traffic/migrations.go
internal/node/state/trafficpolicy/node_quota.go
internal/node/state/trafficpolicy/node_cycle.go
internal/node/quota/scheduled_resets.go
internal/node/agent/traffic_runtime.go
internal/node/agent/node_cycle.go
internal/node/agent/run.go
internal/node/metrics/node_snapshot.go
internal/node/ipc/telemetry/snapshot_handler.go
internal/controller/telemetry/parse_node_snapshot.go
internal/controller/telemetry/saved_observation.go
internal/controller/telemetry/read_node_observation.go
internal/controller/telemetry/observation_view.go
internal/controller/nodes/get.go
web/src/api/types.ts
web/src/api/restApiClient.ts
web/src/features/traffic/NodeQuotaEditor.tsx
web/src/features/traffic/PolicyResults.tsx
web/src/features/nodes/NodeDetails.tsx
internal/controller/store/traffic/node_quota_test.go
internal/controller/app/migrations_test.go
internal/controller/app/node_delete_integration_test.go
internal/controller/store/nodes/delete_unused_test.go
internal/controller/httpapi/clients/delete_test.go
internal/controller/httpapi/drafts/diff_integration_test.go
internal/controller/store/traffic/client_policy_test.go
internal/controller/store/traffic/contributions_test.go
internal/node/metrics/node_snapshot_test.go
internal/node/ipc/telemetry/snapshot_handler_test.go
internal/node/agent/run_test.go
internal/contracts/trafficpolicy/node_cycle_test.go
migrations/controller/traffic/node_cycle_test.go
internal/node/state/trafficpolicy/node_cycle_test.go
internal/node/quota/scheduled_resets_test.go
internal/node/agent/node_cycle_integration_test.go
internal/controller/telemetry/node_cycle_test.go
internal/controller/app/node_cycle_production_test.go
web/src/api/node-cycle.test.ts
web/tests/NodeCycle.component.test.mjs
tools/node-a-cycle-proof/README.md
tools/node-a-cycle-proof/input.example.json
tools/node-a-cycle-proof/run.py
tools/node-a-cycle-proof/browser.mjs
tools/node-a-cycle-proof/main.go
tools/node-a-cycle-proof/node_runtime.go
docs/pm/PM10/workers/node-a-auto-cycle.md
```

PM 单写下列当前/调用双方文档（同 PR，按实际影响精确段落），不要求全局递归清理：

```text
docs/pm/PM10/README.md
docs/pm/PM10/PLAN.md
docs/pm/PM01/README.md
docs/pm/PM02/README.md
docs/pm/PM08/README.md
docs/pm/PM09/README.md
docs/pm/PM16/README.md
docs/core/PRODUCT.md
docs/core/ARCHITECTURE.md
docs/core/STATUS.md
docs/core/DELIVERY_STAGES.md
docs/core/REFERENCES.md
docs/catalog/active_function_ownership.csv
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/active_call_edges.csv
docs/catalog/API_COMMANDS.md
```

现 Controller migration composition 的精确清单/计数随前向定义同步；保“原14到2014”夹具真边界及旧 row/schema/冲突/无敏感日志断言，不跳过失败或改旧2010。新2015追加在原三项 Definitions 后，保原 `[0]`/`[:2]` 旧夹具意义。此次六个补项：前四仅将原无列 Node A INSERT 明确为 `(node_id,quota_bytes,mode)`，保删除/Guard/Diff原业务与断言；后两个 traffic 测试仅修原2014前置后的升级/reopen精确期望和消息，纳入2015及现3007/3008，原入账/rollback/key/行列断言保持。共享已授权 helper 明确保原11步到2014；基线已有精确3006期望漂移单独记录，不归因本题。新/旧 wire、核心 state/transaction/owner 和新独立段用必要定向证明；HTTP/domain 可由真实 production 集成覆盖，不逐层写重复测试。

`internal/node/agent/run_test.go` 仅限 `TestRunAgentServesPersistentSnapshotAndStops` 固定快照键计数 7→8 及对应失败提示，保原 schema、六段结构/具体值、证书隔离、counter、IPC/Agent 退出及资源断言。新独立段证明仍在原授权测试内；缺 XRAY/controller/evidence 环境的原生产矩阵整包失败与本题定向/实机结果分别记录，不省略必要验证。

## Reference 实读与采用

accepted Reviewer [原判断](https://github.com/wcyws/xui/issues/1403#issuecomment-6163122950) / `findings.md` SHA256 `49ab8319d0208e395af44cc42e9cf49f45053276735a25c465989a516b0718ae` 作为已核输入，不唤醒 accepted Role。PM 自行复核缓存原文件与实际源码，8 文件 hash 原件在本题 `new-PM/reference-verified.json`。

| 固定源及实读 | 采用 / 拒绝 |
|---|---|
| [3x-ui 2730e4d](https://github.com/MHSanaei/3x-ui/tree/2730e4d071ae7d05225d44930463fccfa89b630e) 的 `internal/web/job/periodic_traffic_reset_job.go`、`internal/web/service/traffic_writer.go`；`internal/web/web.go` 340–392、`internal/database/model/model.go` 46–74 | 采用显式设置、单串行 writer 与短 DB 操作后独立执行；其 central cron、系统周期/default、inbound/client 重置范围、额外恢复及放行规则不适用。 |
| [Xboard 4f48e61](https://github.com/cedar2025/Xboard/tree/4f48e61a2cbc6db5338872b6bdb45ef954ec1256) 的 `app/Services/TrafficResetService.php` 核心 reset 事务、`app/Models/User.php` 168–205、`app/Console/Kernel.php` | 采用持久 last/next 与 usage 同事务；不采用 central everyMinute、isActive gate、套餐/expiry anchor、月历 clamp、manual 重算 next、日志/cache/hook。 |

Worker 自行实读适用源后自主择优，源码缓存位于原 Reviewer `reference/` 只读复用；不复制实现或改 reference checkout，不重开已成立比较。实际采用/拒绝原位落此任务与 REFERENCES。

## 可运行证明与资源安排

Worker 交一个可替换输入的入口，允许精确六个 `tools/node-a-cycle-proof/` 文件容纳材料，不要求建齐、不复制两套旧 proof 或增依赖 manifest。可复用既有 [client observation proof](../../../../tools/client-observation-proof/README.md) 的正式 Controller/嵌入 SPA、SSH/CLI/Agent/官方 Core 与浏览器 helpers，但本题实际 Node 优先用户 VM，不把旧模拟 SSH producer 的 PASS 充当外部 VM 真实链。

VM `10.1.2.22` 已实核 Debian12/amd64；当前无 XUI/Core 进程/units，有明确保全 `/etc/xui/preserved-core.json`、`/var/lib/xui/preserved-{identity,ledger-restriction}.json`、旧 state.db 和 agent 文件。凭据只从 `/work/xui/.local/user-resources/node-test-vm-20261012.json` 受限 profile 在内存读，不写日志/Git/GitHub。使用本题独立 Node runtime/state 目录、原生产 CLI/Agent 和实际官方 Xray；公共 unit/管理路径若确需暂用，先核不存在并只留下本题文件。完整保全文件字节/hash 在前后核对，不覆写旧 DB/key。VM free 约487MB，按需上传一次构建，不顺手清其它资源；缺依赖普通处理，不另申请 VM。

PM 为本题 VM 单写协调者：Worker 阶段获本题隔离资源写权，PM 亲验阶段待 Worker 正常退出并释放才写；任何失败注入只作用于本题隔离 DB/进程。运行临时材料统一 `/work/xui/.local/pm10-node-a-auto-cycle-2048/worker/` 与 `new-PM/`，新 run 使用独立 root/DB/key，不覆写旧成功或失败。共享根、c002、PM17 refs、old-stack.bundle 和原 `.local` 明确保留；不涉及 `10.1.2.3`。

入口记录输入/oracle、源码/二进制 hash、前提、准确命令、原 stdout/stderr/exit、截图/浏览器结果、Node/Controller DB 与 raw snapshot、时间和退出。计划必须由正常 UI 真正产生并读回，不能 seed 计划/进度/定时回执。身份/Draft/其它 scope 对照 fixture 必须标明准备步骤；实际施限与正向来源只用原 Push/认证 SSH/原 CLI/UDS/连续 RunAgent/官方 Xray Stats/SQLite。

最小关键链：

1. 正常 Nodes 显式设置 plan、中心 readback/原同步/Node received；同 plan 和 quota/mode-only 修改不重置进度。正常关闭、读回、恢复同最近 plan 保进度且不立即清零。
2. Controller 停止后真实流量使 A 耗尽，跨一次边界在同 owner 自动提交，允许身份新连接恢复，最近 B disabled 与本地 expiry 身份仍拒，管理仍可达。核 counter、逻辑与实际时间以及原 B/history/raw 的真实影响。
3. 新用量后重复同步/同边界 tick/Agent 重启不清新用量；一次停机错过多个边界只提交最新边界。manual 保原 epoch 并不移动 next。原 source/窗口恢复流程不被本题替换。
4. 中心恢复后原 default poller 保存完整 raw，新 GET/正常详情显示原 received/observed 与本次 read；同 DB/key 新 Controller/浏览器回看；GET 前后相关持久状态无写，读不 SSH，原默认 poller 的活动独立分类。
5. 一次真实 SQLite trigger 在 counter 更新后进度写入失败，counter 和进度同回滚；一次提交成功而 source/F05 真不可用，读回“已提交/执行 unavailable”，有新用量后同边界再检查不清。定向核旧无段、畸形段隔离、可消费错 NodeID 拒绝及新旧 A wire，不扩原矩阵。

首次真实集成由 Worker checkpoint → PM，报告 UI→received→offline due→实际 Core 的原件位置和仍缺项，继续授权工作；完整 Worker 交付报告包含 exact commit/实际路径/可运行命令/原件/退出，并自然 final。PM 不用 PASS 文本代替审 diff、provider/consumer 和亲跑；材料缺或大改在原未 accepted Worker 返修，PM 不接收后长期开发它应交的 proof。

## PM 独立输入与预期（派工前选定）

PM seed/oracle 保存 `/work/xui/.local/pm10-node-a-auto-cycle-2048/new-PM/pm-input-seed.json` 和 `pm-oracle.json`。使用新 Node `pm2048-cedar-node`、三个不同 Client `pm2048-cedar-open/denied/expiry` 及独立 UUID；A `3145728` bytes / outbound_only，后续 quota-only `3145927`；正常连接返回 `4194304` bytes 使 A 耗尽，边界后 probe `32768` bytes，B 各自 `104857600` bytes，denied 显式 enabled=false，expiry 明确在首边界前31秒。

独立固定间隔149秒；首 UTC anchor 在 PM 实跑构建及环境就绪后、任何本 run DB/Node 业务准备前，以该时刻 UTC 整秒+240秒一次物化到输入/oracle（expiry=anchor−31秒），随后原 UI 明确填这个绝对值。此动态值只解决将来时刻不能在长实现前预定的问题，输入规则和 literal 已先选定；不采用 Worker 的 anchor、DB/key、PASS 或 oracle。若前提耗时使 anchor 已过去，保失败 run，重新独立物化新 run，不改产品时间来凑结果。

预期：耗尽 A 时 open/denied/expiry 均拒，首边界后仅 open 的新连接恢复；B disabled 与本地 expiry 不受 A reset 放行。进度逻辑值按 literal anchor/149 算，commit 是实际时刻且不早于逻辑边界；非到期操作不移动已提交进度，同边界保新增 cycle，停机跨界只推进最新。manual 只清 cycle/改 manual epoch，auto 不改 epoch；事务失败严格回滚，提交后执行失败保 committed 与真实 unavailable；history/raw/B/其它 scope 按真实 delta 保存。关闭/恢复同计划、旧请求以及同 key/browser 回看按上述合同逐事实判断。

PM 在 Worker 释放资源后独立运行该最小链，审 all affected diff/实际调用及安全投影，补授权 current/catalog/References，维护唯一 PR/#2048/#715。必要证明通过后不重跑未变旧矩阵。整能力交付需同 PR merge、Worker 真实 natural completed/error=null、PM 验收/close/按 exact cwd 服务归档读回、干净 detached Worker 树及远端 head 收口；PM assigned 保 clean 待 Supervisor 关闭。不得把 takeover、freeze、保存 plan 或增加 timer 当 delivered。

## Worker 实际实现与材料（2026-10-14）

实际主链为 `NodeQuotaEditor` 的显式 UTC/秒输入 → 原 PATCH/PolicyService/同库 A repository → 原 SyncNodeQuota/SSH/CLI/IPC → 原 traffic owner 的 A 保存及 scheduled tick → 同一个 Node DB `WithStateTx` → 原非 reset Stats/F01/F05 → 原 snapshot/default poller/raw BLOB → 同库只读 GET/正常详情。新 Controller 前向定义2015追加原三项尾部；旧2010定义及旧迁移前置保持。Node 复用 `node_meta` 的 `traffic.node_a_cycle`，仅保当前/最近 plan、请求 receipt 身份与最近进度；不新增 ticker/config/第二数据库或历史计划缓存。manual 原 epoch/接缝保持，auto 不调用 manual。

必要定向证明覆盖新旧/null wire、相同规范 UTC hash、同计划/关闭恢复、latest due、真实 SQLite counter 先写后 progress 失败同回滚、缺准确 counter 不补零、blocked 仍提交及结果写失败保 pending/同边界新用量、可选段旧缺失/畸形隔离/错 NodeID 拒绝和 lossless/UI 保存失败保输入。原 Controller migration/删除/guard/diff/Client ledger 测试仅按授权改前向清单或明确旧 INSERT 列；原3006精确期望已有3007/3008漂移与本题2015分开记录，不修改旧业务/入账/rollback断言。无业务/fallback/兼容分支删除。

可替换输入入口及命令见 [`tools/node-a-cycle-proof/README.md`](../../../../tools/node-a-cycle-proof/README.md)。完整真实运行原件 `/work/xui/.local/pm10-node-a-auto-cycle-2048/worker/run-09/`：预先 `input.json`/`oracle.json`、冻结 `entry-source/`/hash、实际 `executions.json`（Controller PID/退出码0/UTC请求及退出时间）、正常 UI 图片/读回、原 Push Task/SSH/CLI snapshots、实际 counter、默认原 `persisted-raw.json`、同 key 新 Controller/browser，以及 `result.json`、`release.json`、`release-live-check.json`。本 Worker literal 首边界 `2026-10-14T13:58:19Z`、79秒间隔、A524288/outbound_only、后续quota524487、真实1048576字节耗尽；三独立 Client 的 B disabled/本地 expiry 负控与允许身份恢复均实际执行。此参数仅证明输入，不是产品默认，PM另用自己的冻结 oracle。

run-09已完成中心停机离线due/Core正负控、quota/关闭恢复不重置、同边界新用量/重启保全、manual不动next/auto不动manual epoch、多边界仅最新、真实counter→progress trigger回滚、缺 retained source 仍提交且执行unavailable，恢复原窗口后新实流量持久化且同边界重启保全。default poller保存原raw，四条GET SQL全SELECT、零写零SSH，相关完整状态前后相等；同DB/key新Controller/浏览器真实重开。官方Core26.7.28的私网默认block用正常Draft raw patch明确仅允许受控TCP源地址，无模拟Stats/执行结果。窗口恢复/未采集raw仍按原算法，不称墙钟分桶。

run-01到run-08全部失败原件保留；run-05首段已核但当时Controller停机PID/time未记录，不补造事实。后续run记录真实值。run-06的证明trigger JSON path错误、run-07未采集raw遇原Core重建及run-08浏览器重读等待竞态均保原件；修正仅证明入口/fixture。原Core binding未启动unit不loaded的最小复现与原私网block原因保在同Worker材料root。

本题独立 Node runtime/DB 与Agent私有mount namespace保原资源；run-09退出只停本题Agent/Core、删除本题临时wrapper/unit/inbox/runtime，`/etc/xui`/`/var/lib/xui`五个保全文件前后SHA256一致，live检查已无本题进程/临时路径。VM已报告释放供PM亲验，旧DB/key及共享`.local`保持。总体证明清单与测试日志在 `/work/xui/.local/pm10-node-a-auto-cycle-2048/worker/verification.json`。Worker交付仍不代表PM独立验收、merge或accepted。

run-09实际active Controller使用既有behavior-preserving SQL/SSH observer overlay构建（保原provider行为并记录调用stack），`xpanel-normal`另保留正常生产构建；不称active是未观察构建。该轮`entry-source/main.go`与产品提交872d6a只差移除一次未使用结果的提前`json.Marshal`，末尾实际Draft编码/写入完全保持；此差异已核，不重跑已通过VM，PM从交回exact commit独立构建亲跑。

最终取版已核合同v3/allowlist v4与来源`f997266a31352733e9b8ea642e2cea4c1abee53f`；仅同步授权段并保已提交Worker证据。新增授权`run_test.go`仅修固定keys7→8及对应提示，原schema/六段结构/值/证书隔离/counter/IPC/退出断言未改；`TestRunAgentServesPersistentSnapshotAndStops`与结果失败/blocked owner定向回归已通过，原失败日志仍保留。必要Controller五包、shared wire/state/安全projection/metrics/IPC、现Nodes/策略/详情组件与TS/normal build证据均已完成；既有三项Agent完整生产矩阵缺指定环境的失败保持独立，不称整包全通过。本题Worker剩余为空，PM独立亲验/最终current/catalog/merge/accept仍由PM完成。

## PM 独立验收与产品收口

PM从原Worker三提交独立集成到 `ef87ca6deef78fb647fe0a53f890609d0056cfe4`，交回50个产品/材料/任务blob与Worker `833d052b0563ae5d338c7acf7759da10081f1662`全相等，随后单写授权current/catalog。派工前seed SHA256 `63c74673fc59cade8b271169ac000a304d6ac5d61497a87f5bff1706aa788350` 的cedar身份/A/149秒经同一入口落实为首UTC `2026-10-14T15:41:00Z`；全新Node DB/key及plan完全由正常UI产生。准确命令、input/oracle、entry源码/构建/官方Corehash、原stdout/stderr、所有PID/退出和截图在 `/work/xui/.local/pm10-node-a-auto-cycle-2048/new-PM/independent-run-02/`；入口exit0，九项真实结果成立、remaining=[]。此参数仅独立证明，不是产品默认。

Controller PID84525于15:37:05.544579Z实际退出0，真实4194304字节耗尽A后三身份均拒；首边界15:41:00Z提交于15:41:00.132791804Z，open32768字节新连接恢复、B disabled及本地expiry仍拒。同边界cycle=65938经过quota+199、关闭、恢复同计划及Agent重启保持，manual只清A/推进原epoch、不挪next。停机错过三个边界，真实trigger在准确counter已UPDATE到0后抛 `proof-after-real-counter-update (1811)`，counter及progress全回滚；移除后仅补最新15:48:27Z、commit15:48:33.479640879Z、next15:50:56Z。自己source暂移后15:50:56Z清零已提交、执行unavailable/source，恢复source/新流量/重启仍保该历史失败和新cycle32969，不重清同界。

原default poller保存完整raw，正常详情GET全部SELECT、零写零SSH；原观察/接收与本次read时间分列，同DB/key新Controller/browser成功。主实机运行active Controller为既有behavior-preserving SQL/SSH observer overlay，真实provider不替换；另以同源码正常无overlay生产binary、同DB/key新browser重开亲验，安全九字段与持久raw一致，所有表/schema/行值/raw保持、进程实际退出0，原件在 `new-PM/normal-reopen-probe-02/`。旧complete不确认现在在线/施限，未采集delta按原算法进当前cycle，不称墙钟分桶。

PM integrated key tests覆盖strict旧/新wire、进度/原子事务、blocked/结果写失败及原完整snapshot/退出，`new-PM/integrated-key-tests.log` exit0；Worker五Controller包/Web及其他必要定向证明按上节原件复用。旧Agent三生产matrix缺指定XRAY/Controller/evidence环境的整包失败单列，原3006期望漂移与本题2015分开。PM run01仅本地缺tsc在业务前失败，按原lock安装后run02成功；normal binary副本首次probe无exec bit在创建前失败，核正常build hash后仅修本地模式、新root成功。所有失败和DB/key原件保留。

PM fresh读VM已无本题存活Agent/Core及临时unit/wrapper/inbox/runtime，五保全文件hash相等；`new-PM/pm-vm-after-own-run.json`、run02真实SIGTERM观察/stop0及Controller请求退出原件保留。没有覆写旧库或凭据入Git/GitHub。能力级checkpoint1410已沿直属Supervisor报告；同PR2049的产品/current/API/catalog、唯一Worker1408验收/精确归档及clean树/remote head结果由原Issue/消息箱留实际执行回执，PM assigned保持clean待Supervisor收口。完整calendar daily/weekly/monthly、Client B自动周期及其他领域目标仍后继。
