# #1995 新 Node 与完整保存 Document 克隆

## 目标、角色与版本

唯一产品任务 [#1995](https://github.com/wcyws/xui/issues/1995)，tracking [#1403](https://github.com/wcyws/xui/issues/1403)。integrating `PM15-1995` 直属稳定 `SUPERVISOR`（thread `01a1264a-f1e7-7302-a77d-1e1a3edde4cf`），PM thread `01a12656-016b-7af0-8f40-ed219b51cd7b`，assigned `/work/xui/.worktrees/pm15-node-clone`，唯一产品 branch `codex/pm15-node-clone`，初始 HEAD `f56685670503a104094996dca78473d43a8820aa`。原授权与逐路径审计只取 `/work/xui/.local/supervisor-node-clone-20261010/assignment.md`、`cycle-publication.md`、`path-audit.json`；`catalog-baseline.json` 是精确原行恢复材料，须与实际完整 CSV/MD 合同核对，不能覆盖 current。

正常 `/nodes` 从明确已有保存源建立全新 Node 与完整独立 Document。用户明确新 alias/host/SSH port/已有 CredentialID/Core APIAddress；源存在独立 A 配置时复制 quota/mode（含 0），缺失仍缺失。之后用户原 Xray 控件独立 Save、原 Clients 显式关联已有 GlobalClient，同 DB/key 新 Controller/browser 的原 Compile 消费。原 #1995 交付时支持两 P0 active inbound、六类 active outbound；当前 [#2121 整份普通复用](vless-node-reuse.md)在同一 nodeProtocols 接 ordinary VLESS matching，inactive VLESS 保值。原亲验仍属 #1995 时点，普通增量证据只取 #2121；已有目标覆盖/合并、完整内部 VLESS/Relay 与默认 Freedom 集合仍后继，不能称全部 NodeClone 已交。

PM 冻结本文件、tracked prepare/run 与必要 current，提交推送后创建唯一正式 `WORKER-PM15-1995`。Worker assigned `/work/xui/.worktrees/worker-pm15-node-clone-1995`，detached 从该冻结提交启动，只返回连续提交，不建第二 branch/PR；实际冻结 SHA、thread/turn 与取得/集成回执留原 Issue/创建结果。初始 `gpt-6.1-sol/xhigh`、never/full、自有 capi 环境：难点是 Node/Draft/A 共用原 caller transaction、完整载体及正常 UI 消费，需要细核而无需第二协作者。无辅助 agent。Worker 只向 PM15-1995 报告；PM 管唯一 Worker、独立验收、同 PR 文档与产品合并；Supervisor 不越级。

完整能力、约定亲验、同 PR 必要文档、唯一 PR/Issue、Worker 自然 final/completed/error=null/accepted/精确 archive 与必要资源/Git/树闭合后，PM 才 delivered 并立即自然 final。合理返修和材料补齐沿本任务；后继独立能力交下一周期。冻结/checkpoint 是纠偏证据，不等待审批。

## 首读与直接依赖

从本人 assigned `docs/README.md` 唯一链 → USER_REQUIREMENTS → DELIVERY → 本任务 Worker route → PM15 README/PLAN；PRODUCT 完整取定义、P0、身份/raw、保存应用、两层 A/B、Node usage、内部凭据及非目标/硬边界；ARCHITECTURE 取总体、Controller runtime、单生成及依赖方向。通信/创建/收口仅按 CODEX_ROLE_WORKFLOW 对应动作，Worker 不读/管理/等待 Zcode。

完整读适用 CSV 与 MD：C00-F04、C02-F01/F16、C03-F01/F09、C08-F05、C10-F01/F03、C01-F06/F07/F21/F22/F02、C23-F01、C29-F02，以及 API_COMMANDS 的 Node create/clone、Draft GET/PATCH/Compile、独立 A。C10-F03 原 source/MD 有措辞差异，按原 [F03 完整合同](../../PM17/workers/c10-f03-replace-draft.md)及真实 ReplaceService 保 caller 目标/Version/全 Document、F22 readback，不增版/建行/编译；PM 单写同文修正，不能任选一边覆盖。

| 链路 | 本人完整读 provider/consumer |
|---|---|
| Node 记录 | nodes/create.go/types.go 与 store/nodes/repository.go/get.go：原四字段验证、opaque ID、credential dependency、时间/SQL/error；当前 Create 自身 WithTx/Get 直接 DB，缺 caller-tx 能力 |
| Document 读取/初始化/保存 | store/drafts repository.go/get.go/save.go，drafts document.go/types.go/replace.go/patch.go/get.go/preview.go/frozen_compilation.go；GetTx 不初始化，F21 空 version1，F03 保存显式 Version，F22 SaveTx 与 copyDraftTx |
| 完整载体 | templates/node_template.go/instantiate_node.go/types.go；原 nodeProtocols 只按 active arm，完整四组/ID/tag/typed opaque/presence 由 #1993 解除前提，不能创建临时模板借道 |
| 独立 A | store/traffic/node_quota.go，traffic/node_quota.go/policy_service.go/sync_node_quota.go；原 Get 缺行不默认、Put 精确 0/mode、setter 保存后同步，clone 只中心纯保存 |
| 装配/HTTP | app/controller.go、store/core/transactor.go，httpapi/router.go、nodes/handler.go、templates/copy_outbound.go，common DecodeJSON/result/error mapping；同库唯一 root、单次领域调用 |
| 正常 Web 消费 | api types/ApiClient/rest/unavailable/mock，NodesPage/NodeOnboarding 与 traffic NodeQuotaEditor；XrayPage 的原 Save/Compile/basic 控件、ClientsPage/BindingEditor 的原已有身份关联，BuildNodeIR 的真实 UUID/HY2Auth/stat/default/dialer 投影 |
| 最小证明 | 本 tracked prepare.go/run.mjs 全文、输入/独立 expected/oracle/全15表 schema、原 tools/node-templates-proof 组织；只复用入口组织，不运行旧 runner 重验 accepted 矩阵 |

必要历史只取 [#1993](node-templates.md) 完整 Document/原 PM 亲验边界及原 F03/F21/Node create/A 合同。旧 #1990/#1988/#1986 只按未变有效合同/稳定入口复用，不递归更早交接，不唤醒 accepted。PM 自己 intake 的实读/hash/环境/Git/公开分页证据在 assigned `.local/node-clone/intake/`；Worker 必须本人实读并留自己的证据，不冒用上级回执。

Reference 只读：remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 nodes.service.ts 完整 createNode、nodes.repository create/findByUUID/addInboundsToNode、schema Nodes/ConfigProfiles/ConfigProfileInbounds/ToNodes；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 完整 inbound-clone.ts/coerceInboundJsonField。采用 Node 连接元数据、配置与成员分离、独立配置复用及真实保存读取；拒绝自动 startNode、实时 profile/cache/squad、trim 地址、分步遗留、清 clients/listen、随机端口/disabled/计数重置、JS JSON clone 或空配置 fallback。具体技术沿原 provider/Reference 自主择优。

## 完整输入输出与 HTTP

原 planned `POST /api/v1/nodes/{id}/clone` 落生产，path `{id}` 是同库已有且有保存 Draft 的 source NodeID。请求精确五个 required/non-null 字段：

```json
{"alias":"new node","host":"127.0.0.62","port":23062,"credential":"existing-credential-id","api_address":"127.0.0.1:17102"}
```

alias/host/port/credential 沿原 Node Create wire/验证，保用户原值，不添 name/address/ssh_port/credential_id 等 alias。api_address 明确非空，不猜 source host/API/端口；仍由原 Compile 核实际适用性。拒未知字段/null/缺字段/错误类型/尾值；沿 common 一 JSON/原 body limit，不增加通用 decoder 或错误映射。仅本新增入口严格，旧 standalone 不改。

不接已有 target ID、最终 Document/JSON、source local、用户手写身份、source SSH secret、策略覆盖/重置或自动部署选项。HTTP thin adapter 只 Decode → 一次 C08-F05 → common Result；不串行提交三个状态。

成功 HTTP200，沿原 common `ok/request_id/data`，data 精确四字段：

```text
node: 原 Create 返回 Go-cased Node{ID,Alias,Host,SSHPort,CredentialID,CreatedAt,UpdatedAt}
draft: 原 snake_case drafts.Draft{node_id,draft_version,document,created_at,updated_at,last_applied_revision}
source: {node_id,draft_version,saved_at}；来自同 tx 实际源保存行/UpdatedAt
node_policy: null 或精确 {node_id,quota_bytes,node_usage_mode,reset_policy:null}；实际新 NodeID 的独立 A readback，fixed/recent 计划不复制
```

新 Node ID/数据库时间由原 create 语义产生；新 Draft envelope 不继承 source，初始化 version1 后 caller 明确保存 Version2，last_applied_revision 空，不新 revision/Task。node_policy 的 null 表示未配置，quota=0 沿现 A 原义，不当 unlimited；不是执行回执。 当前 wire 的 reset_policy 固定输出且 Clone 为 null；#2121 将原 cloneNode REST 三键校验对齐为精确四键且 reset_policy === null，缺字段/非 null 计划/未知字段仍拒绝，不加旧三键兼容；原 #1995 验收保留其历史版本。REST 保 lossless-json 的 DraftNumber/opaque token，逐字段确认实际 new Node/Draft/source/A 对应，mock/unavailable 新方法诚实 unavailable。

输入/未授权 active protocol → 400 INVALID_ARGUMENT；解码失败 → 400 API_BAD_JSON；source Node/保存行/credential 缺失 → 404 NOT_FOUND；原 ID 冲突 → 409 CONFLICT；依赖缺失 → 503 UNAVAILABLE；实际 SQL/tx/编码错误 → 500 INTERNAL_ERROR。失败 zero result、HTTP 无 data、request_id 与 safe code；直接方法保 provider 原 cause/`errors.Is/As`，writer error 保原失败与写失败。日志只 event/phase/opaque IDs/版本，不吐 Document/凭据/SQL cause 到 HTTP，无自动重试。

## 单事务与产品保值

C08-F05 是唯一 transaction owner。一次原 `WithTx` 读 source Node、saved Draft、可选 A，并写新 Node/空 Draft/完整 Replace/可选新 A；所有仓储使用同一 caller `*sql.Tx`，无第二 DB/迁移/事务/补偿删除/CAS/重试。

1. GetTx 纯读 source 保存行，原完整 typed decoder；缺行真实404，不调用带身份初始化的 F01，不补 source 空行。当前 nodeProtocols 允许 active inbound VLESS/Hysteria2、active outbound Freedom/Blackhole/SOCKS/HTTP/Hysteria2/WireGuard 及 #2121 ordinary VLESS typed空service_uuid/四matching/none或matching TLS-REALITY；不把快照 gate 升为 id/level 认证校验，internal/dual/非string/坏matching拒绝。inactive VLESS、原 ProfileRefs/UI/unknown opaque 原值保持。不能 Compile 逆建、逐字段重造或悄悄清空后成功。
2. C03-F09 caller-tx 记录 helper 核已有 source，通过原 NodeCreator + 窄 CreateTx adapter 取得全新 ID，明确四字段全取请求；必要新增 GetTx/CreateTx 在同包复用现 SQL、validation、时间/error，无新身份 generator。记录 helper 不读 source credential secret，不复制 trust/probe/资源/计数。选择复用原 F01，因此实际直接边 F09→F01→F06，去掉旧 F09→F06 直边；F09→F07 保留。
3. F21 附属 GetOrCreateTx 只初始化本命令生成的新 target EmptyDocument/version1；已有行读原值，原 GetOrCreate 自身 WithTx 与纯 GetTx standalone 保持。F05 不调 C10-F01/F08，不读任何成员/身份。
4. 新 target Draft 以初始化 envelope、显式 Version2 和独立完整 source Document 调原 `NewReplaceService(copyDraftTx{repo,tx}).ReplaceDraft` → SaveTx/readback。仅覆写 Core.APIAddress；F03 不自动建行/增版/读源，不改原 standalone。所有四组、schema、ID/tag/顺序/default/dependency/dialer、typed/opaque 大数/presence、RawPatch absent/null/value、证书/路径/端口/上游与配置秘密保值。独立拷贝不与 source 内存/后续 Save 联动。
5. 源独立 A 存在：PM10 附属 caller-tx getter/putter/clone helper 复制 quota_bytes/mode 到实际新 NodeID、精确读回；source missing 只表示缺 policy，不吞 SQL/其他错误。F05 调 C23-F01 附属 pure-save helper，不调旧 SetNodePolicy 同步分支；不带 B/resetPolicy/cycle/lifetime/raw/watermark/history 或执行声明；当前 fixed/recent 计划也不复制，Clone quota/mode 与模板替换保目标 A 是不同命令。原显式 SetNodePolicy 仍保存后同步，同值显式 PATCH 仍同步。
6. commit 成功才返回整个结果。任意后段/commit 失败无新 Node/空 Draft/半个 A，原 source/已有 target 及全部独立状态保持。不得复制 Client/Binding/B/账本/信任/envelope/applied/revision/Task/snapshot/文件或资源，不自动 SSH/Bootstrap/关联/Compile/Push。

原规划“清 IP/证书状态/revision”是新 Node/envelope/独立状态，不是清洗 Document 任意地址/路径/opaque 字串。中心保存不保证文件/证书/上游适用或 Core 可运行；原 Compile/Profile 缺 provider/renderer 方向/原 HY2Auth 首尾空白拒绝均诚实保留。

## 正常 Nodes 页面

原 Nodes 列表、独立添加/管理/SSH/Bootstrap/A编辑与流量入口保持。新增最短 NodeClone 独立 section，从真实保存 Node 候选明确 source；新五字段与已有 credential 选择不隐式取 source 值。确认显示 source 与新连接信息，沿原 getNodeQuota 纯读取显示源 A 的实际 quota/mode 或“未配置”，并说明“复制源已保存的 A quota/mode，0 表示耗尽、缺失仍缺失；仅中心保存，不表示限制已同步”。读取错误诚实显示，不把错误当缺配置；实际 clone 仍以同 tx 源行和成功结果为准，配置环境适用性在原编辑器核查。

proof 使用可访问控件名：`Clone source Node`、`Clone new alias`、`Clone new host`、`Clone SSH port`、`Clone credential`、`Clone Core APIAddress`；第一按钮 `克隆新节点` 仅确认、第二按钮 `确认克隆新节点` 才 POST。成功显示真实 new ID/保存版本/source version/A值或未配置、原 Xray/Clients 明确链接并刷新列表，不自动导航/关联/Compile/Push。失败保五字段、code/request_id，取消零写。

source/输入/ApiClient 改变、取消或卸载沿原 request-token 惯例使旧确认/结果及迟到响应失效。保持普通交互，不引缓存、preview endpoint 或后台轮询。可以用来源 GET 显示必要安全事实，但不可把带初始化的 Draft GET 当 clone 内源读；保存源缺行拒绝由命令真实证明。

## 精确写入边界与文档责任

Worker 允许下面 34 精确路径（原冻结31，decision1068窄扩3；未实际需要的不创建）；PM 冻结提交后两 tracked tools 与本 task 转 Worker 单写。其他直接 provider/consumer 只读。原业务代码/fallback/兼容删除没有授权；必要未列路径先给位置、依赖、原因，由 PM→Supervisor 窄扩，授权范围内普通保行为 Tx 扩展不另请审批。

```text
internal/controller/nodes/clone.go
internal/controller/nodes/clone_test.go
internal/controller/store/nodes/clone_tx.go
internal/controller/store/nodes/clone_tx_test.go
internal/controller/store/drafts/get_or_create_tx.go
internal/controller/store/drafts/get_or_create_tx_test.go
internal/controller/store/traffic/node_quota_tx.go
internal/controller/store/traffic/node_quota_tx_test.go
internal/controller/store/traffic/client_policy_test.go
internal/controller/store/traffic/contributions_test.go
internal/controller/store/traffic/node_quota_test.go
internal/controller/traffic/clone_node_policy.go
internal/controller/traffic/clone_node_policy_test.go
internal/controller/templates/clone_node.go
internal/controller/templates/clone_node_test.go
internal/controller/templates/doc.go
internal/controller/httpapi/templates/clone_node.go
internal/controller/httpapi/templates/clone_node_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
internal/controller/app/controller.go
internal/controller/app/node_clone_integration_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/node-clone.test.ts
web/src/pages/NodesPage.tsx
web/src/features/nodes/NodeClone.tsx
web/src/features/nodes/NodeClone.test.tsx
tools/node-clone-proof/prepare.go
tools/node-clone-proof/run.mjs
docs/pm/PM15/workers/node-clone.md
```

新类型可从原 types.ts 直接 type import，不因未列 api/index.ts 自行扩写。Go 组织与窄 Tx adapter 普通实现由 Worker 按上述原 provider 择优；不可改未列旧 SQL/validator/provider 实现。实际 dependencies、DB/key、build/证据在本人 assigned `.local/node-clone/`，不写 shared Reference/旧证据/第二实验室。原构建 generated dist/正常 executable 仅 ignored 产物，不业务删除。

PM 唯一写者维护 assignment 的16 current/catalog（含 edge）：PM15 README/PLAN/REFERENCE_NOTES，PM02/PM10/PM17/PM00/PM16 README及PM16 WEB，core STATUS/ARCHITECTURE/DELIVERY_STAGES，catalog API_COMMANDS/active_function_ownership.csv/FUNCTION_CONTRACTS.md/active_call_edges.csv。原位替换失效1993活动指令与“全 NodeClone 未交”正文，保原模板/Copy/静态合同与唯一证据；STATUS协作与保全原字节。

catalog14行及有限双边 calls/callers按 assignment；附属 C01-F02仅调用字段。C02-F16/F09/F05 改实际 name/input/output/responsibility/state/debug/test/paths/task；其他只本能力必要字段，534永久ID/owner/points及无关cells保持。F05→F01移F21，F16→F09移F05→F09，新增F05→C23-F01/F02与Nodes→F16，F05→F03保持；复用 Creator 时 F09→F01，F09→F06去除，F01/F06/F07必要caller双边一致。constructor只装配不伪记业务 edge。Worker交实际链/字段建议，PM同PR单写完整源/镜像（含Paths/Worker task），不把快照当authority。

## 可运行材料、完整输入与足够的证明

随冻结已提供 [prepare.go](../../../../tools/node-clone-proof/prepare.go) 与 [run.mjs](../../../../tools/node-clone-proof/run.mjs)。prepare 只准备已有保存源/credential/身份/非零独立状态和独立 expected，不预置 clone 结果；snapshot完整15表/schema，不排除node_snapshots；fail-on trigger 在新Node已插入的后段 target Draft UPDATE 真实 SQL abort，fail-off仅去除本 fixture trigger。run 从正常Controller/SQLite/embeddedSPA调用实际 Nodes→Clone→原 Save/Clients→同 DB-key 新 Controller/browser Compile；页面材料缺项由原未 accepted Worker完成，不在 accept 后长期 PM 代做。

完整输入如下，Worker 在自己 assigned `.local/node-clone/worker-input.json` 原字节保存；PM 验收另用全部新 literal/fresh DB-key。字段可按实际 runner 最小修正，必须同步本文完整输入与精确命令/独立oracle，不能从 clone 返回值生成 expected。SourceQuota 为 int64、JS 整数选精确安全域；opaque 大数独立由 typed document literal 证明。

```json
{
  "fixture_id": "clone-1995-w1",
  "source_id": "clone-1995-w1-source",
  "zero_source_id": "clone-1995-w1-zero-source",
  "missing_policy_source_id": "clone-1995-w1-missing-a-source",
  "missing_draft_source_id": "clone-1995-w1-no-draft",
  "unsupported_source_id": "clone-1995-w1-unsupported",
  "guard_node_id": "clone-1995-w1-guard",
  "client_id": "clone-1995-w1-existing-client",
  "guard_client_id": "clone-1995-w1-guard-client",
  "source_credential_id": "clone-1995-w1-source-credential",
  "new_credential_id": "clone-1995-w1-new-credential",
  "source_host": "127.0.0.61",
  "source_ssh_port": 23061,
  "source_quota": 9876543210,
  "source_quota_v2": 8765432109,
  "source_mode": "max_in_out",
  "source_mode_v2": "sum_in_out",
  "clone": {
    "alias": "clone 1995 w1 new node",
    "host": "127.0.0.62",
    "port": 23062,
    "credential": "clone-1995-w1-new-credential",
    "api_address": "127.0.0.1:17102"
  },
  "zero_clone": {
    "alias": "clone 1995 w1 zero",
    "host": "127.0.0.63",
    "port": 23063,
    "credential": "clone-1995-w1-new-credential",
    "api_address": "127.0.0.1:17103"
  },
  "missing_policy_clone": {
    "alias": "clone 1995 w1 missing a",
    "host": "127.0.0.64",
    "port": 23064,
    "credential": "clone-1995-w1-new-credential",
    "api_address": "127.0.0.1:17104"
  },
  "retry_clone": {
    "alias": "clone 1995 w1 explicit retry",
    "host": "127.0.0.65",
    "port": 23065,
    "credential": "clone-1995-w1-new-credential",
    "api_address": "127.0.0.1:17105"
  },
  "listen": "127.0.0.21",
  "interface": "clone-1995-w1-iface",
  "certificate_file": "/fixture/clone-1995-w1-cert.pem",
  "key_file": "/fixture/clone-1995-w1-key.pem",
  "source_api_address": "127.0.0.1:17101",
  "vless_uuid": "91ac3531-f2d7-47ed-83b0-745d5138af16",
  "hy2_auth": "clone-1995-w1/+?#@ auth",
  "stat_identity": "clone-1995-w1-stable-stat",
  "vless": {
    "id": "clone-1995-w1-in-vless",
    "tag": "clone-1995-w1-vless",
    "port": 40711,
    "edited_tag": "clone-1995-w1-vless-edited",
    "edited_port": 40713,
    "unsaved_port": 40714
  },
  "hysteria2": {
    "id": "clone-1995-w1-in-hy2",
    "tag": "clone-1995-w1-hy2",
    "port": 40712
  },
  "outbounds": {
    "freedom": {
      "id": "clone-1995-w1-out-free",
      "tag": "clone-1995-w1-free"
    },
    "blackhole": {
      "id": "clone-1995-w1-out-block",
      "tag": "clone-1995-w1-block"
    },
    "socks": {
      "id": "clone-1995-w1-out-socks",
      "tag": "clone-1995-w1-socks"
    },
    "http": {
      "id": "clone-1995-w1-out-http",
      "tag": "clone-1995-w1-http"
    },
    "hysteria2": {
      "id": "clone-1995-w1-out-hy2-out",
      "tag": "clone-1995-w1-hy2-out"
    },
    "wireguard": {
      "id": "clone-1995-w1-out-wg",
      "tag": "clone-1995-w1-wg"
    }
  }
}
```

实际运行，从各 Role 自己 assigned cwd（本机 Go `/usr/local/go/bin/go`、chrome `/usr/bin/google-chrome`）：

```sh
mkdir -p .local/node-clone/go-tmp
node tools/node-clone-proof/run.mjs deps
node tools/node-clone-proof/run.mjs test
GOTMPDIR="$PWD/.local/node-clone/go-tmp" GOCACHE="$PWD/.local/node-clone/go-cache" GOMODCACHE="$PWD/.local/node-clone/go-mod" /usr/local/go/bin/go test -count=1 ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/store/drafts ./internal/controller/store/traffic ./internal/controller/traffic ./internal/controller/templates ./internal/controller/httpapi/templates ./internal/controller/httpapi ./internal/controller/app
node tools/node-clone-proof/run.mjs build
node tools/node-clone-proof/run.mjs proof --input "$PWD/.local/node-clone/worker-input.json" --run-dir "$PWD/.local/node-clone/worker-proof" --db "$PWD/.local/node-clone/worker.db" --key "$PWD/.local/node-clone/worker-key" --port 19095
```

独立 oracle：prepare 导出完整 source Document，与库中保存行比对；runner按明确 api_address 独立拷贝全source为 expected clone、只明确原控件 tag/port 改动为 expected saved。新 Node期望全取request、ID fresh；源实际 Version7/UpdatedAt核source结果，新DraftVersion2/applied空，A expected quota/mode 或null。记录所有HTTP request/response、控件输入/阶段全表、input/oracle/compiled、命令/exit/binary hash/进程退出及限制。

最小必要亲验：

- 正常 Nodes 明确已保存两P0/六outbound源与另一已有credential、全新元数据/API；source非零A/B/Binding/revision/applied/Task/snapshot/trust/账本，new只有Node/Draft/可选A，全部其他表/schema和旧行保持。完整四组/内部引用/inactive VLESS/opaque大数/presence相等；source local未保存不入克隆，source后来Save/A改动不追随。
- 克隆A原GET真实读回，quota=0与missing各一个代表拒默认案例；旧显式SetNodePolicy保存后同步保行为。原Xray代表控件独立Save、原Clients明确关联已有GlobalClient；同DB-key新Controller/new browser原Compile真实两P0UUID/HY2Auth/stat/default/dialer、六outbound/Core/raw。
- 真实SQL故障在new Node已写后后段UPDATE：HTTP500/无data/request_id，Go原cause/zero result/同caller tx，全部15表/schema无partial；解除故障显式retry成功。另missing source saved row/坏credential/不支持active各一必要零写拒绝，足够即止。
- 相关Go/REST-page/TypeScript/正常build及上述生产链，不全仓/lint/覆盖率/旧协议全矩阵，不新Core/Push/部署专项。原polling保持，fixture加密private-key不能认证，可能原日志失败但不可排除snapshot或称完全只读；包括原启动/退出独立写的实际说明。Profile缺provider/renderer方向/文件地址适用/原HY2Auth首尾空白仍原限制。

PM先完整审fixed diff/provider-consumer及runner输入-oracle，再在本人assigned新literal/fresh DB-key亲跑约定关键路径，形成能力checkpoint后继续合并/子链，不等待审批。Worker首次真实集成证据先checkpoint；全部约定材料/实现/任务事实就绪才delivered并立即简短final，最后自然终态由PM原生核。

## 保全与未完成边界

STATUS全部指定1498/c002/PM17/old-stack/native/managed/role-probe/shared.local及十head保持；两历史accepted未确认不reconcile/重发，paused不调查/唤醒。旧1993完整产品1994/f5668567及PM1061/Worker1058 accepted/archive/Git资源闭合，稳定 `.local/role-resources/pm15-node-templates-1993/` 原163/20095113+closure11/53133、cleanup107 reuse101/new6/96376分别manifest；原DB-key复用pm/pm-p2。旧1990/1988/1986必要incoming入口保留，不复制累计旧材料或重验已accepted。

新必要运行/证明材料收口按原角色链source→stable bytes/hash，仅保必要证据与DB/key；不备份checkout/Gitadmin/cache。唯一Worker自然final/completed/error=null/空queue、accepted/精确archive读回后回收其干净detached树；PM本人clean assigned/唯一已合branch/原DB-key和必要证据留Supervisor。已保存结果、可编译及实际运行三个事实分开；无自动部署或所有NodeClone支持声明。

## 实际交付记录

创建原request/result与配置、Worker实读/取版/实际提交、测试与生产原件、PM固定产品独立亲验、PR/Issue及Role/Git/资源收口以发生后的原Issue和本节精确证据入口为准；本冻结没有预写产品成功或未来accept/merge/archive。

### Worker 实现与原件（2026-10-10）

`WORKER-PM15-1995` 本人 thread `01a1266a-9f45-7bd3-8bdd-77e8d5e3b5ef`、首 turn `01a1266a-a027-73a1-afc2-9355ab9e250d`；实际 Sol/xhigh、never/full、自有 capi HOME/CODEX_HOME/auth/socket/owner0600/sudo、完整持久分页与 assigned/detached/frozen HEAD 已核，原件在本人 assigned `.local/node-clone/intake/`，不重建 PM 保存的原创建 request/result。完整冻结任务实际读 `23eb32d09ecbe4247c9b87253d8df08a1576fc50`；PM 纯文档 `7603ca7c7493dcdf791f05ac9357568efe1e9438` 实际 fetch/cherry-pick 为 `b8fad749f98579e201040a8e5de0008747fd606e`，其后 `3e80085cbcc9c815b94efca7ffc11340b0c0d5bb` 为 `ecbf085ee58422c7df2f8461e38eb3dac09a335a`。接口/API、15 CSV 全字段与对应 MD/current 已实读，未变字段复用首读；精确 raw/hash 取 `intake/7603-integrated.json`、`7603-catalog-rows.json`、`7603-catalog-contracts.md`、`3e800-integrated.json`。同步保全所有未提交产品，没有第二 branch。

产品提交 `302a5116eed8accbe8e62d69e3a9bfdef60bd955`：同 root 构造 `templates.NewNodeCloner`；`NodeCloner.CloneNode(ctx,sourceID,CloneNodeInput)(CloneNodeResult,error)` 一次原 WithTx，经 `NodeRecordCloner.CloneNodeRecord`/原 `NodeCreator`/`CreateTx`、source `GetTx`、target `GetOrCreateTx`、显式 Version2/原 `ReplaceService(copyDraftTx)`/`SaveTx`，以及 `traffic.CloneNodePolicy`/原 SQL quota Tx getter-putter，提交后返回四字段结果。HTTP strict 五字段仅一次域调用，Web 独立确认/source A 读取、lossless result、原 token 失效与列表/链接完整接线。旧 standalone、SetNodePolicy 同值显式保存后同步、polling 原样。

实际 Worker 新功能产品写入22路径，授权旧迁移报告修正另3路径，加本 task 共26路径，全部属于现34；新功能22路径取 `fixed-product.json`，最终26路径/HEAD/连续提交/clean/固定diff取 `delivery.json`、`commits.txt`、`git-clean.txt`、`fixed-final.diff`，未需要的允许测试文件不创建。tracked `tools/node-clone-proof/prepare.go`/`run.mjs` 是冻结原件，经实际全部约定材料运行成功，无需改动。相对已集成 docs 的新功能 `fixed-product.diff` SHA256 `8331ff82c60c3f747afad4646c0591c45848eccca7db34c72f8ddcc5bf03defd`；必要原件 bytes/hash/source 清单取 `delivery-materials.json`，含最终相对冻结的 `frozen-final.diff`，排除checkout/cache/Gitadmin。

本人 Reference 实读固定 remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 nodes.service.ts createNode、nodes.repository.ts create/findByUUID/addInboundsToNode、prisma/schema.prisma Nodes/ConfigProfiles/Inbounds/association；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 inbound-clone.ts、dbinbound.ts coerce。采用 metadata/config/membership 分开及保存源真实读取；不采用原项目自动启动/缓存/profile-squad、分段提交或 trim/客户端重置/随机 port/JS 局部 clone/空配置兜底。读文件/hash/采用判断取 intake；未改 Reference。

### 实际输入、oracle、命令与结果

以下原件均在本人 assigned `.local/node-clone/`。`worker-input.json` 保上方完整 JSON 原字节，SHA256 `3457222edeab451950e9039df9cccffed7aae474b6038b24c055a25309ce416c`；`worker-proof/input.json` 相同。本人原 fresh `worker.db`/`worker-key` 由 prepare 生成（key0600，不在文档回显），没有初始化 source 的 F01 或预设 clone 结果。PM 亲验须另用其新 literal/fresh DB-key。

| 实际命令（本人 assigned cwd） | 退出与原件 |
|---|---|
| `node tools/node-clone-proof/run.mjs deps` | 0；`deps.log`、`deps-commands.json`；任务私有 npm/browser dependencies |
| `node tools/node-clone-proof/run.mjs test` | 0；`web-test.log`、`test-commands.json`；REST/page + 原 `npm --prefix web run typecheck` 0 |
| 上方原九包 `go test -count=1`（原 GOTMPDIR/GOCACHE/GOMODCACHE） | 初次1，授权 report 修正后完整重跑0；`go-tests.log`/`go-baseline.json` 保初次失败，`go-final.log`/`go-final-commands.json` 保无skip最终结果 |
| 原 Go env 下 `/usr/local/go/bin/go test -count=1 -v ./internal/controller/app -run TestNodeClone` | 0；`clone-final-go.log`；真实 SQLite driver cause/errors.As、zero result、同 caller Tx 指针/一次 Save、写后 cause 三表全部旧行/行数无 partial |
| `node tools/node-clone-proof/run.mjs build` | 0；`build.log`、`build-commands.json`；原 build-production.sh，仅 npm ci prefix 指向本人私有依赖，正常 embedded SPA executable |
| 上方完整 `node tools/node-clone-proof/run.mjs proof --input .../worker-input.json --run-dir .../worker-proof --db .../worker.db --key .../worker-key --port 19095`（完整绝对参数见原 commands） | 0；`proof.log`、`proof-commands.json`、`worker-proof/commands.json`；31子命令和两正常 Controller 退出均0，无被杀异常 |

独立 `worker-proof/expected.json` 导出 prepare 完整源并核数据库保存行，旧14迁移→原3006前向1迁移/重开0已记录；`oracle.json` 独立仅覆写明确 APIAddress 得 clone，随后仅原控件 tag/port 得 edited，未从 clone response 生成 expected。`compiled.json` 是同 DB/key 新 Controller/new browser 原 Compile 的实际完整返回，包含两P0真实 UUID/HY2Auth/stat/Binding、default/dialer、六outbound/Core/raw。正常 executable SHA256 `675f862e829e5da701d8b3b06f21aa2d97059552753433495833728306b059d0`，与 proof 记录相同。

`worker-proof/http.json` 保存实际42请求/回包记录、浏览器请求和原控件输入；26份 `00-prepared.db.json` 至 `25-final-shutdown.db.json` 逐阶段完整15表/schema，包含非零 node_snapshots，不排除表。正常确认无写→new Node/full Draft/version2/独立A→A GET→source 后来 Save/显式 A 保存同步不追随→0/missing 两代表→原 Xray local/Save→原 Clients 显式同一已有身份关联→关闭/新进程新页面重开/Compile→missing saved row/bad credential/active unsupported 零写→new Node 已插入后真实 Draft UPDATE trigger SQL500/无data/request_id/完整表无 partial→移除 trigger/显式retry→最终正常退出均通过。`proof.json` 是结果索引，判断仍须审原输入/oracle/diff/全表及真实返回。

原全九包有三项旧报告失败：`store/traffic/client_policy_test.go:26`、`contributions_test.go:39`、`node_quota_test.go:31`。共享 `runPreQuotaMigrations` 已包括2013/2014，旧期望9/current2009；后续 upgrade/reopen 又未纳入现有3006。修改前这三原测试 SHA 与冻结完全相同，`go-baseline.json` 保存逐文件原字节 hash及原失败命令；PM 原产品基线也独立复现。稳定 Supervisor 原 `sup-1995-traffic-test-scope-1068`/decision1068，经 PM `pm15-1995-traffic-path-authorized-1068` 下达窄扩34。本人只改上述三精确文件的 MigrationReport 预期及对应失败文字：base11/current2014（原只查version不加count），partial原Applied/current2014，production原traffic Applied追加3006/create_templates及current3006，reopen0/current3006；helper/测试名/业务断言/生产/migration/schema/SQL未动。原授权全文保在本人 `intake/sup-1995-traffic-test-scope-1068.md`。原完整九包命令无 skip 重跑退出0，原件 `go-final.log`、`go-final-commands.json`。先前精确 `-skip` 定向结果仅保辅助定位，**不作为最终全相关 Go 通过证明**。

首次真实集成 checkpoint 已交原消息1063及 `checkpoint.md`/`clone-integration.log`，不等于 ready/accept。本任务当前实现、全部材料及完整相关 Go 验证完成；PM 独立亲验、合并、自然 completed/error=null/accepted/archive/资源收口尚未发生。

### 限制与必要保全

原生产 polling 保持，两次 Controller 启动均有 `NODE_POLL_SCHEDULE` 无效 fixture private-key 的 `ssh: no key found` 原日志。它属于原调度；clone 本身无 SSH/Bootstrap/Compile/Push，新节点加入原列表后仍按原 scheduler 行为。fixture 不可认证，实际26阶段含启动/退出的完整15表比较未见额外 snapshot/Task/B/账本写；不据此把正常生产 polling 称为只读或保证其不会独立写。source A 显式 PATCH 的保存成功与同步失败原义见实际返回。

完整 typed 保存及原 Compile 证明保留原 Profile provider/renderer 方向/HY2Auth 首尾空白、文件/证书/接口/上游地址适用限制；本 fixture 文件路径并无真实分发，不新增 Core/network/Push证明，不声称运行或全 NodeClone完成。原accepted/paused及STATUS资源保持；只本人必要输入、DB/key和原证据由 PM 沿 source→stable 收口，manifest排除checkout/cache/Gitadmin，不由Worker自建稳定归档。
