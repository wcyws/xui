# 普通 VLESS 单出站模板 #2119

## 目标、正式身份与交付边界

管理员在正常 Templates 页面，从已保存的普通 VLESS RAW/XHTTP/WS/gRPC matching 出站建立、读取、显式更新和删除独立当前版本模板；明确目标、新 tag 和三条目标引用后，将当前快照实例化为完整独立出站。源后续 Save 不追随到模板，显式 Update 只更新定义，Update/Delete 不回写已有实例。原目标 Xray 控件独立 Edit/Save、同 DB-key 新 Controller PID/新 browser profile 实际控件回读、完整十二字段 Compile 和显式入站 ID 路由必须闭合。

唯一产品 [Issue #2119](https://github.com/wcyws/xui/issues/2119)，branch `codex/pm15-vless-outbound-templates-2119`，初始基线 `8711f7ee9eacb4d122aded4a0c50b8991f516306`。唯一 integrating `PM15-2119` 直属稳定 `SUPERVISOR`；assigned `/work/xui/.worktrees/pm15-vless-outbound-templates-2119`。主管[派前周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6257785807)及五原件在 `/work/xui/.local/supervisor-vless-outbound-templates-20261019/`，原包只读。

PM 独占本产品集成、返修、独立亲验、review/merge、current/catalog 及唯一正式 `WORKER-PM15-2119` 管理。Worker assigned `/work/xui/.worktrees/worker-pm15-vless-outbound-templates-2119`，用同一产品冻结提交的唯一 detached tree，不建第二产品 branch/Issue/PR、不用辅助 agent。默认 `gpt-6.1-sol/high`：现有 typed pure、模板 Tx、原表单和固定 provider 足以界定七文件有界接线；本题同时要求完整生产材料，按 DELIVERY 如需升档只在原 thread 下一 turn 记录具体原因。PM为`gpt-6.1-sol/max`、root自有HOME=/root/CODEX_HOME=/root/.codex、never/full；原Worker的capi执行成果已经delivered，由当前PM核已交结果收口，无需因账号迁移重做或唤醒。稳定Role/parent/assigned/唯一Issue与branch不变，旧失败与全部原证据保留。

能力 freeze/集成 checkpoint 用于纠偏，非审批，未被真实 gating 自动继续。整个能力、同 PR 文档、PM 亲验/review/merge、Worker 终态/验收与必要原件及精确树收清后才 PM delivered/自然 final。归档 pending 单独准确记录；PM 自身 tree/branch 留 Supervisor 收口。accepted 不恢复；unknown 仅核原 request/thread/turn/result，不重建。

## 本人启动与必读实际来源

唯一启动链：assigned `docs/README.md` → 完整 `docs/user/USER_REQUIREMENTS.md` → 适用完整 `docs/core/DELIVERY.md` → `docs/routes/PM_INDEX.md` → PM15 current。本任务是 Worker 路由，不能用本指派或旧回执代替本人读取适用 spec。`GITHUB.md` 及 `CODEX_ROLE_WORKFLOW.md` 按创建、通信、回执、收尾/验收章节完整读取；不通读历史聊天。

完整适用来源：PRODUCT 定义/P0/高级配置/中心 Save 与应用/身份/两层 A-B 与保全/内部 Relay/非目标/硬边界；CONFIG_FIELDS 传输安全、VLESS、独立下载及 Sockopt；ARCHITECTURE 总体/唯一生成/模板保存与依赖方向；PM15 README/PLAN/REFERENCE_NOTES、[#1988 完整单出站合同](outbound-templates.md)；[#1993 node](node-templates.md)、[#1995 NodeClone](node-clone.md)、[#1997 replace](node-template-replace.md) 完整受影响 gate/分支；[#2117](cross-node-vless-outbound-copy.md) 当前 carrier/三引用/已验边界与六模板 gate 的历史时点。

直接 provider/caller：templates `service/types/instantiate/inbound_template/node_template/instantiate_node/clone_node/copy_outbound`；原 pure `internal/xraymodel/outbound/create.go`、普通 Web reader `outboundVLESSUpstreamFields.ts`；HTTP templates decoder及 app/root 同 Service；TemplatesPage、types/rest 精确 validator、原 Xray Save；PM17 原 `Patch/GetTx/SaveTx/Frozen`；PM05 普通输入和 PM06 一层下载完整 provider；Template repository 当前同 Tx/readback。只读代码阅读不等于新产品验证。

catalog 本题 12 行 C08-F01/F02/F04/F10/F11、C02-F59/F60/F62/F63/F64、C29-F09、C13-F01 及 API_COMMANDS 六模板路由；CSV/MD 同文读一次并核同文。C08-F03/C02-F61、TemplateRepo C01-F40..44、Draft C10-F02/C01-F21/F22 等完整原合同只读复用。

PM 本人早期真实 thread `01a151cd-5c22-7730-af9c-be1282a6551a`、非空 turn `01a151cd-5cf7-7670-84f4-88e5ab7bf28c`、Sol/max/never/dangerFullAccess、自有环境、assigned branch/cwd/HEAD、cwd-filtered 持久列表和原版本已核并 status 回执。本人证据 `.local/vless-outbound-templates/startup/{receipt.json,read-versions.json,reference-read.json}`；原 metadata includeTurns=false/latest turn limit1，不全读 items/history。桌面 UI 列表未直接观察，持久列表命中实际 thread；早期未读 spec 缺项随后按本段补齐，不把早期回执当终验。

## 固定 Reference 与选择

本人核实际 checkout/HEAD/hash/适用完整函数，Worker 也须本人读取并记录版本/采用边界，不能冒用旧回执。共享 checkout 只读。

| Reference / 固定提交 / 实际函数 | 采用与不采用 |
|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada`；config-profile.service get/list/create/update/updateTransactional、repository create/findByUUID/update/getAll/getByUUID/includeInbounds/includeNodes | 配置定义与 Node/身份分开、明确持久查询；不采 finalJSON 源、sort/healing/cleanClients、live profile/cache 或更新后 startAllNodes/删除 stopNode。XUI 是独立保存快照，旧实例不联动。 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`；OutboundsTab175–285、inbound-clone.ts 全文 | 明确源/目标、append 与原编辑器；不采 JS JSON clone、rename/delete 传播、首出站重排、清身份/随机端口/默认 disabled/空配置 fallback。 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`；dialer.go GetHandler/redirect、splithttp/dialer.go 独立下载 socket/目标分支 | 精确目标 tag，下载保存引用独立于运行时 penetrate；本次没有新的 Core/网络证明。 |

## 普通单出站资格与完整快照

Template 原五字段 entity、3006 SQL 身份及 `xui-outbound-template/v1` 保持。Create version=1；显式 Update 同 type，version+1、记录本次保存源 Node/outbound ID、source draft_version/saved_at；当前 Get/List 从持久 current 读取，Delete 只删定义。源后续变更不追随；Instantiate 只读当前 template payload，不重读 source；source==target 合法。模板版本、源 Draft version 和目标 Draft version 是三个独立值。

资格与当前普通 reader/pure matching 相同：protocol=vless，typed ServiceUUID 为空；transport Kind raw/xhttp/ws/grpc 且对应 typed 指针非 nil（空 `{}` 合法）；security none，或 tls/reality 且对应指针非 nil。id 缺失/null/空串及 level nil/0 按原 typed 保存语义保留，不能用 Compile/认证 validator 拒绝未完成普通输入。非空 internal ServiceUUID、dual、非 string ServiceUUID、未知或不 matching transport/security 拒绝。非 string ServiceUUID 原 typed decoder 失败，不新增归一化。

原 Freedom/Blackhole/Socks/HTTP/HY2/WG 六资格及完整 inactive arms 保持。`supported(protocol)` 保原六；不得全局加 VLESS。单出站 `snapshotFrom/readSnapshot` 的普通 shape 判定由 [#2121](vless-node-reuse.md#资格完整配置与版本)复用于 node 模板/NodeClone 的整份资格，仍排除 internal/dual/坏 matching；#2119 原交付时 node 为两 inbound/六 outbound 的历史事实与首次原件保持，当前增量不改原 single-outbound 行为。

快照包含完整 typed Outbound：所有 protocol arms、neutral RawMessage/ProtocolConfig/UIOnlyFields、普通 id/level presence、transport/security 所有 stored fields、Sockopt/HappyEyeballs/CustomSockopt/XMUX/Mux/final_mask、一层 DownloadSettings 与 TLS/Reality/证书等 carrier。nil/false/zero/顺序/大整数按实际保存 typed normalization 保持。原 C13-F01 深副本不改；不投影到仅连接六字段、不使用普通 JS JSON clone、不重建 opaque JSON。

## 同一次事务、三引用与目标保全

原一个 `WithTx` 链：TemplateRepo.GetTx(current) → target Draft.GetTx → 原保留 ID/tag 集合与显式映射 → C13-F01 → copyDraftTx 的原 Patch(full Outbounds append1) → SaveTx/readback → commit。无目标初始化、第二事务、缓存、旁路写或新真相源；outbound成功结果精确原四字段 `template_id / template_version / outbound_id / draft`，置于原成功envelope。`draft`是实际保存目标，目标NodeID/tag从其Document读取，不新增flat target_node_id/outbound_tag；源Draft version、template_version与目标Draft version分别核。inbound/node结果保持原互斥arm，REST exact validator不放宽。失败零业务结果、无 data、原 cause/code/request_id 与整个 Tx rollback 保持。

三条保存非空引用分别要求独立明确的目标 outbound ID：dependency_outbound_id、common Sockopt.DialerProxy、one-level VLESS.DownloadSettings.Sockopt.DialerProxy。dependency 写精确目标 ID；两个 dialer 均在同一 Tx 从该目标 Document 按唯一 ID 取非空且唯一 tag，不能用源 tag 或事务外 reader。三者可不同，分别选择，不能默认第一个目标或共同复用一个输入。保存源为空时对应输入必须为空，不能创建原不存在的 download/sockopt；一层下载规则也适用于旧六的 inactive VLESS arm。target dangling 引用保持、不修复。

新 ID 沿原 outbound-N first-free，保留现有 outbound IDs 与 dependency/inbound default IDs。新 tag 沿原保留现有 outbound tags、inbound/outbound common dialers，同时保留所有 outbound 一层 download sockopt 的非空 tag，包括旧六 inactive 和 dangling；不递归 opaque 深层扫描。显式冲突失败。

只 append 一份独立配置，只允许相应 target Draft 的 document/draft_version/updated_at 三列且 version+1；原 Inbounds/Core/RawPatch、旧 Outbounds 值/顺序、源/其它 Node/模板/旧实例/身份Binding/非零独立 A-B/水位/历史/Task/revision/applied/key 全保留。原 Compile Normalize/sort、显式 ID route 与隐式默认行为不改，不增加默认 Freedom 集合意图。

## 原 HTTP wire 与安全 view

六原模板 REST 路由/root/成功 envelope 不变。outbound instantiate 原四 required non-null string `target_node_id`、`tag`、`dependency_outbound_id`、`dialer_proxy_outbound_id` 保持，只增加 optional string `download_dialer_proxy_outbound_id`。只有新字段 omission 视为 empty；source 非空而 omission/empty -> INVALID_ARGUMENT；source 空而非空 -> INVALID_ARGUMENT；显式 null -> INVALID_ARGUMENT；非 string -> API_BAD_JSON。未知 key 先于 typed decode 保持原错误；inbound/node arm 拒绝新字段（包括 null），不接受 `type:"outbound"` alias。没有新增参数化默认值。

outbound TemplateView protocol 增普通 vless，references 增 required boolean `download_dialer_proxy_required`（false 必输出），保持 dependency_required/dialer_proxy_required。inbound references 仍只有原 dialer bool；node 仍原无 protocol/references 的十字段 view。REST validator 精确区分各 arm，不放宽 top/source/reference 键数或接受 payload/document/secret。outbound/inbound top 原十一字段；outbound source 原四字段、references 精确三字段。

environment 仅原 named whitelist 的普通 parent/download 地址、端口、interface、TLS/Reality serverName、TLS certificateFile/keyFile 提示；不暴露 id、service_uuid、auth/password/privateKey、headers、opaque、payload。原 URL 敏感值含 `://` 或 `@?#` 使用原 hidden 提示。普通 parent 名称沿原 Upstream address/port、Sockopt interface、TLS serverName、Certificate N certificateFile/keyFile，Reality serverName；download 用 Download address/port、Download Sockopt interface、Download TLS/Reality serverName、Download Certificate N certificateFile/keyFile。安全提示不是复制投影，完整秘密仍只在持久快照与原目标编辑器。

## TemplatesPage 与原控件

保存源过滤复用当前普通 Web reader shape，不单独以 id/level/Compile 完整性 gate；保留原六。新增第三个独立 download 目标 select，三映射初始均 blank，仅 required reference 显示/要求输入。沿原 token/generation 清旧 pending/results 与 late response；source/target/template/type/API/reload/cancel/edit/update 边界分别清旧 mapping，不能残留前一模板/目标的 download ID。原失败留 inputs、显示实际 code/request_id；disabled 不是 UI 错误显示，direct HTTP 拒绝单独取证。

成功只显示原摘要及 target link，不自动跳转、不做 local override、不新增身份/Compile/Push。原 Xray 表单、本地 edits、原 Save 与 Compile(saved only)、Inbound Basic ID route 全保持。四实例的六连接字段及代表 matching/security/advanced/download 必须从真实原控件读值；不能用 HTTP/JSON 假称控件回读。

## 精确单写者与允许路径

Worker 产品只七文件：

1. internal/controller/templates/service.go
2. internal/controller/templates/types.go
3. internal/controller/templates/instantiate.go
4. internal/controller/httpapi/templates/templates.go
5. web/src/api/types.ts
6. web/src/api/restApiClient.ts
7. web/src/pages/TemplatesPage.tsx

必要定向测试只六文件：`internal/controller/templates/vless_template_test.go`（新，仅本题）、`internal/controller/httpapi/templates/templates_test.go`、`internal/controller/app/outbound_template_integration_test.go`、`web/src/api/templates.test.ts`、`web/src/pages/TemplatesPage.test.tsx`、`web/tests/restApiClient.contract.test.mjs`。原 node_template/Clone tests 只读运行；pure/Copy/Draft/store/router/root/builder/compiler/其它表单/NodeClone/模板分支/schema/migration/package/lockfile 不改。漏路径先交 PM 具体反证，由 PM→Supervisor 窄补授，不能顺带扩目标。

Worker tracked 文档仅本文件「Worker 实施与交付证据」节；PM 单写其余合同/亲验段及 necessary current：PM15 README/PLAN/REFERENCE_NOTES、旧 outbound-templates/cross-node-vless-outbound-copy（仅历史时点/当前指针）；PM05 README（C13 caller）、PM16 README/PLAN/WEB；core STATUS/ARCHITECTURE/DELIVERY_STAGES（仅 Template/Copy/Export 能力行）；catalog API_COMMANDS 六路由与本题 12 行 CSV/MD 八字段 input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract。其他字段/行、owner/points/calls/called_by/edges/Function 数量不变。

共享原包/checkout/全部历史 refs/trees/c002/PM17/old-stack、#2117/#2115/#2113/#2111/#2109/#2107/null-r2/旧失败/六Sockopt证明只读保全。仅本任务 allowlist 和本人 ignored source/build/runtime 可写；不改治理/memory，不做全局 prune。业务/fallback/兼容代码删除前按用户要求由 PM→Supervisor 请求确认；普通必要新增接线不虚构审批。用户最短路径、不加无需求抽象/配置/兜底持续适用。

## 派前 PM 独立封存

PM 在 Worker 派前从完整 spec/未改动 struct/renderer 独立选 Juniper/Marigold/Opal/Saffron/Larch，不从 actual、新 helper、Worker input 倒填 expected。source `.local/vless-outbound-templates/author-pm-oracle.py`；方法只读复用 #2117 原作者组装模式 `/work/xui/.local/vless-cross-node-copy/2117/pm-origin/author-pm-oracle.py`，本题新字面量及 current 转换由 PM 独立编写。

sealed `.local/vless-outbound-templates/pm-oracle-v1/` 含独立 input、12 个完整 Document（source/target/other baseline、四实例、source Save、stale/current 两实例、target edit、route）、9 个完整十二字段 Compile literal、5 个完整 snapshot Outbounds、安全 metadata literal、既有独立模板 payload、dynamic-rules.json 与 seal.json。新 DB path `.local/vless-outbound-templates/pm-env-v1/controller.sqlite3` 在封存时不存在；本人新 key 只保 private 文件/hash，不进入 Git/报告明文。没有预置本题成功模板或实例；既有保全模板作为准备前提明确在 input 独立列出。

派前动态规则仅系统 template ID（首 Create 32-hex，与本行/Get/List/Update/Instantiate/Delete 对应且互异）、数据库 UTC 操作时间（wire 与 DB、source 保存时点精确对应；Update 不改 created_at）、原非空 request_id。配置 key/type/value/order/大整数/presence/reference 全 literal，不以动态字段名义跳过。源 Draft 从2 Save到3，模板从1 Update到2；目标 baseline2、四实例3/4/5/6、stale7、current-v2 8、独立 Edit9、显式 route10。source Save 后 stale 仍旧地址；Update后 current-v2 新地址，原实例保持；Delete仅删本定义。

封存后只校验 hashes/完整结构/前置 DB 尚不存在，不运行新产品。真实预期错误保留原 seal/source/失败，凭具体未变 provider 反证作最小新版本，不能覆盖原件。本人的第一次正常生产运行在独立审 Worker 全 source/input/assertion/spec/final diff 后使用该新 DB-key。

派前 source SHA256 `2b3ec44288d9b01686dd53514c40f2050b029f1ba37c1232b7e2280c6d937af6`，seal SHA256 `fed0ef86529c47f99487b443637b1d41c3015b99107af2eb05b79432e71942d4`，seal 内30份文件逐项hash已核；完整配置预期未据运行修订。

## Worker 随交材料与最小正常生产证明

必须交可参数化 repo/input/oracle/run 的真实生产材料，放自己 assigned `.local/vless-outbound-templates/`，包括完整 source、独立不同 input/oracle、pre-run seal/hash、实际命令、原失败及最终结果。先自选与上述 PM 不同的全部身份/端点/代表字段，再封存自己的 complete Documents/full12/current规则。优先复用只读 `tools/outbound-templates-proof/{prepare.go,run.mjs}` 模板动作及 `/work/xui/.local/vless-cross-node-copy/2117/PATH_MAP.md` 的 prepare/full schema snapshot/控件/新 PID-profile 方法；不改旧包/旧 DB-key，不另建生产实验室/假 provider/长期调度。runner 接受本任务 input 的四 targets/三 maps/source_edit/versioning/instance_edit/route/phase_versions/preserved_template/dynamic规则；PM sealed expected 只读，不能用 actual 生成预期。

必须先让自己的不同输入在正常新 Controller/SQLite/embedded SPA 跑通。缺主要参数化材料由原未 accepted Worker 返修；不先 accepted 再让 PM 长期自行补证明。Worker 证据完整列真实调用、控件/HTTP分别、运行命令与结果，不把 build/资格测试当整个能力完成。

最小关键链：

1. 正常 Templates 四 matching source 各 Create/List/Get/实例化，rich XHTTP 含 complete advanced/download、三不同目标 ID。比较持久 template payload 与完整 typed snapshot；目标完整 Document/source本地未保存 marker/旧值保全。未完成普通 id/level、internal/badmatching、原六/node gate 用 focused tests，不重跑旧全字段生产矩阵。
2. rich source 原 Xray 控件显式修改/Save；Get current未改变，再实例化 stale 仍 v1。原 Templates 显式 Update version2/sourceVersion3 后再实例化 current-v2；旧实例/其他模板不变。Delete definition，Get/List不再有该定义，全部实例仍完整。模板/源/目标 version 分别核，source同Node用定向服务测试。
3. 原目标实际控件回读四实例六连接及代表 transport/security/advanced/download；代表实例独立编辑，未 Save Compile仍旧结果，再原 Save；Inbound Basic明确 current-v2 outbound ID再 Save。正常退出 Controller/browser，新 Controller PID/全新 browser profile使用同 DB-key，实际控件回读本题所有关键字段，逐 key/type/value/order/json/大整数比较 full12 与 sealed literal、显式 ID route 指向准确新 tag。
4. 缺 download mapping 的实际 disabled 状态及 direct HTTP 拒绝分别取证；direct HTTP 无效目标；实际 UI inactive/dangling download reserved tag 冲突、输入/code/request_id；真实 target UPDATE 后 SQL trigger造成原 readback失败，500/原 cause/request_id、全 Tx rollback/零结果/inputs 保持。原四 required/null、新optional/null/nonstring、unknown、inbound/node arm、旧六inactive一层下载/空映射不造对象，以 focused tests补足，不扩错误穷举。
5. 当前全 sqlite_master schema/每表每列每行/BLOB逐阶段 snapshot；准备与 GET独立初始化分别记录。Create仅新 templates行；Update仅本定义name/payload/updated_at；Delete仅本定义；实例化和显式 Save仅相应Draft三列+1，GET/Compile/启停其他零写。保留既有模板/实例、Node/ClientBinding/非零独立 A-B usage/quota/watermark/history/revision/applied/Tasks/key。原 polling 保留；隔离原无效private key解析在联网前失败，sentinel实际0连接；正常进程退出与端口释放取实际结果。准备中的historical revision/applied仅保全前提，不构成新 Push/applied声明。

focused Go templates/HTTP/app、REST/Page、TypeScript及正常 embedded build通过即收；不扩 Core/网络/VM/SSH/Push/applied、node模板/NodeClone/Binding覆盖/Relay/defaultFreedom或所有旧字段矩阵。

## 通信与交付顺序

入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`，当前PM自有socket `/root/.codex/app-server-control/app-server-control.sock`，原Worker服务由已登记thread映射保持，RPC用项目venv。Worker Role `WORKER-PM15-2119`、parent `PM15-2119`；只向原直接 PM 回执/报告。本人 startup 尽早写自己的允许证据，核非空真实 thread/turn/config/cwd-filtered列表/独占树/冻结合同与缺项，随后 status；缺项如实列后继续独立可做工作。

PM 先提交推送完整合同/必要README-current与实际 independent seal，再 `worktree add --detach` 分配包含冻结合同的同产品提交，通过一次 role-mailbox create 保存唯一 request/result，完整非空启动 prompt。Worker交一个提交链及本文件自己的证据节，PM读全源/审全diff、亲跑 sealed新DB-key、必要返修给原未accepted Worker，完成同PR current/catalog与exact-head review/merge。

PM 对自然 completed/error=null、无在途/队列、交付消息及实际产品分别核验；验收/archive、必要 source/input/oracle/raw/失败/实际命令 hash 映射后回收自己获授权的 Worker 精确干净tree，不触碰历史/别人资源。归档pending按原工具原ID独立列，自己的tree/branch/DB-key与证据留Supervisor。

## Worker 实施与交付证据

本人 `WORKER-PM15-2119`，直属 `PM15-2119`，原 thread `01a15211-5da0-7fe1-9ea1-c63c303e4edc`；同thread恢复 turn `01a1524c-580c-72a1-8f31-70d0cd14da78` actual `gpt-6.1-sol/high`，capi HOME/CODEX_HOME、never/full与assigned detached树已fresh核。原rateLimitExceeded失败保留，不重建Role/branch/tree/PR。唯一启动链/完整冻结与直接provider、Reference按版本实读；原响应纠正e6de2dd5复用，PM current源 `3ed1b26aced4f34d2999da8f1401e6866de194e7` 安全cherry-pick为 `a39a03bfe3b2533d71450f9240226efa762e5ad2`，适用六API/12catalog/current变化读后回执。CSV本树534数据行，12行变化/其余522逐字段保持，owner/calls/kind-points未变。实际metadata includeTurns=false/latest1/cwd-filtered列表、读取/hash/Reference采用与拒绝在本人 `.local/vless-outbound-templates/startup/`；桌面sidebar未直接观察，持久列表命中原thread。未修改PM单写current/catalog/其他合同节。

本提交只七产品、六定向tests及本节：单outbound snapshot/read采用ordinary matching独立gate，shared supported/nodeProtocols/整份模板/NodeClone仍六；原current CRUD与完整typed快照，单Tx三独立目标ID/两精确tag、一层inactive/dangling下载保留；新增optional下载wire/安全view精确三bool，原四成功结果不变。Templates复用成熟ordinary reader与原token，新第三独立blank select随原source/target/template/type/reload/cancel边界清空；新增组件路径实际证明{}与未完成id可Create、internal/badmatching过滤、三不同ID/required/清旧mapping/迟到实例结果隔离。pure/Copy/store/root/compiler/其他控件/schema/package/lockfiles未改，无业务fallback删除。

完整可参数化repo/input/oracle/run生产包与具体命令/原失败/断言说明在本人 `.local/vless-outbound-templates/README.md`；完整source为 `materials/{prepare.go,audit.py,controls.py,run.py,test-web.mjs}`，原source-method/逐文件hash与final tracked快照在 `source-method.json`、`tracked-source-hashes.json`、`delivery-source/`、`delivery-manifest.json`。只读复用原#2117独立author/正常prepare/fullschema/控件/newPID-profile方法及原tools/outbound-templates-proof动作，不改旧包。本人全部身份/端点/代表字段独立为Aster/Basil/Cedar/Dahlia/Elm；v1作者在产品修改前独立写完整literal，其provenance封存失败原件保留；v2修路径及安全metadata后封存在第一版产品修改后、第一次production前（2026-10-19T03:29:37.570639Z），继承的PM/#2111/nine-seven/before edits文字不准确，另用 `author-provenance-correction.json` 如实纠正，未改其sealed source/seal。v3修正文案并用不同fresh DB-key、同独立配置literal重跑；12完整Document/9full12/5完整snapshot与input/safe metadata/dynamic共29文件，seal SHA256 `45fac221894c3aa8291e8bcece559d7754800f50472299a54d96110679f7ba37`。v2 seal `adcae6eb42bd21b5c690fa2ab756e1d12a21daefb6b2f840f99764bff557b3ad` 原样保留。runner接受PMsealed phase命名/keys/动态规则/既有template，`pm-schema-readonly-check.json`只读核PM30文件/原seal；本人未读PM key、未跑PM DB、未生成/修改PM expected。

本人的不同正常production `run-v3/` 完整通过（原命令见README与commands.json）：四原Templates Create/Get/List/实例，rich三不同目标ID，完整typed payload/安全metadata与whole Document；source未保存marker跨四Create/实例保持，原Reload显式丢弃marker后另行原控件Edit/Submit/Save到source3，v1.saved_at仍精确原source2时点。stale实例旧值、显式Update template2/source3后current-v2新值、Delete只定义/旧实例保持；template name/type/schema/protocol/source/version及created_at不变/updated_at推进、每个Get/List安全view精确对应已核。原target实际四matching/六连接与代表security/advanced/download控件读值、独立Edit未Save Compile旧值、原Save、原InboundBasic显式outbound-8 ID路由；sameDB-key新Controller/newbrowserprofile六实例原控件完整回读及完整十二字段literal比较闭合。原schema/每表列行/BLOB逐阶段比较：46对象/22表/49最终行/7BLOB，六实例和三显式Save仅相应Draft三列+1、CRUD仅本定义允许列，既有模板/其他Node/Binding/非零独立A-B/水位history/revision/applied/Task/key保全。准备与后续GET初始化分别取证。

失败分别实测：缺下载mapping实际disabled与另行directHTTP400、无效target directHTTP404；真实UI inactive/dangling下载tag409及真实target UPDATE后trigger使原readback失败500，inputs/code/request_id保持，整份schema/行/BLOB Tx rollback零result；trigger装卸单独记录。原polling未改，实际原provider/log证明invalidprivatekey在dialRaw前ParsePrivateKey失败、sentinel0连接。实际Controller PID `1596878→1597178` 两次正常exit0，原profile各独立，HTTP40687实际rebind/sentinel端口释放、key hash保持见 `run-v3/{result,cleanup,polling-isolation}.json` 与原HTTP/control/trace/fullschema原件。本结果仅中心保存/Compile/原消费者与状态保全，不新增Core/网络/SSH/Push/applied声明。

验证：templates与HTTP两完整Go包通过，app本题/outbound/node/Clone定向通过；四Page exports、REST exact-view/optional省略与明确wire/原inbound-node、TypeScript与正常embedded生产build通过，diff-check通过。日志分别 `checks/{go-full-boundary,go-app-final,page-v5,rest-final-v2,typecheck-final-v2}.log` 与 `run-v3/production-build.log`。最终七产品与成功run的source manifest完全同hash；之后只补REST测试及其runner格式且重验通过。原宽Go迁移旧期待15/现22失败、v1作者路径失败、最初Page import及test输入Kind/button literal错误、production-v2缺Chromium1208及cleanup/key都保原件。只安装本人ignored Playwright runtime修运行前提，未动原package/polling/旧矩阵。

Worker实现与自己的完整production证明已交；PM审全部source/assertions/finaldiff、用派前不同sealed新DB-key首次亲跑、唯一PR/review/merge与验收/资源收口仍归PM，本文不宣称PM产品验收。

## PM 独立验收与交付

原PM已完整审核适用spec、真实provider/consumer、七产品/六测试final diff及Worker全部source/input/assertion，唯一产品提交04ebd61f集成为0f4bbada。材料1837仅修snapshot文件名解析：精确五snapshot，run.py为afe46e56，其外AST与原运行源码一致，原失败、source与输入/seal均保留。普通单出站gate与reader/pure一致；shared supported/nodeProtocols、整份模板/NodeClone、pure/Copy/store/router/compiler及其它控件无改。outbound结果严格template_id/template_version/outbound_id/draft，非flat target/tag；三引用同Tx和原Patch append1/SaveTx/readback闭合，无业务fallback删除。

原首次独立正常生产于2026-10-19 06:21 UTC完成PASS：本人派前Juniper/Marigold/Opal/Saffron/Larch、12完整Document/9份full12 literal/5snapshot及安全metadata/current规则共30文件，作者source 2b3ec442、seal fed0ef86与派前相同、expected零修订。以原pm-env-v1新DB/key运行，正常Templates四matching Create/Get/List/实例化；rich三不同目标ID。source原控件Save从2到3后template-v1及stale仍旧值；显式Update template-v2后新实例为新值、旧实例保持，Delete只删定义。目标六实例依序到版本8；独立原控件Edit未Save时Compile旧值，再Save至9；Inbound Basic明确outbound-8后Save至10。版本/原保存时间分别核，不读source重造实例。

同DB-key新Controller PID及全新browser profile已从六实例原控件回读四matching/六连接及rich security/advanced/download，完整Document和10次完整十二字段Compile逐key/type/value/order/整数/json与9份原literal比较通过，显式入站ID路由指向准确新tag。缺下载映射的disabled状态与directHTTP400分别记录；无效目标directHTTP404；真实UI inactive/dangling下载tag409、真实target UPDATE后readback触发500均保inputs/code/request_id，失败无data、全Tx rollback。全46schema/22表49行7BLOB及其它Node/模板/实例/身份Binding/非零独立A-B/水位history/revision/applied/Task/key保持；准备与GET独立初始化分列。两个原Controller PID1609188/1610558正常exit0，59829端口释放、sentinel0连接/key hash保持；原polling未改，无新Core/网络/Push/applied证明。

原正常结果/实际命令/源码映射只取assigned `.local/vless-outbound-templates/pm-run-v1/{commands,source-manifest,material-manifest,result,cleanup,polling-isolation}.json`、`pm-first-production-audit.json`及原HTTP/控件/完整schema材料；派前source/seal在`author-pm-oracle.py`和`pm-oracle-v1/`。原templates/HTTP完整Go包、app模板/inbound/node/Clone定向、Page/REST及正常embedded build均通过，日志保留。Worker自己的run-v3是随交结果，不替代这次PM亲验。

root唯一继任thread01a1536d-e1e1-7792-9584-267bb7563767已沿原pm-successor-result完成换绑，最近Sol/max/never/full及root自有环境、assigned分支实际核验，旧PM归档complete。继任完整读原交回与首次audit/result/cleanup，对完整spec/最终调用链/current及12行catalog八字段核语义；核30封存文件、作者/材料/产品与原成功run及六控件hash、原DB/WAL/SHM/key均一致，按未变版本复用原PM首次亲验。早期pre-run review的pending/DB不存在仅属运行前；恢复时错误前置断言在copy/run前失败的原件`root-handoff-evidence/resumed-preflight-assertion.json`保持，不删DB/重建key/倒填预期或重跑已验阶段。

四字段响应窄纠正f35b91a8/Worker实际e6de2dd5已闭合，原source/seal未改；旧ack/not_sent材料指令按原真实回执保留，不重发。必要current/catalog与产品同唯一PR，精确head review/merge、Worker1837/1838验收archive及原source/input/失败/DB-key/命令/结果的保全映射与精确树资源事实以[Issue #2119](https://github.com/wcyws/xui/issues/2119)和原消息箱最终回执为准，不以启动、产品commit或本段预写未来完成。PM自身tree/branch及原DB-key由Supervisor最终核用途收口；旧accepted与所有指定refs/trees/原失败保持。
