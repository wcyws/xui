# 生产跨节点用户资格同步

合同 v1 / 实现与独立验收记录 v2，2026-10-03。Issue [#1809](https://github.com/wcyws/xui/issues/1809)，tracking [#715](https://github.com/wcyws/xui/issues/715)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。本文件为唯一任务合同；Supervisor授权与Reviewer582已接受判断存于PM assigned `.local/intake-1809/`，报告第3–5节在下文完整采纳。

## 角色、版本与可验收结果

- integrating PM `PM10-1809`，父 `SUPERVISOR` thread `01a0ffb6-0dd3-72c3-936f-1acf6dec72c5`；PM thread `01a0ffe6-2e84-7702-849f-a3f82902da44`，初始 Astra/medium、never/full。
- 唯一产品分支 `codex/pm10-client-eligibility-sync-1809`；PM assigned `/work/xui/.worktrees/pm10-client-eligibility-sync-1809`，基线 `d165a104155b4ef4357d0a68ddf752161b5d517b`。产品PR由PM创建、集成、独立终验和合并。
- 唯一正式 Worker `WORKER-PM10-1809`，直接上级 `PM10-1809`；分配 `/work/xui/.worktrees/worker-pm10-client-eligibility-sync-1809`，从本合同提交干净detached创建，不另建产品分支/PR。Worker初始选 `gpt-6-astra/medium`：跨生产owner/Push来源顺序/真实双Node与partial生命周期实现复杂，符合DELIVERY Worker上限；不扩大范围或验证。
- 通信唯一 `/work/xui/tools/role-mailbox/role-mailbox`，共享箱 `/work/xui/.local/role-mailbox/state.sqlite3`；操作见 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次核验后report status；阶段改变/阻塞/裁决/交付沿原链，不直接联系Supervisor。
- 结果是production polling成功入账后自动同步当前B到全部当前Binding候选，同owner保存与执行、返回逐Node事实。#1805已交能力不重做；PM整个目标和产品/Worker/干净资源收口后才delivered。Worker完成全部授权实现及最小证明后提交证据、自然final。

## 阅读与内部单写者

启动按 [docs/README](../../../README.md) 唯一链，完整USER_REQUIREMENTS/DELIVERY、本合同、PM10当前领域合同；PRODUCT中心保存与节点应用/两层流量/清零/Agent，ARCHITECTURE总体/依赖方向及资格链；相关完整Function CSV/MD/edge/API、PM00生产polling、PM01连续owner/CLI、PM03 Run、PM04完整Binding、PM08安装/恢复、PM09成功traffic Store。禁止读取其他Role未提交diff。

Worker独占下表全部Go代码/测试路径，PM独占全部docs路径（包括本task）。Worker将实现证据、反证及文档建议存自身assigned `.local/1809/`，PM写入唯一task/current。临时脚本/cache/日志仅在本人assigned `.local/`；不修改保全资源，不新增辅助agent或Zcode任务。

先证两个用户已确认公共接缝：真实RunAgent/CLI/UDS资格请求保存后F05执行；真实Bundle安装/策略提交在运行替换前覆盖已收deny。按tdd逐接缝RED→GREEN后接完整生产polling，小步验证并提交，不另请求接缝确认。普通实现自主，反证触及授权边界先报PM。

## 3. 冻结完整生产链与中心事实

```text
生产 scheduler → SSH snapshot → Parse/目标匹配/成功 traffic
 → F11 coordinator → 原 repository 事务入账完成
 → 对该成功 snapshot.Clients 的 distinct ClientID（含零新增/迟报）
 → F12 现有 B getter(policy → 全局 cycle ledger，当前 now)
 → C09-F07 当前 Binding 候选 → 同一 SSH manager 的 Run(JSON stdin)
 → xnode traffic eligibility apply --json → UDS traffic.eligibility.apply
 → 同一 trafficRuntime owner → 持久保存独立资格
 → 当前 source/实际 binding/成员配对 → effective policy → F01/F05或既有受控重建
 → 每 Node 保存/适用/执行/失败事实 → GlobalUsageUpdate → production Store 消费并记录
```

F11 新 coordinator 的 `IngestClientContributions` 返回 `GlobalUsageUpdate{Ingested, Contribution, ClientResults}`；原 repository 方法、transaction、水位/schema 和 `ContributionIngestResult` 不变。`Ingested=true` 表示入账调用成功（允许零新增），不表示同步成功。入账 error 仍零结果、无 F12；提交后同步失败保留 Contribution 和逐节点结果，error 保 cause，不把已入账改报未入账。

生产 Store 改为消费 coordinator 完整结果，保留其公开 `StoreNodeSnapshot(...) error` 和 PollNode 原 observation 输出；在同步失败时记录 `ingested=true`、原入账结果、各 Node typed safe result，再返回带同步阶段的 cause。成功也记录同样事实。现有 scheduler 继续其他 Node；不是仅在失败时才有同步信息。不新增 HTTP/UI、Task logs/phases 或同步状态表。

每次成功贡献用 **snapshot 中的 ClientID** 重算当前资格，不能只遍历正新增 `Updates`；如此第一次 SSH/执行失败后，下一轮 duplicate/较旧 snapshot 仍能补同步。不保存 pending/outbox/成功 cache，不回滚/重记 bytes，不在账本事务里 SSH。F12 内按现 C09-F07 顺序逐 Node 调用，某 Node 失败继续其他目标；沿现单一串行生产 polling，不另建队列、ticker、跨节点原子事务或全局序号。B 的 policy/ledger 各自读取保留当前非原子合同，不假装强一致。

候选是 **全部当前 Binding 行** 的 distinct NodeID：不按 Enabled、InboundIDs、BookedLifetime、readiness 过滤。Disabled/空关联但尚未 Push 的旧 Core 仍可能有用户。历史水位独有 Node 不当当前候选；中心没有对应当前行时，返回真实空候选，不能宣称所有历史节点已限制。实际成员由接收 Node 决定，中心 Binding 不证明远端运行配置。未来删除 Binding 的生产入口不在本题，不能借此发明历史节点扫荡。

## 4. 精确 wire、安全返回和最小 carrier

使用现 **C05-F04 Run(ctx,nodeID,固定命令,stdin)**，命令固定为 `xnode traffic eligibility apply --json`，一个 JSON 对象走 stdin；CLI 沿 canonical AgentConfig 只取 socket，复用现 `forwardCommand` 的 NDJSON/version/request_id 关联。F12 是 unary 命令，不需要流式日志；C05-F05 没有 stdin，故替换其仅规划的 F12 transport edge，不改 SSH transport 实现。

`traffic.eligibility.apply` payload 精确六字段，全部必须出现；无别名、尾随 JSON 或未知字段；`expires_at` 显式 null 或 UTC RFC3339Nano。沿已有资格原因语义：eligible=true 的 reason=""；false 为 disabled/expired/quota_exhausted。

```json
{"node_id":"node-1","client_id":"client-1","policy_id":"<sha256>","eligible":false,"reason":"quota_exhausted","expires_at":null}
```

`policy_id` 是资格内容标识：对 UTF-8 JSON 数组 `[client_id,eligible,reason,expires_at]` 的 SHA256，小写 64 hex；数组编码明确使用共享 Go `encoding/json.Marshal` 的紧凑输出及默认字符串转义，时间统一 UTC RFC3339Nano，null 保持 null。它关联本次资格与回包/持久值，**不排序、不表示版本、时间或中心最新性**。相同内容同 ID，仍执行当前 reconciliation，不凭 ID 跳过。Node 校验内容 ID 和权威 Meta node.id，目标不符或非法输入在写入前失败。请求不带 B quota/usage、Binding/maps、Draft/revision、Core/API/boot、认证或命令模板。

新增最小 carrier 是同一 Node DB 现 `node_meta` 下每 Client 一个精确 key：`traffic.eligibility.<hex(UTF-8 client_id)>`，value 为 `client_id/policy_id/eligible/reason/expires_at` 五字段 JSON。PM10 领域 adapter 使用 PM01 原 GetMeta/SetMeta，不新增 schema/migration/table/账本；值是已收资格，不是执行成功缓存。依 Meta node.id 绑定本 DB，不以时间/hash比较新旧。单条 UPSERT 成功是本次已收资格的持久化边界；破损值/读取错误保因失败，不能降回允许种子。

必要性：singleton 是完整当前成员投影，Push full replace 会覆盖资格；成员暂时退出又回来也会丢资格，旧 Bundle 会重新放行。独立保存避免资格跟随配置成员生命周期消失。真实消费者只有本题接收 owner、生产 effective full reader、匹配 Push 安装前投影/同策略恢复；没有单独做 carrier getter/setter 交付。新 key 的业务词汇/实现归 PM10，PM01 generic metadata owner 不变。

原四/七字段 wire、原 singleton primitive、collection reader 和 raw Bundle 完全保留。新增 effective reader 从当前完整七字段读取结构/maps/A，对其中每个 Client 覆盖其已收 F12 五字段资格；真正未收到过 F12 的 Client 保留匹配 Bundle 的资格种子。无资格 key 的 NotFound 仅表示尚无独立资格，不能被用作缺完整策略/破损载荷的默认。有效读侧不改 counters/raw/lifetime/cycle/Draft/来源。

共享 `internal/contracts/trafficpolicy/eligibility.go` 只放 wire DTO/必要 decode/内容 ID，不导入 Controller/Node。Node Go result 保原 F05/recovery 收据及 cause；handler 投影到安全 DTO，Controller/CLI 只读这个契约。完整 config、认证、Plan、raw policy、二进制/文件路径和原始 stderr/cause 不进入公共回包。

响应 data 精确字段：`node_id/client_id/policy_id/saved/applicability/execution/enforcement/recovery/failure_phase`。`applicability=applicable|not_applicable|unknown`；`execution=complete|not_applicable|unavailable|partial|error`；enforcement/recovery 是显式 null 或实际安全报告。沿现 CommandResponse：有效失败 data 与安全 error 一起保留，`ok=false`；CLI 原样 stdout 再非零退出。

`enforcement` 只投影原 ApplyReport 的 `node_id/revision_id/core_type/core_boot_id/complete/core_rebuilt/config_replaced/actions/recorded`；actions 仅 kind/inbound_id/client_id，recorded 仅 scope(type/id)/allowed/reason；CoreType 从同源结果取得，未取得不捏造。`recovery` 仅实际 restored、上述安全 enforcement、failure_phase；不把旧报告挪来当本次事实。API、binary/config binding 仍在 Node Go result/必要验收证据中真实配对，不靠中心传入或默认推断。

| 真实状态 | 返回及中心解释 |
|---|---|
| 当前运行 source 配对，确无该 Client | saved=true；not_applicable/not_applicable；本次 enforcement=null，ok=true。保存使今后旧 Push 添加该 Client 时仍受当前资格约束，不报“已限制” |
| 保存失败 | saved=false；execution=error，失败阶段 save；原资格仍保留，无 F05 |
| 保存成功但 source/完整策略/binding/API/有效窗口缺失或已 blocked | saved=true；applicability=unknown，execution=unavailable，ok=false；不冒报不适用或已执行 |
| 同源成员适用且本次 F05 无 error、Complete=true | saved=true、applicable/complete，真实 revision/Core/boot 收据，ok=true；允许 B 不代表本地 A/到期已放行 |
| F05 partial/error | saved=true；原实际收据+safe error，execution=partial（已部分执行）或error；有恢复才附 recovery；即使恢复成功也保原失败，不升级本次为 complete |
| SSH/协议/关联失败或回执丢失 | 中心 saved=unknown、execution=unavailable/error，不猜 Node 未保存；有效失败 stdout 必须先解析并保 data，不能因 Run 非零即丢部分事实 |

中心 PerNodeEnforcementResult 另含真实 target NodeID 和可空 received data/safe transport error；只在完整 envelope、目标/client/policy_id 关联及 Node 的 saved/适用/当前 Complete 同时成立时认可本目标完成。不打印 stdin/stdout原文或 secret。不以 exit0、发送、Applied=true、旧 enforcement row 作执行证据。空候选、未适用、保存成功/执行失败和未知均分别报告，暂不实现 UI。

## 5. 同 owner 顺序、Push 与恢复

以下是已冻结的来源规则，直接落实 PRODUCT:61/68/69 的“不绕过当前限制、最近收到”，不是新的 quota/启用/到期业务选择：**独立 F12 资格按 owner 实际完成持久保存的次序取最新；Bundle 资格是本次配置的匹配种子，不能替换这个已收独立资格。** 不把配置到达时间当重新收到其冻结资格的时间。

| 输入/先后 | 本次有效资格及结果 |
|---|---|
| Client 没有独立 F12，收到正常新 Push | 检查通过后使用本 Bundle 匹配资格种子；原 leaf 保存/失败规则不提前改变 |
| 新 Push 中的资格与当前 F12 同 tuple | 新结构/maps/A用本 Bundle，B 用当前 F12，内容一致；实际 F05/保存有效策略，不伪造新资格版本 |
| F12 先收到 deny，后到较旧 Bundle 携 allow | raw Bundle 保留不改；安装前覆盖成当前 deny，完整候选从原认证+有效限制生成；不能短暂先启动被允许的旧用户再补限制 |
| 独立 F12 在 Push 后实际保存 | 对成功 Push 的当前 source 重新评估执行；handler 与周期都进同一个 owner，资格保存不会穿插在 Apply 中途 |
| 同 Node/Client 又收到不同 F12（包括允许） | 最后成功保存的是最近收到资格，原 cycle/A/本地到期仍先判断；不能按 deny 优先永久锁死，hash不排序 |
| 恢复/Agent重启/成员离开后再 Push 回来 | 读取同库 F12 + 当前完整策略，按原 confirmed source严格配对/受控建立窗口；旧 Bundle/旧成功不作为资格权威 |

Push 中不同于已收 F12 的 B 值不能被结果报告为实际应用；原安全 apply/enforcement 输出表示本次实际 revision 和 effective Plan 的执行事实，raw Bundle B 只能作为收到的输入证据。本题不增一个 Push 成功表，也不为来源说明增加 UI。F11 的同步/重试沿成功 polling 接通，不把“下次 poll”扩写成未来所有政策编辑/reset入口的唯一生效规则；这些入口正式接入时应调用同一 F12 语义，本轮未交。

实现只在现 trafficRuntime owner 增一类资格请求。目标校验→单条资格保存→本次 effective read/source及真实成员配对→F01/F05全过程串行；周期和 deploy.apply 不另起 mutation goroutine。已有有效窗口可继续消费 owner 局部原样成功收据，保存新资格不清窗口；其有效性仍逐次验证。无有效窗口只沿既有严格恢复建立；原始 source 缺失不猜认证。独立 Push 仍结束旧窗口、`Previous=nil`。

新 Push 的 Install 输入显式增加非 nil 独立资格 resolver。原 TrafficPolicyJSON/TrafficPolicy 继续表示 raw Bundle；新增 EffectivePolicyJSON/EffectivePolicy 表示本次实际评估限制。先校验 raw Bundle/目标/完整策略，再 resolve；读取失败在运行替换前终止。F01 和过滤候选都用 effective，policy-commit 在 Install/F05 成功后保存同一 effective；received wire/source retention 不改、不反建认证。原 singleton/store primitive 的接收合同不放宽。

qualification 保存成功而执行失败时不回滚限制。F05 partial/error 仍撤销窗口，严格配对下最多原受控恢复一次；失败则 blocked。重复 F12 可保存最新资格，但 **不解除 blocked、不再启动恢复尝试**；返回 saved/unavailable。在当前 owner 内，只有后续成功独立 Push 沿原合同重新建立窗口；其安装也必须消费最新 F12。Agent新生命周期仍按已交fresh窗口/严格来源规则处理，本题不加持久blocked标志。取消后不接新请求；已接受调用排空、owner停止后关同库 DB，沿现退出边界延伸这个新请求类型。


## 精确路径授权

Supervisor明确授权以下44路径；永久owner不变，超出路径须给精确反证/文件/作用/影响经Supervisor补授权后才改。无业务删除授权。

| 路径 | 永久owner | 单写者 |
|---|---|---|
| `cmd/xnode/traffic.go` | PM01 | WORKER-PM10-1809 |
| `cmd/xnode/traffic_integration_test.go` | PM01 | WORKER-PM10-1809 |
| `cmd/xnode/version.go` | PM01 | WORKER-PM10-1809 |
| `docs/catalog/API_COMMANDS.md` | authorized catalog integrator; semantic contract owned by each permanent Function PM | PM10-1809 |
| `docs/catalog/FUNCTION_CONTRACTS.md` | authorized catalog integrator; semantic contract owned by each permanent Function PM | PM10-1809 |
| `docs/catalog/active_call_edges.csv` | authorized catalog integrator; semantic contract owned by each permanent Function PM | PM10-1809 |
| `docs/catalog/active_function_ownership.csv` | authorized catalog integrator; semantic contract owned by each permanent Function PM | PM10-1809 |
| `docs/core/ARCHITECTURE.md` | SUPERVISOR (necessary facts delegated to integrating PM10) | PM10-1809 |
| `docs/core/STATUS.md` | SUPERVISOR (necessary facts delegated to integrating PM10) | PM10-1809 |
| `docs/pm/PM00/README.md` | PM00 | PM10-1809 |
| `docs/pm/PM01/README.md` | PM01 | PM10-1809 |
| `docs/pm/PM08/README.md` | PM08 | PM10-1809 |
| `docs/pm/PM09/README.md` | PM09 | PM10-1809 |
| `docs/pm/PM10/README.md` | PM10 | PM10-1809 |
| `docs/pm/PM10/workers/client-eligibility-sync.md` | PM10 | PM10-1809 |
| `internal/contracts/trafficpolicy/eligibility.go` | PM10 | WORKER-PM10-1809 |
| `internal/controller/app/production_polling.go` | PM00 | WORKER-PM10-1809 |
| `internal/controller/telemetry/poll_node_snapshot_integration_test.go` | PM09 | WORKER-PM10-1809 |
| `internal/controller/telemetry/poll_node_snapshot_test.go` | PM09 | WORKER-PM10-1809 |
| `internal/controller/telemetry/schedule_node_polling_integration_test.go` | PM09 | WORKER-PM10-1809 |
| `internal/controller/telemetry/store_node_snapshot.go` | PM09 | WORKER-PM10-1809 |
| `internal/controller/telemetry/store_node_snapshot_test.go` | PM09 | WORKER-PM10-1809 |
| `internal/controller/traffic/contributions.go` | PM10 | WORKER-PM10-1809 |
| `internal/controller/traffic/eligibility_sync_integration_test.go` | PM10 | WORKER-PM10-1809 |
| `internal/controller/traffic/ingest_and_sync.go` | PM10 | WORKER-PM10-1809 |
| `internal/controller/traffic/sync_client_eligibility.go` | PM10 | WORKER-PM10-1809 |
| `internal/node/agent/eligibility_sync_integration_test.go` | PM01 | WORKER-PM10-1809 |
| `internal/node/agent/run.go` | PM01 | WORKER-PM10-1809 |
| `internal/node/agent/traffic_runtime.go` | PM01 | WORKER-PM10-1809 |
| `internal/node/agent/traffic_runtime_integration_test.go` | PM01 | WORKER-PM10-1809 |
| `internal/node/deploy/apply_eligibility.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/apply_matched_bundle_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_config.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_config_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_enforcement_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_failure_outcome_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_policy_commit.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_policy_commit_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_running_record_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_source_retention_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/deploy/install_matched_bundle_unchanged_integration_test.go` | PM08 | WORKER-PM10-1809 |
| `internal/node/ipc/traffic/eligibility_handler.go` | PM10 | WORKER-PM10-1809 |
| `internal/node/state/trafficpolicy/eligibility.go` | PM10 | WORKER-PM10-1809 |
| `internal/node/state/trafficpolicy/eligibility_integration_test.go` | PM10 | WORKER-PM10-1809 |

禁止Controller贡献repository/migrations、Node schema/migrations、generic Meta实现、现quota算法/F05、Xray adapter/Compiler、Push业务编排/HTTP/Web/Bootstrap/reset/Release及其他能力。旧四/七字段primitive/collection、失败cause和业务流程保留。原测试只调整新增依赖或本题行为，不删既有用例。PM03/PM04只交接既有provider消费。

冲突键：production-polling/same-db-ingest、trafficRuntime/continuous-owner、node_meta/traffic.eligibility.<client>、current_traffic_policy/singleton_id=1、N08-F06/raw-effective-policy、traffic.eligibility.apply/wire、catalog/function-and-edge。

## catalog/API/架构字段授权

以下17行只允许列出的字段及MD同义项，另含报告第7节明确的C23-F11 calls语义。CSV与MD同轮一致，边的双端calls/caller同步。ID/module/PM/points/implementation_owner/worker_package/active_owned_paths和module map/PM_INDEX不变。append是语义权限；原位修正过时文字/排重，不复制提案的待验或旧状态。完整语义建议以intake catalog-authorization.json为准。

| Function | 允许字段 |
|---|---|
| C23-F11 | input / output / responsibility / state_contract / active_worker_task / test / paths |
| C23-F12 | input / output / responsibility / state_contract / debug_event / active_worker_task / test / paths / calls |
| C22-F04 | input / output / responsibility / state_contract / active_worker_task / test / paths |
| C00-F04 | state_contract / active_worker_task / test |
| C23-F09 | state_contract |
| N01-F01 | input / output / responsibility / state_contract / active_worker_task / test / paths |
| N01-F03 | input / output / responsibility / state_contract / active_worker_task / test / paths / called_by_or_actor / calls |
| N02-F03 | state_contract / active_worker_task / test / calls |
| N03-F23 | input / output / responsibility / state_contract / active_worker_task / test / paths / calls |
| N03-F24 | input / output / responsibility / state_contract / active_worker_task / test / paths / calls / called_by_or_actor |
| N08-F04 | input / output / responsibility / state_contract / active_worker_task / test / paths / called_by_or_actor |
| N08-F06 | input / output / responsibility / state_contract / active_worker_task / test / paths / calls |
| N07-F04 | state_contract |
| C05-F04 | called_by_or_actor |
| N03-F05 | called_by_or_actor |
| N03-F04 | called_by_or_actor |
| C05-F05 | called_by_or_actor |

新增六边：C23-F12→C05-F04；N02-F03→N01-F03；N01-F03→N08-F04；N03-F23→N03-F05；N03-F24→N03-F04；N08-F06→N03-F24。仅替换未实施规划边 C23-F12→C05-F05，RunStream业务保留。保留现边：C22-F04→C23-F11；C23-F11→C23-F12；C23-F12→C09-F07；C23-F12→C23-F05；N08-F04→N03-F23；N01-F03→N03-F24；N01-F03→N06-F01；N01-F03→N06-F05；N01-F03→N07-F04。

MD映射：input→Input，output→Output，calls→Calls，called_by_or_actor→Caller / actor，responsibility→Responsibility，state_contract→State / side effect，debug_event→Result / debug，test→Minimal verification；paths/active_worker_task可补Paths/Worker task或路由本task。API仅本命令完整wire/结果及C05-F04；ARCHITECTURE仅本链/资格来源/唯一owner；STATUS仅本能力和剩余债。README记录事实并路由唯一协议。全部必要代码/docs同一产品PR，不预写验收/merge/archive。

## 8. 最先打通的接缝与最小真实双节点证明

先在唯一 PM任务内对两个危险接缝做 public-seam RED→GREEN：①F12进入现生产owner且保存后立即真F05，duplicate不破坏blocked；②已有F12 deny先到、冻结allow Bundle后到，运行替换前已投影deny并在同次policy-commit保存。证明成立再补coordinator和真实productionpolling收口；不先分发getter/DTO工作等别人整合。

最小证明使用同一真实中心DB和两个独立NodeDB/identity/socket/Core API/PID/config/source，同一Client ID/认证。真实 `xpanel-controller` 生产启动/polling、真实SSH exec、xnode、UDS、两个真实xnode-agent、pinned官方 Xray `26.7.28/5ca6f4b`、真实Stats/SQLite/F05与新连接；不人工调用F12或ticker当生产链。

复用#1805已接受的非systemd宿主管理命令隔离：仅systemctl/busctl的服务管理入口是fixture，每Agent的进程环境、service root/实际unit文件/loaded argv/API/PID独立，所有start/stop/reload真操控该官方Core。Agent只启动时读canonical config，可按既有路径在每次启动前提供其fixture，启动读完后各进程使用自己的cfg；CLI target继续现SSH/chroot路径。保留宿主原文件、原Core与锁，不能第二节点覆盖第一节点unit或靠全局t.Setenv混用。只参数化现harness，不建虚机/容器管理平台；不冒称systemd整机验收。

在同一个生产场景按以下最小顺序留证，不重跑网页/Bootstrap/#1805完整矩阵：

1. 两Node已按现原Push成功运行同Client，A仍有余额；真实流量分别形成持久contribution。预先冻结一份含allow B的旧Bundle。把其中一个中心Binding改disabled或空InboundIDs但不Push；仍须真实触达其旧运行成员。
2. 生产polling真实入账跨过B，两个Node当前source都收到同一deny内容ID并保存/执行；真实新连接失败，SSH/API仍管理可用。核全局cycle/方向水位只计正新增，Node/source/Core/boot与每个真实F05 Complete配对。
3. 让一个目标本轮真实SSH session/回包失败，另一目标结果仍完整，已入账不回滚。恢复通信后的默认下一轮duplicate/较旧成功snapshot重新算B并补同步；账本/watermark不双记、不倒退。只认其实际保存/执行回包；失回执保存状态是unknown。
4. 把冻结allow Bundle经原真实独立Push后到该Node，再做新Agent启动/既有严格恢复：raw received wire hash不变、实际新revision运行，但当前已收deny仍施加；新连接不能因配置或进程重建放行。新F12允许输入仍与A/expiry合评，不能盲目放行。该步骤用本目标有效策略变化，不实现reset/UI。
5. 只补一项新请求的并发/失败生命周期证明：Push停在真实服务管理接缝时排入F12，次序正确；真实F05 partial后一次恢复失败，后续duplicate F12可保存但不重复恢复，成功独立Push才重新建立窗口；取消新资格调用与owner排空后才关DB。保存/partial/恢复原因均留下，不用private-helper/call-count替代行为。

缺官方Core、真实新连接、productionpolling或第二Node即此能力未验，不用SKIP/fake/no-op过关。用已有VLESS真实链即可证明双Node同步；不重做HY2/所有权限/安全枚举矩阵，保原#1805官方Core能力证据，只有新effective投影直接影响的协议路径才补最小回归。


## Reference与后继边界

Reviewer582 [判断](https://github.com/wcyws/xui/issues/1403#issuecomment-5965234561)已接受，不联系/恢复。必要Reference起点：`/work/xui/reference_projects/Xray-core` commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/stats/command/command.go`、`app/proxyman/command/command.go`，采用非reset真实累计及UserManager，不当XUI revision证明。旧#1805 task仅按harness/来源窗口定位，不继承历史派工。Reviewer所取Xboard中心资格/上报分入口、Remnawave身份与投影分层支持分工，中心active tags/Queue.add不证明远端实际执行。

不含Bootstrap、A/B管理UI/setter/reset、所有unknown收敛、其他scheduler，后继归原owner。Zcode关键并发/lifecycle/enforcement不合准入，无独立低风险包，不填队列或等待。

## 执行与交付证据

唯一 [产品PR #1810](https://github.com/wcyws/xui/pull/1810)包含代码及全部必要文档。合同v1 `06e475c5`、实际取得文档版本 `92d6fa70`；唯一Worker thread `01a0ffee-4216-7fa2-9829-0ef47c6158fe`、首turn `01a0ffee-42f6-7f32-96cd-86517f2388a0`，Astra/medium、never/full，代码终包 `f075d0e845d470e99f71ab53f692a968d64918d7`已自然final。启动回执见 [#1809](https://github.com/wcyws/xui/issues/1809#issuecomment-5965353260)。PM在该固定代码提交独立验收通过；最终产品head、合并及Role/资源精确收口取该Issue终包，不预写未来终态。

PM已实读固定Xray源码：QueryStats在reset=false时读取Value，reset=true才Set(0)；Add/Remove通过真实UserManager，GetInboundUsers返回当前handler成员。这些API不提供XUI完整revision/来源证明；本任务继续复用已交严格来源与owner窗口，不添加成功cache。


### 固定代码与最小证明

Worker按两个公共接缝先RED→GREEN：`e9cf6cb9`补真实owner资格入口（4.243s），`e7a11722`补旧allow Bundle替换前deny投影（5.303s）；`01c28aeb`接同库coordinator与production Store，`43504aa8`补本请求生命周期，`af49e09d`补CLI帮助，`f075d0e8`完成真实双Node证明。PM复核并要求修正真实N08-F04保存leaf、有效窗口成立后才报not_applicable、首次恢复实际partial投影，均在固定代码内。29个Go路径全部落44路径授权，原入账事务/schema/F05算法未变，无业务删除。

PM独立使用本人下载并校验的官方Xray 26.7.28/5ca6f4b（binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`），从该代码重建生产Controller；SPA使用同版Worker构建产物，仅构建时绑定dist，不改tracked文件或重跑Web。本人证据存assigned `.local/pm-acceptance-1809/`：

- `production.log`：`TestEligibilityProductionCLI` 27.71s、`TestEligibilityDualNodeProductionPolling` 94.96s，2 PASS、0 SKIP，合计122.682s。实际CLI/UDS/owner、SQLite、官方Core/F05、新VLESS连接及原生产Controller默认30秒polling。
- `controller.log`：coordinator duplicate/迟报、全部当前Binding、有效失败data及另一Node结果保留；原Store成功/拒绝/原cause，共4 PASS、0 SKIP。另核受影响CLI/Agent/deploy/Node policy/Controller装配依赖编译通过。
- `dual-3965367185/`：同Client、各Node A=1GiB、中心B=3000。两Node分别真实1024 uplink+1024 downlink，中心2048/2048跨B。node-b Binding改disabled/空关联但未Push，仍同步旧运行成员；真实SSH失回包为unknown，下一默认轮duplicate补齐，ledger/watermark逐字段不变。
- 两Node同deny内容ID `c81260b0de197f4f1f302ff7d4a0b340af18e046fbd7d785967763da2ef207d6`。node-a revision `ddfecac3c851355cde86baf9a6c29c81`/boot `60821:75914201`，node-b revision `1271fe94df675675349203186cf68324`/boot `61047:75914633`，均实际F05 Complete且新连接被拒。
- 后到冻结allow Bundle SHA256 `2d539dba8c485b656d455441332b91b863d424ef0769f526004d94cbce35b716`不变；安装首次Core启动已去除受限认证。Agent重启后实际revision `5032665f3e095539057136062b23716f`、新boot `63553:75921072`经默认polling返回同deny/F05 Complete；新连接仍拒、API/CLI可管理。
- 单Node同一新增场景证明保存失败不改旧值、破损carrier拒绝替换、Push/F12实际排队顺序、F05 partial后一次恢复失败即blocked、duplicate/allow只保存不解锁，独立成功Push恢复窗口；本地expiry仍限制allow，缺source不报不适用，取消排空后DB可重开并保已保存资格。

准备输入是显式fixture Client/认证、Draft、Binding、A/B与Node身份，不代表生产provisioning/Bootstrap。仅systemctl/busctl服务管理命令隔离，真实操控官方Core；两个Node的DB/socket/API/PID/config/source/unit独立，非systemd整机验收。宿主不允许mount namespace，采用固定官方proot v5.4.0 commit `bd5a5f63d72f8210d8cee76195eb9f0749e5bd70`映射两个固定目录；每Node单tracer跨原Agent重启保真实Core身份。旧5.1 Go子进程SIGSEGV已最小复现并通过仅替换工具版本解决（`proot-debug/`）；未放宽产品binding检查、未新增测试专用生产配置接口。宿主unit不变、场景进程退出。没有重跑旧HY2/完整Apply/Web矩阵。

17个catalog行仅授权字段及MD镜像、六新边/一规划边替换已精确审计；永久owner/points等冻结字段不动。受限字段之外的历史debug描述不充当当前交付结论，当前状态与本任务/API为本能力合同。未交边界仍为setter/reset、A/B管理UI、Bootstrap及其他scheduler/全部unknown收敛。Zcode不适合本目标关键并发与enforcement，无填队列拆包。
