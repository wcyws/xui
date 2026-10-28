# HY2/TLS 单 UDP Sudoku native 完整能力 #2211 / Worker #2212

唯一 integrating PM 为 capi `PM15-2211`，直属稳定 `SUPERVISOR`；唯一正式 Worker `W15-2212`/[#2212](https://github.com/wcyws/xui/issues/2212) 只由 PM 创建、联系和验收。能力来源 [#1403](https://github.com/wcyws/xui/issues/1403)，tracking [#2211](https://github.com/wcyws/xui/issues/2211)。没有辅助 agent 或常驻 Reviewer。PM 的实际身份、启动核验和后续精确版本以本题 Issue/消息箱及本文件记录为准。

## 能力目标与本任区间

正常已有合法 HY2/TLS 入站，通过原 FinalMask 控件保存单 UDP Sudoku 的完整有效设置，同 DB-key 新 Controller/browser 重开回读、Compile、显式 Push/真实 applied Task；正常 Clients 从所选来源下载原 Xray native Blob，固定官方 Core 直接消费并取得真实双向载荷。完整能力还包括 PM 不同输入独立亲验、唯一产品 PR/merge、领域及授权 catalog、Worker/资源收口，不能以 helper、Core config-test 或 PR 代替。

PM 原创建请求与 assignment 的三字段已在首业务动作前核对：scope 为冻结完整能力/同源格式与资格/精确路径/Worker材料/PM不同输入，先核固定 Core 两侧接缝，管理唯一 Worker 实现与正常完整集成并审首证据；end_condition 为首次真实完整正常集成 checkpoint 与剩余独立验收/收口交清时复议或更早安全交回；review_triggers 为格式/资格/source 反证、Core 两侧语义不符、合同/材料明显增长、多轮返修、路径/单写者/授权依赖冲突及上下文负担/理解偏移。扩终验段须直属 SUP 明确决定，不自动跨第二能力。

Worker 本任 scope 为本人取得冻结版本、实读 spec/直接依赖/Reference，完成一个内聚的 native 实现、原消费者接线核对及最小可运行材料，取得首完整正常集成并交回全部原件；end_condition 为完整结果提交及首正常集成证据交回 PM，或更早安全返回；review_triggers 同上，另含实现或证明组织开始超出下列必要路径。默认 `gpt-6.1-sol/high`、never/full：真实 provider、固定 Core 接缝和成熟正常链已核，有界适配用默认；没有升档或另起 daemon 的当前依据。Worker 到界给 PM 具体三依据，不擅扩段。

本次到界复核：原 assignment/create 三字段、owner 与授权未变，Worker 首正常 r4 已交，PM 已亲审原件并纳入冻结提交。只续完本段纳入/回归/首 checkpoint 交清，三依据为：连续性收益是把已亲审的薄消费分支、原控件/来源/Blob 证据与 exact commit 一并交清；可靠依据是原请求、现行 d5d5e202、未改封存输入、r1/r2 失败与 r3/r4 证明边界、独立断言/源码 hash 和真实 Role 终态，不混入 #2208；明确失效点就是首 checkpoint 交清，反证或控制冲突更早结束。该执行链现已停稳，Willow 下一段没有未完写入或运行链必须由本任接住，缺少扩段的连续性收益，故决定按 [DELIVERY](../../../core/DELIVERY.md#role-的防漂移与交接) 同任务交接，由直属 SUP 安排唯一 PM 继任；整体目标与允许路径不变。

## 工作树、版本、读取与权限

PM assigned `/work/xui/.worktrees/pm15-hy2-sudoku-native-2211`，唯一产品 branch `codex/pm15-hy2-sudoku-native-2211`，原基线 `a8d392ae5f24d791ba44f1028b979b8dc8537567`。Worker 新 assigned `/work/xui/.worktrees/w15-hy2-sudoku-native-2212`，detached 于本合同和 PM15 current 的同一冻结提交；具体 SHA 在 #2211/#2212 和原 create 请求中发布。Worker 首状态核原三字段、实际 cwd/detached/HEAD/allowlist、自有 capi HOME/CODEX_HOME/auth、原 daemon/CLI 0.165.0、sol/high never/full、独立持久非空 turn/cwd 列表及 parent `PM15-2211`，区分已核/未核；随后给实际 fetch/read/integrate 版本回执。不得自行换 cwd、用 accepted 树、降级或另起 daemon。

从 assigned `docs/README.md` 走唯一启动链、Worker route、本题任务及 PM15 current。完整适用正文为 PRODUCT 产品/部署/P0/身份/Save-Apply/B-A/TLS/硬边界，CONFIG_FIELDS C16.2/9.1/相关9.2，ARCHITECTURE 本题静态导出/唯一生成/依赖方向，PM15 [static-links](static-links.md#真provider与source) 的 source/身份/资格/URI/错误/页面、[xray-client-json](xray-client-json.md) 的 wire/映射/TLS、[all-clients-export](all-clients-export.md) 的完整组合/页面，以及 PM12 [hostname-binding](../../PM12/workers/hostname-binding.md) 的同 Frozen.Draft+Compiled/显式端点。新 native 增量只由本任务冻结，原 URI 矩阵不据此放宽。GITHUB/WORKFLOW 取实际创建、通信、交付及 Git 操作；交接触发再完整取适用交接节，不递归旧历史。

Worker 写路径仅以下必要子集，未受影响文件不改：

- `internal/controller/export/xray_client.go`、`xray_client_test.go`、`hysteria2_native.go`、`hysteria2_native_test.go`、`static_integration_test.go`、必要新 `hysteria2_sudoku_native.go`/`hysteria2_sudoku_native_test.go`；`hysteria2.go` 只必要共用读取，不放宽 raw/Base64。
- 仅本题必要测试：`internal/controller/export/all_clients_test.go`、`internal/controller/httpapi/export/static_test.go`/`all_clients_test.go`、`internal/controller/app/node_probe_production_test.go`。HTTP/root/telemetry 生产代码只读。
- `web/src/features/export/SubscriptionExportDialog.tsx`/`.test.tsx`、`AllClientsExportDialog.tsx`/`.test.tsx`，仅 native 说明、原状态/同 Blob 接续，不加 API/format/page。原 FinalMask 编辑器及其他 Web 生产代码只读。
- 新 `tools/hy2-sudoku-proof/` 最小可运行材料；assigned `.local/hy2-sudoku-native/` 新私人材料。原 `tools/hy2-gecko-proof/`、`tools/static-links-proof/` 只读理解复用，不改旧材料或消费旧私料。Worker 仅可在本任务末尾署名更新实读、实现、材料/结果和交回事实，不改 PM 冻结正文。

PM 单写本题 README/PLAN/REFERENCE_NOTES、原三导出任务的当前格式/准确证明边界，以及 assignment 逐字段授权的必要 PM16/PM09/current/ARCHITECTURE/catalog/API/reference_manifest，全部同产品 PR。Worker 报精确缺口，不改这些文件或永久 owner。不得改 PRODUCT/CONFIG_FIELDS/DELIVERY/WORKFLOW/GITHUB、go.mod/依赖、migrations、Compiler/身份账本/Node/Deployments 生产代码或其他能力。额外直接路径须带代码证据走 Worker→PM→SUP；普通技术自行择优。删除业务/兼容/fallback 仍须用户现行确认，未获授权不先删。

## 真实 provider、格式与完整值

原 F09 `ExportStatic` 先 validation，再原 F01 一次准备私有 `PreparedEndpoint`，F06 只消费同次所选 final/member/Selection，F08 同 artifact passthrough；F07 每 Client 原 F09 一次并组合其原 UTF8 文件。原 HTTP `/subscriptions/export`、`/subscriptions/export/all-clients`、app root 和两个正常 Clients Dialog 继续原链，不另读源/Compile/身份、不新增 renderer truth 或 cache。直接复用 `hysteria2Query`/TLS、既有 GECKO 的格式分离方式及 `encodeXrayClient`；无需新通用导出框架。

只新增合法 HY2/version 2、Hysteria transport/version 2、TLS、恰一个 UDP `sudoku` 的 native 表达，TCP mask、第二 UDP、非空 quicParams/其他无法表达握手要求继续精准 unsupported。成功 row 保 exportable、URI=null，并带 `standard_uri_unavailable` 的 `compiled.inbounds[i].streamSettings.finalmask.udp[0].type` path，artifact 为原 `xui-xray-client.json`/`application/json`/UTF8 两空格 JSON 加一个 LF。raw/Base64 对 Sudoku 仍 unsupported_parameter/null，原 `...udp[0].type` 拒绝 path 保持；原 VLESS/标准 HY2/GECKO 输出保持。

native 完整对象仍为一个 `socks` inbound：127.0.0.1、显式 1..65535 port、noauth/UDP；一个 `proxy` outbound：protocol=hysteria，settings 的 version/address/port，hysteriaSettings 的 version/原完整 auth，TLS 的显式 serverName/h3/可选原叶 pin，以及单 UDP Sudoku 原 settings。不输出服务器证书/key/masquerade，不带额外 routing/direct/block/DNS/mux/stats/template，不猜 Node.Host 或 listen 为公开地址。native 精确 pin 与官方 URI 的 CA/SNI 规则按既有合同区分，不造 insecure 放行。

固定 Core 声明的完整字段如下，均从同次 final 原值保留，不只取 password：

| 字段 | 固定 Core 输入与实际消费 |
|---|---|
| `password`、`ascii` | JSON string（既有 decoder 的缺省/null 语义保持）；password 无 Salamander 四字节限制。ASCII lower/TrimSpace 后空、entropy、prefer_entropy 或 ascii、prefer_ascii；输出保原大小写/空白。 |
| `customTable`、`custom_table` | 原 string；canonical 非空优先，否则 alias。 |
| `customTables`、`custom_tables` | 原 string 列表/缺省/null；canonical 非空列表优先，否则 alias，有实际列表时优于单表；顺序、重复、空字符串及原拼写保留。 |
| `paddingMin`、`paddingMax`、`padding_min`、`padding_max` | 固定 uint32 JSON 语义，canonical 非零优先，否则 alias；0..4294967295 原值保留。Core 内部 cap100、max≥min 的修整不能写回。 |

settings 缺省/null/空对象取固定 Core 的真实默认语义，不以默认替换已有无效值。有效 entropy 模式只对实际生效的 custom pattern 按固定 `table.go` 校验：lower/TrimSpace/去 ASCII 空格、8 字符含 2x/2p/4v；忽略的 alias/单表及 prefer_ascii 未消费的 pattern 不新增业务限制，但 JSON 字段类型仍须被固定 decoder 接受。所有字段、alias 及未规范化原值保留；原 decoder 接受的缺省/null 不能被理论性校验误拒。未知/类型无效/实际模式或表无效/无法完整表达均给安全 `unsupported_parameter` 精确 settings/字段/下标 path，artifact=null，不删字段拼成功，不清 blocked。具体薄实现由 Worker 直接读源码自主决定，不引整个 Core/go.mod 或升级版本。

source=applied 只读 immutable revision，saved_draft 原一次 CompileFrozen 且标 unapplied；同次 Frozen.Draft 的入站 ID/advertised_address/TLS.ServerName 配该 Frozen.Compiled 的历史 final/member，不能用当前 Draft/GlobalClient 改写旧认证/stat。当前 GlobalClient 仅原 comparison，当前 Binding、B/A 与所属 Node runtime 的原限制保持；缺旧绑定不借新值。hostname_binding 和 manual 保原明确地址/SNI/公开 port/local SOCKS port；unknown 如实 unknown。F07 native URI=null 不阻止 ZIP，只依同次 artifact，内层原字节；任一选项 blocked/unsupported 全 ZIP=null，mandatory 零整体结果保 cause，无 partial。

## Reference 实读与首接缝

固定 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`/26.7.28：`infra/conf/transport_finalmask.go` 的 Sudoku声明/Build、Mask.Build、loader 及 `transport/internet/finalmask/sudoku/{config.go,conn_udp.go,table.go}` 的完整适用解析/双向构造。固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/sub/json_service.go` 完整 streamData/genHy。本人实读的固定/latest 原文件/hash/diff 在只读 `/work/xui/.local/supervisor-sudoku-native-20261028/reference/`，Worker 必须自己实读并署名采用/必要差异，不能借 PM/旧 Worker 回执。

当前 upstream HEAD Xray `1576e795632d101b3f0988064b3cf9fd7e136d2b` 与 3x-ui `c621ba9014a6aa21fd7c9ecf45655e44e24ebf13` 已 PM live 核；Sudoku声明/Build及 conn_udp/table不变，wrapper/innermost API 演进，不升级；3x-ui 新增 server-only filter 去除与 UDPHop 迁移，filter 不是 Sudoku。不移植全局 mask merge、服务器 masquerade、猜 listen 或整客户端默认系统。补充实际 Freedom allow 来源在 PM 本题私人 `pm/reference/freedom.go`，3x-ui dropServerOnlyFinalMasks 来源同目录。

PM 派前直接调用原 `advanced.RenderFinalMask`，基线 F06 真返回 unsupported/null；使用新固定官方发行包（ZIP SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`，实际 version 26.7.28@5ca6f4b7），两侧原 UDP settings 跑通真实 upload/echo reply，自定义表/alias/padding 原值和 3-byte password 保持，curl exit0。原错误 Freedom action 探针在 `pm/seam/` 被 config-test 拒绝且未启动 Core；仅修正为固定源码 allow 的新 `pm/seam-r2/` 有 result/core logs/原载荷与 cleanup，所有孩子已退出。该 seam 只核 Core/renderer 接缝，不证明正常 Save/重开/Push/Clients，也不算独立终验。

## 派前独立输入与最小随交材料

PM 已在创建 Worker 前独立署名完整输入及 native literals，未调用 exporter/被验 runner 反算预期，各含新 DB-key、完整合法 HY2 Document 的独立 protocol_config.version=2 与 transport version=2、明确 tag/身份/政策/端点/TLS、X/Y 自定义 Sudoku 及载荷。原件只在 PM assigned `.local/hy2-sudoku-native/pm/`，秘密不得进 tracked/GitHub；Worker 只读取得下列新 Acer 文件并复制/封存进自己的新任务目录，不接触 Willow 的 key 或运行环境。

| 用途 | 新原件与原 SHA256 |
|---|---|
| Worker Acer，33421..33426 | `worker-input/input-v1.json`：`7cec2821f627579508642a7a1a38c2a9da1515cf252d8ca622932eaf8df28f84`；`expected-v1.json`：`10ad170349a40cef6ad2990671d91df8edbc34c810dbc13468665fec0ed9f7d1` |
| PM 独立 Willow，33521..33526 | `independent/input-v1.json`：`4bb64f6910c174c881ac1da975c0f5d65723a72afba1454e2b65c8e8019ed6ba`；`expected-v1.json`：`1e4645c48af13c189d1ee71b66dfb8be6e4cc9f6434a921e56b872474af42595` |

两组名/ID/UUID/auth/stat、key、mask、source/SNI/手填端点、政策与载荷各不同；X 覆十个字段和原大小写/空白/重复，Y 覆另一有效模式与 alias；Willow 原 padding alias 大值验证不写回 cap。各 `seal-v1.json` 记录作者/来源/原 hash，只代表预期，不代表已运行。修订另建文件并保留失败与前提，禁止倒填、覆盖原件。

最小材料直接理解复用成熟只读 `tools/hy2-gecko-proof/{prepare.go,run.mjs,README.md}` 和其引用的 `tools/static-links-proof/` 所需函数，必要适配放新目录。可运行入口接收调用者的独立完整 INPUT/EXPECTED 和全新 run root，拒绝旧目录；不内置 PM 值或由 export response 生成 oracle。新证书/key 路径和叶 DER pin 仅按声明 token 在任何导出前解析；显式 loopback Freedom allow 只给真实 TCP marker；ZIP 第二临时 Client 先生成并封存不同 UUID/auth/stat，再走正常 Client/Binding/政策接口。所有初始真实依赖、命令、请求/响应、原文件/seal、成功失败、PID 与 cleanup 交齐；没有全 schema/全历史/安全攻防或额外实验室。

Worker 首完整证据必须逐项闭合：

1. 全新 DB/key/Controller/正常嵌入 SPA。已有合法完整 HY2 Draft 的局部输入使用原 FinalMask 编辑器实际编辑 UDP Sudoku settings、Submit 到 local Draft 再正常 Save；先以独立 runtime copy 的合法空 settings 建立 local 起点，确认控件编辑前不是封存目标，再通过原控件填入目标并核 Submit 后完整对象，不能先把最终整段 JSON 填 textarea 后点一次原控件或用 helper Save 冒真实转换。原 input/expected 不改。同 DB/key 新 Controller PID/新 browser 回读完整 Document，并开原 FinalMask 控件核原设置；原 Compile 使用保存值及历史成员。
2. 正常 Deployments 显式 Push，保真实 Task succeeded/applied、revision/receipt、原 SSH/SFTP→CLI→Unix socket Agent→官方 Core 配置与运行。正常 Clients source/hostname_binding preview、原单 POST response、原 preview 和下载 Blob 字节一致；完整 parsed native 对独立 literal，UTF8/LF/filename/media_type/URI-null/reasons 保真。
3. 固定官方 Core config-test 后直接 run 未修改原 Blob，通过 SOCKS 真实上传及完整 reply；仅改客户端 mask PSK 的独立文件真实拒绝且 marker 无新请求，恢复未修改原 Blob 再成功并保持原 hash。保 config-test、进程 logs、curl/载荷原件，不能只签配置接受。
4. Push X 后只 Save Y：applied仍 X、saved_draft 完整 Y/unapplied；manual 明确端点保持；正常当前 Binding disabled 实际 blocked/null，恢复仅正常显式动作；Sudoku raw/Base64 unsupported/null；正常两 Client ZIP 同次 response/preview/Blob 内层原字节，混合 unsupported 全 ZIP null/完整诊断。
5. 本题受影响 export/HTTP Go、改动 Dialog、TypeScript/正常 build 必要定向验证，原 VLESS/标准 HY2/GECKO 未改代码按已验版复用，只核本次受影响回归。本人实读 source/spec/完整 diff/材料/断言并署名；首次完整 checkpoint 报 PM，然后交提交、可复跑命令和准确剩余边界，不替 PM 独立验收。

本地新隔离 proot/成熟 service-command bridge 足以核本题导出与正常 Save/Compile/Push/Agent/Core，不宣称宿主 systemd 或 Bootstrap 安装，不能改变最终 Docker/LAN/公网可部署产品目标。提供远端授权只取当前 USER_REQUIREMENTS，若确需使用先核现场单写者/SSH保护，本题暂不新增云/VM 写。Worker 334xx 与 PM 335xx 各自新 PID/监听/key，精确退出并记 cleanup；可只读复用本题 PM 新官方发行包并重新核 hash/version，不消费 accepted 私有依赖。

## 文档、报告、提交与保全

PM 冻结合同/PM15 current 同产品分支发布具体 commit，Worker fetch/read/integrate 后回执。Worker detached 本地提交完整内聚结果交 PM，不创建第二产品 branch/PR，不 merge 产品；PM 审完整 spec/source/diff/材料/断言、亲跑关键链及最终另一套独立输入，集成唯一 PR 并收口。PM 首完整 checkpoint 只审首正常证据与余项，不提前宣称最终能力已验，向 SUP 给三依据和下一段建议。普通 checkpoint 无审批，区间内无具体 gating 继续。

统一 `/work/xui/tools/role-mailbox/role-mailbox`，共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`；Worker stable Role `W15-2212`/parent `PM15-2211`，PM stable Role `PM15-2211`/parent `SUPERVISOR`。普通 status/ack 不唤醒上级，冻结与首完整 checkpoint、真实 blocked/decision/delivered 沿直属链。receipt、turn completion、delivery、accept 分别取证。目标未完交回用 decision，不能提前 accepted 腾槽。

原 #2208/#2204/#2201 等已 accepted/archive，不重开、复跑或读旧 Worker 私料；旧所有树/branch/DB-key/input/expected/seals/run，c002锁/refs/归档、PM17六refs、旧 CF-DD/old-stack.bundle/指定heads与正常 Agent-Core 原址保全。归档不是可删。PM 只复用指定 #2208 acceptance3117/close/resources-final 结论；不复制旧 key/DB/bundle。fetch 与旧 gc 权限警告分开，不能清 gc.log/对象/refs。题内原件/树/分支最终原址交稳定 SUP custody，解除前不回收。

## PM 首完整集成 checkpoint 与同任务接续（2026-10-28）

PM15-2211 本人已完整审适用 spec、真实 XUI provider/consumer、固定/latest Reference、新生产源码、全部复用适配 diff、输入/完整预期/断言及首正常原件。本人使用派前 Acer 原封存 literal 独立写断言，直接核原 response/Blob、叶 DER、完整 X/Y native、原控件回读、真实载荷、错 PSK/恢复、Binding/manual/raw/Base64 和 ZIP 字节；核得原 Blob SHA256 `71c5f3118c05b22ad0187cc304faad55255d2df0602b577393565d33d2c2da7e`、upload/reply 3562/3575 bytes、curl 0/56/0。独立审查原件为 PM `.local/hy2-sudoku-native/pm/first-integration-audit.json`；这是对 Worker 首正常结果的独立复核，不是 PM Willow 全链终验。

Worker 冻结提交 `2e7b15e216358743bdc846f1ef94e6bc8f1e4100` 的 parent 恰为本人实际取得的 `d5d5e20269ad179de6487e216cffecfb938c35cb`；PM 把全部 8 个审过的代码/材料文件 SHA256 与该 immutable commit 的 Git blob 对齐后 ff 纳入唯一产品分支。PM 在 assigned cwd 亲跑 `/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export`，两包通过，命令/exit0 原件为 PM `first-checkpoint-go-tests.json`/`.log`。未做产品 merge 或最终验收，未增加生产框架、依赖、消费者分支或业务删除。

完整原任务与启动授权来源为 `/work/xui/.local/supervisor-sudoku-native-20261028/{pm-assignment.md,capability-decision.md,dispatch.json,pm-create-request.json,pm-create-result.json}`，适用合同取本任务及上方唯一启动路线。原 PM thread `01a18120-5736-73f1-9a73-42fc3fc81ea5`/turn `01a18120-576f-7083-8c8a-81d889d81b67`，capi/原0.165.0/sol-max never-full、assigned cwd/唯一 branch、parent SUPERVISOR 均已核；启动与创建核验保留在 PM 本题目录。直属稳定 SUP thread `01a18108-2e81-7ff2-aa4d-02681c3c4e84`；PM 继任只能由 SUP 创建，不是辅助或 fork，PM 独占产品及唯一 Worker 管理权。

唯一未收口子链 W15-2212 已 delivered（原消息3123），原 thread/turn 自然 idle/completed/error=null；未 accepted/archive，交付3123保留待下一任独立 Willow 终验后判断。原消息3120/3122 的首 checkpoint、3121 的 d5 取得回执及3124 的自然终态已核并 handle；处理/验收分开，未以 handle 代 accept。PM outbox 仅 `pm15-2211-form-current-d5d5e202`，transport accepted、receipt handled，无 unknown 或在途新增指令。原请求/队列仍取统一消息箱，继任 fresh 核新输入，不由旧回执推断当前无冲突。

保全入口：Worker assigned `.local/hy2-sudoku-native/{delivery.md,final-evidence-check-r4.json,r1/,r2/,r3/,r4/,input/,reference/}` 与其 clean detached 冻结树；PM assigned `.local/hy2-sudoku-native/pm/{worker-input/,independent/,seam/,seam-r2/,first-integration-audit.json,first-checkpoint-go-tests.json,first-checkpoint-go-tests.log}` 及本题 deps/创建核验入口。派前 Acer/Willow input/expected SHA 均仍为本任务封存值；本题原 key 只在各自私人输入/DB 内，同 key 重开，不复制 accepted key/DB。现场复核 Worker HEAD/clean、本题33421..33426/33521..33526监听释放及 r4 Node Core PID1559532已不存在；无在途产品/运行写入，树/branch/DB-key/所有成功失败原件原址交稳定 PM15-2211 保全，解除前不回收。原保护对象仍取 assignment，archive非删除授权。

下一有界段建议由 SUP 安排唯一同任务 PM15-2211 继任：先核原授权/单写者和本次 exact commit/证据边界，用 PM `independent/input-v1.json`/`expected-v1.json`/`seal-v1.json` 的不同 Willow 完整输入在全新 run root 自构建亲跑正常 Save→同库重开→Compile→显式 Push→Clients 原 Blob→固定 Core 双向及必要反证；然后在同一产品 PR 完成最终 spec/source/diff/数据流审查、实际受影响领域/catalog/API/Reference 文档、产品 review/merge 和唯一 Worker/资源收口。仍按 assignment 精确字段单写，未受影响不改，原 probe 只消费 artifact、无需监测任务。建议结束条件为这一个正常完整能力实际交付与资源尾项交清；反证/材料增长/控制冲突或上下文压力提前复议。新任不重读旧 Worker 私料、不重做已有 seam 或全部历史矩阵，不开第二 Worker/能力。第一 checkpoint 不代终验；本任交清后只完成回复与移交。

## Worker 署名实读、实现与材料记录

以下保留唯一 Worker 本人署名的实读版本、实际源码复用/必要差异、完整提交与正常集成原件/命令/限制及交回事实；PM current、独立复核与后续验收取上方对应边界。

### W15-2212 本人实读、内聚实现与首正常交回（2026-10-28）

本人在首业务动作前核原 create 请求/结果和本任务三字段：只负责冻结版实读、单 UDP Sudoku native 实现、原链接线及最小材料的首完整正常集成和完整提交交回；到界或反证/材料增长/控制冲突/上下文压力提前交回，不自动扩独立终验段。assigned cwd、detached `96407687926dd285f36e67e6ffefb942635aa8a2`、clean、capi 自有 HOME/CODEX_HOME/认证、原 daemon/CLI/App Server 0.165.0、sol/high never/full、独立持久非fork thread `01a18142-f565-7b63-8049-9794d82ed334`/非空 turn `01a18142-f5a1-73d1-b5f4-0f2579c031da`/cwd 列表及 parent PM15-2211 已本人核验。原请求/结果仅在本人 `.local/hy2-sudoku-native/worker-startup/`；认证内容未写本交付。

本人 fetch/read/integrate `96407687` 的任务及 PM15 当前 #2211 README/PLAN/REFERENCE_NOTES；按 README 实读 USER_REQUIREMENTS、DELIVERY、适用 PRODUCT/CONFIG_FIELDS/ARCHITECTURE、原 static-links source/身份/资格/URI/错误/页面、xray-client-json wire/映射/TLS、all-clients-export 完整组合/页面及 hostname-binding 同 Frozen.Draft+Compiled/明确端点正文。随后按原 PM 指令 `pm15-2211-form-current-d5d5e202`，fetch/read/ff integrate `d5d5e20269ad179de6487e216cffecfb938c35cb`（含启动记录 `d778de71` 与第1条空 Sudoku settings 起点澄清），保全全部未提交产品成果；原指令 handled 和具体版本 status 已登记。

本人实读固定 Xray `5ca6f4b7` 的完整 Sudoku 声明/Build、Mask.Build/loader 适用单元，以及 sudoku/config.go、conn_udp.go、table.go；固定 3x-ui `2730e4d` 及 latest 的完整 streamData/genHy、latest dropServerOnlyFinalMasks 所需函数和固定 Freedom allow Build。SUP 本题公开 snapshots 的固定/latest hash 自核；本人 live upstream HEAD 仍为 Xray `1576e795`、3x-ui `c621ba90`。声明/Build、conn_udp/table 不变；wrapper API/innermost 与 filter/UDPHop 差异不移植、不升级。原件/hash/live HEAD 在本人 `.local/hy2-sudoku-native/reference/` 和本题指定公开 snapshots；未冒用 PM/旧 Worker 的实读。

实际调用原 F01 PreparedEndpoint/Frozen 历史成员、hysteria2Query/TLS、encodeXrayClient；仅在 F06 增单 UDP Sudoku native 分支和薄设置消费判断。十字段/alias、大小写/空白/列表顺序重复/空/null/uint32 原值完整输出；只校验固定 decoder 类型及实际生效模式/表，不替换默认、回写 padding cap 或施加 Salamander 密码长度。未知、无效与不可表达设置保精确 unsupported path/null；原 blocked 不清。原 F09/F07、HTTP/同 root exporter、SDK 两个完整 result decoder/原 Blob 和 FinalMask/Save/Compile/Push 已本人核读，不新增来源、API/format/page。仅单项 Dialog 的 native 说明补 Sudoku；VLESS/标准 HY2/GECKO、raw/Base64 与现 ZIP 字节行为复用原链。

新 `tools/hy2-sudoku-proof/{prepare.go,run.mjs,README.md}` 直接采用已理解的 tracked hy2-gecko-proof 正常 Controller/SSH/SFTP/CLI/Agent/Core/service bridge 和其 static-links-proof 来源，只适配本题目录、Sudoku 及原 FinalMask 控件的实际转换/同库回读。入口接调用者完整 INPUT/EXPECTED 与全新 root；原 Acer input/expected/seal hash 保持，预期不是从输出倒填。本人完整核读新增源码、原复用函数、最终适配 diff、脚本输入/断言和原结果。

现行合同首完整正常原件为本人 `.local/hy2-sudoku-native/r4/`：X、Y 均以独立 runtime copy 的单 Sudoku/空 settings={} 起点，保存 form-starting-document/form-before-edit 并断言不是封存目标；原控件设置完整目标、Submit 后核完整列表，再正常 Save。X 同 DB/key 新 Controller PID `1558999`→`1559182`/新 browser 完整 GET DraftView.draft.document 与四组界面回读，开原 FinalMask 控件核目标后原 Compile；随后正常 Deployments 显式 Push Task `e68060aa07550ea6d1ba74ad1b99b318` succeeded/applied、revision `589688dc883132554faf0ee688a8388e`，原 payload.receipt 与 Node running_config 对齐。正常 Clients applied/hostname_binding 单 POST/完整 preview/原下载 Blob 与派前 Acer 完整 literal 一致；固定官方 Xray 26.7.28 config-test/run 直接消费原 Blob，upload/full reply curl0，仅改 mask password 独立负控 curl56/marker 零新增，恢复原 Blob curl0。原/恢复 SHA256 均为 `71c5f3118c05b22ad0187cc304faad55255d2df0602b577393565d33d2c2da7e`。

Push X 后只 Save Y，applied 完整 X/原 revision 保持、saved_draft 完整 Y/unapplied；manual 明确地址/SNI/端口、正常当前 Binding disabled blocked/null 与原动作恢复、Sudoku raw/Base64 unsupported/type-path/null、同次两 Client ZIP 原 preview/Blob/内层字节及 mixed 全 ZIP null 都通过。原 input/expected/leaf-pin/runtime seed、所有 HTTP/控件截图、Task/receipt、ZIP/Blob/载荷、config-tests/Core/service/SSH logs/PID/cleanup 原址保留。r1/r2 的重开探针失败原件、r3 旧冻结版本从空 UDP 列表加 Sudoku 的原成功结果均保留；r4 才证明 `d5d5e202` 所明确的空 settings 起点，无倒填/覆盖旧原件。

定向 export/HTTP Go（含同 SQLite query_only 的 Sudoku applied X/saved Y/source 配对及一次读取回归）、两个导出 Dialog、app 原 production probe/get-only 接线回归通过；r4 原 TypeScript/正常 SPA 与生产 Controller 构建通过。全部新进程已退出、33421..33426 TCP/UDP 监听释放；补核 Node Core PID 已不存在。独立完整断言、receipt/Node running_config/cleanup 核对在 `.local/hy2-sudoku-native/final-evidence-check-r4.json`；代码提交及正式交付事实以原 W15-2212→PM15-2211 delivered 消息的 exact commit 为准。

本次在原三字段内完成收尾，不扩段：连续性收益是将本人已核的薄消费分支、实际控件转换与同次 source/Blob 原件一起自审交回；可靠依据为当前两冻结版本/原创建区间、本人固定源码及 live HEAD、未变封存输入、真实成功/失败原件与清理，不混入 accepted 私料；本依据只到完整 detached 提交交 PM，任何新的反证/控制冲突/实质返修将另核原区间。交回后本任不续任。下一接续点是 PM 在原能力目标内审 spec/source/diff/全部断言，并用独立 Willow 输入亲验、集成唯一产品 PR；PM 后段须沿其原直属链取得区间决定。未替 PM 宣称独立终验/merge/资源收口完成。

本地新 proot/service-command bridge 仅证明本题正常 Save/Compile/Push/真实 SSH-SFTP-CLI-Unix socket Agent/官方 Core；不证明宿主 systemd 或 Bootstrap 安装，不改变最终 Docker/LAN/公网 Controller 目标。无辅助 agent、远端写、业务/compat/fallback 删除或非 allowlist 产品修改；全部原保护资源未触碰，本题新原件原址交 PM 保全。
