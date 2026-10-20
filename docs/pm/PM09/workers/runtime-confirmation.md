# 本次 Push 丢回执后的有限运行确认 — #1823

## 当前任务、角色与版本

合同 v1，2026-10-03；唯一能力 [#1823](https://github.com/wcyws/xui/issues/1823)，领域 tracking [#805](https://github.com/wcyws/xui/issues/805)，监督 [#1403](https://github.com/wcyws/xui/issues/1403)。Integrating PM `PM09-1823`，直属 `SUPERVISOR` / thread `01a10222-9de2-7ef3-b75a-c04199a769cc`；永久领域 owner 不变。

唯一产品分支 `codex/pm09-runtime-confirmation-1823`，base `d8a8c93c795bd18d8631279094f10b239f6e26ea`；PM assigned `/work/xui/.worktrees/pm09-runtime-confirmation-1823`，thread `01a1023f-810a-72d1-ac6f-43d78c82c02d`。首次 actual turn `01a1023f-8201-7181-917b-7e2782467142`，Astra/medium、never/danger-full-access，root自有环境和认证、clean分支/HEAD/fresh origin/main相同均已核。规则版本为本base内的README/USER_REQUIREMENTS/DELIVERY及动作canonical；精确自身运行证据在assigned `.local/runtime-confirmation-1823/self-context.json`。

唯一正式 Worker `WORKER-PM09-1823` 直属本PM，由PM独占控制/验收/合并/归档；assigned `/work/xui/.worktrees/worker-pm09-runtime-confirmation-1823`，detached于含本合同的冻结提交，返回小步commit，不另建分支或PR。初始 `gpt-6-astra/medium`：连续成功来源、当前限制与实际Core、Task终态跨域一致性风险较高，使用DELIVERY获准上限；never/full。不创建辅助agent，不恢复accepted角色。正式materialization的thread/turn/config/列表回执随后落tracking，不能将计划当Active。

统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一DB `/work/xui/.local/role-mailbox/state.sqlite3`；本人/上级分别 `WORKER-PM09-1823` / `PM09-1823`。首次核验后status；首次真实集成后checkpoint；错误前提/跨界给PM精确反证。读 [CODEX_ROLE_WORKFLOW通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)，只等下级时按DELIVERY自然结束turn，不能挂wait/反复查询。

范围已由Issue1823正式批准[Reviewer完整判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5970233243)。其recommendation_only仅指当时Reviewer权限，不取消本授权。一个产品PR完整闭合Node provider→原snapshot/CLI/SSH/parser→PM07 consumer，不先交getter/DTO前提PR；没有预先获准实施欠债。当前无PM09 PLAN文件，本任务顺序与README当前任务承担本次计划，不另建重复索引。

## 必读适用合同与执行顺序

从 [docs/README](../../../README.md) 完整USER_REQUIREMENTS/DELIVERY进入本任务；按动作读GITHUB/CODEX_ROLE_WORKFLOW。PRODUCT完整读中心保存与节点应用、两层流量与限制、清零语义、高级配置与用户身份、Core扩展与Agent配置；ARCHITECTURE总体框架、Node领域组织、单一配置路径、注册/owner链与依赖方向。

相关current：PM01 README当前领域合同/状态（生命周期、CLI关联与注册）；PM08 README完整当前领域合同（source、绑定/boot/用户、Apply成功/失败/恢复/Previous）；PM07 README当前领域合同及 `workers/center-push-1789.md` 完整适用行为/输入输出/反证；PM09 README原五段/F06/F07/F08/C22-F03与CLI运输；PM10 README当前领域合同和F01/F02/F03/F04/F05，`workers/node-traffic-autonomy.md`完整输入输出/连续生命周期、`client-eligibility-sync.md`第3–5节、`explicit-policy-entry.md`第2–4节。旧任务中的历史阶段/范围不能覆盖本合同。

catalog按导航实读CSV/MD同文及差异、直接边和API：C01-F26、C19-F03/F04/F06、C22-F03、N01-F01/F03、N02-F08/F10、N03-F07/F24、N04-F05/F10、N06-F01/F02/F03/F04/F05、N07-F01/F04、N08-F04/F06、N10-F03/F06/F07、C05-F04、C06-F03。不是全catalog审核。PM已对27行及MD适用字段和直接边核对；8处持久事实表述按授权统一，10处等价表述不扩改。

先验证最不确定的owner只读观察→真实官方Core tag/用户→snapshot parser→PM07确认与nil成功返回，再闭合production HTTP/Task/SSH/SFTP/CLI/UDS场景。独立实现方法与普通Go组织交Worker；不能越出逐文件清单。PM负责current/catalog，Worker负责代码与本任务执行证据，不同时改同一文件。

## 最短生产链与冻结行为

```text
原 HTTP Push → frozen revision/Bundle → 原 Task/Dispatcher → 一次上传/Apply
  ├─ 完整真实成功回包：原成功门槛 → Finalize → SetAppliedRevision
  ├─ 完整真实失败/partial：原失败结果，不改 applied
  └─ 回执未知：一次原 SSH xnode snapshot --json
       → 原 CLI/request_id/UDS/snapshot service
       → 新 runtime_confirmation collector 将只读请求交原 owner
          → 本人亲历成功 Apply 的有效连续窗口
          → 当前同源 effective A/B + 准确已提交 CycleUsage + now
          → 纯 F01 与窗口已完成 plan 配对
          → 实际 binding/boot/file/API、用户及 handler 观察
       → snapshot 新独立段 → PM09 parser
       → PM07 配对本 Task 的 Node/revision/Core → 原 applied repository
       → 同一 Task 真实 succeeded/applied 或 failed/unknown
```

1. **只读进入同一个 owner。** snapshot 保留原无业务参数 `{}`，不另加命令、HTTP endpoint、后台 reconciler 或控制面。owner 新增观察请求，与 Apply/tick/A/B 串行；观察执行期间所有现生产 mutation 不穿插。收到请求后即时观察，不等下个 tick 变成功；取消/停止按原生命周期排空，不能以重放补答。请求只读 Core/DB/文件，不执行 CollectTrafficOnce（会写 counter）、F05、Apply、Restore、reconcile、策略保存或 running/report 写入，不修改 blocked/window 来间接安排恢复。
2. **正面来源只来自原连续窗口。** 本窗口必须源自 owner 实际收到 `Apply` 整体 err=nil 的原成功链，并仍有 matching Complete receipt。允许给既有窗口附最小“完整 Apply 来源仍可用于本题确认”的来源/失效标记；这不是另存一套结果缓存，不对外暴露 setter，不持久化、不由行或 hash重建。独立 Apply 起始原本就结束窗口；Agent 重启/配对失效/partial 后的 recoveryWindow 不取得该资格。A/B 或周期出现执行错误/partial 时撤销本题确认资格，不能因随后恢复成功将原失败涂成成功；保存失败无 runtime mutation 可以保持此前运行事实，但本次读仍必须读到真实当前值。正常同源、无错误的周期/A/B 执行可更新原窗口 receipt/plan 并保持来源。读到失配直接 unknown，不由读取重建资格。
3. **当前限制现场判定。** 在窗口内调用现 `pairedSource` 得到 actual loaded Core、当前 effective full policy、immutable 完整源；核权威 NodeID、revision/Core type/version、API、maps/成员和原 source。本次只读准确 node scope 的已持久 CycleUsage，显式 now 调纯 F01；其 Node、入站、成员身份/顺序/协议/tag/统计身份及 allowed/reason 必须与窗口最后成功执行 plan 相符。不只比较数量、allowed 数量或 contentID。策略字节/额度/到期变了但实际决定完全相同，不需补 F05；返回的是当前值及仍成立的执行决定，不能称其执行过原 raw Bundle 的旧策略。
4. **现场一致性门槛。** 沿 `checkWindow` 的 source/实际 binding（含已存在的 /proc executable/argv/confdir核验）、实际 boot、唯一有效文件与用户集合配对；观察结束再次核同一 boot，避免 boot只在读取前检查。Node A 允许时，实际业务 handler 集合及逐入站允许用户必须与原来源/当前plan一致，合法空用户与读取错误区别保留；no_members 不表示删除 handler。Node A 拒绝时，必须只读确认这些业务 handler 已全部移除，管理 handler保留；不能把 `GetInboundUsers` 失败当“已移除”。使用 pinned Xray `ListInbounds(isOnlyTags=true)` 的现成只读 RPC，最小扩展当前 slim adapter；不拉取 receiver/proxy设置或认证。它仍只是连续来源内的一致性检查，不独立证明 revision。
5. **到期的观察时刻。** 以本次观察结束时的 Node now 为 `observed_at`，对同一已读 policy/counter 纯评估（必要时再评估一次）仍须与已执行plan相符；读取途中跨到期边界未执行则 unknown，不循环等待。只证明该时刻、该节点最近收到的限制，不承诺中心尚未到达的新B、不承诺未采集 raw 流量已入周期、不提供跨端 lease/永久有效性。
6. **中央消费独立证据类型。** 原成功 ApplyReceipt 与新的 CurrentRuntimeConfirmation 是两种证据；不手造六个历史阶段/ApplyReceipt、不将安全观察塞进 `successfulReceipt` 假装回执重获。Finalize 可在领域内部接受两种明确已校验来源，最终都调用原 C01-F26。观察必须来自本次 SSH→CLI关联的响应，段 error=nil、confirmed=true、node/revision/Core type/version 与本次 private plan一致、boot/observed_at/当前限制投影完整。原 running_config 是否等于本次ID本身不参与成功证明；别的旧段错误不否定独立可信的本段，也不影响既有traffic入账。
7. **终态与错误。** 确认成立且 SetAppliedRevision 成功，结果 outcome/phase=applied、Task最终succeeded；原 transport丢回执作为安全诊断保留，handler不能继续返回旧错误使 runner把它标failed。确认不成立/旧Node无段/段错/协议错/运输错/身份不符 → 原failed/unknown，不推进applied。已有真实失败回包仍走失败/partial，不用读确认覆盖失败。finalize DB失败沿真实 finalize_failed；已发生的Node事实保留，不重放。Task payload持久失败沿原cause，不宣称回滚已提交applied。SetAppliedRevision继续只改确认标识，保最新Draft Document/version/编辑时间与所有账本。
8. **本次范围是现有一次 observeUnknown 机会。** 不扫描/重派历史Tasks，不把普通30秒polling变成applied写入器，不消费旧持久confirmation。Controller中断遗留queued/running仍unknown。没有可信窗口的情况完全可以继续unknown；用户以后显式正常Push是新任务，不是本读取暗中恢复。

## 已冻结输入、输出与兼容

复用 `snapshot.xui/v1` 的向后兼容扩展，原五段及字段保持；新增独立 `runtime_confirmation` 段，仍为 `value/duration_ns/error`。新 parser 允许旧合法五段缺该扩展：它表示 unavailable，绝不默认confirmed；扩展存在却畸形时本确认不可消费，保原五段的独立业务。此为支持现存生产 wire 的必要兼容，不新建业务 fallback。旧 parser当前按已知字段解码、忽略额外顶层字段，可继续原五段。

新增值的精确字段如下（Go组织可调整，语义不变）：

- `node_id`、`revision_id`、`core_type`、`core_version`、`core_boot_id`、`observed_at`（UTC RFC3339Nano），`confirmed`（bool），`reason`（稳定安全原因，成功空），`limits`（unknown时null）。unknown 时未证明的 revision/Core/boot 字段为空，不从旧行补。
- `limits` 为本次**安全 effective 投影**：`node_usage_mode`、`node_quota_bytes`、`node_cycle_usage`；`client_eligibilities` 只含原 `client_id/eligible/reason/expires_at`（显式null或UTC时间）；`decisions` 只含 scope `{type,id}`、`allowed`、`reason`，按当前Plan投影Node/入站/Client决定。不原样编码内部Plan、maps/tag/email、API/binary/config路径、原Bundle/策略JSON或认证；不把旧 receipt.Recorded 当全量当前决定（后续F05可能没有新的Recorded）。
- 输入来源/完整Apply/窗口门槛不满足为正常观察 `confirmed=false`，reason限定 `no_live_window` / `window_invalid` / `limits_unconfirmed`；provider执行失败同时保 `error` 的安全 code/阶段，例如 `runtime_confirmation.source_failed`、`counter_failed`、`runtime_read_failed`、`owner_stopped`，内部 error 保cause，公共段不回显路径/配置或底层stderr。取消或协议失败同样不得确认。整体 snapshot `ok=true`仍不表示ready。
- PM07 原 `SnapshotObservation` 增该安全typed确认值/可用性，继续保存原RequestID、实际持久标识及分段观察；`PushResult`可以记录 `confirmation` 或在 observation 内保留这一字段，Task九字段不变。只有实际读取结果才能写本段，不生成“未执行”阶段或伪日志。原Apply失败data/recovery原样保留。

## 逐文件授权与单写者

下列41项为授权候选，existing/new按基线核实。新增候选只建必要集合；未列直接依赖先给PM精确路径/用途/影响，经Supervisor补授，不默认整目录。

### 已有文件

| 永久owner/类别 | 精确路径 | 本任务写者 |
|---|---|---|
| PM01 | `internal/node/agent/run.go` | Worker |
| PM01 | `internal/node/agent/traffic_runtime.go` | Worker |
| PM01 | `internal/node/agent/run_test.go` | Worker |
| PM01 | `internal/node/agent/traffic_runtime_integration_test.go` | Worker |
| PM08 | `internal/node/xray/get_inbound_user_emails.go` | Worker |
| PM08 | `internal/node/xray/handler/command/command.proto` | Worker |
| PM08 | `internal/node/xray/handler/command/command.pb.go` | Worker |
| PM08 | `internal/node/xray/handler/command/command_grpc.pb.go` | Worker |
| PM09 | `internal/node/metrics/node_snapshot.go` | Worker |
| PM09 | `internal/node/metrics/get_node_snapshot.go` | Worker |
| PM09 | `internal/node/metrics/node_snapshot_test.go` | Worker |
| PM09 | `internal/node/metrics/get_node_snapshot_test.go` | Worker |
| PM09 | `internal/node/ipc/telemetry/snapshot_handler.go` | Worker |
| PM09 | `internal/node/ipc/telemetry/snapshot_handler_test.go` | Worker |
| PM09 | `internal/controller/telemetry/parse_node_snapshot.go` | Worker |
| PM09 | `internal/controller/telemetry/parse_node_snapshot_test.go` | Worker |
| PM07 | `internal/controller/deployment/push.go` | Worker |
| PM07 | `internal/controller/deployment/result.go` | Worker |
| PM00 | `internal/controller/app/center_push_integration_test.go` | Worker |
| current_docs | `docs/core/STATUS.md` | PM |
| current_docs | `docs/core/ARCHITECTURE.md` | PM |
| current_docs | `docs/pm/PM01/README.md` | PM |
| current_docs | `docs/pm/PM07/README.md` | PM |
| current_docs | `docs/pm/PM08/README.md` | PM |
| current_docs | `docs/pm/PM09/README.md` | PM |
| current_docs | `docs/pm/PM10/README.md` | PM |
| current_docs | `docs/pm/PM07/workers/center-push-1789.md` | PM |
| catalog | `docs/catalog/active_function_ownership.csv` | PM |
| catalog | `docs/catalog/FUNCTION_CONTRACTS.md` | PM |
| catalog | `docs/catalog/active_call_edges.csv` | PM |
| catalog | `docs/catalog/API_COMMANDS.md` | PM |

### 新增候选

| 永久owner/类别 | 精确路径 | 本任务写者 |
|---|---|---|
| PM01 | `internal/node/agent/runtime_confirmation.go` | Worker |
| PM01 | `internal/node/agent/runtime_confirmation_integration_test.go` | Worker |
| PM08 | `internal/node/xray/list_inbound_tags.go` | Worker |
| PM08 | `internal/node/xray/list_inbound_tags_test.go` | Worker |
| PM08 | `internal/node/xray/handler/core/config.proto` | Worker |
| PM08 | `internal/node/xray/handler/core/config.pb.go` | Worker |
| PM09 | `internal/node/metrics/runtime_confirmation.go` | Worker |
| PM09 | `internal/node/metrics/runtime_confirmation_test.go` | Worker |
| PM07 | `internal/controller/deployment/runtime_confirmation_test.go` | Worker |
| current_docs | `docs/pm/PM09/workers/runtime-confirmation.md` | PM冻结；Worker仅追加执行证据 |

STATUS仅本能力/unknown债，ARCHITECTURE仅本链事实；#1821框架/mailbox段不覆盖。PM07旧task只加新合同路由，首轮反证与历史实证保持。PRODUCT、Task九字段、UI/polling、schema/migration、go.mod、原Apply/Restore/F01/F05算法与旧compat业务均只读；不改mailbox。不得删除业务/fallback，必要删除说明作用/原因/影响经PM→Supervisor→用户确认。

冲突键：agent-owner-window-and-drain、snapshot-wire-parser、xray-handler-slim-proto、push-task-finalize-order、current-docs-catalog-single-writer。不动其他Role树、保全stack/VM/密钥/DB。

## Catalog精确字段（PM单写）

源 `docs/catalog/active_function_ownership.csv` 与镜像 `FUNCTION_CONTRACTS.md` 同PR；仅以下15行指定字段，不改ID/owner/points/module map。

| ID | 允许字段 |
|---|---|
| N01-F01 | input, output, responsibility, state_contract, debug_event, test, active_worker_task |
| N01-F03 | input, output, called_by_or_actor, responsibility, state_contract, debug_event, test, active_worker_task |
| N10-F03 | input, output, calls, responsibility, state_contract, test, paths, active_worker_task |
| N10-F06 | input, output, responsibility, state_contract, test |
| N10-F07 | input, output, state_contract, test |
| N02-F08 | output, state_contract, debug_event, test |
| C22-F03 | output, state_contract, debug_event, test |
| C19-F04 | output, state_contract, debug_event, test, responsibility |
| C19-F06 | input, state_contract, responsibility, test |
| C01-F26 | input, state_contract |
| N07-F04 | input, output, state_contract, test, paths |
| N02-F10 | output, state_contract |
| N03-F07 | output |
| N04-F05 | debug_event |
| N07-F01 | output, state_contract |

字段实施含义按上面完整行为与Issue正式授权的catalog-delta.json，完整冻结副本在PM assigned `.local/runtime-confirmation-1823/catalog-delta.json`。只增 `N10-F03→N01-F03` owner只读确认边，原持久collector的N07-F01边及原调用链保留。API只改C02-F22 Push未知确认、中心applied读取、Node commands/snapshot、公共snapshot.xui/v1和deploy.apply后继债路由。不会把规划的C22-F04→C19-F06当作polling已写applied。

## Reference：固定源码实读

1. **XTLS/Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`**：`app/proxyman/command/command.go:103–146`、`command.proto:40–99`、`app/proxyman/inbound/inbound.go:92–104`、`core/config.proto:35–43`。ListInbounds的isOnlyTags=true只返回tag，manager持RLock读取当前handler；GetInboundUsers读取当前UserManager，查无handler返回error而非可信空集。采用这些只读一致性检查与明确空/错区别。拒绝把用户集合、handler列表或PID当完整JSON/revision证明；不复制上游完整Core模型、不采用mutation RPC验证。当前XUI slim proto仅含AlterInbound/RemoveInbound/GetInboundUsers，ListInbounds尚未接，是本结果所需小适配，不能谎称已有。
2. **remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada`**：`src/queue/_nodes/processors/node-health-check.processor.ts` 的 process/handleConnectedNode。采用“真实Node返回与中心状态分开”的事实边界；拒绝两次自动重试、Redis缓存、恢复连接后自动startNode，isConnected/uptime也不等于XUI revision/当前限制。本题不引入其HTTP/queue拓扑。

已经足够，不继续泛化研究。以上为本机固定源码实读；未声称在线最新上游或真实Core实测。

PM已实读上述固定源码并核commit；Xray `/work/xui/reference_projects/Xray-core`，remnawave `/work/xui/reference_projects/remnawave__backend`，不修改缓存。官方binary仅只读复用 `/work/xui/.local/pm08-n04-f07-1524/xray`，实核26.7.28/5ca6f4b；Worker使用前自主核版本。

## 最小真实验收与完成边界

PM/Worker实现时先验证最不确定的 owner只读观察→实际Core→parser→PM07终态。一个隔离真实场景顺序覆盖即可，不重跑1805/1813/1817全生命周期或建新平台：

1. 使用现公开初始化与显式A/B/身份/Draft入口，生产Controller/SQLite→原HTTP Push/Task→真实SSH/SFTP/CLI/UDS/RunAgent/官方pinned Xray。实际成功执行后丢掉Apply channel回包；一次snapshot取得同owner确认，原Task变succeeded/applied，GET Draft标识正确，后来编辑与counter/raw不变；Apply/上传次数不增加。证明读取前后Core boot/配置、资格/A、运行记录/执行报告/计数均无由本次读取造成的mutation。
2. 同场景在丢回执与观察间插入原生产A/B更新，证明返回Node当前effective而非Bundle旧种子；至少包含用户被限制以及A耗尽移除handler的观察。只读ListInbounds真实RPC；错误不是空列表，空成员仍保handler。计数、到期语义沿原F01，不重算B。正常既有周期可以执行，但证据需分清其动作与读请求。
3. 一项真实到期已跨过、旧窗口仍允许且尚未执行的观察，返回unknown，读不替它执行；以及Agent重启/窗口失效后的读仍unknown，即使旧DB行等于本次revision。保留原真实候选partial失败用例，证明不会走现场确认改写成成功。选一项现场失配或实际provider错即可，不做错误穷举。

同一生产场景验证新段对CLI request_id/原五段/旧缺段parser兼容、Task九字段及opaque payload、原正常回包成功和真实partial语义。必要局部测试只覆盖本题状态转换；PM亲验关键生产链，不以getter/mock通过冒称交付。可沿现真实Core+隔离system-manager场景复用基础，但必须披露systemd边界；不要为了本读能力重新发行/安装全套或启动历史保全VM。

到唯一产品PR合并、必要current/catalog同PR、Worker与PM正常生命周期收口，才由Supervisor宣布这一**有限unknown确认能力**交付。PM必须独立读fixed-head完整diff与实际调用/数据流并亲跑关键链；Worker PASS文字不代替验收。

## 文档、证据与收口

Worker每个完整行为验证后小步提交，任务只追加实际命令/结果/边界及证据路径。自身cache、隔离fixture与日志放assigned `.local`，不得输出key/DB/完整配置/策略；交付给PM可保全的安全证据包。可复用现隔离system-manager但披露不证明宿主systemd/Bootstrap，不启动旧保全fixture/VM或重建发行平台。

PM在同一产品PR同步PM01/07/08/09/10 current及获准全局事实/catalog；普通下游通知按GITHUB，不唤醒accepted角色。满足最小证据后完成产品PR、Issue、Worker验收/自然终态/归档与干净树和分支回收；PM证据先交Supervisor保全，再由直属链回收PM树。整个能力和生命周期完成才delivered，不把scope-frozen/PR Ready当完成。

Zcode：复用本轮八公开队列为空的fresh事实；连续owner/限制/共享契约/Task终态属于高状态风险主线，不拆必需provider或旁路填队列。Worker不读/管理/等待Zcode。

## 执行与交付证据

以下保留逐阶段真实证据；当前实现及 PM 独立验收已完成，精确生命周期流水落 Issue/tracking 与消息箱。

### Worker 首个真实集成检查点（2026-10-03）

- assigned detached 基线 `e3d0c6b`；本人实际 thread `01a10247-bdbb-71d3-aeae-380be7a932f5` / turn `01a10247-bed9-7170-98a8-26583c2c2dbe`，Astra/medium、never/full。自有环境与规则核验在 `.local/runtime-confirmation-1823/self-context.json`。
- 实读固定 Xray `5ca6f4b7` 的 ListInbounds/GetInboundUsers/manager/core tag wire 与 remnawave `b22970cc` health processor。只采用只读 tag/users 与中心/Node事实分离；不采用缓存、自动start/retry。实际官方binary为26.7.28/5ca6f4b。
- 已接唯一owner观察请求、完整Apply来源资格、当前effective/F01/准确counter/实际handler+users/前后boot、安全独立snapshot段及parser、PM07独立确认与nil成功返回。未改Apply/恢复/F01/F05算法或Previous合同。
- `XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray TMPDIR=$PWD/.local go test ./internal/controller/app -run '^TestCenterPushProductionChain$' -count=1 -timeout=120s -v`：1 PASS，4.064s。日志 `.local/runtime-confirmation-1823/first-production.log`。实际Controller/SQLite/HTTP Task→SSH/SFTP→CLI/UDS/RunAgent→官方Core，成功Apply后丢channel→一次snapshot→Task succeeded/applied；总3上传/3Apply/1snapshot。原正常回包、真实partial/独立恢复、中心后续编辑与计数、Controller重启不重放同场景通过。
- 测试设施仅隔离systemctl/busctl；不证明宿主systemd/Bootstrap发行。首次发现长socket路径及旧HostKeyRecord缺Endpoint导致设施失败，已在获准测试文件内改短路径/补真实endpoint并用公开InitNode建立初始身份/零counter。未启动历史fixture或修改其他Role树。
- 这只是首个集成检查点，尚待当前独立A/B、到期未执行/Agent重启/现场失配、读不mutation及扩展兼容/失败cause验证；尚未完整交付。

### Worker 完整行为验证（2026-10-03，待 PM 独立验收）

- PM 精确授权的纯12文档提交 `28274b3a49fa450769b68f9ea98e4fc9138c863b` 已完整读取并 cherry-pick 为 `305f1cce`；534 catalog 行中仅15授权行变化、MD字段同值与一条新边已核。不改本任务合同及 PM 文档决定。
- 最终生产命令（assigned cwd）：`TMPDIR=$PWD/.local XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/controller/app -run '^TestCenterPushProductionChain$' -count=1 -v -timeout=120s`，1 PASS / 0 FAIL / 0 SKIP，21.316s；完整日志 `.local/runtime-confirmation-1823/production-final.log`。
- 同一真实场景保原正常回包、候选 partial/独立恢复与后来 Draft；成功 Apply 丢channel仅一次snapshot，Task succeeded/applied与中心标识一致、receipt仍空且保丢回执诊断。每个丢回执场景核上传=Apply、snapshot=Apply减去前两次正常/partial，无额外Apply或上传。
- 观察前独立B禁用真实用户、独立A改mode/耗尽移除业务handler（tag-only实RPC只见管理handler，缺handler的users RPC确实报错），成功A恢复可续原完整Apply来源；no_members保handler/空用户。当前limits非原Bundle种子，到期投影为UTC。真实周期采集/F05成功可延续；新Agent恢复周期不能获得原Apply确认，fresh独立Apply才重新建立资格。
- 到期已跨过但尚未执行返回limits_unconfirmed；实际active文件失配及Agent重启（持久revision仍匹配）保持unknown，中心applied不推进。每次只读机会前后对meta/当前policy/running/enforcement/counter与raw、active文件、loaded binding、服务mutation日志、PID/boot计算SHA256比较，仅比指纹不输出原内容；读不补执行。恢复测试自有匹配文件后仍可确认，证明此前读没有更改window；原Controller重启分类且无重放保持。
- 定向命令：`TMPDIR=$PWD/.local go test ./internal/node/metrics ./internal/node/ipc/telemetry ./internal/controller/telemetry ./internal/controller/deployment ./internal/node/agent ./internal/node/xray -run 'Test(BuildNodeSnapshot|GetNodeSnapshot|SnapshotHandler|ParseNodeSnapshot|RuntimeConfirmation|RunAgent|GetInboundUser)' -count=1 -timeout=90s`，六package PASS，日志 `.local/runtime-confirmation-1823/focused-final.log`。覆盖旧缺段、新坏段不污染五段、provider安全错误不泄露cause、持久旧行不能确认、finalize/payload失败保原丢回执和数据库cause；payload失败不伪称回滚已提交applied。局部替身只用于cause/返回值验证，不代替真实链。
- 测试边界：公开InitNode先建立身份/零counter，随后明确置入历史counter/raw基线以核保留；对应inbound/outbound历史基线与node聚合一致，非声称真实采集的历史流量。当前周期是官方Core真实Stats。隔离system-manager增加本场景需要的restart支持，仅控制测试自己的Core；不证明宿主systemd或Bootstrap。全程未启动旧保全VM/fixture，无业务/fallback删除。
- slim proto来自固定官方tag-only wire；本地生成器为 protoc31.1（grpcio-tools1.78.0）、protoc-gen-go1.36.11、protoc-gen-go-grpc1.6.0；工具仅在assigned `.local/runtime-confirmation-1823`，无依赖升级或工具部署修改。
- 全diff/授权路径/调用与数据流自查及 `git diff --check` 通过。最小安全证据包放 `.local/runtime-confirmation-1823/delivery/`，仅命令、版本、结果日志与hash/差异清单，不含key/DB/完整配置或策略。产品合并、PM亲跑验收及生命周期收口由直属PM完成，此处不声明最终产品交付。

### PM 独立固定 head 验收（2026-10-03）

PM 将 Worker `add1481a`/`f027f019` 集成为 `4574bd2a`/`b83c775a`，文档同步 `28274b3a` 已由 Worker 取为 `305f1cce`。在本 assigned 树固定 `b83c775a` 全 diff/调用与数据流审阅后，亲跑：

```sh
TMPDIR=$PWD/.local XRAY_BINARY=/work/xui/.local/pm08-n04-f07-1524/xray go test ./internal/controller/app -run '^TestCenterPushProductionChain$' -count=1 -v -timeout=120s
TMPDIR=$PWD/.local go test ./internal/node/metrics ./internal/node/ipc/telemetry ./internal/controller/telemetry ./internal/controller/deployment ./internal/node/agent ./internal/node/xray -run 'Test(BuildNodeSnapshot|GetNodeSnapshot|SnapshotHandler|ParseNodeSnapshot|RuntimeConfirmation|RunAgent|GetInboundUser)' -count=1 -timeout=90s
```

生产链 PASS 22.370s、零 SKIP；六包全部 PASS。真实 HTTP/Task/SQLite→SSH/SFTP→CLI/UDS→连续 owner→固定官方 Xray 26.7.28/5ca6f4b，Apply 后丢 channel、原一次 snapshot→独立确认→原 applied writer→nil→Task succeeded/applied；前三次仅 3 上传/3 Apply/1 snapshot。之后独立 B 拒绝、A/mode 更新且 A 耗尽只余管理 handler、A 恢复、no_members 保留 handler、真实周期延续均通过。到期未执行、文件失配、重启与仅恢复窗口保持 unknown，观察前后同库 policy/running/report/counter/raw、文件/服务动作及 boot 指纹不变。正常回包和真实 report-write partial/恢复保持，后续 Draft 保存不被覆盖；旧缺段/坏扩展隔离与 DB/payload 原 cause 定向通过。

审阅确认读取只调用 source/actual binding、纯 F01 和真实只读 tag/users/boot；无 reconcile/F05/Apply/Restore/CollectTrafficOnce 或 window/blocked 写入。完整成功 Apply 来源资格不跨独立请求或重启；恢复不补原 Push。generated tag-only proto 与固定官方 wire 配对；32 变更路径在授权内，534 catalog 行仅获准 15 行字段及同值 MD、1 新边，永久 owner/Function ID/points 不变，diff check 通过。

真实 Core、SSH 与生产实现实跑；仅 systemctl/busctl 使用隔离 manager，不证明宿主 systemd/Bootstrap。公开 InitNode 建立新 counter，测试随后显式预备历史 counter/raw 并补齐映射聚合；这些不是历史真实流量采样。PM 原日志及安全摘要在 assigned `.local/runtime-confirmation-1823/pm-acceptance/`，Worker 安全交付包由 PM 保全；不导出 key/DB/config。产品合并、Worker accept/自然终态/归档及树回收只取 #1823/#805 终包，不预写未来状态。

## #2143 Relay 直接兼容

原有限确认的 limits 决定新增 scope.type=service，ID 为可信内部 service ID；普通 Client/B 资格不混入。仍须本 owner 亲历原 F05/同代窗口，重启不继承收据，window_invalid 不伪造 Apply 变绿；HTTP/command 外封套及其它字段保持。 该直接接缝的实现及验收状态只取 [唯一 Relay 任务](../../PM11/workers/normal-reality-relay.md)；本次同步不改旧验收证据或扩大旧证明边界。
