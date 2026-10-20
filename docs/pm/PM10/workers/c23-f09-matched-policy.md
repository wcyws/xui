# C23-F09 — 完整匹配策略与 Bundle/Node 存取消费

[Function #1494](https://github.com/wcyws/xui/issues/1494) · [PM10 tracking #715](https://github.com/wcyws/xui/issues/715) · [主线 #1403](https://github.com/wcyws/xui/issues/1403) · [唯一产品 PR #1497](https://github.com/wcyws/xui/pull/1497)。合同由唯一 integrating PM `PM10-1494` 冻结；正式 Worker `WORKER-PM10-1494` 已自然交付并 accepted，本片产品已在固定 head `ff8354cc6768dbb5448f1c41ed77047e6239f8c1` 通过 PM 独立验收。

PM10 的直接上级为 `SUPERVISOR` / thread `01a0e235-e6c2-7941-9568-df66f536885e`；Worker 的直接上级为 `PM10-1494` / thread `01a0e246-46f7-7222-bb72-27603ae080c6`。唯一产品分支 `codex/pm10-c23-f09-matched-policy-1494`；source main `fd840ff4fed10c02c6192fd9d729d5ac74633378`，任务入口 `d676e6f3cc92184d14bc960e1577ae27950e4ace`。Supervisor STATUS 纯文档 `46a798ef780450fe95ba800105f441058469b609` 经 #1496 merge `e375ba218b05a1af79447138cb0c946e14ee9077` 已在本分支实际集成为 `502b6de5dfd739312f9e77f335e34a0a29c6ae1e`。依据已验收 [Reviewer结论](https://github.com/wcyws/xui/issues/1403#issuecomment-5854789156)。

## Worker route 与真实 provider

从 assigned cwd 读 [唯一入口](../../../README.md) → USER_REQUIREMENTS → DELIVERY，以本文为 Worker route；按动作读 GITHUB/CODEX_ROLE_WORKFLOW 的通信、同步与收口章节。按本任务读 PRODUCT 中中心保存、两层流量、清零、Node usage 和不可违反边界，ARCHITECTURE 单一编译与依赖方向，catalog C23-F09/F12、C19-F01、N03-F23/F24、N08-F04、C09-F08 与 API_COMMANDS 策略/资格段。Worker 不读/管理/等待 Zcode，也不恢复旧 Role。

- Controller caller 从同一已迁移 DB 用 `storetraffic.NewRepository(db).GetNodeQuota(ctx, revision.Frozen.Compiled.NodeID)` 取显式 A；缺行保原 `NotFound/sql.ErrNoRows`，不构造默认。真实 B reader 为 `traffic.NewClientEligibilityService(storetraffic.NewRepository(db), storetraffic.NewContributionRepository(db))`，先读 policy 再读全局 current cycle ledger；两次读取不承诺原子快照。
- `revision` 是 caller 对已持久 Draft/Client/Binding 及同库可信 RelayProjection **一次** `CompileFrozen(ctx,nodeID)` 后交 `CreateRevision(ctx,frozen)` 返回的持久 `NodeRevision`。只取该对象的 `RevisionID` 与 `Frozen.Compiled`；不读最新 C09-F08/Draft/Binding/展示身份补 map，不从 Core JSON 反推，不重编译。PM06 的同次 CompiledNode 给最终 Core JSON、普通 ClientID/CoreEmail、InboundID/Tag/Protocol/ClientIDs/ServiceIDs、OutboundID/Tag，以及分离的 ServiceIdentities/RelayOutbounds。
- PM07 将同一 revision 的 manifest/Core JSON 与本片策略经既有 `compiler.BuildDeploymentBundle` 送入现有 `bundle.xui/v2` opaque component。Node 现有 Inspect/Extract 与 PM08 `ApplyPolicyDocument` 严格 decode→PM10 单例 store。`Applied=true` 在本 leaf 只代表保存，不代表运行 Core 或限制执行。

## 目标与输入输出

用上述真实 A/B provider 和 caller 同次已持久 `NodeRevision.Frozen.Compiled` 生成完整策略并接入 PM07 薄 Bundle 装配→Node codec/store，证明中心真实 A/B 信息能随同次配置到节点持久保存。

保留原 mode/三组 final maps 的顺序和值；增加原 A QuotaBytes、每个普通 Client 的 Eligible/Reason/可空 ExpiresAt、同次 inbound 的 InboundID/Protocol/ClientIDs。可信 Relay 扩展另保 ServiceIdentities/RelayOutbounds 与成员 ServiceIDs，服务不混入普通身份/资格，只有普通 ClientID 用同一 now 调真实资格 reader 一次。服务只继承 Node/入站 A，不读或消耗 B。不从最新绑定/展示身份或 Core JSON 反推，不重编译。缺 A/B、reader 错误或非法映射零文档/nil Bundle并保cause；拒绝用户仍保留成员映射。A 0原样透传，执行归 N06；B 0沿已有判定。无policyID、B用量副本、第二truth、额外事务/回滚或隐式默认。

现存 v5 四字段旧行保持采集读取；已有四字段 Bundle→显式 `ApplyPolicyDocument`→同一 singleton store 的业务兼容路径也保持可用。新的完整限制读侧必须识别字段不全而失败，不能填全部允许或 0 额度；旧四字段存取成功不得冒充完整限制。保留既有 `BuildCollectionPolicy`、`BuildCollectionBundle`、旧采集业务/兼容路径；如确需删除，先交作用/原因/影响，由 Supervisor 按用户规则处理。

## 冻结 Go 签名与数据流

```go
type ClientEligibilityReader interface {
    GetClientEligibility(context.Context, string, time.Time) (ClientEligibility, error)
}
func BuildTrafficPolicy(ctx context.Context, quota NodeQuotaPolicy, compiled compiler.CompiledNode, eligibility ClientEligibilityReader, now time.Time) (trafficpolicy.TrafficPolicyDocument, error)
func BuildMatchedPolicyBundle(ctx context.Context, revision drafts.NodeRevision, quota traffic.NodeQuotaPolicy, eligibility traffic.ClientEligibilityReader, now time.Time) (*bundle.Bundle, error)
func (*statepolicy.Repository) CurrentTrafficPolicy(ctx context.Context) (trafficpolicy.TrafficPolicyDocument, error)
```

`BuildTrafficPolicy` 先复用 `BuildCollectionPolicy(quota,compiled)` 的四字段严格原序投影，再加入原样 `quota.QuotaBytes`。按 `compiled.ClientIdentities` 原序，每个不同普通 ClientID 用**同一显式 now** 调资格 reader 一次；结果 ClientID 必须与请求完全相同。按 `compiled.InboundBindings` 原序复制 InboundID、Core Protocol、ClientIDs/ServiceIDs；有可信 Relay 来源时复制同次 ServiceIdentities/RelayOutbounds，并将两个扩展集合均显式物化。新建 slice，不修改 compiled/input；被拒绝普通 Client 仍保留身份和成员，只保存其实际 Eligible/Reason/ExpiresAt。任一 reader 错误或缺 B 保 `errors.Is/As` cause、返回零文档；错 Node、非法 A/mode、资格身份错配、成员或服务关联不一致同样零文档并给具体原因。不写 DB/Draft/usage/applied。

`BuildMatchedPolicyBundle` 在现有 PM07 薄装配文件依次调用本 F09 → 策略 `MarshalJSON` → PM06 `BuildDeploymentBundle`；任段失败返回 **nil Bundle**，用 `%w` 保阶段和原 cause，不回显 Core/凭据。旧 `BuildCollectionBundle` 仍只装四字段 collection policy；不把它当完整限制。无 policyID、新 Bundle schema、B 用量副本、第二策略表/真相、额外事务/rollback/默认资格。A=0 原样输出但不解释执行；B=0 沿已交资格服务判不可用。

## 冻结 wire 与旧行兼容

`trafficpolicy.TrafficPolicyDocument` 区分三种严格形状：旧采集根对象恰四字段；普通完整策略恰七字段；显式 Relay 扩展的完整策略恰九字段。原四项 `node_usage_mode`、`client_identities`、`inbound_identities`、`outbound_identities` 的值/顺序/校验保持。七字段增加 `node_quota_bytes`、`client_eligibilities`、`inbound_memberships`；九字段再增加成对必需的非 null 数组 `service_identities`、`relay_outbounds`，空也为 `[]`，不能丢弃后按七字段读取。普通七字段示例：

```json
{"node_usage_mode":"sum_in_out","client_identities":[{"client_id":"client-a","xray_user_stat_identity":"core-a"}],"inbound_identities":[{"object_id":"in-a","xray_tag":"tag-a"}],"outbound_identities":[],"node_quota_bytes":0,"client_eligibilities":[{"client_id":"client-a","eligible":false,"reason":"quota_exhausted","expires_at":null}],"inbound_memberships":[{"inbound_id":"in-a","protocol":"vless","client_ids":["client-a"]}]}
```

新根字段显式必需，`node_quota_bytes` 为非负 JSON/int64 整数且 0 原样保留；两个新集合为空也必须编码为 `[]`。资格与 client identities **同 ID/同序且恰一项**；可用时 `reason=""`，不可用时仅 `disabled`/`expired`/`quota_exhausted`；`expires_at` 键必有，值为 `null` 或 RFC3339Nano 字符串，保纳秒。成员与 inbound identities **同 ID/同序且恰一项**；协议仅实际 Core `vless`/`hysteria`，每个 `client_ids` 元素须在 client identities 中、同一 inbound 内不重复，跨 inbound 可重复；所有 client identity 必须来自成员。成员顺序保持编译产物原值。不复制 B 额度/账本用量，不新加入站额度。

九字段的 `service_identities` 每项恰含 `service_id/link_id/version/xray_user_stat_identity`，`relay_outbounds` 每项恰含 `service_id/link_id/version/outbound_id`，version 为正整数。service/link/stat 不能重复或与普通身份冲突；source 的 outbound_id 必须命中同次 outbound identities。九字段的 inbound membership 可含非 null `service_ids` 数组：每个 ID 必须命中服务表且在全部成员中只用一次；有服务成员的落地入站必须为 VLESS、普通 `client_ids=[]`，所有落地服务均须有成员。旧七字段不接受 `service_ids`。这些关联不是 GlobalClient/Binding 或 B 资格。

四/七/九字段各自缺字段、未知/重复字段、null 数组/数值/bool、错类型、非法 reason/protocol、冲突/缺失身份或成员、尾随 JSON 均失败且无部分策略；残缺七字段不回退为四字段，残缺 Relay 扩展不回退为七字段。`Validate()` 保持四字段 typed policy 可用，并严格校验有完整字段的七/九字段；`ValidateFull()` 要求显式 A/资格/成员，接受合法完整七字段或九字段，拒绝旧四字段。typed 判别依据字段 presence/non-nil，不能以 A=0 或空数组长度推断缺失。F09 的完整资格/成员集合即使为空仍非 nil；有 Relay 来源时两个扩展集合也显式存在。`MarshalJSON` 按上述形状输出恰四/七/九字段；旧 `BuildCollectionPolicy` 仍恰四字段。`CurrentTrafficCollectionPolicy`/mode-only reader、`CollectTrafficOnce` 与 `ReplaceCurrentTrafficPolicy` 沿 `Validate()` 保留四字段；PM08 `ApplyPolicyDocument` strict decode→`Validate()`→原 singleton store，`Applied=true` 只表保存。`CurrentTrafficPolicy` 读**同一 singleton 行**并调用 `ValidateFull()`，旧四字段行在此失败；完整限制消费者只用此读侧。不建 migration/新表，不改 counters。Relay 直接兼容的当前实现/验收状态取 [唯一任务](../../PM11/workers/normal-reality-relay.md)；下方 #1494 固定版旧验收不证明新增 Relay 运行能力。

## 精确文件 allowlist 与责任

唯一 Worker 可写路径（新增注明）：

1. `internal/controller/traffic/collection_policy.go`
2. `internal/controller/traffic/matched_policy.go`（新增）
3. `internal/controller/traffic/matched_policy_test.go`（新增）
4. `internal/contracts/trafficpolicy/trafficpolicy.go`
5. `internal/contracts/trafficpolicy/trafficpolicy_test.go`
6. `internal/node/state/trafficpolicy/repository.go`
7. `internal/node/state/trafficpolicy/repository_test.go`
8. `internal/controller/deployment/collection_bundle.go`
9. `internal/controller/deployment/collection_bundle_test.go`
10. `internal/controller/deployment/collection_bundle_integration_test.go`
11. `internal/node/deploy/apply_policy_test.go`（仅必要 fixture/直接证明）
12. 本 task（只写实施、验证与版本取得证据）

PM10 独占 `docs/pm/PM10/README.md`、旧 F09 collection task 的 current 提示、`docs/pm/PM07/README.md`/`workers/c19-f01-collection-bundle.md`、`docs/pm/PM08/README.md`/`workers/n08-f04-apply-policy-document.md` 的精确接口更新；保留原固定验收。在 #7/#41 公布并读回精确 commit/PR；不唤醒历史 Role。永久 owner 不变。

PM10 集成 `FUNCTION_CONTRACTS.md`/`active_function_ownership.csv` 中 C23-F09/C23-F12/C19-F01/N03-F23/N03-F24/N08-F04 六行的适用语义，F09→C09-F08 改为 F09→F12 并同步 F09 calls、C09-F08/F12 callers及 `active_call_edges.csv` 唯一对应边。不改 534 IDs/name/owner/points、其他边或 API_COMMANDS。Worker 不改 PM 独占文档/catalog/tracking；跨路径缺口给 PM 精确位置。

PM08 生产 `apply_policy.go`、`internal/node/traffic/collect_once.go` 及其 integration test 不在本次最终 allowlist；其现有四字段业务调用保持原样。禁止 migration/新表/Bundle schema/Agent/composition/SSH/HTTP/Core/enforcement/旧资格、账本、绑定生产代码及其他业务路径。无获准的片内未完成债；确需业务删除先由 PM 列作用、原因、影响经 Supervisor 请用户确认。

## 最小真实证据与完成边界

真实生产迁移 Controller/Node SQLite：显式 A/B policy、两个 Node 的累计贡献、持久 Draft/GlobalClient/Binding→一次 CompileFrozen/CreateRevision→真实 A/B 读侧→F09→PM07 matched Bundle→JSON wire/Inspect/Extract→ApplyPolicyDocument→同一 Node singleton 重开读取。证明三 mode、双入站同 Client 只读一次 B、另有拒绝 Client 仍在成员，原序 maps/成员/协议、CoreEmail 异于展示、A bytes 含 0、B 原原因/纳秒 expiry、同一 revision/Core。缺 A/B、真实 reader 错误、错 Node/成员、严格 JSON 均零文档/nil Bundle/保 cause；真实 SQLite Node 写失败旧 policy/counters 不变。另证旧四字段 Bundle→Apply/store→collection/mode 读仍可用，而新完整读侧拒绝旧 v5 行；旧四字段不冒充完整限制。计数 wrapper 只能透传真实资格 reader 来证明去重，不能用 fake/noop/mock 作为成功链。针对变更最小定向验证、gofmt/diff check，不重跑全仓/旧产品终验。

PM独立固定head验收、领域current/catalog/下游交接、唯一PR合并/Issue关闭、Worker自然final/accepted/归档精确回收由PM负责。Supervisor仅高层核对与PM lifecycle。仅策略持久接收，不计完整F09两点，不宣称synced/enforced/applied、完整Prepare/Push/Apply/F12/Agent周期。Zcode：主线shared contract/provider不可投，正常核相关Reserve并短回执。

## Reference 取舍与通信

PM 已在 manifest 指向的只读 checkout 实核 HEAD 并实读：Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/User.php`、`app/Services/ServerService.php`、`app/Services/NodeSyncService.php`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/dispatcher/default.go`、`app/stats/command/command.go`；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/xray/client_traffic.go`、`internal/xray/api.go`。采用中心显式资格、Core email/tag Stats 身份与 non-reset 原值；拒绝 Xboard 商业 plan/group、节点 0 默认不限额、删拒绝用户作为唯一持久限制，以及 HTTP/WS/Redis 拓扑；不采用 3x-ui inbound 每用户用量作 XUI 全局 B truth 或进程内 raw baseline。Bundle wire 权威仍是本仓 PM07 contract，未复制 Reference 源码。Worker 实施时再读适用源码并记采用/拒绝。

Worker 消息箱 `WORKER-PM10-1494`，直接上级 `PM10-1494` / thread `01a0e246-46f7-7222-bb72-27603ae080c6`；唯一入口 `/work/xui/tools/role-mailbox/role-mailbox`，state `/work/xui/.local/role-mailbox/state.sqlite3`。首次核验后 report status；临时指令显式 ack；阻塞/待裁决/交付按阶段报告。版本发布后继续依赖工作前 fetch/read/实际集成并回执所读版本与 HEAD，不凭通知推断同步。普通实现自主解决，真实产品/授权/删除冲突沿 Worker→PM10→Supervisor。Worker 交付干净 detached commit、精确路径/数据流、定向命令/PASS/SKIP、Reference 与余项，证据写本文并自然 final；PM 固定 head 独立验收和收口。保全共享 `/work/xui`/`.local`、c002/锁、六 PM17 refs、旧 stack/#222/#223、role-probe 两树及他人资源。

## Worker 实施与验证证据（2026-09-27）

- 取得版本：assigned cwd `/work/xui/.worktrees/pm10-c23-f09-worker-1494`，干净 detached 基线 `1889dce9f2727825829fd94163ac5a6694f47a05`；实读本 task 的四字段兼容修正版，`origin/codex/pm10-c23-f09-matched-policy-1494` 当时也为该 SHA。live #1494/#1497 均 OPEN。代码提交 `0ed69f18209267db7da5df16cee0dc529d20faaf`，仅本 task allowlist 的八个产品/测试文件；文档证据另随本提交之后的 detached commit 交 PM 固定 head 验收。
- 实现：`internal/controller/traffic/matched_policy.go` 从同次 persisted `revision.Frozen.Compiled` 的四字段原序投影出发，传原 A bytes，对每个 compiled ClientID 用同一 now 调真实 B reader，一并复制实际 protocol/成员；`internal/controller/deployment/collection_bundle.go` 经现有 `MarshalJSON`/`BuildDeploymentBundle` 装匹配 Core 与完整策略。`internal/contracts/trafficpolicy/trafficpolicy.go` 严格区分四/七字段，显式 `*int64` 保存 A=0 的存在性，完整输出空集合为 `[]`；`Validate()` 保留四字段业务，`ValidateFull()` 要求完整限制。`internal/node/state/trafficpolicy/repository.go` 从同一 singleton 增加 `CurrentTrafficPolicy`，旧四字段完整读失败，collection/mode 与显式 Apply/store 保持可用。未改 PM08 生产、counter、migration 或 Bundle schema。
- 真实链：Controller/Node production migrations；持久 Draft/GlobalClient/Binding 一次 `CompileFrozen`/`CreateRevision`，显式 `GetNodeQuota`、`NewClientEligibilityService` 读两 Node 贡献；F09→PM07 Bundle→七字段 wire→Inspect/Extract→显式 Node `ApplyPolicyDocument`→同一 singleton reopen。验证三 mode、A=0/900、两入站实际 `vless`/`hysteria`、双成员/拒绝 Client 仍在、CoreEmail 与展示不同、原序 maps、B 75 bytes 累计耗尽、到期纳秒、同 revision/Core；透传真实 reader 的计数 wrapper 证每个 Client/同 now 各读一次。缺 A/B、真实 reader cancellation、错 Node/A/mode/成员/协议/Core、严格 JSON 均零文档或 nil Bundle 并保 cause；Node SQLite trigger 写失败旧完整策略/counter 不变。旧四字段 Bundle→Apply/store→collection/mode 可用，完整读拒绝旧行。
- 验证命令：`PATH=/usr/local/go/bin:$PATH go test ./internal/contracts/trafficpolicy ./internal/controller/traffic ./internal/controller/deployment ./internal/node/state/trafficpolicy ./internal/node/deploy -count=1`：5 packages PASS。相同五包以 `go test -json -run 'TestMatchedPolicySevenFieldWireAndStrictFailures|TestBuildTrafficPolicy|TestMatchedPolicyFromPersistedRevisionThroughBundleAndNodeSingleton|TestBuildCollectionBundleFromPersistedRevisionThroughNodeWire|TestRepositoryV3ModeOnlyStateForwardUpgradesToEmptyCollections|TestApplyPolicyDocumentRealRepository' -count=1` 定向计数：40 test/subtest PASS、0 FAIL、0 SKIP、5 packages PASS。`gofmt -l` 八文件无输出，`git diff --check` PASS。未跑全仓/旧产品终验。
- Reference 实读：Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/User.php`、`app/Services/ServerService.php`、`app/Services/NodeSyncService.php`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/dispatcher/default.go`、`app/stats/command/command.go`；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/xray/client_traffic.go`、`internal/xray/api.go`。采用中心显式资格、Core email/tag identity 与 non-reset 原值；不采用 Xboard plan/group/零额度默认不限及移除拒绝用户、3x-ui inbound-local B truth/进程内 baseline；未复制 Reference 代码。仅证明策略持久接收，不计运行 Core、限制执行或完整 F09/F12/Prepare/Push/Apply/Agent。
- PM 独立固定 head 验收：`809f183a80cd36299b5c2cf4323ee640100824a8` 干净 detached 产品 head 的五包定向 Go 1.25 验证计 64 test/subtest PASS、0 FAIL、0 SKIP；审阅九个实际变更路径均在 allowlist，production 调用/数据流、旧四字段兼容、错误零产物与存储失败不改旧状态成立。PM 发现 `now == expiry` 尚未在完整链证明，沿同一 Worker 原 thread 定向返修；新干净 detached head `ff8354cc6768dbb5448f1c41ed77047e6239f8c1` 补证后 PM 独立重跑真实集成 11 test/subtest PASS、0 FAIL、0 SKIP，gofmt/diff check 均通过。[固定验收回执](https://github.com/wcyws/xui/pull/1497#issuecomment-5854995440)已读回，消息箱 delivery 120 已 accepted；正式 Worker thread `01a0e257-a11d-7282-a3e2-76bf7a2d65cb` 的两次交付 turn 自然 completed/error=null。
- PM10 指令 `matched-policy-expiry-boundary-001` 定向补强：从前次交付干净 detached HEAD `809f183a80cd36299b5c2cf4323ee640100824a8` 续做，仅改 `internal/controller/deployment/collection_bundle_integration_test.go`，提交 `46541903059d9ffc32706526b4bda1461d95af5a`。复用同一已持久 revision、真实 `NewClientEligibilityService`、现有 A/Node DB，在 `now == expiry` 构造 matched Bundle；核 client-a `Eligible=false`、`Reason=expired`、`ExpiresAt` 原纳秒，仍在两个原序入站成员，Core JSON/RevisionID 不变；经现有 `ApplyPolicyDocument` 写同一 singleton，`CurrentTrafficPolicy` 当次及重开后读回完整相同文档。原三 mode/旧四字段路径仍由同一测试通过。验证：`PATH=/usr/local/go/bin:$PATH go test ./internal/controller/deployment -run '^TestMatchedPolicyFromPersistedRevisionThroughBundleAndNodeSingleton$' -count=1` PASS；同命令 `-json` 计 11 test/subtest PASS、0 FAIL、0 SKIP；`gofmt -l` 无输出，`git diff --check` PASS。无产品代码改动；文档证据提交 `ff8354cc6768dbb5448f1c41ed77047e6239f8c1`；PM 已按该干净 detached head 复核并 accepted。
