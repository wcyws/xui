# C02-F09 HandleCreateNode

`NewCreateHandler(NodeCreator)` 提供 `HandleCreateNode(w,r) error`。body DTO 精确 alias/host/port/credential，不接收客户端 ID/timestamp、不读 path/query；DecodeJSON 成功后 exact r.Context 和字段传给 C03-F01 一次，失败零调用，成功输出 service 的 exact nodes.Node。

common.WriteAPIResultContext 拥有 envelope/request-id/error mapping，writer 与 service causes 都可观察。adapter 不复制 service validation、repository classification 或 DB/migration lifecycle。

验证来源：实现 `b2283859c3ab8fbb3a10a0b90c4f67fa5c751b96`，accepted head `b94ef966618b9783c168e54566ee0e39851cdf06`。focused HTTP nodes tests 和 `TestNodeCreatorRealPersistenceCloseReopenAndGet` 通过；证明 exact context/translation/call count/result、bad JSON stop、writer cause。handler 与 router/process composition 为不同交付。

交付来源：[PR #315](https://github.com/wcyws/xui/pull/315)。
