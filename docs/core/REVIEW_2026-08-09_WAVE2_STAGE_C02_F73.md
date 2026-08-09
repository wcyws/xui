# Wave 2 API/ownership conflict review: C02-F73 HandleGetCredential (2026-08-09)

## Reviewer output

- 检查范围：`main@38e3b55ca00d3279e4c386a70f5aba94dad4d977` 的真实 root/Linux 干净 worktree、Reviewer route 与 delivery skill、PRODUCT/ARCHITECTURE/DELIVERY/REFERENCES/STATUS、PM00/PM02 README、active ownership/call catalogs、原始 C02-F73 contract/call graph/API catalog，以及实际 Go 1.25、PM00 `DecodeJSON`/`WriteAPIResultContext` 和 PM02 C04-F08 代码。
- 结论：active owner 维持 **PM02**；`GET /api/v1/credentials/{id}` 的唯一 transport input 是 path variable `id`，不读取 JSON body。删除 active `C02-F73 -> C02-F02 DecodeJSON`；保留 `C02-F73 -> C04-F08` 与 `C02-F73 -> C02-F03`。原始 source 641-edge 事实库保持不可变。
- PM/Wave 建议：**C02-F73 可启动**。只启动一个 PM02/Worker 切片；Reviewer 不建立逐 Function gate，PM 自主决定等价的实现与测试 mechanics。
- 接口或路径决定：handler 通过 constructor 注入窄 C04-F08 reader dependency；可采用 `http.Handler` type/closure 或等价 function/method style。只从 `r.PathValue("id")` 取原始 ID，并把 `r.Context()` 与 ID exact 传给 C04-F08；Go 1.25 的 `net/http.Request.PathValue` 是当前 runtime 的真实可用 seam。handler 不注册路由，也不解析 query/body。
- Reference 动作：无。canonical API、原始逻辑输入和当前 Go/common/service 代码已经足以裁决。
- 真实阻塞：C02-F73 本身无 provider/path-extraction blocker；C02-F01 router 与 Controller process entrypoint仍未实现，因此完成本 handler 不等于用户可访问的 REST route 已闭环。
- 下一步：Supervisor 合并本纯 docs/catalog PR 后，可创建独立 PM02 Session；PM02 只启动 C02-F73 Worker，不吞并 router、process、其他 credential handlers 或业务函数。

## Source versus active catalog decision

原始 planning 同时记录了三项事实：

1. API route 是 `GET /api/v1/credentials/{id}`；
2. C02-F73 logical input 是 `credential_id`；
3. generated common-handler call list包含 `DecodeJSON`。

前两项是具体 route/input contract；第三项来自对全部 C02 handlers 套用统一 body-decode sequence 的机械生成。实际 `DecodeJSON` 明确要求 request body恰有一个 JSON value，空 body返回 `API_BAD_JSON`。在 GET-by-path handler调用它只能产生 GET body要求、synthetic payload、no-op 或 fake call，都会违反 canonical route，且没有产品语义。

因此 active catalog以具体 route/input contract为准：

```text
GET /api/v1/credentials/{id}
  -> r.PathValue("id")
  -> C04-F08 GetCredential(ctx, credentialID)
  -> C02-F03 WriteAPIResultContext(w, ctx, result)
```

- `docs/source/planning_v2.0/` 不修改，source audit 仍是 22/22，manifest仍是 23 hashes，原始 `call_edges.csv` 仍有 641 rows。
- active baseline 原有 645 unique edges；删除 `C02-F73 -> C02-F02` 这一条后精确变为 **644 unique edges**。原始 source 641 edges 是独立的 immutable snapshot；active catalog 此前已有多组有增有减的裁决边，不能用 source 总数加减单一类别推导 active 集合。
- ownership仍是 **541 unique Functions / 1598 points**；C02-F73 仍由 PM02 实现，C02-F02/C02-F03 仍由 PM00拥有。
- active ownership row 同步删除 C02-F73 的 `C02-F02` callee，C02-F02 的 active caller list 同步删除 C02-F73；source rows和source hash不变。

## Frozen PM02 handler seam

PM02 owns `internal/controller/httpapi/credentials` and the C02-F73 implementation. Worker may choose idiomatic type names and test organization, but the observable seam is frozen as follows：

