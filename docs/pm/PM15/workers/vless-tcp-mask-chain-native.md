# VLESS 有序 TCP mask 原生导出与正常消费

[#2230](https://github.com/wcyws/xui/issues/2230) 是原 [#1403](https://github.com/wcyws/xui/issues/1403) 下的唯一新能力。管理员用现有 FinalMask 控件保存 VLESS 的 Sudoku/header-custom 有序列表，显式 Push 后，在正常 Clients 取得完整原序原值的 Xray 客户端 JSON。单项预览、下载 Blob 和同次两 Client ZIP 都使用响应内的原文件。固定 Xray Core 直接消费这些文件。一个 Worker 交完整实现和可运行材料，integrating PM 亲验后集成唯一产品 PR。

## 委任与本任工作区间

`PM15-2230` 直属稳定 `SUPERVISOR`。assigned `/work/xui/.worktrees/pm15-vless-tcp-mask-chain-2230`，唯一分支 `codex/pm15-vless-tcp-mask-chain-2230`，基线 `d3e2288a36f98b829d1bc2a5e9bd8536f04c5d2f`。独立持久非 fork thread `01a1b015-e31c-70e3-9760-4ee31ad63cdc`，实际首 turn `01a1b015-e365-7133-9385-51354b941d7d`。初始 `gpt-6.1-sol/max`，因为两类叶、provider 与 helper 已明确，首段是有界组合与材料冻结。root 自有 HOME/CODEX_HOME、never/full，无 helper。首次核对 request、result 和实际首输入与附加区间一致，已用 mailbox 报 status。创建和授权原件在 `/work/xui/.local/supervisor-vless-tcp-mask-chain-20261106/` 的 `pm-request.json`、`pm-result.json`、`capability-decision.md`、`path-owner-preparation.json`。

- **Scope** 涵盖完整适用合同、固定与 fresh Reference、实际 provider/consumer、本机最小 Core 实调用、Worker 材料及 PM 独验与资源责任。
- **结束条件** 为首个可核的 scope-frozen checkpoint，或改变合同的实质反证。首段只写本 Task、PM15 README/PLAN/REFERENCE_NOTES 和本人 `.local/vless-tcp-mask-chain/`。Worker 启动、产品改动及 VM 写入归后续明确区间。
- **提前复核** 见原三字段。真实源码反证、关键产品取舍或业务删除、owner/基线/单写冲突、材料明显增长、动态行为 unknown、新输入或上下文可靠性降低都须复议。普通技术、输入和执行安排归本 PM。业务删除须先沿直属链报作用、原因和影响，取得用户确认。

初始并发口径按 `sup3878-pm2230-startup-scope-once`。fresh metadata 无其他未 paused、未 accepted 的活动产品 PM/Worker。历史 paused/held 未收口对象、独立维护 Role 及已 accepted 的 #2228/#2226/#2214/#2222 沿原边界保全，已验结果按版本复用。本 Task 的证据和阶段与旧任独立。

## 适用合同与实际生产链

启动读 [唯一入口](../../../README.md)、[USER_REQUIREMENTS](../../../user/USER_REQUIREMENTS.md)、[DELIVERY](../../../core/DELIVERY.md) 及 [PM route](../../../routes/PM_INDEX.md) → [PM15 current](../README.md)、本 Task 和原 Issue。正式通信取 [WORKFLOW 的连接、回执与报告、投递核查](../../../core/CODEX_ROLE_WORKFLOW.md)，版本取得和同 PR 收口取 [GITHUB](../../../core/GITHUB.md)。

| 权威正文 | 本题适用章节 |
|---|---|
| [PRODUCT](../../../core/PRODUCT.md) | 产品定义、Controller 运行、P0、高级配置与用户身份、保存与应用、两层流量、Core 扩展、TLS 映射、非目标及不可违反的产品边界 |
| [CONFIG_FIELDS](../../../core/CONFIG_FIELDS.md) | 传输与安全分层、C14.1、C16.2、9.1 VLESS、9.2 VLESS/Freedom。Draft 字段覆盖与静态文件能否表达分别判定 |
| [ARCHITECTURE](../../../core/ARCHITECTURE.md) | 总体框架、Controller 装配、单一生成路径中的 typed Save/Frozen/final/member、静态导出与 ZIP、依赖方向 |
| 现行导出 | [static-links](static-links.md) 的入口/一次生成/真实 provider/source/最终参数/错误/页面，[xray-client-json](xray-client-json.md) 的完整 wire、映射、同文件与信任，[all-clients-export](all-clients-export.md) 的完整集合/原字节/正常页面，[vless-transport-links](vless-transport-links.md) 的完整 transport 及 effective extra |
| 已交叶与关联范围 | [单 TCP Sudoku](vless-tcp-sudoku-native.md) 的完整输入输出/支持矩阵/Sudoku settings，[单 TCP header-custom](vless-tcp-header-custom-native.md) 的完整支持/metadata/有限常量裁决，[hostname binding](../../PM12/workers/hostname-binding.md) 的同源端点，[VLESS Encryption](vless-encryption-export.md) 的最终来源公开派生。[#2228](hy2-udp-mask-chain-native.md) 只取共享链、材料复用与保全 |
| [Catalog](../../../catalog/README.md) 和 [API_COMMANDS C02-F55](../../../catalog/API_COMMANDS.md#c02-f55-静态文件native-json与多client-zip19781982198419862171220822112214222222262228) | C24-F06/F09/F07/F08、C02-F55、C29-F15 与实际直接依赖 C24-F01/F02/F03/F04/F05、C02-F01/F02/F03、C00-F04、C01-F12、C09-F07、C10-F06、C23-F12/F01/F10、C22-F03/F08、C16-F05/F06。CSV 与 MD 共有字段已核同文，实际边按源码核对 |

1. 正常 `InboundFinalMaskEditor`、`InboundFinalMaskLists` 和 `finalMaskFields.ts` 的 ordered rows 与 lossless settings，经原 Submit/editGroup → 显式 Save/PatchDraft 持久化。CompileFrozen 同次短读 Draft、Binding、Client → BuildNodeIR → Compiler/patch → final/member。C16-F06 `RenderFinalMask` 保顺序及重复。普通 typed Mask 的 nil `settings` 会编码为 `null`，输出保本次 **final** 数组的实际 presence/null，保存层与手工 raw patch 的表示沿原合同。
2. `BuildController` 在原 DB/repos/SSH 上构造一个 export Service 给两个 POST。C29-F15 → C02-F55 → C24-F09 只调用一次 C24-F01 `BuildClientEndpoints`，再把同次私有 PreparedEndpoint 交 F06、F08。applied 用 `ReadAppliedExportSource` 的 LastAppliedRevision 与不可变 Frozen，saved_draft 用一次原 CompileFrozen 并标 unapplied。F01 以 UseNumber 解 Compiled.JSON，用本次 inbound ID/tag/stat 关联 final/member。实际认证取这个 member，当前身份变化只作诊断。
3. F01 独立读真实 Client/Node、当前完整 Binding、B eligibility、A policy 和一次可选 Node observation。已知 Binding/B/A/runtime 限制及 revision 冲突保 blocked 和安全原因。optional 观察失败仍为 unknown。源丢失、读错误和未应用各用原诊断。manual 端点来自请求，hostname_binding 仅从同一 Frozen.Draft 对应入站取公开地址/SNI，公开端口始终显式。后保存的 Draft、当前身份、Node.Host 或 listen 都不补历史值。
4. 当前 F06 的 `exportVLESSSudoku` 和 `exportVLESSHeaderCustom` 都会拒绝多 TCP 项。组合分派须在本次同一 PreparedEndpoint 上完成。直接调用 `vlessProtocolParameters`、`vlessClientQuery`、`xrayClientParameters`、`encodeXrayClient`、`validateSudokuSettings`、`validateHeaderCustom`，复用精确字段检查。标准格式继续走原 F04/F05 分支，F06→F04 实边保留。F06/F08 无第二 source、Compile、DB 或 SSH。
5. F07 按输入顺序逐 Client 原 F09 一次，保独立来源和原结果，使用标准 ZIP 写同次 content。HTTP/REST 沿原 DTO 和 lossless 安全投影。正常 `SubscriptionExportDialog` 直接预览 content 并创建 Blob，`AllClientsExportDialog` 只解外层 Base64 一次。原失效/token 与下载不发第二 POST 的行为已有接线。`productionProbeSource` 自然读同一 applied native artifact，本次监测证明范围只到调用链。

## 冻结的产品行为

- **入口** 为原 `format=xray_json`，精确一个 Client/Node/inbound 选择、显式 1..65535 整数 `local_socks_port`。省略 source 默认 applied，另一个值为 saved_draft。原 manual/hostname_binding、TLS SNI/叶 pin、REALITY short ID、公开端口和 request 缺省/null/typed 错误保持。
- **资格** 为所选 VLESS final 的多项 `streamSettings.finalmask.tcp`，每项均由现有 `sudoku` 或 `header-custom` 的叶规则完整表达。同类重复、完全相同项重复、两类混排及任意 TCP 位置均依原数组消费。组合候选中其他类型或坏项给实际下标，零/单项和无目标类型的既有分支照原合同。外层仅允许原 mask 形状，有效 UDP 或 QUIC 参数沿原拒绝。TCP 没有 Sudoku 末位限制。
- **叶值** 保 Sudoku 十字段、canonical/alias、原数值与 null。header-custom 保三个有序二维数组、八 TCPItem 字段、17 种表达及完整 uint64。每层独立调用现叶校验，capture/reuse 的长度与纯 uint64、literal 测长依该层原规则。clients/servers 实际递归端点 metadata 指准确字段 unsupported，errors-only 合法 metadata 保原值。动态匹配由 Core 执行，格式资格以现有可表达规则和真实来源判定。
- **传输与信任** 沿原 RAW/tcp 的 none/TLS/REALITY、WS 的 none/TLS、gRPC 与非 H3 XHTTP 的 none/TLS/REALITY。flow 为空，或 RAW TLS/REALITY 的原 Vision。沿 method/network 与 rawSettings/tcpSettings、XHTTP effective extra 的原优先级。TLS 恰单项 `[h3]` 的 XHTTP 精准拒绝 `.streamSettings.tlsSettings.alpn`。公开 encryption、显式地址/SNI/short ID 与 leaf pin 继续从原值投影。固定 Core 命中显式叶 pin 可先于 CA/SNI，无 pin 使用正常 CA/SNI。服务端 key/seed/原 decryption/证书文件路径不进产物。
- **成功** 为原 `xui-xray-client.json` / `application/json`，UTF-8、两空格、一个末 LF。一个 `127.0.0.1` noauth/udp=true SOCKS、唯一 VLESS proxy。完整 final TCP 数组按原序复制，保 settings 的存在性、null、数字和全部业务值。行保原 source/资格和安全原因，`uri=null` 并有 `standard_uri_unavailable` 指向 `compiled.inbounds[i].streamSettings.finalmask.tcp`。
- **拒绝** 沿原 HTTP 200 行诊断。组合坏项的 `unsupported_parameter` 精确到 `compiled.inbounds[i].streamSettings.finalmask.tcp[j]` 或实际子字段，不支持的类型定位该项 `.type`。artifact 为 null，原 known blocked 和原因保留。原 raw/Base64 仍无法表达该 mask，ZIP 任一项缺 artifact 则整 ZIP=null 并保逐项原结果。mandatory 仍原 cause 和零整体结果，optional 仍安全 unknown。读取前请求校验与公共错误 mapper 沿原合同。
- **边界** 仅既有 VLESS TCP 两类 mask。UDP/QUIC、其他 type、Core 版本、请求/存储/生成链及业务 fallback 都不扩写。不增加动态求值器、排序/去重/归一化、自动 Save/Push、运行中试拨资格检查或任意动态组合连通保证。

## 本机 Core 接缝

本 PM 新下载官方 linux/amd64 `26.7.28/5ca6f4b` 并用官方 .dgst 校验。ZIP SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`，binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。固定 Build 按数组 append，memory config 保顺序。双端 TCP manager 反向包裹，header 客户端首次写、服务端首次读完成握手。Sudoku client 写 classic/读 packed，server 相反。实际采用范围及固定/fresh 差异见 [Reference 记录](../REFERENCE_NOTES.md#vless-有序-tcp-mask-2230)。

探针选 RAW/none 以直接观察包裹与真实读写。新 `unshare --net` 仅 lo，服务端/本地 SOCKS/HTTP marker 分别为 22430/22431/22432。预封数组 `[header A, Sudoku, header B]`，A/B 用不同字面量及同名 `ticket` capture/reuse，Sudoku 使用 prefer_ascii、alias/零值及 null。负控只交换 A 和 Sudoku，固定外层 B、服务端、身份和目标。原序/恢复的预封上传分别为 `uplink-amber-2230`、`uplink-birch-2230`，两个响应都为 19 字节 `downlink-moss-2230` 加 LF。

| 本次原件 | 实际结果 |
|---|---|
| `seam-amber-birch/`，09:06:27 UTC 预封 | 三个 config-test 均 0。匹配和恢复到达 VLESS 后被固定 Freedom 私网规则挡在 marker 前，curl 28/52/28、零 marker。短负控 pcap 记录 0 包，校验退出 1。保留首版全部原件 |
| `seam-amber-birch-marker-allow/`，09:08:20 UTC 预封，09:08:33–34 UTC 执行 | 新服务端 input 仅增加 TCP `127.0.0.1/32:22432` 的显式 Freedom allow，抓包改为即时模式。expected 与两个客户端配置逐字节沿首版。三次 config-test 均 0，curl **0/52/0**，marker **1/0/1**，正向和恢复响应逐字节匹配 |
| 包裹和恢复 | 三场 wire 都有 B 的原请求及回送捕获字节。只有错序在 B 握手后出现 A 的明文字面量，服务端记录 `header auth failed`，响应 0 字节。恢复重用未改原客户端文件。三个 client、一个 server 及三个 capture 退出 0，marker 由 SIGTERM 退出 143，私有监听为空 |

本机原件在本人 assigned `.local/vless-tcp-mask-chain/`。两个场目录各存 input/expected/JSON、`preflight.sha256`、`command.txt`、Core/curl/pcap/退出与原 seal 检查。第二版命令为 `unshare --net -- bash ./run.sh`，随后 `python3 verify.py`，run/verify 均 0，seal SHA256 `6a548c0257c9f40571d4215f1d205bf3e4e5263ffd3777cbb4fc0a4075eee779`。expected SHA256 `17d290a251c095c6dc4a9bd6bd0bba8276c2a845cadc8581d9a10694dd7f4454`，前后校验相同。复现应取封存输入及脚本放新场目录，保持相对 `../core/` 的固定二进制。证据覆盖固定 Core 的本例 RAW/none 真载荷、次序、重复和恢复。正常 Controller/Save/Push/Blob/ZIP 与其他 transport 的运行证据由下面的产品链取得。

## 唯一 Worker 结果与 PM 独验

下一获准区间拟由 `W15-2230` 直属本 PM，沿同一 Issue，从本冻结提交分配独立 detached 工作树，提交交回唯一产品分支。建议默认 `gpt-6.1-sol/high`、never/full，因为组合行为已核清且正常材料有成熟来源。Worker 的有限区间以一个可验收结果为单位，止于完整实现、最小正常材料及控制证据交回或实质反证，首次完整正常链用 checkpoint，合同交齐用 delivered 后自然结束。前置反证、owner 冲突、材料增长或上下文压力按本 Task 和 DELIVERY 复核。

1. **公共 RED→GREEN** 在现 `static_integration_test.go` 的真实 SQLite、Patch/CompileFrozen/原 applied reader 入口走 F09。用新 literal 对照验证完整文件和有序数组，包含精确重复、Sudoku 非末位、保 settings presence/null/alias 和大整数。补一个能定位实际成员的失败和一个复用叶限制的字段失败，结合既有 fixture 验证 applied X 与 saved Y/历史身份、当前 blocked 和 query_only 零写。断言公开 artifact、rows 和精确路径，避免私有 helper 镜像与旧全矩阵。
2. **正常 Worker 路径** 选择 RAW/TLS、两层不同的 header-custom 和居中的 Sudoku，新 Client/ZIP Client、独立 payload、端点与 DB/key。按原 FinalMask 列表控件从空列表加项并 Submit/Save X，同 DB/key 的新 Controller PID/browser profile 实际回读完整 typed Document 和每项原控件。完整十四字段 Compile 与派前 literal 对照。测试 marker 通过已支持的 typed Freedom `final_rules` 只允许本次 exact TCP/loopback/port，纳入封存 Compile literal。
3. **正常应用与原文件** 在真实 Node 上从正常页面显式 Push 一次。记录实际 Task/revision、原六阶段回执、Agent/Core/配置与当次运行观察。只有符合来源和观察窗口的事实才作运行确认。Clients 单 POST 的完整预览、原 Blob 与 literal 比对，固定 Core 直接读取 Blob 核双方实际载荷和进程退出。单个错序副本只交换预封的两项，以失败且无 marker 作有限负控，随后同一未改 Blob 恢复。原 Add to ZIP/Preview/Download 取两个不同 Client 各自同次原 artifact，逐条解包与同响应 content 逐字节比，第二原文件直接运行固定 Core。
4. **来源与失败** 用正常入口只 Save Y 并改当前主 Client 身份，核 saved_draft Y 的新值/unapplied 与 applied X 的历史 UUID、同源端点及原 mask，X 原文件继续消费。跑受影响的一项当前 Binding 阻断及恢复、raw/Base64 unsupported 与 mixed 整 ZIP-null。原 B/A/runtime 已知阻断和只读由公共 seam/未变真实 provider 合同核对。失败/unknown 留原请求和窗口，缺连续证据时保 unknown。
5. **最小材料** 复用 `tools/vless-tcp-header-custom-proof/prepare.go` 的真实新 DB、typed wire、身份与新证书生成，直接构建该 tracked 源。正常 browser/transport/原 Blob 以同目录 `run.mjs` 的完整单元适配，逐项控件、完整 Compile/ZIP 比对和 fresh VM custody 复用 `tools/hy2-udp-mask-chain-proof/{run.mjs,normal-native.mjs}` 对应单元。改动集中在本题 TCP 列表、一个错序恢复、显式新资源与证据入口。原单项/UDP runner 不能直接运行本题或引用其旧 writer/root。禁止为证明改变生产入口或用假 Apply。
6. **材料入口** 为 `node tools/vless-tcp-mask-chain-proof/run.mjs build INPUT EXPECTED NEW_ROOT RESOURCE` 和 `run INPUT EXPECTED SAME_ROOT RESOURCE`。私有 INPUT 沿原真实 typed source/identity/policy/TLS 结构，明确 `sources.x/y`、独立两 Client 与 `wrong_order_swap` 两下标。EXPECTED 给 `compile.x/y`、三份完整 `native.applied_x/zip_x/saved_y` 及独立上/下载 bytes 和 hash。只解析预声明的新证书路径、key path、leaf DER pin token，实际 Save 前封存。RESOURCE 由 PM 给当前唯一 writer、已核 machine/boot、专用严格 SSH key/host pin、端口、当前隔离根与保全清单摘要。build 封源码/二进制/输入且无远端写入。run 交原 HTTP/Task/Blob/ZIP、Core/marker/退出/运行观察和保全交回记录。保失败原件，实际 unknown 不盲重放。
7. **PM 亲验** 在派遣前另封自己的 WS/TLS 输入，代表链为两种不同 Sudoku 包围一个 header-custom，另选 UUID、端点、精确 payload、同次两 Client 与 Save-only Y。该选择验证不同布局和 transport，完整输入、literal、DB/key 及现场在下一获准区间准备。PM 独立审 fixed head、实际复用、provider、材料和断言，以自构建新 DB/key/新进程/browser 亲跑上面关键路径。结果不足由原未验收 Worker 补其应交材料。本 PM 负责产品验收、同一 PR/main、Issue、Worker 自然终态/接受/归档与资源收口。直属 SUP 核能力与 PM 生命周期。

## 后续允许路径与文档责任

| 写入者及路径 | 本题用途 |
|---|---|
| Worker `internal/controller/export/xray_client.go`，新 `internal/controller/export/vless_tcp_mask_chain_native.go` | F06 多 TCP 候选分派和同次数组校验/原编码。既有 VLESS、HY2 叶和公共 provider 可直接调用 |
| Worker `internal/controller/export/static_integration_test.go` | 原真实 provider 公共 seam 的最小行为证明 |
| Worker 新 `tools/vless-tcp-mask-chain-proof/run.mjs`、`tools/vless-tcp-mask-chain-proof/normal-native.mjs`、`tools/vless-tcp-mask-chain-proof/README.md` | 上述可运行最小材料。新 fixture 与原件在 Worker assigned `.local/vless-tcp-mask-chain/`。本 Task 的 Worker 实际交付段记录来源和证据，由 PM 管冻结正文 |
| PM `docs/pm/PM15/workers/vless-tcp-mask-chain-native.md`、`docs/pm/PM15/README.md`、`docs/pm/PM15/PLAN.md`、`docs/pm/PM15/REFERENCE_NOTES.md` | 原位 current、完整合同、唯一接续与来源，最终证据取原 Issue/终包 |
| PM `docs/pm/PM15/workers/static-links.md`、`docs/pm/PM15/workers/xray-client-json.md`、`docs/pm/PM15/workers/all-clients-export.md`、`docs/pm/PM16/README.md` | 共享来源/格式/ZIP 合同及既有 Clients 能力路由，仅更新实际增量 |
| PM `docs/core/STATUS.md`、`docs/core/ARCHITECTURE.md`、`docs/core/REFERENCES.md`、`docs/catalog/reference_manifest.yaml`、`docs/catalog/API_COMMANDS.md` | 仅本能力当前入口、原导出单链、实际来源取舍及 C02-F55 完整语义 |
| PM `docs/catalog/active_function_ownership.csv` 与 `docs/catalog/FUNCTION_CONTRACTS.md` | 精确六行镜像。C24-F06 可更新 `input/output/debug_event/test/paths/active_worker_task/responsibility/state_contract`。C24-F09/F07/F08、C02-F55、C29-F15 仅 `output/test/active_worker_task/state_contract` 的实际消费增量 |

表内权限取原 #2230 与授权文件，属于下一明确工作区间。原 F01、HTTP/router/store、Compiler、Web、Node/Agent、go.mod/migrations 及旧工具只读。当前没有需改 UI 的接线缺口。任何确需越界的证据先沿 PM→SUP 核定。共享文档由 integrating PM 单写并随产品同 PR，永久 owner、ID/kind/points、实际 calls/callers/edges 保原值，只有实际影响的行/字段才改。

## 资源保管与到界接续

VM23 最近一次交接观察为 2026-11-06 08:17:44 UTC，稳定 SUP 保管，当前无 writer。后续由 SUP 指定唯一 writer，负责 PM fresh 核现场并按时序交回。VM22 active 且未分配。双 VM 既有最大测试权限继续适用。NAS 仅中心 UI 官方 Docker 与自建 test 最小权限，用完回收，禁 privileged/等价扩权或额外宿主影响。154 授权已过期。旧 Alder 九对象/140 清单、Rowan、Lichen/Garnet、全部成功失败及 DB-key/input/expected/seals/trees/refs 按原址保全。Lichen unknown/window_invalid 和 Garnet 连续 confirmed 分列，#2226 派生 verification 的无预写 hash 重建保原证据性质。当前持有本题本地材料，无在途探针进程或 VM 写入控制权。

本任到界于本合同及本机证据可核。建议同 Role 由 SUP 明确下一有限区间，先准备独立输入/预期和 fresh 单写者条件，执行派前核对后才启动唯一 Worker，止于 Worker 首个真实产品集成检查点或实质反证。连续性收益是直接使用本 PM 已核的 typed/final 表示差异、Freedom 精确 allow 及次序负控，避免继任重判同一材料和读取边界。可靠性依据为已核原请求/区间、未改产品基线、独立封存/真载荷/原失败、两个现有叶和明确单写路径。若候选区间到界、真实运行改变合同、owner/资源冲突、材料增长或上下文判断失去依据，重新复核并由直属 SUP 落实续任或沿原 Role/Issue/branch 交接。产品实现、正常路径独验和收口仍归 integrating PM。
