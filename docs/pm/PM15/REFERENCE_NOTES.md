# PM15 Reference 采用记录

## HY2 mkcp-legacy #2232

新任 capi PM15-2232 在原 assigned 正常集成 current `568ae1324e5a0dd5127759cdbacb0acbaf9f1e33` 后完成定向实读：官方 Xray 26.7.28 固定 checkout `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，均只读、不移动共享 pin。公开最新对应 SHA `3d3a5041593ff1ddae7b7742c6bd85f62c6ab848` / `e535df03745c5ad003ae48e812024eb5fdc2124d` 的指定文件另存新任自有 reference-latest，未读原 PM 私料。

| 完整适用单元 | 实际采用与必要差异 |
|---|---|
| 固定 infra/conf 的 UDP loader、MkcpLegacy/Mask Build 和 loader.go；mkcp original/AES/header config/conn、六 header constructor、完整 DNS pack | 生产 `hysteria2_mkcp_legacy_native.go` 实际复用 headerFields/headerString 并适配固定 packDomainName，保 header/value、null 和原值；改函数名、省注释/空 default，MPL-2.0 与固定源码链接已标注。空 header/value 为 original、空 header 且非空 value 为 AES128GCM、六 header case-insensitive 且不 trim，DNS 内部默认不写回；仅拒构造失败或越过 256-byte slice。逐代码 token 比对仅上述非行为差异 |
| 固定 UDP manager 反向包裹/HeaderConn 分组、HY2 dialer/hub 实调用与已交叶构造；指定最新 manager/Build/DNS | MkcpLegacy.Build、Mask.Build、整个 header_dns.go 与所比 latest 相同；manager 新接口不能套固定 Core。Sudoku 末位与既有原序/重复/多层 standalone 不改，不另解释动态包或升级 Core |
| XUI F01/F09/F06/F08/F07、hysteria2Query、xrayClientParameters/encodeXrayClient 和原叶校验；生产 root、Draft/frozen/applied、REST/两 Dialog/Blob、FinalMask/Save/Compile | 原同次 prepared/final/member/源/资格闭环直接复用。新增只单 mkcp 分派和原 chain 的叶 case，不另编码、造 URI、source 或框架 |
| tracked hy2-udp-mask-chain-proof 的完整 prepare/run/normal-native/README 与 header-custom README | 新材料直接调用原 prepare 的 init/document-wire 和正常 browser/固定 build/Core/Blob/ZIP；当前另定向复用 tracked SSH/CLI bootstrap/Agent/systemd/单 Push 单元，以 fresh PM resource metadata 代入本题，不读取旧 custody 私料或假借旧 grant，不改旧 runner/证据 |
| 3x-ui 固定与 latest streamData/applyGlobalFinalMask/genHy 完整函数、UDP settings/form 的 mkcp 适用单元 | 只作 outbound/stream/settings 对照。latest 增 server-only filter、UDP Hop/global merge 与版本化 genHy；XUI 自有 exporter优先，不复制 GPL 实现、面板默认/masquerade/公开地址猜测或 HY2 form 只列 Salamander 限制 |

新下载官方 ZIP `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`、binary `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，实 version 26.7.28/5ca6f4b。公开 browser URL 首下载 HTTP504 保留，公开 release asset API 正常取得并校验；没有重放旧 probe。

本人事前封存 `core-constructor-r1` 七组：null/original、AES、混合 DNS/空白 Unicode/escaped dot、63-byte label、254-byte name 实际 listener 成功并 stop exit0；64-byte label config-test0但 listener255/bad rdata，255-byte name config-test0但 listener2/原 slice-bounds panic。按固定 256-byte buffer 实构造拒绝失败 value，不能据 config-test0 放行。全命令/原失败/七子进程 reaped 在本人新根，原接缝没有产品双向声明。唯一 W 九文件已集成；PM 定向公有入口检查通过，独立材料的 ClientPatch 统计身份和空 findings 写法经真实源纠正并保原 seal/失败。r2 首 curl28/零 marker 的固定 Core 日志明确 blocked target；完整 FreedomFinalRuleConfig.Build、getDefaultFinalRule/matchFinalRule 与 XUI RFC7396 ApplyRawPatch/CompileTrace 说明本人测试 raw_patch 缺少单个 marker allow。新 v5 事前封存只补该精确访问条件；r3 两完整 Compile、原 Blob/ZIP 官方 Core 双向、AES 单负控/原 Blob 恢复和 Y/资格通过，原失败不删除。PM本次从 `94c4d687` 自构建，在VM23正常SSH/CLI bootstrap/Agent/systemd后显式一次Push，六阶段succeeded/applied及Node/Agent/Core同revision亲核；原applied Blob/同次ZIP第二原文件由固定Core完整双向消费，AES唯一错值失败/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5完整独立预期核对。原九组21对象、SSH/auth及两unit逐项归回，本场八远端/三Controller进程退出、端口释放；VM23已由SUP实际亲核接回，writer=null、稳定SUP保管。完整normal独审及PM最终产品审查已合格；PM负责原PR正常合并与唯一W验收，SUP核PM完整交付并接受PM，实际PR/Role收口状态取原Issue和消息箱。既有固定源/官方ZIP和v5仅声明的现场token代入，未升级Core或改mask/身份原值。来源、前后封存和首可验 checkpoint 取 [唯一 Task](workers/hy2-mkcp-legacy-native.md)。

## VLESS 有序 TCP mask #2230

