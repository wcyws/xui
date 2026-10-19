# 普通 VLESS 整份保存配置复用 #2121

## 结果、角色与当前版本

唯一任务 [#2121](https://github.com/wcyws/xui/issues/2121)，[本周期 tracking](https://github.com/wcyws/xui/issues/1403#issuecomment-6264359099)。唯一正式 integrating `PM15-2121` 直属稳定 `SUPERVISOR`，PM assigned `/work/xui/.worktrees/pm15-vless-node-reuse-2121`、唯一产品分支 `codex/pm15-vless-node-reuse-2121`、初始 `2b099a476ed734d6276230355c025590a667a8ef`。原派单只有 `/work/xui/.local/supervisor-vless-node-reuse-20261019/{assignment.md,dispatch.json,intake.json}`；本文件冻结该内聚结果，不恢复 #2119 或任何 accepted Role。

管理员通过正常 Templates 把含普通 VLESS RAW/XHTTP/WS/gRPC matching 的整份已保存 Document 建为独立 node 模板，完成 CRUD/current，实例化到原未配置目标或经原最终确认整份替换全 Binding 空的已有目标；通过正常 Nodes 克隆全新 Node/独立 Document/可选源 A quota-mode。随后在原 Xray 控件独立编辑和 Save，同 DB-key 新 Controller PID/全新 browser profile 实际控件重开及完整十二字段 Compile 消费。完整配置及内部引用保值，仅原明确 Core.APIAddress 覆写。

PM 单写合同、亲验及获授 current/catalog，独占 Worker 管理、review/merge 和验收收口；Supervisor 核能力与 PM 生命周期，不终验产品。唯一正式 `WORKER-PM15-2121` 使用 `/work/xui/.worktrees/worker-pm15-vless-node-reuse-2121` detached 冻结提交，返回连续提交，不建第二产品分支/Issue/PR。初始 `gpt-6.1-sol/high`、never/full、root 自有 HOME/CODEX_HOME：真实三条事务/HTTP/页面已有，变化有界，默认档适用；必要升档依 DELIVERY 在原 thread 后续自然 turn 生效。无辅助 agent、Zcode 排队或新 Reviewer。

PM 启动真实 thread/首 turn/配置/权限/root 环境及 cwd-filtered 持久列表在 assigned `.local/vless-node-reuse/startup-ready.json`；Worker 必须本人核实际 detached HEAD、配置、环境、列表及已读/缺项，不能冒用 PM 阅读回执。精确创建、取版、实现、验收和资源事实落原 Issue/消息箱和本题 local 材料，不预写完成。

## 本 Role 适用用户要求与必读

最短路径、完整行为与真实 provider-consumer；不补默认、不清洗配置、不加抽象 registry/配置项/重试/兜底，不删业务 fallback。普通细节自主；新 caller、必需扩产品路径或业务/授权冲突给具体反证，沿 Worker→PM15-2121→SUPERVISOR，只停相关部分。checkpoint 是纠偏证据，无实际 gating 自动继续；准备/Ready/PASS 摘要不等于交付。[用户要求](../../../user/USER_REQUIREMENTS.md)和 [DELIVERY](../../../core/DELIVERY.md)是唯一通用规则。

按 assigned [docs/README](../../../README.md)唯一链，Worker route 为本文件。完整读 PRODUCT 定义/P0、身份与 raw、保存应用、两层 A-B/清零、Node usage、内部 Relay、非目标与硬边界；CONFIG_FIELDS 普通 VLESS、传输/security/独立 download；ARCHITECTURE 总体、单一生成、依赖和三整份复用链；PM15 README/PLAN/REFERENCE_NOTES。完整适用行为取 [node-templates](node-templates.md#完整快照与版本合同)、[node-template-replace](node-template-replace.md#http-与-service-最小合同)、[node-clone](node-clone.md#完整输入输出与-http)及 [single-outbound 保持边界](vless-outbound-templates.md#普通单出站资格与完整快照)。旧验收只取边界/原件入口，不递归历史或重跑 accepted。

本人完整读所用实际函数和直接调用者/提供者：

| 链 | provider / consumer |
|---|---|
| node snapshot/current CRUD | templates `node_template.go/service.go/types.go/inbound_template.go`；原五字段 store/templates CRUD、3006 SQL；纯 Draft GetTx/decoder |
| 原未配置/显式替换 | `instantiate.go/instantiate_node.go/copy_inbound.go` 的 copyDraftTx；全部 Binding ListBindingsByNodeTx；PM17 Document/EmptyDocument/Patch/Replace/GetTx/SaveTx/readback |
| 新 NodeClone | `clone_node.go`；PM02 `nodes/clone.go/create.go`、store/nodes GetTx/CreateTx；F21 GetOrCreateTx、F03 caller 显式 Version2；PM10 `CloneNodePolicy` 与 quota Tx/get-put，计划不复制 |
| 原 HTTP / root | `httpapi/templates/{templates,clone_node}.go`、common DecodeJSON/result/error、router 及 app/controller.go 同 DB/transactor 注入，只读 |
| 正常页面/保存消费 | TemplatesPage、NodeClone/NodesPage、API types/REST 精确 union、XrayPage 原 controls/Save/Compile、Clients/BindingEditor、CompileFrozen/preview/BuildNodeIR/renderer 的身份和 default-ID→tag 投影 |
| 证明组织 | 原只读 `tools/node-templates-proof/{prepare.go,run.mjs}`、`tools/node-clone-proof/{prepare.go,run.mjs}` 及 #2119 PATH_MAP 内 control/full12/schema 组织；当前 migration/schema 以实际生产为准，旧计数不是本题 oracle |

固定 Reference 两个共享 checkout 只读，本人核 HEAD/clean/hash，命令级 safe.directory 可用，不改全局配置：

- remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada`：config-profile.service 完整 get/list/create/update/updateTransactional，repository 对应 create/findByUUID/update/getAll/getByUUID、includeInbounds/includeNodes；nodes.service 完整 createNode、repository create/findByUUID/addInboundsToNode、ConfigProfiles/Nodes/关联 schema。采用定义/元数据/成员分离及明确持久读写；不采实时 Profile、finalJSON 来源、startAllNodes/startNode/cache/cleanClients/healing/sort/trim/分步遗留。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：完整 inbound-clone.ts/coerceInboundJsonField。只取显式独立操作和原编辑器；不采 JS JSON clone/空 fallback、清 clients-listen、随机端口/disabled/流量清零。XUI 独立快照来自 PRODUCT。

## 资格、完整配置与版本

仅 active outbound 的普通 VLESS 加入共享整份 node 资格：typed `ServiceUUID==""`，transport raw/xhttp/ws/grpc 且 matching typed 指针非 nil（`{}` 合法），security none 或 tls/reality matching 指针非 nil。直接复用现 supportedSnapshot ordinary 判断或最小共享组织；不能把 supported(protocol) 直接加 VLESS 开放内部 Relay。普通 id missing/null/empty、level nil/0 按原 typed normalization 保值，不升级为认证/Compile validator；internal 非空、双来源、非 string service_uuid 和坏 matching 按原 decoder/gate 拒绝。两 P0 active inbound、原六 active outbound、全部 inactive arms保持。

node 模板仍原五字段 entity/3006 SQL，`xui-node-template/v1` 恰 `{schema_version,type,version,source,document}`，type=node；source 恰 `{node_id,draft_version,saved_at}`，document 为原完整 `xui-draft/v1`。Create 单原 WithTx/source.GetTx→独立 version1；Update 同 actual type，读取本次明确 saved source（可换源）→current version+1；Get/List 只解持久 current，Delete 只定义。源后续 Save 不追随，Update/Delete 不回写实例或后来 Binding。模板/source Draft/target Draft 版本分别记录；无历史表/cache/CAS/新 schema/provider/第二来源。

完整四组 Inbounds/Outbounds/Core/RawPatch、schema、ID/tag/顺序、default_outbound_id/dependency ID/common 和一层 download dialer tag、所有 typed/opaque/RawMessage 大整数/零值/nil-empty、普通远端 id/level、transport/security/advanced/download/未选 arms/ProfileRefs/UI/配置秘密原值保持。整集合复制保内部引用，不逐 outbound 映射/重编号/排序，不补 Freedom/默认 route，不解释 opaque、修复坏配置或用 JS JSON roundtrip/Compiled 投影代替 typed carrier。只显式 Core.APIAddress 覆写；source Node/Draft envelope/身份/资源不进入配置副本。

## 三条原事务与独立状态

node Instantiate 仍一次 caller-owned WithTx：current template→readNodeSnapshot→已有 target.GetTx→全部 ListBindingsByNodeTx 只读→独立 Document 仅 APIAddress→copyDraftTx/原 Patch 四完整非 nil 组→一次 SaveTx/readback/version+1→commit 后原四字段结果。无 selector 时继续完整未配置、无 applied、全 Binding 空 guard（不以 version1 判断）；replace_document 出现仅 true、原最终确认，允许任意可解码旧 Document/旧 applied，但 disabled/空 IDs/悬空 Binding 均算存在，全部必须空。missing target 不初始化。只 target document/draft_version/updated_at 三列变；NodeID/created_at/applied/revision、独立 A-B/身份/历史/Task/snapshot/key/其他行保持。

CloneNode 仍一次 WithTx：source saved GetTx/node 记录/可选 A→原 C03-F09/Creator/CreateTx 四明确连接字段生成新 Node→F21 只本新 Node EmptyDocument/version1→caller 明确 Version2 交 F03/copyDraftTx/SaveTx→原 pure Tx A helper 复制 quota/mode。0 保原义、missing 仍 missing；fixed/recent 计划/历史不复制。新 envelope/applied 空；source 后续 Save/A 不联动。不复制 Client/Binding/B/账本/计数/水位/trust/applied/revision/Task/snapshot/文件/SSH secret/资源，不自动 SSH/Bootstrap/关联/Compile/Push。模板替换保目标 A 与 Clone 复制源 A 是不同命令。

任一后段/commit 失败零 result、HTTP 无 data、全事务 rollback；保原 cause/request_id 与安全 message，无重试或补偿删除。旧 standalone 保存责任、原 single-outbound 三独立引用/optional 下载 wire/三个 required bool/旧六 inactive-dangling 规则、inbound/Copy/导出、builder/renderer/身份/A-B 保持。已验未改事务/guard/SQL rollback按原版本复用，仅补新增资格路径必要失败证明。

## HTTP、安全 view 与原交互

node Create/Update 仍精确三 required/non-null string `{type:"node",name,source_node_id}`；Instantiate 精确三 required/non-null string `{type:"node",target_node_id,api_address}` 加可省略 `replace_document:true`。selector false/null INVALID_ARGUMENT，类型错 API_BAD_JSON；其他 unknown/mixed/null 和原错误结果保持，不加 alias/CAS。node view 恰十 top keys `id,name,type,schema_version,version,source,created_at,updated_at,counts,environment`，source 三 key、counts 两实际长度，无 singular protocol/references/payload/document。node instantiate 恰 `type/template_id/template_version/draft`。

Clone 原五 required/non-null `alias/host/port/credential/api_address`；前四沿 Node Create 原值/验证，APIAddress 明确非空，不推默认或加别名。结果恰 `node/draft/source/node_policy`；node 原 Go-cased 七字段，Draft 新 ID/version2/applied 空，source 三字段来自同 tx 保存行，policy null 或精确 `{node_id,quota_bytes,node_usage_mode,reset_policy:null}` 四键；new ID/quota/mode 对应新 Node，计划不复制。REST 仅本 Clone 校验接受该四键/null，缺字段、非 null 计划、未知字段拒绝，不加旧三键兼容。原输入/actual type400、missing404、guard409、seam503、坏快照/真实 SQL500及安全 common envelope保持。

新环境提示只对 **active ordinary VLESS outbound** 增加，名称前缀 `Outbound N`，原 send_through/Sockopt interface 只显示一次。parent 用 `Upstream address/port`、present TLS/Reality 的 `TLS/Reality serverName`、`Certificate N certificateFile/keyFile`；一层 present DownloadSettings 用 `Download address/port`、`Download Sockopt interface`、present TLS/Reality `Download TLS/Reality serverName`、`Download Certificate N certificateFile/keyFile`。如原 single view，present TLS/Reality arm 的白名单值可提示，包括未选 arm 的已存环境，但不改变其保存值；不为原六的 inactive VLESS arm 新增提示，原六及 inbound 原白名单保持。不枚举 id/service_uuid/password/privateKey/headers/opaque/payload；沿原 `://` 或 `@?#` 认证环境隐藏，空不输出。只提示原值，不做网络/文件探测或适用性声明。

正常 Templates/Nodes 原读取、选择、确认、pending/error、失败保输入/code-request_id、token/迟到隔离及 target 链接复用。node 模式本来没有 six source 页面 gate，不为形式新增 UI/API。source local/saved/current/Compile/run 分开；GET Draft 独立初始化和后续身份读取失败不回滚原初始化继续准确披露。成功不自动导航、覆盖其他 local、关联身份、Compile/SSH/Bootstrap/Push。原 Xray controls Submit 只 local，Save 才持久，Compile 只读 saved；入口真实 GlobalClient/Binding 与普通远端 id 分开。

## 精确单写范围

Worker 原产品范围 `internal/controller/templates/node_template.go`；`internal/controller/templates/service.go` 仅 ordinary gate 必要共享组织/失效注释，不改原 single-outbound 行为，不造 registry。

SUPERVISOR 原链指令 `supervisor-2121-decision-1852-clone-rest-scope` 已按正常 Clone 成功结果被旧三键 decoder 拒绝的具体反证，窄补产品 `web/src/api/restApiClient.ts`：仅 cloneNode 的 node_policy 校验，null 分支保持；非空精确 node_id/quota_bytes/node_usage_mode/reset_policy 四键，保原 quota/mode/new NodeID 校验且严格 reset_policy === null。缺字段、非 null 计划、未知字段拒绝；不扩共享 isNodeQuota，不加三键兼容/fallback，不改五输入/四顶层/source/其他 REST 方法/provider/HTTP/事务/schema/页面。已有 `web/src/api/node-clone.test.ts` 补相应真实 wire、null/0/大整数和拒绝断言。原已提交后 UI 拒绝是有实际新 Node 的失败，保原 DB-key/source/seal/首次失败及原材料版本，后续准备/真实写入分列；封存预期如需改只凭具体 provider 最小新版。

必要定向测试允许：

- 新 `internal/controller/templates/vless_node_reuse_test.go`；原 `node_template_test.go/vless_template_test.go`；`internal/controller/app/{node_template_integration_test.go,node_template_replace_integration_test.go,node_clone_integration_test.go}`，只本题资格/保值和失效 six 断言。
- 实际有新增 consumer 证据需要时，`web/src/pages/TemplatesPage.test.tsx`、`web/src/features/nodes/NodeClone.test.tsx`、`web/src/api/{templates.test.ts,node-clone.test.ts}`、`web/tests/restApiClient.contract.test.mjs`。不要求每文件/每测试类别都新增。
- tracked 文档仅本文件“Worker 实现与证据”节。证明 source/input/oracle/命令/输出在 Worker assigned `.local/vless-node-reuse/`，可按需用本树 ignored build/cache/browser/venv；不写 PM local。原 tools proof 及旧 #2119 source/DB-key/seal/失败只读。

除上述 cloneNode policy 校验外，HTTP/REST/页面生产、instantiate_node/clone_node 事务、Draft/repo/Node/A/root/router/IR/compiler/schema/migration/package/lockfile、治理/memory 均只读。确须新路径先给具体 caller/反证，由 PM 沿直属链窄补授权。

PM 独占派单内必要 current：PM15 README/PLAN/REFERENCE_NOTES、四原任务受影响 current/历史时点指针；PM05 README shared-node/Clone gate 指针；PM16 README/PLAN/WEB 本能力边界；core STATUS/ARCHITECTURE/DELIVERY_STAGES 本能力事实；API_COMMANDS 原六模板/Clone 受影响语义。catalog CSV 与 FUNCTION_CONTRACTS 精确十四行/节 C08-F01/F02/F04/F05/F10/F11、C02-F16/F59/F60/F62/F63/F64、C29-F02/F09，只 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract 八字段；其余 520 行、owners/points/calls/called_by/edges 不动，C29-F02 其余能力完整保留。源/镜像同文，不新增 Function/edge。

## PM 派前独立输入与 Worker 材料

PM 已本人按 spec/provider 编写并封存不同 Aspen/Begonia/Cypress/Dogwood/Elm/Fir/Ginkgo 输入、十一完整 typed Document、八份完整十二字段 Compile literal、safe metadata/关键状态预期和新 DB-key；没有产品执行或成功新模板/实例种子。作者 `.local/vless-node-reuse/author-pm-oracle.py`，原 source SHA256 `0a4d6d81e8fb182bbc713335ad599ef1d1a51d87e446b6b44dfc16d8f4593d4c`，输入与二十二文件 hashes 只取 `pm-oracle-v1/seal.json`。派前封存时 PM 新 DB 尚不存在、仅已有受限 key；材料须消费已有本人 key，禁止替换。原 literal/source/seal/失败必须保留；真预期错误凭具体 provider 反证最小新版，不从 actual 或 Worker 新 helper 倒填。

Worker 自己另选 source/目标和值，以独立 oracle 交可参数化 `repo/input/oracle/run/binary` 正常生产材料；不要复制 PM source/identity 作为自己的独立输入，PM 的 source/expected 只供最后复跑接口。优先复用上述原 control/full12/schema 组织，按当前生产迁移取全 schema/每表列行/BLOB，而非旧固定表数。证明不可生成 expected，观察与 oracle 分离；新 Clone ID 仅按封存 dynamic-rules 指定位置绑定，不任意 normalize 配置/顺序/整数。

最小新状态转换：

1. 正常 production embedded SPA/真实 HTTP/SQLite：整份 saved source 含四 ordinary matching、rich XHTTP 完整 nested download/advanced、不同 ID/tag 的 default/dependency/common/download 引用、旧六/inactive/opaque/presence 与非零 A-B/身份历史哨兵。正常 node Create/Get/List/safe view，源原 controls 显式 Save 后 current 不追随；Update current 后旧实例不改；Delete 只定义。一次原未配置实例化、一次最终确认全 Binding 空整份替换，完整 Document/内部引用逐值比较。
2. 原 Nodes 五输入/确认 Clone 新 Node/独立完整 Document/源 A quota-mode，计划/历史不复制，source 后续 Save/A 不联动。三个目标分别核完整保存/独立性；internal Relay/坏 matching/原全 Binding 空用定向 service/integration证明，原六/inbound/single保持。仅新增资格路径必要后段失败/零partial，原未变 guard/SQL回滚按版本复用，不逐层追加矩阵。
3. 原 Xray 真实 controls 读四 matching 关键连接值及 rich transport/security/advanced/download，三目标各自明确修改代表值/Save；未 Save 仍 Compile 旧保存值。原 Clients 显式关联已有 GlobalClient，不手造远端身份。相同 DB-key 新 Controller PID/全新 profile 实际 controls 重开三目标/四 matching/rich download；完整十二字段逐 key/type/value/order/整数对预封 literal，原明确 inbound default ID 指向全图准确 tag。中心 Save/Compile 与文件/上游/Core 网络/Push/applied 分列。
4. 全当前 schema/每表全部列行/BLOB 阶段快照，仅允许本次 template行、target Draft三列、新Node/newDraft/可选newA及明确用户 Save/关联/A编辑；其它 source/旧实例/身份A-B/水位历史/applied/revision/Task/key 保全。准备/GET初始化/正常 polling 的独立诊断与写入分列，polling 不关闭。进程正常退出与端口释放实际取证，不删除/重造旧库或首次结果。

Worker 随交全部运行 source、输入/独立 oracle、前提/实际命令/结果/限制及必要原件映射。focused Go 与实际受影响 Web/REST、TS、正常 embedded build 按修改范围验证；不全仓 lint/覆盖率/安全专项。PM 独立完整审 spec/final diff/全部 source-input-assertion 后，用派前本人材料亲跑以上关键路径；证据足够即收口。

## 通信、检查点与结束条件

本人/直属标识 `WORKER-PM15-2121`→`PM15-2121`→`SUPERVISOR`。工具 `/work/xui/tools/role-mailbox/role-mailbox`，共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`，root socket `/root/.codex/app-server-control/app-server-control.sock`，RPC 取项目 venv。按 WORKFLOW 完整适用[回执/报告](../../../core/CODEX_ROLE_WORKFLOW.md#回执与报告)、[管理者事项](../../../core/CODEX_ROLE_WORKFLOW.md#管理者指令与事项处理)、[定向核查](../../../core/CODEX_ROLE_WORKFLOW.md#投递与异常核查)、[收口](../../../core/CODEX_ROLE_WORKFLOW.md#收口与自动交接)；正式 create 请求不明只核原 result/ID，不重复创建。startup status；Worker 首次真实集成 checkpoint；PM 冻结和能力集成 checkpoint 均沿直属链，不等审批。

小步验证提交并同步必要文档。Worker 完成本结果后 delivered 并自然 final，PM 按 exact head 独立审验、返修仍原 thread，产品及必要 current/catalog 同唯一 PR。完整目标/亲验/文档/产品 merge/Worker accepted 与必要原件资源交清后 PM 才 delivered/自然 final；归档机械尾项独立，PM 自身准确 tree/branch 交 Supervisor。无获准产品债，不扩 Relay/Profile/有 Binding 替换或非紧密工作。

旧 #2119 首次 PASS/source/seal/失败/DB-key 唯一映射 `/work/xui/.local/vless-outbound-templates/2119/PATH_MAP.md`，只按未变版本复用；全部其它旧成功失败、c002/PM17 refs-trees/old-stack.bundle 指定资源保持，共享 root 永不回收，不全局 prune。

## Worker 实现与证据

唯一正式 Worker 在原 assigned detached 树完成两个小步实现：`d73bcfb7` 令 `nodeProtocols` 复用现 `supportedSnapshot` ordinary matching 并补所属 parent/一层 download 安全环境；`a22687e2` 仅按原链窄补修正 Clone REST 的精确四键、`reset_policy === null` 校验及必要 REST 测试。原六协议函数、single-outbound、三事务、HTTP/页面、Draft/Node/A/IR/compiler/schema 均未改。四 matching 已进入原未配置、显式替换与 Clone public-service/root 测试；原 SQL 后段失败零 partial、Binding guard、内部/双源/坏 matching 拒绝、完整载体和安全提示通过。PM current `6ac49325`、窄补合同 `3e83e097` 分别实际取得为本地 `11475683`、`c7a353f8`，不把这些 PM 文档副本再交 PM 重复 cherry-pick。

本人正常 production embedded SPA/真实 HTTP/SQLite 最终 `run-v2` exit0：20 状态阶段、35 local pure action、15 次全十二字段逐 key/type/value/order/整数比较；source Save 不追随、显式 Update current-v2 保旧实例、Delete 仅定义，两原目标分支与正常 Nodes 新 Clone/fixed-recent 不复制均闭合。三目标各自原控件独立编辑/Save、原 Clients 明确关联同一已有 GlobalClient/两 P0 inbound，Controller PID `1660184`→`1660701`、全新 profile 的四 matching/rich advanced-download 实际控件与显式 default ID→tag 路由回读通过。阶段快照覆盖全部 46 schema 对象、22 表、54 行、4 BLOB；只各明确命令允许列/新行变化，源 fixed/recent、替换目标 A、独立身份/B/水位历史/applied/revision/Task/key 保持。两个 Controller SIGTERM exit0、端口释放、polling 保持启用且本 fixture 无 sentinel 连接。只证明中心保存/完整 Compile，不推文件、上游、Core 网络、Push 或 applied。

可参数化 `repo/input/oracle/run/binary` 的六份完整 source、当前 source manifest、命令及限制在 Worker assigned `.local/vless-node-reuse/README.md`、`current-material-manifest.json`；原件与必要映射见同目录 `PATH_MAP.md`、`delivery-manifest.json`。本人预封 Alder/Birch/Camellia/Daphne/Heather/Ivy/Laurel 输入与十一完整 Document/八 full12 literal 的语义文件在 v1/v2 逐字节一致，v2 只换独立运行 DB/key 路径；PM 派前 22 文件/author/key 全部只读校验未变。所有首次失败/旧材料 source/原 DB-key 及已提交后 UI 拒绝的 Clone `acafc8f3a9168793b24436adaf8ae848` 保留，该次不是零写入。Binding 点击顺序、tcpFastOpen boolean 控件、source A provider 的计划 JSON compact 与旧 editable null RawPatch 的历史准备更正均保具体 provider/原失败，无全库 normalize 或 actual 倒填 oracle；最终 fresh 入口完整跑原 CRUD/两目标/Clone，不依赖 continuation。

最终七个相关 Web 导出测试、TypeScript、正常 embedded build 通过；focused Go 及 templates/HTTP templates 包通过。额外 all-app 运行遇未改 `TestTemplateMigrationForwardFromOriginal14PreservesOldRows` 的复合断言：expected7、实际 log8，且同断言仍检查 version/位置；不声明其余条件已过，也不改或重跑旧迁移矩阵。完整 logs/实际阅读范围/固定 Reference ranges/hash/真实 startup 回执留同目录；PM 独立审验、merge、Worker accept 与资源收口尚归 PM。

## PM 独立验收与交付

PM 已全文审适用 spec/provider-consumer/固定 Reference、两个模板产品路径及原链窄授的 Clone REST 校验、全部运行 source/input/assertion。Worker `d73bcfb7`/`a22687e2` 分别集成为 `633f975f`/`546b3038`，Worker 证据节另行集成；没有别的产品路径、fallback 删除或新 provider/schema/调用边。PM 正常二进制只取原 `web/build-production.sh`，含 TypeScript、Vite、原 SPA embed 与 Controller build，原实际 HTTP/REST/页面和三事务亲验。相关 templates/HTTP 包、app NodeTemplate/NodeClone/OrdinaryNodeReuse 定向和七 Web 导出断言通过；额外 full app 包原迁移测试复合断言仍失败：baseline2b099a47和当前都要求len7、实际log8，同时还检查版本和0/2/6位置，不凭计数宣称其余通过。只读测试/迁移未改，纠正前记录及原失败日志保留，不重跑旧矩阵。

PM 以派前独立 Aspen/Begonia/Cypress/Dogwood/Elm/Fir/Ginkgo 输入、十一完整 typed Document/八完整十二字段 literal/安全 metadata/本人新 DB-key，于 assigned `.local/vless-node-reuse/pm-production-v1` 首次 fresh 正常 embedded SPA 亲跑 exit0，二十二封存文件、原作者source/hash和key零修订，没有 actual/helper 倒填或 oracle 降级。完整 node CRUD/current/source原控件Save不追随/显式Update current-v2后旧实例保全/Delete只定义、原未配置实例化和最终确认全Binding空替换、正常Nodes五输入确认Clone/新独立Node-Draft-A均闭合。普通远端id-level和原已有GlobalClient身份分开，随后三次原Clients明确关联两P0 inbound；三目标分别原控件独立代表值修改/Save，未Save仍Compile旧值，同DB-key Controller PID1665522→1666167及全新profile重开四matching和rich advanced/download实际控件、原default ID→完整图准确tag路由，15次完整十二字段逐key/type/value/order/整数比较通过。二十阶段、35 local纯动作、四次明确Draft Save、一次真实A后段写失败/HTTP500无data且全tx零partial，所有schema/表列行/BLOB阶段保全通过；最终46schema/22表54行4BLOB，源fixed/recent、替换目标A、独立身份B/水位历史/applied/revision/Task/key保持。原polling启用，fixture无sentinel连接，中心策略保存后的实际sync结果单列，不推文件/上游/Core网络/Push/applied。

两个Controller SIGTERM exit0、端口51201释放，最终closed DB与全库快照逐值一致；原正常二进制bytes/hash另保为该run的normal-controller。完整首跑result/cleanup/HTTP/Document/full12/实际控件值截图trace、source/binary/manifests与独立封存审核在 assigned `.local/vless-node-reuse/{pm-pre-production-review.json,pm-independent-acceptance.json,pm-oracle-v1,pm-production-v1}`。Worker后续验证run-v2不冒首次通过；所有原source/seal/失败/两DB-key和已提交UI拒绝Clone按原报告保留，缺失的pre-fix原二进制bytes不冒称仍在，原source/hash/build/失败证据保持。

Worker原turn已核自然completed/error=null、空队列；必要原件1016项518661427bytes另加原manifest，经source/destination全部SHA256核对映射到 `/work/xui/.local/vless-node-reuse/2121/worker-origin/`，唯一稳定入口 `/work/xui/.local/vless-node-reuse/2121/PATH_MAP.md`。原detached Git结果 `c9577ea5` 保在 `refs/role-results/pm15-vless-node-reuse-2121/worker`；只是必要原件保全，不是第二产品分支。精确exact-head双轴review、同一[PR2122](https://github.com/wcyws/xui/pull/2122) merge、[Issue2121](https://github.com/wcyws/xui/issues/2121)、Worker业务验收/归档与精确树回收事实落原Issue/消息箱；PM自身assigned树/唯一分支及原DB-key/材料留Supervisor准确收口。#2119及全部旧accepted证明只按未变版/原PATH_MAP复用，没有重跑或重写历史。精确结果由 PM 实际完成后原位填写。
