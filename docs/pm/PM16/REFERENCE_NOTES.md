# PM16 表单 Reference

## 原 Basic 显式 X25519 VLESS Encryption #2174

本题来源取[唯一合同](workers/vless-encryption-generation.md)及catalog现有Xray/3x-ui条目的`vless_generation_2174_reference`。固定Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的vlessenc/curve25519、ServerInstance.Init、ParsePadding/CreatPadding和conf真实caller已由本题原作者定向读取并按未变版本复用；当前继任不冒全文重读。直接调用XUI现有C15-F05，只采用官方X25519认证的native/600s dot格式及省略tuple的默认padding，消费处保MPL-2.0来源；不复制keygen/引Core库、不在浏览器做密码算法、无public twin。600s不是到期，省略tuple不是禁用padding。

固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的GetNewVlessEnc、mode/auth解析和真实modal调用仅用于行为比较：采用显式生成→待提交编辑→用户保存，不复制GPL代码、后台CLI、六选项、paired encryption、clear=none或默认seed。实际新随机链的验收与失败边界只取本题；旧#1953手填与#2171导出证明不扩大。

本任PM2418另亲读同一固定Core的VLESS入站Name上下文、Freedom默认finalRule/用户规则优先与dial前block，以及common/geodata私网127/8 matcher。采用只对独立fixture的TCP127.0.0.1:32744作用户批准的六项allow，不改生产默认策略；静态冲突成立，原两次curl28动态精确原因仍未证实。修订版完整独立亲验通过不追认旧curl52或原封Cedarwave通过。

## 正常 WARP 向导 #2147

[唯一合同](workers/warp-wizard.md)记录所用完整单元、必要适配与真实证明边界。PM本人完整读 fixed 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 integration/warp.go、WarpModal.tsx、Go WireGuard util，并读 controller warp action / NewProxiedHTTPClient；所用核心文件/GPL原件与pinned Git blob逐一实核相同。直接移植注册/GET/单次HTTP及同次映射，调用现C15-F05改Std Base64；只去被移植单元自己的全局SetWarp，改ctx/安全错误/typed返回。GPL v3原许可随provider保留。不采用Plus/rotation/全局setting-proxy-fallback/fixed tag或最终JSON序列化，不删除XUI业务。

fixed wgcf `de6bba7147dc965a1b8e4de113a709750697ccea` 的 config、generate、profile、shared账户三字段检查/上下文及GetSourceDevice用于已有账户Import：三原件字段→一次GET，profile不是账户原件。MIT全文已读；未复制其SDK/CLI/全局auth client/uTLS或endpoint fallback。PM的所选旧API实际返回endpoint.host，无需另加helper或依赖。fixed X-Panel `2448d1bcbe2056e3014a6fef38ad095755fd1dd2` 的 WARP service/modal/controller完整只读比较：采用准备-Add-保存分离，不采用旧v0a2158/ForceIP/noKernelTun:false/字符串拼JSON或忽略错误；没有复制该方向代码。

