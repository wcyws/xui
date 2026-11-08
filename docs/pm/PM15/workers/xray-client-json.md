# 单连接 Xray 客户端 JSON #1984

## VLESS 有序 TCP mask #2230

原 `xray_json` 的唯一 PreparedEndpoint 含多项 TCP 且有 Sudoku/header-custom 时，F06 按实际编译数组逐项复用既有两类叶校验。合格时把完整 `finalmask.tcp` 原序、重复、settings 的存在性与 null、alias、数字及业务值写入唯一 VLESS proxy。组合坏项给实际 `compiled.inbounds[i].streamSettings.finalmask.tcp[j]` 或子字段，不支持的类型定位 `.type`，保原行原因且 artifact 为空。原单项、无目标类型和有效 UDP/QUIC 沿各自原边界。

组合直接复用原 VLESS 认证、公开 encryption/endpoint、transport/security/flow 及 encoder。支持原 RAW/TCP、WS、gRPC 和非 H3 XHTTP 的合法组合，TLS 恰 ALPN=[h3] 的 XHTTP 精确拒绝该字段。TCP Sudoku 可在任意位置，HY2 UDP 的末位约束见下节。成功文件仍为单 loopback SOCKS、唯一 proxy、原 JSON/末 LF，URI=null 和 `standard_uri_unavailable`。来源及当前资格沿原合同。动态握手由 Core 执行，运行证据限固定版的实测输入。[组合完整合同与证据](vless-tcp-mask-chain-native.md)

## HY2 有序 UDP mask 组合 #2228

同次 PreparedEndpoint 的实际 HY2 final 含多项 UDP，或单项为 mkcp-legacy 时，F06 复用原数组 builder、TLS/h3、两个 version、显式端点及来源资格。支持通过各叶检查的标准 Salamander、GECKO、mkcp-legacy、UDP header-custom 和末位 Sudoku，保完整数组、顺序、重复、presence/null、多层 standalone 及原值。mkcp-legacy 的空 header/value 为 original、空 header 非空 value 为 AES128GCM，六 header 按固定 Build 的 case-insensitive 且不 trim 规则；DNS 沿真实字节构造和 256-byte slice 边界，内部默认不写回文件。成功 URI=null，`standard_uri_unavailable` 指向实际 `finalmask.udp`；坏 header/value 和项类型定位实际 `udp[j].settings.header/value` 或 `.type`，Sudoku 非末位定位 `.type`，整文件为空。固定 Core 执行动态匹配，exportable 只表示文件表达及来源资格；#2232 本机 r3 原 Blob 与 ZIP 第二原文件的官方 Core 双向、AES 单负控/原 Blob 恢复及 Y/资格已验；r2 首超时与其测试目标规则原因保留，PM本次从 `94c4d687` 自构建，在VM23正常SSH/CLI bootstrap/Agent/systemd后显式一次Push，六阶段succeeded/applied及Node/Agent/Core同revision亲核；原applied Blob/同次ZIP第二原文件由固定Core完整双向消费，AES唯一错值失败/原Blob恢复、Save-only Y/历史applied X/当前资格均经事前v5完整独立预期核对。原九组21对象、SSH/auth及两unit逐项归回，本场八远端/三Controller进程退出、端口释放；VM23已由SUP实际亲核接回，writer=null、稳定SUP保管。完整normal独审及PM最终产品审查已合格；PM负责原PR正常合并与唯一W验收，SUP核PM完整交付并接受PM，实际PR/Role收口状态取原Issue和消息箱。[原组合证据](hy2-udp-mask-chain-native.md) · [mkcp 完整合同与反证](hy2-mkcp-legacy-native.md)

## 单 UDP header-custom #2226

[HY2单UDP header-custom](hy2-udp-header-custom-native.md)保同次历史auth、显式endpoint/TLS与完整原finalmask.udp数组/settings，单SOCKS/唯一hysteria proxy、两空格UTF8/末LF不变。空/prefix/standalone、client/server单数组及七字段/17表达按固定Core类型/长度/纯uint64事实校验，保null/顺序/原数字；client capture长度可供server fallback。实际选中metadata递归拒绝，有效TCP/QUIC与原TLS/h3/version沿原守卫。合法且原资格允许才URI-null/artifact；raw/Base64或mixed缺项保持null。完整值和W Alder/PM Rowan原Blob、同次ZIP第二原文件真实消费证明取Task。

## 已有 native 表达 #2222

[VLESS 单 TCP header-custom](vless-tcp-header-custom-native.md)复用同次 PreparedEndpoint、原 VLESS 公开参数和四个 private helper/encoder，保完整 mask、单 SOCKS/唯一 proxy 及原资格。单项与组合分别走原叶和 #2230，RAW/WS/gRPC/非 H3 XHTTP 及 security/flow 守卫通用。有效 UDP/QUIC、clients/servers 递归端点 metadata 沿原精确拒绝，errors-only 合法 metadata 保留。八字段/17 表达的校验限类型、长度与纯 uint64 静态事实。

正常Clients同次完整JSON预览、原Blob、URI-null和ZIP已由Worker RAW/TLS及PM不同预封Ilex WS/TLS分别证明；两向仅错header拒绝/原Blob恢复、Save-only Y后applied X与ZIP第二Client全字节消费见唯一Task。raw/Base64仍unsupported/null，原pin/CA/SNI及hostname/manual端点合同保持，不新增PM09监测或全transport运行证明。

## 已有 native 表达 #2214

[VLESS 单 TCP Sudoku](vless-tcp-sudoku-native.md)从同次 PreparedEndpoint 映射完整客户端配置，保原 VLESS authentication/encryption/flow、公开端点和 transport/TLS/REALITY 参数。固定 XHTTP TLS 恰 ALPN=[h3] 时拒绝 TCP mask。原单项校验保十字段、alias、null、uint32 零值和原序，并保 blocked 原因。多 TCP 候选由 #2230 使用同一叶规则逐项判定。

