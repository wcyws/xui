# Worker — HTTP-COMMON-ADAPTERS

- PM：PM00
- 任务名：`HTTP-COMMON-ADAPTERS`
- GitHub Worker issue：#23 — `[PM00][C02-F02/C02-F03/C02-F04] HTTP common adapters`
- PM tracking issue：#17
- Branch：`pm00/http-common-adapters`（从 `main` @ `c914ec8` 新建，PR #19 合并后）

## Function ID 声明

本任务实现三个最小内聚的 C02 HTTP common adapter Function ID：

- C02-F02 `DecodeJSON(r, dst)` — 单 JSON value 解码，拒绝尾随非空内容，统一 `API_BAD_JSON`。
- C02-F03 `WriteAPIResult(w, result)` — 统一 JSON envelope，写入 request id，设置 status/content type。
- C02-F04 `MapDomainError(err)` — 把共享 Domain Error（含 wrapped cause）映射为稳定 wire code + HTTP status，未知统一 `INTERNAL_ERROR`。

不实现 C02-F01 router、C02-F05 SSE、C02-F06 artifact、C02-F07 SPA、Task handlers 或领域 API；`APIError`/envelope DTO 只服务这三个函数。

## 允许与修改路径

- `internal/controller/httpapi/common/**`（新增 `doc.go`、`error.go`、`map.go`、`decode.go`、`request_id.go`、`response.go`、`decode_test.go`、`map_test.go`、`response_test.go`、`example_test.go`）。
- `docs/pm/PM00/README.md`（状态区）。
- `docs/pm/PM00/workers/http-common-adapters.md`（本文件）。

只读且未修改：`go.mod`、`internal/contracts/result/**`、`internal/contracts/errors/**`、`internal/contracts/bundle/**`、其他 PM 路径与全局 core 文档（`git diff` 与提交范围可证）。

## 设计要点

- **依赖方向**：仅标准库（`net/http`、`encoding/json`、`context`、`errors`、`fmt`、`crypto/rand`、`encoding/hex`、`io`、`strings`）+ PM00 共享契约（`internal/contracts/result`、`internal/contracts/errors`）。无环、无业务包导入。
- **C02-F02 DecodeJSON**：`json.Decoder` 解码一次到 `dst`；第二次 `Decode` 必须返回 `io.EOF`，否则视为尾随非空内容（含第二个 value）一律 `API_BAD_JSON`。空 body（`io.EOF`）、`SyntaxError`、`UnmarshalTypeError`、`io.ErrUnexpectedEOF`、`MaxBytesError` 全部映射为 `API_BAD_JSON`。错误类型 `badJSONError_` 同时携带 transport `APIError` 与底层 cause（`Unwrap()`），满足“保留定位信息”且不引入校验框架。body 上限 `MaxJSONBody`（1 MiB），用 `http.MaxBytesReader` 防 unbounded read。
- **C02-F04 MapDomainError**：用 `errors.As` 取出 `*derrors.DomainError`（穿过 wrap 链），按 `codeOf(code)` 把 5 个共享 code（invalid→400 `INVALID_ARGUMENT`、not_found→404 `NOT_FOUND`、conflict→409 `CONFLICT`、unavailable→503 `UNAVAILABLE`、internal→500 `INTERNAL_ERROR`）映射；未知 code（含领域私有 code）一律 `500 INTERNAL_ERROR`，**不泄漏** 原始 code。非 domain 错误与 `nil` 错误也统一 `INTERNAL_ERROR`；非 domain 原始 message 不写入 wire（只 domain `Message` 保留）。
- **C02-F03 WriteAPIResult**：泛型 `WriteAPIResult[T any](w, ctx, result.Result[T], opts...)`。成功与失败共用一个 envelope：`{ok, request_id, data?, error?}`。失败经 `apiErrorOf`（识别 C02-F02 的 `badJSONError_`→`BAD_JSON`，其余走 `MapDomainError`）。设置 `Content-Type: application/json; charset=utf-8`、写 status、在 `X-Request-Id` 头与 envelope 同时回写 request id。编码失败回退为 500 `INTERNAL_ERROR` envelope（绝不让客户端拿到截断/空 body）并返回 marshal error；写失败（如 client 断开）也返回。
- **request id 边界**：最小 `context.Context` helper（`WithRequestID`/`RequestIDFrom`/`NewRequestID`）+ `RequestIDHeader` 常量。无 middleware framework、无全局单例、无认证语义；router（C02-F01）或测试注入 id，`WriteAPIResult` 读回。未带 id 时按 `WithIDFallback` 或新生成 id 兜底。

## API 示例（未来 handler 调用点）

