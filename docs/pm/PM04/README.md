# PM04 — Clients, Node Bindings & Repositories

- 范围：29 Functions / 77 Points；tracking [#830](https://github.com/wcyws/xui/issues/830)。
- 负责：`internal/controller/clients`、`internal/controller/httpapi/clients`、`internal/controller/store/clients`、`migrations/controller/clients`。
- 不负责：Draft/Revision、Xray 编译、Traffic/Quota 保存和 Node enforcement。

## Current

- Active task：C02-F27 `HandleGetClient(w,r)`，Function [#1054](https://github.com/wcyws/xui/issues/1054)，
  唯一 PR [#1055](https://github.com/wcyws/xui/pull/1055)，accepted head
  `acd3e2bb00ecf2c9f86c2b1ed97287c8b87b3086`；PM 独立验收通过，等待合并与 lifecycle 收口。冻结合同与
  Worker 证据见 [`workers/C02-F27.md`](workers/C02-F27.md)。
- 最近交付：C09-F11 `GetClient(clientID) -> GlobalClient` 由 [#1053](https://github.com/wcyws/xui/pull/1053) 合入；实现与 Worker lifecycle 证据见 [`workers/C09-F11.md`](workers/C09-F11.md)。服务只调用 C01-F12 一次，完整返回 `GlobalClient`，原样返回 provider error，并在成功时发出仅含 opaque `client_id` 的 `CLIENT_GET` debug event。
- C09-F08 `ListNodeClients(nodeID)` 已由 [#846](https://github.com/wcyws/xui/pull/846) 合入；实现证据见 [`workers/C09-F08.md`](workers/C09-F08.md)。动态 lifecycle 必须 fresh 查询。
- 已交付 provider：C01-F11、C01-F12、C01-F16、C01-F18 和 C09-F08。C09-F08 直接依赖 C01-F18/C01-F12，直接 consumer 为 C23-F09。
- `NodeClientView` 只包含 `ClientID`、完整 `Binding` 和 `XrayUserStatIdentity`，不包含显示信息或凭据。先调用 C01-F18 一次，再按 provider 顺序逐项调用 C01-F12；失败不返回部分结果，不重试、缓存或 fallback。
- 本领域已解除 client identity provider blocker；C02-F27 已接入 C09-F11 的生产 HTTP route/composition。
  本次不自动启动 compiler maps、C23-F09 或 N05-F01；下一项必须结合 active catalog、代码和 fresh ownership 判断。

完成的 Session、SHA、测试流水和分支回收只查 Worker、Git 与 GitHub；历史 Review 不定义 current。