原单loopback SOCKS、显式local_socks_port、唯一proxy、UTF8/两空格/LF与原artifact链保持；成功uri=null并带standard_uri_unavailable，raw/Base64仍unsupported/null，Binding/B/A/runtime资格分层不变。server decryption/private TLS路径不输出，固定native leaf pin先于CA/SNI的原语义保持。完整WS/TLS/ASCII九步及r3按精确f38源输入版复用；未宣称所有transport/平台或新的PM09十分钟probe亲验，精确证明边界取Task，实际唯一产品Review/合并与验收终态取原#2214/消息箱。

唯一产品 [Issue #1984](https://github.com/wcyws/xui/issues/1984)，唯一产品分支 `codex/pm15-xray-client-json-1984`；integrating PM `PM15-1984` 直属稳定 `SUPERVISOR`。原完整授权在 `/work/xui/.local/supervisor-xray-client-json-20261009/{assignment.md,dispatch.json,path-audit.json,reference-read.json}`，初始 clean `140a8f6a7c31f128d882ffa3781bedad5a7876d5`。本文件是本次格式、映射、实施材料和独立亲验的唯一合同，不复制共享来源合同。

## 目标与当前阶段

正常 Clients 选择一个 persisted Binding 连接，显式给本地端口，预览并下载同次完整 Xray 客户端 JSON；固定 Xray26.7.28 直接运行原 Blob 文件，分别经 VLESS 和 HY2 到真实 marker。实现与 PM 独立新 p2 亲验已通过：正常 Clients/原 HTTP/原 Push/同次完整预览与原 Blob，两个原文件直接运行固定 Core 分别命中 marker。完整行为、最小复跑材料和 PM 亲验见下文；唯一产品 PR/Issue、Worker accepted/archive 与资源的精确终态取原 #1984，不由运行成功推定。

[#1978 共享 source/身份/限制/HTTP/root/只读合同](static-links.md)、[#1980 VLESS transport 子集](vless-transport-links.md)、[#1982 raw/Base64 同文件及原批量消费](subscription-file-import.md)已 accepted，按版本复用。原证据已按 incoming handoff 迁入 `/work/xui/.local/role-resources/`，旧 PM 树回收不表示材料丢失。本题不重跑旧完整矩阵，不改旧消费者来造成功。多Client ZIP取已交[#1986](all-clients-export.md)；本页#1984原VLESS none源证明保持原时点，新增有效VLESS Encryption公开参数与两固定Core真实消费只取[#2171](vless-encryption-export.md)，不新增身份来源或扩大完整协议转换。

## 完整 wire 与同文件行为

仍用 `POST /api/v1/subscriptions/export` 和原 common envelope。`ExportRequest` 新增 `format="xray_json"` 与顶层 `local_socks_port`，原 `client_id/source/selection/advertised/tls` 及原 Row 全字段不变。

- xray_json 必须恰好一个 selection，`local_socks_port` 必须显式为 1..65535 的 JSON 整数；不得默认 1080、推断监听端口或自动选择第一连接。
- 省略或 null 本地端口均为缺失，0/负值/超范围及零/多 selection 为 `INVALID_ARGUMENT`400，进入任何 source/provider 读取之前拒绝。非整数/字符串的 typed 解码失败沿原 `API_BAD_JSON`400，不增另一套 JSON decoder。
- raw/base64 的非空同 Node 多连接、默认 applied、ID/endpoint/source/error/nullable 规则保持；这两种格式不使用本地端口，原请求不用新增字段，额外可解码端口不影响原结果。
- 成功 `data={rows,artifact}`，rows 保同来源、身份、资格与安全诊断；原可表达标准 URI 的格式保 F04 原 URI，GECKO/Sudoku native 的 uri 可为 null 并给准确 standard_uri_unavailable 说明。仅唯一所选 native exportable 才返回 artifact；业务 blocked/格式 unsupported 保 200 行诊断且 artifact=null，不清理由放行。mandatory provider/SQL 失败保持原 cause/503或500与零结果，不包装 partial；optional observation 仅原 safe unknown。
- native artifact 固定 `filename="xui-xray-client.json"`、`media_type="application/json"`；content 是 UTF8 完整 JSON 对象，两个空格缩进、恰好一个末 LF、无 BOM。保数值和字符串，不经过 float64 再编码。
- 页面原格式选择加 Xray client JSON；本地端口初始空白，仅此格式显示并必填。保显式连接选择，零/多选及无效端口不得预览。显示同次 `artifact.content` 的完整 JSON 预览，下载直接 `new Blob([content], {type: media_type})`，不再 POST、前端重建/编码 JSON。
- Client/Node/source/format/selection/advertised/TLS/本地端口变化及 identity/Binding Save 都使旧结果失效，沿原 request token 隔离迟到响应。页面说明 pin 和 CA/SNI 的实际边界；不把代码实现细节放进用户流程。

完整 VLESS 请求（普通 TLS 私有 CA 的运行信任另供，不写入此请求或文件）：

```json
{
  "client_id": "xray-client-client-1984",
  "source": "applied",
  "format": "xray_json",
  "local_socks_port": 23484,
  "selection": [{
    "node_id": "xray-client-node-1984",
    "inbound_id": "vless-json-1984",
    "advertised": {"host": "127.0.0.1", "port": 23084},
    "tls": {"server_name": "xray-client-1984.xui.test"}
  }]
}
```

上述 final member 的 UUID 为 `44444444-4444-4444-8444-444444444444`，XHTTP outer host/path/mode 为下面值，effective extra 也须与源一致；完整 artifact.content 例子为：

```json
{
  "inbounds": [
    {
      "tag": "socks",
      "listen": "127.0.0.1",
      "port": 23484,
      "protocol": "socks",
      "settings": {"auth": "noauth", "udp": true}
    }
  ],
  "outbounds": [
    {
      "tag": "proxy",
      "protocol": "vless",
      "settings": {
        "address": "127.0.0.1",
        "port": 23084,
        "id": "44444444-4444-4444-8444-444444444444",
        "encryption": "none"
      },
      "streamSettings": {
        "network": "xhttp",
        "security": "tls",
        "tlsSettings": {
          "serverName": "xray-client-1984.xui.test",
          "fingerprint": "chrome",
          "alpn": ["h2", "http/1.1"]
        },
        "xhttpSettings": {
          "host": "xray-client-1984.xui.test",
          "path": "/xhttp1984",
          "mode": "packet-up",
          "extra": {
            "sessionIDPlacement": "header",
            "sessionIDKey": "X-Session-1984",
            "seqPlacement": "query",
            "seqKey": "seq1984",
            "xPaddingBytes": "100-200",
            "xPaddingObfsMode": false,
            "noGRPCHeader": false,
            "noSSEHeader": false,
            "scMaxBufferedPosts": 7,
            "xmux": {"hKeepAlivePeriod": 0}
          }
        }
      }
    }
  ]
}
```

完整 HY2 请求：

```json
{
  "client_id": "xray-client-client-1984",
  "source": "applied",
  "format": "xray_json",
  "local_socks_port": 23584,
  "selection": [{
    "node_id": "xray-client-node-1984",
    "inbound_id": "hy2-json-1984",
    "advertised": {"host": "127.0.0.1", "port": 23184},
    "tls": {
      "server_name": "xray-client-1984.xui.test",
      "pin_sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    }
  }]
}
```

该 pin 是示例占位，真实 fixture 必须使用新证书 DER 的实际 SHA256。源 auth 为 `native:%41:@/?#+ 空格/用户`，Salamander PSK 为 ` native-psk:%41+ 空格/用户 `；完整文件为：

```json
{
  "inbounds": [
    {
      "tag": "socks",
      "listen": "127.0.0.1",
      "port": 23584,
      "protocol": "socks",
      "settings": {"auth": "noauth", "udp": true}
    }
  ],
  "outbounds": [
    {
      "tag": "proxy",
      "protocol": "hysteria",
      "settings": {"version": 2, "address": "127.0.0.1", "port": 23184},
      "streamSettings": {
        "network": "hysteria",
        "security": "tls",
        "hysteriaSettings": {"version": 2, "auth": "native:%41:@/?#+ 空格/用户"},
        "tlsSettings": {
          "serverName": "xray-client-1984.xui.test",
          "alpn": ["h3"],
          "pinnedPeerCertSha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
        },
        "finalmask": {
          "udp": [{"type": "salamander", "settings": {"password": " native-psk:%41+ 空格/用户 "}}]
        }
      }
    }
  ]
}
```

两例均只有一个 loopback SOCKS noauth/UDP inbound 与唯一 selected proxy outbound。流量按固定 Core 的唯一默认 outbound 进入所选连接；不引入 direct/block 出口、routing、DNS、geo、balancer、mux、文件 log、stats/API、多个配置、zip/template 或备用连接。下载文件没有服务端 privateKey/证书路径/masquerade、当前身份替换或 allowInsecure=true。

## 一次来源、标准 URI 与 native 映射

共享入口为 C29-F15 → C02-F55 → C24-F09 → 一次 C24-F01 → C24-F06 → C24-F08 → 原 artifact/Blob。F06 只消费本次私有 PreparedEndpoint 和显式已验证端口。原可表达标准 VLESS/HY2 经一次 C24-F04 投影受限 URI。GECKO 及受支持的 Sudoku/header-custom 单项和组合直接从同次 final/member、同 Frozen.Draft 元数据和原公开参数构建 native。F06→F04 仍是标准分支的实际调用，raw/Base64 沿标准 URI 子集。

| 本次接受的标准 URI 或 PreparedEndpoint 事实 | 固定 Xray26.7.28 native 投影 |
|---|---|
| VLESS URI userinfo、host/port、F04本次接受的公开encryption（含none与#2171有效加密源）、可用 flow | protocol=vless，settings.address/port/id/encryption，encryption原值及非空flow原值；使用Core支持的单服务器简式字段，不建server clients、不再读源或复制服务端decryption |
| type=tcp/raw、ws、grpc、xhttp | streamSettings.network 分别 raw/ws/grpc/xhttp；原非法 security/flow/transport 组合仍由 F04 精准拒绝 |
| ws host/path | wsSettings.host/path；不复制服务端 acceptProxy/headers/heartbeat 或猜默认 endpoint |
| grpc serviceName/authority、mode=gun/multi | grpcSettings.serviceName/authority，multiMode=(mode==multi)；本地 timeout/window 等用 Core 本地默认，不复制入站调优 |
| xhttp host/path/mode 与受限 extra | xhttpSettings 对应外层字段及 effective extra；extra 已替换被遮蔽外层高级字段，不能重新合并。JSON 用 RawMessage/UseNumber 等保 int64、false/0/null，不做 float64 或客户端 TrimEx |
| VLESS TLS sni/fp/alpn/pcs | tlsSettings.serverName/fingerprint/alpn/pinnedPeerCertSha256；有 pin 仍不输出 allowInsecure=true，无 pin 用正常 CA/SNI |
| VLESS REALITY sni/fp/pbk/sid | realitySettings.serverName/fingerprint/publicKey/shortId，pbk 来自已准备历史 final 私钥的原 F04 派生、sid 是显式允许项（允许原合法空项）；从不输出 privateKey/serverNames 或猜第一 SID |
| HY2 URI 完整 auth、host/port | protocol=hysteria，settings.version=2/address/port；streamSettings.network=hysteria，hysteriaSettings.version=2/auth。auth 只从生成 URI 一次解码，保冒号/%/+/空白/Unicode |
| HY2 TLS sni、h3、pinSHA256 | security=tls，tlsSettings.serverName/alpn=[h3]/pinnedPeerCertSha256（仅非空）；不复制 fp/pcs 或服务端证书 |
| HY2 标准 Salamander obfs/obfs-password | streamSettings.finalmask.udp=[{type:salamander,settings:{password:原值}}]；保 PSK 首尾空格，原标准 URI 对正packetSize/GECKO的unsupported边界保持；native GECKO取下一行 |
| HY2 GECKO：同次私有 PreparedEndpoint 的历史 final member、显式endpoint/TLS和finalmask单UDP Salamander | 同层settings.version/address/port、hysteriaSettings.version/auth和原TLS；finalmask.udp保完整password与合法正packetSize整数/数字或范围字符串原值。范围按固定Core实际min/max解释，输出不改原字符串；不经标准URI。完整范围及最小正常链只取[#2208](hy2-gecko-native.md)。 |
| HY2 Sudoku：同次 final/member、显式 endpoint/TLS 与单 UDP Sudoku | 原 HY2 version=2/address/port、auth/TLS 和 `finalmask.udp`；保十字段、canonical/alias、缺省/null、有效 ASCII/custom pattern 及 uint32 padding 原值。native URI=null；raw/Base64 不支持。完整字段及正常产品证明取 [#2211](hy2-sudoku-native.md)。 |
| VLESS Sudoku/header-custom 有序 TCP 组合 | 原 VLESS public settings 和 stream 保同次来源。完整原 `finalmask.tcp` 数组进入 encoder，类型和叶字段失败按实际项定位。原 Blob 和两 Client ZIP 消费取 [#2230](vless-tcp-mask-chain-native.md)。 |

native另含上文#2214单TCP Sudoku、#2222单TCP与#2226单UDP header-custom；既有范围覆盖原标准URI支持的VLESS/HY2、[#2208](hy2-gecko-native.md)冻结的单UDP Salamander有效正packetSize GECKO，以及[#2211](hy2-sudoku-native.md)的同级单UDP Sudoku。Sudoku保原十字段/alias/null/未规范化有效ASCII/custom pattern/uint32 padding；只校验固定Core实际输入和生效值，完整raw settings写入原HY2/TLS层次，URI=null/raw-Base64 unsupported/null不变。Worker Acer与PM派前封存不同Willow已分别完成原FinalMask控件Save、同DB/key重开Compile、显式Push applied、正常Clients原Blob、固定Core26.7.28双向/仅错PSK/未改Blob恢复及Y/source/ZIP边界；原runner/外层退出及旧unknown准确分列，完整证据取#2211。GECKO格式可完整表达且原资格允许时row status=exportable、uri=null、保全部来源/身份/限制诊断并说明标准URI不可用；标准URI不因此放宽。源/当前Binding/B/A/runtime已知blocked仍blocked/null；本native格式不可表达仍精确unsupported/null。不得先清F04的unsupported或任意业务blocked理由再造文件，不以config-test成功代替来源语义。#1984原独立证明仍只证明当时VLESS/标准HY2；GECKO正常产品集成和PM派前不同Bamboo新p1本人亲验已通过，完整Source/Push/原Blob/Core双向载荷、负控恢复与准确限制取#2208，不冒旧marker为新增能力通过。

## 固定 Reference 与信任边界

PM 本人实读 hash/范围在 PM assigned `.local/xray-client-json/intake/reference-read.json`，原授权包 `reference-read.json` 仅作来源定位；Worker 本人实读取其 assigned 同名入口，二者不互相代称。源码实读仅证明实施依据，不能当运行证明。shared 原 checkout、官方 snapshot、原下载文件只读。

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/sub/default.json`、`json_service.go` 的完整配置、genVless（840）、genHy（940）、streamData（681）。采用完整客户端配置与 auth 正确层次；拒绝 template 默认10808/10809、DNS/direct/block/stats/routing、多入站、猜SNI/SID、完整服务端 stream/masq 复制、公网订阅/缓存。
- Xray26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：infra/conf 的 vless/hysteria/socks/transport_internet/transport_method/transport_security/transport_finalmask，以及 TLS verifyPeerCert/GetTLSConfig、Hysteria auth/dialer、单 outbound manager/dispatcher。采用以上真实字段/alias/extra/默认出口；不引入不存在的 native Hysteria client settings.auth 或 server clients。
- 官方 Hysteria app/v2.13.0 `ca8fbd874fd6ca82413948de6dc5924405e103e1` 的 `app/cmd/client.go` snapshot fillTLSConfig/parseURI，只用于已交 URI 消费边界比较，不作为本次 native 执行者。

**固定 Xray native leaf pin**：`pinnedPeerCertSha256` 令 GetTLSConfig 使用证书回调；叶证书 SHA256 命中即通过，先于 CA/名称校验，错误 pin 拒绝。不能描述成“始终先正常 CA/SNI 再 pin”，也不能输出 allowInsecure=true。无 pin 仍须正常 CA 与 SNI。**官方 HY2 URI 消费**：insecure=0 时正常 CA/SNI 校验继续，pin 是附加检查，私有 CA 必须另供信任。两者区别由原源码确定，不能把旧官方 consumer 的 CA 要求搬到本次 Xray native pin。VLESS 私有 CA 正常路径用独立 SSL_CERT_FILE；HY2 新 fixture 使用实际 leaf pin，不依赖该 CA 文件。

## 单写路径、文档与正式 Worker

PM在创建前选择 `gpt-6.1-sol/xhigh`：已有 source 合同固定，本次仍需正确 native auth/pin/extra 映射并闭合 Controller/SPA/Push/原文件/Core 链，使用 DELIVERY 允许的升档；never/full、capi自有环境/认证，无辅助 agent。唯一正式 Worker 为 `WORKER-PM15-1984`，直属 `PM15-1984`；在 `/work/xui/.worktrees/worker-pm15-xray-client-json-1984` detached 冻结提交，不建第二 Issue/分支/PR。创建 request/result 唯一保存在 PM assigned `.local/xray-client-json/`，状态不明先核原请求不重复 create。

Worker **仅**可写：

```text
internal/controller/export/static.go
internal/controller/export/endpoints.go
internal/controller/export/types.go
internal/controller/export/xray_client.go
internal/controller/export/xray_client_test.go
internal/controller/export/static_integration_test.go
internal/controller/httpapi/export/static_test.go
web/src/api/types.ts
web/src/api/restApiClient.ts
web/src/api/staticExportXray.test.ts
web/src/features/export/SubscriptionExportDialog.tsx
web/src/features/export/SubscriptionExportDialog.test.tsx
tools/static-links-proof/prepare.go
tools/static-links-proof/run.mjs
docs/pm/PM15/workers/xray-client-json.md
```

普通产品业务代码删除（含 fallback/降级）先沿 PM 说明作用/原因/影响并询问；不擅改旧协议 renderer、HTTP common/root、Compiler、身份/Binding/限制或 shared Reference。允许字段内最小增量，不借本题重构历史模式。

PM单写原 assignment 的 PM15 README/PLAN/REFERENCE_NOTES/shared static task、PM16 README/WEB、STATUS/ARCHITECTURE/DELIVERY_STAGES/API_COMMANDS 及两 catalog/edges 的精确行列；Worker不写这些文件。文档先原位整理完整相关正文：共享入口扩 format/显式本地端口并保原 rows/source/TLS/错误与旧证明；current 保已交与未交能力；新完整格式/native例子只放本文件。catalog 仅 F06/F09/F08/F55/F15 指定字段、F01 input/caller、F04 caller，调用边仅上述三项；534行、所有其余 owner/point/cells/edges保持。STATUS 保全段、#1498、两历史accepted未确认、c002/PM17 refs/old-stack/共享root不动，不reconcile/唤醒。

Worker按自身 cwd 唯一路线读 docs/README→USER_REQUIREMENTS→DELIVERY→本任务文件（Worker route），再读任务指定的PM15 current背景及上述共享/static/transport/API/UI/PRODUCT/ARCHITECTURE/catalog 相关完整正文和原 Reference；PM_INDEX仅为PM route。不扫全历史、不冒用 PM 实读。首 turn 核真实非空 thread/turn、实际 model/effort/never/full、capi自有身份认证、持久 cwd 分页列表、detached HEAD/Issue/allowlist，报告原来源理解、已交证明边界、剩余/写入者/下一授权。对冻结版本执行实际 fetch/read/integrate，并以具体 commit/路径/HEAD/report receipt；后续必要文档变更同样发精确版本并核实际取版，不把发送当 acquisition。

唯一消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`，入口 `/work/xui/tools/role-mailbox/role-mailbox`；RPC用共享 `/work/xui/.local/role-mailbox/venv/bin/python`。Worker只向PM report，PM向稳定SUPERVISOR report，不私发历史thread。合同冻结/首次集成/PM能力证明用checkpoint并继续，不等待逐项技术批准。Zcode自然规划/返回节点核价值、依赖与成本；本结果共享DTO/dispatcher/页面/runner关键路径不强拆，#292不是依赖。

## 最小材料、验证与 PM 独立亲验

所有本题常规 runtime 材料在各自 assigned `.local/xray-client-json`，新 fixture 不复用或改写旧下载/源码。扩现有 runner 的 native 模式，保旧 raw/transport/file 模式；固定 Xray 二进制26.7.28/commit及归档SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`，用现有隔离 proot/service bridge、正常 production Controller/嵌入SPA/实际原Push；不装与本题无关的 .NET/v2rayN 或再跑旧官方 URI consumer。

新 fixture 采用上面1984专属 Node/Client/UUID/auth/PSK/SNI/端口：SSH21884、Controller21984、API23284、VLESS typed23083经raw patch到final23084、HY2 UDP23184、marker23384、本地SOCKS23484/23584。新私有CA/证书、同库 persisted Binding含两个固定ID，每次只选一个导出。若端口占用，先记录实际原因并告知PM采用唯一可用组，不猜成功。

Worker返回最小可审材料：提交与15路径自查、实际 Reference hash/范围/采用拒绝、unit/HTTP/API/dialog验证结果、两个 literal expected、生产 runner命令/原始exit/日志、两次真实请求/rows/原Blob文件与SHA256、同次完整预览/Blob一致、配置test结果、Core版本/hash、实际 Push/来源记录、两 marker返回体、导出零写trace与独立poll写、子进程清理结果。失敗材料与新成功run分开，不修改原输入/下载文件遮掩；任务补具体证据入口，不塞泛矩阵或完整历史聊天。

最小回归覆盖：raw/base64原行为；新格式端口与单选在读取前拒绝；F01/F04各一次；applied/saved与限制/unsupported/mandatory失败零artifact/零result保持；VLESS RAW/WS/gRPC/XHTTP及TLS/REALITY与HY2关键层次/完整auth/PSK/nativepin；XHTTP effective extra保int64（例如9007199254740993）、false/0；REST exact filename/media pairing；页面格式/本地端口失效、迟到响应、完整JSON预览/同Blob/不额外POST。无新增无意义防御或镜像实现测试。

PM自己在 assigned 全新 `.local/xray-client-json/p2` 运行可复跑的新 fixture，实际进入正常 Clients、原HTTP同库/原Push，分别选择VLESS与HY2和显式本地端口，核同次artifact/完整预览/原Blob；运行固定 `xray run -test -config <原下载文件>` 后直接 `xray run -config <同文件>`，经SOCKS分别到 `/marker/vless` 和 `/marker/hy2`，body为 `xui-xray-client-json-1984-vless` / `xui-xray-client-json-1984-hy2`。文件前后hash保持，VLESS另供新CA，HY2 native pin不供该CA；同时亲审实现/源码/字段literal/只读trace。复用共享source与旧反证，不把准备/Worker成功当PM亲验。


## Worker 本段实现与交回材料（2026-10-09）

Worker 产品/测试/runner 提交 `64bfbad8227fb6579a89fc11c208c40d624eb571`，父提交为 PM-only 文档实际集成 HEAD `db27a0890bc31568801df0d59c2b2b8299f178fb`。产品增量为上面 allowlist 的前14个文件；本证据段是第15个路径的后续文档提交。`implementation-before-commit.json` 保存逐路径 hash/授权审计，最终连续提交和15路径审计在 `delivery-audit.json`。没有删除业务流程、放宽 F04、修改 Reference、shared current/catalog、原创建记录或 PM 的 p2。

F09 在读取前校验 native 单选/显式整数端口，一次 F01 后分派 F06；F06 一次 F04，内部 URI 一次解码后按冻结字段生成完整 JSON，再由原 F08/REST/Dialog 提供同次完整预览与原 Blob。HY2 auth 只在 hysteriaSettings；effective XHTTP extra 以 RawMessage 保 int64/false/0/null。原 raw/base64/rows/source/身份/两侧限制沿原链保持；页面只增加格式、本地端口与完整预览，沿原 token 使输入及身份/Binding Save 的旧结果失效。

### 实际启动和 PM 文档 acquisition

本段始终为唯一正式 WORKER-PM15-1984、直属 PM15-1984，真实非空 thread/turn、gpt-6.1-sol/xhigh/never/full、capi 自有环境/认证及持久 cwd 分页列表见 `intake/acquisition.json`、`runtime.json`、`thread-list.json`。初始实际 fetch 的唯一远端分支 HEAD 与 detached HEAD 均为冻结 `3e10904d16d936663542c29a3bf35dae5788c4f5`；原四授权来源保持只读。初始提示 route 旧称谓由 f558fc78 准确纠正，原创建请求不改写。

以下均实际 fetch 唯一分支、cherry-pick 精确源提交、read 修改的完整相关段并 ack handled；表中是 PM 作者文档，不能算 Worker 自主写入：

| PM 源 commit | Worker 实际集成 commit | 读取路径与 receipt |
|---|---|---|
| `92c916a6037ace3c03884d24b189c5897ebcb3e5` | `5a0ebdcc05bab96fa4c6d6a74d36e7562b963a9b` | PM15 README 当前启动段；`intake/pm-current-acquisition.json`。首次回执 SHA 误称同值，随后按真实 cherry-pick SHA 更正 |
| `f558fc78a55bfe8d71b99401402310f93be07ec6` | `3f979f7e91853b639e238fa63bc7d8a5d047b9b0` | 本任务、PM16 WEB；`intake/route-acquisition.json`（路径/hash） |
| `3e39fe601bbbc4bad5d64a5dd914c4daf578d940` | `50f5b9068601da243bb1bbf17c0131b7a82b3e57` | STATUS 静态能力/缺口、shared static 末段；`intake/gaps-acquisition.json`（路径/hash） |
| `f4edd80c8e42925b52d3ebfc8234bfed29afbf03` | `db27a0890bc31568801df0d59c2b2b8299f178fb` | PM15/PM16 README、STATUS 当前安排、ARCHITECTURE 静态链、API_COMMANDS；`intake/current-acquisition.json`（五路径/hash） |

Worker 实读 Reference 版本/完整相关函数范围/逐文件 SHA256/采用拒绝均在 `intake/reference-read.json`，交回时两 checkout commit、clean 和全部文件 hash 再核未变，见 `intake/reference-final-check.json`。3x-ui 采用完整客户端文件形态及 native auth 层次，拒绝模板默认监听、DNS/routing/direct/block、缓存/公网、猜 SNI/SID/清 flow/复制服务端 stream；Core 采用真实字段/alias、TLS leaf pin 回调、effective extra 和唯一默认 outbound。官方 HY2 URI 的 CA/SNI 加 pin 边界仅按原 accepted 源码版本复用，未跑旧 consumer 或矩阵。

### 最小验证与原始失败记录

下面路径均相对 Worker assigned `.local/xray-client-json/`。初次准备的 Go fixture literal 缺闭合括号由 gofmt 明确拒绝后修正；初次 Go 测试误用不存在的 ErrInvalidArgument，`go-test.log` 保存编译失败，`go-test-fixed.log`/`go-test-all.log` 保存后续成功，不把失败称通过。末轮新增独立 read 比较误将 read_at 当同次值，`go-test-final.log` 与 `go-test-final-fixed.log` 原 exit=1 保存；按真实独立读取时间只比较完整业务事实，`go-test-final-success.log` 和最终 `go-test-delivery.log` 成功。一次直接调用 gofmt 因 PATH 不含 Go bin 报 FileNotFoundError，改用 `/usr/local/go/bin/gofmt` 后成功。原提交命令/工具原响应按本人当前 turn 定向保存在 `original-command-receipts.json`，失败材料保留。

- `/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export`：最终原 exit=0，`go-test-delivery-exit.json`/`.log`。真实 SQLite provider 覆盖 raw/base64（包括忽略额外可解码本地端口）、native 读取前缺端口/null/0/负数/超范围/零或多选、applied 历史身份、saved 当前认证、查询只读、中心及 Node block、optional unknown、mandatory SQL 零结果；HTTP 沿 typed 解码和 shared mapper 保 API_BAD_JSON/INVALID_ARGUMENT/503 cause。
- `node tools/static-links-proof/run.mjs native-test-ui`：原 exit=0，`ui-test-final-exit.json`/`.log`。真实 REST adapter exact filename/media 配对、literal content、dialog 显式单选/端口、完整预览/同 Blob/无额外 POST、格式/端口迟到响应与原 Save/身份/Node/client 失效验证通过。
- `XUI_NATIVE_CORE="$PWD/.local/xray-client-json/deps/xray/xray" /usr/local/go/bin/go test ./internal/controller/export -run TestXrayClient -count=1 -v`：原 exit=0，`core-schema-final-exit.json`/`.log`，十个 RAW/WS/gRPC/XHTTP TLS/REALITY 及 HY2 literal 字段配置均由原固定 Core 接受；int64 9007199254740993、false/0/null、完整 auth/PSK、显式空 SID、privateKey/masq/allowInsecure 不泄漏与原 F04 失败边界通过。
- `npm run typecheck --prefix web` 已通过，`typecheck.log`；最终生产 run 也实际重复该检查并成功构建/嵌入新 SPA。生成资产通过 Go overlay 从本题 deps/spa/dist 接入原 embed 路径，没有写 shared staging。

### 正常生产与同文件执行

`node tools/static-links-proof/run.mjs native-proof .local/xray-client-json/p1` 初次集成原 exit=0（`p1-command.json`/`p1-exit.json`/`p1.log`），其实际 proof-head 是 `50f5b906` 加当时14路径 working diff；运行期间集成 PM-only f4edd80c 不改变产品。首次 HTTP+UI checkpoint 已沿原 mailbox 发 PM 并继续。提交后因补清理等待/真实多选反证/运行退出字段，在新目录运行 `node tools/static-links-proof/run.mjs native-proof .local/xray-client-json/p1b`，原 exit=0，`p1b-command.json`/`p1b-exit.json`/`p1b.log`；`p1b/proof-head.json` 是 clean 产品提交 `64bfbad8`。两个目录均独立准备新证书并保原文件，p1b 是交回的最终证明。

p1b 只使用本题专属 Node/Client/UUID/auth/PSK/端口、真实14迁移与正常 repositories/Patch/CompileFrozen 准备。准备不建 revision/置 applied；`before-applied-response.json` 明确 artifact/source=null。原 production Controller/嵌入 SPA/SSH/SFTP/CLI/UDS/Agent/显式 Push 完成后，真实不可变 revision 为 `7420c0c760fa45a781c69f15da14feab`，draft_version=3，task succeeded/phase applied，完整阶段回包在 `push-accepted.json`、`push-result.json`、`persistent-source.json`。来源 receipt 只用 mode=ro SQL 读，未手造 applied 或 observation。

两份 `expected.json.configs` 是在 Compile/export 前独立保存的 literal 完整配置；`literal-input.json` 保存 typed 入站/raw patch/Binding。VLESS typed23083经原 raw patch 到最终23084，XHTTP effective extra/false/0 原位验证。正常 `/clients` 选已有持久 Binding，分别显式单选/本地端口；每个文件恰一次 POST，完整 request/rows/原 URI/source/限制与 artifact 见 `browser-vless-request.json`、`browser-vless-response.json`、`browser-hy2-request.json`、`browser-hy2-response.json`。`preview-vless.txt`/`preview-hy2.txt` 是完整同次预览；`browser-proof.json` 证明预览=artifact=原 Blob、端口初始空、多选禁用、修改端口失效。

| p1b 原 Blob | 字节数 | SHA256（预览/下载/Core 运行前后保持） | marker |
|---|---:|---|---|
| `browser-vless.json` | 1342 | `128fce0a0e6473a0d09265bab3b7d8ea9f1bd476a70fda9a9b68fac3fb1f7a94` | `xui-xray-client-json-1984-vless` |
| `browser-hy2.json` | 1082 | `547e50bdafabebfae11c89d46ab2d9671b46dadae4f00a235cbb0e0b35febc55` | `xui-xray-client-json-1984-hy2` |

固定 binary `26.7.28/5ca6f4b`、zip SHA256 `8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40`、binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d` 见 `versions.json`。分别执行原 `xray run -test -config browser-<name>.json`（两 exit=0），随后 `xray run -config` 指向完全同文件，经各 SOCKS 到 `/marker/vless`、`/marker/hy2`。完整 argv/前后 hash/config-test/run exit=0、marker、PID/信任路径在 `native-consumption.json`；原 stdout/stderr 在 `*-config-test.log`/`*-xray.log`，实际 body 与 marker 服务端收到请求在 `*-marker.txt`/`marker-server-*.json`。

VLESS 无 pin，正常 CA/SNI 由本次私有 CA 的 SSL_CERT_FILE 提供；HY2 删除 SSL_CERT_FILE/SSL_CERT_DIR，不供该 CA，仅文件实际叶 pin `f2fb7eb543dd351066ef25718363598f7593d7e21c19c3db74b0fcd20da5e16a` 建立固定 Core native 信任，完整 auth/PSK 使用源 literal，不改原 Blob。两文件仅一个 loopback SOCKS noauth/UDP 与唯一 proxy。fixture 服务端的 direct 只用于到私有 marker，不进入下载文件。

原 `db-trace.jsonl` 只记录写操作表/stack/goroutine/请求区间，不记录 SQL 行值。`db-trace-summary.json`：3次 export（含未 applied 反证）、export stack writes=0、export HTTP goroutine writes=0；独立 production poll writes=2，表为 client_contribution_watermarks/client_traffic_usage，总9写来自真实 Push/poll，不能误判成导出写入。两个 native 客户端正常退出0，Controller/SSH/Agent 退出事实及全部相关 TCP/UDP 重新 bind 成功在 `ports-released.json`，五个记录 PID 已消失在 `final-process-check.json`。采用原 proot/service-command bridge 控制真实 Core/proc/API，未证明宿主 systemd 或 Bootstrap。

### PM 独立复跑入口

PM 在自己的 assigned 树集成 Worker 产品与本任务证据提交，仅用自己全新的 p2；以下命令不会操作 Role mailbox 或另建产品对象：

```sh
npm ci --prefix web
node tools/static-links-proof/run.mjs native-deps
/usr/local/go/bin/go test ./internal/controller/export ./internal/controller/httpapi/export
node tools/static-links-proof/run.mjs native-test-ui
XUI_NATIVE_CORE="$PWD/.local/xray-client-json/deps/xray/xray" /usr/local/go/bin/go test ./internal/controller/export -run TestXrayClient -count=1 -v
node tools/static-links-proof/run.mjs native-proof .local/xray-client-json/p2
```

native-deps 只准备固定 proot/Xray/Playwright，使用现有 Google Chrome；普通依赖为 libtalloc-dev/构建工具、curl/unzip/Go/Node，不装 .NET/v2rayN。native-proof 拒绝已有 root 或端口冲突，自动通过真实 Clients 操作两次单连接下载、原文件 Core config-test/run、marker/trace/清理；PM 本人仍须审原字段、SOURCE/限制与 proof 文件并记录自己的 actual exit/hash/receipt。Worker 材料总入口 `.local/xray-client-json/`，关键证据 hash 在 `evidence-sha256.json`；迁移、PM p2、最终 accepted/archive/资源回收仍由 PM 管理。

## 返回、验收与资源终态

唯一正式Worker由 PM 管理，真实启动、模型、原唯一 request/result 与四次必要文档 acquisition 见前段。Worker 已交回产品和材料；PM 已独立审读实现/provider/consumer，并完成自己的新 p2。turn completion/idle 仅表示执行状态，不能替代 accepted；精确 delivery、最新 completed/error=null、空队列/无子链、PM 实际验收及 archive 的机械回执取原 [Issue #1984](https://github.com/wcyws/xui/issues/1984) 与消息箱。

PM 收口唯一 [PR #1985](https://github.com/wcyws/xui/pull/1985) 和 Issue，先将 Worker 必要证据迁入稳定 `/work/xui/.local/role-resources/01a1203d-cf74-71a1-a1ee-ca6d7c104967/xray-client-json/` 并核原文件/hash/路径，再仅回收本次 clean detached Worker 树。PM 自己的 clean assigned/branch 留 Supervisor，STATUS 指定资源、原 accepted 材料和两条历史未确认记录保持。全部能力、必要文档、唯一PR/Issue与Worker/资源真实闭合后才报告delivered并立即自然final。

## PM 独立亲验与集成判断（2026-10-09）

PM 仅集成 Worker 自主产品 `64bfbad8` → `00beebab` 与任务证据 `8e5fcdeb` → `943a1598`，未重复 cherry-pick PM-only 文档提交。亲验时 clean HEAD 为 `943a1598b6a6ed8e9b964e6aeb02e0ec5004ebe1`；实际审过完整 diff、原 F01/F04/F09/HTTP/REST/dialog 及 fixed Core 源码，确认一次来源准备、一次受限 URI 与唯一所选 outbound，没有新增身份/数据源或业务删除。

PM 自己 assigned `.local/xray-client-json/` 的 `pm-go-test-command.json`/`pm-go-test-exit.json`/`.log` 保存 `/usr/local/go/bin/go test -count=1 -v ./internal/controller/export ./internal/controller/httpapi/export ./internal/controller/app` 原 exit=0；设置自己的 `XUI_NATIVE_CORE`，十个实际 emitted native 分支均完成原固定 Core config-test。`pm-ui-test-command.json`/`pm-ui-test-exit.json`/`.log` 保存原 `native-test-ui` exit=0，覆盖原 raw/Base64 和新增 REST 配对、端口/完整预览/同 Blob/迟到失效。源码未变，后续仅整理必要文档，不重复产品矩阵。

PM 用自己固定 hash 的 Core/proot/Playwright 和全新 p2 运行原 `native-proof`：`p2-command.json`/`p2-exit.json`/`p2.log` 的原 exit=0，正常生产构建/嵌入 SPA、14迁移新库、原 Controller/SSH/SFTP/CLI/UDS/Agent/Push 及 Clients。准备时没有 revision/applied，Push 后真实 immutable revision 为 `d33813cabc701e7c139b7f56eb87c4eb`；PM 另以 mode=ro 读取持久 Binding、revision、成功 Task，原记录在 `p2/pm-persistent-readback.json`。未使用 Worker 的库/证书或下载文件。

| PM 原 Blob | 字节数 | SHA256（完整预览/下载/直接 Core 运行前后相同） | marker |
|---|---:|---|---|
| `p2/browser-vless.json` | 1342 | `128fce0a0e6473a0d09265bab3b7d8ea9f1bd476a70fda9a9b68fac3fb1f7a94` | `xui-xray-client-json-1984-vless` |
| `p2/browser-hy2.json` | 1082 | `c927b944dfe0d626a7aa20a6eea5993b2808accca5e4211eba6b1a0e577ef5db` | `xui-xray-client-json-1984-hy2` |

PM 将两次实际请求和完整配置逐字段比对本文件前面的独立 literal（仅以新证书 DER 实际 hash 替换 pin 占位）；正常 Clients 每个连接一次 POST，原 rows/source/URI 与同次完整 preview=artifact=原 Blob。两文件分别执行原 `xray run -test -config <同原文件>` 和 `xray run -config <同原文件>`，两次配置 test、运行及 marker均成功。VLESS 无 pin，正常 CA/SNI 另供本次 `SSL_CERT_FILE`；HY2 不供额外 CA，实际 native leaf pin 为 `d06a820a6c6fb4d7aa9ba46e476a7d75cb4d1a69f35923fa163c325c3bd2bf89`，原完整 auth/PSK 保持。

`p2/db-trace-summary.json` 核3次 export（含未 applied 反证）栈及 HTTP goroutine写入均0，原 production poll 独立2写；全部6个实际 PID 已消失，TCP/UDP端口重新 bind 成功。`pm-capability-evidence.json` 总入口保存本人的字段/请求/hash/marker/来源/只读与原 Reference hash 未变核验；原始输出在 `p2/`，不用 Worker PASS 文本代替。此证据仅证明原隔离 proot/service-command bridge 下的真实 Core/proc/API，不扩为宿主 systemd、Bootstrap 或旧全矩阵；完整内部VLESS出站、Template/Relay/all-clients仍未交。