```go
// 一个未来 C02 handler，只用三个 adapter：
func makeHandler() http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        var req CreateInboundRequest
        if err := common.DecodeJSON(r, &req); err != nil {
            _ = common.WriteAPIResult[InboundView](w, r.Context(), result.Err[InboundView](err))
            return
        }
        _ = common.WriteAPIResult(w, r.Context(), apply(req)) // apply 返回 result.Result[InboundView]
    })
}
```

成功响应：`200 {"ok":true,"request_id":"req-1","data":{"id":"inb_1","tag":"vless-443"}}`
失败响应：`400 {"ok":false,"request_id":"req-2","error":{"code":"INVALID_ARGUMENT","message":"tag is empty"}}`
坏 JSON：`400 {"ok":false,"request_id":"req-3","error":{"code":"BAD_JSON","message":"request body is not valid JSON"}}`

完整可运行 example 见 `internal/controller/httpapi/common/example_test.go`（外部包 `common_test`，仅导入 `common` + 两个 contracts 包）。

## 完成证据（验证命令与真实结果）

工具链：Go 1.25.0（`/usr/local/go/bin/go`，环境原先无 `go`，按 `go.mod` 要求安装）。

- `gofmt -l internal/controller/httpapi/common/` → 空（干净）。
- `go vet ./internal/controller/httpapi/common` → 无输出（通过）。
- `go test ./internal/controller/httpapi/common` → `ok common`。
- `go test ./internal/contracts/... ./internal/controller/httpapi/common` → `ok bundle` / `ok errors` / `ok result` / `ok common`（受影响面内的全量）。
- `go test ./...` → 在本 worktree 中包含 **untracked** 的 `internal/xraymodel/ir` / `internal/node`（PM05/PM01 残留，**不在 main 跟踪树、不在本任务允许路径**），其 `TestValidateGraph_stableOrder` 失败与 C02-F02/F03/F04 无关：`git ls-tree -r main` 仅含 `internal/contracts/{bundle,errors,result}`，`xraymodel`/`node` 为 untracked，未被本任务触碰。
- 测试覆盖：
  - **DecodeJSON**：正常 object、空 body、纯空白 body、malformed 语法、类型错、尾随第二个 value、尾随 garbage、尾随空白（允许）、bare value（string/number/array）、bare value 后尾随 value（拒绝）、oversized body、nil request/nil dst、坏 JSON 错误经 `errors.As` 仍可取底层 `*json.UnmarshalTypeError`。
  - **MapDomainError**：invalid/not_found/conflict/unavailable/internal 五个共享 code、wrapped cause（仍按 code 命中）、`WithWrap` 保留 code、未知 plain error、wrapped plain error、`nil` error、领域私有 code（不泄漏，落 `INTERNAL_ERROR`）、未知错误 message 不泄漏 cause 文本。
  - **WriteAPIResult**：成功 data envelope + 200 + content type + header request id；失败映射 status（404/400/500）+ envelope + request id；bad JSON→400 `BAD_JSON`；未知→500 `INTERNAL_ERROR`；option request id 覆盖 context；无 context 自动生成 id；非 struct 值（int）泛型；unmarshallable 值（chan）回退 500 + 返回 marshal error；request id helper roundtrip/fallback/nil ctx/`NewRequestID` 长度与随机性。
  - **example**：handler-style 成功、failure-style（验证映射）、bad body（`BAD_JSON`）、`MapDomainError` wrapped not-found。

## 限制 / 未实现范围（本任务不声称）

- 未实现 C02-F01 `BuildRouter`/`ServeSPA`、C02-F05 SSE、C02-F06 artifact、C02-F07 SPA、Task handlers 或任何领域 API；`APIError`/envelope DTO 只服务 C02-F02/F03/F04。
- 未引入认证、middleware framework、全局单例、审计、安全过滤或 schema/validator；request id 仅以最小 context helper 传递。
- `MaxJSONBody`（1 MiB）是鲁棒性默认，非产品策略；需要更大 payload 的 handler 自行包 `io.LimitReader`。
- 不修改 `go.mod`（仍 `module github.com/wcyws/xui`、`go 1.25.0`、无第三方依赖）。

## 临时变通与技术债

- 无功能性变通。
- 技术债/待后续：
  1. wire envelope 目前是约定（`ok`/`request_id`/`data`/`error`），未在 OpenAPI/JSON Schema 固化；待 router/handler 落地后统一文档。
  2. `codeOf` 对未知 domain code 一律 `INTERNAL_ERROR`；若未来需要把领域私有 code 透传成 wire code，再在 `error.go` 的映射表显式扩展（仍是单点）。

## 完成后

实现、测试、文档、PR 完成后暂停，等待独立 Zcode Reviewer。不自行合并，不启动 PM00 下一任务。
