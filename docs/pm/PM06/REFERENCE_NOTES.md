# 完整 XHTTP 入站字段 Reference

PM 实际只读核对两个共享 checkout，均干净；不切换或修改它们：

- `XTLS/Xray-core`：`5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`/work/xui/reference_projects/Xray-core`。实读 `infra/conf/transport_method.go` 的完整 SplitHTTPConfig/Build、`infra/conf/common.go` 的 Int32Range/ParseRangeString、`transport/internet/splithttp/{config.proto,config.go,hub.go,dialer.go,xpadding.go}` 的字段解析与实际入站/客户端调用。
- `MHSanaei/3x-ui`：`2730e4d071ae7d05225d44930463fccfa89b630e`，`/work/xui/reference_projects/MHSanaei__3x-ui`。实读 `frontend/src/schemas/protocols/stream/xhttp.ts`、`frontend/src/lib/xray/stream-wire-normalize.ts`、`frontend/src/pages/inbounds/form/transport/xhttp.tsx`。

采用官方字段名、四个 mode、明确 placement/mode 错误、整数/范围文本及独立 XMUX 合成。新增字段按 authored presence/value 保存；Core 自身解释缺省值，XUI 只延续原 empty mode→auto。范围支持官方 int32 整数或字符串形式，保留输入的类型和范围方向，不把范围排序后保存。headers 不能含大小写任意的 Host；GET 和 header/cookie 上行仅 packet-up；session/seq 支持 path/query/header/cookie；padding 支持 queryInHeader/header/query/cookie 与 repeat-x/tokenish。

入站真正读取 host/path/mode、padding、session/seq placement/key、uplink placement/key、scMaxEachPostBytes、scMaxBufferedPosts、scStreamUpServerSecs、serverMaxHeaderBytes、noSSEHeader。headers、uplinkHTTPMethod、sessionIDTable/Length、uplinkChunkSize、noGRPCHeader、scMinPostsIntervalMs 和 XMUX 在同一官方解析对象中合法，但其相应生成请求、生成 session、分块、节流或连接池行为在客户端；入站保存/Compile 保真不等于它们控制服务器行为。headers 不是入站自定义响应头，noGRPCHeader 不是 noSSEHeader。

拒绝面板 normalizeXhttpForWire 的按 side/mode 删值、false/0/空字符串剪枝、legacy 键迁移、XMUX 冲突自动删 maxConcurrency、hydration 默认值与保存修复；无历史配置迁移需求。新载体不用 extra/raw passthrough、enableXmux、downloadSettings 或第二份 XMUX。所有业务链仍沿真实 Draft/Compiler/Push；不复制 Reference 业务代码、商业模型或拓扑。

精确字段、presence、合法组合和证明在 [本任务](workers/xhttp-inbound-fields.md)。Reference 的缺省/范围解释是固定版本事实，不变成永久 Core 版本产品限制。
