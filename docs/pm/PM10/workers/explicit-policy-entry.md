# 显式 A/B 策略网页入口与首次计数初始化 — #1811

## 角色、范围与版本

合同v1.1（sup1811-harness-01仅增真实SSH harness命令case），基线 `b13d8998b536c8bf1f35efd2ac3bcff1625c6c46`；[任务 #1811](https://github.com/wcyws/xui/issues/1811)，[tracking #715](https://github.com/wcyws/xui/issues/715)。一个能力目标、一条产品PR，唯一branch `codex/pm10-explicit-policy-entry-1811`。Integrating PM `PM10-1811`，parent `SUPERVISOR`，永久owner不变。PM assigned `/work/xui/.worktrees/pm10-explicit-policy-entry-1811`。

PM actual thread `01a10073-aedc-71d2-b1ce-fcc8d3dffb06`、首turn `01a10073-afc3-73e0-9a26-25d4ce677419`；root自有HOME/CODEX_HOME，CLI/AppServer0.160.0，Astra/medium never/full已核。唯一Worker `WORKER-PM10-1811`，assigned `/work/xui/.worktrees/pm10-policy-entry-worker-1811`，从本合同提交detached返回提交，不新建分支/PR。初始Astra/medium，理由为跨域同owner/raw-effective/init/partial实现复杂，DELIVERY允许上限；actual thread `01a10077-e95a-7243-a16d-96fa4326b0db`、首turn `01a10077-ea41-79c1-be77-076c61144977`、模型/权限与rollout/list已核。

Worker从docs/README唯一链→USER_REQUIREMENTS/DELIVERY→本task，完整读PRODUCT中心保存/两层限制/清零/Node usage mode、ARCHITECTURE总体/依赖方向/同owner链、适用catalog与API；动作按GITHUB/CODEX_ROLE_WORKFLOW。只通过 `/work/xui/tools/role-mailbox/role-mailbox` 和共享 `/work/xui/.local/role-mailbox/state.sqlite3` 通信，Worker parent=PM10-1811。冲突沿Worker→PM→Supervisor，冻结不覆盖上位要求。

本文件是唯一完整task；Reviewer报告仅来源证据。reset/周期、完整Bootstrap/发行/自下载/配置writer/健康、Client CRUD、unknown全收敛不扩，无业务删除授权。1805/1809及原Push/Draft/Binding不重做，不恢复旧accepted角色。

## provider/consumer与分工

PM亲跑公开InitNode成功后，同库准确Node CounterRepo.Get返回NotFound，见本树 `.local/pm10-1811/init-baseline.log`。已核 InstallMatchedBundleConfig 先raw ValidateFull→ResolveEligibility→F01准确CycleUsage，缺行实际阻断首次安装。已核Put/Get A/B同SQL RETURNING、现F12逐Node Run与有效失败stdout、EligibilityStore与owner receiveEligibility/reconcile(false)。

Worker先打通并提交init与独立A/raw-effective公开接缝，status给PM可复现证据，PM亲验后继续整体验收，不用SQL或Repo.AddDelta准备counter冒首次Push。PM单写所有docs/catalog，Worker单写下表非docs产品/测试路径；Worker证据放自有.local及Issue，PM收进本task，避免同路径并写。每段验证后小步提交；不另开Issue/PR。

## 2. A 独立保存和执行的最短链

当前缺口：C23-F01 只有真实 Put/GetNodeQuota；`traffic.policy.apply` 虽在目标 API 表，RunAgent 没有注册。完整 current singleton 已是七字段；F12 独立 B metadata 已优先于旧 Push。不能只改 singleton 的 A：首次尚无 singleton 不能承接显式 A，后到旧完整 Bundle 仍可能把其覆盖。

冻结链：

```text
NodesPage 显式保存并同步 A
 → GET/PATCH traffic-policy → 同库 NodeRepo.Get → PutNodeQuota/readback
 → 共享 SSH C05-F04 Run：xnode traffic policy apply --json + JSON stdin
 → 原 canonical config/socket → UDS traffic.policy.apply 薄 adapter
 → N01-F03 同一连续 owner → N08-F04 保存 leaf
 → 同 Node DB 精确独立 A metadata
 → 当前 effective policy + immutable source/实际 Core 配对
 → 原准确 Node CycleUsage / now → N06-F01 → 现 F05/必要有界恢复
 → safe 回执 → HTTP/UI 分别显示中心保存与本 Node 事实
```

只新增一个必要持久载体：**原 Node DB 的 `node_meta` key `traffic.node_quota`**，值精确三字段 `{policy_id,node_quota_bytes,node_usage_mode}`。这是最近成功收到的 A/mode，不是执行收据、第二账本或完整策略副本；复用原 Meta.GetMeta/SetMeta 单条 UPSERT，无新 migration/table/global sequence。其必要性正是承接无 singleton 的初次 A，以及与后来完整 Bundle 分开保留优先级。

新命令 stdin 精确四字段，全部必需且不可 null：

```json
{"node_id":"node-1","policy_id":"<sha256>","node_quota_bytes":1073741824,"node_usage_mode":"sum_in_out"}
```

quota 为非负 int64，mode 仅现三值。拒绝未知/重复/缺失/额外尾值、别名及 B/maps/认证/Core/API 输入；写前核权威 Meta `node.id` 与请求目标相同。`policy_id` 为共享 Go `json.Marshal([]any{node_quota_bytes,node_usage_mode})` 紧凑 UTF-8 数组的 SHA256 小写 64 hex；仅关联请求/持久值/回执，不排序、不证明中心新旧。相同内容也必须执行当前 reconciliation，不能用 ID 跳过。

### raw、effective/current、安装与恢复

复用现 `EligibilityStore.ResolveEligibility(ctx,fullDocument)` 签名及 `CurrentTrafficPolicy(ctx)`，领域内部先覆盖独立 A/mode，再沿原每 Client key 覆盖 B。不新建通用 resolver/contract 框架。原 singleton primitive 四/七字段、旧 collection 显式业务与严格校验保留。

- **raw**：本次收到/已保留的 immutable Bundle 原字节、完整认证 Core JSON、结构/maps/成员与合法策略种子；必须先严格校验，不能拿独立 A 去救非法 raw。
- **effective/current**：raw 或当前完整 singleton 的结构/maps/成员，加本库最近成功保存的独立 A/mode 和已收 B。真正未收到独立 key 才保合法种子；破损/读取错误失败，不能退回旧额度、旧 mode 或允许资格。
- 原 `InstallMatchedBundleConfig` 已在 F01/候选启动前调用同库 resolver，已将 EffectivePolicyJSON 与 raw 分开；F05 无错后 policy-commit 已保存 effective 七字段。扩展领域 resolver 即可，无需新增 Bundle 字段、装配参数或改 Install 算法。source retention 仍保 raw，不反建认证。
- 现 CurrentBundle source 配对检查三 maps/成员及 Core/API 来源，允许额度/mode/B 与 raw 种子不同。因此 A 更新不更改 maps/成员，不需要重新编译/Push；恢复继续现同库 effective reader。即使后到旧 Bundle 或原旧四字段显式 leaf，独立 key 也不被覆盖/删除；旧四字段仍不能构成完整限制或运行准入。
- 中心 A 保存但 SSH/Node 保存失败时，中心值和 Node 当前 A 可能不同。后续旧 Push不能偷偷替换已有独立 A；GET 不能宣布一致。用户可再次显式同值 PATCH 同步；本次不加 A 后台重试/polling/outbox。

### 同 owner、来源与计量模式

新 A 请求与 deploy.apply、资格、ticker 共用唯一 owner，先成功保存 A，再读取当前 source/effective/实际 binding 执行。已有连续窗口且同源时不因单纯保存 A 清空真实收据；失配/partial 沿原规则使窗口失效。无窗口必须用严格有效来源执行真实重建/F01/F05才能取得新收据，不能从旧 row/PID/文件/用户集合推断完整加载。缺完整 source/singleton 时仍保存 A，执行为 unknown/unavailable，不锁死独立原 Push。

沿1805/1809有界恢复与 blocked 规则：真实失败保原错误/动作/已提交行；有效输入最多一次恢复，恢复成功不把本次失败改为成功；blocked 时后续 A/B 仍可保存，却不能无限重建或解锁。成功独立 Push可重新建立窗口，每请求 Previous=nil。取消排空新接受的 A call/handlers 后才关同库 DB。

mode 变化**不重置、不追溯重算历史周期**：立即 F01 读取准确 `{Type:"node",ID:nodeID}` 的已持久 CycleUsage 与新 A 重新评估；现 F01 并不按 lifetime 重算周期。随后真实 QueryStats(reset=false) 增量由新 effective mode 计算 Node cycleDelta；已计入 CycleUsage、directional lifetime、raw baseline 全部保留，其他 scope 计量不改。缺 counter 保真实错误，不能补0；初值建立见下一节。

## 3. 仅可证明新建的计数初始化

沿现InitNode/CLI生产SQLite生命周期，只在本次实际独占创建的新状态建立准确 `{Type:"node",ID:nodeID}` 初值：directional lifetime/cycle/raw=0，boot=""表示未采样。复用CounterRepo.AddDelta，不改schema/provider算法；新建成功且重开后必须可读，准备失败不报告成功。

已有DB沿原open/migrate/身份/关闭合同，不收紧原成功含义，不增加counter读取失败gate；已有cycle/lifetime/raw/boot/UpdatedAt保持，缺行/空表/缺身份不作为新建证明、不补零，F01仍准确Get失败即失败。原身份兼容、agent/version等业务保留。canonical缺失但有历史SQLite sidecar不能当全新或删除sidecar。

技术接法由Worker选择最短普通方案。Reviewer同目录私有新DB、完成WAL/关闭后不覆盖发布仅可行建议，不冻结Link/临时布局，不加通用初始化/修复/恢复框架。已有/已发布业务DB不删；只收尾本次未发布技术临时资源。必须变旧业务或新增路径时给具体反证/作用/影响沿原链处理。

N00-F01→N03-F12按真实初建caller记；N00-F01→N03-F10仅确有调用才记双端边，不为规划加读取。

## 4. B 保存后复用真实 F12，完整保留 partial

同库 ClientRepo.Get 核已有全局身份 → 现 PutClientPolicy/readback → **现** SyncClientEligibility(ctx,clientID)。仅新增 setter/HTTP consumer，原 F12 static Run/CLI/UDS/owner/逐 Node失败解析、贡献入账/水位、生产默认30秒polling均复用。

F12 先按当前 B/当前全局 cycle ledger/now 判 disabled→expired→quota_exhausted（expiry 等号到期、B0不可用），然后以所有当前 Binding候选含 disabled/空入站关联取目标，按 Node 去重。不能用贡献水位或 Binding.Enabled 筛掉需接限制的节点；Node 是否存在本 Client成员由真实 source/当前 Core边界判断。Node保存的是资格，不是复制B额度/用量。

- 没有 Binding：允许中心显式初建/读回 B。真实 F12 `nodes=[]`，UI显示“中心已保存，暂无绑定节点，未执行”，不造默认 B，不报“全部节点已执行”。
- 有 Binding尚未 Push/无合法source：资格可同库保存，`saved=true`，执行 unknown/unavailable；以后原 Push安装前 resolver消费该资格。不能因提前保存资格或A而阻止第一次正常 Push。
- 有合法运行source但无该Client成员：必须沿既有有效窗口/必要真实重建规则取得 not_applicable；不能仅凭空Binding/PID/旧row得此结论。UI显示“已保存资格，当前配置没有该成员”。
- 一节点失败仍保其他 Node真实 Complete；有效失败stdout在非零退出时保留，运输/协议失败区分可空 received。恢复报告与原部分执行报告分开，不能用恢复成功洗成整次成功。
- setter与现polling并发只按**每个 Node owner 实际成功保存的到达顺序**取最近资格。F12分别读policy/ledger且在调用时重算，setter本次Put读回和随后资格不是全局原子快照。内容ID不是序号；不发明全局排序/实时硬一致。polling按原duplicate贡献也可补同步，不双记账。

Controller root从同DB/已有B/Binding/ledger providers/共享SSH装配一个无状态F12供setter；不需要改变polling构造、共享实例锁或加任务队列。getter/原Prepare纯读，不调用setter/SSH。

## 5. 最小 HTTP、三态与网页合同

新注册四条，router由22变26，简单adapter归现C02-F01，业务归C23-F01/F03；不造新Function ID：

| 方法/路径 | 输入或200读回 |
|---|---|
| GET `/api/v1/nodes/{id}/traffic-policy` | `{node_id,quota_bytes,node_usage_mode}`，仅中心真实策略 |
| PATCH 同路径 | 只接 `{quota_bytes?,node_usage_mode?}` |
| GET `/api/v1/clients/{id}/traffic-policy` | `{client_id,quota_bytes,enabled,expires_at}`，expires_at显式null或UTC字符串 |
| PATCH 同路径 | 只接 `{quota_bytes?,enabled?,expires_at?}` |

path是唯一目标ID，不接body ID/方便别名、reset/usage/version、maps、Draft、Core或原Bundle字段。GET先核已有身份，策略缺行为404，不创建默认；GET纯读，不同步、不宣称远端当前执行。身份已明确加载而未读到已存策略时可展示初建表单，身份不存在/真实provider不可用不能冒已有策略。

| 字段 | 初建 | 编辑absent | 明确null | 合法值 |
|---|---|---|---|---|
| A quota_bytes | 必需 | 原值 | invalid | JSON int64，0..9223372036854775807，0沿现耗尽语义 |
| A node_usage_mode | 必需，UI初始sum_in_out并实际提交 | 原值 | invalid | max_in_out / sum_in_out / outbound_only |
| B quota_bytes | 必需 | 原值 | invalid | 同上，B0不可用 |
| B enabled | 必需，用户明确选择，不预勾/代填 | 原值 | invalid | boolean；false是有效输入 |
| B expires_at | 可省略或null表示无到期 | 原值 | 清到期 | RFC3339Nano可解析字符串，持久/readback规范UTC且保纳秒 |

unknown字段/空patch `{}`/缺初建必需字段/合法类型非法值为400 INVALID_ARGUMENT；类型/格式/trailing坏JSON沿现C02 Decode映射400 API_BAD_JSON。缺身份/策略GET为404 NOT_FOUND；保存前provider不可用503 UNAVAILABLE，已知冲突409 CONFLICT，其他500 INTERNAL_ERROR。原安全writer/map复用，不把内部cause/stderr/认证/完整config/路径写入响应。有效非空同值PATCH也重新同步，明确重试仍由用户触发。

**中心Put成功以后固定HTTP200/ok=true，只表示这次中心持久保存完成：**

```json
{
  "ok": true,
  "request_id": "example-only",
  "data": {
    "saved": true,
    "policy": {
      "node_id": "node-1",
      "quota_bytes": 1073741824,
      "node_usage_mode": "sum_in_out"
    },
    "sync": {
      "node_id": "node-1",
      "policy_id": "8ad7ceb2f338561e332fb6fa2fac32272da88ceff92fcdd4077bed6222455ba8",
      "received": {
        "node_id": "node-1",
        "policy_id": "8ad7ceb2f338561e332fb6fa2fac32272da88ceff92fcdd4077bed6222455ba8",
        "saved": true,
        "applicability": "unknown",
        "execution": "unavailable",
        "enforcement": null,
        "recovery": null,
        "failure_phase": "source"
      },
      "transport_error": "policy.transport_failed"
    },
    "sync_error": {
      "code": "traffic.policy_sync_failed",
      "message": "policy synchronization failed"
    }
  }
}
```

上例仅示合同形状：Node保存后缺source，并非实际验收结果。保存后同步失败，`sync_error={"code":"traffic.policy_sync_failed","message":"policy synchronization failed"}`，仍保全部sync数据；handler按Saved事实用原Result.Ok输出，不能把service的post-save error交给Result.Err而丢data。Put失败不调用sync，走原非200安全错误，不回滚已保存策略/ledger/其他节点。没有207、多请求事务或success cache。

A sync精确 `{node_id,policy_id,received,transport_error?}`；received为显式null或精确八字段 `node_id/policy_id/saved/applicability/execution/enforcement/recovery/failure_phase`。A applicability只取applicable/unknown；合法当前source的Node级A即使空成员也适用，不能按Binding报not_applicable。execution取complete/unavailable/partial/error；enforcement/recovery为显式null或复用现资格safe嵌套报告。失败code `node.policy_apply_failed`、event `CMD_TRAFFIC_POLICY_APPLY`；命令envelope有效失败data仍ok=false，CLI原样stdout再非零。A sender先校envelope/NodeID/内容ID/八字段及状态互相成立，safe协议/运输错误分别 `policy.protocol_failed` / `policy.transport_failed`，非零退出不能丢有效partial。

B sync原样保 `client_id/policy_id/nodes/failure_phase?` 及每Node `node_id/received/transport_error?`，received精确现九字段不改；safe运输/协议code继续原eligibility.*。仅Node保存、适用且本次F05真实Complete/boot同源成立，才显示该节点“本次限制执行完成”。HTTP200、exit0、发送成功、旧行或仅保存都不能替代它。

网页最小载体：现NodesPage列表选已有Node加A编辑器；现ClientsPage已有身份加载/创建读回后加B编辑器。无需新的NodeOverview/菜单/通用策略Dashboard。B Enabled与Binding Enabled分别编辑；普通身份/Binding/Draft保存仍不会触发策略默认或Push。按钮明确“保存并同步策略”，正常配置Push仍由原Deployments显式入口。

页面结果分中心已保存、Node已保存、适用、执行、失败阶段与实际enforcement/recovery；保留成功节点与partial/unknown并存。无目标、not_applicable、unavailable、丢HTTP或远端回执分别显示；丢HTTP后只GET中心事实，远端仍未知，不自动重放。编辑/切换目标/重新GET时清除旧执行声明，迟到响应不能盖新目标；重开不能从localStorage/旧receipt造当前成功。

沿现lossless-json处理int64 quota，输入可用十进制bytes字符串，wire仍JSON整数；不用JS Number静默舍入、不新装数字库。期限UTC/null/absent与纳秒保真，不用Date重编码截断。四个新ApiClient方法需补rest/unavailable及mock接口实现；无真实策略provider时明确unavailable，不能新增mock策略成功或删除原mock/fallback业务。

resetPolicy在目标C23-F01/F03签名中仍是未实现范围，本次拒绝这些输入字段，不设默认周期、不扩手动reset/调度。quota/mode调整与启用/到期自身不要求周期清零，现计数语义已自洽；本题没有必须通过reset才能成立的已决业务冲突。只完成上述setter片，不能把完整Function/全部reset计作已交。


## 6. 47逐文件权限与catalog

PM单写全部docs，Worker只写非docs路径；其他路径禁止写，永久owner不变。

- `internal/controller/traffic/policy_service.go` — PM10
- `internal/controller/traffic/sync_node_quota.go` — PM10
- `internal/controller/httpapi/traffic/policy.go` — PM10
- `internal/contracts/trafficpolicy/node_quota.go` — PM10
- `internal/node/state/trafficpolicy/node_quota.go` — PM10
- `internal/node/deploy/apply_node_quota.go` — PM08 (N08-F04); integrating PM10
- `internal/node/ipc/traffic/policy_handler.go` — PM10
- `internal/controller/app/controller.go` — PM00
- `internal/controller/httpapi/router.go` — PM00
- `cmd/xnode/traffic.go` — PM01
- `cmd/xnode/version.go` — PM01
- `internal/node/agent/run.go` — PM01
- `internal/node/agent/traffic_runtime.go` — PM01
- `internal/node/state/trafficpolicy/eligibility.go` — PM10
- `web/src/api/ApiClient.ts` — PM16
- `web/src/api/types.ts` — PM16
- `web/src/api/restApiClient.ts` — PM16
- `web/src/api/unavailableApiClient.ts` — PM16
- `web/src/api/mockApiClient.ts` — PM16
- `web/src/api/index.ts` — PM16
- `web/src/pages/NodesPage.tsx` — PM16
- `web/src/pages/ClientsPage.tsx` — PM16
- `web/src/features/traffic/NodeQuotaEditor.tsx` — PM16
- `web/src/features/traffic/ClientPolicyEditor.tsx` — PM16
- `web/src/features/traffic/PolicyResults.tsx` — PM16
- `internal/controller/app/policy_entry_integration_test.go` — PM00 app path; integrating PM10
- `internal/node/agent/traffic_runtime_integration_test.go` — PM01；sup1811-harness-01仅共享SSH exec新增精确 `xnode traffic policy apply --json` case并以现方式stdin接真实CLI，其他分支不改。
- `internal/node/agent/policy_entry_integration_test.go` — PM01 agent path; integrating PM10 with PM08/PM10 providers
- `internal/controller/httpapi/router_test.go` — PM00
- `web/tests/restApiClient.contract.test.mjs` — PM16
- `web/tests/PolicyEntryPage.component.test.mjs` — PM16
- `docs/pm/PM10/workers/explicit-policy-entry.md` — PM10
- `docs/pm/PM10/README.md` — PM10
- `docs/pm/PM00/README.md` — PM00
- `docs/pm/PM01/README.md` — PM01
- `docs/pm/PM08/README.md` — PM08
- `docs/pm/PM16/README.md` — PM16
- `docs/pm/PM16/WEB.md` — PM16
- `docs/catalog/active_function_ownership.csv` — canonical fact documents; PM10 single product PR
- `docs/catalog/FUNCTION_CONTRACTS.md` — canonical fact documents; PM10 single product PR
- `docs/catalog/active_call_edges.csv` — canonical fact documents; PM10 single product PR
- `docs/catalog/API_COMMANDS.md` — canonical fact documents; PM10 single product PR
- `docs/core/ARCHITECTURE.md` — canonical fact documents; PM10 single product PR
- `docs/core/STATUS.md` — canonical fact documents; PM10 single product PR
- `internal/node/install/bootstrap.go` — PM01; PM10 counter provider unchanged
- `internal/node/install/initial_counter.go` — PM01; PM10 counter provider unchanged
- `internal/node/install/bootstrap_counter_integration_test.go` — PM01; PM10 counter provider unchanged

CSV与MD原同名段仅下列字段，owner/points/name/目标签名等保持；按真实实现同步，不把reset计完整Function。

- C23-F01: `input, output, responsibility, state_contract, debug_event, paths, active_worker_task, test, calls`
- C23-F03: `input, output, responsibility, state_contract, debug_event, paths, active_worker_task, test, calls`
- C23-F09: `state_contract, called_by_or_actor`
- C23-F12: `state_contract`
- C23-F05: `state_contract`
- C02-F01: `state_contract, called_by_or_actor`
- C00-F04: `state_contract`
- C29-F02: `input, output, responsibility, state_contract, debug_event, paths, active_worker_task, test, calls`
- C29-F08: `input, output, responsibility, state_contract, debug_event, paths, active_worker_task, test, calls`
- N01-F01: `input, output, responsibility, state_contract, active_worker_task, test`
- N01-F03: `input, output, responsibility, state_contract, active_worker_task, test`
- N02-F03: `state_contract, active_worker_task, test`
- N03-F23: `input, output, state_contract, paths, active_worker_task, test, responsibility`
- N03-F24: `input, output, state_contract, paths, active_worker_task, test, responsibility`
- N08-F04: `input, output, responsibility, state_contract, debug_event, paths, active_worker_task, test`
- N08-F06: `input, state_contract`
- N07-F04: `state_contract`
- N06-F01: `state_contract`
- N06-F05: `state_contract`
- N05-F01: `state_contract`
- C01-F07: `called_by_or_actor`
- C01-F12: `called_by_or_actor`
- C05-F04: `called_by_or_actor`
- C05-F05: `called_by_or_actor`
- N00-F01: `responsibility, state_contract, debug_event, calls, paths, active_worker_task, test`
- N03-F10: `called_by_or_actor, state_contract`
- N03-F12: `called_by_or_actor, state_contract`

新增实际边：C23-F01→C01-F07/C05-F04，C23-F03→C01-F12，C29-F02/C29-F08→C02-F01，N00-F01→N03-F12；N00-F01→N03-F10仅真实调用才加。只移除未实现规划C23-F01→C23-F09/C05-F05。CSV calls/callers、MD两端与edge CSV同轮一致；其他既有边不变。

Conflict keys：root/router/shared SSH，Web API/Nodes/Clients，Agent registry/owner/shutdown，A/B effective/source/init，catalog API/calls。无并行写入者。PM00/01/08/10/16 current、API/ARCHITECTURE/STATUS同产品PR；不改PRODUCT/DELIVERY/USER_REQUIREMENTS/模块owner，不扫历史。影响在途依赖发布后沿原链实际同步取版回执。
## 7. PM最小真实生产证明，先验证最不确定接缝

**先行PM亲验公开init/counter与独立A/raw-effective接缝，再完整验证首次原Push。** 不再用测试SQL/Repo.AddDelta预置counter后称首次入口已证明。实际init/CLI可用现Root/StateDBPath/dry-run隔离系统管理，Agent canonical/Core binding仍复用既有明确fixture；不扩配置writer或新虚机。

1. 真实init在明确新状态路径成功，同库重开准确Node行零初值/空boot；同ID重进历史计数逐字段不变；已有空表/缺身份/缺counter不补0，原init成功语义保持；不覆盖目标/sidecar，新库重开可读。只证明本次新库出生，不推广为任意历史库修复。
2. 启动真实嵌入SPA/Controller/migrations/同DB。网页选择已有Node与真实全局Client，初建A（实际sum默认提交）/明确B Enabled/期限，GET及中心进程重开原样读回；真正未配置策略先404，不由身份/Binding生成默认B。中心/Node策略与counter均不SQL预置。
3. 尚无singleton/source先A保存及B（含无Binding/已Binding两种真实状态），分别得到保存与未执行/unknown。随后页面原Deployments明确Push，实际SSH/SFTP/CLI/UDS/Agent/官方Core、合法原maps/认证/source、F01/F05成功。初次启动配置已经消费独立A/B，不先启动宽松用户再事后限制。A校验错误不写metadata，管理API/SSH可用。
4. 真实业务流量记入cycle/lifetime/raw；网页改A额度/mode，经真实命令立即F01/F05。跨阈值拒绝该Node全部业务新连接，提高额度时仍保B拒绝/本地到期；mode改前后已提交计数保留，下一实际Stats增量用新mode。随后后到旧完整Bundle/原Push和Agent重启/现恢复消费最新独立A/B，maps/结构不漂移，实际新连接验证不绕过；旧四字段显式业务保留而不能冒完整运行输入。复用既有已交失败矩阵，不再全重跑。
5. 页面B编辑→同库Put→真实F12覆盖两个现相关Node。利用现harness一处真实可解释执行故障，保saved+partial/unknown，并让另一个Node真实Complete；HTTP200保存成功含完整safe失败data/sync_error，页面不能整屏绿色。原polling下一轮duplicate补同步仍不双记/不造另账；noBinding/成员not_applicable/无source各如实显示，资格有效回包与运输丢失分开。
6. GET/reload仅中心事实，丢HTTP/远端回执仍执行未知，不自动重放或从旧row推revision。实际写入/动作/原cause/候选和恢复报告各有证据；本题不强迫unknown全收敛。现场完整revision及限制依据仍是PM09必要PM08→PM07的独立来源合同，不借本PR宣布完成。

沿已交1809真实双Node和1805自治证据使用官方 Xray v26.7.28/`5ca6f4b7`（已交binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`）、真实Stats/F05/独立DB/socket/API/PID/config/source/实际VLESS连接。现非systemd宿主仅systemctl/busctl隔离管理命令仍启停真实Core；原proot宿主隔离可复用，不要求新VM，不称宿主完整systemd/Bootstrap验收。

新增测试只围绕公共API、真实持久和实际命令/Core行为；不以private helper、call-count、mock成功代替。受影响Go tests/Web contract+component、生产SPA构建、gofmt/diff检查由PM/Worker按实际改动跑；官方Core关键证明须实际PASS而非SKIP。已有证明只作为基线，不预填新PASS，不重复历史全矩阵。PM负责最终固定head独立验收、产品merge和清理，Reviewer不执行这些动作。

## Reference、证据复用与完成边界

复用1805/1809及报告固定Reference。PM实读官方Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/stats/command/command.go` QueryStats reset=false与 `app/proxyman/command/command.go` Add/Remove/GetInboundUsers；采用实际Core操作/非reset采样，不以API或Queue.add证明完整XUI执行。其他比较与拒绝原因见[accepted来源](https://github.com/wcyws/xui/issues/1403#issuecomment-5966302628)。

1809旧证据在 `/work/xui/.local/supervisor-f12-20261003/pm1809-preserved/local`，同父pm-preservation.json映射旧路径；1805在 `/work/xui/.local/supervisor-client-binding-next-20261003/pm10-preserved-local`。只复用脚本与固定Core，复制到自己的.local运行，不复用旧DB/PID/keys当新事实；认证只本地、不输出上传。既有proot/隔离systemctl/busctl实际管理官方Core，不称宿主systemd/完整Bootstrap，不建VM。

必要证据足够即收口，不重跑历史全矩阵、不逐层加测试。PM负责独立固定head验收、唯一产品PR合并、Issue/Worker accept/archive、证据保全及本题干净Worker树/已合分支回收。整个能力完成后PM才delivered+自然final，Supervisor管PM accept/archive。指定保全资源与共享根不回收。Zcode本题composition/并发/限制执行不合准入，无独立低风险包，不凑任务不等待。

## 执行与交付证据

现仅fresh intake与PM公开init缺口实证成立；未声称首次Push成功或产品交付。

## 执行与交付证据

唯一[产品PR #1812](https://github.com/wcyws/xui/pull/1812)。Worker固定产品交付 d6ad97039e9e0e779b782f91be1f5110e3278a1c，五段产品提交已由PM集成至8974b51f；ad5a9db9仅同步PM文档v1.1，等同本树8d6771de，不重复集成。47路径已核，27catalog行仅授权字段；初始化只有真实N03-F12边，不增加N03-F10读取。

PM独立验收在本树 .local/pm10-1811/acceptance.md；普通日志/截图及认证fixture仅本地保全，不上传DB/keys/完整配置。

- 公开InitNode基线成功后准确Node counter为NotFound；实现后同入口重开可读合法零/空boot。新库初始化、既有全部counter字段不变、已有库缺行/缺身份不补0通过。新库私有准备关闭WAL后无覆盖Link发布；已有库不增加counter失败gate。
- 真实Controller四HTTP接缝通过：同库保存重读、初建/patch三态、int64上限、expiry absent/null/纳秒、无Binding未执行、同步失败仍HTTP200。GET只中心事实。
- PM生产嵌入SPA的Nodes/Clients保存经同DB→真实SSH/CLI/UDS→独立Agent/Core；A/B无source先保存→原首次Push/Task成功，没有SQL或AddDelta预置policy/counter。固定官方Xray26.7.28/5ca6f4b，SHA256 64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d。实际新VLESS连接/Stats证明执行；A0阻断业务、管理仍可操作。
- A/mode保存时整个历史counter结构相同；旧原Bundle重放前effective用最新A/mode，原字节不改。新boot首次真实采样后，outbound_only下新连接使Node lifetime (1050,2048)→(2100,4096)、cycle 3098→5146，新增cycle2048等于outbound增量，不重算历史。
- B双Node：node-a真实complete；node-b真实receipt持久失败保原remove动作、空Recorded、partial及失败恢复；HTTP200保sync_error，网页逐Node区别展示。最终 browser-production-verified.log 为2 PASS/0 FAIL/0 SKIP，双Node22.88s；fixture dual-1682157576含安全结果及裁剪策略截图。早期PM探针仅等UDS/监听遇启动重建竞争，最终等新boot已提交采样后建立基线，无产品改动，失败日志保留。
- Controller进程/同DB重开后嵌入SPA仍准确读回9007199254740993与2099-12-31T00:00:00.123456789Z；GET清旧执行回执。reopen-proof.log PASS。受影响Go包、REST/Policy/原Clients测试、生产SPA构建、gofmt及diff检查通过。

复用1805/1809已接受SSH/官方Core/proot5.4 harness，只新增授权A命令case；非systemd宿主隔离service管理命令，真实Core/process/proc/API/Stats/DB不替换。不建VM、不重跑全部历史矩阵；不宣布完整Bootstrap/config writer/发行/健康/reset/周期/unknown现场确认已交。

Zcode规划/收口无独立可机械验收的低风险包；关键composition/owner并发/限制执行留Codex主线，不填八队列或等待。最终merge、Worker验收/自然终态/归档、Issue与资源终态以#1811终包为准，不预写未来回执。