pinned Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的完整WG parser及client tun/resolve、bind reserved/endpoint实际consumer确定两独立scalar：true走gVisor userspace，ForceIPv4v6先选存在v4而非握手失败重试，原完整Compiler JSON自身输出；Interface/Workers原义保持。补核完整NewClient、Linux createKernelTun及run/startXray单元：kernel构造会写sysctl/接口/route/rule，config-test也先构造；本题完整runtime的ordinary WG fixture在typed阶段显式true，所有WG产物须先核userspace再执行任何Core config-test/start，旧zero/默认产品行为不改。官方linux64包SHA256/版本实核，复用官方二进制不fork Core。Cloudflare [consumer Linux trace](https://developers.cloudflare.com/warp-client/get-started/linux/)仅为warp=on观察口径，不证明非公开注册协议。

PM初始亲证同一固定3x-ui单一注册POST200/同账户GET200、公钥设备配置关联与三reserved字节；其后自己的原账户经原完整Compiler未改JSON，在本机/source的WARP新连接超时，而同原五文件bundle获准landing对照为direct off/WARP on、gVisor成立。原件独立核验ACK及精确释放完成，不据环境差异归因；此为首接缝证明，正常Web Push/applied/UDP/A-B及不同输入最终亲验仍未完成。正常Page已接原formsEditKey/Add，其定向模拟HTTP/类型/正常嵌入构建通过；Worker另有两来源真实production浏览器原Add/控件/Save/同库新PID-profile/full14预封比对与全库差量实证，PM已核原件。该本地段不充PM本人不同输入或完整Push/用户UDP/A-B运行证明。旧#1911/#1946/#2105证明不扩大；精确原件、真实采用文件与产品证据只在本题原Issue/assigned受限材料，不复制全部Reference仓库或老验收。

## 普通两 P0 入站显式本地单删 #2124

PM 本人只读核 clean 固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/inbounds/InboundsPage.tsx:477` 明确对象确认后 POST；`internal/web/controller/inbound.go:188` → `service/inbound.go:1355` 在 transaction 中经 `client_link.go:307` 删真实 ClientInbound 联结、不删全局身份，再删配置/Host并清 SubBalancer；提交后 `internal/web/runtime/local.go:104` → `internal/xray/api.go:161` 按 tag 尝试 runtime 移除，失败才安排重启。中心成功与运行结果分开。

同只读核 clean Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`：`src/modules/config-profiles/config-profile.service.ts:194/258/349` 验证配置、清内嵌clients、同 transaction 按 tag/type diff 后调用 repository `deleteManyConfigProfileInboundsByUUIDs:189`；`prisma/schema.prisma:304/410/438/461` 的 Host SetNull、Squad/Node关系 Cascade 保持用户身份。提交后 `start-all-nodes-by-profile.processor.ts:94` 对无 active inbound 清profile/disable/stop，其余用 `GetPreparedConfigWithUsers` 与 `UsersRepository.getUsersForConfigStream:732` 的真实用户/组/入站联结生成新配置并启动。

采用明确单对象/独立最终确认、配置与全局身份分开及真实关联投影；不照搬自动detach/tag级联/runtime重启、FK级联/共享profile传播/自动停Node或HTTP Node拓扑。XUI 已决独立保存、允许暂未匹配和显式 Push 决定本题边界，原JSON/完整assign已可表达业务。普通交互只改 local inbounds，已读关联并非本次原子冻结；不从protocol/tag/无Client/UI/opaque猜 Relay来源，不实现C12-F03。完整行为、PM派前不同input/full12及Worker自行实读责任见[本题唯一合同](workers/inbound-delete-form.md)。

## 普通 VLESS 同节点显式单删 #2115 与原下载引用

PM本人实读固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 OutboundsTab mutate/confirmDelete、reference-cleanup planOutboundDeletion/applyOutboundDeletion/applyCleanup；固定Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 outbound manager GetDefaultHandler/GetHandler/AddHandler和DialSystem。采用明确对象、影响定位、独立确认/local-Save分开、精确tag handler及首handler默认事实；拒绝tag级联清路由/balancer/dialer/observer和普通JSON克隆。

PRODUCT中心Draft普通远端VLESS、C13-F03被引用不可删与实际reader/原Delete链共同确定[#2115合同](workers/outbound-vless-delete-form.md)：复用readVLESSUpstreamObjects接受的普通四matching，不把认证/Compile有效性作删除前置；内部/双源/非string和坏matching排除。旧allVLESS限制是历史边界，不能凭旧排除定义本合同。全部存活typed ID/tag及#2113一层download dialer原guard保持，不递归opaque、不以parent transport/penetrate豁免；原用户控件明确恢复引用。本人所读source/固定version/hash和独立派前封存在 `.local/vless-delete/startup/read-versions-before-dispatch.json` 与新合同，Worker自己实读并另封存。

#2113固定Core parent penetrate内存覆盖与下载消费调查、完整已验源/hash及原seal零修订均保持[历史合同](workers/outbound-download-delete-guard.md#pm-独立验收与产品收口)，不重读或重跑旧高级/Core网络矩阵。原Copy/Create/provider/身份保持，无Core网络/Push/applied新声明。

## 普通 VLESS 同节点 Copy #2111

PM 本人实读固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/lib/xray/inbound-clone.ts` 全文、`frontend/src/pages/xray/outbounds/OutboundsTab.tsx` mutate/openAdd/openEdit/onConfirm/confirmDelete与protocols/vless.tsx；固定Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go` outbound config/Build。实际文件/hash取PM assigned `.local/vless-copy/startup/reference-read.json`。采用明确选源、完整配置复用、独立对象/local append和远端id/level/flow/encryption消费；Reference inbound clone不是同题outbound Copy实现，XUI原#1957是直接机制。

拒绝普通JSON精度损失、fallback/seed、随机名称/port、清用户流量、引用传播、默认参数及自动Save；Core UUID解析不授权中心改写远端id或生成新账号。新增资格直接复用成熟readVLESSUpstreamObjects，仅空service_uuid普通四matching来源；id缺/null/空仍能Copy后原六连接恢复，内部/双来源/非string不Copy，不增加整份编译前置。#2111时点原六Copy与Delete全部VLESS排除的旧边界保持；当前Delete由[#2115](workers/outbound-vless-delete-form.md)接续；完整行为/独立预封/caller接口见[新合同](workers/outbound-vless-copy-form.md#reference-实读与取舍)，Worker自己实读。

## 普通 VLESS 正常创建 #2109

PM实读固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的OutboundFormModal明确选择/matching分组、outbound-form-helpers新stream/default重建、protocols/vless远端连接字段；实读Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的`infra/conf/vless.go` outbound输入/account映射。采用显式新增、transport-security分层、现matching表单/远端认证，拒默认VLESS/none/chrome、UUID/参数seed、自动security降级、trim/最终wire builder。Core ID规范化不授权修改XUI保存值/GlobalClient。

#2109时点本项目原Add六协议目录被Copy/Delete共用，创建资格最小分离并保两旧操作全部VLESS排除；当前普通同节点Copy取#2111，普通同节点Delete取[#2115](workers/outbound-vless-delete-form.md)。最小matching空arm沿现reader可打开，typedSave补原零成员、renderer默认/省略与local词法保真分开。完整源/hash、派前独立封存与精确路径取[新合同](workers/outbound-vless-create-form.md#固定-reference-与自主技术)，Worker自核实读，不复制Reference、不重跑旧网络/高级矩阵。

## 普通 VLESS 复用完整 FinalMask #2107

本题 [唯一合同](workers/outbound-vless-upstream-finalmask-form.md#固定-reference-和自主选择)的 PM 已实核固定 checkout/commit 同字节与全部 hash。Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_finalmask.go` loader TCP4/UDP8/QUIC14及 `transport_internet.go` StreamConfig.Build 独立处理 TCP/UDP/QUIC；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 FinalMaskField/OutboundFormModal/stream adapter 将 masks 接同一出站表单。采用单入口/独立 carrier 事实，复用本项目成熟 `readVLESSUpstreamObjects` 和原纯值控件；不采用 Reference empty seed、默认/自动security-Kind清理或 settings业务解释。具体路径/hash、PM所读实际版本和唯一输入/预期在本题，不重复旧网络矩阵。

原 v1 对 nil Settings 的省略推断错误已由本项目真实 Mask tag/store Marshal/renderer/UI与一次只读小观察纠正为 own `settings:null`、原 Set textarea `null`；旧四预封原件保持，r2仅两完整edited pointer补null，不改后端或从产品Compile倒填expected。PM随后按该派前r2在新DB/key正常production亲验全部保存/实际控件/完整Compile通过；旧v1 full expected对新结果在原两pointer确实失败，完整记录取[独立验收](workers/outbound-vless-upstream-finalmask-form.md#pm-独立验收与产品收口)。

## SOCKS5 / HTTP / WireGuard 同级 Sockopt #2105

PM06 本题实核只读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：完整 `infra/conf/transport_sockopt.go` 20/HE4/Build 与 `infra/conf/xray.go` sender stream Build；SOCKS/HTTP client 经 proxyman outbound handler 原 dialer/stream，WireGuard client 外层 UDP 经 `DialSystem(...SocketSettings)`。三协议都使用同级 Sockopt，采用原 helper 与仅 `{sockopt}` 的 stream，保持原协议 settings/身份。Blackhole 原 `proxy/blackhole/blackhole.go` 仅响应/丢弃无拨号，不增加 Sockopt consumer。

实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/lib/xray/outbound-form-adapter.ts` raw/form 完整读写与 `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` open/onOk/Sockopt 分组；采用正常完整字段/同级非 stream shape，不复制 seed/default/normalize/trim/联清、面板 validator 或 Core retry/平台逻辑。WG Interface/Workers 中性仅存与 sockopt.interface 分开；HTTP 仍 TCP。完整控件 typed/wire 保留不保证每项在 UDP 隧道/每个平台生效，原 HE 默认仅输出，原入站 gate 保持。固定来源与完整正常生产证明只取 [#2105 冻结任务](../PM06/workers/dialing-sockopt.md)。#2103/#1926 原独立证明按版本保留。

## Freedom final_rules 完整字段表单 #2101

PM 实核共享只读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 和 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。实际读 Core `infra/conf/freedom.go` 的 FreedomFinalRuleConfig、Freedom Build finalRules 循环与完整 Rule.Build；面板 `frontend/src/pages/xray/outbounds/protocols/freedom.tsx` 有序 finalRules 行、`frontend/src/lib/xray/outbound-form-adapter.ts` Freedom 读取/输出。实读源版本/hash 落本人 `.local/outbound-freedom-final-rules/pm/read-evidence.json`，Worker 另核本人所读版本。

采用局限于已有 Freedom 的有序规则行和完整成员；XUI 原 action string、network/ip string 数组、port uint32 from/to 列表与 block_delay int32 pointer 先于 Reference 的 wire 表示，沿原 Keep/Set/Unset 与容器 Keep/Use/Unset、lossless/稳定行。拒绝面板 Add 默认 allow、reader 默认为 block、legacy ipsBlocked 回填、network 数组 join 字符串、IP split/trim/过滤、只在 block 显示并输出 delay，以及通用 routing/GeoIP 管理。无新 API/schema/renderer/Core 业务 validator、自动默认或联清。

固定 Core Rule.Build 对 action 做大小写无关 allow/block 匹配，network/IP/port 解释归它；XUI BuildFreedomOutboundIR/renderFreedomSettings 不做同一业务校验，未知 action 的 Compile 成功不推 Core 接受，不造其原 Compile 必败。原 renderer 保 action/有序 network/IP、port 范围逗号串及 blockDelay 范围串；typed 空列表 omitempty、无 omitempty 的 Action/端点零值与 local 未改 token/presence 分开。完整行为和已通过的最小不同输入正常生产证明取 [#2101 独立验收](workers/outbound-freedom-final-rules-form.md#pm-独立验收与交付)，旧 #1905 原证明保持，不重验旧矩阵。

## 普通 VLESS 出站组合切换 #2099

PM16-2099 本人实核固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 与 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。实际读 Core `infra/conf/transport_internet.go` 完整 TransportProtocol.Build/StreamConfig.Build：raw/tcp→tcp、xhttp→splithttp，WS/gRPC仍支持；REALITY只允许tcp/splithttp/grpc。读 3x-ui `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` 安全/网络选择、matching表单与 `outbound-form-helpers.ts` 的 newStreamSlice/applyNetworkChange：采用分层明确选择和未改安全组保留，不采用默认none/chrome、运行参数seed、fallback安全降级或整stream重建。

实际对照 XUI 原入站组合最终值比较、Outbound Basic/普通source reader、typed VLESS source/matrix gates、DownloadSettings父XHTTP约束和唯一Save/FrozenCompile/SideOutbound renderer。只在原Basic明确切换普通两组已知arms；同Submit原共同字段、unknown/未改组/高级值与聚合download保留。坏matching arm不扩组合资格检查；不生成id/service_uuid或额外业务validator。原下载限制不放宽，返回XHTTP后现下载表单明确Unset闭环。完整合同、原source路径映射及派前独立输入/literal和实际验收取[唯一任务](workers/outbound-combination-form.md)；未变#2081–#2097按版本复用，无旧字段/Core/VM/Push矩阵。

## 普通 VLESS/XHTTP 27 字段与同级 XMUX 六字段 #2091

PM16-2091 本人核共享只读 checkout 的固定版本：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`、3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。实际读 Core `infra/conf/transport_method.go:257–512` 的 SplitHTTPConfig/Build、Xmux 和独立 DownloadSettings；读 `splithttp/hub.go:176–224,354–369`、`dialer.go:476–495` 及同文件队列/MaxHeaderBytes 定位，区分客户端请求/会话/分块/节流/连接池与服务端 SSE/队列/回应时序/header 限制。ScMaxEachPostBytes 在两侧均有消费；本题仅证明现 typed 保存及原 SideOutbound 输出，不追加所有 Core 参数网络矩阵。Core 运行时默认和规范化不回填 Draft。

实读 3x-ui `frontend/src/pages/xray/outbounds/transport/xhttp.tsx` 完整表单、`outbound-form-adapter.ts:495–523,795–825,865–898` hydration/strip/emission 与 `OutboundFormModal.tsx:304–341` 的实际 onOk→onConfirm 链。采用常用/高级分组、明确 Headers 行和真实保存调用；不采用 seed/default、dropEmptyStrings、按 Mode/obfs 隐藏后清字段、互斥自动清另一限额、enableXmux、whole-wire/extra 重建。3x-ui wire 内 nested xmux 不成为 XUI typed 第二来源；XUI 只编辑既有 `outbounds[].xmux`，由原 compiler 合成唯一 xhttpSettings.xmux。

XUI 实核 `xhttpFields.ts` 完整 27 字段、range/int64/lossless helper、普通 VLESS 来源 reader、原入站 XMUX 控件及 `transport.go/xhttp.go/advanced.xmux/compiler.outbounds`。最薄新增普通出站 consumer，复用原 helper/shared key/两 guard；出站提示必须更正入站专属文字，同时保原入站行为。DownloadSettings 是 Core 独立 StreamConfig，XUI typed 尚未接入，RAW settings 仍空对象；两项 provider/UI 与组合切换、完整 Relay/Copy 留后继。完整行为、材料和 PM 派工前独立 literal oracle 见[唯一合同](workers/outbound-vless-xhttp-form.md)，未变 #2081/#2083/#2085/#2087/#2089/#1936 按版本复用。

## 普通 VLESS XHTTP/gRPC 客户端 REALITY 五字段 #2089

PM16-2089 本人实读固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go` REALITYConfig/Build：五客户端 string、单 shortId 与服务端 target/serverNames/privateKey/shortIds 分开；客户端指纹、公钥/ShortID 编码及 SpiderX 解释属于 Core，Core 的空 SpiderX→`/` 不回填 local。固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/security/reality.tsx` 明确 SNI/uTLS/publicKey/单 shortId/spiderX 控件可参考；其 ML-DSA、password 别名、默认或整 wire 重建不进入 XUI 合同。

XUI 原五字段定义、普通来源 reader、lossless apply 与原 SideOutbound renderer 直接复用，新增 consumer 仅普通 XHTTP/gRPC+REALITY；身份/Kind 只读，服务端四成员保留不编辑且出站过滤。原 RAW 入口和内部/WS 拒绝保持，无新 backend/API/validator/生成或失效框架。完整字段、最小材料和 PM 独立双目标输入/完整 literal oracle 取[唯一任务](workers/outbound-vless-reality-form.md)，未改 #2081/#2083/#2085/#2087/#1936 依版本复用，不追加网络/Core/VM/Push 矩阵。

## 普通 VLESS 上游客户端 TLS 十三字段 #2087

PM16-2087 本人实核固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，完整读 `infra/conf/transport_security.go` TLSConfig/Build：十三客户端保存字段沿原解释，共同/客户端键由 XUI 原 SideOutbound renderer 输出；allowInsecure true 是 removed-feature 错误，false 省略旧 wire。pin 是 Core 解释的 hex SHA256 原 string（可逗号多 pin），不在 Web 仿造校验或代填 pin/name；Core 的字符串规范化不移到 local 编辑。

实际读固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/security/{tls,reality}.tsx`：采用明确 SNI/uTLS/ALPN/ECH/pin/name 客户端控件与普通分组；不采用默认 chrome/none、别名或错误 Base64 pin 提示。REALITY 五客户端字段已有旧 RAW+REALITY 入口，本片不重做。XUI 现 HY2 TLS 三组/十三字段定义、XHTTPField 逐行 string[] 与普通 VLESS 来源 reader 可薄复用，保 HY2/内部/六字段/WS-gRPC 原行为；不新增通用框架或 backend。完整 contract/provider/材料及 PM 独立正常生产亲验结果见[唯一任务](workers/outbound-vless-tls-form.md#pm-独立审查与生产亲验)；#2081 和同 renderer #1922 未改的网络证明按版本复用，不追加 VM/Core/Push 或所有 TLS 参数运行矩阵。

## 普通 VLESS 上游 WS/gRPC 十三字段 #2085

PM16-2085 本人核只读共享 checkout clean，实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/transport/{ws,grpc}.tsx`、`OutboundFormModal.tsx` onOk→`formValuesToWirePayload` 与 `frontend/src/lib/xray/outbound-form-adapter.ts` 真实 stream emission。采用显式字段分组和 Headers 行；不采用 trim/default、整 wire 重建或 legacy Host 迁移。其 gRPC 三字段不能缩减 XUI provider 的八字段。

实读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `infra/conf/transport_method.go:578–660` 完整 WS/GRPC Config/Build 及 `transport/internet/websocket/{dialer,hub,connection}.go` 方向：AcceptProxyProtocol 仅保存/输出，不声称出站客户端消费；Headers.Host 解释由原 Core 完成，不原地迁移/清 Draft；gRPC signed 负 timeout/window 保存原值，仅原 renderer 按现规则归零。XUI 真实 typed carrier/C14-F06/F07、VLESS builder/C17-F03、Patch/Save/Frozen 及原页面接线已核。最薄复用现入站字段定义/控件和普通来源 reader，保持入站提示及原六字段/内部九字段行为，不造通用 editor 或新 validator。完整范围、PM 独立预选 Iris 双目标/完整 literal oracle 与可运行材料只在[本题合同](workers/outbound-vless-ws-grpc-form.md)；未改 backend/Core 网络结论按 #2081 固定版本复用，不改共享 Reference 或旧证据。

## 普通 VLESS 上游六连接字段 #2083

PM16-2083 本人实读固定3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/protocols/vless.tsx` 和 `frontend/src/lib/xray/outbound-form-adapter.ts` 的 vlessFromWire/vlessToWire。其普通上游id/连接协议分组适用于本题；默认443/none、vnext迁移、reverse/testpre/testseed和整wire重建不采用。固定Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` `infra/conf/vless.go` 的flat account/uint32 level仅作为字段事实；实际Core网络消费证明按未改backend/Core的#2081版本复用。

XUI真实C13-F06/C17-F03、Draft Patch/Save/CompileFrozen/preview原carrier、C29-F04 editGroup/formsEditKey、原九字段和Hysteria上游、共享XHTTPField敏感摘要/password与uint32/lossless helper已直接核对。采用单独普通六字段局部consumer，保内部原入口与全部stream参数；不要求id非空才能打开，Unset/空id仍可明确恢复，不转换service_uuid/双来源。实际source/hash、参数材料、PM预选独立WS+TLS输入及证明限制在[唯一合同](workers/outbound-vless-upstream-form.md)，不复制旧DB/key/网络包或修改Reference manifest。

## 正常 Nodes 删除未投入使用的空 Node #2009

Integrating PM02-2009本人核clean1Panel `/work/xui/reference_projects/1panel-20260912` HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，实际读 `frontend/src/views/terminal/host/index.vue` 单目标onBatchDelete/search/button、`frontend/src/components/del-dialog/index.vue`全文、`frontend/src/api/modules/terminal.ts`全文；三SHA256为 `cead870f8c55b978912361e68524e2f2bc31de7000d7d2ad4453dc63c5141b32`、`9de3e04bfeefc8adf9eebddb9b384ef9c9a412947a6415017721a6d8c27a13ea`、`7bc50a290a40b68ca62abfe8ffb58cd45ecc4b995e6292d027699c78f297db02`。另核cleanRemnawave `/work/xui/reference_projects/remnawave__backend` HEAD `b22970cc88481a7e278b5767721672a18f8b2ada`，完整deleteNode的nodes.service.ts SHA256 `acff2ec7b9bee4e9199744016e911e3f4f631383f780643dedd1a8198f1e48c2`。同Role继任本人也已重读上述三个完整1Panel文件和完整Remnawave deleteNode方法，实读范围/hash/clean回执在assigned `.local/unused-node-delete/pm-successor-ready.json` 的 references_personally_read；前任 `personal-reference-read.json` 原样保留，Worker另交本人阅读，不能借Supervisor或PM回执冒读。只各单root safe.directory，不改Reference/global。

采用明确单目标/最终confirm/pending/成功真list刷新，拒绝batch IDs/POST hosts拓扑、默认root/秘密回读、通用callback-dialog；Remnawave实际find→remote stop queue/event/cache不适用本题纯中心未使用Node，拒绝移植。按XUI现schema/transactor/七字段list与局部request-source语义，冻结同tx八guard、失败确认恢复/unknown不重放、真实settle互斥及幸存Clone/Task/独立A-history保持；具体最短实现沿原Worker交付完成，PM本人独立完整source/外部断言审查及正常embeddedSPA/HTTP/SQLite亲验通过。[完整本题](../PM02/workers/unused-node-delete.md#pm-独立验收与收口)保留派工前独立input/key/oracle/schema事实v2、四source hash及新DB/normalbinary/实际运行，前任安全交回为历史，不代本人阅读。旧#2007/#2005/#2003/#2001原有效比较与未改provider证明按版本复用，不重验accepted或把typed历史哨兵当新SSH/Core/cache。

## 正常 Nodes 明确删除无引用凭据 #2007

PM16-2007本人核clean `/work/xui/reference_projects/1panel-20260912` HEAD `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，实际读host/index.vue的明确single-row删除/onBatchDelete/search、components/del-dialog/index.vue全文、api/modules/terminal.ts全文。本人hash/实际读取范围在`.local/credential-delete/pm-reference.json`，完整文件hash与Worker本人读取要求取[唯一合同](workers/credential-delete.md#reference本人实读与取舍)。只该单路径safe.directory，不改Reference/global配置，不借Supervisor回执。

采用已读明确目标/最终确认/pending禁止重复/成功真实刷新；拒绝batch、host与credential混合、POST删除拓扑、默认root、秘密回读/Base64和通用callback-dialog新抽象。XUI原bodyless exact-ID DELETE/SQLite RESTRICT及same-ID报告优先；引用私有码实际映射500 INTERNAL_ERROR/generic，按真实wire显示，不扩common。本人核三个selector各自列表及原局部request/source generation，冻结必要刷新/保存互斥/输入和独立状态保持，普通方法由Worker自主。预先不同新literal/input-oracle/DBkey保持原bytes，Worker最新六份normalSPA-HTTP-SQLite源本人完整实读并按hash最少复制，PM正常embedded SPA/原HTTP/SQLite及同key新Controller-browser亲验25结果/16完整快照/15非空表通过，原HTTP500/trueAFTER DELETE abort恢复/三个safe selector与空替换秘密回读已核。采用现有局部props/实际settle锁/真实读取序号；safe重读保幸存Clone确认/回执/error，只有删除目标失效，typed信任candidate/旧endpoint-version和独立状态保持，八组focused/TS通过；无通用dialog/刷新框架。完整命令/hash/限制见[本人独立验收](workers/credential-delete.md#pm-独立验收与交付)，旧#2005/#2003只复用原证明边界。

## 正常 Nodes 已有凭据编辑 #2005

PM16-2005 本人实读 clean 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`：`frontend/src/views/terminal/host/operate/index.vue` 全文、`host/index.vue` 的 onOpenDialog/明确 edit actor/本地 row 副本、`frontend/src/api/modules/terminal.ts` 全文。三原文件 SHA256 与 assignment/intake 精确一致，实际读取及运行身份证据在本人 assigned `.local/credential-edit/identity/reference.json`；Worker 本人的三源码hash/阅读取舍已随交，PM核原字节一致，各自未借上级回执代本人阅读。

采用明确 persisted 目标/本地隔离输入/显式保存后刷新、认证编辑清旧测试结论；拒绝秘密或 username 回读、Base64 wire、默认 root、保存前测试门槛及 host/credential 混合拓扑。XUI 原安全四字段/可选 PATCH、保存与运行分离优先。本人已核真实 handler/Get-presence-Encode-Update-Mask/同 ID 后端失效/root，以及 NodesPage/NodeOnboarding/NodeEdit/ApiClient；固定产品的明确安全目标/本地副本/多行原 UTF-8 替换、真实列表和关联管理互斥已核，并由本人新 literal/fresh DB-key正常生产链亲验通过，完整行为/路径/source及判断落 [本题唯一合同](workers/credential-edit.md#pm-独立验收与交付)。#2003 完整后端证明按未改版本复用，新显式 SSHTest 只证明认证消费。

## 正常 Nodes 已有 Node 元数据编辑 #2001

PM16-2001 本人实读 clean `/work/xui/reference_projects/remnawave__backend` HEAD `b22970cc88481a7e278b5767721672a18f8b2ada`：`src/modules/nodes/nodes.service.ts` 完整 updateNode、`repositories/nodes.repository.ts` findByUUID/update、`dtos/update-node.dto.ts`，核三文件与本题 intake SHA256 同字节。不借 Supervisor 回执；Worker 同样本人实读，不能把本段当自己的阅读证明。

采用明确已有对象与 presence 元数据更新，拒绝 trim/Profile 成员替换/流量字段/自动 startNode/cache/events。XUI 原 PATCH 只 alias/host/ssh_port/credential_id，返回完整大写 persisted Node；NodeUpdater Get/merge/Update 后按实际连接变化清 pool，repo 仅 host/port 变化改既有 trust confirmed/version。保存与配置运行分离，不复制外部代码或扩 provider。

本人核真实 NodeUpdater/repository/handler/router/composition、Web ApiClient/NodeOnboarding 局部 busy、原 ID/host/port/credential 管理 key、NodeClone/useNodes/useAsync 刷新。按现管理目标最小接 editor，普通 UI 组织由 Worker 据实自主，冻结互斥/真实刷新/迟到隔离及旧 Task 原关联。不同新 literal/PM authored oracle 已预先固定；本人完整审 fixed diff/11 source/每个输入断言后，以 pm literal/fresh DB-key 亲跑正常嵌入 SPA，三真实 Save/15 表/schema保全/同 DB-key 新 Controller-browser控件回读通过。本人 API pending/failed 反例已亲证旧目标不可 Save，公共管理前提/旧 Task/Clone/A/traffic/reset 与 TS/normalbuild通过；来源/hash/fixture与历史哨兵限制见 [独立验收](workers/node-edit.md#pm-独立验收与交付)。旧 accepted 证据复用，不执行旧场景。

## 当前节点六普通出站显式本地删除 #1999

PM16-1999本人实读 clean pinned `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 OutboundsTab.tsx mutate/confirmDelete 与 reference-cleanup.ts planOutboundDeletion/applyOutboundDeletion/applyCleanup；`XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 app/proxyman/outbound/outbound.go GetDefaultHandler/AddHandler。本人 hash/精确范围及原正常1946 build/seed/snapshot parent只读取证在 assigned `.local/outbound-delete-form/identity/source-baseline.json`，不借Supervisor回执或重跑accepted。

采用实际目标选择/单独最终确认/只改local/另行Save；拒绝按tag级联路由-balancer-dialer清理、observer同步、普通JSON克隆和自动重载。XUI原typed default/dependency是ID，sockopt同级dialer是tag；检查存活引用并定位，所选自身随删。IR按tag/id排序而Core首outbound承担隐式default，必须披露可能变化，由原入站Basic显式选择保留出口；不补Freedom或新增引用真相。

本人核现lossless parser/helpers、XrayPage共享formsEditKey/两guard、原REST/typed Document/Patch/Save/preview/BuildNodeIR/六builder/C17输出与显式ID路由。完整 fixed diff/九 source/两完整不同新输入及独立 oracle 已审，PM本人正常 UI 删除→原Save→同DB-key新Controller/browser控件回读→完整Compile亲验通过，完整15表/schema含非零snapshot保持；来源、原值及合法规范化差异见 [本题独立验收](workers/outbound-delete-form.md#pm-独立验收与交付)。C13-F03代码未接DeleteOutbound provider，仅复用其不自动清引用产品含义；local保真、typed持久规范化、renderer、省略/排序和运行限度分开。

## 当前节点两种 P0 入站完整配置复制 #1959

PM16-1959本人实读并核manifest/只读checkout `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/lib/xray/inbound-clone.ts`全文件、`pages/inbounds/InboundsPage.tsx` confirmClone、`CloneInboundModal.tsx` state/目标选择/submit。三文件SHA256与指定commit同字节，精确范围留assigned `.local/inbound-copy-form/pm-reference-read.json`；未冒用Supervisor回执。

采用明确源配置→独立副本、配置与用户处理分离；XUI沿用户明确原tag/port、首空闲node-scoped ID/lossless local append/现表单/原Save与现Clients单独已有GlobalClient Binding。拒绝随机port/自动tag/listen重写、fallback/default修配置、直接API保存、多节点传播和用户/身份/计数复制，不复制外部业务代码或改共享checkout/global config。

本人核readXHTTPInbounds/创建ID表示/OutboundCopy consumer、XrayPage editGroup/formsEditKey/两个REALITY guard、typed Document/Patch/Save、preview.projectInbound Enabled/InboundIDs→真实中心身份及原Compiler/路由。只改id/tag/port，其余配置/引用保持，Document无ClientRefs、新ID不自动继承Binding。完整冻结/材料/亲验见 [合同](workers/inbound-copy-form.md)，Worker必须自行实读记录。

## 当前节点六类非 Relay 出站复制 #1957

本人 PM16-1957 实读已核 checkout/manifest `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/lib/xray/inbound-clone.ts` 完整70行、`pages/inbounds/InboundsPage.tsx` confirmClone、`pages/xray/outbounds/OutboundsTab.tsx` mutate/openAdd/openEdit/onConfirm/confirmDelete/importOutbounds；本人文件hash和范围留 `.local/outbound-copy-form/pm-reference-read.json`，没有借用上级阅读结论或复制源码。

clone payload 显示明确源配置生成另一个对象；inbounds调用含直接API新增/随机port和清身份/运行计数，OutboundsTab则用显式local append/edit、另行保存并有自动tag引用传播。采用显式选源/新对象/独立编辑与单独保存的交互。它没有相同出站复制入口；XUI 本题在同node/current lossless文本保全配置，仅改新ID/显式tag，现表单与原Save/Compile消费。

拒绝普通JSON parse/stringify舍入、shape fallback/default seed、随机tag/port、身份或运行计数复制/重建、直接API保存、多节点传播和自动引用清理/改名。新ID复用现node-scoped首空闲规则；VLESS内部service credential与普通Client分开，不能由Reference的入站clone推导其复制授权。完整产品行为与证据边界见 [合同](workers/outbound-copy-form.md)。

## 已有 VLESS 传输 / 安全组合切换 #1955

PM16-1955 本人于 2026-10-09 核 manifest 与只读 checkout：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/inbounds/form/InboundFormModal.tsx` newStreamSlice/onNetworkChange 与 transport/security selector，`useSecurityActions.ts` onSecurityChange；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_internet.go` TransportProtocol.Build/StreamConfig.Build 的 network/security/REALITY 及 matching transport 消费。本人逐文件 SHA256/范围在 assigned `.local/inbound-combination-form/pm/reference-read.json`，没有冒用 Supervisor 阅读。

采用显式分层选择和清除不匹配已知 arm，XUI 原 typed provider 恰一 matching arm 决定精确 shape；最终选择与打开相同的组完全不动。拒绝参考面板 schema 默认、证书代选、keypair/ShortID/SpiderX 自动生成、mKCP/HTTPUpgrade 或直接 wire JSON 写入。Core REALITY 限 RAW/XHTTP/gRPC，与原 XUI WS+REALITY 错误一致；由原 Submit 显式纠正，不自动降级另一侧。

本人实读原 Basic/fields、WS-gRPC/TLS/REALITY/XHTTP matching consumer、共享敏感控件与 XrayPage editGroup/formsEditKey、Draft preview 身份投影、VLESS builder、ValidateInboundCombination/Transport/Security 和 CompileInbounds renderTransport/renderSecurity。组合只改变目标对应类别，保另一侧/协议/高级值；空 TLS/Reality 由原表单补齐，Compile 保原错误/中心身份，不称 Core 运行支持。完整行为与可运行最小材料取 [本题合同](workers/inbound-combination-form.md)，Worker 须本人实读适用源码、独立记录取舍。

## 原 Basic 已有 VLESS 协议参数 #1953

PM16-1953 本人于 2026-10-08 实际核共享只读 checkout HEAD/字节：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 `frontend/src/pages/inbounds/form/protocols/vless.tsx`；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/vless.go` inbound Build/decryption 与 client.flow 至 fallback 边界。本人 digest/范围在 `.local/inbound-vless-protocol-form/pm/reference-read.json`，没有冒用上级阅读。

采用原 Basic 内清楚的协议参数组、明确 decryption 编辑与 protocol/transport/security 分层；拒绝面板 encryption 副本、新生成 API/none/testseed 默认、协议转换或普通 UUID 输入。#1953当时无生成能力；后继[#2174](workers/vless-encryption-generation.md)的显式X25519动作复用原keypair API，其固定来源、采用范围及新证明边界取该任务，不重写本段历史阅读/验收。Core 服务端 decryption 与 client.flow 分开且支持性依版本；XUI 当前 protocol_config 只接受两个 string，unknown/null 原失败、原 renderer 空值省略且不校验所有 Core 值。复用现 Keep/Set/Unset/lossless/隐藏敏感输入，不 trim/seed/枚举改写，不建另一身份来源。非对象协议组如实不可编辑而保持原 Basic 四字段可用。

实际 XUI Basic/共享 XHTTPField/fieldEdits/applyFields、XrayPage editGroup/formsEditKey、Draft types/preview.projectInbound、VLESS builder、CompileInbounds/renderProtocol/RenderVLESSEncryption 已本人实读；原身份经 Enabled Binding 投影，flow 用于每个实际绑定用户，不编辑 UUID/stat/Binding。共享 Reference 不改、不复制外部业务代码，Worker 须自己实读追加取舍。完整行为与材料/证明边界见 [本题合同](workers/inbound-vless-protocol-form.md)。

## 两种 P0 入站本地创建 #1951

PM16-1951 本人于 2026-10-08 实读并逐文件核字节属于指定 commit，证据 `.local/inbound-create-form/reference-read.json`。

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/inbounds/form/InboundFormModal.tsx` 的 buildAddModeValues/newStreamSlice、protocol watcher、saveValues/协议选项，`frontend/src/lib/xray/inbound-defaults.ts` 的 VLESS/HY2/client factories。采用显式新增、协议/传输/安全分层、现有表单；拒绝默认VLESS/随机端口/自动tag/用户凭据、运行参数、HY2随机mask/证书及最终wire/API保存。
- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/vless.go`完整 inbound Build/decryption/flow 与 `infra/conf/hysteria.go` server Build/version/clients。decryption是独立协议配置，用户明确输入（可填none）；flow可选。Core接受性与当前XUI原样typed渲染分开，不宣称任意字段运行兼容。HY2版本固定2、auth由中心Client/Binding投影，不能用transport.Auth/UUID替代。
- XUI亲读 typed Document.InboundConfig、两builder、ValidateInboundCombination、preview.projectInbound、现编辑控件和ClientsPage.BindingEditor：空matching arm可接原表单，首个空闲node-scoped inbound-n稳定ID沿已交出站做法；不调用seed Mode=auto/timeout60的CreateTransport。none不造arm，TLS/Reality仅空对象。新建不写ClientRefs/身份/内部service凭据，只读现保存/Binding/Compile生成链。

未复制外部代码，不改共享Reference；Worker仍须本人实读记录采用取舍。完整最小结构和证明边界只在 [合同](workers/inbound-create-form.md)。


## 六种非 Relay 出站本地创建 #1946

PM16-1946 本人于 2026-10-08 实读并核源码字节对应固定 commit，证明入口 `.local/outbound-create-form/provider-reference-proof.json`。

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` 的 add/edit initialization、协议 watcher、onOk→onConfirm 与 `outbound-form-helpers.ts` 的 buildAddModeValues/hysteriaStreamSlice。采用显式新增和同协议现表单、HY2 固定 Hysteria+TLS；拒绝默认 VLESS/用户 UUID、协议转换重建、tag trim/自动去重、wire JSON builder、分享导入、自动密钥及运行默认值。
- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`infra/conf/hysteria.go` ClientConfig version2/address/port、`infra/conf/wireguard.go` 明确 key/endpoint/address 输入和 wire decoder。采用版本/显式外部输入边界，不把 Core 默认 address/MTU/allowedIPs 写到 XUI Draft，不增加 key generator/WARP/provider 或称本地 Compile 为网络证明。
- XUI 实读 ir/types 的 ID 为 node-scoped 稳定引用，六原 builder 与现 empty-arm 表单可接；采用当前集合首个未占用 `outbound-n`，HTTP/LAN 可用，无认证用途。HY2 原 typed Go-cased Kind/Hysteria/TLS 与 version2 核定；只新对象结构，不调用会 seed timeout60 的 CreateTransport，不补旧对象。

未复制外部代码；共享 Reference/旧 source 只读，Worker 仍须本人实读并末追加取舍。最小结构/精确行为只在 [合同](workers/outbound-create-form.md)。

## 现有出站 FinalMask 入口接入 VLESS RAW+REALITY #1940

PM16-1940 本人核五文件与固定 commit 同字节并实读：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_finalmask.go` loaders/Mask/QuicParamsConfig/FinalMask 和 `transport_internet.go` FinalMask Build；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/lib/xray/forms/fields/FinalMaskField.tsx`、`schemas/protocols/stream/finalmask.ts` 与 `pages/xray/outbounds/OutboundFormModal.tsx` 适用打开/编辑/FinalMask 接线。digest 取 assigned `.local/outbound-vless-finalmask/reference-read.json`，共享 checkout 只读。Worker 须本人实读记录，不冒用此回执、不复制外部源码。

采用已有出站同源入口、有序 mask 列表和可选 QUIC 分组；拒绝面板 object-only settings、默认 EMPTY/bbr/range seed、新版 udphop/extra flags、range-string-number 迁移、普通 JS Number 大数和 mount 修 Kind/transport。Pinned Core 的四 TCP/八 UDP、QUIC14/typed hop 与 XUI Go 原键优先；opaque settings 支持任意 JSON 不意味着 Core 接受。RAW 不作为抹掉存储字段的理由。现 VLESS FinalMask builder/preview/Compiler 已闭合，最小扩 HY2 入口选择及 nested 写回，不建并列框架、不改 provider。完整合同/可运行亲验取 [本题](workers/outbound-vless-finalmask-form.md)。

## 已有 VLESS RAW+REALITY 出站连接九字段 #1936

PM16-1936 本人实际核 SHA/读源码：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 [REALITYConfig/Build](https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/infra/conf/transport_security.go) 客户端分支；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/security/reality.tsx`、`protocols/vless.tsx`、`OutboundFormModal.tsx` 安全/flow 接线及 `frontend/src/lib/xray/outbound-form-adapter.ts` vlessFromWire/vlessToWire。XUI 的 VLESS builder、security reality/vless/validation、CompileOutbounds、Draft outboundCarriers、Proxy/XHTTP 原控件和 XrayPage 失效链已实读，不继承上级阅读回执。

采用连接参数/客户端 REALITY 分组、原 string 的 fingerprint/serverName/publicKey/shortId/spiderX 与单 ShortID。Core 客户端解释指纹、公钥/ShortID 编码和 SpiderX，Core 空 SpiderX 的 `/` 不回写 XUI；publicKey 仍接受，其 password 别名不进入原 typed 合同。XUI service_uuid 为系统内部凭据，原 RAW+REALITY/side-filter/omitempty/协议 encryption-flow 层级保持；Web 只检表示。

不采用 3x-ui 普通 UUID 编辑、443/none 默认回填、协议/Kind 切换、完整 wire 重建、reverse/testseed/mldsa 字段；不采用生成密钥或服务端 ShortIDs 代替上游参数。不复制外部源码；共享 checkout 只读，Git ownership 通过仅本命令 safe.directory 核 commit。Worker 须实际自读并在 [任务本人证据](workers/outbound-vless-connection-form.md#worker-本人证据) 保存自己的取舍。

## 已有七 P0 出站 Mux / XUDP #1930

PM16-1930 实读固定本地源码：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/xray.go` MuxConfig/Build/OutboundDetourConfig 消费与 `app/proxyman/outbound/handler.go` 初始化/Dispatch；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/xray/outbounds/transport/mux.tsx`、`OutboundFormModal.tsx`、`outbound-form-helpers.ts` 与 `frontend/src/lib/xray/outbound-form-adapter.ts` muxFromWire/muxAllowed/保存条件。

采用独立出站 Mux 四字段分组、Xray 原 bool/int16/int16/string 与同级位置；保 XUI 原空 policy 仅渲染 reject，不回写 Draft。拒绝面板默认 8/16、-1..1024 截断、unknown 替 reject、disabled/协议/flow 条件下隐藏/丢弃 mux。XUI 七 typed builder 统一保 Mux，C17-F03 在协议分支后统一消费；UI 只编辑这个已有高级配置。Xray 初始化/Dispatch 的 enabled/数值/UDP443 分支及上游依赖说明 typed Save/Compile 不能证明每种协议/flow 的运行兼容；界面简短说明，验收不扩网络矩阵。Worker 仍须独立实读、记录取舍，不复制外部源码。完整合同/随交入口见 [任务](workers/outbound-mux-form.md)。

## 已有 VLESS / Hysteria2 出站 Sockopt / Happy Eyeballs #1926

PM本人核共享只读Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，完整读`infra/conf/transport_sockopt.go`；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，实读`frontend/src/pages/xray/outbounds/OutboundFormModal.tsx`适用打开/编辑/提交与Sockopt接入、完整`transport/sockopt.tsx`、`frontend/src/schemas/protocols/stream/sockopt.ts`、`lib/xray/forms/fields/SockoptCustomField.tsx`及`lib/xray/forms/transport/CustomSockoptList.tsx`。共享checkout不改；Worker各自实读，不冒用上级回执、不复制外部业务源码。

采用已有出站同源高级配置/HE分组和稳定有序custom条目。以XUI现Go JSON tags、原入站控件和typed provider为合同：完整20/HE4/custom6、uint64精确、TFO bool或有限JSON number、string原样及无seed。拒绝3x-ui默认seed/HE250、TFO bool-only/整数非负限制、V6Only/tcpcongestion错大小写、漏network/number custom.value、enum下拉限制原string、普通Number大数和Core outer HE实例化。原 #1926 仅授权 VLESS/Hysteria2，Reference 对更多协议显示 Sockopt 不是扩权依据；当前 [#2103](../PM06/workers/freedom-sockopt.md)明确授权 Freedom 同级消费，integrating PM06 实读同一固定 Core Sockopt/sender-stream 与面板 adapter/modal 并取舍，接唯一原 renderer/纯值 controls。Freedom 只输出 sockopt，无伪造 Kind，入站 gate、其他四协议及 VLESS 身份保持；新独立证明取新任务，旧 #1926 证明保持。原控件已必要提取到共享SockoptFields而保入站业务，出站 wrapper 只回同级sockopt；PM独立正常生产全字段Save/同DB-key新进程新profile实际控件回读/原Compile亲验通过。完整采用边界、可运行source与typed规范化限制见[独立验收](workers/outbound-sockopt-form.md#pm-独立验收与交付)。

## 已有 Hysteria2 出站 FinalMask / QUIC #1924

PM 本次亲读并核固定 commit 同字节：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 infra/conf/transport_finalmask.go loaders/Mask/QuicParamsConfig/FinalMask 与 transport_internet.go FinalMask Build；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 frontend/src/schemas/protocols/stream/finalmask.ts、lib/xray/forms/fields/FinalMaskField.tsx、完整 pages/xray/outbounds/OutboundFormModal.tsx。五文件 digest 在 `.local/outbound-hysteria-finalmask/reference-read.json`；共享 checkout 只读，Worker 自己实读。

采用独立 mask 列表/可选 QUIC 分组与直接同源 outbound 编辑；拒绝新版 udphop/extra flags、default bbr/空数组 seed、range-string/数值迁移、JS Number 大数、object-only settings、mount Kind 修复/默认 transport、换 type 清值及新依赖。XUI typed provider/pinned Core 优先，不复制 Reference 源码。

原 Hysteria2Config.FinalMask、Draft preview 完整 arm、Compiler renderOutboundStreamSettings/RenderFinalMask 已闭合；复用完整入站列表/QUIC/XHTTPField/lossless，只补原 texts.outbounds 的 nested 入口与写回。完整合同/最小同库新进程新浏览器实际全控件回读/Compile 见 [本题](workers/outbound-hysteria-finalmask-form.md)，编译表达不称网络效果。

## 已有 Hysteria2 出站客户端 TLS #1922

PM 本次亲读并核共享只读固定版本：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go` 完整 TLSConfig/Build、`transport/internet/hysteria/dialer.go` Dial TLS consumer、`transport/internet/tls/config.go` verifyPeerCert/GetTLSConfig；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 `frontend/src/schemas/protocols/security/tls.ts`、`pages/xray/outbounds/security/tls.tsx`。Worker 各自实读，不冒用上级阅读回执，不复制参考业务代码。

采用 SNI/ALPN/Fingerprint、pin/name 验证与高级客户端 TLS 分组及显式空 Fingerprint=None。XUI 使用十三原 Go-cased string/string[]/bool 与 Keep/Set/Unset、逐行原 string/lossless；拒绝默认 chrome/min-max/ALPN seed、面板 pin 数组/Base64 提示、cert 上传/生成、新字段和通用框架。pinned Core Build 以 hex SHA256 解析原 string，可逗号分隔多 pin；该解释与 verify name 都留 Core，不复制成 Web 业务校验，不代填安全字段。

Hysteria Dial 使用原 GetTLSConfig；leaf pin 在原 VerifyPeerCertificate 验证中命中直接成功，错误 pin 明确拒绝。新 Core/新连接排除 client manager 连接复用。全十三字段保存/编译表达与唯一 pin 运行证明分别报告，不声称 Fingerprint/ECH 等每个成员都在 Hysteria 有运行效果。RejectUnknownSNI/ECHServerKeys/Certificates 只保原值且出站不输出；AllowInsecure 真保存/原编译错误及显式 false 恢复沿 PRODUCT/C15-F03。

旧 #1920 证明 source 的正常生产 build、全表快照、同 DB/key 新进程/新 profile 与完整原响应产物可在本题新路径最小适配；旧成功失败运行材料不复跑。完整交互、材料入口、PM 亲验与证明限制取 [任务](workers/outbound-hysteria-tls-form.md)。

## 已有 Hysteria2 出站上游认证与四字段 #1920

integrating PM06 本次实读固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的完整 `infra/conf/hysteria.go`、HysteriaConfig/Build、dialer 认证请求/响应和 hub AuthHTTP，固定 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 outbound/stream hysteria schemas 与 outbound transport/hysteria.tsx。完整实际阅读/采用拒绝在 [PM06 Reference](../PM06/REFERENCE_NOTES.md#hysteria2-出站上游认证)，不冒称旧 PM16 Role 本次实读，Worker 自行实读。

采用 endpoint/address-port 与 transport/Auth-timeout 分层，实际 Version 只读；XUI 沿现 Keep/Set/Unset/lossless/password 控件，Auth 输入和原摘要隐藏。拒绝面板 defaults/seed、出站 masquerade、入站 fallback 认证、额外 bandwidth/旧 udphop 或普通 JSON 数字重建，无新依赖/别名/Client 关联。原 PM04 入站 validator 与保存/编译/显式 Push 边界保持；具体交互与最小产物运行证明取 [本题合同](../PM06/workers/outbound-hysteria-auth.md)。

## 已有 WireGuard 出站已消费字段表单 #1911

PM实读固定Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/wireguard.go` 全文，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/schemas/protocols/outbound/wireguard.ts`、`frontend/src/pages/xray/outbounds/protocols/wireguard.tsx` 全文；共享git对象只读。实际文件size/SHA256与采用/拒绝入口在本题local `reference-read.json`，Worker自己实读适用源。

采用地址/peer/secret分组、稳定有序peer行与逗号分隔十进制reserved输入。XUI地址仍逐行原样string，成员Keep/Set/Unset、列表Keep/Use/Unset、不seed/trim；私钥及PSK摘要/password隐藏。Go reserved原[]byte在typed保存和当前renderer最终JSON均是Base64 string，不能照搬面板numeric-array wire；Set空或三0..255字节编码回原wire，Keep保原表示。MTU沿精确signed int32，仅输入表示由表单检查。

拒绝Core和面板默认地址/MTU/AllowedIPs、密钥生成、psk/pubKey别名、KeepAlive/DomainStrategy/noKernelTun/remoteDNS及普通JS数字重建。现XUI builder只管必要文本/列表、reserved空或三bytes、MTU/Workers非负，不复制完整Core密钥/CIDR/endpoint校验。Interface/Workers保中性模型值、不编辑不输出、不映射runtime tun。完整交互和最小Save/同DB-key新进程新浏览器实际控件回读/Compile取 [任务](workers/outbound-wireguard-form.md)，不声称完整WARP、Core接受或隧道效果；local词法与原typedDB/omitempty规范化分开。

## 已有 Freedom / Blackhole 出站表单 #1905

PM实核共享只读Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 与3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。实读Core `infra/conf/blackhole.go`全文、`freedom.go`前210行字段/Build及Noise的delay/applyTo；面板outbound freedom/blackhole schemas与两个协议表单的常用、fragment/noises和显式response布局。六文件工作字节同固定commit，size/SHA256取本题 `.local/outbound-direct-form/reference-read.json`，共享Reference保持只读，Worker自行实读适用源码。

采用常用四成员、fragment/noises折叠分组、稳定noise行与显式response选择。XUI精确snake_case Draft键/typed endpoint对象优先，Keep/Set/Unset与对象/列表Keep/Use/Unset沿现控件；拒绝面板的默认seed/开关清值、range-string别名、custom/customResponseData、targetStrategy/noise/ipsBlocked及通用路由扩张。final_rules 的正常完整控件与本题独立证明取上方 #2101，原 #1905 不写它的验收事实保留；字符串不trim或规范化，数值只检查表示和Go int32/uint32范围。

原XUI Blackhole builder显式只接受none/http，缺失/空/未知保真实失败，不采用Core absent response零配置fallback。Freedom原builder不复制Core完整业务校验，Compile只证明typed保存/renderer消费，不声称Core运行接受或网络效果。local词法presence/token保真与原typed持久omitempty/零值/unknown剔除和range-string输出分开；完整合同及最小真实同库重开证明见 [任务](workers/outbound-direct-form.md)。不复制Reference业务代码，无新依赖。

## 已有 SOCKS5 / HTTP 出站五字段表单 #1903

PM 实核共享只读 checkout：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。实读 Core `infra/conf/{socks,http}.go` 的 client Config/Build；面板 `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` 的打开/重置/取消/提交和相应协议布局、`protocols/{server-target,socks,http}.tsx`、`frontend/src/schemas/protocols/outbound/{socks,http}.ts`。八文件与固定 commit 同字节，size/SHA256 在本题 `.local/outbound-proxy-form/reference-read.json`；未修改共享 Reference，Worker 须自行实读适用源码。

Core client Build 支持原 compiler 的扁平 address/port/level/user/pass，并映射单 server/至多单 user。采用面板单上游地址端口和可选认证分组、打开取当前值/取消不提交；XUI 的完整五字段包含 user_level，沿现 Keep/Set/Unset/LosslessNumber 与共享 remount/pending 机制，密码控件及原摘要隐藏。拒绝 servers/users 兼容形状、Email/HTTP headers、新协议/网络安全写入、schema defaults/空值 seed/trim、普通 JSON 重建与新依赖；不复制 Reference 业务代码。

原 XUI builder 要 address 非空无首尾空白、port 1..65535、username/password 同时为空或同时提供；表单只检查输入表示、port 范围和 uint32，不复制业务 validator或自动清另一凭据。原 typed 持久解码丢 unknown、scalar absent/null 回零、空认证 omitempty，与 local 未编辑 token/presence 保真分别描述。完整行为和最小同库新进程新页面实际五控件回读/Compile证明见 [任务](workers/outbound-proxy-form.md)，不将字段输出当代理认证/转发效果。

## 已有两 P0 入站 FinalMask / QUIC 表单 #1900

PM 实读固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_finalmask.go` TCP/UDP loader、Mask.Build、QuicParamsConfig/FinalMask；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的完整 `frontend/src/lib/xray/forms/fields/FinalMaskField.tsx`、`frontend/src/schemas/protocols/stream/finalmask.ts`（实际路径）与 `lib/xray/forms/transport/FinalMaskForm.tsx` 列表/默认/组织/QUIC 部分。四文件均核共享文件与固定 commit 同字节，digest 在 `.local/inbound-finalmask-form/reference-read.json`，共享 checkout 只读；Worker 自己实读适用内容。

采用 TCP/UDP 列表 Add/Remove/稳定行与 QUIC 分组；拒绝面板新版 udphop type/extra flags、string UDP Hop、默认 seed/mount 迁移、换 type 清 settings、transport 隐藏及新依赖。XUI 原 advanced.FinalMaskConfig 的 TCP4/UDP8 type string 与任意 RawMessage JSON、QUIC14/对象 ports.range/interval 和真实 tags 决定本题合同，不将 settings 缩为 object 或内部专用字段。

复用现 XHTTPField/BigInt/LosslessNumber 与 Sockopt 对象/列表/成员 presence 机制；新 raw JSON 控件只检查表示。未编辑 unknown/数字 token 保 local，四 uint64/三个 int64 精确，业务范围交原 validator；absent QUIC 不实例化，折叠/切选项不清输入。typed 保存的缺省/零值/unknown 剔除与 RawMessage 内精确值保留边界另见 [任务](workers/inbound-finalmask-form.md)，不据 Compile 输出声称 mask/QUIC/UDP hop 网络效果。

## 已有两 P0 入站完整 Sockopt / Happy Eyeballs 表单 #1898

PM 实核共享只读 checkout：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`，3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。实读 Core 完整 `infra/conf/transport_sockopt.go`；面板 `frontend/src/pages/inbounds/form/transport/sockopt.tsx`、`schemas/protocols/stream/sockopt.ts`、`lib/xray/forms/fields/SockoptCustomField.tsx`、`lib/xray/forms/transport/CustomSockoptList.tsx`。文件 digest 在本题 `.local/inbound-sockopt-form/reference-read.json`，Worker须自己实读，不改变共享checkout。

采用明确分组、标题条目/Add/Remove与原值回读。XUI原 `advanced.SockoptConfig` 的20字段使用真实json tags，HE4保bool/uint64/uint32/uint32，custom6均string且含network；不照搬面板V6Only/tcpcongestion别名、漏network/number value、enum缩减、非负输入、TFO bool-only、default/HE250或type=int/level=6 seed，不采用跨写transport preset或XFF tags分隔。

复用现TLS稳定行、Keep/Set/Unset、逐行数组/BigInt/LosslessNumber。Sockopt/HE Keep-Use-Unset只显式建立空对象，custom Keep-Use-Unset/Add空对象，成员各自保presence；折叠/动作/类型切换不清值。TFO number允许合法有限负数/小数/指数，现provider负责业务上界；HE精确uint64不经Number。absent HE不实例化，present0仅原renderer输出interleave1/maxConcurrentTry4，不回写Draft。local词法保真与原typedDB零值/unknown剔除/TFO float64规范化明确分开。完整合同与本次最小生产证明取[任务](workers/inbound-sockopt-form.md)，不复制Reference业务代码或引依赖，不冒称平台调优/HE竞速已实测。

## 已有 VLESS 入站 REALITY 九字段表单 #1889

PM实核共享只读干净checkout `MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`、`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，实际读3x-ui `frontend/src/pages/inbounds/form/security/reality.tsx`及`frontend/src/schemas/protocols/security/reality.ts`，Core `infra/conf/transport_security.go`完整REALITYConfig/Build。文件SHA256及来源版本在本题local `preflight/facts.json`，Worker须自己实读适用源码。

采用服务端Target/ServerNames/PrivateKey/ShortIDs与客户端Fingerprint/ServerName/PublicKey/ShortID/SpiderX分组，保原string[]而用逐行明确输入。复用原Keep/Set/Unset、lossless文本及pending/remount；私钥原值摘要隐藏、Set密码输入。拒绝扫描/生成、默认fingerprint/spiderX、trim/逗号拆分、legacy dest兼容、ML-DSA/version/fallback limits和更多字段/依赖。XUI真实九成员是无JSON tag的Go载体，入站C15-F04只输出前四，后五仅保存；不能照搬面板client settings布局或Core额外surface。

原Core Build区分server与client，target/key/serverNames/shortIds须已有合法输入；先核新隔离target/官方连接，选ShortIDs A→B与新旧参数/身份连接证明原Push生效。prepared key/target/TLS/Node/Client不是中心生成、Bootstrap、hostsystemd或公网target可靠性交付。local词法保真与typed DB零值规范化/renderer omitempty明确区分，完整合同与结束点见 [本题](workers/inbound-reality-form.md)。

Worker在相同固定Reference独立实读并先验证真实前置：官方26.7.28的x25519公钥标签实际为`Password (PublicKey)`；原OpenSSL target未完成有效握手，改用本题新Go TLS1.3/X25519 target与ECDSA P256证书、SNI `front.reality.test`。官方Freedom默认loopback限制用仅允许本题marker地址/端口的预备规则解决；不更改产品provider。合法身份取得VLESS专属marker，错误ShortID/UUID不能取得，普通fallback TLS不计成功。浏览器长TMPDIR的Unix socket失败改用指向本题目录的存活`/proc/<pid>/fd/<fd>`短别名，物理资源仍在本题local。失败、纠正与正常关闭留Worker notes和运行材料；PM独立新run沿正常网页Save/Compile/Push亲验通过。

## 已有 VLESS/Hysteria2 入站 TLS 表单 #1880

PM实核共享只读干净checkout `MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`、`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`；实际读3x-ui `frontend/src/pages/inbounds/form/security/tls.tsx`、`schemas/protocols/security/tls.ts`，Core `infra/conf/transport_security.go` 的TLSConfig/TLSCertConfig/Build。文件SHA256在本题local `preflight/reference-read.json`。现XUI保存载体是15个Go-cased成员和Certificates，证书6个JSON-tag成员，ocspStapling为uint64；PinnedPeerCertSHA256是string，不能照搬面板string[]。

采用常用/高级/证书列表分组、显式条目增减，复用现lossless及Keep/Set/Unset；字符串数组逐行原样保空/重复/顺序，Certificates默认Keep、Use复用或从absent/null建空列表、Unset明确删键，Add只建空条目，不seed。uint64用BigInt范围/LosslessNumber写；普通版本/组合留原provider。拒绝面板默认ALPN/min-max/证书seed、trim/分隔符转换/枚举缩减、inline PEM、自动获取/生成证书或ECH、MasterKeyLog/ECH sockopt、新依赖及普通JSON重建。

原C15-F03共同输出ALPN/min-max/cipher/session/curves，入站另输出证书/rejectUnknownSni/echServerKeys；ServerName/Fingerprint/DisableSystemRoot/pin/name/ECHConfigList六字段仅出站输出，表单保存但明确入站不生效。AllowInsecure true原typed Compile失败/零产物，false不输出旧键；不得禁保存、代填pin/name或放宽认证。证书路径是预备目标Node文件，表单不签发/上传/分发；ECH值正常编辑保存且不公开日志/评论/截图。local未编辑presence/数字token保持；Go scalar零值与证书omitempty的保存规范化如实区分。完整合同和一条VLESS证书A→B/TLS1.2→1.3最小应用证明见 [本题](workers/inbound-tls-form.md)，不重跑旧TLS/协议矩阵。

## 已有 Hysteria2 传输与 masquerade 表单 #1867

PM 实核共享 checkout 干净只读：`MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`、`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。实际读 3x-ui `frontend/src/pages/inbounds/form/protocols/hysteria.tsx`、`schemas/protocols/stream/hysteria.ts`、`components/form/HeaderMapEditor.tsx`；Core `infra/conf/transport_method.go` 的完整 Masquerade/HysteriaConfig/Build、`transport/internet/hysteria/hub.go` 的 Listen/ServeHTTP/AuthHTTP/StreamDispatcher。文件 SHA256与版本证据保于本题 `.local/read-reference-catalog.json`。

采用 Version 真实值只读、timeout、Type 与 file/proxy/string 分组、单值 header 行；复用 XUI 现 Keep/Set/Unset 与 lossless local 回写。对象默认保持 absent/null/{}，明确 Use object 复用现成员或建立空对象，Unset 才移除对象；Type/折叠不清字段、不 seed。Content 需多行 string，timeout 为 uint32、status 为 int32，只检输入表示，组合由原后端。固定 Core timeout0 输出60、Type lowercase 分支、string status0 默认200；这些解释不回写 Draft。

拒绝面板开关默认八字段 seed、schema defaults/type 隐藏清值、独有 xForwarded、另一个 transport.Auth、status599 上限、空键剪枝/trim 和普通 JSON 重建，不复制 Reference 业务代码、不引依赖。真实 XUI wire为 `transport.Hysteria.Masquerade` Go-cased 八字段，原 #1865 typed provider与认证独立：PM04 Client/Binding→settings.clients→validator，HTTP/3 masquerade只处理普通/未成功认证请求，TCP StreamDispatcher仍要求auth。目录、上游/TLS由目标 Node 预备，本表单不创建/分发。完整冻结与最小实际应用证明见 [本题](workers/hysteria-inbound-form.md)。

## 已有 VLESS WebSocket / gRPC 完整传输表单 #1863

PM实核干净只读checkout `MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`、`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。实读3x-ui `frontend/src/pages/inbounds/form/transport/{ws,grpc}.tsx`、`schemas/protocols/stream/{ws,grpc}.ts`、`components/form/HeaderMapEditor.tsx`；Core `infra/conf/transport_method.go` WS/GRPC Config/Build和 `transport/internet/websocket/{config,hub,connection,dialer}.go`、`grpc/{config,hub,dial}.go`。现provider为WS五与GRPC八Go-cased字段；3x-ui仅三gRPC字段，不能缩减PRODUCT/pinned Core/原provider八字段。

采用WS Host/Path常用、Headers/PROXY/heartbeat高级，gRPC前三常用/五高级，map行输入与明确取消/提交；复用Keep/Set/Unset和lossless局部回写。拒绝schema默认、trim/自动seed、空值剪枝、普通JSON重建、Headers.Host迁移、新依赖；不复制业务代码。string原样、WS uint32/gRPC signed int32按真实表示；现gRPC renderer仅输出归零非正timeout/负window，表单保保存值。

WS hub实际检查Host/规范化Path，PROXY/heartbeat作用于入站；Headers为客户端请求头，legacy Host由Core Build解释不回写Draft。gRPC ServiceName控制service/stream路径，正timeout供server/client keepalive；Authority/MultiMode/PermitWithoutStream/InitialWindowsSize/UserAgent为客户端行为，入站仅保存/输出（server同时注册Tun/TunMulti）。PM独立生产证明WS Host/Path和gRPC ServiceName实际新旧连接通过，使用官方自定义 `/after1863/Tun|TunMulti` 路径，全部13字段由新表单保存/编译；gRPC保存IdleTimeout=-17、InitialWindowsSize=-1，原输出为0，未回写Draft。完整输入/保真/实际证明见 [唯一任务](workers/ws-grpc-inbound-form.md#pm-独立验收与交付)。共享Reference不改，旧运行树不重验。

## 已有 VLESS/XHTTP 完整字段表单 #1861

PM只读实核干净共享checkout：`MHSanaei__3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e`、`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c`。实读3x-ui `frontend/src/pages/inbounds/form/transport/xhttp.tsx` 全表单、`schemas/protocols/stream/xhttp.ts` schema与六字段XMUX、`lib/xray/stream-wire-normalize.ts` XHTTP归一化；Core `infra/conf/transport_method.go` SplitHTTPConfig/Build、`common.go` Int32Range/ParseRangeString、`transport/internet/splithttp/{hub,config,dialer}.go` 对应字段消费。

采用27字段覆盖、常用/高级分组、真实host/path/mode/padding/session/seq/uplink输入和XMUX六字段；使用现React及lossless-json局部回写。XUI的wire是`inbounds[].transport.XHTTP` Go-cased成员和同级`xmux`原camelCase字段，不是Reference的streamSettings或最终CoreJSON。Keep/Set/Unset明确presence，int32 integer/range text和signed int64 BigInt输入保类型/词法；表单没有第二真值、自动保存或Push。

不采用3x-ui schema/hydration/fresh-XMUX seed、enableXmux、side/mode/obfs隐藏时删除、互斥自动清另值、空/false/0剪枝、legacy迁移或wire修复；不引依赖、不复制Reference业务代码。Core缺省解释留原后端，表单不回写默认。客户端headers、method/session生成/分块/节流/NoGRPC/XMUX只标入站保存/输出；NoSSEHeader等真实入站消费边界沿[PM06合同](../PM06/workers/xhttp-inbound-fields.md)。完整字段与最小证明见 [本任务](workers/xhttp-inbound-form.md)。

独立生产HTTP探针进一步核 `config.go:GetNormalizedPath` 与 `hub.go:ServeHTTP`：默认sequence placement为path会在实际请求路径补末尾斜杠；probe按真实Core规则请求，不把运行缺省写回Draft。新表单/原Save/重开/Compile/原Push的实际结果见 [独立验收](workers/xhttp-inbound-form.md#pm-独立验收与交付)，不重跑已accepted1859矩阵。

## 已有入站基础字段 #1855

实际只读 checkout `/work/xui/reference_projects/MHSanaei__3x-ui`，HEAD `2730e4d071ae7d05225d44930463fccfa89b630e`。PM 实际读取 `frontend/src/lib/xray/inbound-form-adapter.ts` 及 `frontend/src/pages/inbounds/form/InboundFormModal.tsx` 的载入、基础字段、advanced、取消和保存链；manifest仅是定位，已核实际HEAD。

采用：已有入站明确身份，编辑模式 protocol 只读；基础字段独立组织；打开时取当前对象，取消不提交；明确提交后再走既有保存链，错误仍可见。现代表单仍保未绑定子树的思路适用于 XUI 当前本地高级 JSON。

拒绝：其 `coerceJsonObject` 把坏 JSON 变 `{}`、缺省/空网络补全、schema默认值、自动tag/随机端口/凭据/证书、协议切换和第三层入站流量；不采用 wire payload 拼 Core JSON、字段剪枝/trim/归一化、AntD/react-hook-form/Zod 或新依赖。没有复制 Reference 业务代码。

XUI 的 `InboundConfig`/`DraftInbound` 已承载 tag/listen/port/default_outbound_id。`NormalizeDraft` 只在原后端编译路径把空listen投影为 `0.0.0.0`，空default表示无显式映射；`CompileMinimalRouting` 以现有 outbound ID 查实际tag。UI不持久化这些默认、不替换dangling引用。使用原 lossless-json 对当前本地 inbounds 文本改明确字段，保未编辑值、大数和absent/null。完整行为及实际证据见 [本任务](workers/inbound-basic-form.md)。

实际编译器严格限制协议payload键：VLESS仅decryption/flow，HY2仅version=2；未知键仍可在local载体保留，但原编译返回错误，基础编辑不代修。PM生产证明按真实前提使用合法payload、现存sockopt字段及raw patch大数/null，组件另证明未知高级子树无损。只读 Xray-core HEAD `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 Freedom redirect 地址/端口语义用于双真实marker出站判定路由A→B，不改Reference或生成新业务默认。

## 已有七 P0 出站共同基础字段 #1942

PM16-1942 本人实际读固定 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 infra/conf/xray.go OutboundDetourConfig/Build，以及 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 frontend/src/pages/xray/outbounds/OutboundFormModal.tsx 共同 tag/sendThrough 控件、frontend/src/lib/xray/outbound-form-adapter.ts rawOutboundToFormValues/formValuesToWirePayload。固定字节摘要与shared上级读取记录相符，本人阅读片段/字节存 assigned `.local/outbound-basic-form/reference/`；只读git命令使用精确safe.directory，不修改共享checkout。

采用同协议共同基础分组和源地址含义，结合XUI原lossless/local/Save/Compile、tag Keep/Set（必有键）与send_through Keep/Set/Unset；不采用trim、强制非空tag、_bl_保留前缀、targetStrategy/协议切换/默认值或最终JSON重建。Core支持origin/srcip/CIDR的解释保留在Core，不新增UI业务validator或宣称主机绑定/网络适用。无外部源码复制。

本人核XUI ir.OutboundConfig、drafts.OutboundConfig/preview.outboundCarriers、七typed builder共同Tag/SendThrough传递、C17-F03非空输出与C17-F04稳定ID→tag；dependency只graph，原normalize排序/fingerprint/maps/trace允许派生变化。C29-F04/F06和C17-F03/F04的CSV/MD共同字段机械同文，无Go/owner边变化。新任务只补共同Webconsumer，完整采用/拒绝与亲验合同见[任务](workers/outbound-basic-form.md)。
