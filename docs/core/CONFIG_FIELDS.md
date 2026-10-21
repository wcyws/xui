# Xray 配置字段与计量口径

本文件保留产品明确需要的字段细节，供PM05/06/10/11/16按需查询；产品边界和行为以[PRODUCT](PRODUCT.md)为准，函数合同见[当前目录](../catalog/README.md)。旧规划的角色、双槽、每节点用户额度、重复函数表和固定测试Gate已删除，不在此保留。

字段须按Reference中实际目标Core版本核对；字段列表表示应支持的产品范围，不声称任意Core版本都可用。配置模型只返回值，中心保存由Draft/Client服务承担，编译不连接SSH。

## 传输与安全分层

P0传输为RAW、XHTTP、WebSocket、gRPC、Hysteria；不支持旧QUIC、mKCP、旧HTTP/2、HTTPUpgrade。VLESS Encryption属于协议配置，不属于stream security。TLS保留serverName、alpn、min/maxVersion、cipherSuites、allowInsecure、fingerprint、rejectUnknownSni、disableSystemRoot、sessionResumption、pinned cert、ECH和证书链等目标版本字段；REALITY密钥在中心生成，按正常Draft保存流程存储。

### C14.1 XHTTP 字段覆盖要求

P0 必须保留 3x-ui 当前模型中的现代字段，不得只实现 path/host：

