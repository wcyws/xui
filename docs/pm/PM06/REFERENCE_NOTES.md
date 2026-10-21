# PM06 当前 Reference

## WARP 两 runtime scalar #2147

[唯一当前合同](../PM16/workers/warp-wizard.md)复用 pinned Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 完整 `infra/conf/wireguard.go` 与实际 `proxy/wireguard/client.go` tun/resolve、bind reserved/endpoint。NoKernelTun true 明确gVisor userspace；ForceIPv4v6是有v4先选v4，不承诺连接失败重试。原C17-F03只映射独立两scalar、旧zero保省略，Interface/Workers不映射。C15-F05原clamped X25519/RawURL provider直接调用，WARP service只做Std Base64编码适配，不复制第二key generator。原完整Compiler产物不由probe补字段，实际Core/隧道边界取新任务；旧WG/Sockopt证明保持原版本，不以参考面板强改探针JSON的成功代替生产消费。

## SOCKS5 / HTTP / WireGuard 同级 Sockopt #2105

PM06 本题实核只读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：完整 `infra/conf/transport_sockopt.go` 20/HE4/Build 与 `infra/conf/xray.go` sender stream Build；SOCKS/HTTP client 经 proxyman outbound handler 原 dialer/stream，WireGuard client 外层 UDP 经 `DialSystem(...SocketSettings)`。三协议都使用同级 Sockopt，采用原 helper 与仅 `{sockopt}` 的 stream，保持原协议 settings/身份。Blackhole 原 `proxy/blackhole/blackhole.go` 仅响应/丢弃无拨号，不增加 Sockopt consumer。

实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/lib/xray/outbound-form-adapter.ts` raw/form 完整读写与 `frontend/src/pages/xray/outbounds/OutboundFormModal.tsx` open/onOk/Sockopt 分组；采用正常完整字段/同级非 stream shape，不复制 seed/default/normalize/trim/联清、面板 validator 或 Core retry/平台逻辑。WG Interface/Workers 中性仅存与 sockopt.interface 分开；HTTP 仍 TCP。完整控件 typed/wire 保留不保证每项在 UDP 隧道/每个平台生效，原 HE 默认仅输出，原入站 gate 保持。固定来源与完整正常生产证明只取 [#2105 冻结任务](workers/dialing-sockopt.md)。#2103/#1926 原独立证明按版本保留。

## Freedom 同级 Sockopt

#2103 PM 实读固定只读 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_sockopt.go` 完整 Sockopt/HE/Build 与 `infra/conf/xray.go` 的 OutboundDetourConfig.Build sender/stream 路径；Sockopt 属于出站 sender stream，Freedom 可仅有 sockopt，不须 network/security。复用 XUI 唯一现 RenderSockopt，完整 20 wire 与 HE 0→1/4 只输出，原持久与 helper 不改。字段范围、真实失败和最小正常链见 [本题冻结合同](workers/freedom-sockopt.md)。

实读 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 outbound wire adapter rawToForm/formToWire 与 outbound modal hydrate/onOk/SockoptForm rendering。采用非 stream 协议同级 Sockopt 与正常控件 round-trip；拒绝默认 seed/normalize、联清/修复/trim/额外校验与其他协议扩展。按真实 XUI 原纯值 controls 最小复用，入站 gate 仍 VLESS/HY2；无新 manifest ID，不复制 Reference 业务代码或声明平台网络效果。必要实读副本/hash 封存自身 `.local/freedom-sockopt/reference/`；Worker 独立读实际固定源码。

## 独立 DownloadSettings

#2095 实读干净共享 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 SplitHTTPConfig/Build、StreamConfig/Build → memory settings → splithttp decideHTTPVersion/getHTTPClient/Dial、client 请求响应、hub session map、DialSystem/DefaultSystemDialer；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 xhttp/stream schema、实际 outbound form、hydrate/raw adapter/normalize。完整本题函数位置及行为取 [冻结任务](workers/xhttp-download-settings.md#固定-core-语义与-reference-取舍)，Reviewer 原件只证明来源，不替代 PM 判断或产品验收。

