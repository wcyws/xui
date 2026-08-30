# Worker — COMMON-RESULT-ERROR

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM00
- 任务名：`COMMON-RESULT-ERROR`
- GitHub Worker issue：#18 — `[PM00][COMMON-RESULT-ERROR] Minimal shared result and domain error contracts`
- PM tracking issue：#17
- Branch：`pm00/common-result-error`（从 `main` @ `cbdf923` 新建）

## Function ID 声明

**本任务没有独立 Function ID。** 它是 PM00 共享契约的工程壳任务，为以下 Function 与下游 PM 提供基础类型，但**不声称**已经实现它们：

- C02-F03 `WriteAPIResult`
- C02-F04 `MapDomainError`
- PM01 Node Platform、PM05 Xray Domain 的错误/结果消费

不伪造 Function ID；如需要对应 Function 的真实实现，必须由各自的 Worker issue 单独承接。

## 目标

为 PM01、PM05 以及后续 PM00 HTTP 错误映射提供最小、稳定、类型明确的共享 Result 与结构化 Domain Error 契约。

## 允许与修改路径

- `internal/contracts/result/**`（新增 `doc.go`、`result.go`、`result_test.go`、`example_test.go`）
- `internal/contracts/errors/**`（新增 `doc.go`、`errors.go`、`errors_test.go`）
- `docs/pm/PM00/README.md`（状态区）
- `docs/pm/PM00/workers/common-result-error.md`（本文件）

## 不在本任务处理

- `go.mod` 不改动（保留 `module github.com/wcyws/xui`、`go 1.25.0`）。
- 不修改 `internal/contracts/bundle/**`。
- 不实现 C00/C01/C02/C06 任何 Function；不引入 Controller 启动、HTTP、SQLite、Task Runtime、Node、Xray、Bundle、日志或审计语义。
- 不提前建立庞大错误码表；仅提供最小通用码集合与稳定扩展方式。

## 主要代码路径

- `internal/contracts/errors/errors.go` — `Code`、`DomainError`、sentinel 错误、构造器与 typed helper、`CodeOf`。
- `internal/contracts/result/result.go` — 泛型 `Result[T]` 与组合子。
- 各 `doc.go` 记录 ownership、依赖方向与稳定性承诺。

## 契约要点

- `DomainError`：
  - 稳定机器 `Code`（`internal`/`not_found`/`invalid`/`conflict`/`unavailable` 等最小集合，支持领域自定义）。
  - 可读 `Message`、可选 `Op`、可选有序 `Context`（`[]KeyValue`，不承载 secret）。
  - `Unwrap()` 保留底层 error；`Is()` 按 `Code` 匹配（含 sentinel）；`errors.As` 可取出 `*DomainError`。
  - `Wrap` 不重复包装已有 `DomainError`，保留原始 code。
- `Result[T]`：
  - `Ok`/`Success`/`Err`/`Failure`/`From` 构造；`IsOk`/`IsErr`/`Value`/`Get`/`Into`/`MustGet` 查询；`Map`/`MapErr`/`AndThen` 组合。
  - 零值 `Result[T]{}` 视为失败，并在 `Err()` 上合成 `CodeInternal` 错误，保证“失败即有可用 error”。
  - 仅依赖标准库 + `internal/contracts/errors`，单向依赖，无环。

## 依赖与导入证据

- `internal/contracts/errors` 导入：`errors`、`fmt`、`strings`（标准库）。
- `internal/contracts/result` 导入：`fmt`、`github.com/wcyws/xui/internal/contracts/errors`。
- 依赖方向：`errors <- result <- 业务代码`；`errors` 不导入 `result`，无环。
- 下游消费证明：`internal/contracts/result/example_test.go`（外部包 `result_test`），仅导入 `internal/contracts/result` 与 `internal/contracts/errors`，不导入任何 PM00 业务包。

## 完成证据（验证命令与真实结果）

- `gofmt -l internal/contracts/result/ internal/contracts/errors/` → 空（干净）。
- `go vet ./internal/contracts/result ./internal/contracts/errors` → 无输出（通过）。
- `go test ./internal/contracts/result ./internal/contracts/errors` → `ok result` / `ok errors`。
- `go test ./...` → `ok bundle`（未受影响）/ `ok errors` / `ok result`。
- 测试覆盖：success、failure、零值/nil 边界、`errors.Is`（含 sentinel 与 code 不匹配负例）、`errors.As`、`Wrap` 不重复包装、`Context` 追加与空 key 跳过、`Map`/`MapErr`/`AndThen`/`MustGet` 行为、消费证明 example。
- 工具链：Go 1.25.0（`/tmp/xui-go1.25.0/go/bin/go`）。

## 临时变通与技术债

- 无功能性变通。
- 技术债（已在 PM00 README 记录）：
  1. `DomainError` 携带 `json` tag，但本任务不承诺稳定的 error wire schema；如需要，留给 C02-F03/F04 或后续显式契约任务。
  2. 未提供 HTTP status / logging / audit 映射（按产品边界不扩张）。

## 完成后

原历史外部评审等待条件已失效，不得据此恢复或暂停主线；当前由 PM 验收，Worker 不读取、管理或等待
Zcode。
