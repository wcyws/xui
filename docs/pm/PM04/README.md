# PM04 — Clients, Node Bindings & Repositories

- 范围：29 Functions / 77 Points；tracking [#830](https://github.com/wcyws/xui/issues/830)。
- 负责：`internal/controller/clients`、`internal/controller/httpapi/clients`、`internal/controller/store/clients`、`migrations/controller/clients`。
- 不负责：Draft/Revision、Xray 编译、Traffic/Quota 保存和 Node enforcement。

## Current

- Active：无。
- 最近交付：C02-F26 `HandleCreateClient(w,r)` 由 [#1059](https://github.com/wcyws/xui/pull/1059)
  交付；accepted head `b6f660325457778f6a673e40058c317ea80a9233`，实现与 Worker lifecycle
  证据见 [`workers/C02-F26.md`](workers/C02-F26.md)。生产 `POST /api/v1/clients` 精确调用
  C09-F01 一次并通过统一 envelope 返回完整八字段持久化结果；直接依赖 C09-F01、C02-F02、C02-F03。
- 最近交付：C09-F01 `CreateClient(ctx,input) -> GlobalClient` 由
  [#1057](https://github.com/wcyws/xui/pull/1057) 合入；accepted head
  `4aebce497e551ed671e7f8923f24eefb5667a368`，merge SHA
  `74f24f8db0a785869167849441c7121039f7b10d`，实现与 Worker lifecycle 证据见
  [`workers/C09-F01.md`](workers/C09-F01.md)。服务精确调用 C01-F11 一次并完整返回持久化结果；C02-F26
  是后续独立 consumer，C20-F03 catalog edge 是非阻断文档漂移。
- 最近交付：C02-F27 `HandleGetClient(w,r)` 由 [#1055](https://github.com/wcyws/xui/pull/1055) 合入；
  accepted head `e7891a8d24e0f247c06d56bd587c05982d1561b4`，merge SHA
  `17499d950d4e88c03fde1b29b41dc08120fd2a66`，实现与 Worker lifecycle 证据见
  [`workers/C02-F27.md`](workers/C02-F27.md)。
- 最近交付：C09-F11 `GetClient(clientID) -> GlobalClient` 由 [#1053](https://github.com/wcyws/xui/pull/1053) 合入；实现与 Worker lifecycle 证据见 [`workers/C09-F11.md`](workers/C09-F11.md)。服务只调用 C01-F12 一次，完整返回 `GlobalClient`，原样返回 provider error，并在成功时发出仅含 opaque `client_id` 的 `CLIENT_GET` debug event。
- C09-F08 `ListNodeClients(nodeID)` 已由 [#846](https://github.com/wcyws/xui/pull/846) 合入；实现证据见 [`workers/C09-F08.md`](workers/C09-F08.md)。动态 lifecycle 必须 fresh 查询。
- 已交付 provider：C01-F11、C01-F12、C01-F16、C01-F18 和 C09-F08。C09-F08 直接依赖 C01-F18/C01-F12，直接 consumer 为 C23-F09。
- `NodeClientView` 只包含 `ClientID`、完整 `Binding` 和 `XrayUserStatIdentity`，不包含显示信息或凭据。先调用 C01-F18 一次，再按 provider 顺序逐项调用 C01-F12；失败不返回部分结果，不重试、缓存或 fallback。
- 本领域已解除 client identity provider blocker；C02-F27 已接入 C09-F11 的生产 HTTP route/composition。
  本次未自动启动 compiler maps、C23-F09 或 N05-F01。

完成的 Session、SHA、测试流水和分支回收只查 Worker、Git 与 GitHub；历史 Review 不定义 current。
