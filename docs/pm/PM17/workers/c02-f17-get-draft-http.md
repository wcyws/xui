# C02-F17 — HandleGetDraft HTTP adapter

PM17；[Function #1292](https://github.com/wcyws/xui/issues/1292)；[已合并 PR #1294](https://github.com/wcyws/xui/pull/1294)；[tracking #1253](https://github.com/wcyws/xui/issues/1253)。本文保留接口与验证证据，当前领域入口见 [README](../README.md)。

## 冻结实现合同

实现 `GET /api/v1/nodes/{id}/draft` 的独立 HTTP adapter，不注册全局路由。提供 `NewGetHandler(DraftReader) *GetHandler`、`ServeHTTP` 与 `HandleGetDraft(http.ResponseWriter, *http.Request) error`；`DraftReader` 只暴露一次 `GetOrCreateDraft(context.Context, string) (drafts.DraftView, error)`。

`HandleGetDraft` 只读取 `r.Context()` 与 `r.PathValue("id")`，原样调用 C10-F01 一次。成功时用 `common.WriteAPIResultContext` 写 common Result envelope，data 直接为 provider 的 `drafts.DraftView`：顶层 JSON 固定 `draft`、`node_clients`，持久 Draft、绑定顺序和身份视图保持 provider 原值。F01 的缺行初始化、非原子 F21/F08 边界均由真实 service 承担；adapter 不构造 repository/transaction/service；F01 可能初始化缺失 Draft，F08 失败仍保留初始化，不默认配置，不过滤/写回身份，不保存、编译、Push 或推进 applied。

provider error 使用现有 common domain mapping；直接 handler 方法同时保留 provider 和 response-writer cause。`API_DRAFT_GET` 仅为事件标识，不新增公共错误码。没有 body DTO、router wiring、app composition 或额外校验。

C02-F17 是无 body GET，直接调用 C10-F01 和 C02-F03，不调用 C02-F02。当前 catalog Calls 与 active_call_edges 已移除旧 decoder 边。

最小验证：通过本地 request/ServeMux 证明原 context/path 只传一次、common 成功 envelope 直接包含 `draft`/`node_clients` 与 request ID、domain error 映射，以及 provider/writer cause 保留。运行 `gofmt`、`git diff --check` 与 `/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/httpapi/drafts`；不重验既有 Function 或全仓测试。

## Reference 与采用

实际阅读 MHSanaei/3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/controller/xray_setting.go` 读取 handler：采用 handler 将持久配置读取结果直接交给 HTTP 响应、错误立即返回的边界。XUI 采用现有标准库 handler/common envelope 和独立 C10-F01 服务，不采用该参考中的 form 输入、默认值、DB healing 或运行 Core 重启。无新 Reference ID 或 pin 变更。

## 实施与验证（2026-09-14）

已新增 `internal/controller/httpapi/drafts/get.go` 与 `get_test.go`。`NewGetHandler` 注入一个窄 `DraftReader`，`HandleGetDraft` 对原 request context/path ID 只调用 `GetOrCreateDraft` 一次；成功直接写入 `DraftView` 的 common envelope，失败走现有 domain mapping，并在 writer 同时失败时保留两条 cause。没有构造 repository/service、读取 body、改写 Draft/NodeClients 或加入 router/app wiring。

新增测试覆盖：完整 `draft`/`node_clients` 成功 data 与 request ID、标准库 `GET /api/v1/nodes/{id}/draft` 经最小注入 provider 验证读取视图（不证明生产 SQLite/F21/F08 集成）、NOT_FOUND common mapping、provider/writer cause 同时可观察。验证已通过：

`/home/capi/.local/go1.27.1/bin/gofmt -w internal/controller/httpapi/drafts/get.go internal/controller/httpapi/drafts/get_test.go`

`/home/capi/.local/go1.27.1/bin/go test -count=1 -v ./internal/controller/httpapi/drafts`

只新增本 task 与两个批准代码文件；`git diff --check` 通过。未运行无关全仓测试；未改 router/app、domain/store/common、migration 或 `go.mod`，未删除业务代码、未创建 PR/push。

## PM 验收与生产消费

PR #1294 已合并，固定验收 head `3f220d107a1f5802f92f23fc9111153605645b6f`，adapter tree `8b7f97d1a8a894e22153bbab7fc5d51734840aa9`。PM 运行 `go test -count=1 -v ./internal/controller/httpapi/drafts -run '^TestHandleGetDraft'`，ReturnsProviderView、MapsProviderError、PreservesProviderAndWriterCauses 三项 PASS，diff-check PASS。这些测试使用最小注入依赖，不是生产 SQLite 集成；[验收范围更正](https://github.com/wcyws/xui/issues/1253#issuecomment-5660603270)。

PM00 [#1296](https://github.com/wcyws/xui/pull/1296) 已将 F17/F01 接入真实 BuildController/Services/BuildRouter，merge `cf1a399b`；[生产装配验收](https://github.com/wcyws/xui/pull/1296#issuecomment-5660742091) 证明真实 SQLite 初始化、已有 Draft 不变、绑定视图及错误后的初始化保留/reopen。GET 不读取 body，不调用 DecodeJSON。
