# C17 compiler-applied identity/tag map provider Review

- 日期：2026-08-30
- Fresh baseline：`origin/main@60ccdbf7688e1a5599332f68ed412337025f0a9d`

## 结论

唯一 provider 是 **C17-F01 `CompileNode(ir, targetVersion) -> CompiledNode`**。三类 map 都描述同一次完整编译
实际写入最终 Xray JSON 的值：client user identity 由 inbound 编译产生，inbound/outbound tag 分别由两侧编译
产生，并且都可能受 C17-F07 final raw patch 影响。只有 C17-F01 同时拥有完整 config、canonical object
provenance、patch 后验证和最终成功/失败边界；C17-F02/F03 只拥有半边 JSON，C17-F08 只序列化 JSON tree，
C17-F09 只把已编译结果装入 deployment Bundle，均不能成为完整 map provider。

consumer-to-provider dependency edge：

```text
caller=C23-F09, callee=C17-F01
```

这与 catalog 既有 `caller,callee` 方向一致：C23-F09 是 consumer/caller，C17-F01 是 provider/callee。
C19-F01 仍负责编排一次 compile、TrafficPolicyDocument 与 deployment Bundle；不得让 C23-F09 再维护一套
compiler、解析最终 JSON 猜 map，或让 Node 回调 Controller repository。

## C17-F01 typed output seam

`CompiledNode` 是唯一跨 C17 边界的完整编译输出；在其既有 final config、warnings 与 field provenance 之外，
冻结以下 PM06-owned 最小字段。PM06 类型不别名 PM10 `trafficpolicy` 类型；C23-F09 在自己的边界做直接转换。

```go
type AppliedIdentityMaps struct {
	Clients   []AppliedClientIdentity
	Inbounds  []AppliedTaggedIdentity
	Outbounds []AppliedTaggedIdentity
}

type AppliedClientIdentity struct {
	ClientID             string
	XrayUserStatIdentity string
}

type AppliedTaggedIdentity struct {
	ObjectID string
	XrayTag  string
}

// CompiledNode 的新增 typed seam：
AppliedIdentities AppliedIdentityMaps
```

- `ClientID` 是 PM04 stable Global Client ID；`ObjectID` 分别是 Neutral IR 中 stable、node-scoped inbound/outbound
  ID。三者都不是 display name/email、credential、JSON path 或完整 Xray stat name。
- `XrayUserStatIdentity` 是最终 Xray user `email` 字段中实际使用的非展示 stats identity。P0 canonical 值仍是
  `xui-client:<client_id>`；同一 client 被多个 inbound 使用时只输出一个相同 pair。VLESS UUID、HY2 auth/password
  与 display name/email 不进入 maps。
- `XrayTag` 是最终 Xray inbound/outbound 对象实际使用的 `tag`。inbound 与 outbound 各自形成独立 namespace；
  consumer 不从 tag 反推 canonical ID。
- 三个 slice 成功时均 non-nil，并按 canonical ID 升序输出；最终 config 确实没有对应 stats-bearing object/user
  时允许为空。

## 生成时点与一致性

C17-F02/F03 在构造 config tree 时保留 canonical ID 到生成对象/字段的 provenance，但不对外发布完整 maps。
C17-F01 必须在 C17-F07 raw patch 完成并通过最终结构验证后，从同一棵将交给 C17-F08 canonical render 的 final
tree 与 provenance 生成 `AppliedIdentities`。因此 map 与最终 JSON 是一个原子编译结果，而不是从 IR 预估、从
rendered bytes 二次猜测或由 C23-F09 重建。

- client identity 必须仍等于 `xui-client:<client_id>`；patch 改写、删除或复制该字段导致 compile 失败。
- tag 若被合法 patch 改写，map 使用 patch 后最终值；若对象与 canonical provenance 失联、缺 tag 或一对多，
  compile 失败。
- 每个 namespace 内 canonical ID 与 Xray identity/tag 都必须非空且一对一。duplicate、conflict、missing、
  dangling provenance 或 final JSON 不一致都在 C17-F01 成功返回前失败。
- 任一 C17 callee、patch、final validation、map build 或 render 失败，C17-F01 返回 zero `CompiledNode` 与保留
  provider cause 的 error；不返回 partial config/maps，不 cache、不 retry、不 fallback，也不另建 map store。

C17-F08 只负责稳定序列化 C17-F01 的 final tree；C17-F09 只消费同一个成功 `CompiledNode` 生成 core-neutral
Bundle。二者都不能修改或再生成 identity maps。

## C23-F09 consumer 边界

C23-F09 只读组合三类输入：独立 Node/Inbound/Client policy 状态、PM04 C09-F08 `[]NodeClientView`、同一次
C17-F01 成功输出中的 `AppliedIdentities`。它将 PM06-owned pairs 逐字段转换为 PM10-owned
`ClientTrafficIdentity` / `TaggedTrafficIdentity`，连同显式有效 `NodeUsageMode` 形成完整
`TrafficPolicyDocument`。

- 每个 compiler-applied client pair 必须在 `NodeClientView` 中恰好找到同一 stable `ClientID`，且
  `XrayUserStatIdentity` 完全相同；unknown、missing、duplicate 或 mismatch 直接失败。C23-F09 不读取 PM04 DB，
  不使用 display/credential，也不从前缀反推 ID。
- inbound/outbound maps 原样采用 compiler-applied canonical ID/tag，并执行 PM10 document 已有的 non-empty、
  duplicate/conflict strict validation；不得从 Draft、policy row 或最终 JSON 另造 tag。
- 任一 policy/provider/validation/marshal 失败都返回 zero document/error，无 partial document、push、usage 变更、
  cache、retry 或 fallback。C23-F09 不修改 Draft；N08-F04 仍只 strict apply 完整 document。

## Fresh evidence 与 Reference

- PM04 的 `NodeClientView` 提供 stable client identity；PM10 的 strict `TrafficPolicyDocument` 承载完整策略；Bundle opaque 承载 core config/policy；Neutral IR 提供 stable client/inbound/outbound IDs 与 tags。
- C17-F01 输出 `CompiledNode`；C17-F02/F03 分别输出 inbound/outbound JSON，C17-F08 输出 bytes，C17-F09 输出 Bundle。
