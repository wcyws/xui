# C02-F73 `HandleGetCredential` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM：PM02 — Node Inventory, Credentials & Repositories
- Worker issue：[#92](https://github.com/wcyws/xui/issues/92)
- PM tracking：[#38](https://github.com/wcyws/xui/issues/38)
- PR：[#93](https://github.com/wcyws/xui/pull/93)，OPEN / Ready / CLEAN / MERGEABLE / unmerged；等待 Supervisor 处理
- Worker 状态：已停止；Worker issue #92 与 PM tracking #38 保持开放
- Review chronology：初始 fixed head `e53d8ad` 为 Standards 1 P2 / Spec 0；同一 PR docs-only remediation `4fc6348`；terminal review 为 Standards 0 / Spec 0，native thread 1/1 已回复并 resolved
- Supervisor P3 round：exact head `062fc13` 发现 2 项 Standards P3 baseline smells（重复 typed-nil reflect helper、无意义 `writeResult` middle-man）；remediation commit `7ce0ae7` 已在同一 PR 合并为单一 `isNilLike(any)` 并内联两个 `common.WriteAPIResultContext` 调用；terminal re-review 为 Standards 0 / Spec 0、remaining smells 0，Supervisor P3 threads 2/2 resolved（PR total threads 3/3）。Worker 已停止，PR #93 仍 OPEN/Ready/CLEAN/MERGEABLE/unmerged，等待 Supervisor，不声称 merge 或 route/product closure
- Function：`C02-F73 HandleGetCredential(w,r)`，既有 3 points；没有新增 Function、points 或 active call edge
- Baseline：`e292dfd58f6569b877e374131675dc8ab38c706a`
- Branch：`codex/pm02-c02-f73-get-credential`
- Worktree：`/root/.codex/worktrees/worker-c02-f73/xui`

## Scope and frozen seam

本 Worker 只实现 C02-F73，产品路径严格为：

- `internal/controller/httpapi/credentials/handler.go`
- `internal/controller/httpapi/credentials/handler_test.go`

README 与本 handoff 是允许的 durable docs；没有修改 common adapters、router、app/process、store/domain C04-F08、其他 handlers、go.mod/go.sum、active/source catalogs 或其他 PM 文档。

冻结的 canonical transport 是 bodyless `GET /api/v1/credentials/{id}`：

- logical ID 只来自 Go 1.25 原生 `r.PathValue("id")`；不读/解码 body，不读取 query，不做 fallback；
- 以窄接口消费既有 C04-F08：

  ```go
  type CredentialReader interface {
      GetCredential(context.Context, string) (credentials.CredentialView, error)
  }
  ```

- `NewHandler(reader)` 返回可作为 `http.Handler` 的 `Handler`；`HandleGetCredential(w,r) error` 是可观察调用入口；`ServeHTTP` 适配标准库无返回值接口；
- success/error 均交给 PM00 `common.WriteAPIResultContext`，复用 request-id 与统一 envelope；success 只返回既有三字段 `CredentialView{name,type,updated_at}`；
- exact request context + path ID 原样传给 C04-F08；reader error 在写 envelope 后原样返回，writer failure 可观察，双失败用 `errors.Join` 保留两个 cause；
- C04-F08 未调用时的 nil/typed-nil reader 以 secret-safe `UNAVAILABLE` envelope 返回，不 panic；handler 不拥有 DB、transaction、write、cache、log、secret 或 route/process lifecycle。

## TDD chronology

1. `285d127` — RED：先提交 package-external focused tests，覆盖真实 C04-F08 provider/common serializer、PathValue-only/bodyless、exact context/ID、error mappings、replay、nil/typed-nil、reader/write cause 与 forbidden fields。实际失败命令：

   ```text
   go test ./internal/controller/httpapi/credentials -run '^TestHandleGetCredential' -count=1
   github.com/wcyws/xui/internal/controller/httpapi/credentials: no non-test Go files in .../internal/controller/httpapi/credentials
   FAIL ... [build failed]
   ```

2. `f9f8a18` — GREEN：增加 `Handler`、窄 C04-F08 seam、PathValue-only delegation、context-aware common serializer 与 error observer mechanics。

## Observable behavior evidence

- package-external test 真实走通 `OpenControllerDB -> RunControllerMigrations -> SecretCodec.Encode -> Repository.Create -> close/reopen -> C04-F08 CredentialReader -> C02-F73 -> common.WriteAPIResultContext`；success data keys 精确为 `name/type/updated_at`，不出现 `id/username/encrypted_secret/secret/created_at`、ciphertext、username 或 query ID。
- body 使用 panic-on-read reader，证明 handler 不读取 GET body；query ID 只作为干扰值，service recording reader 只收到 path ID；caller context 指针 exact 保持，valid request 恰好调用一次。
- invalid/not-found/unavailable/internal mappings 分别验证 400/404/503/500 稳定 envelope；reader error identity 在 healthy writer 下按原 error 返回；broken writer 返回 `io.ErrClosedPipe`，与 reader cause 同时可由 `errors.Is` 观察。
- nil handler、nil reader、typed-nil reader、nil request/writer 不 panic；重复调用只重复 read seam，不产生 handler-owned mutation。
- handler 不注册 route；C02-F01 router、Controller process entrypoint、credential CRUD 与用户可见 REST 闭环仍是后续工作。

## Fresh verification evidence

在 Linux/root、固定 Worker worktree、代码 GREEN head 上运行：

```text
go test ./internal/controller/httpapi/credentials -run '^TestHandleGetCredential' -count=100  PASS
go test -race ./internal/controller/httpapi/credentials -run '^TestHandleGetCredential' -count=100  PASS
gofmt -l internal/controller/httpapi/credentials  PASS (empty)
git diff --check e292dfd58f6569b877e374131675dc8ab38c706a...HEAD  PASS
allowed-path/import/bodyless/path-only/no-secret/no-write audits  PASS
python3 docs/source/planning_v2.0/tools/audit_spec.py  PASS (22/22)
(cd docs/source/planning_v2.0 && sha256sum -c ../../catalog/source_planning_v2.0.sha256)  PASS (23/23)
active catalog audit  PASS (541 functions / 1598 points / 644 edges / 0 missing endpoints; C02-F73 exact C04-F08 + C02-F03)
go vet ./...  PASS
go test -count=1 ./...  PASS
```

The docs-only sync after these code-head checks does not change product behavior; final branch/PR head is authoritative from `git rev-parse HEAD` and PR metadata.

## Reference and remaining limits

未使用 Reference；实现仅复用现有 PM00 common serializer/result/errors 与 PM02 C04-F08 public seam。该 isolated handler 完成不代表 route 已注册、Controller 已启动、数据库/CRUD 已闭环或用户可访问 REST 已完成；不得据此关闭 PM tracking #38。
