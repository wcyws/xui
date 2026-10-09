# 单连接 Xray 客户端 JSON #1984

唯一产品 [Issue #1984](https://github.com/wcyws/xui/issues/1984)，唯一产品分支 `codex/pm15-xray-client-json-1984`；integrating PM `PM15-1984` 直属稳定 `SUPERVISOR`。原完整授权在 `/work/xui/.local/supervisor-xray-client-json-20261009/{assignment.md,dispatch.json,path-audit.json,reference-read.json}`，初始 clean `140a8f6a7c31f128d882ffa3781bedad5a7876d5`。本文件是本次格式、映射、实施材料和独立亲验的唯一合同，不复制共享来源合同。

## 目标与当前阶段

正常 Clients 选择一个 persisted Binding 连接，显式给本地端口，预览并下载同次完整 Xray 客户端 JSON；固定 Xray26.7.28 直接运行原 Blob 文件，分别经 VLESS 和 HY2 到真实 marker。当前是 PM 源码实读后的合同冻结，尚未声称实现或运行成功；完成证据与生命周期在本文件后段补实际回执。

[#1978 共享 source/身份/限制/HTTP/root/只读合同](static-links.md)、[#1980 VLESS transport 子集](vless-transport-links.md)、[#1982 raw/Base64 同文件及原批量消费](subscription-file-import.md)已 accepted，按版本复用。原证据已按 incoming handoff 迁入 `/work/xui/.local/role-resources/`，旧 PM 树回收不表示材料丢失。本题不重跑旧完整矩阵，不改旧消费者来造成功；Template/Relay、all-clients、完整内部 VLESS 出站编辑、新身份来源仍未交。

## 完整 wire 与同文件行为

仍用 `POST /api/v1/subscriptions/export` 和原 common envelope。`ExportRequest` 新增 `format="xray_json"` 与顶层 `local_socks_port`，原 `client_id/source/selection/advertised/tls` 及原 Row 全字段不变。

- xray_json 必须恰好一个 selection，`local_socks_port` 必须显式为 1..65535 的 JSON 整数；不得默认 1080、推断监听端口或自动选择第一连接。
- 省略或 null 本地端口均为缺失，0/负值/超范围及零/多 selection 为 `INVALID_ARGUMENT`400，进入任何 source/provider 读取之前拒绝。非整数/字符串的 typed 解码失败沿原 `API_BAD_JSON`400，不增另一套 JSON decoder。
- raw/base64 的非空同 Node 多连接、默认 applied、ID/endpoint/source/error/nullable 规则保持；这两种格式不使用本地端口，原请求不用新增字段，额外可解码端口不影响原结果。
- 成功 `data={rows,artifact}`，rows 仍含 F04 原 URI 与所有安全诊断。仅唯一所选 exportable 才返回 artifact；blocked/unsupported 保 200 行诊断且 artifact=null。mandatory provider/SQL 失败保持原 cause/503或500与零结果，不包装 partial；optional observation 仅原 safe unknown。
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

## 一次来源、受限 URI 与 native 映射

固定链：C29-F15 → C02-F55 → C24-F09 → 一次 C24-F01 → C24-F06 `ExportXrayClientJSON(preparedEndpoints, localSOCKSPort)` → 一次 C24-F04 → C24-F08 → 原 artifact/Blob。raw 与 base64 分支不变。F06 只接受私有 prepared endpoints 和显式已验证端口；只投影此次 F04 生成的受限 URI，不另读 DB/source、Compile/SSH，不增加通用用户 URI importer 或第二身份事实源。原 F06→F01 planned 边删除，新增 F09→F06、F06→F04。

| F04 已接受的 URI/事实 | 固定 Xray26.7.28 native 投影 |
|---|---|
| VLESS URI userinfo、host/port、encryption=none、可用 flow | protocol=vless，settings.address/port/id/encryption，非空 flow 原值；使用 Core 支持的单服务器简式字段，不建 server clients |
| type=tcp/raw、ws、grpc、xhttp | streamSettings.network 分别 raw/ws/grpc/xhttp；原非法 security/flow/transport 组合仍由 F04 精准拒绝 |
| ws host/path | wsSettings.host/path；不复制服务端 acceptProxy/headers/heartbeat 或猜默认 endpoint |
| grpc serviceName/authority、mode=gun/multi | grpcSettings.serviceName/authority，multiMode=(mode==multi)；本地 timeout/window 等用 Core 本地默认，不复制入站调优 |
| xhttp host/path/mode 与受限 extra | xhttpSettings 对应外层字段及 effective extra；extra 已替换被遮蔽外层高级字段，不能重新合并。JSON 用 RawMessage/UseNumber 等保 int64、false/0/null，不做 float64 或客户端 TrimEx |
| VLESS TLS sni/fp/alpn/pcs | tlsSettings.serverName/fingerprint/alpn/pinnedPeerCertSha256；有 pin 仍不输出 allowInsecure=true，无 pin 用正常 CA/SNI |
| VLESS REALITY sni/fp/pbk/sid | realitySettings.serverName/fingerprint/publicKey/shortId，pbk 来自已准备历史 final 私钥的原 F04 派生、sid 是显式允许项（允许原合法空项）；从不输出 privateKey/serverNames 或猜第一 SID |
| HY2 URI 完整 auth、host/port | protocol=hysteria，settings.version=2/address/port；streamSettings.network=hysteria，hysteriaSettings.version=2/auth。auth 只从生成 URI 一次解码，保冒号/%/+/空白/Unicode |
| HY2 TLS sni、h3、pinSHA256 | security=tls，tlsSettings.serverName/alpn=[h3]/pinnedPeerCertSha256（仅非空）；不复制 fp/pcs 或服务端证书 |
| HY2 标准 Salamander obfs/obfs-password | streamSettings.finalmask.udp=[{type:salamander,settings:{password:原值}}]；保 PSK 首尾空格，packetSize 正值/GECKO/其他 mask 与原 F04 unsupported 边界保持 |

native 仅覆盖当前 F04 可接受的 RAW/WS/gRPC/XHTTP VLESS 和 HY2 v2/hysteria/TLS/h3/标准 Salamander。标签、来源、身份变更、限制和原 URI 继续显示在 rows；不能为 native 放宽原 URI 子集、消除未知或绕过任一侧限制。原 unsupported 的精确 paths/reasons 与行状态原位返回，不以 config-test 成功代替来源语义。

## 固定 Reference 与信任边界

PM本人实读 hash/范围在 assigned `.local/xray-client-json/intake/reference-read.json`；源码实读仅证明实施依据，不能当运行证明。shared 原 checkout、官方 snapshot、原下载文件只读。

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

## 返回、验收与资源终态

唯一正式Worker已在冻结3e10904d detached树启动；PM亲核真实thread `01a1203d-cf74-71a1-a1ee-ca6d7c104967`、非空turn `01a1203d-d044-7302-ae23-fa08d7cf02bf`、实际gpt-6.1-sol/xhigh/never/full及持久cwd分页列表。原唯一request/result/start-verified在PM assigned `.local/xray-client-json/`，产品尚未交付；已核Worker实际fetch/read/cherry-pick PM current回执92c916a6，后续必要版本继续按实际取版receipt。Worker完成本段以真实delivery报告自然final；turn completion/idle仅表示执行状态，不表示accepted。PM独立审、返修、亲验、补完整current/catalog/PR正文并合并唯一[PR #1985](https://github.com/wcyws/xui/pull/1985)，同步关闭#1984，然后管理Worker自然completed/error=null/无queued/无子链的accept/archive与资源收口。任务证据先迁入稳定role-resources并核文件/hash/路径，再仅回收本次Worker detached tree；PM自己的clean assigned/branch留Supervisor。全部能力、必要文档、唯一PR/Issue和Worker/资源真实闭合后才报告delivered并立即自然final。