PM15-2230 在 d3e2288a 核共享 checkout 的固定对象与文件。官方 Xray 固定 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`/26.7.28。SUP 指定对照 `993805276bfc01f254e1b29f8f333621b1465c5f`，本 PM 观测 fresh HEAD `bb335c6b0c38be3c0ee7007962a93f164ba98051`。本次定向取得的 24 个 Core 文件在两对照 SHA 之间字节一致。3x-ui 固定 `2730e4d071ae7d05225d44930463fccfa89b630e`，本 PM 观测 fresh HEAD 与指定 `b54325dcc9d1dd640d5d11482e0a121c698c54a3` 一致。文件 hash、对照和取证边界在本人 assigned `.local/vless-tcp-mask-chain/reference/`。

| 实际单元 | 采用及差异 |
|---|---|
| 固定 `infra/conf/transport_finalmask.go` TCP loader、Mask.Build、Sudoku、HeaderCustomTCP/TCPItem Build、packet 和 transform 参数，`transport_internet.go` 的 append 及 `memory_settings.go` | 按同次 final 数组消费。两叶声明/Build 及所读 transform 参数单元与 fresh 同文，fresh loader 多 `filter`。本题直接调用已有 XUI 两个叶校验，保原编译值 |
| 固定 `transport/internet/finalmask/finalmask.go` 的 TCP manager/Listener，`sudoku/{config,conn_tcp,conn_tcp_packed,codec,table}.go` 的构造、方向和参数，`header/custom/{config,tcp,evaluator,state}.go` 的 handshake、capture/reuse 和测长单元 | 固定反向包裹、每个 header 各自握手，Sudoku TCP 无末位限制。fresh 改为预反转与 `FinalMask.DialTCP/Listen`、HandleDial/Listen 分支；两叶 TCP 底层读写和 evaluator/state 仍同文。沿固定二进制，无新动态求值或包装 API 移植 |
| 固定 `transport/internet/{tcp,websocket,grpc,splithttp}/` 两端的 mask/security 接缝、`tls/config.go` 叶 pin、`infra/conf/freedom.go` 与 `proxy/freedom/freedom.go` 的 final rules | 保非 H3/TLS 和原 trust 边界。RAW/none 本机实调用单独取证，Freedom allow 只覆盖试验 marker，其他 transport 保原可表达范围 |
| 3x-ui `internal/sub/json_service.go` 完整 `streamData`、`genVless`、`tlsData`、`realityData` | 只对照 native outbound/stream 层次。fresh 新 filter/UDPHop/h2Params 处理，改 TLS verification 和 encryption helper，REALITY 方法同文。XUI 直接复用自己的四个 VLESS 公开投影/encoder helper、PreparedEndpoint 及原 Blob/ZIP，沿显式端点和当前来源，不接面板 global merge/defaults、listen 猜公开地址、随机 REALITY 或私有字段 |

Xray 为 MPL-2.0。`vless_header_custom_native.go` 载有限校验的精确 MPL 来源，组合直接调用现有实现。3x-ui 为 GPL-3.0，本题仅作结构对照。固定版 RAW/none 本机实接缝、Worker RAW/TLS 有效阶段和 PM `71e97dd2` 独立 WS/TLS 全场分别取实际证据。TCP Sudoku 允许任意位置，HY2 UDP 的末位规则仍在该协议边界内。动态握手结果限本次固定 Core 与实测输入。[本机证据](workers/vless-tcp-mask-chain-native.md#本机-core-接缝) · [独验](workers/vless-tcp-mask-chain-native.md#pm-精确头独立-wstls-结果) · [固定 Core](https://github.com/XTLS/Xray-core/tree/5ca6f4b7d4dc20a881d4330e498892697627ec0c) · [对照 Core](https://github.com/XTLS/Xray-core/tree/bb335c6b0c38be3c0ee7007962a93f164ba98051) · [固定 3x-ui](https://github.com/MHSanaei/3x-ui/tree/2730e4d071ae7d05225d44930463fccfa89b630e) · [对照 3x-ui](https://github.com/MHSanaei/3x-ui/tree/b54325dcc9d1dd640d5d11482e0a121c698c54a3)

## HY2 有序 UDP mask 组合 #2228

PM15-2228 核共享官方 Xray checkout 为 clean，tag `v26.7.28` 指向 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`。在本人受限目录取得官方 `main` 的 `043d2e47fc6698181baff7de5606e90c4e7891a7` 作定向对照，19 个文件对象及差异在本题 `reference/`。实现复用 XUI 现有校验和 encoder，采用固定版构造事实与官方二进制。MPL-2.0 源码供阅读，产品未复制外部源码。[固定版本](https://github.com/XTLS/Xray-core/tree/5ca6f4b7d4dc20a881d4330e498892697627ec0c) · [比较版本](https://github.com/XTLS/Xray-core/tree/043d2e47fc6698181baff7de5606e90c4e7891a7) · [许可证](https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/LICENSE)

| 实读相关单元 | 实际采用与适配边界 |
|---|---|
| 固定 `infra/conf/transport_finalmask.go` 的 UDP loader、Mask/FinalMask、Salamander/Sudoku 和 UDPItem/HeaderCustomUDP Build 及相应 range/表达式解析 | Core 自己消费标准/正 packetSize GECKO、Sudoku alias 和两种 UDP header-custom。保留 XUI 已交叶的可表达范围及原字段和数值。值判断直接复用现私有校验，输出只复制实际所选 final 数组 |
| 固定 `transport/internet/finalmask/finalmask.go` 两端完整 manager、`memory_settings.go` 构造和 HY2 dialer/hub 的实 wrap、QUIC/TLS/h3 入口 | 原数组反向构造，末位靠原 UDP。连续 `HeaderConn` 成组，遇普通 wrapper 结组。固定 Salamander 只有标准版进组，GECKO/UDP header-custom/Sudoku 均独立 |
| 固定 `sudoku/{config,conn_udp}.go`、`salamander/{config,conn,gecko}.go` 的完整两侧构造及数据读写 | 固定 Sudoku 构造要求 `level==levelCount`，原数组仅末位可用。GECKO 用首字节高位选择分片并原样恢复底层载荷。依真实 Core 执行，无另一个 wrapper 或字段重写 |
| 固定 `header/custom/{config,udp}.go` 全文及 `evaluator.go` 的 UDP 测长/求值相关单元、UDP 原 matcher 用例 | prefix 是普通 wrapper，读侧消费每包前缀。standalone 等长且匹配才由该层应答并拦截，其余包向上一层交付。两层匹配重叠能让外层等不到自己的回复。已用包迹核反例，无新匹配解释器 |
| XUI `ExportXrayClientJSON` 与三叶及原 F01/F09/F08/F07、生产 root、正常 Clients 和 PM09 原执行 source | F06 复用既有参数读取、encoder 和静态检查，直接消费同次 PreparedEndpoint 的多 UDP 原数组。接缝实调用及 Lichen/Garnet 正常生产证据分别保留 |

最新源码以 `NewFinalMask`、`UDPMask`、Dial/Listen 替代旧 manager API，仍反向处理和分组。最新 Sudoku wrapper 已移除固定版的 level 参数及末位显式判断，定向检索未见该目录实现 `HandleDial/HandleListen`。本次没有执行最新 Core。固定和最新的 `sudoku/conn_udp.go`、Salamander `conn.go/gecko.go`、UDP header-custom `udp.go/evaluator.go/state.go` 及 `udp_runtime_test.go` 对象相同。新接口和其他 mask、Hop 变更不用于解释固定产物。面板结构直接沿 XUI 已有实现，采用既有 3x-ui 对照记录，无新增面板源码采用。

本次新下载的官方 linux/amd64 ZIP SHA256 为 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`，binary SHA256 为 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，实际输出 `26.7.28/5ca6f4b`。Core-only 实调用、错序恢复、Sudoku 双端拒绝和 standalone 的范围与首反例取 [#2228 任务](workers/hy2-udp-mask-chain-native.md#本人固定-core-实调用)。[官方发布](https://github.com/XTLS/Xray-core/releases/tag/v26.7.28)

SUP3853 采用固定版格式和构造事实，保可完整表达的多层 standalone 原序原值。请求重叠的失败按原 pcap 和三秒窗口记录，正常正例选择请求可区分的双层。位置等可直接判断的拒绝沿固定版，通用动态匹配由 Core 负责。[冻结资格](workers/hy2-udp-mask-chain-native.md#唯一结果与格式资格)

## HY2 单 UDP header-custom #2226

本题首冻结 PM15-2226 在 `fc1bfb2a` 核固定 Xray checkout `5ca6f4b7d4dc20a881d4330e498892697627ec0c` clean，3x-ui checkout `2730e4d071ae7d05225d44930463fccfa89b630e`；网络取得 fresh `a52db8f6ed19384dbc91a6f7e2cf4c09fbe7c2ca` / `83ea59fb693fee1815d867dff4d33028ddaf12a9` 作定向比较，不移动共享 checkout。完整本题支持合同与准确运行边界在[唯一任务](workers/hy2-udp-header-custom-native.md)，原件在 assigned `.local/pm15-2226-first-freeze/`。

| 首冻结实际读取的完整适用单元 | 采用、必要差异及未采用 |
|---|---|
| Xray `infra/conf/transport_finalmask.go` 的 PraseByteSlice、UDPItem/HeaderCustomUDP.Build、完整 item/transform/arg 校验、Mask.Build；`common.go` 的 Int32Range/ParseRangeString | 采用 UDP 的 mode、client/server 单数组和七字段，以及共享解析优先级。UDP 壳不能复用 TCP 的复数二维数组、delay/errors；原 JSON 不按内部默认或解析结果重写 |
| `finalmask/header/custom/{udp,evaluator,state,config}.go` 全文及 udp_runtime_test；实际 Hysteria dialer 与 hub 的 UDP 包裹/QUIC/AuthHTTP 调用单元、finalmask manager | 采用发送/匹配分别建 context、UDP client 测长及 server 的 client-capture 长度 fallback、两模式真实双端语义。matcher 没有地址 metadata；standalone 不是强制 header 认证。复用 XUI 已有纯类型/长度/uint64 校验，不另建 Core 解释器或运行子进程校验器 |
| XUI `export/{endpoints,static,xray_client,hysteria2,hysteria2_native,hysteria2_sudoku_native,vless_header_custom_native,all_clients}.go`、HTTP/原 Blob、FinalMask 编辑/保存/冻结编译及 productionProbeSource | 直接复用同次 PreparedEndpoint/final/member、`hysteria2Query`、`xrayClientParameters`、`encodeXrayClient` 和原 F07/F08。实际 GECKO 文件是 `hysteria2_native.go`，不是指派起点中的 `hysteria2_gecko_native.go`。新增仅本 native 分支与 UDP 壳，原身份/source/资格/provider 不变 |
| 3x-ui `internal/sub/json_service.go` 完整 streamData/tlsData/genHy 及 fresh 对应差异 | 对照完整客户端与 auth/stream/TLS 层次；不复制 GPL 代码、masquerade、global mask merge、listen 猜公开地址、面板默认/随机配置。fresh filter/Hop/verification helper 的调用变化不采纳为本题规则，不宣称其整个框架已读 |

固定与 fresh 的 UDPItem 至 HeaderCustomUDP.Build、PraseByteSlice 逐字相同，udp.go/evaluator.go/state.go 全文相同；common 的相关 range 语义相同，config wrapper 及 Hysteria 周边接口/QUIC/生命周期有变化，按固定版实施，不称整条 latest 相同。比较/hash/diff 在本题 `reference/`。Xray MPL-2.0，3x-ui GPL-3.0；实现直接复用XUI共享校验，并在新增UDP壳保留固定来源/MPL标注；没有引入Core依赖或复制GPL面板代码。

首冻结PM重新下载官方 v26.7.28 linux/amd64 ZIP，实际 SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`，binary `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`，version=26.7.28/5ca6f4b。`seam-r1` 两模式各 0/28/28/0、marker 1/0/0/1；`boundary-r1` metadata 实例语法通过/运行不匹配、恢复成功，standalone 服务端配无 mask 客户端仍成功。共 16 个 Core 子进程退出、两个 marker 关闭。它们仅是本题新 Core 接缝，不是正常 Save/Push/Clients 或 PM 产品终验；不重跑旧 accepted 成果。

当前继任复用上述固定版本阅读/比较原件，没有冒称本轮重新读取整个Reference。精确f10dbe52产品/spec/provider与四材料已独审，focused退出0；W Alder与PM独立预封Rowan已分别完成真实systemd/Agent/正常Save-重开-Compile-Push/原Blob和ZIP双向及有限负控恢复。原Core-only、产品normal与最终PR/accept分别取证，全部精确来源和未完项见Task。

## VLESS 单 TCP header-custom #2222

首冻结原PM15-2222实际核shared fixed Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` / 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的HEAD/clean，并网络核fresh HEAD `a52db8f6ed19384dbc91a6f7e2cf4c09fbe7c2ca` / `83ea59fb693fee1815d867dff4d33028ddaf12a9`；下表和Core-only执行署名归该原PM。原件保于PM私有`.local/header-custom/pm-first-freeze/`，不交Worker读取。继任PM3739另核fixed HEAD/clean及SUP八源hash，亲读固定Build/packet/transform/evaluator/TCP/state、TCP manager/dial/listen与fixed/fresh 3x streamData/genVless，读范围与版本在SUP包`pm3739-native/verification.json`；不冒原PM执行，不改shared checkout。完整公开采用/支持合同见[Task](workers/vless-tcp-header-custom-native.md)，Worker仍自行实读对应源码并记录采用。

| 完整适用来源单元 | 实际采用及未采用 |
|---|---|
| 固定/fresh `infra/conf/transport_finalmask.go` 的 TCPItem/HeaderCustomTCP/Build、CustomTransform/arg/item-validation/Build helpers | 两固定单元完全同文，采用八字段/三数组的真实解析与默认行为，成品保原值/次序，不复制整个 Core 依赖或解释器 |
| 固定 `header/custom/{config,tcp,evaluator,state}.go`；完整 metadata/tcp_runtime tests | 采用双端交错顺序、capture/reuse/transform与错误响应语义；fresh tcp.go/evaluator全文相同，metadata test差异仅wrapper API适配，不扩为全Core相同。metadata属于本端连接上下文，同源不提供真实客户端/NAT对应关系，按 SUP3734 精确限制，不猜映射 |
| 固定 TCP manager/listener、TCP dialer与hub包裹单元；WS/gRPC/XHTTP 的 TCP mask/security 实际分支 | 保原公开transport/security/flow范围；XHTTP单[h3]走UDP不消费TCP mask，原精准排除继续。Core-only原场仅RAW/none；后续Worker RAW/TLS及PM独立Ilex WS/TLS已分别通过正常用户链，来源/版本与未测组合取Task |
| 3x-ui fixed/fresh streamData/genVless与直接TLS/REALITY处理单元 | 对照原生完整outbound与同层finalmask；直接复用XUI现provider、公开投影和encoder，不复制全stream、global merge/default/随机身份/更宽协议。fresh新增filter/UDPHop仅观察调用，本题不采用，未声称helper或其全框架已读 |

Xray MPL-2.0、3x-ui GPL-3.0。1490的必要source-derived适配在vless_header_custom_native.go明确标固定Core精确文件/单元及MPL：只保类型、长度、纯uint64静态事实及literal测长，不生成transform/random/capture动态bytes或重写mask。直接复用原XUI四个private helper/encoder；没有引入Core依赖、完整解释器或GPL面板代码。当前PM本人已全文审此适配及后续真实provider/ZIP测试delta、完整四材料与Pine/Ilex断言，再自构建完成独立正常链；材料唯一三键及source-derived transport修正不改变原业务值。

官方 v26.7.28 linux/amd64 archive digest与实际SHA256为 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`，binary为 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`；实际26.7.28/5ca6f4b。rich双向/两方向错误/原文件恢复、metadata反证，以及errors-only合法metadata的原始服务端错误字节均在Task指向的本人原件。配置解析、源码比较和Core-only结果不代表XUI正常链或产品验收。

旧任阅读/执行签署的完整原版在 [基线 Reference Notes](https://github.com/wcyws/xui/blob/0e390dc9e2ea5d529d919fdbfead40383f452f22/docs/pm/PM15/REFERENCE_NOTES.md)，不作为本任读验或当前许可；以下有效专题继续按原任务定位，不重验旧矩阵。

## 已交 HY2 GECKO native #2208

PM15-2208 在 assigned 初始9ae2a096本人核原authority SHA256/区间与当前live0.165.0，实读完整适用spec、F01 PreparedEndpoint/source/member/资格/TLS、F04/F06/F09/F07/HTTP/正常Clients Blob、productionProbeSource及正常Save/Compile/Push材料的受影响源码。只读shared Xray-core固定5ca6f4b7d4dc20a881d4330e498892697627ec0c与3x-ui2730e4d071ae7d05225d44930463fccfa89b630e；采用与材料、PM派前独立input/expected和首接缝的准确证明边界取[唯一任务](workers/hy2-gecko-native.md)。

| 实际来源/完整相关单元 | 直接复用及必要差异 |
|---|---|
| Xray infra/conf/transport_finalmask.go Salamander声明/Build、common.go Int32Range；transport/internet/finalmask/salamander/config.go与conn.go两端构造 | 正packetSize构建GECKO，正范围1..2048、字符串左右排序而输出原值；client/server相同构造，完整PSK保真。不引整个Core或升级，标准URI不假装支持GECKO。 |
| 3x-ui internal/sub/json_service.go streamData/genHy | 完整native与settings.version/address/port及transport auth/TLS层次适用；不复制服务器masquerade、全局mask合并、listen猜地址、UDP Hop等新规则。 |
| XUI现有F01/private PreparedEndpoint、HY2/TLS参数、F06封装、F09/F07/HTTP/Blob及tracked static-links-proof正常生产链 | 直接保同次final/member、selectedFrozen.Draft、Binding/B/A/runtime和同次文件；必要差异只有GECKO native不经过不可表达它的标准URI，不清业务blocked、不另读源。旧VLESS/标准HY2结果保持。 |

SUP固定/latest比较来自原authority reference/comparison.json与定向diff：Xray1576e795的Salamander.Build/conn不变，wrapper接口演进；3x-ui c621ba90新增UDP Hop/服务器mask筛除，不改变本单GECKO表达选择。源码比较/实读不是产品运行。PM自己的新Core双端范围配置首载荷/错PSK拒绝/恢复成功、整数config-test在 .local/hy2-gecko-native/pm/seam/run-1/；全部新PID退出。这仅核表达接缝，未经过正常Save/Push/Clients，不冒独立亲验能力通过。Worker已在本题原任务署名实读版本与实际采用差异；完整spec/source/diff/provider-consumer与独立输入断言由PM再审。PM派前不同Bamboo新p1经正常Save/同DB-key重开/Compile/显式Push/Clients原Blob直接官方Core双向载荷、错PSK拒绝/恢复及source/资格/URI/ZIP边界通过，证据及本地proot桥准确限制取同一任务；不把首接缝或旧native证明冒新亲验。

## 既有 VLESS Encryption 静态导出 #2171

PM15-2171 本人按 [唯一合同](workers/vless-encryption-export.md) 读取 final source/F01/F04/F06/Base64/ZIP、原 HTTP/root 与真实 productionProbeSource。固定 Reference 实读方法、文件 hash 和两版本比较在本题 `.local/pm15-vless-encryption-2171/intake/reference-read.json`；文件 hash 标识来源，不表示全文审过整个文件或 Core。

| 固定来源 / 完整相关方法及 caller | 采用与拒绝 |
|---|---|
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 与26.9.9 `52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120`；vlessenc/curve25519/mlkem768 CLI、infra/conf/vless.go 两 Build 加密分支、ServerInstance.Init/ClientInstance.Init/ParsePadding、两 handler 的实际 Init caller | 直接采用官方解析及标准 crypto/ecdh、crypto/mlkem 公开派生；保模式和实际 key 顺序，采用官方0rtt/default client padding，不复制服务端 seconds/响应 padding。六个关键文件两版本同文；conf 差异只补 legacy vnext 向 transport 检查传值，本 native 用 flat settings。不引整个 Core 或自写密码算法。 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`；GetNewVlessEnc/deriveVlessEncModes/parseVlessEncAuths、controller route/handler、InboundFormModal pair caller、SubService.genVlessLink/SubJsonService.genVless | 已有分享/native 消费 public encryption；XUI 从本次 final 派生即可。拒绝 paired store、新 generator endpoint/UI、GPL 业务/UI 复制、额外 Vision/transport 范围。 |

PM 派前不同 Juniper/Saffron input/完整 native oracle 由独立标准库程序生成并封存；两个新官方发行包经 GitHub asset digest、实际 binary version/hash 核验，官方 CLI 的四次确定输入派生与原封存 public oracle 一致。源码实读与预期来源核对之外，PM 已以原封存输入、新 DB-key/profile 和自构建正常生产独立亲跑两组 Save/Push/原 Blob、真实握手/负控及同库重开通过，原 seal 零修订；实际原件、命令及限制只在[本题 PM 验收](workers/vless-encryption-export.md#pm-独立验收结果)/Issue 记录。旧 raw/transport/native/ZIP 证据保持原版本，不冒充本题证明。

## 普通 VLESS 整份保存配置复用 #2121

PM15-2121 本人在 assigned 初始 `2b099a476ed734d6276230355c025590a667a8ef` 实读本题派单、启动链、适用 spec 与真实 node snapshot/current/两实例化分支/NodeClone、PM17 Document-Patch-Replace-GetTx-SaveTx、PM02 新记录/PM10 pure Tx A、HTTP/root/REST/TemplatesPage/NodeClone/原 Xray Save-Frozen 消费链。共享两 checkout 固定 HEAD/clean 已本人核，实际文件/ranges/hash 记录在 assigned `.local/vless-node-reuse/reference-read.json`；实读不当产品运行证明。

| 固定 Reference / 本人实读 | 采用与拒绝 |
|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada`；config-profile.service get/list/create/update/updateTransactional、repository 对应持久方法/includeInbounds/includeNodes，nodes.service createNode、repository create/findByUUID/addInboundsToNode、Nodes/ConfigProfiles/关联 schema | 配置定义、Node 元数据、成员分离与明确持久读写；不采 live Profile/finalJSON/startAllNodes/startNode/cache/cleanClients/healing/sort/trim/分步遗留；XUI 独立快照来自 PRODUCT |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`；完整 inbound-clone.ts/coerceInboundJsonField | 显式独立操作与原编辑器；不采 JS JSON clone/空 fallback、清 clients-listen、随机 port/disabled/流量清零 |

普通 gate 的最小共享组织由 Worker 自主，不能全局 supported(protocol) 加 VLESS。PM 已在创建 Worker 前独立封存不同输入、十一完整 typed Document/八完整 full12 literal 和新 DB-key；只读复用 #2119 typed-zero/control/full12/schema 组织，不用 actual/new helper 倒填预期。完整行为、状态与运行证据唯一在 [本题合同](workers/vless-node-reuse.md)，原 #2119/其它 accepted 证明保持各自版本。

## 普通 VLESS 单出站模板 #2119

PM15-2119 本人在 assigned `8711f7ee9eacb4d122aded4a0c50b8991f516306` 核五原派单、完整启动链/适用spec及实际 snapshot/Tx/HTTP/REST/TemplatesPage/pure/普通reader/原Save/Frozen/store provider。共享 `supported` 服务 nodeProtocols，单出站资格须独立 ordinary matching；该 #2119 时点原 node模板/NodeClone 两inbound/六outbound；当前 ordinary 整份资格取 #2121，原事务和身份边界保持。固定 Reference 三 checkout/HEAD/适用完整函数及选择列在[唯一任务](workers/vless-outbound-templates.md#固定-reference-与选择)，实际 source hashes 在 assigned `.local/vless-outbound-templates/startup/reference-read.json`；选择明确持久定义/独立实例、目标准确tag、原编辑器，不采live profile/finalJSON/healing/rename-delete传播/JSON clone/自动Apply。

PM派前独立编写Juniper/Marigold/Opal/Saffron/Larch、12完整Document/9full12/5snapshot及安全metadata/current转换，封存本人新DB-key/source/hash，未从actual或新helper倒填预期。原PM随后完整审spec/finaldiff和Worker全source/input/assertion，首次正常production已通过；30封存文件及原source/seal零修订。root继任核实际版本、原audit/result/cleanup、产品与原成功运行source hash及DB-key保全，复用该首次结果，不重造首次或重跑旧矩阵。完整实际输入/证据及边界取[本任务PM验收](workers/vless-outbound-templates.md#pm-独立验收与交付)。固定Reference比较和旧#2117/全部模板/Clone证明按未变版本复用。

## 已有配置目标显式整份模板替换 #1997

PM15-1997本人从assigned基线f635057c读原assignment/intake/path-audit/cycle、实际启动链/current与PRODUCT/ARCHITECTURE适用段；三行原源/MD八字段逐字核对，完整适用catalog/API与直接provider/consumer本人实读。F04/instantiateNode/readNodeSnapshot/types、现HTTP decoder、TemplatesPage/REST、Patch/copyDraftTx/GetTx/SaveTx、全部Binding ListByNodeTx、原同root/router、Xray Save/Clients Assign/CompileFrozen/BuildNodeIR已有，无新增provider/tx/迁移必要。完整范围/input-oracle/材料只有[node-template-replace](workers/node-template-replace.md)；阅读不当产品PASS，原件在本人 `.local/node-templates/replace-intake/`。

| 固定Reference/本人实读 | 采用与拒绝 |
|---|---|
| remnawave/backend b22970cc88481a7e278b5767721672a18f8b2ada；nodes.service.ts完整updateNode、repositories/nodes.repository.ts findByUUID/update、dtos/update-node.dto.ts | 显式配置选择、Node元数据与配置/成员分离；拒绝remove/add成员、live profile引用、trim元数据、自动startNode/cache/events及分段写入。XUI沿全Binding空与原中心四组保存/显式Push。 |

共享checkout固定HEAD/clean只读已核。Worker已本人读源码/Reference并回执原冻结及后续实际取版，独立实读材料已核，不冒用本人的或旧accepted回执。普通selector presence/DTO/Go/React组织据真实decoder/provider自主择优；只新显式分支，原三字段guard保留。PM完整实读固定实现/tests/原两proof扩展后，独立新literal/freshDB-key与替换前完整oracle亲验27阶段、全15表完整schema及原两P0消费者/target写后SQL零partial-retry通过，三Go/REST-page/TS/正常build exit0；实际输入/命令/结论只在本任务PM节。不重跑原1993/1995accepted矩阵，源A复制与本题保目标A分开，polling/snapshot/Profile/renderer/HY2Auth限制保持。

## 新 Node 与完整保存配置克隆 #1995

PM15-1995本人在assigned初始f56685670503a104094996dca78473d43a8820aa实读原assignment/cycle/path-audit/fresh-public-state，实际CSV/MD15行与baseline完整原行相符；C10-F03源/镜像6个字段措辞与缺Paths/Worker task按真实原Replace合同整理。本人核NodeCreator/NodeRepo、F21/GetTx/SaveTx/Replace/copyDraftTx、完整nodeProtocols/Document、独立A repo/setter、root/router/正常Nodes与原Xray/Clients/Compile消费者。原缺Node/F21/A Tx已由同一真实consumer的附属能力实现，原standalone保持。PM另读固定22产品路径、授权三报告测试diff与26最终Worker路径、tracked工具输入/oracle，并独立执行新literal/fresh DB-key完整关键链；26阶段/31子命令、九Go包无skip、REST-page/TS/normalbuild通过，不把阅读当执行证明。本人hash/环境/持久列表/原Issue与分页GitHub只在assigned `.local/node-clone/intake/`，完整合同/输入/oracle/命令只有[node-clone](workers/node-clone.md)。

| 固定Reference/本人实读 | 采用与拒绝 |
|---|---|
| remnawave/backend b22970cc88481a7e278b5767721672a18f8b2ada；nodes.service createNode、nodes.repository create/findByUUID/addInboundsToNode、schema Nodes/ConfigProfiles/ConfigProfileInbounds/ToNodes | 元数据、配置及成员分离、持久读回适用；不采自动startNode、trim地址、实时Profile/cache/squad或分步遗留 |
| 3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e；完整inbound-clone.ts与coerceInboundJsonField | 独立配置复用与成员分离；不采清clients/listen、随机port/disabled/计数重置、JS JSON clone或空配置fallback |

共享两个checkout固定HEAD/clean只读，本人实读不冒用Supervisor/旧accepted回执。普通DTO、schema、安全错误/Tx adapter与Go组织依据原provider择优；clone只复制中心A配置而旧SetNodePolicy继续保存后同步。Worker已本人实读完整直接provider/consumer/Reference并回执实际冻结及后续PM文档版本；PM独立亲验另用全新literal/fresh DB-key，原polling/snapshot/原限制保留。实际输入和完整命令/原件索引在PM assigned `.local/node-clone/`，原Issue #1995/PR #1996给精确验收与资源收口，不重验accepted旧矩阵。

## 整份 node 保存模板 #1993

PM15-1993 在 assigned `62bb6c29cf9aa80ca0a5119c1c4fff9e40a350c6` 本人实读当前文档链/授权五文件/完整适用15行 catalog 与六模板 API、旧两类型任务及原 provider/consumer。GetTx/SaveTx/四组 Patch/copyDraftTx/全 target Binding reader/root、完整 TemplatesPage/REST arm/原 Xray Save/Clients关联/CompileFrozen身份投影均已核；原证据按未变版本复用，不把实读当产品验证。实际路径/hash/范围在 assigned `.local/node-templates/preflight/provider-consumer-read.json`，当前完整产品合同与证明输入/oracle只有 [node-templates](workers/node-templates.md)。

| 固定 Reference / 本人实读 | 选择与原因 |
|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada`；config-profile.service get/list/create/update/updateTransactional，repository create/findByUUID/update/getAll/getByUUID及includeInbounds/includeNodes，converter/entity、ConfigProfiles/ConfigProfileInbounds/ToNodes模型 | 配置定义/节点关联/身份分离与真实保存查询适用；不采 finalJSON来源、排序/healing/清clients、cache/squad、关联重建或更新模板自动 startAllNodes。XUI未配置target可直接保内部集合ID/tag/引用。 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`；inbound-clone.ts全文和 coerceInboundJsonField | 独立配置与成员分离适用；XUI独立GlobalClient/Binding故不采其UUID跨node理由、清listen/默认disabled/随机port/计数重置、JS JSON clone/fallback空配置。 |

两个共享 checkout 固定 HEAD/clean 已核、只读。普通新 node schema/DTO/空值/错误沿实际 typed 保存/原 decoder 择优冻结，不索 Supervisor 逐字段批准，不加通用校验/克隆注册层。Worker 必须本人实读并回执实际冻结版本，不能冒用本人的或历史回执。产品654e6b21/task143b9456完整 fixed diff/runner-input-oracle已审；PM本人51字段全部新literal/fresh DB-key正常embedded SPA的38阶段完整版本链、原Save/Clients关联/新Controller-browser两P0身份Compile、SQL500全15表零partial与相关三Go/REST-page/TS/正常build已通过，实际原件与限制取唯一任务；旧1990原271+16附录/184源映射与旧固定消费者保全，不重跑 accepted 网络矩阵。

## 两P0已保存入站模板 #1990

PM15-1990在assigned初始`c608471af4caf4fb40805217f4c5d15210c513d1`完整读原assignment四文件/公开Issue、当前启动链/适用产品架构/catalog双镜像/六API，以及#1988模板和#1962入站Copy完整适用合同；实际同库模板仓储、GetTx/SaveTx、Patch适配、全部Binding读取、pure深副本、HTTP/root/REST/Templates与原Clients身份投影已读。本人source/hash/实际Reference版本与public/runtime/allowlist原件在assigned `.local/inbound-templates/preflight/`，固定产品与任务已精确集成，PM独立完整读diff/实际provider-consumer及runner输入-oracle，用自己的全部新literal/fresh DB-key亲跑正常Controller/SQLite/嵌入SPA两P0和SQL失败，48阶段完整15表/schema核对通过；新合同/材料/边界只有 [inbound-templates](workers/inbound-templates.md)。

| 固定Reference | 本人适用完整函数/直接provider | 采用/拒绝 |
|---|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | config-profile.service get/list/create/updateTransactional；repository create/findByUUID/update/getConfigProfileByUUID；converter/entity与ConfigProfiles/ConfigProfileInbounds/ToNodes模型 | 配置定义/节点关系/身份分离与真实持久查询；拒绝finalJSON来源、清clients/healing、cache/squad/联动删改和自动startAllNodes |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | inbound-clone.ts全文及dbinbound.ts的coerceInboundJsonField直接provider | 独立配置复用与成员分离；拒绝清listen/默认disabled/计数重置/随机port/普通JS JSON clone和输入兜底 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | InboundDetourConfig/Build和dialer.go显式DialerProxy查outbound handler | 入站配置与dialer tag/default ID分离，只覆盖独立副本中的明确映射；原renderer/Core/网络行为保持 |

共享checkout只读、HEAD/clean/hash已核；Worker必须自己实读并给实际取版/集成回执，不能冒用本人的或历史回执。原#1988/#1962与静态raw/transport/Base64/native/ZIP的已交证明按固定未变版本复用，accepted不唤醒；#1988最终202文件66255193bytes及#1986 PM134/Worker169稳定映射保持。新PM亲验用全部新literal/真实Client与fresh DB-key，材料与原结果发生后落唯一任务，不把源码阅读当验证。

## 六类保存出站模板 #1988

PM15-1988本人在assigned初始48b69413875d407cab80ddd8285bf3e3bc33a18c核原四件派单、完整产品/框架/current及适用catalog双镜像/edges，实际source/pure/Tx/Patch/HTTP/root/REST/原表单消费；共享Reference三checkout clean/固定HEAD已核。本人完整读固定末旧stack六源码及五原PR/Issue，SHA256与原Git对象相同，已在[#1988](https://github.com/wcyws/xui/issues/1988#issuecomment-6081498170)登记继承/保全并关闭重复候选，五heads仍保留。记录在本人 `.local/outbound-templates/preflight/reference-read.json` 和 `legacy/source-verification.json`，完整冻结/新输入亲验只在 [唯一任务](workers/outbound-templates.md)。PM已完整读固定产品69364ba6及prepare.go/run.mjs，集成15c7d4e6后以19字段全部不同的新p2输入亲跑正常Controller/SQLite/embedded SPA退出0；原typed/认证、CRUD与旧实例独立、SQL回滚、原Save/新进程重开Compile/显式route和15表其他非零状态已核。精确结果/命令/限制取唯一任务，合并/Role/资源终态取#1988。

| 固定Reference | 本人适用完整函数及直接源 | 采用/拒绝 |
|---|---|---|
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | config-profile.service get/list/create/update；repository对应持久方法/entity/converter；ConfigProfiles/Users/UserTraffic模型 | 定义与身份分开、明确持久查询；拒绝finalJSON来源、自动startAllNodes/cache/squad/实时Profile引用及排序/rename联动 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | OutboundsTab175–285及originalOutboundIndex | 明确target候选/append/原edit；拒绝普通JS JSON clone、rename/delete传播、首出站重排及自动应用 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | OutboundDetourConfig/checkChainProxyConfig/Build；AddHandler/default、routedDispatch与dialerProxy tag | 保原ID/tag与显式/隐式默认区别，不改renderer/Core；不据保存/Compile宣称运行或新协议网络效果 |
| 原模板stack `47ff23b6a00ccb0aa28057f95009170b7ad55881` | 五字段entity、全部CRUD与tests、3006/create_templates精确原SQL | 选择性适配真实CRUD与SQL身份，版本/source/typed快照放原payload；拒绝机械合旧平台/泛化反射防御，未接线候选不当accepted |

Worker自己的实读与原冻结/route/current实际集成回执已核。PM新p2原始证据为assigned `.local/outbound-templates/pm-p2/pm-capability-evidence.json`及run/逐阶段15表、HTTP、完整原source与编译产物；源快照/原认证与local/保存/Compile分开，normal polling在原无效private-key解析处失败尚未网络，无Core运行/部署。必要证据收口时迁稳定role-resources；旧#1965及全部已交导出按未变版本复用，不重复验收或唤醒accepted。

## 多 Client 静态文件 ZIP #1986

PM15-1986本人核实际assigned/冻结基线、shared两checkout clean/固定HEAD，完整读取原派单与Issue、当前共享source/格式/身份/限制正文及真实F09/provider/HTTP/root/REST/Clients/runner；Supervisor和旧accepted回执仅定位，不冒用本人实读。实际源码hash/范围在本人assigned `.local/all-clients-export/reference-read.json`，完整新合同和独立新p2亲验路径只在 [唯一任务](workers/all-clients-export.md)。本题实现与PM本人独立新p2正常Controller/SQLite/原Push/嵌入SPA同ZIP、原文件字节/认证隔离及固定Xray两个marker已通过；执行证据在本人同题pm-capability-evidence.json及唯一任务，Worker自己的实读/固定产品p3材料分别取该任务的Worker节。

| 固定Reference | 本人适用实读 | 采用/拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | internal/sub/service.go inboundLinks；frontend/src/hooks/useClients.ts exportClients；frontend/src/utils/index.ts FileManager | 明确各身份结果和同次Blob；拒绝email normalize/fallback host/跳过失败/public订阅，不把单项下载当ZIP证明 |
| Go1.25.0 本机标准库 | archive/zip/writer.go NewWriter/Create/CreateHeader/Close全文 | 原UTF8字节顺序entry、成功Close后发布；不引第三方归档、密码或持久库 |
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | main/run.go executeRun/startXray；outbound默认handler；TLS verifyPeerCert/GetTLSConfig | 解出的完整原native直接config-test/run/marker，leaf pin和正常CA/SNI按原语义；不改Core或文件迁就 |

原raw/Base64/native的有效比较和已交矩阵按未改版本复用。新ZIP内层保三格式原字节，native pin与官方HY2 URI CA界分别保持；Worker也读适用全文并记录自己的commit/hash/采用拒绝。PM已在本人assigned新私有输入亲跑同一已交runner，实际exit0、两原文件hash不变、原source/stat成员对应、export零写与独立poll写/端口退出已核；源码实读、Worker执行和PM亲验分别取证。

## 单连接 Xray 客户端 JSON #1984

PM15-1984本人核实际assigned/clean140a8f6、原派单四文件、shared两checkout clean/固定HEAD，并实读当前provider/renderer/HTTP/REST/dialog及下列源码；原accepted包仅定位和有效比较。本人hash/范围在assigned `.local/xray-client-json/intake/reference-read.json`。完整新格式及native例子只在 [唯一任务](workers/xray-client-json.md)；原源码实读与PM独立运行证据分开，实际新p2结果见该任务的PM亲验节。

| 固定Reference | 本人实读 | 采用/拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | internal/sub/default.json全文；json_service.go constructor/GetJson/getConfig/tlsData/realityData/genVless（840）/genHy（940）/streamData（681） | 采用完整客户端配置及auth/transport/security层次；拒绝模板默认10808/10809、DNS/direct/block/stats/routing、猜SNI/SID、全stream/masq复制与公网缓存 |
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | infra/conf vless/hysteria/socks/transport_internet/transport_method/transport_security/transport_finalmask；TLS verifyPeerCert/GetTLSConfig、Hysteria auth/dialer、outbound manager/dispatcher | 单简式VLESS endpoint、HY2 settings.version/address/port与hysteriaSettings.auth正确层、原extra替换/数值保真、单默认出口。native leaf pin命中先于CA/SNI，无pin正常CA/SNI；不输出allowInsecure=true或server clients/key/证书/masq |
| 官方HY2 app/v2.13.0 `ca8fbd874fd6ca82413948de6dc5924405e103e1` | 原只读client.go snapshot fillTLSConfig/parseURI | 旧URI消费者正常CA/SNI加pin，与本次固定Xray native pin区分；不作为本次native执行者，不重跑旧矩阵 |

PM已在本题独立新p2从正常Clients取得两个原Blob，逐一核完整任务literal/原请求/预览与hash，再直接固定Core config-test/run，两次marker及原runner退出0。VLESS无pin走正常私有CA/SNI，HY2新证书实际native leaf pin不供该CA；HTTP/export零写、原poll独立2写、真实Push持久来源、PID消失和端口释放已核。两shared checkout及原实读文件hash保持，原源码实读不替代执行；完整能力证据取pm-capability-evidence.json与唯一任务，产品/Role终态取原Issue。

## 静态订阅文件整体导入 #1982

PM15-1982 本人 fresh 核实际 assigned/基线、shared 3x-ui/Xray clean/HEAD，并读本次实际源码；原 Supervisor/Reviewer/accepted 包用于定位和有效比较，不冒用其本人阅读。精确 hash/范围在本人 assigned `.local/subscription-file-import/reference-read.json`，完整固定 v2rayN 归档在本题私有 reference 目录；shared Reference/原客户端保持不动。

| 固定 Reference | 本人实读 | 采用/拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/sub/controller.go:448–507` 的完整 LF 列表 StdEncoding | 只采用整体 RFC4648 padded Base64 包装，无外层 LF；拒绝公网路由、统计头、自动格式及回写 |
| v2rayN7.25.4 `7d6a967c18c697f28dc6917122ed3a4993fcf336` | 原 ConfigHandler AddBatchServers/common、FmtHandler、Utils Base64/IsBase64/query，原协议 Add、InitApp/ProfileItems、SqliteHelper/ProfileItem | 完整 Blob 原文本直接进入原批量方法，原 SQLite InsertAll/SaveConfig 后持久 readback；禁止 harness 预解码/手造 Profile。HY2 auth/PSK TrimEx、清 ALPN、pin→AllowInsecure 原限制如实保留，不改来源迁就 |
| 同固定 v2rayN / Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | VLESSFmt/BaseFmt/Hysteria2Fmt、CoreConfigContextBuilder、CoreConfigV2rayService/V2rayOutboundService；原 source/TLS/transport 比较复用 #1978/#1980 | 从真正持久导入的代表 VLESS 用原生成链运行 pinned Xray；私有 CA 另供、proot/service bridge 的隔离范围不变，不称所有 HY2 参数或历史网络全矩阵再次验证 |

普通格式细节与完整行为在 [唯一任务](workers/subscription-file-import.md)。PM已在独立新p2正常Clients同Blob完整输入原AddBatchServers，核导入自然退出后真实SQLite两Profile，并从持久VLESS走原ContextBuilder/Generator/Xray marker，真实runner退出0；431个原归档文件前后未改。独立输入/CA/readback/trace和原consumer限制取本题pm-capability-evidence.json及任务亲验节，原实读不替代执行。实际REST只接受raw文件名的漏项由decision985窄扩后修复，其他解码条件保持；首次Worker失败p1与后续成功p1b/PM p2分开。

## VLESS WS/gRPC/XHTTP #1980

PM15-1980 本人核两个 shared checkout clean/HEAD，实际读下列固定源码与真实生成调用；原 #1978 Reviewer/static raw 包仅作已交来源与定位，不冒用其阅读。新文件 hash、实际范围和入口在本人 assigned `.local/vless-transport-links-1980/reference-read.json`，完整原 v2rayN 归档在本题私有 reference 目录；未改 shared Reference/客户端。

| 固定 Reference | 本人实读 | 采用/拒绝 |
|---|---|---|
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | infra/conf/transport_internet.go 有效 method/network/config 优先级；transport_method.go WS/GRPC/SplitHTTP/XMUX 与 extra Build；transport/internet/websocket、grpc、splithttp 的 config/hub/dialer 适用正文 | 采用真实 alias、peer path/host/service、有效 extra 替换后外层 host/path/mode 优先；gRPC 调优与 WS heartbeat 是本地值，不要求对端相等。拒绝 WS+REALITY、不能完整 URI 表达的 headers/downloadSettings，不能合并已遮蔽 XHTTP 外层高级字段。 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | frontend/src/lib/xray/inbound-link.ts WS/gRPC/XHTTP/extra 分支 | 采用参数名称/交互定位；拒绝 fallback host/port、清参数和更宽 encryption/flow，不用它代替 Xray 生效语义。 |
| v2rayN7.25.4 `7d6a967c18c697f28dc6917122ed3a4993fcf336` | VLESSFmt/BaseFmt Resolve/query；Utils.ParseQueryString、Extension.TrimEx；V2rayOutboundService WS/gRPC/XHTTP；AppManager.InitApp/ConfigHandler、CoreConfigContextBuilder 与 CoreConfigV2rayService 原生成入口 | query 一次 decode，TrimEx 会改变 host/path/serviceName/authority/mode 的首尾空白则精准 unsupported；XHTTP JSON extra 原传给 Core，gRPC 采用 Config 本地默认60/20/false/0。完整原 Config/ContextBuilder/Generator 已用于同 Blob 三行真实连接证明，不手造 outbound 或改客户端。 |

字段/unsupported 和最小真实材料只在 [唯一任务](workers/vless-transport-links.md)。PM 在本题私有目录构建固定原 ServiceLib（0 warnings/errors），实际走原 Resolve/InitApp/Config/ContextBuilder/Generator：WS 首尾空白会被 TrimEx 改值，gRPC 内部保留字符与原本地60/20默认保留，XHTTP extra 的 int64 最大值、false/0保持；原始生成 config/Profile与日志见本题 `pm-consumer-contract-verification.json`。这些消费者合同验证与产品连接证明分开保存。PM 已在本题全新私有 p2 通过正常 Push/Clients 同 Blob 三行走固定原 v2rayN 完整生成与 Xray 到达三个 marker，原 ServiceLib 的209个文件运行前后与固定归档 hash 一致；真实结果在 pm-capability-evidence.json 和唯一任务。私有 CA 信任由 SSL_CERT_FILE 另供，不由 URI 建立。原 source/身份/current/HTTP/root/同 artifact 合同和 #1978 已验结果继续复用。

## 两P0 raw静态链接 #1978

PM本人核shared两checkout clean、精确commit和相关文件SHA256，原12份在线source snapshot hash与facts匹配；实际读源码/调用，复用定位而不冒用Reviewer回执。原snapshot在 `/work/xui/.local/supervisor-static-links-20261009/review/sources/` 只读，文件hash/固定URL入口取facts.online_source_snapshots；本轮具体读取/工具配置证据在PM `.local/static-links-1978/`。

| 固定Reference | 实读入口 | 采用/拒绝 |
|---|---|---|
| Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | infra/conf/vless.go、hysteria.go、transport_security.go、transport_finalmask.go；transport/internet/tls/config.go pin/ALPN、hysteria/hub.go h3、finalmask/salamander/config.go/salamander.go | final clients优先/flow继承、decryption none范围、标准X25519公钥派生、原ALPN、native leaf pcs和官方HY2 CA差异、Salamander原>=4bytes。packetSize正值已是GECKO，不能当标准Salamander静默导出。 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | frontend/src/lib/xray/inbound-link.ts common/VLESS/HY2/resolveAddr，hosts/host-link.ts | 借其参数分支/分享交互定位；拒绝address/443/REALITY target/首shortID猜测、直接publicKey照抄、userinfo未逐component编码、GECKO/fm泛兼容。XUI显式advertised/TLS并精准unsupported。 |
| v2rayN7.25.4 `7d6a967c18c697f28dc6917122ed3a4993fcf336` | VLESSFmt.cs全文、BaseFmt197–354、Utils182–225、CoreConfigV2rayService1–78、V2rayOutboundService147–375/499–619及ProfileItem；Hysteria2Fmt Resolve/query/pin/obfs | VLESS主消费原Resolve→真实CoreConfig生成；RAW tcp别名、flow/TLS/REALITY和query一次decode，空格%20/字面+%2B。HY2 PSK TrimEx、pin→AllowInsecure是反证，不更改源身份适配它。 |
| 官方Hysteria app/v2.13.0 `ca8fbd874fd6ca82413948de6dc5924405e103e1` | app/cmd/client.go snapshot360–425/517–655：fillTLSConfig、parseURI、Config fillers | HY2完整auth/obfs/userinfo/query原解析为主消费，实际连接marker；pin callback仍正常CA+SNI验证，私有CA额外信任必须披露。官方未消费customALPN/GECKO范围，给字段unsupported。 |
| mihomo1.19.32 `88dcbf7f1614a67c3b36b848ee3592dfa92ada36` | common/convert/converter.go HY2分支72–119 | URL.User.String已转义文本当password是保留字符反证，不能宣称所有Mihomo可用，也不改auth/另设认证库。 |

PM另从固定 commit 取得完整 v2rayN 原 ServiceLib，实读 CoreConfigContextBuilder、AppManager.InitApp、ConfigHandler.LoadConfig 及原 inbound/routing/DNS/template 生成链，用私有 .NET SDK10.0.401/runtime10.0.12 构建原库（0 warnings/errors）。PM独立运行现产品，直接消费真Clients下载的同Blob文件：原VLESSFmt.Resolve→InitApp/真实Config→CoreConfigContextBuilder→GenerateClientConfigContent，确认UUID、最终端口、vision、TLS/SNI/ALPN及pin进入真实outbound并由pinnedXray访问marker；官方HY2原Config/client消费同文件另一行并访问marker，完整auth/PSK首尾空格保真，私有CA额外信任明确披露。官方 Xray/HY2 二进制真实 version/commit 与 hash、私有工具路径存于本题 `.local/static-links-1978/consumers/versions.json`。

比较已有效，无重复全局选择。完整合同只有[唯一任务](workers/static-links.md)，PM真实文件消费与只读/来源反证已完成，精确新fixture及结果见唯一任务；源码阅读和准备阶段仍仅是实施依据。

## 六非Relay跨节点出站复制 #1965

本人PM独立核两checkout clean、实际commit与manifest相符；逐文件SHA256及范围在本人树`.local/cross-node-outbound-copy/reference-read.json`。不沿用Reviewer阅读回执，不修改shared Reference，不复制Reference实现代码。

| Reference / commit | 实际读取 | 采用与拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `frontend/src/pages/xray/outbounds/OutboundsTab.tsx:175–270`；`outbounds-tab-helpers.ts`、`frontend/src/lib/xray/inbound-clone.ts`全文 | 采用从目标配置取得候选dialer tag、显式独立append/原编辑入口及另行保存；拒绝普通JS JSON clone精度损失、清身份/默认disabled/随机port、rename传播、删除清理、首出站重排、订阅/多目标/直接Push。它没有证明XUI同款跨节点已保存出站能力。 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `infra/conf/xray.go:210–239,285–350,672–696`；`transport/internet/dialer.go:260–286`；`app/proxyman/outbound/outbound.go:80–118`；`app/dispatcher/default.go:436–490` | 核sendThrough/stream层次、dialer按tag取handler、首handler成为默认和无显式route时使用默认。采用graph ID与dialer tag分别显式映射，如实说明Normalize排序可能改变隐式默认出口；不扩Core/网络/默认策略实现。 |

源码仅从`/work/xui/reference_projects/{MHSanaei__3x-ui,Xray-core}`只读。官方同固定版本[dialer lookup](https://raw.githubusercontent.com/XTLS/Xray-core/5ca6f4b7d4dc20a881d4330e498892697627ec0c/transport/internet/dialer.go)、[默认handler](https://raw.githubusercontent.com/XTLS/Xray-core/5ca6f4b7d4dc20a881d4330e498892697627ec0c/app/proxyman/outbound/outbound.go)亦本人读取；不运行Core或网络。

历史节点默认Freedom意图来源为原报告第4节追到规划提交`8d25ad1b`与纯值合同`0921f53a`，生产缺Draft为空、Normalize/compiler没有自动补Freedom。此次六类单值构造不具target集合状态，不能据历史句创设默认tag/注入排序算法；保留未实现缺口及PM05/节点集合caller owner。完整实施合同只在[唯一任务](workers/cross-node-outbound-copy.md)。

## 普通 VLESS 保存源跨节点 Copy #2117

本任PM实际核固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 与Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，只读 `OutboundsTab.tsx:175–265`、`inbound-clone.ts`，Xray `app/proxyman/outbound/outbound.go:80–130`、`transport/internet/dialer.go:250–292`、`transport/internet/splithttp/dialer.go:360–427,467`。采用显式目标候选/独立append/原编辑保存、tag精确handler查找与下载独立socket；不采JSON roundtrip、身份/端口重置、自动清引用/推送。parent penetrate的Core内存覆盖不取消一层typed保存下载引用。只代码阅读，不新增Core/网络证明。

实际XUI provider/caller确认：普通reader的service_uuid空与matching shape；基线CreateOutbound逐段clone缺id/level独立指针，本题已补完整独立clone；saved source/target一次GetTx→pure→原Patch/SaveTx；download是一层typed aggregate，template有独立六类gate。完整边界与三映射/target dangling保留见[唯一本题合同](workers/cross-node-vless-outbound-copy.md)，具体clone/DTO组织自主。历史六类Reference和defaultFreedom集合缺口继续保留。

## 已交两P0跨节点入站Copy #1962

本次PM独立核四checkout clean及commit，读取以下固定文件；核验原始值在本树`.local/cross-node-inbound-copy/reference-checkouts.json`。不沿用Reviewer已读回执，不修改shared Reference。

| Reference / commit | 实际读取 | 采用与拒绝 |
|---|---|---|
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` | `frontend/src/lib/xray/inbound-clone.ts`、`frontend/src/pages/inbounds/CloneInboundModal.tsx`全文，`InboundsPage.tsx:565–610` | 采用显式源/目标确认与独立配置；拒绝清clients/listen、流量清零、默认disabled、随机port、多目标/online限制及直接应用，其UUID不跨Node前提与XUI相反。 |
| remnawave/panel `79a7542f5929734a67b8bfb5c381261aff0d9584` | `_panel-docs/help-articles/zh/PAGE_CONFIG_PROFILES.md`、`PAGE_INTERNAL_SQUADS.md`全文 | 采用配置/关联/身份分离及明确Node引用；这是文档证据，不称实现；不采默认协议/flow/商业squad。 |
| remnawave/backend `b22970cc88481a7e278b5767721672a18f8b2ada` | `prisma/schema.prisma:46–112,164–232,381–475`；`src/modules/nodes/nodes.service.ts:1–117,460–534`；`src/modules/config-profiles/config-profile.service.ts:136–304`；`src/modules/users/queries/get-prepared-config-with-users/get-prepared-config-with-users.handler.ts`全文 | 采用Users/UserTraffic/Config/Node关联分开、生成时重组当前用户、明确关联核对与事务更新；不采用清clients/fix names/证书healing、全删重建关联或自动重启Node。 |
| Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `infra/conf/transport_security.go:248–297` | TLS读取目标文件/字符串，复制path不证明文件就绪；不扩搬文件/SSH/自动签发。 |

源码位于`/work/xui/reference_projects/{MHSanaei__3x-ui,remnawave__panel,remnawave__backend,Xray-core}`，与manifest固定来源一致。3个checkout以单命令safe.directory只读核Git，无global配置修改。仅采用结构/行为判断，不复制Reference代码。实施合同与Worker独立实读回执见[任务](workers/cross-node-inbound-copy.md)。