- `path`, `host`, `mode`: auto/packet-up/stream-up/stream-one
- `xPaddingBytes`, `xPaddingObfsMode`, `xPaddingKey`, `xPaddingHeader`, `xPaddingPlacement`, `xPaddingMethod`
- `sessionIDPlacement`, `sessionIDKey`, `sessionIDTable`, `sessionIDLength`
- `seqPlacement`, `seqKey`, `uplinkDataPlacement`, `uplinkDataKey`
- `scMaxEachPostBytes`, `scMinPostsIntervalMs`, `scMaxBufferedPosts`, `scStreamUpServerSecs`
- `serverMaxHeaderBytes`, `uplinkHTTPMethod`, `headers`
- `uplinkChunkSize`, `noGRPCHeader`
- `xmux`: `maxConcurrency`, `maxConnections`, `cMaxReuseTimes`, `hMaxRequestTimes`, `hMaxReusableSecs`, `hKeepAlivePeriod`
- outbound 侧的独立 `downloadSettings` 已由 [#2095 合同及独立验收](../pm/PM06/workers/xhttp-download-settings.md#实际实现材料与-pm-独立验收)接通：普通 VLESS 聚合 `download_settings` 一层 optional typed 对象，显式 address/port、matching XHTTP27、独立 none/TLS/REALITY 与可选 Sockopt/FinalMask/XMUX，由原 C17-F03 唯一合成 wire。原 Save/Frozen 直接消费，无递归或第二身份来源。

字段展示可分“常用/高级”，但保存、编译、导入和 Diff 不得丢字段。

目标固定 Xray 26.7.28：父 stream-one不能配置下载，下层mode沿原validator；下载GET复用父session ID，但目标、安全、Host/Path与客户端池独立。父penetrate=true在Core内存阶段整体覆盖下层Sockopt，保存/输出两个原对象，不作merge或继承回填。下载仅TLS ALPN ["h3"]的实际H3与brutal拒绝以免Core panic，其他组合沿原叶验证。正常完整字段表单/原Save/新PID-profile回读/完整Compile及单条TLS下载正负控已PM独立亲验；不自动seed/剪值/联清，服务端字段保存/输出不推客户端效果。

已发现旧C16-F06把`quicParams.udpHop.interval`输出为`{from,to}`，固定Core仅消费整数或range string，rich完整产物真实报`Invalid integer range, expected either string of form "1-2" or plain integer.`。本题QUIC字段全保存/编译通过，Core兼容未过，下载helper不改旧renderer；原失败/input/产物hash及PM06/C16-F06后续入口见[未修边界](../pm/PM06/workers/xhttp-download-settings.md#旧-quic-wire-兼容缺口)。


### C16.1 Sockopt 字段覆盖

- `mark`
- `tcpFastOpen`
- `tproxy`: off/redirect/tproxy
- `acceptProxyProtocol`
- `domainStrategy`: AsIs、UseIP、UseIPv6v4、UseIPv6、UseIPv4v6、UseIPv4、ForceIP、ForceIPv6v4、ForceIPv6、ForceIPv4v6、ForceIPv4
- `dialerProxy`
- `tcpKeepAliveInterval`, `tcpKeepAliveIdle`
- `tcpcongestion`: bbr/cubic/reno
- `tcpWindowClamp`, `tcpMaxSeg`, `tcpUserTimeout`
- `penetrate`, `V6Only`, `interface`, `tcpMptcp`
- `addressPortStrategy`
- `trustedXForwardedFor`
- `customSockopt[]`: system/network/type/level/opt/value
- `happyEyeballs`: `tryDelayMs`, `prioritizeIPv6`, `interleave`, `maxConcurrentTry`

### C16.2 FinalMask 与 QUIC Params 字段覆盖

TCP mask：`fragment`, `sudoku`, `header-custom`, `xmc`。

UDP mask：`salamander`, `mkcp-legacy`, `header-custom`, `xdns`, `xicmp`, `noise`, `sudoku`, `realm`。

QUIC Params：

- `congestion`: reno/bbr/brutal/force-brutal
- `bbrProfile`, `debug`
- `brutalUp`, `brutalDown`
- `udpHop.ports`, `udpHop.interval`
- `initStreamReceiveWindow`, `maxStreamReceiveWindow`
- `initConnectionReceiveWindow`, `maxConnectionReceiveWindow`
- `maxIdleTimeout`, `keepAlivePeriod`
- `disablePathMTUDiscovery`, `maxIncomingStreams`


### C20.1 中转预设

[#2143 正常 Relay](../pm/PM11/workers/normal-reality-relay.md)当前只消费 `vless_raw_reality`：管理员明确不同 Node 对、已保存源入站及代理地址/监听/端口/REALITY target/SNI/fingerprint/flow，SSH 地址独立。link 私有协议凭据/稳定 service 身份由同库 owned reader 授信；不成为普通 GlobalClient/B。Update 固定 Node/模式/入口集合，Delete 须先显式解除活引用并 Save；不自动直连、补默认或级联用户。实际 HTTP 字段取 [现行五接口](../catalog/API_COMMANDS.md#正常单层-vlessrawreality-relay-2143)，真实双端运行与 PM 不同输入亲验的证据及边界取该唯一任务。

1. `vless_raw_reality`（默认）
   - Protocol：VLESS
   - Transport：RAW
   - Security：REALITY
   - 可选 flow：`xtls-rprx-vision`
   - 适合低延迟、低开销、无需域名证书的国外节点链路。

以下两项保留为后续候选预设；[PRODUCT](PRODUCT.md#中转入口身份与内部凭据)授权的当前 P0 Relay 仅为上述 VLESS + RAW + REALITY，候选不代表当前实现或交付承诺。

2. `vless_raw_encryption`
   - Protocol：VLESS
   - Transport：RAW
   - Security：None
   - VLESS Encryption：启用
   - 用于追求更低配置成本；UI 明确显示其外观与 REALITY 不同。

3. `hysteria2_tls`
   - Protocol：Hysteria2
   - Transport：Hysteria
   - Security/TLS：按 Xray HY2 要求生成
   - 支持 FinalMask、QUIC Params、UDP Hop。


# 9. Xray 配置功能范围

## 9.1 P0 入站协议

### VLESS Inbound

- `clients[]`: 全局客户端 UUID、email/tag、level、flow、encryption/link metadata。
- 服务端 VLESS Encryption/Decryption 相关字段按目标 Xray 版本输出。
- Transport：RAW、XHTTP、WebSocket、gRPC。
- Security：None、TLS、REALITY；组合由能力矩阵限制。
- 流量统计使用 PM04 已持久化的 `XrayUserStatIdentity` 原值；`ClientRef.Email`/`ClientIR.Email` 为展示 label，不能作为统计身份来源。C17-F02 消费同次冻结 view 投影的 `ClientStatIdentity{ClientID, XrayUserStatIdentity}`，按 `ClientIR.ID` 精确连接并在复制的 client slice 上赋值后渲染；保留原 label 和输入。
- VLESS 与 Hysteria2 的实际 `settings.clients[].email` 均输出稳定身份。C17-F02 同次返回 `CompiledInbounds.JSON`、去重 `ClientIdentities{ClientID, CoreEmail}` 与实际 `InboundBindings{InboundID, Tag, Protocol, ClientIDs}`；Protocol 为 Core wire 值 `vless`/`hysteria`。同一 client 跨入站身份一致；缺所需身份/tag 或矛盾对应失败且零产物，VLESS case-fold 歧义仅检查同一实际入站。
- 这些对应是编译产物：C17-F01 仍须在 raw patch 后核对最终配置；下游须随同次 revision/Bundle 应用后才视为节点目标，不可由独立重编译或更新后的身份替代。

### Hysteria2 Inbound

- `protocol: hysteria`
- `settings.version: 2`
- XUI 输出 `settings.clients[]`：`auth` 来自 GlobalClient/Binding，`email` 为稳定统计身份。pinned Xray Core 同时接受 `users`/`clients`，非 nil `clients` 优先；这是 Core 的兼容输入，不是 XUI 的第二身份来源。
- Transport 固定为 Hysteria Transport。
- 入站 `hysteriaSettings` 输出 version、udpIdleTimeout、masquerade；认证只来自 `settings.clients`，不输出 transport auth。共享 Hysteria 模型仍保存 Auth，仅 SideOutbound 输出到 `hysteriaSettings.auth`；出站不接受 masquerade。
- QUIC 调优统一进入 `finalmask.quicParams`。
- 客户端变更允许受控重载 Xray。

## 9.2 P0 出站协议

### Freedom

- `domainStrategy`
- `redirect`
- `userLevel`
- `fragment`: packets/length/interval
- `noises[]`: type/packet/delay
- `proxyProtocol`
- `finalRules`：保留字段能力，但不建设通用路由 UI。
- Sockopt/Happy Eyeballs 适用于最终拨号。

### VLESS Outbound

- address、port、id、encryption、flow、level。
- 支持 RAW/XHTTP/WS/gRPC。
- 支持 TLS/REALITY。
- 支持 Mux/XUDP、Sockopt、FinalMask。

### Hysteria2 Outbound

- settings.version=2、address、port。
- Hysteria Transport auth、TLS、FinalMask、QUIC Params。

### WireGuard / WARP

- privateKey、addresses、peers、endpoint、publicKey、preSharedKey、reserved、MTU、workers 等目标 Xray 主流字段。
- [WARP 向导 #2147](../pm/PM16/workers/warp-wizard.md)负责显式生成或以 device_id/access_token/private_key 导入 Cloudflare 账户，返回同次 typed WG；Prepare/明确本地 Add、中心 Save、完整 Compile、显式 Push/applied 与实际 WARP 出口分别证明，账户 token不进入Draft。
- 独立 typed no_kernel_tun bool / domain_strategy string 映射 noKernelTun / domainStrategy；新向导 true/ForceIPv4v6，旧 false/空保原省略。Interface/Workers 保原中性含义，不映射为这两个字段；真实 pinned Core userspace运行只用原完整编译产物。
- 可作为入站的默认出站，隐藏源站出口 IP。

### SOCKS5 / HTTP

- 服务器地址、端口、认证、用户 level。
- HTTP 明确仅 TCP。

### Blackhole

- 用于显式阻断。

## 9.3 不实现的 Xray 功能

P0 不提供 VMess、Trojan、Shadowsocks、TUIC、mKCP、HTTPUpgrade、TUN、Tunnel/Dokodemo、复杂 Fallback、Reverse、通用 DNS/路由/Balancer、Observatory。

Raw JSON Patch 可以保留未表单化字段，但这些字段不进入 P0 正式验收范围。

---


## 节点A与用户B的计量

Xray原始增量：IU/ID为全部入站上传/下载增量，OU/OD为全部出站上传/下载增量。
节点 A 按每节点配置支持 `max_in_out = MAX(IU + ID, OU + OD)`、`sum_in_out = IU + ID + OU + OD`、`outbound_only = OU + OD`。中心 UI 必填，初始默认 `sum_in_out`，下发 policy 必须显式携带；节点缺失或未知模式失败，不加 runtime fallback。UI显示所选模式，不把代理计数当作服务商账单。

用户B累计该用户各节点唯一user统计身份的上传与下载；同一Core的email计数已跨入站聚合，不能按多份绑定重复相加。Relay内部service身份不再计普通用户B，终端用户只在入口认证点计入，节点两端A各自计量。节点A和用户B分别重置；离线继续服务与恢复补账按PRODUCT，不恢复入站第三层独立额度或每节点一份B。