采用一层独立 Stream 的 endpoint/security/XHTTP27/可选高级字段、父 session ID 复用和下载独立 GET/connection pool；父 penetrate=true 在 Core 内存阶段整体覆盖下层 Sockopt，保存/wire 两原对象保持。父 stream-one 禁令不套下层；仅实际下载 TLS H3+brutal 拒绝，保持其他原叶能力。由 VLESS 聚合 carrier/C17-F03 唯一合成，叶 renderer/原 Save 不改。固定面板下载仅未知 JSON 透传，没有完整 typed 子表单；复用布局/既有控件，拒绝 passthrough、seed/normalize 剪值、自动继承/联清、递归/第二 outbound/身份源。独立正常表单保存重开/完整 Compile 与 TLS 下载正负控已通过，字段方向及实际证明取[任务验收](workers/xhttp-download-settings.md#实际实现材料与-pm-独立验收)。

旧 `advanced/finalmask_render.go` 直接输出 `QuicParamsConfig.UdpHop.Interval` 的 `{from,to}`，固定 Core `infra/conf/common.go:313-329` 只接受整数或 range string，完整 rich 产物真实报 `Invalid integer range, expected either string of form "1-2" or plain integer.`。PM06/C16-F06 后续入口取任务[旧 QUIC 边界](workers/xhttp-download-settings.md#旧-quic-wire-兼容缺口)，本题不在下载 helper 旁路修叶；完整 authored 保存/编译不代表 QUIC Core 兼容。

## Hysteria2 出站上游认证

PM 在 #1920 本次实读两个干净共享 checkout：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/hysteria.go` 全文、`infra/conf/transport_method.go` 完整 HysteriaConfig/Build、`transport/internet/hysteria/dialer.go` 与 `hub.go` AuthHTTP/Listen；3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/schemas/protocols/outbound/hysteria.ts`、`schemas/protocols/stream/hysteria.ts`、`pages/xray/outbounds/transport/hysteria.tsx`。沿用登记 Reference，无新 manifest ID，不改共享源码/配置，不复制业务代码。

Core client settings 仅 version/address/port；HysteriaConfig.Build 将 Auth 原值传到 transport，dialer 以认证 header 发起 HTTP/3 请求并要求成功认证响应。入站 AuthHTTP 优先 validator 的实际 users，Core 另有 transport Auth fallback，但 XUI 继续 PRODUCT 的 PM04 Client/Binding→settings.clients/validator 单一入站身份，新增共享字段仅出站输出。Core timeout0 解释为60，非0为2..600，保存不回写默认。

采用面板 endpoint 与 transport auth/timeout 分层，XUI 表单复用现 Keep/Set/Unset/lossless/password 控件，实际 Version 只读。拒绝面板 default seed、出站 masquerade、入站 fallback 认证和额外 congestion/up/down/udphop 字段；不新建认证 provider、Client 关联、探测或完整 TLS/advanced 表单。完整交互、随交材料与未改写官方 Core 认证正负证明范围见 [本题 task](workers/outbound-hysteria-auth.md)。

## REALITY ShortID 追加

PM在#1896实际只读核共享3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `frontend/src/pages/inbounds/form/useSecurityActions.ts` randomizeShortIds及 `security/reality.tsx` ShortIDs按钮；Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `infra/conf/transport_security.go` ShortIds分支。Core解hex并使用8字节槽位，与XUI既有8字节→16位lowercase hex provider一致。沿用登记Reference ID，不改共享源码/manifest，不复制业务代码。

采用面板用户显式按钮操作编辑值；不采用RandomUtil浏览器随机、整列表替换、split/trim/filter或额外字段/扫描。XUI改为一次中心bodyless POST `/api/v1/security/reality/short-id`、原Result/no-store和现表单guard，成功只将一个值加入有效ShortIDs列表，保空/重复/顺序与客户端ShortID。HTTP方法/错误沿实际已交keypair handler/common/composition/REST择优，生成与Submit/Save/Compile/显式Push独立。完整冻结行为与必要证明见 [本题task](workers/reality-shortid-form.md)。

## REALITY 配对生成

PM在#1892实际只读核两个共享checkout，HEAD与指派一致且干净：Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`、3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`。Core实际读 `main/commands/all/{x25519,curve25519}.go` 和 `infra/conf/transport_security.go` 的REALITYConfig/Build；面板读 `frontend/src/pages/inbounds/form/useSecurityActions.ts` 的genRealityKeypair、`security/reality.tsx` 的key字段/按钮，以及 `internal/web/controller/server.go` getNewX25519Cert→`internal/web/service/server.go` GetNewX25519Cert。

采用Core32字节X25519、clamp位处理、同私钥派生公钥和Raw URL Base64；本地provider用标准库crypto/rand、crypto/ecdh、encoding/base64并真实处理随机失败。Core CLI另算Hash32且打印文本，面板执行CLI再按行解析；XUI不引入这些生产依赖或额外产物。REALITY inbound只输出PrivateKey，PublicKey留原typed存储，实际官方客户端消费对应公钥证明兼容。沿用固定Reference ID/commit，不改manifest或共享源码。

采用面板显式按钮→中心API→仅两字段的交互；不采用GET生成、CLI输出解析、明文private输入、自动清空/额外算法、ShortID生成/target扫描、默认seed或其他功能。XUI新增bodyless POST和no-store响应，复用现Result/ApiClient/FieldEdits与local提交状态，额外失效只针对已授权异步请求。完整输入/HTTP/consumer和必要证明在 [本题合同](workers/reality-keypair-form.md)。

## Hysteria2 masquerade

本题 PM 实际只读核对共享 Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 与 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，两 checkout 干净。实读 Core `infra/conf/transport_method.go` 的完整 Masquerade/HysteriaConfig/Build、`transport/internet/hysteria/{config.proto,hub.go,dialer.go}`；面板实读 `frontend/src/schemas/protocols/stream/hysteria.ts` 与 `frontend/src/pages/inbounds/form/protocols/hysteria.tsx`。无新 manifest ID，不复制 Reference 业务代码。

采用 Core 的 type/dir/url/rewriteHost/insecure/content/headers/statusCode 八字段；Listen 按 type lower-case 分派默认/404、file、proxy、string，但保 authored 拼写。AuthHTTP 先走原身份 validator，成功后 StreamDispatcher 才交隧道；masquerade消费认证未成功的 HTTP/3 请求。dialer不消费masquerade，所以本新增只供入站，共享出站非nilmasquerade明确拒绝，原无masquerade行为保持。timeout0仅输出60，不回写保存值。

file实际使用目标Core已有目录；proxy实际ReverseProxy需要 http/https URL 与Host，rewriteHost决定上游Host，insecure只控制上游TLS；不可达保持502，不后台探测或自动部署。string直接消费content、header map和statusCode，0默认200。定向读取 Core `go.mod` 固定 apernet/quic-go `6c6cc9bcb716` 的 `http3/response_writer.go`：非零WriteHeader接受100..999，1xx先发informational再由Write补200，204/304无body；XUI仅校验这一实际写响应边界，不照抄面板599上限。

新增typed pointer字段保 unset/显式空、false、0、空headers与对象presence，必要clone隔离输入。拒绝面板auto-seed/按type删除、独立Auth及pinned Core不存在的xForwarded；不新建RawPatch/最终JSON注入或第二配置源。精确字段、错误和证明见 [本题冻结任务](workers/hysteria-inbound-masquerade.md)。定向HTTP3依赖副本及provider哈希在 `/work/xui/.local/pm06-hysteria-masquerade-1865/`，旧Reference/工具/运行树只读，不执行旧fixture或VM。

PM 新生产终验补读 pinned `proxy/hysteria/{client.go,server.go,account/config.go}`、`transport/internet/hysteria/conn.go`、`proxy/freedom/freedom.go` 与 `infra/conf/freedom.go`：原HY2 validator已认证，Freedom默认阻断私网目标。独立本地隧道探针经已有typed `FreedomFinalRule`仅准许本次127.0.0.1/32 TCP marker端口，不改auth/default或新增产品规则；首次漏此预备输入的失败attempt完整保全。正常原Push及每个masquerade模式的合法隧道/错误身份反证已通过，具体边界见任务验收。

## 完整 XHTTP 入站字段

PM 实际只读核对两个共享 checkout，均干净；不切换或修改它们：

- `XTLS/Xray-core`：`5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`/work/xui/reference_projects/Xray-core`。实读 `infra/conf/transport_method.go` 的完整 SplitHTTPConfig/Build、`infra/conf/common.go` 的 Int32Range/ParseRangeString、`transport/internet/splithttp/{config.proto,config.go,hub.go,dialer.go,xpadding.go}` 的字段解析与实际入站/客户端调用。
- `MHSanaei/3x-ui`：`2730e4d071ae7d05225d44930463fccfa89b630e`，`/work/xui/reference_projects/MHSanaei__3x-ui`。实读 `frontend/src/schemas/protocols/stream/xhttp.ts`、`frontend/src/lib/xray/stream-wire-normalize.ts`、`frontend/src/pages/inbounds/form/transport/xhttp.tsx`。

采用官方字段名、四个 mode、明确 placement/mode 错误、整数/范围文本及独立 XMUX 合成。新增字段按 authored presence/value 保存；Core 自身解释缺省值，XUI 只延续原 empty mode→auto。范围支持官方 int32 整数或字符串形式，保留输入的类型和范围方向，不把范围排序后保存。headers 不能含大小写任意的 Host；GET 和 header/cookie 上行仅 packet-up；session/seq 支持 path/query/header/cookie；padding 支持 queryInHeader/header/query/cookie 与 repeat-x/tokenish。

入站真正读取 host/path/mode、padding、session/seq placement/key、uplink placement/key、scMaxEachPostBytes、scMaxBufferedPosts、scStreamUpServerSecs、serverMaxHeaderBytes、noSSEHeader。headers、uplinkHTTPMethod、sessionIDTable/Length、uplinkChunkSize、noGRPCHeader、scMinPostsIntervalMs 和 XMUX 在同一官方解析对象中合法，但其相应生成请求、生成 session、分块、节流或连接池行为在客户端；入站保存/Compile 保真不等于它们控制服务器行为。headers 不是入站自定义响应头，noGRPCHeader 不是 noSSEHeader。

拒绝面板 normalizeXhttpForWire 的按 side/mode 删值、false/0/空字符串剪枝、legacy 键迁移、XMUX 冲突自动删 maxConcurrency、hydration 默认值与保存修复；无历史配置迁移需求。新载体不用 extra/raw passthrough、enableXmux、downloadSettings 或第二份 XMUX。所有业务链仍沿真实 Draft/Compiler/Push；不复制 Reference 业务代码、商业模型或拓扑。

精确字段、presence、合法组合和证明在 [本任务](workers/xhttp-inbound-fields.md)。Reference 的缺省/范围解释是固定版本事实，不变成永久 Core 版本产品限制。