- constructor-injected dependency exposes only the C04-F08 behavior equivalent to `GetCredential(context.Context, string) (credentials.CredentialView, error)`；不构造 repository/DB/codec，不直接调用 C01-F58 或 C04-F05；
- handler is usable as `http.Handler` or an equivalently narrow `func(http.ResponseWriter, *http.Request)`/method adapter；router registration remains C02-F01 and is out of scope；
- input comes only from `r.PathValue("id")`; do not trim, default, synthesize, read a GET body, use query fallback, or ask the Worker to invent router extraction；
- pass the exact request context and exact path value once to C04-F08；empty/invalid ID follows the existing service error contract；
- success and failure both flow through C02-F03's context-aware compatibility seam (`WriteAPIResultContext` or a behaviorally identical wrapper), so `request_id`, common envelope, `MapDomainError` behavior and status mapping stay centralized；C02-F04 remains an internal callee of common serialization, not a new direct C02-F73 edge；
- write/marshal failure must remain observable by the handler's chosen narrow error-return/observer organization; it must not be silently discarded merely because `http.Handler` itself has no return value；PM decides the small mechanics and proves them with a failing writer；
- no secret/entity response: output is the existing C04-F08 `CredentialView{name,type,updated_at}` only。

## Acceptance boundary

Focused HTTP evidence must cover at least：

1. request made against the canonical GET path, with `SetPathValue("id", ...)` or real `ServeMux` routing, invokes C04-F08 exactly once with exact context/ID and no body；
2. success returns the common envelope, stable non-empty/propagated `request_id`, status 200 and only `name/type/updated_at` data；
3. invalid/not-found/unavailable/internal service errors use existing common mappings and never leak secret/ciphertext；
4. repeated identical GETs are replay-safe/read-only and do not introduce handler state/cache；
5. canceled request context and broken/disconnecting response writer do not panic, do not retry/mutate, and make the write failure observable；this non-streaming GET does not create SSE/background-task semantics；
6. nil/typed-nil service dependency fails safely under the constructor/handler organization chosen by PM；
7. scope audit proves no changes to C02-F01 router, Controller process, common adapter implementation, repository/schema, C04-F08, other handlers, Node/SSH/Xray code, or source planning。

Completion of this Function means the isolated handler seam is implemented and verified. It does **not** claim route registration, Controller startup, credential CRUD, or a user-visible end-to-end REST product path.

## Candidate decision and exact counts

- Candidate：**PM02 C02-F73 HandleGetCredential — startable after this review merges**。
- Active owner：PM02；legacy/source owner：PM00。
- Direct active callees：exactly C04-F08 and C02-F03。
- Catalog totals after correction：**541 rows / 541 unique Functions / 1598 points / 644 rows / 644 unique active edges / 0 missing PM / 0 missing endpoint**。
- Immutable source totals：**641 source edges; audit 22/22; hash manifest 23/23**。

## Fresh review and verification

- Independent Standards review：初审发现 PM02 current-state drift 与 active/source count推导过度简化；修正后复审 **Standards 0**。CSV EOL疑虑经 `csv.DictReader(strict=True)` 在 `newline=None`、`''`、`'\n'` 三种模式下均成功解析，原 finding撤回。
- Independent Spec review：**Spec 0**；确认 PM02 ownership、删除 DecodeJSON edge、Go 1.25 path seam、C04-F08/C02-F03 exact calls、router remaining gate和验收边界均可实现且无 fake call。
- `python3 docs/source/planning_v2.0/tools/audit_spec.py`：**22/22 checks passed**；source `call_edges.csv` 保持 641。
- 在 `docs/source/planning_v2.0` 执行 `sha256sum -c ../../catalog/source_planning_v2.0.sha256`：**23/23 entries OK**；`docs/source/` diff为空。
- strict active catalog audit：**541 rows / 541 unique IDs / 1598 points / 0 missing PM；644 rows / 644 unique edges / 0 missing endpoint**；C02-F73 edges精确为 C04-F08/C02-F03。
- `git diff --check`、`go vet ./...`、`go test -count=1 ./...`：全部通过。
- baseline diff只包含两个 active catalogs、`docs/core/STATUS.md`、`docs/pm/PM02/README.md` 与本文；无产品代码、source planning、router、process或 Worker task修改。
