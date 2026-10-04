# PM06 当前 Reference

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
